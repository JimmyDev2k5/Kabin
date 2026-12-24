package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"kabin/internal/acp"
	"kabin/internal/store"
	"kabin/internal/winproc"
	"kabin/internal/worktree"
)

// ConversationMode locks whether a conversation runs 1 persistent agent or parallel workers.
type ConversationMode string

const (
	ModeSingle ConversationMode = "single"
	ModeFanOut ConversationMode = "fanout"
)

const maxIdleLiveSessions = 4

// SendPromptReq starts a new conversation or sends a follow-up prompt in an existing one.
type SendPromptReq struct {
	ScreenAI         bool                           `json:"screenAI,omitempty"`
	ScreenLimit      int64                          `json:"screenLimit,omitempty"`
	ConversationID   string                         `json:"conversationId,omitempty"`
	AgentProfileID   string                         `json:"agentProfileId,omitempty"`
	RetryRunID       string                         `json:"retryRunId,omitempty"`
	ProjectID        string                         `json:"projectId"`
	RepoDir          string                         `json:"repoDir"`
	Mode             ConversationMode               `json:"mode"`
	CLIIDs           []string                       `json:"cliIds"`
	CapabilityPreset acp.CapabilityPreset           `json:"capabilityPreset"`
	Prompt           string                         `json:"prompt"`
	Locale           string                         `json:"locale,omitempty"`
	Selections       map[string]acp.PromptSelection `json:"selections,omitempty"`
	Attachments      []PromptAttachment             `json:"attachments,omitempty"`
}

// SendPromptResult returns the conversation ID and turn run ID.
type SendPromptResult struct {
	ConversationID string `json:"conversationId"`
	RunID          string `json:"runId"`
}

type persistentACP struct {
	cliID      string
	agentID    string
	worktree   string
	sessionID  string
	job        *winproc.ProcessGroup
	sp         *winproc.SpawnedProcess
	client     *acp.Client
	sessionCtx context.Context
	cancelSess context.CancelFunc
	broker     *acp.PermissionBroker
	lastUsedAt int64
}

type activeConversation struct {
	id            string
	projectID     string
	repoDir       string
	baseRef       string
	mode          ConversationMode
	cliIDs        []string
	preset        acp.CapabilityPreset
	profile       *store.AgentProfile
	worktrees     map[string]string
	primaryBranch string
	liveACP       map[string]*persistentACP
	mu            sync.Mutex
	turnCancel    context.CancelFunc
}

// CanContinueConversation reports whether this process still owns the conversation.
func (c *Coordinator) CanContinueConversation(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.convs[id] != nil
}

// UpdateAgent lets the updater replace the CLI after any Kabin-owned idle sessions close.
func (c *Coordinator) UpdateAgent(cliID string, update func() error) error {
	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()
	c.mu.Lock()
	for _, run := range c.runs {
		run.mu.Lock()
		running := run.status == RunSnapshotting || run.status == RunFanOut || run.status == RunWaitingWorkers
		usesCLI := false
		for _, agent := range run.agents {
			usesCLI = usesCLI || agent.CLIID == cliID
		}
		run.mu.Unlock()
		if running && usesCLI {
			c.mu.Unlock()
			return fmt.Errorf("stop the current %s turn before updating", cliID)
		}
	}
	for _, conv := range c.convs {
		conv.mu.Lock()
		if conv.turnCancel == nil {
			for id, session := range conv.liveACP {
				if session.cliID == cliID {
					session.cancelSess()
					_ = session.job.Close()
					_, _ = session.sp.Wait()
					delete(conv.liveACP, id)
				}
			}
		}
		conv.mu.Unlock()
	}
	c.mu.Unlock()
	return update()
}

// SendPrompt creates a conversation on the first turn (or reuses the existing
// conversation's worktree & persistent ACP session on follow-up turns).
func (c *Coordinator) SendPrompt(ctx context.Context, req SendPromptReq) (SendPromptResult, error) {
	if req.Prompt == "" && len(req.Attachments) == 0 {
		return SendPromptResult{}, fmt.Errorf("prompt cannot be empty")
	}
	if err := validatePermissionPreset(req.CapabilityPreset); err != nil {
		return SendPromptResult{}, err
	}
	attachments, names, err := attachmentContent(req.Attachments)
	if err != nil {
		return SendPromptResult{}, err
	}
	if req.RetryRunID != "" && req.ConversationID == "" {
		return SendPromptResult{}, fmt.Errorf("a retry requires its original conversation")
	}

	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()
	req.ScreenAI = req.ScreenAI && req.ConversationID == "" || strings.HasPrefix(req.ConversationID, store.ScreenPrefix)
	if req.ScreenAI {
		req.CapabilityPreset = acp.PresetAskAll
		if err := checkScreenRequest(req); err != nil {
			return SendPromptResult{}, err
		}
		if len(req.Attachments) > 0 {
			previous, e := c.store.ScreenCaptures(ctx, req.ConversationID)
			if e != nil {
				return SendPromptResult{}, e
			}
			if _, _, e = attachmentContent(append(previous, req.Attachments...)); e != nil {
				return SendPromptResult{}, e
			}
			used, e := c.store.ScreenUsage(ctx)
			if e != nil {
				return SendPromptResult{}, e
			}
			for i, file := range req.Attachments {
				used += int64(len(file.Data))
				names[i] = fmt.Sprintf("Screen-%d.png", len(previous)+i+1)
				if req.ConversationID == "" && i == 0 {
					names[i] = "Screen.png"
				}
			}
			if used > req.ScreenLimit {
				return SendPromptResult{}, errors.New("screen storage full")
			}
		}
	}
	var conv *activeConversation
	var create *store.ConversationRecord
	if req.ConversationID != "" {
		var err error
		conv, err = c.restoreConversation(ctx, req.ConversationID)
		if err != nil {
			return SendPromptResult{}, err
		}
		if req.ProjectID != "" && req.ProjectID != conv.projectID {
			return SendPromptResult{}, fmt.Errorf("conversation belongs to a different project")
		}
		if conv.mode != ModeSingle {
			if req.AgentProfileID != "" && (conv.profile == nil || conv.profile.ID != req.AgentProfileID) {
				return SendPromptResult{}, fmt.Errorf("start a new chat to change its agent profile")
			}
		} else {
			if err := c.applySingleModeSwitch(ctx, conv, req); err != nil {
				return SendPromptResult{}, err
			}
		}
	}

	if conv == nil {
		var profile *store.AgentProfile
		if req.AgentProfileID != "" {
			saved, err := c.store.GetAgentProfile(ctx, req.AgentProfileID)
			if err != nil {
				return SendPromptResult{}, fmt.Errorf("agent profile is unavailable: %w", err)
			}
			if req.Mode == ModeFanOut || len(req.CLIIDs) != 1 || req.CLIIDs[0] != saved.CLIID {
				return SendPromptResult{}, fmt.Errorf("choose the profile again to use its current provider")
			}
			profile = &saved
		}
		if len(req.CLIIDs) == 0 {
			return SendPromptResult{}, fmt.Errorf("at least one CLI is required for a new conversation")
		}
		if req.Mode == "" {
			if len(req.CLIIDs) > 1 {
				req.Mode = ModeFanOut
			} else {
				req.Mode = ModeSingle
			}
		}
		if req.RepoDir == "" && req.Mode != ModeSingle {
			return SendPromptResult{}, fmt.Errorf("a repository folder is required for fan-out mode")
		}
		if req.Mode == ModeFanOut && len(req.CLIIDs) > maxParallelWorkers {
			return SendPromptResult{}, fmt.Errorf("max %d parallel workers allowed", maxParallelWorkers)
		}
		if req.Mode != ModeSingle && req.Mode != ModeFanOut {
			return SendPromptResult{}, fmt.Errorf("unsupported conversation mode %q", req.Mode)
		}
		if req.Mode == ModeSingle && len(req.CLIIDs) != 1 {
			return SendPromptResult{}, fmt.Errorf("single agent mode requires exactly one agent")
		}
		seen := make(map[string]bool, len(req.CLIIDs))
		for _, id := range req.CLIIDs {
			if id == "" || seen[id] {
				return SendPromptResult{}, fmt.Errorf("each selected agent must have a unique, nonempty ID")
			}
			seen[id] = true
			if c.runner == nil {
				if _, err := c.drivers.LaunchCommand(id); err != nil {
					return SendPromptResult{}, fmt.Errorf("cannot launch %s: %w", id, err)
				}
			}
		}
		if req.CapabilityPreset == "" {
			req.CapabilityPreset = acp.PresetAskAll
		}

		convID := fmt.Sprintf("conv-%d", time.Now().UnixNano())
		if req.ScreenAI {
			convID = fmt.Sprintf("%s%d", store.ScreenPrefix, time.Now().UnixNano())
		}
		var baseRef string
		if req.RepoDir != "" {
			var err error
			baseRef, err = c.wtMgr.CreateSnapshotRef(ctx, req.RepoDir, convID)
			if err != nil {
				return SendPromptResult{}, err
			}
		}

		cliJSON, _ := json.Marshal(req.CLIIDs)
		create = &store.ConversationRecord{
			ID:               convID,
			ProjectID:        req.ProjectID,
			Title:            fallbackConversationTitle(req.Prompt, names),
			Mode:             string(req.Mode),
			CLIIDsJSON:       string(cliJSON),
			CapabilityPreset: string(req.CapabilityPreset),
			Status:           "active",
			AgentProfile:     profile,
		}

		conv = &activeConversation{
			id:        convID,
			projectID: req.ProjectID,
			repoDir:   req.RepoDir,
			baseRef:   baseRef,
			mode:      req.Mode,
			cliIDs:    req.CLIIDs,
			preset:    req.CapabilityPreset,
			profile:   profile,
			worktrees: make(map[string]string, len(req.CLIIDs)),
			liveACP:   make(map[string]*persistentACP, len(req.CLIIDs)),
		}

		for idx, cliID := range req.CLIIDs {
			agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
			wtKey := agentID
			branch := fmt.Sprintf("kabin/%s/%s", convID, agentID)
			if req.Mode == ModeSingle {
				wtKey = "primary"
				if req.RepoDir != "" {
					branch = fmt.Sprintf("kabin/%s/primary", convID)
				} else {
					branch = ""
				}
				conv.primaryBranch = branch
			}
			var wtPath string
			var err error
			if req.RepoDir == "" {
				wtPath, err = ensureGeneralChatDir(convID)
			} else {
				shortID := fmt.Sprintf("%s-%d", convID[len(convID)-5:], idx+1)
				wtPath, err = c.wtMgr.ProvisionWorktree(ctx, req.RepoDir, baseRef, shortID, branch)
			}
			if err != nil {
				if req.RepoDir != "" {
					for _, existing := range conv.worktrees {
						_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, existing)
					}
				}
				return SendPromptResult{}, err
			}
			conv.worktrees[wtKey] = wtPath
		}

	}

	preset := req.CapabilityPreset
	if preset == "" {
		preset = conv.preset
	}
	if err := validatePermissionPreset(preset); err != nil {
		return SendPromptResult{}, err
	}
	for i, name := range names {
		names[i] = store.RedactSecrets(name)
	}
	var retryAgents map[string]bool
	if req.RetryRunID != "" {
		page, err := c.store.ChatHistory(ctx, conv.id, 0, 1)
		if err != nil {
			return SendPromptResult{}, err
		}
		if len(page.Turns) == 0 || page.Turns[0].RunID != req.RetryRunID || page.Turns[0].Prompt != store.RedactSecrets(req.Prompt) ||
			!slices.Equal(page.Turns[0].Attachments, names) {
			return SendPromptResult{}, fmt.Errorf("this attempt can no longer be retried")
		}
		turn := page.Turns[0]
		if turn.Status != string(RunFailed) && turn.Status != string(RunCancelled) &&
			(turn.Status != string(RunWaitingWorkers) || c.OwnsRun(turn.RunID)) {
			return SendPromptResult{}, fmt.Errorf("this attempt is still running or has already completed")
		}
		retryAgents = make(map[string]bool)
		for _, reply := range turn.Replies {
			if reply.Status != "Done" {
				retryAgents[reply.AgentID] = true
			}
		}
		if len(retryAgents) == 0 {
			return SendPromptResult{}, fmt.Errorf("all agents completed this prompt")
		}
	}

	// Each prompt creates a new turn (run_id) linked to the persistent conversation.
	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	turnCtx, turnCancel := context.WithCancel(context.Background())

	conv.mu.Lock()
	if conv.turnCancel != nil {
		conv.mu.Unlock()
		turnCancel()
		return SendPromptResult{}, fmt.Errorf("this conversation already has a running turn")
	}
	conv.turnCancel = turnCancel
	conv.mu.Unlock()

	previews := slices.Clone(req.Attachments)
	for i, name := range names {
		previews[i].Name = name
	}
	run := store.RunRecord{
		ID:                 runID,
		ConversationID:     conv.id,
		RepoDir:            conv.repoDir,
		BaseRef:            conv.baseRef,
		Status:             string(RunWaitingWorkers),
		AttachmentNames:    names,
		AttachmentPreviews: previews,
		CapabilityPreset:   string(preset),
	}

	ar := &activeRun{
		id:             runID,
		conversationID: conv.id,
		repoDir:        conv.repoDir,
		baseRef:        conv.baseRef,
		status:         RunWaitingWorkers,
		cancel:         turnCancel,
		agents:         make(map[string]TelemetryAgentState, len(conv.cliIDs)),
		worktrees:      make(map[string]string, len(conv.worktrees)),
		brokers:        make(map[string]*acp.PermissionBroker, len(conv.cliIDs)),
		diffs:          make(map[string][]worktree.FileDiff, len(conv.cliIDs)),
	}
	bindings := make([]store.AgentSessionRecord, 0, len(conv.cliIDs))
	for idx, cliID := range conv.cliIDs {
		agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
		if conv.mode != ModeSingle && retryAgents != nil && !retryAgents[agentID] {
			continue
		}
		wtPath := conv.worktrees[agentID]
		branch := fmt.Sprintf("kabin/%s/%s", conv.id, agentID)
		if conv.mode == ModeSingle {
			if p, ok := conv.worktrees["primary"]; ok && p != "" {
				wtPath = p
			}
			if conv.repoDir == "" {
				branch = ""
			} else if conv.primaryBranch != "" {
				branch = conv.primaryBranch
			}
		}
		ar.worktrees[agentID] = wtPath
		ar.agents[agentID] = TelemetryAgentState{
			AgentID: agentID,
			CLIID:   cliID,
			Status:  "Thinking",
		}
		if conv.profile != nil {
			agent := ar.agents[agentID]
			agent.ProfileID, agent.DisplayName = conv.profile.ID, conv.profile.Name
			ar.agents[agentID] = agent
		}
		sel := req.Selections[cliID]
		profileID := ""
		if conv.profile != nil {
			profileID = conv.profile.ID
		}
		bindings = append(bindings, store.AgentSessionRecord{
			ID:             fmt.Sprintf("%s-%s", runID, agentID),
			RunID:          runID,
			CLIID:          cliID,
			AgentProfileID: profileID,
			Model:          sel.Model,
			Effort:         sel.Effort,
			WorktreePath:   wtPath,
			BranchName:     branch,
			Status:         "Thinking",
			Prompt:         req.Prompt,
		})
	}

	if err := c.store.CreateChatTurn(ctx, create, run, bindings); err != nil {
		turnCancel()
		conv.mu.Lock()
		conv.turnCancel = nil
		conv.mu.Unlock()
		if create != nil {
			for _, path := range conv.worktrees {
				_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, path)
			}
		}
		return SendPromptResult{}, err
	}
	c.mu.Lock()
	c.convs[conv.id] = conv
	c.runs[runID] = ar
	c.mu.Unlock()
	conv.preset = preset
	c.emitRunTelemetry(ar)

	go c.executeConversationTurn(turnCtx, conv, ar, req, preset, attachments)
	if create != nil && c.runner == nil && !req.ScreenAI {
		go c.nameConversation(ctx, *create, req, names)
	}
	return SendPromptResult{ConversationID: conv.id, RunID: runID}, nil
}

// applySingleModeSwitch updates the active CLI and profile on a ModeSingle conversation
// and closes any previous live ACP process to prevent Windows EBUSY worktree locks.
func (c *Coordinator) applySingleModeSwitch(ctx context.Context, conv *activeConversation, req SendPromptReq) error {
	targetCLI := ""
	if len(req.CLIIDs) == 1 && req.CLIIDs[0] != "" {
		targetCLI = req.CLIIDs[0]
	} else if len(conv.cliIDs) > 0 {
		targetCLI = conv.cliIDs[0]
	}

	var nextProfile *store.AgentProfile
	if req.AgentProfileID != "" {
		if conv.profile != nil && conv.profile.ID == req.AgentProfileID {
			nextProfile = conv.profile
		} else {
			saved, err := c.store.GetAgentProfile(ctx, req.AgentProfileID)
			if err != nil {
				return fmt.Errorf("agent profile is unavailable: %w", err)
			}
			if targetCLI != "" && targetCLI != saved.CLIID {
				return fmt.Errorf("choose the profile again to use its current provider")
			}
			targetCLI = saved.CLIID
			nextProfile = &saved
		}
	} else if conv.profile != nil && targetCLI == conv.profile.CLIID {
		nextProfile = conv.profile
	}

	cliChanged := targetCLI != "" && (len(conv.cliIDs) == 0 || conv.cliIDs[0] != targetCLI)
	if cliChanged {
		conv.cliIDs = []string{targetCLI}
		conv.mu.Lock()
		for id, sess := range conv.liveACP {
			sess.cancelSess()
			_ = sess.job.Close()
			_, _ = sess.sp.Wait()
			delete(conv.liveACP, id)
		}
		conv.mu.Unlock()
	}
	conv.profile = nextProfile
	return nil
}

func (c *Coordinator) executeConversationTurn(turnCtx context.Context, conv *activeConversation, ar *activeRun, req SendPromptReq, preset acp.CapabilityPreset, attachments []acp.ContentBlock) {
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var anyErr bool

	for idx, cliID := range conv.cliIDs {
		agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
		wtPath, started := ar.worktrees[agentID]
		if !started {
			continue
		}

		wg.Add(1)
		go func(aID, cID, wt string) {
			defer wg.Done()

			broker := acp.NewPermissionBroker(wt, preset, func(req acp.PendingPermission) {
				c.mu.Lock()
				c.permMeta[req.ID] = req
				c.mu.Unlock()
				ar.mu.Lock()
				st := ar.agents[aID]
				st.Status = "WaitingPermission"
				st.HasPendingPermission = true
				ar.agents[aID] = st
				ar.mu.Unlock()
				c.emitRunTelemetry(ar)
				c.batcher.EmitPermission(req)
			})
			ar.mu.Lock()
			ar.brokers[aID] = broker
			ar.mu.Unlock()

			before, snapshotErr := existingTurnFiles(turnCtx, wt)
			var returned returnedFiles
			onStream := func(kind, payloadJSON string) {
				if kind == "acp_update" && returned.capture(payloadJSON) {
					return
				}
				c.recordStream(ar.id, aID, kind, payloadJSON)
			}

			var runErr error
			prompt := profilePrompt(conv.profile, req.Prompt)
			if req.ScreenAI {
				c.setAgentState(ar, aID, "Thinking", "session/prompt")
				runErr = c.screenAnswer(turnCtx, conv.id, ar.id, cID, req, onStream)
			} else if c.runner != nil {
				runErr = c.runner.RunWorker(turnCtx, ar.id, WorkerSpec{AgentID: aID, CLIID: cID, Prompt: prompt}, wt, WorkerCallbacks{
					Broker: broker,
					OnStatus: func(status, activeTool string) {
						c.setAgentState(ar, aID, status, activeTool)
					},
					OnStream: onStream,
				})
			} else {
				runErr = c.runPersistentACP(turnCtx, conv, ar, aID, cID, wt, prompt, req.Selections[cID], attachments, broker, onStream)
			}
			results := returned.take()
			if runErr != nil && turnCtx.Err() == nil {
				ar.mu.Lock()
				stage := ar.agents[aID].ActiveTool
				ar.mu.Unlock()
				failure := map[string]string{"agent": cID, "stage": stage}
				if errors.Is(runErr, errToolWithoutReply) {
					failure["reason"] = "tool_failed"
				} else if errors.Is(runErr, errPromptConfig) {
					failure["reason"] = "prompt_config"
				} else if errors.Is(runErr, errUnsupportedImage) {
					failure["reason"] = "image_unsupported"
				} else if reason := acp.AccessFailure(runErr); reason != "" && (stage == "initialize" || stage == "session/new" || stage == "session/prompt") {
					failure["reason"] = reason
				}
				payload, _ := json.Marshal(failure)
				onStream("agent_error", string(payload))
			}

			var files []store.GeneratedFilePreview
			if runErr == nil && turnCtx.Err() == nil {
				if snapshotErr == nil {
					files, snapshotErr = generatedWorktreeFiles(turnCtx, wt, before)
				}
				if snapshotErr != nil {
					onStream("diag", `{"diag":"Could not collect generated files from the worktree"}`)
				}
				files = mergeGeneratedFiles(files, results)
			}

			var diffs []worktree.FileDiff
			if conv.repoDir != "" {
				diffs, _ = worktree.ExtractDiffs(context.Background(), wt)
			}
			for _, d := range diffs {
				_ = c.store.UpsertFileDiff(context.Background(), store.FileDiffRecord{
					RunID:    ar.id,
					AgentID:  aID,
					FilePath: d.FilePath,
					Status:   d.Status,
					Patch:    d.Patch,
				})
			}

			ar.mu.Lock()
			ar.diffs[aID] = diffs
			st := ar.agents[aID]
			st.DiffCount = len(diffs)
			st.HasPendingPermission = false
			if runErr != nil {
				st.Status = "Error"
				errMu.Lock()
				anyErr = true
				errMu.Unlock()
			} else {
				st.Status = "Done"
			}
			ar.agents[aID] = st
			ar.mu.Unlock()
			if turnCtx.Err() != nil {
				files = nil
			}
			if err := c.store.FinishChatAgent(context.Background(), ar.id, aID, st.Status, files); err != nil {
				onStream("diag", `{"diag":"Could not save generated file previews"}`)
				_ = c.store.UpdateAgentStatus(context.Background(), ar.id+"-"+aID, st.Status)
			}
			c.emitRunTelemetry(ar)
		}(agentID, cliID, wtPath)
	}

	wg.Wait()

	ar.mu.Lock()
	if turnCtx.Err() != nil {
		ar.status = RunCancelled
	} else if anyErr {
		ar.status = RunFailed
	} else {
		ar.status = RunOverlapCheck
		ar.overlaps = DetectOverlaps(ar.diffs)
		ar.status = RunReadyForApply
	}
	finalStatus := string(ar.status)
	ar.mu.Unlock()

	ended := time.Now().UnixMilli()
	ar.cancel()
	conv.mu.Lock()
	_ = c.store.UpdateRunStatus(context.Background(), ar.id, finalStatus, &ended)
	conv.turnCancel = nil
	conv.mu.Unlock()
	c.emitRunTelemetry(ar)
}

func (c *Coordinator) runPersistentACP(
	turnCtx context.Context,
	conv *activeConversation,
	ar *activeRun,
	agentID, cliID, wtPath, prompt string,
	selection acp.PromptSelection,
	attachments []acp.ContentBlock,
	broker *acp.PermissionBroker,
	onStream func(string, string),
) error {
	if prompt == "" {
		prompt = "Briefly describe the attached material in the user's language."
	}
	var output promptOutput
	update := func(u acp.SessionUpdateParams) {
		output.observe(u.Update)
		onStream("acp_update", string(u.Update))
	}
	diagnostic := func(diag string) {
		b, _ := json.Marshal(map[string]string{"diag": diag})
		onStream("diag", string(b))
	}
	conv.mu.Lock()
	sess := conv.liveACP[agentID]
	conv.mu.Unlock()

	// Check if existing persistent ACP process is still alive.
	if sess != nil {
		select {
		case <-sess.client.Done():
			_ = sess.job.Close()
			sess = nil
		default:
		}
	}

	if sess == nil {
		c.setAgentState(ar, agentID, "Thinking", "history")
		var err error
		prompt, err = c.resumePrompt(turnCtx, conv.id, ar.id, agentID, conv.mode, prompt)
		if err != nil {
			return err
		}
		if spec, found := c.drivers.FindSpec(cliID); found {
			prompt = setupPrompt(spec.Name, prompt)
		}
		c.evictOldestIdleACP()
		c.setAgentState(ar, agentID, "Thinking", "launch")
		command, err := c.drivers.LaunchCommand(cliID)
		if err != nil {
			return err
		}
		job, err := winproc.NewProcessGroup()
		if err != nil {
			return err
		}
		sessCtx, cancelSess := context.WithCancel(context.Background())
		sp, err := winproc.SpawnAttached(sessCtx, command.Program, command.Args, wtPath, command.Env, job)
		if err != nil {
			cancelSess()
			_ = job.Close()
			return err
		}
		client := acp.NewClient(
			sessCtx,
			ar.id,
			agentID,
			sp.Stdin,
			sp.Stdout,
			broker,
			update,
			diagnostic,
		)
		client.BindTurn(turnCtx, ar.id, broker, update, diagnostic)
		connectCtx, cancelConnect := context.WithTimeout(turnCtx, 25*time.Second)
		defer cancelConnect()

		c.setAgentState(ar, agentID, "Thinking", "initialize")
		if err := client.Initialize(connectCtx); err != nil {
			cancelSess()
			_ = job.Close()
			return fmt.Errorf("acp initialize: %w", err)
		}
		c.setAgentState(ar, agentID, "Thinking", "session/new")
		acpSessID, err := client.NewSession(connectCtx, wtPath)
		if err != nil {
			cancelSess()
			_ = job.Close()
			return fmt.Errorf("acp session/new: %w", err)
		}

		sess = &persistentACP{
			cliID:      cliID,
			agentID:    agentID,
			worktree:   wtPath,
			sessionID:  acpSessID,
			job:        job,
			sp:         sp,
			client:     client,
			sessionCtx: sessCtx,
			cancelSess: cancelSess,
			broker:     broker,
			lastUsedAt: time.Now().UnixNano(),
		}
		conv.mu.Lock()
		conv.liveACP[agentID] = sess
		conv.mu.Unlock()
	} else {
		conv.mu.Lock()
		sess.lastUsedAt = time.Now().UnixNano()
		conv.mu.Unlock()
		sess.client.BindTurn(turnCtx, ar.id, broker, update, diagnostic)
	}

	for _, attachment := range attachments {
		if attachment.Type == "image" && !sess.client.PromptOptions().Images {
			return errUnsupportedImage
		}
	}
	if selection != (acp.PromptSelection{}) {
		c.setAgentState(ar, agentID, "Thinking", "session/set_config_option")
		configCtx, cancel := context.WithTimeout(turnCtx, 20*time.Second)
		err := sess.client.ConfigurePrompt(configCtx, sess.sessionID, selection)
		cancel()
		if err != nil {
			return fmt.Errorf("%w: %v", errPromptConfig, err)
		}
	}
	content := append([]acp.ContentBlock{{Type: "text", Text: clarificationInstructions + "\n\n" + generatedFileInstructions + "\n\n" + sourceInstructions + "\n\n" + progressInstructions + "\n\n" + prompt}}, attachments...)
	c.setAgentState(ar, agentID, "Coding", "session/prompt")
	if err := sess.client.PromptContent(turnCtx, sess.sessionID, content); err != nil {
		if turnCtx.Err() != nil {
			_ = sess.client.Cancel(sess.sessionID)
		}
		conv.mu.Lock()
		delete(conv.liveACP, agentID)
		conv.mu.Unlock()
		sess.cancelSess()
		_ = sess.job.Close()
		return err
	}
	return output.err()
}

func (c *Coordinator) setAgentState(ar *activeRun, agentID, status, activeTool string) {
	ar.mu.Lock()
	st := ar.agents[agentID]
	st.Status = status
	st.ActiveTool = activeTool
	st.HasPendingPermission = false
	ar.agents[agentID] = st
	ar.mu.Unlock()
	_ = c.store.UpdateAgentStatus(context.Background(), fmt.Sprintf("%s-%s", ar.id, agentID), status)
	c.emitRunTelemetry(ar)
}

func (c *Coordinator) evictOldestIdleACP() {
	c.mu.Lock()
	defer c.mu.Unlock()

	var oldest *persistentACP
	var oldestConv *activeConversation
	var oldestKey string
	total := 0

	for _, conv := range c.convs {
		conv.mu.Lock()
		for k, sess := range conv.liveACP {
			total++
			if conv.turnCancel == nil && (oldest == nil || sess.lastUsedAt < oldest.lastUsedAt) {
				oldest = sess
				oldestConv = conv
				oldestKey = k
			}
		}
		conv.mu.Unlock()
	}

	if total >= maxIdleLiveSessions && oldest != nil && oldestConv != nil {
		oldestConv.mu.Lock()
		delete(oldestConv.liveACP, oldestKey)
		oldestConv.mu.Unlock()
		oldest.cancelSess()
		_ = oldest.job.Close()
	}
}

// ApplyConversation applies all worker diffs in a conversation, closes its ACP processes,
// and cleans up its worktrees.
func (c *Coordinator) ApplyConversation(ctx context.Context, convID string) error {
	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()
	conv, err := c.restoreConversation(ctx, convID)
	if err != nil {
		return err
	}
	if conv.repoDir == "" {
		return fmt.Errorf("general chat has no repository to apply")
	}

	// Terminate live ACP handles before removing worktrees to avoid EBUSY locks.
	conv.mu.Lock()
	if conv.turnCancel != nil {
		conv.mu.Unlock()
		return fmt.Errorf("wait for the current turn before applying changes")
	}
	for k, sess := range conv.liveACP {
		sess.cancelSess()
		_ = sess.job.Close()
		delete(conv.liveACP, k)
	}
	worktrees := make(map[string]string, len(conv.worktrees))
	for k, v := range conv.worktrees {
		worktrees[k] = v
	}
	conv.mu.Unlock()

	for _, wtPath := range worktrees {
		if err := worktree.ApplyWorkerDiff(ctx, conv.repoDir, wtPath, conv.baseRef); err != nil {
			return err
		}
	}
	for _, wtPath := range worktrees {
		_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, wtPath)
	}
	if err := c.store.UpdateConversationStatus(ctx, convID, "applied"); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.convs, convID)
	c.mu.Unlock()
	return nil
}

// CloseConversation kills any live ACP processes and removes worktrees for convID.
func (c *Coordinator) CloseConversation(ctx context.Context, convID string) error {
	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()
	c.mu.Lock()
	conv := c.convs[convID]
	c.mu.Unlock()
	if conv == nil {
		record, err := c.store.GetConversation(ctx, convID)
		if err != nil || record.Status != "active" {
			return err
		}
		conv, err = c.restoreConversation(ctx, convID)
		if err != nil {
			return err
		}
	}

	conv.mu.Lock()
	if conv.turnCancel != nil {
		conv.mu.Unlock()
		return fmt.Errorf("stop the current turn before closing the conversation")
	}
	for k, sess := range conv.liveACP {
		sess.cancelSess()
		_ = sess.job.Close()
		delete(conv.liveACP, k)
	}
	worktrees := make(map[string]string, len(conv.worktrees))
	for k, v := range conv.worktrees {
		worktrees[k] = v
	}
	conv.mu.Unlock()

	for _, wtPath := range worktrees {
		if conv.repoDir != "" {
			_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, wtPath)
		} else if wtPath != "" {
			_ = os.RemoveAll(wtPath)
		}
	}
	if err := c.store.UpdateConversationStatus(ctx, convID, "archived"); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.convs, convID)
	c.mu.Unlock()
	return nil
}

// DeleteConversation stops any active turn/ACP process, cleans up worktrees or scratch dirs,
// and deletes the conversation and its screenshot files.
func (c *Coordinator) DeleteConversation(ctx context.Context, convID string) error {
	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()

	var worktrees map[string]string
	var repoDir string
	c.mu.Lock()
	conv := c.convs[convID]
	delete(c.convs, convID)
	c.mu.Unlock()

	if conv != nil {
		repoDir = conv.repoDir
		conv.mu.Lock()
		if conv.turnCancel != nil {
			conv.turnCancel()
			conv.turnCancel = nil
		}
		for k, sess := range conv.liveACP {
			sess.cancelSess()
			_ = sess.job.Close()
			delete(conv.liveACP, k)
		}
		worktrees = conv.worktrees
		conv.mu.Unlock()
	} else if run, agents, err := c.store.ConversationWorkspace(ctx, convID); err == nil {
		repoDir = run.RepoDir
		worktrees = make(map[string]string, len(agents))
		for _, a := range agents {
			if a.WorktreePath != "" {
				worktrees[a.ID] = a.WorktreePath
			}
		}
	}

	paths, err := c.store.DeleteConversation(ctx, convID)
	if err != nil {
		return err
	}
	for _, p := range paths {
		_ = os.Remove(p)
	}
	for _, wtPath := range worktrees {
		if repoDir != "" {
			_ = c.wtMgr.RemoveWorktree(ctx, repoDir, wtPath)
		} else if wtPath != "" {
			_ = os.RemoveAll(wtPath)
		}
	}
	if repoDir == "" {
		if dir, err := ensureGeneralChatDir(convID); err == nil {
			_ = os.RemoveAll(dir)
		}
	}
	return nil
}

// ClearAllChats stops all active conversations and deletes all saved chat history and scratch artifacts.
func (c *Coordinator) ClearAllChats(ctx context.Context) error {
	c.conversationMu.Lock()
	defer c.conversationMu.Unlock()

	c.mu.Lock()
	convs := make([]*activeConversation, 0, len(c.convs))
	for id, conv := range c.convs {
		convs = append(convs, conv)
		delete(c.convs, id)
	}
	c.mu.Unlock()

	for _, conv := range convs {
		conv.mu.Lock()
		if conv.turnCancel != nil {
			conv.turnCancel()
			conv.turnCancel = nil
		}
		for k, sess := range conv.liveACP {
			sess.cancelSess()
			_ = sess.job.Close()
			delete(conv.liveACP, k)
		}
		for _, wtPath := range conv.worktrees {
			if conv.repoDir != "" {
				_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, wtPath)
			} else if wtPath != "" {
				_ = os.RemoveAll(wtPath)
			}
		}
		conv.mu.Unlock()
	}

	paths, err := c.store.ClearAllChats(ctx)
	if err != nil {
		return err
	}
	for _, p := range paths {
		_ = os.Remove(p)
	}
	if cacheDir, err := os.UserCacheDir(); err == nil {
		_ = os.RemoveAll(filepath.Join(cacheDir, "Kabin", "chats"))
	}
	return nil
}

func ensureGeneralChatDir(convID string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "Kabin", "chats", convID)
	return dir, os.MkdirAll(dir, 0o755)
}

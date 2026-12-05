package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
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
	ConversationID   string               `json:"conversationId,omitempty"`
	ProjectID        string               `json:"projectId"`
	RepoDir          string               `json:"repoDir"`
	Mode             ConversationMode     `json:"mode"`
	CLIIDs           []string             `json:"cliIds"`
	CapabilityPreset acp.CapabilityPreset `json:"capabilityPreset"`
	Prompt           string               `json:"prompt"`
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
	id         string
	projectID  string
	repoDir    string
	baseRef    string
	mode       ConversationMode
	cliIDs     []string
	preset     acp.CapabilityPreset
	worktrees  map[string]string
	liveACP    map[string]*persistentACP
	mu         sync.Mutex
	turnCancel context.CancelFunc
}

// CanContinueConversation reports whether this process still owns the conversation.
func (c *Coordinator) CanContinueConversation(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.convs[id] != nil
}

// SendPrompt creates a conversation on the first turn (or reuses the existing
// conversation's worktree & persistent ACP session on follow-up turns).
func (c *Coordinator) SendPrompt(ctx context.Context, req SendPromptReq) (SendPromptResult, error) {
	if req.Prompt == "" {
		return SendPromptResult{}, fmt.Errorf("prompt cannot be empty")
	}

	c.mu.Lock()
	conv := c.convs[req.ConversationID]
	c.mu.Unlock()

	if conv == nil {
		if req.ConversationID != "" {
			return SendPromptResult{}, fmt.Errorf("conversation %q is no longer open; start a new conversation", req.ConversationID)
		}
		if req.RepoDir == "" || len(req.CLIIDs) == 0 {
			return SendPromptResult{}, fmt.Errorf("repoDir and at least one CLI are required for a new conversation")
		}
		if req.Mode == "" {
			if len(req.CLIIDs) > 1 {
				req.Mode = ModeFanOut
			} else {
				req.Mode = ModeSingle
			}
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
				if _, _, err := c.drivers.LaunchCommand(id); err != nil {
					return SendPromptResult{}, fmt.Errorf("cannot launch %s: %w", id, err)
				}
			}
		}
		if req.CapabilityPreset == "" {
			req.CapabilityPreset = acp.PresetAskAll
		}

		convID := fmt.Sprintf("conv-%d", time.Now().UnixNano())
		baseRef, err := c.wtMgr.CreateSnapshotRef(ctx, req.RepoDir, convID)
		if err != nil {
			return SendPromptResult{}, err
		}

		cliJSON, _ := json.Marshal(req.CLIIDs)
		title := req.Prompt
		if chars := []rune(title); len(chars) > 60 {
			title = string(chars[:60]) + "..."
		}
		if err := c.store.CreateConversation(ctx, store.ConversationRecord{
			ID:               convID,
			ProjectID:        req.ProjectID,
			Title:            title,
			Mode:             string(req.Mode),
			CLIIDsJSON:       string(cliJSON),
			CapabilityPreset: string(req.CapabilityPreset),
			Status:           "active",
		}); err != nil {
			return SendPromptResult{}, err
		}

		conv = &activeConversation{
			id:        convID,
			projectID: req.ProjectID,
			repoDir:   req.RepoDir,
			baseRef:   baseRef,
			mode:      req.Mode,
			cliIDs:    req.CLIIDs,
			preset:    req.CapabilityPreset,
			worktrees: make(map[string]string, len(req.CLIIDs)),
			liveACP:   make(map[string]*persistentACP, len(req.CLIIDs)),
		}

		for idx, cliID := range req.CLIIDs {
			agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
			shortID := fmt.Sprintf("%s-%d", convID[len(convID)-5:], idx+1)
			branch := fmt.Sprintf("kabin/%s/%s", convID, agentID)
			wtPath, err := c.wtMgr.ProvisionWorktree(ctx, req.RepoDir, baseRef, shortID, branch)
			if err != nil {
				_ = c.CloseConversation(ctx, convID)
				return SendPromptResult{}, err
			}
			conv.worktrees[agentID] = wtPath
		}

		c.mu.Lock()
		c.convs[convID] = conv
		c.mu.Unlock()
	}

	// Each prompt creates a new turn (run_id) linked to the persistent conversation.
	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	turnCtx, turnCancel := context.WithCancel(context.Background())

	conv.mu.Lock()
	if conv.turnCancel != nil {
		conv.turnCancel()
	}
	conv.turnCancel = turnCancel
	conv.mu.Unlock()

	if err := c.store.CreateRun(ctx, store.RunRecord{
		ID:             runID,
		ConversationID: conv.id,
		RepoDir:        conv.repoDir,
		BaseRef:        conv.baseRef,
		Status:         string(RunWaitingWorkers),
	}); err != nil {
		turnCancel()
		return SendPromptResult{}, err
	}

	ar := &activeRun{
		id:        runID,
		repoDir:   conv.repoDir,
		baseRef:   conv.baseRef,
		status:    RunWaitingWorkers,
		cancel:    turnCancel,
		agents:    make(map[string]TelemetryAgentState, len(conv.cliIDs)),
		worktrees: conv.worktrees,
		brokers:   make(map[string]*acp.PermissionBroker, len(conv.cliIDs)),
		diffs:     make(map[string][]worktree.FileDiff, len(conv.cliIDs)),
	}
	for idx, cliID := range conv.cliIDs {
		agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
		wtPath := conv.worktrees[agentID]
		ar.agents[agentID] = TelemetryAgentState{
			AgentID: agentID,
			CLIID:   cliID,
			Status:  "Thinking",
		}
		_ = c.store.CreateAgentSession(ctx, store.AgentSessionRecord{
			ID:           fmt.Sprintf("%s-%s", runID, agentID),
			RunID:        runID,
			CLIID:        cliID,
			WorktreePath: wtPath,
			BranchName:   fmt.Sprintf("kabin/%s/%s", conv.id, agentID),
			Status:       "Thinking",
			Prompt:       req.Prompt,
		})
	}

	c.mu.Lock()
	c.runs[runID] = ar
	c.mu.Unlock()
	c.emitRunTelemetry(ar)

	go c.executeConversationTurn(turnCtx, conv, ar, req.Prompt)
	return SendPromptResult{ConversationID: conv.id, RunID: runID}, nil
}

func (c *Coordinator) executeConversationTurn(turnCtx context.Context, conv *activeConversation, ar *activeRun, prompt string) {
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var anyErr bool

	for idx, cliID := range conv.cliIDs {
		agentID := fmt.Sprintf("%s-%d", cliID, idx+1)
		wtPath := conv.worktrees[agentID]

		wg.Add(1)
		go func(aID, cID, wt string) {
			defer wg.Done()

			broker := acp.NewPermissionBroker(wt, conv.preset, func(req acp.PendingPermission) {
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

			onStream := func(kind, payloadJSON string) {
				_, _ = c.store.AppendAuditEvent(context.Background(), store.AuditEvent{
					RunID:       ar.id,
					AgentID:     aID,
					Kind:        kind,
					PayloadJSON: payloadJSON,
				})
				c.batcher.EmitStream(StreamDelta{
					RunID:       ar.id,
					AgentID:     aID,
					Kind:        kind,
					PayloadJSON: payloadJSON,
				})
			}

			var runErr error
			if c.runner != nil {
				runErr = c.runner.RunWorker(turnCtx, ar.id, WorkerSpec{AgentID: aID, CLIID: cID, Prompt: prompt}, wt, WorkerCallbacks{
					Broker: broker,
					OnStatus: func(status, activeTool string) {
						c.setAgentState(ar, aID, status, activeTool)
					},
					OnStream: onStream,
				})
			} else {
				runErr = c.runPersistentACP(turnCtx, conv, ar, aID, cID, wt, prompt, broker, onStream)
			}
			if runErr != nil && turnCtx.Err() == nil {
				ar.mu.Lock()
				stage := ar.agents[aID].ActiveTool
				ar.mu.Unlock()
				payload, _ := json.Marshal(map[string]string{"agent": cID, "stage": stage})
				onStream("agent_error", string(payload))
			}

			diffs, _ := worktree.ExtractDiffs(context.Background(), wt)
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
			_ = c.store.UpdateAgentStatus(context.Background(), fmt.Sprintf("%s-%s", ar.id, aID), st.Status)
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
	_ = c.store.UpdateRunStatus(context.Background(), ar.id, finalStatus, &ended)
	c.emitRunTelemetry(ar)
}

func (c *Coordinator) runPersistentACP(
	turnCtx context.Context,
	conv *activeConversation,
	ar *activeRun,
	agentID, cliID, wtPath, prompt string,
	broker *acp.PermissionBroker,
	onStream func(string, string),
) error {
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
		c.evictOldestIdleACP()
		c.setAgentState(ar, agentID, "Thinking", "launch")
		command, args, err := c.drivers.LaunchCommand(cliID)
		if err != nil {
			return err
		}
		job, err := winproc.NewProcessGroup()
		if err != nil {
			return err
		}
		sessCtx, cancelSess := context.WithCancel(context.Background())
		sp, err := winproc.SpawnAttached(sessCtx, command, args, wtPath, nil, job)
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
			func(u acp.SessionUpdateParams) { onStream("acp_update", string(u.Update)) },
			func(diag string) {
				b, _ := json.Marshal(map[string]string{"diag": diag})
				onStream("diag", string(b))
			},
		)

		c.setAgentState(ar, agentID, "Thinking", "initialize")
		if err := client.Initialize(turnCtx); err != nil {
			cancelSess()
			_ = job.Close()
			return fmt.Errorf("acp initialize: %w", err)
		}
		c.setAgentState(ar, agentID, "Thinking", "session/new")
		acpSessID, err := client.NewSession(turnCtx, wtPath)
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
		sess.lastUsedAt = time.Now().UnixNano()
	}

	c.setAgentState(ar, agentID, "Coding", "session/prompt")
	if err := sess.client.Prompt(turnCtx, sess.sessionID, prompt); err != nil {
		if turnCtx.Err() != nil {
			_ = sess.client.Cancel(sess.sessionID)
		}
		return err
	}
	return nil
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
			if oldest == nil || sess.lastUsedAt < oldest.lastUsedAt {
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
	c.mu.Lock()
	conv := c.convs[convID]
	c.mu.Unlock()
	if conv == nil {
		return fmt.Errorf("conversation %q not found", convID)
	}

	// Terminate live ACP handles before removing worktrees to avoid EBUSY locks.
	conv.mu.Lock()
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
	c.mu.Lock()
	conv := c.convs[convID]
	delete(c.convs, convID)
	c.mu.Unlock()
	if conv == nil {
		return nil
	}

	conv.mu.Lock()
	if conv.turnCancel != nil {
		conv.turnCancel()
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
		_ = c.wtMgr.RemoveWorktree(ctx, conv.repoDir, wtPath)
	}
	return c.store.UpdateConversationStatus(ctx, convID, "archived")
}

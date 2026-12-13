package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"kabin/internal/acp"
	"kabin/internal/drivers"
	"kabin/internal/store"
	"kabin/internal/winproc"
	"kabin/internal/worktree"
)

const maxParallelWorkers = 4

// RunStatus enumerates RunCoordinator lifecycle states.
type RunStatus string

const (
	RunSnapshotting   RunStatus = "Snapshotting"
	RunFanOut         RunStatus = "FanOut"
	RunWaitingWorkers RunStatus = "WaitingWorkers"
	RunOverlapCheck   RunStatus = "OverlapCheck"
	RunReadyForApply  RunStatus = "ReadyForApply"
	RunDone           RunStatus = "Done"
	RunCancelled      RunStatus = "Cancelled"
	RunFailed         RunStatus = "Failed"
)

// WorkerSpec configures one parallel worker agent in a run.
type WorkerSpec struct {
	AgentID string `json:"agentId"`
	CLIID   string `json:"cliId"`
	Prompt  string `json:"prompt"`
}

// RunSpec configures a Fan-Out run.
type RunSpec struct {
	RepoDir          string               `json:"repoDir"`
	Workers          []WorkerSpec         `json:"workers"`
	CapabilityPreset acp.CapabilityPreset `json:"capabilityPreset"`
}

// WorkerCallbacks allows a WorkerRunner to emit updates and request permissions.
type WorkerCallbacks struct {
	Broker   *acp.PermissionBroker
	OnStatus func(status, activeTool string)
	OnStream func(kind, payloadJSON string)
}

// WorkerRunner abstracts running a single ACP agent inside worktreePath.
type WorkerRunner interface {
	RunWorker(ctx context.Context, runID string, spec WorkerSpec, worktreePath string, cb WorkerCallbacks) error
}

type defaultWorkerRunner struct {
	drivers *drivers.Manager
	job     *winproc.ProcessGroup
}

func (d *defaultWorkerRunner) RunWorker(
	ctx context.Context,
	runID string,
	spec WorkerSpec,
	worktreePath string,
	cb WorkerCallbacks,
) error {
	command, err := d.drivers.LaunchCommand(spec.CLIID)
	if err != nil {
		return err
	}
	sp, err := winproc.SpawnAttached(ctx, command.Program, command.Args, worktreePath, command.Env, d.job)
	if err != nil {
		return err
	}
	defer func() {
		_ = sp.Kill()
		_, _ = sp.Wait()
	}()

	var output promptOutput
	client := acp.NewClient(
		ctx,
		runID,
		spec.AgentID,
		sp.Stdin,
		sp.Stdout,
		cb.Broker,
		func(u acp.SessionUpdateParams) {
			output.observe(u.Update)
			if cb.OnStream != nil {
				cb.OnStream("acp_update", string(u.Update))
			}
		},
		func(diag string) {
			if cb.OnStream != nil {
				b, _ := json.Marshal(map[string]string{"diag": diag})
				cb.OnStream("diag", string(b))
			}
		},
	)

	if cb.OnStatus != nil {
		cb.OnStatus("Thinking", "initialize")
	}
	if err := client.Initialize(ctx); err != nil {
		return fmt.Errorf("acp initialize: %w", err)
	}
	sessionID, err := client.NewSession(ctx, worktreePath)
	if err != nil {
		return fmt.Errorf("acp session/new: %w", err)
	}
	if cb.OnStatus != nil {
		cb.OnStatus("Coding", "session/prompt")
	}
	prompt := spec.Prompt
	if adapter, found := d.drivers.FindSpec(spec.CLIID); found {
		prompt = setupPrompt(adapter.Name, prompt)
	}
	if err := client.Prompt(ctx, sessionID, prompt); err != nil {
		return fmt.Errorf("acp session/prompt: %w", err)
	}
	return output.err()
}

type activeRun struct {
	id             string
	conversationID string
	repoDir        string
	baseRef        string
	status         RunStatus
	cancel         context.CancelFunc
	job            *winproc.ProcessGroup
	agents         map[string]TelemetryAgentState
	worktrees      map[string]string
	brokers        map[string]*acp.PermissionBroker
	diffs          map[string][]worktree.FileDiff
	overlaps       []string
	mu             sync.Mutex
}

// Coordinator manages parallel Fan-Out runs, worktree isolation, and overlap checks.
type Coordinator struct {
	store          *store.SQLiteStore
	wtMgr          *worktree.Manager
	drivers        *drivers.Manager
	batcher        *Batcher
	runner         WorkerRunner
	mu             sync.Mutex
	conversationMu sync.Mutex
	runs           map[string]*activeRun
	convs          map[string]*activeConversation
	permMeta       map[string]acp.PendingPermission
}

func (c *Coordinator) OwnsRun(runID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.runs[runID] != nil
}

// NewCoordinator constructs a RunCoordinator. If runner is nil, the default ACP runner is used.
func NewCoordinator(
	st *store.SQLiteStore,
	wtMgr *worktree.Manager,
	drv *drivers.Manager,
	emitter EventEmitter,
	runner WorkerRunner,
) *Coordinator {
	return &Coordinator{
		store:    st,
		wtMgr:    wtMgr,
		drivers:  drv,
		batcher:  NewBatcher(emitter),
		runner:   runner,
		runs:     make(map[string]*activeRun),
		convs:    make(map[string]*activeConversation),
		permMeta: make(map[string]acp.PendingPermission),
	}
}

// Close shuts down the batcher and cancels any active runs.
func (c *Coordinator) Close() {
	c.mu.Lock()
	ids := make([]string, 0, len(c.runs))
	for id := range c.runs {
		ids = append(ids, id)
	}
	c.mu.Unlock()

	for _, id := range ids {
		_ = c.CancelRun(id)
	}
	c.mu.Lock()
	for _, conversation := range c.convs {
		conversation.mu.Lock()
		for id, session := range conversation.liveACP {
			session.cancelSess()
			_ = session.job.Close()
			delete(conversation.liveACP, id)
		}
		conversation.mu.Unlock()
	}
	c.mu.Unlock()
	c.batcher.Close()
}

func validatePermissionPreset(preset acp.CapabilityPreset) error {
	switch preset {
	case "", acp.PresetAskAll, acp.PresetWorktreeEdits:
		return nil
	case "full_access":
		return fmt.Errorf("full access is not verified for the selected providers")
	default:
		return fmt.Errorf("unknown permission preset")
	}
}

// StartRun snapshots the repo, provisions worker worktrees, and launches workers asynchronously.
func (c *Coordinator) StartRun(ctx context.Context, spec RunSpec) (string, error) {
	if err := validatePermissionPreset(spec.CapabilityPreset); err != nil {
		return "", err
	}
	if len(spec.Workers) == 0 {
		return "", fmt.Errorf("at least one worker is required")
	}
	if len(spec.Workers) > maxParallelWorkers {
		return "", fmt.Errorf("max %d parallel workers allowed, got %d", maxParallelWorkers, len(spec.Workers))
	}
	if spec.CapabilityPreset == "" {
		spec.CapabilityPreset = acp.PresetAskAll
	}

	runID := fmt.Sprintf("run-%d", time.Now().UnixNano())
	job, err := winproc.NewProcessGroup()
	if err != nil {
		return "", err
	}

	runCtx, cancel := context.WithCancel(context.Background())
	ar := &activeRun{
		id:        runID,
		repoDir:   spec.RepoDir,
		status:    RunSnapshotting,
		cancel:    cancel,
		job:       job,
		agents:    make(map[string]TelemetryAgentState, len(spec.Workers)),
		worktrees: make(map[string]string, len(spec.Workers)),
		brokers:   make(map[string]*acp.PermissionBroker, len(spec.Workers)),
		diffs:     make(map[string][]worktree.FileDiff, len(spec.Workers)),
	}

	c.mu.Lock()
	c.runs[runID] = ar
	c.mu.Unlock()

	baseRef, err := c.wtMgr.CreateSnapshotRef(ctx, spec.RepoDir, runID)
	if err != nil {
		cancel()
		_ = job.Close()
		return "", err
	}
	ar.baseRef = baseRef

	if err := c.store.CreateRun(ctx, store.RunRecord{
		ID:      runID,
		RepoDir: spec.RepoDir,
		BaseRef: baseRef,
		Status:  string(RunFanOut),
	}); err != nil {
		cancel()
		_ = job.Close()
		return "", err
	}

	for _, w := range spec.Workers {
		shortID := fmt.Sprintf("%s-%s", runID[len(runID)-4:], w.AgentID)
		branch := fmt.Sprintf("kabin/%s/%s", runID, w.AgentID)
		wtPath, err := c.wtMgr.ProvisionWorktree(ctx, spec.RepoDir, baseRef, shortID, branch)
		if err != nil {
			_ = c.CancelRun(runID)
			return "", err
		}
		ar.worktrees[w.AgentID] = wtPath
		ar.agents[w.AgentID] = TelemetryAgentState{
			AgentID: w.AgentID,
			CLIID:   w.CLIID,
			Status:  "Idle",
		}
		_ = c.store.CreateAgentSession(ctx, store.AgentSessionRecord{
			ID:           w.AgentID,
			RunID:        runID,
			CLIID:        w.CLIID,
			WorktreePath: wtPath,
			BranchName:   branch,
			Status:       "Idle",
			Prompt:       w.Prompt,
		})
	}

	ar.status = RunWaitingWorkers
	c.emitRunTelemetry(ar)

	go c.executeWorkers(runCtx, ar, spec)
	return runID, nil
}

func (c *Coordinator) executeWorkers(ctx context.Context, ar *activeRun, spec RunSpec) {
	runner := c.runner
	if runner == nil {
		runner = &defaultWorkerRunner{drivers: c.drivers, job: ar.job}
	}

	var wg sync.WaitGroup
	var anyErr bool
	var errMu sync.Mutex

	for _, w := range spec.Workers {
		worker := w
		wtPath := ar.worktrees[worker.AgentID]
		broker := acp.NewPermissionBroker(wtPath, spec.CapabilityPreset, func(req acp.PendingPermission) {
			c.mu.Lock()
			c.permMeta[req.ID] = req
			c.mu.Unlock()

			ar.mu.Lock()
			st := ar.agents[worker.AgentID]
			st.Status = "WaitingPermission"
			st.HasPendingPermission = true
			ar.agents[worker.AgentID] = st
			ar.mu.Unlock()
			c.emitRunTelemetry(ar)
			c.batcher.EmitPermission(req)
		})

		ar.mu.Lock()
		ar.brokers[worker.AgentID] = broker
		ar.mu.Unlock()

		wg.Add(1)
		go func() {
			defer wg.Done()
			cb := WorkerCallbacks{
				Broker: broker,
				OnStatus: func(status, activeTool string) {
					ar.mu.Lock()
					st := ar.agents[worker.AgentID]
					st.Status = status
					st.ActiveTool = activeTool
					st.HasPendingPermission = false
					ar.agents[worker.AgentID] = st
					ar.mu.Unlock()
					_ = c.store.UpdateAgentStatus(context.Background(), worker.AgentID, status)
					c.emitRunTelemetry(ar)
				},
				OnStream: func(kind, payloadJSON string) {
					c.recordStream(ar.id, worker.AgentID, kind, payloadJSON)
				},
			}

			runErr := runner.RunWorker(ctx, ar.id, worker, wtPath, cb)

			// Post-turn ground-truth diff extraction.
			diffs, _ := worktree.ExtractDiffs(context.Background(), wtPath)
			for _, d := range diffs {
				_ = c.store.UpsertFileDiff(context.Background(), store.FileDiffRecord{
					RunID:    ar.id,
					AgentID:  worker.AgentID,
					FilePath: d.FilePath,
					Status:   d.Status,
					Patch:    d.Patch,
				})
			}

			ar.mu.Lock()
			ar.diffs[worker.AgentID] = diffs
			st := ar.agents[worker.AgentID]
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
			ar.agents[worker.AgentID] = st
			ar.mu.Unlock()
			_ = c.store.UpdateAgentStatus(context.Background(), worker.AgentID, st.Status)
			c.emitRunTelemetry(ar)
		}()
	}

	wg.Wait()

	ar.mu.Lock()
	if ctx.Err() != nil {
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

func (c *Coordinator) recordStream(runID, agentID, kind, payload string) {
	id, _ := c.store.AppendAuditEvent(context.Background(), store.AuditEvent{
		RunID: runID, AgentID: agentID, Kind: kind, PayloadJSON: payload,
	})
	c.batcher.EmitStream(StreamDelta{
		RunID: runID, AgentID: agentID, Kind: kind, AuditID: id, PayloadJSON: store.RedactAuditPayload(payload),
	})
}

func (c *Coordinator) emitRunTelemetry(ar *activeRun) {
	ar.mu.Lock()
	snap := TelemetrySnapshot{
		RunID:            ar.id,
		ConversationID:   ar.conversationID,
		RunStatus:        string(ar.status),
		Agents:           ar.agents,
		OverlappingFiles: ar.overlaps,
	}
	c.batcher.MarkDirty(snap)
	ar.mu.Unlock()
}

// RespondPermission routes a user's permission decision to the waiting agent broker.
func (c *Coordinator) RespondPermission(reqID string, decision acp.PermissionDecision) error {
	c.mu.Lock()
	meta, ok := c.permMeta[reqID]
	ar := c.runs[meta.RunID]
	c.mu.Unlock()

	if !ok || ar == nil {
		return fmt.Errorf("permission request %q not found", reqID)
	}

	ar.mu.Lock()
	broker := ar.brokers[meta.AgentID]
	ar.mu.Unlock()
	if broker == nil {
		return fmt.Errorf("broker for agent %q not found", meta.AgentID)
	}
	if err := broker.Resolve(reqID, decision); err != nil {
		return err
	}
	c.mu.Lock()
	delete(c.permMeta, reqID)
	c.mu.Unlock()

	_ = c.store.RecordPermissionDecision(context.Background(), store.PermissionDecisionRecord{
		ID:         reqID,
		RunID:      meta.RunID,
		AgentID:    meta.AgentID,
		ToolClass:  meta.ToolClass,
		TargetPath: meta.TargetPath,
		Decision:   string(decision),
	})
	return nil
}

// CancelRun cancels all worker contexts and closes the Windows Job Object.
func (c *Coordinator) CancelRun(runID string) error {
	c.mu.Lock()
	ar, ok := c.runs[runID]
	c.mu.Unlock()
	if !ok {
		return fmt.Errorf("run %q not found", runID)
	}

	ar.cancel()
	if ar.job != nil {
		_ = ar.job.Close()
	}
	return nil
}

// ApplyWorkerDiff applies a worker's worktree patch onto the target repository.
func (c *Coordinator) ApplyWorkerDiff(ctx context.Context, runID, agentID string) error {
	c.mu.Lock()
	ar, ok := c.runs[runID]
	c.mu.Unlock()
	if !ok {
		return fmt.Errorf("run %q not found", runID)
	}

	ar.mu.Lock()
	wtPath := ar.worktrees[agentID]
	baseRef := ar.baseRef
	repoDir := ar.repoDir
	ar.mu.Unlock()

	if wtPath == "" {
		return fmt.Errorf("worktree for agent %q not found", agentID)
	}
	return worktree.ApplyWorkerDiff(ctx, repoDir, wtPath, baseRef)
}

// CleanupWorktrees removes all worktrees created for runID.
func (c *Coordinator) CleanupWorktrees(ctx context.Context, runID string) error {
	c.mu.Lock()
	ar, ok := c.runs[runID]
	c.mu.Unlock()
	if !ok {
		return fmt.Errorf("run %q not found", runID)
	}

	ar.mu.Lock()
	repoDir := ar.repoDir
	paths := make([]string, 0, len(ar.worktrees))
	for _, p := range ar.worktrees {
		paths = append(paths, p)
	}
	ar.mu.Unlock()

	for _, p := range paths {
		if err := c.wtMgr.RemoveWorktree(ctx, repoDir, p); err != nil {
			return err
		}
	}
	return nil
}

// DetectOverlaps returns sorted file paths modified by 2 or more workers.
func DetectOverlaps(diffsByAgent map[string][]worktree.FileDiff) []string {
	counts := make(map[string]int)
	for _, diffs := range diffsByAgent {
		seen := make(map[string]bool)
		for _, d := range diffs {
			if !seen[d.FilePath] {
				seen[d.FilePath] = true
				counts[d.FilePath]++
			}
		}
	}
	var overlaps []string
	for path, n := range counts {
		if n >= 2 {
			overlaps = append(overlaps, path)
		}
	}
	sort.Strings(overlaps)
	return overlaps
}

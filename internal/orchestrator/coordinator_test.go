package orchestrator

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"kabin/internal/acp"
	"kabin/internal/store"
	"kabin/internal/worktree"
)

type recordingEmitter struct {
	mu     sync.Mutex
	events []string
	snaps  []TelemetrySnapshot
}

func TestCodingEntryPointsRejectUnverifiedFullAccess(t *testing.T) {
	var c Coordinator
	ctx := context.Background()
	_, convErr := c.SendPrompt(ctx, SendPromptReq{Prompt: "Inspect the repo", CapabilityPreset: "full_access"})
	_, runErr := c.StartRun(ctx, RunSpec{CapabilityPreset: "full_access"})
	for _, err := range []error{convErr, runErr} {
		if err == nil || !strings.Contains(err.Error(), "full access is not verified") {
			t.Fatalf("expected unsupported full access, got %v", err)
		}
	}
}

func (r *recordingEmitter) Emit(eventName string, payload any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, eventName)
	if snap, ok := payload.(TelemetrySnapshot); ok {
		r.snaps = append(r.snaps, snap)
	}
}

type mockWorkerRunner struct {
	editFile string
	content  string
	block    bool
}

type failOnceWorker struct {
	mu    sync.Mutex
	calls map[string]int
}

func (f *failOnceWorker) RunWorker(_ context.Context, _ string, spec WorkerSpec, _ string, cb WorkerCallbacks) error {
	f.mu.Lock()
	f.calls[spec.CLIID]++
	first := f.calls[spec.CLIID] == 1
	f.mu.Unlock()
	if spec.CLIID == "codex" && first {
		return errors.New("connection unavailable")
	}
	cb.OnStream("acp_update", `{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Worker finished"}}`)
	return nil
}

func (m *mockWorkerRunner) RunWorker(ctx context.Context, _ string, spec WorkerSpec, wtPath string, cb WorkerCallbacks) error {
	cb.OnStatus("Coding", "write_file")
	cb.OnStream("message", `{"text":"working"}`)

	if m.block {
		<-ctx.Done()
		return ctx.Err()
	}

	target := filepath.Join(wtPath, m.editFile)
	if err := os.WriteFile(target, []byte(m.content), 0o644); err != nil {
		return err
	}
	return nil
}

func initTempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@kabin.local"},
		{"config", "user.name", "Kabin Test"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "shared.go"), []byte("package main\n"), 0o644)
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "init"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	return dir
}

func TestCoordinatorMaxWorkersAndOverlapDetection(t *testing.T) {
	repoDir := initTempRepo(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	wtMgr, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("worktree.NewManager: %v", err)
	}

	emitter := &recordingEmitter{}
	runner := &mockWorkerRunner{editFile: "shared.go", content: "package main\n// updated\n"}
	coord := NewCoordinator(st, wtMgr, nil, emitter, runner)
	defer coord.Close()

	// 1. Enforce max 4 parallel workers.
	_, err = coord.StartRun(context.Background(), RunSpec{
		RepoDir: repoDir,
		Workers: []WorkerSpec{
			{AgentID: "a1", CLIID: "gemini", Prompt: "1"},
			{AgentID: "a2", CLIID: "gemini", Prompt: "2"},
			{AgentID: "a3", CLIID: "gemini", Prompt: "3"},
			{AgentID: "a4", CLIID: "gemini", Prompt: "4"},
			{AgentID: "a5", CLIID: "gemini", Prompt: "5"},
		},
	})
	if err == nil {
		t.Fatal("expected error when exceeding 4 parallel workers")
	}

	// 2. Run 2 workers modifying shared.go and verify OverlapCheck detects it.
	runID, err := coord.StartRun(context.Background(), RunSpec{
		RepoDir:          repoDir,
		CapabilityPreset: acp.PresetWorktreeEdits,
		Workers: []WorkerSpec{
			{AgentID: "a1", CLIID: "gemini", Prompt: "edit 1"},
			{AgentID: "a2", CLIID: "claude", Prompt: "edit 2"},
		},
	})
	if err != nil {
		t.Fatalf("StartRun: %v", err)
	}

	deadline := time.Now().Add(5 * time.Second)
	var ready bool
	for time.Now().Before(deadline) {
		emitter.mu.Lock()
		for _, snap := range emitter.snaps {
			if snap.RunID == runID && snap.RunStatus == string(RunReadyForApply) {
				if len(snap.OverlappingFiles) != 1 || snap.OverlappingFiles[0] != "shared.go" {
					emitter.mu.Unlock()
					t.Fatalf("expected overlap on shared.go, got %v", snap.OverlappingFiles)
				}
				ready = true
				break
			}
		}
		emitter.mu.Unlock()
		if ready {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !ready {
		t.Fatal("timed out waiting for RunReadyForApply with overlap detection")
	}

	if err := coord.CleanupWorktrees(context.Background(), runID); err != nil {
		t.Fatalf("CleanupWorktrees: %v", err)
	}
}

func TestBatcherChangeDrivenOnly(t *testing.T) {
	emitter := &recordingEmitter{}
	b := NewBatcher(emitter)
	defer b.Close()

	// No MarkDirty calls -> 0 emissions even after 250ms.
	time.Sleep(250 * time.Millisecond)
	emitter.mu.Lock()
	countIdle := len(emitter.snaps)
	emitter.mu.Unlock()
	if countIdle != 0 {
		t.Fatalf("expected 0 telemetry emissions when idle, got %d", countIdle)
	}

	b.MarkDirty(TelemetrySnapshot{RunID: "r1", RunStatus: "WaitingWorkers"})
	time.Sleep(150 * time.Millisecond)
	emitter.mu.Lock()
	countDirty := len(emitter.snaps)
	emitter.mu.Unlock()
	if countDirty != 1 {
		t.Fatalf("expected 1 telemetry emission after MarkDirty, got %d", countDirty)
	}
}

func TestPersistentConversationFollowUpAndApply(t *testing.T) {
	repoDir := initTempRepo(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "conv.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	defer st.Close()

	if err := st.UpsertProject(context.Background(), store.ProjectRecord{
		ID:      "proj-1",
		Name:    "repo",
		RepoDir: repoDir,
		Pinned:  true,
	}); err != nil {
		t.Fatalf("UpsertProject: %v", err)
	}

	wtMgr, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatalf("worktree.NewManager: %v", err)
	}

	emitter := &recordingEmitter{}
	runner := &mockWorkerRunner{editFile: "shared.go", content: "package main\n// multi-turn edit\n"}
	coord := NewCoordinator(st, wtMgr, nil, emitter, runner)
	defer func() { coord.Close() }()

	// Turn 1: creates conversation + worktree.
	res1, err := coord.SendPrompt(context.Background(), SendPromptReq{
		ProjectID:        "proj-1",
		RepoDir:          repoDir,
		Mode:             ModeSingle,
		CLIIDs:           []string{"gemini"},
		CapabilityPreset: acp.PresetWorktreeEdits,
		Prompt:           "first turn",
	})
	if err != nil {
		t.Fatalf("SendPrompt turn 1: %v", err)
	}
	time.Sleep(300 * time.Millisecond)

	coord.Close()
	coord = NewCoordinator(st, wtMgr, nil, emitter, runner)
	// Turn 2 restores the same conversation and worktree after a restart.
	res2, err := coord.SendPrompt(context.Background(), SendPromptReq{
		ConversationID: res1.ConversationID,
		Prompt:         "second turn",
	})
	if err != nil {
		t.Fatalf("SendPrompt turn 2: %v", err)
	}
	if res2.ConversationID != res1.ConversationID {
		t.Fatalf("expected same conversationId %q, got %q", res1.ConversationID, res2.ConversationID)
	}
	time.Sleep(400 * time.Millisecond)

	if err := coord.ApplyConversation(context.Background(), res1.ConversationID); err != nil {
		t.Fatalf("ApplyConversation: %v", err)
	}
	applied, _ := os.ReadFile(filepath.Join(repoDir, "shared.go"))
	if !strings.Contains(string(applied), "// multi-turn edit") {
		t.Fatalf("expected applied content in repoDir, got %q", string(applied))
	}
	if coord.CanContinueConversation(res1.ConversationID) {
		t.Fatal("an applied conversation should no longer accept follow-ups")
	}
	if _, err := coord.SendPrompt(context.Background(), SendPromptReq{
		ConversationID: res1.ConversationID,
		RepoDir:        repoDir,
		CLIIDs:         []string{"gemini"},
		Prompt:         "stale follow-up",
	}); err == nil {
		t.Fatal("an old conversation ID must not silently start a new conversation")
	}
}

func TestConversationRetryKeepsSuccessfulFanoutWorker(t *testing.T) {
	ctx := context.Background()
	repoDir := initTempRepo(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertProject(ctx, store.ProjectRecord{ID: "proj-1", Name: "repo", RepoDir: repoDir, Pinned: true}); err != nil {
		t.Fatal(err)
	}
	worktrees, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &failOnceWorker{calls: make(map[string]int)}
	coord := NewCoordinator(st, worktrees, nil, nil, runner)
	defer coord.Close()
	wait := func(turn SendPromptResult, status RunStatus) store.ChatPage {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			page, err := st.ChatHistory(ctx, turn.ConversationID, 0, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Turns) > 0 && page.Turns[0].RunID == turn.RunID && page.Turns[0].Status == string(status) {
				return page
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("run %s did not finish with status %s", turn.RunID, status)
		return store.ChatPage{}
	}
	first, err := coord.SendPrompt(ctx, SendPromptReq{ProjectID: "proj-1", RepoDir: repoDir, CLIIDs: []string{"gemini", "codex"}, Prompt: "check"})
	if err != nil {
		t.Fatal(err)
	}
	wait(first, RunFailed)
	retry, err := coord.SendPrompt(ctx, SendPromptReq{ConversationID: first.ConversationID, RetryRunID: first.RunID, Prompt: "check"})
	if err != nil {
		t.Fatal(err)
	}
	page := wait(retry, RunReadyForApply)
	if len(page.Turns) != 2 || len(page.Turns[0].Replies) != 1 || page.Turns[0].Replies[0].CLIID != "codex" ||
		len(page.Turns[1].Replies) != 2 || page.Turns[0].Replies[0].Text != "Worker finished" {
		t.Fatalf("unexpected retry history: %+v", page)
	}
}

func TestSingleModeCLISwitchPreservesWorktreeAndRestores(t *testing.T) {
	ctx := context.Background()
	repoDir := t.TempDir()
	for _, args := range [][]string{
		{"init"},
		{"config", "user.email", "test@kabin.local"},
		{"config", "user.name", "Test"},
		{"commit", "--allow-empty", "-m", "init"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repoDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "kabin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.UpsertProject(ctx, store.ProjectRecord{ID: "proj-1", Name: "repo", RepoDir: repoDir, Pinned: true}); err != nil {
		t.Fatal(err)
	}
	worktrees, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &mockWorkerRunner{editFile: "note.txt", content: "hello"}
	coord := NewCoordinator(st, worktrees, nil, nil, runner)
	defer coord.Close()

	waitDone := func(turn SendPromptResult) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
			page, err := st.ChatHistory(ctx, turn.ConversationID, 0, 10)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Turns) > 0 && page.Turns[0].RunID == turn.RunID && page.Turns[0].Status == string(RunReadyForApply) {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("run %s did not complete", turn.RunID)
	}

	first, err := coord.SendPrompt(ctx, SendPromptReq{
		ProjectID: "proj-1", RepoDir: repoDir, Mode: ModeSingle,
		CLIIDs: []string{"codex"}, Prompt: "turn 1",
	})
	if err != nil {
		t.Fatal(err)
	}
	waitDone(first)

	second, err := coord.SendPrompt(ctx, SendPromptReq{
		ConversationID: first.ConversationID, Mode: ModeSingle,
		CLIIDs: []string{"claude"}, Prompt: "turn 2",
	})
	if err != nil {
		t.Fatal(err)
	}
	waitDone(second)

	// Simulate app restart by restoring conversation in a fresh Coordinator.
	coord2 := NewCoordinator(st, worktrees, nil, nil, runner)
	defer coord2.Close()
	restored, err := coord2.restoreConversation(ctx, first.ConversationID)
	if err != nil {
		t.Fatalf("restoreConversation after CLI switch: %v", err)
	}
	if len(restored.cliIDs) != 1 || restored.cliIDs[0] != "claude" {
		t.Fatalf("expected latest cliID claude, got %v", restored.cliIDs)
	}
	if restored.worktrees["primary"] == "" {
		t.Fatal("expected primary worktree binding to be preserved")
	}
	resumedPrompt, err := coord2.resumePrompt(ctx, first.ConversationID, "run-new", "claude-1", ModeSingle, "turn 3")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resumedPrompt, "turn 1") && !strings.Contains(resumedPrompt, "turn 3") {
		t.Fatalf("expected ModeSingle resumePrompt to include prompt, got: %s", resumedPrompt)
	}
}

func TestGeneralChatSendRestoreAndDelete(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "kabin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	worktrees, err := worktree.NewManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &mockWorkerRunner{editFile: "scratch.txt", content: "hi"}
	coord := NewCoordinator(st, worktrees, nil, nil, runner)
	defer coord.Close()

	turn, err := coord.SendPrompt(ctx, SendPromptReq{
		RepoDir: "", Mode: ModeSingle, CLIIDs: []string{"codex"}, Prompt: "hello general",
	})
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		page, err := st.ChatHistory(ctx, turn.ConversationID, 0, 10)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Turns) > 0 && page.Turns[0].Status == string(RunReadyForApply) {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	coord2 := NewCoordinator(st, worktrees, nil, nil, runner)
	defer coord2.Close()
	restored, err := coord2.restoreConversation(ctx, turn.ConversationID)
	if err != nil {
		t.Fatalf("restoreConversation general chat: %v", err)
	}
	if restored.repoDir != "" || restored.worktrees["primary"] == "" {
		t.Fatalf("unexpected general chat state: %+v", restored)
	}
	if err := coord2.DeleteConversation(ctx, turn.ConversationID); err != nil {
		t.Fatalf("DeleteConversation: %v", err)
	}
	if list, err := st.ListConversations(ctx, ""); err != nil || len(list) != 0 {
		t.Fatalf("expected 0 conversations after delete, got %+v, %v", list, err)
	}
}

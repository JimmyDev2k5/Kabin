package store

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestSQLiteStoreConcurrentWritesAndPagination(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "kabin_test.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.CreateRun(ctx, RunRecord{
		ID:      "run-1",
		RepoDir: `e:\Kabin`,
		BaseRef: "refs/kabin/base/run-1",
		Status:  "running",
	}); err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	if err := st.CreateAgentSession(ctx, AgentSessionRecord{
		ID:           "agent-1",
		RunID:        "run-1",
		CLIID:        "gemini",
		WorktreePath: `C:\wt\a1`,
		BranchName:   "kabin/run-1/agent-1",
		Status:       "coding",
		Prompt:       "implement feature",
	}); err != nil {
		t.Fatalf("CreateAgentSession: %v", err)
	}

	const workers = 8
	const perWorker = 5
	var wg sync.WaitGroup
	errs := make(chan error, workers*perWorker)

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerIdx int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				_, err := st.AppendAuditEvent(ctx, AuditEvent{
					RunID:       "run-1",
					AgentID:     "agent-1",
					Kind:        "stream",
					PayloadJSON: fmt.Sprintf(`{"w":%d,"i":%d,"key":"sk-1234567890abcdef1234"}`, workerIdx, i),
				})
				if err != nil {
					errs <- err
				}
			}
		}(w)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent AppendAuditEvent failed: %v", err)
	}

	page1, err := st.GetRunAudit(ctx, "run-1", 0, 15)
	if err != nil {
		t.Fatalf("GetRunAudit page1: %v", err)
	}
	if len(page1.Events) != 15 || !page1.HasMore {
		t.Fatalf("expected 15 events with HasMore=true, got %d (HasMore=%v)", len(page1.Events), page1.HasMore)
	}
	if strings.Contains(page1.Events[0].PayloadJSON, "sk-1234567890") {
		t.Fatalf("expected secret to be redacted, got %s", page1.Events[0].PayloadJSON)
	}

	page2, err := st.GetRunAudit(ctx, "run-1", page1.NextCursor, 100)
	if err != nil {
		t.Fatalf("GetRunAudit page2: %v", err)
	}
	if len(page2.Events) != workers*perWorker-15 || page2.HasMore {
		t.Fatalf("expected %d remaining events with HasMore=false, got %d (HasMore=%v)",
			workers*perWorker-15, len(page2.Events), page2.HasMore)
	}
}

func TestUpsertFileDiffTruncationAndPermissionRecord(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "kabin_diff.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.CreateRun(ctx, RunRecord{
		ID:      "run-2",
		RepoDir: `e:\Kabin`,
		BaseRef: "HEAD",
		Status:  "running",
	}); err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	oversized := strings.Repeat("a", maxDiffBytes+100)
	if err := st.UpsertFileDiff(ctx, FileDiffRecord{
		RunID:    "run-2",
		AgentID:  "agent-1",
		FilePath: "big.txt",
		Status:   "M",
		Patch:    oversized,
	}); err != nil {
		t.Fatalf("UpsertFileDiff: %v", err)
	}

	if err := st.RecordPermissionDecision(ctx, PermissionDecisionRecord{
		ID:         "perm-1",
		RunID:      "run-2",
		AgentID:    "agent-1",
		ToolClass:  "file_write",
		TargetPath: "big.txt",
		Decision:   "AllowOnce",
	}); err != nil {
		t.Fatalf("RecordPermissionDecision: %v", err)
	}
}

package main

import (
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kabin/internal/acp"
	"kabin/internal/drivers"
	"kabin/internal/orchestrator"
	"kabin/internal/store"
	"kabin/internal/winproc"
	"kabin/internal/worktree"
)

type wailsEmitter struct {
	ctx context.Context
}

func (w *wailsEmitter) Emit(eventName string, payload any) {
	if w.ctx != nil {
		runtime.EventsEmit(w.ctx, eventName, payload)
	}
}

// App holds the application lifecycle, backend services, and Wails-bound methods.
type App struct {
	ctx     context.Context
	store   *store.SQLiteStore
	drivers *drivers.Manager
	wtMgr   *worktree.Manager
	coord   *orchestrator.Coordinator
	emitter *wailsEmitter
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{
		emitter: &wailsEmitter{},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.emitter.ctx = ctx

	dbPath, err := store.DefaultDBPath()
	if err == nil {
		if st, openErr := store.Open(dbPath); openErr == nil {
			a.store = st
		}
	}
	if drv, err := drivers.NewManager("", nil); err == nil {
		a.drivers = drv
	}
	if wt, err := worktree.NewManager(""); err == nil {
		a.wtMgr = wt
		_ = wt.PruneOrphans(ctx, "", map[string]bool{})
	}
	if a.store != nil && a.wtMgr != nil && a.drivers != nil {
		a.coord = orchestrator.NewCoordinator(a.store, a.wtMgr, a.drivers, a.emitter, nil)
	}
}

func (a *App) shutdown(_ context.Context) {
	if a.coord != nil {
		a.coord.Close()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

// DiscoverCLIs scans PATH and probes supported subscription CLIs.
func (a *App) DiscoverCLIs() ([]drivers.CLIStatus, error) {
	if a.drivers == nil {
		return nil, fmt.Errorf("drivers manager not initialized")
	}
	return a.drivers.DiscoverCLIs(a.ctx), nil
}

// InstallAdapter installs a pinned npm ACP adapter into %LOCALAPPDATA%\Kabin\adapters.
func (a *App) InstallAdapter(id string) error {
	if a.drivers == nil {
		return fmt.Errorf("drivers manager not initialized")
	}
	job, err := winproc.NewProcessGroup()
	if err != nil {
		return err
	}
	defer job.Close()
	return a.drivers.InstallAdapter(a.ctx, id, job)
}

// StartRun launches a Fan-Out parallel run across isolated worktrees.
func (a *App) StartRun(spec orchestrator.RunSpec) (string, error) {
	if a.coord == nil {
		return "", fmt.Errorf("coordinator not initialized")
	}
	return a.coord.StartRun(a.ctx, spec)
}

// CancelRun terminates all worker processes for runID.
func (a *App) CancelRun(runID string) error {
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.CancelRun(runID)
}

// RespondPermission forwards a user's permission decision to the waiting agent.
func (a *App) RespondPermission(reqID string, decision acp.PermissionDecision) error {
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.RespondPermission(reqID, decision)
}

// GetRunAudit returns cursor-paginated audit events for runID.
func (a *App) GetRunAudit(runID string, cursor int64, limit int) (store.AuditPage, error) {
	if a.store == nil {
		return store.AuditPage{}, fmt.Errorf("store not initialized")
	}
	return a.store.GetRunAudit(a.ctx, runID, cursor, limit)
}

// ApplyWorkerDiff applies a worker's worktree patch onto the target repository.
func (a *App) ApplyWorkerDiff(runID string, agentID string) error {
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.ApplyWorkerDiff(a.ctx, runID, agentID)
}

// CleanupWorktrees removes temporary worktrees for runID.
func (a *App) CleanupWorktrees(runID string) error {
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.CleanupWorktrees(a.ctx, runID)
}

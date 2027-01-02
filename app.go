package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kabin/internal/acp"
	"kabin/internal/browseruse"
	"kabin/internal/browseruse/chromehost"
	"kabin/internal/computeruse"
	"kabin/internal/computeruse/helper"
	"kabin/internal/computeruse/probe"
	"kabin/internal/contentdemo"
	"kabin/internal/control"
	"kabin/internal/drivers"
	"kabin/internal/orchestrator"
	"kabin/internal/store"
	"kabin/internal/stt"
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
	screenMu     sync.Mutex
	captureMu    sync.Mutex
	screenLimit  int64
	suggestions  *suggestionJob
	guideJob     *suggestionJob
	computer     *computeruse.Service
	miniStop     func()
	desktopAgent helper.Device
	publisher    *os.File
	startupErr   error
	ctx          context.Context
	store        *store.SQLiteStore
	drivers      *drivers.Manager
	wtMgr        *worktree.Manager
	coord        *orchestrator.Coordinator
	content      *contentdemo.Service
	browser      *browseruse.Desktop
	stt          *stt.Service
	emitter      *wailsEmitter
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{
		emitter: &wailsEmitter{},
	}
}

func (a *App) initChatProbe(dir string, db *store.SQLiteStore, manager *drivers.Manager) (*computeruse.Service, probe.ChatAPI) {
	a.store, a.drivers = db, manager
	a.initComputer(dir, control.Open(db, dir))
	return a.computer, a
}

func (a *App) setContext(ctx context.Context) {
	a.ctx = ctx
	a.emitter.ctx = ctx
}

func (a *App) startup(ctx context.Context) {
	a.setContext(ctx)
	if probe.StartPanel(ctx) {
		return
	}
	dbPath, err := store.DefaultDBPath()
	if err == nil {
		a.publisher, err = control.Lock(dbPath)
	}
	if err != nil {
		a.startupErr = err
		return
	}
	a.store, err = store.Open(dbPath)
	if err != nil {
		a.startupErr = err
		return
	}
	if drv, err := drivers.NewManager("", nil); err == nil {
		a.drivers = drv
	}
	if wt, err := worktree.NewManager(""); err == nil {
		a.wtMgr = wt
		if a.store != nil {
			if keep, listErr := a.store.ListActiveWorktreePaths(ctx); listErr == nil {
				_ = wt.PruneOrphans(ctx, "", keep)
			}
		}
	}
	if a.store != nil && a.wtMgr != nil && a.drivers != nil {
		a.coord = orchestrator.NewCoordinator(a.store, a.wtMgr, a.drivers, a.emitter, nil)
		a.content = contentdemo.New(a.store, a.coord.AskContentDemo)
	}
	if a.store != nil && a.drivers != nil {
		dir := filepath.Dir(dbPath)
		gate := control.Open(a.store, dir)
		if err := a.store.InterruptComputer(ctx); err != nil {
			a.startupErr = err
			return
		}
		if control.Login() != 0 {
			if err := chromehost.Refresh(filepath.Join(dir, "browser-host")); err != nil {
				runtime.LogWarning(ctx, "Could not refresh the Kabin Chrome host: "+err.Error())
			}
			a.browser, _ = browseruse.NewDesktop(a.store, a.drivers, gate)
		}
		a.initComputer(dir, gate)
		a.initMini()
	}
	a.stt = stt.NewService(resolveSTTDir())
}

func resolveSTTDir() string {
	if goruntime.GOOS == "darwin" {
		// The app bundle can move. Keep Python and the model outside it.
		if cfg, err := os.UserConfigDir(); err == nil {
			return filepath.Join(cfg, "Kabin", "Kabin-Speech-To-Text")
		}
		return ""
	}
	if cwd, err := os.Getwd(); err == nil {
		candidate := filepath.Join(cwd, "Kabin-Speech-To-Text")
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			return candidate
		}
	}
	if exe, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(exe), "Kabin-Speech-To-Text")
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			return candidate
		}
	}
	return ""
}

func (a *App) shutdown(_ context.Context) {
	if a.miniStop != nil {
		a.miniStop()
	}
	a.CancelScreenSuggestions("")
	a.CancelVisualGuide("")
	if a.publisher != nil {
		defer a.publisher.Close()
	}
	if a.computer != nil {
		a.computer.StopFor("")
		a.desktopAgent.Shutdown()
	}
	if a.stt != nil {
		a.stt.Close()
	}
	if a.browser != nil {
		a.browser.Close()
	}
	if a.content != nil {
		a.content.Close()
	}
	if a.coord != nil {
		a.coord.Close()
	}
	if a.store != nil {
		_ = a.store.Close()
	}
}

// GetSTTConfig lazily starts Kabin-Speech-To-Text and returns WebSocket connection info.
func (a *App) GetSTTConfig() stt.Config {
	if a.stt == nil {
		return stt.Config{Ready: false, Error: "Dịch vụ Speech-to-Text chưa được khởi tạo."}
	}
	return a.stt.EnsureRunning(a.ctx)
}

func (a *App) GetContentDemo() (*contentdemo.Run, error) {
	if a.content == nil {
		return nil, fmt.Errorf("content demo not initialized")
	}
	return a.content.Latest()
}

func (a *App) StartContentDemo(topic string) (contentdemo.Run, error) {
	if a.content == nil {
		return contentdemo.Run{}, fmt.Errorf("content demo not initialized")
	}
	return a.content.Start(topic)
}

func (a *App) CancelContentDemo(id string) {
	if a.content != nil {
		a.content.Cancel(id)
	}
}

func (a *App) ListAgentProfiles(roomID string) ([]store.OfficeAgentProfile, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.ListAgentProfiles(a.ctx, roomID)
}

func (a *App) SaveAgentProfile(roomID string, profile store.AgentProfile, assigned bool) (store.OfficeAgentProfile, error) {
	if a.store == nil || a.drivers == nil {
		return store.OfficeAgentProfile{}, fmt.Errorf("agents not initialized")
	}
	if _, found := a.drivers.FindSpec(profile.CLIID); !found {
		return store.OfficeAgentProfile{}, fmt.Errorf("unknown ACP provider")
	}
	return a.store.SaveAgentProfile(a.ctx, roomID, profile, assigned)
}

func (a *App) SetOfficeAgent(roomID, profileID string, assigned bool) error {
	if a.store == nil {
		return fmt.Errorf("store not initialized")
	}
	return a.store.SetOfficeAgent(a.ctx, roomID, profileID, assigned)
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

// UpdateAgent updates an installed CLI with its provider's updater.
func (a *App) UpdateAgent(id string) error {
	if a.drivers == nil {
		return fmt.Errorf("drivers manager not initialized")
	}
	update := func() error {
		job, err := winproc.NewProcessGroup()
		if err != nil {
			return err
		}
		defer job.Close()
		return a.drivers.UpdateCLI(a.ctx, id, job)
	}
	if a.coord != nil {
		return a.coord.UpdateAgent(id, update)
	}
	return update()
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

// ListRunDiffs returns saved patch metadata for live or historical runs.
func (a *App) ListRunDiffs(runID, agentID string, after int64) (store.FileDiffPage, error) {
	if a.store == nil {
		return store.FileDiffPage{}, fmt.Errorf("store is not initialized")
	}
	return a.store.ListRunDiffs(a.ctx, runID, agentID, after)
}

// GetRunDiff returns a recorded patch without touching the worktree.
func (a *App) GetRunDiff(runID string, diffID int64) (string, error) {
	if a.store == nil {
		return "", fmt.Errorf("store is not initialized")
	}
	return a.store.GetRunDiff(a.ctx, runID, diffID)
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

// SelectRepoDir opens a native folder picker dialog for selecting a git repository.
func (a *App) SelectRepoDir() (string, error) {
	return a.SelectRepoDirForLanguage("en")
}

// SelectRepoDirForLanguage localizes the app's caption on the native folder picker.
func (a *App) SelectRepoDirForLanguage(locale string) (string, error) {
	title := "Select Git Repository Folder"
	if locale == "vi" {
		title = "Chọn thư mục kho Git"
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
	})
}

// ListProjects returns pinned workspace repositories.
func (a *App) ListProjects() ([]store.ProjectRecord, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.ListProjects(a.ctx)
}

// PinProject registers or updates a repository in the Projects sidebar.
func (a *App) PinProject(repoDir string) (store.ProjectRecord, error) {
	if a.store == nil {
		return store.ProjectRecord{}, fmt.Errorf("store not initialized")
	}
	proj := store.ProjectRecord{
		ID:           fmt.Sprintf("proj-%d", time.Now().UnixNano()),
		Name:         filepath.Base(repoDir),
		RepoDir:      repoDir,
		Pinned:       true,
		LastOpenedAt: time.Now().UnixMilli(),
	}
	if err := a.store.UpsertProject(a.ctx, proj); err != nil {
		return store.ProjectRecord{}, err
	}
	return proj, nil
}

// ListConversations returns conversations for projectID (or all if empty).
func (a *App) ListConversations(projectID string) ([]store.ConversationRecord, error) {
	if a.startupErr != nil {
		return nil, a.startupErr
	}
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	conversations, err := a.store.ListConversations(a.ctx, projectID)
	if err != nil {
		return nil, err
	}
	// Keep the saved titles available if a legacy history cannot be read.
	_ = a.store.SessionLabels(a.ctx, conversations)
	for i := range conversations {
		conv := &conversations[i]
		conv.CanContinue = conv.Status == "active" && a.coord != nil
	}
	return conversations, nil
}

// GetChatHistory returns locally saved user prompts and agent replies.
func (a *App) GetChatHistory(conversationID string, before int64) (store.ChatPage, error) {
	if a.store == nil {
		return store.ChatPage{}, fmt.Errorf("store not initialized")
	}
	page, err := a.store.ChatHistory(a.ctx, conversationID, before, 24)
	for i := range page.Turns {
		turn := &page.Turns[i]
		if turn.Status == string(orchestrator.RunWaitingWorkers) && (a.coord == nil || !a.coord.OwnsRun(turn.RunID)) &&
			(a.browser == nil || !a.browser.OwnsRun(turn.RunID)) && !a.computerRunning(turn.RunID) {
			turn.Status = "Interrupted"
		}
	}
	return page, err
}

// DispatchBrowserPrompt handles browser goals in the active conversation or a new General Chat.
func (a *App) DispatchBrowserPrompt(prompt string, preferredAgents []string, forceBrowser bool, conversationID string, autoApprove bool) (*browseruse.DesktopState, error) {
	request, routed := browseruse.RoutePromptWithOptions(prompt, forceBrowser)
	if !routed {
		return nil, nil
	}
	if a.browser == nil {
		return nil, fmt.Errorf("Kabin chưa khởi tạo được kết nối Chrome")
	}
	request.ConversationID = conversationID
	request.AutoApprove = autoApprove
	if a.store != nil {
		if cfg, err := a.store.GetDefaultACP(a.ctx); err == nil && cfg != nil {
			request.DefaultACP = cfg
		}
	}
	task, err := a.browser.Start(request, preferredAgents)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// ResolveBrowserPermission resolves a paused Tier 1 confirmation action from Chat.
func (a *App) ResolveBrowserPermission(id, decision string) error {
	if a.browser == nil {
		return fmt.Errorf("Kabin chưa kết nối Chrome")
	}
	return a.browser.ResolveBrowserPermission(id, decision)
}

func (a *App) GetBrowserTask() *browseruse.DesktopState {
	if a.browser == nil {
		return nil
	}
	return a.browser.Snapshot()
}

func (a *App) StopBrowserTask(id string) {
	if a.browser != nil {
		a.browser.Stop(id)
	}
}

func (a *App) ShowBrowserPermission(id string) error {
	if a.browser == nil {
		return fmt.Errorf("Kabin chưa kết nối Chrome")
	}
	return a.browser.ShowPermission(id)
}

// GetChatAttachmentPreviews returns the saved previews for a chat turn.
func (a *App) GetChatAttachmentPreviews(runID string) ([]store.AttachmentPreview, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.GetAttachmentPreviews(a.ctx, runID)
}

// GetChatGeneratedFilePreview returns the saved preview of one result in Chat.
func (a *App) GetChatGeneratedFilePreview(runID, agentID string, id int) (store.GeneratedFilePreview, error) {
	if a.store == nil {
		return store.GeneratedFilePreview{}, fmt.Errorf("store not initialized")
	}
	return a.store.GetGeneratedFilePreview(a.ctx, runID, agentID, id)
}

// GetLatestBrowserChatUpdate discovers an image saved by the desktop publisher.
func (a *App) GetLatestBrowserChatUpdate() (*store.BrowserChatUpdate, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.LatestBrowserChatUpdate(a.ctx)
}

// SendPrompt starts a conversation or sends a follow-up prompt into an active one.
func (a *App) SendPrompt(req orchestrator.SendPromptReq) (orchestrator.SendPromptResult, error) {
	if a.coord == nil {
		return orchestrator.SendPromptResult{}, fmt.Errorf("coordinator not initialized")
	}
	return a.coord.SendPrompt(a.ctx, req)
}

// GetAgentPromptOptions returns the model and effort options advertised by the installed agent.
func (a *App) GetAgentPromptOptions(cliID, model string) (acp.PromptOptions, error) {
	if a.coord == nil {
		return acp.PromptOptions{}, fmt.Errorf("coordinator not initialized")
	}
	return a.coord.ProbePromptOptions(a.ctx, cliID, model)
}

// ApplyConversation applies all worker diffs for convID and cleans up its worktrees.
func (a *App) ApplyConversation(convID string) error {
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.ApplyConversation(a.ctx, convID)
}

// GetDefaultACP returns the user's saved default ACP configuration.
func (a *App) GetDefaultACP() (*store.DefaultACPConfig, error) {
	if a.store == nil {
		return nil, fmt.Errorf("store not initialized")
	}
	return a.store.GetDefaultACP(a.ctx)
}

// SetDefaultACP saves the user's default ACP configuration.
func (a *App) SetDefaultACP(cfg store.DefaultACPConfig) error {
	if a.store == nil {
		return fmt.Errorf("store not initialized")
	}
	return a.store.SetDefaultACP(a.ctx, cfg)
}

// RenameConversation updates the title of convID without altering its messages or context.
func (a *App) RenameConversation(convID, title string) error {
	if a.store == nil {
		return fmt.Errorf("store not initialized")
	}
	return a.store.RenameConversation(a.ctx, convID, title)
}

// DeleteConversation stops active turns/browser runs and deletes convID from history.
func (a *App) DeleteConversation(convID string) error {
	if a.computer != nil {
		a.computer.StopFor(convID)
	}
	if a.browser != nil {
		a.browser.StopForConversation(convID)
	}
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.DeleteConversation(a.ctx, convID)
}

// ClearAllChats stops all active runs and deletes all saved chat conversations.
func (a *App) ClearAllChats() error {
	if a.computer != nil {
		a.computer.StopFor("")
	}
	if a.browser != nil {
		a.browser.StopAll()
	}
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.ClearAllChats(a.ctx)
}

// CloseConversation terminates live ACP handles and removes worktrees for convID.
func (a *App) CloseConversation(convID string) error {
	if a.computer != nil {
		a.computer.StopFor(convID)
	}
	if a.coord == nil {
		return fmt.Errorf("coordinator not initialized")
	}
	return a.coord.CloseConversation(a.ctx, convID)
}

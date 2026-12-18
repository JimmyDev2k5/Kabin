package probe

// Opt-in diagnostic for the actual packaged Chat webview. The driver only
// selects the tool, types a synthetic prompt, clicks Send and observes the UI.
// The normal approval button is left to the user.
import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kabin/internal/computeruse"
	"kabin/internal/computeruse/helper"
	"kabin/internal/control"
	"kabin/internal/drivers"
	"kabin/internal/store"
)

//go:embed chat.js
var chatDriver string

const chatLine = "Xin chào từ ô Chat của Kabin – Hà Nội"
const chatGoal = "Bạn mở " + editor + " giúp mình, gõ đúng dòng “" + chatLine + "” vào vùng soạn thảo trống. Sau đó chuyển sang Calculator rồi quay lại đúng cửa sổ " + editor + " vừa nhập và dừng ở đó, đừng lưu nhé."

// ChatAPI keeps the verification path identical to the Wails bindings used by Chat.
type ChatAPI interface {
	GetComputerTask(string) *computeruse.Snapshot
	GetChatHistory(string, int64) (store.ChatPage, error)
}

type SetupChat func(string, *store.SQLiteStore, *drivers.Manager) (*computeruse.Service, ChatAPI)

// RunChat exercises the real Wails window with an isolated database and desktop service.
func RunChat(window *options.App, agent *helper.Device, setup SetupChat) error {
	// Use the normal single-instance lock but never open the user's database.
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		return err
	}
	lock, err := control.Lock(dbPath)
	if err != nil {
		return err
	}
	defer lock.Close()
	dir, err := os.MkdirTemp("", "kabin-chat-test-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	db, err := store.Open(filepath.Join(dir, "chat.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	manager, err := drivers.NewManager("", nil)
	if err != nil {
		return err
	}
	device := testDesktop{agent}
	defer device.Shutdown()
	ax, ready, err := device.Status()
	if err != nil {
		return err
	}
	fmt.Printf("Chat pid=%d helper=%q accessibility=%t ready=%t\n", os.Getpid(), helper.Name, ax, ready)
	if !ax {
		return errors.New("Kabin Computer Use chưa có quyền Trợ năng. Dùng --computer-use-request-access để yêu cầu từ đúng helper đã cài.")
	}
	if !ready {
		return errors.New("Kabin Computer Use chưa sẵn sàng. Hãy mở khóa và quay lại phiên desktop.")
	}
	s, api := setup(dir, db, manager)
	if err = grantTestApps(s, device); err != nil {
		return err
	}
	if s.Next != nil {
		if err = s.SetPreference("autoCodex", true); err != nil {
			return err
		}
		s.Next = checkedPlanner(device, s.Next, chatGoal, chatLine)
	}
	s.Live = checkedPlanner(device, s.Live, chatGoal, chatLine)
	window.Title = "Kabin · Chat · Kiểm thử"
	window.OnShutdown = func(context.Context) { s.StopFor("") }
	result := make(chan error, 1)
	var once sync.Once
	window.OnDomReady = func(ctx context.Context) {
		once.Do(func() {
			go func() {
				result <- watchChatTest(ctx, api, s.Gate)
				runtime.Quit(ctx)
			}()
		})
	}
	if err = wails.Run(window); err != nil {
		return err
	}
	select {
	case err = <-result:
		return err
	default:
		return context.Canceled
	}
}

func watchChatTest(ctx context.Context, api ChatAPI, gate *control.Gate) error {
	events := make(chan string, 10)
	off := runtime.EventsOn(ctx, "kabin:chat-test", func(data ...interface{}) {
		if len(data) == 1 {
			if stage, ok := data[0].(string); ok && len(stage) < 80 {
				select {
				case events <- stage:
				default:
				}
			}
		}
	})
	defer off()
	prompt, _ := json.Marshal(chatGoal)
	runtime.WindowExecJS(ctx, "("+chatDriver+")("+string(prompt)+")")
	tick := time.NewTicker(200 * time.Millisecond)
	defer tick.Stop()
	timeout := time.NewTimer(4 * time.Minute)
	defer timeout.Stop()
	var sent, preview, rendered bool
	last := -1
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout.C:
			return context.DeadlineExceeded
		case stage := <-events:
			fmt.Printf("Chat DOM: %q\n", stage)
			switch stage {
			case "sent":
				sent = true
			case "approval":
				preview = true
			case "reply":
				rendered = true
			default:
				if strings.HasPrefix(stage, "failed") {
					return errors.New(stage)
				}
			}
		case <-tick.C:
		}
		v := api.GetComputerTask("")
		if v == nil {
			continue
		}
		if v.Revision != last {
			fmt.Printf("phase=%s step=%d\n", v.Phase, v.Step)
			last = v.Revision
		}
		if v.Running {
			continue
		}
		if v.Phase != "Done" || !gate.Ready() {
			return fmt.Errorf("%s: %s", v.Phase, v.Message)
		}
		if !sent || !preview || !rendered {
			continue
		}
		page, err := api.GetChatHistory(v.Conversation, 0)
		if err != nil {
			return err
		}
		if len(page.Turns) != 1 {
			return errors.New("expected one Chat turn")
		}
		turn := page.Turns[0]
		if turn.Prompt != chatGoal || turn.RunID != v.ID || turn.Status != "Done" || len(turn.Replies) != 1 ||
			turn.Replies[0].Text != v.Message || !strings.Contains(v.Message, "Đã kiểm tra 4 bước.") {
			return errors.New("Chat history mismatch")
		}
		fmt.Println("PASS: prompt, live approval, four verified steps, rendered reply and saved Chat history")
		return nil
	}
}

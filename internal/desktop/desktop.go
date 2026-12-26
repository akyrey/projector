//go:build desktop

package desktop

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/akyrey/projector/internal/app"
	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/terminal"
	"github.com/akyrey/projector/internal/web"
	ui "github.com/akyrey/projector/web"
)

const (
	appID           = "io.github.akyrey.projector"
	appName         = "Projector"
	windowWidth     = 1280
	windowHeight    = 820
	windowMinWidth  = 820
	windowMinHeight = 520

	// shutdownTimeout bounds stopping runs on exit.
	shutdownTimeout = 10 * time.Second
)

// The Wails runtime script tells Go that the page is ready.
const (
	wailsRuntimePath = "/wails/runtime.js"
	wailsRuntimeTag  = `<script type="module" src="` + wailsRuntimePath + `"></script>`
)

// wailsRuntime serves only wailsRuntimePath (the bundled runtime script).
var wailsRuntime = application.BundledAssetFileServer(emptyFS{})

type emptyFS struct{}

func (emptyFS) Open(string) (fs.File, error) { return nil, fs.ErrNotExist }

// appIcon is the window and Dock icon when not running from the .app bundle
// (which has its own .icns). Rendered by `make icon`.
//
//go:embed appicon.png
var appIcon []byte

// shell runs the dashboard in a native window. It uses the same handler as
// `projector serve`; Wails hands it the web view's requests directly, so no
// port is opened.
type shell struct {
	app       *application.App
	version   string
	prefsPath string

	dashboard atomic.Pointer[web.Server]

	// quitConfirmed is set once the user agrees to stop the running commands.
	quitConfirmed atomic.Bool
	// asking is true while that question is on screen.
	asking atomic.Bool

	// notifier is nil when the system offers no notifications.
	notifier *notifications.NotificationService

	mu     sync.Mutex
	window *application.WebviewWindow
	// bounds is the window frame to remember at exit; nil until known.
	bounds *Bounds

	shutdownOnce sync.Once
}

// Run opens the window and returns when the app quits.
func Run(version string) error {
	logPath, err := LogPath()
	if err != nil {
		return err
	}
	logger, closeLog, err := OpenLog(logPath)
	if err != nil {
		return err
	}
	defer closeLog()

	s := &shell{version: version}
	s.app = application.New(application.Options{
		Name:        appName,
		Description: "Run project commands",
		Logger:      logger,
		Icon:        appIcon,
		ShouldQuit:  s.mayQuit,
		// Quitting may end the process inside Wails, so cleanup runs here
		// rather than only after Run returns.
		OnShutdown: s.shutdown,
		Assets:     application.AssetOptions{Handler: http.HandlerFunc(s.serveHTTP)},
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux:      application.LinuxOptions{ProgramName: "projector"},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               appID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { s.showWindow() },
		},
	})
	s.app.Menu.Set(s.menu())
	s.app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		go s.start() // dialogs block, so start outside the event callback
	})

	err = s.app.Run()
	s.shutdown()
	return err
}

func (s *shell) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == wailsRuntimePath {
		wailsRuntime.ServeHTTP(w, r)
		return
	}
	dashboard := s.dashboard.Load()
	if dashboard == nil {
		http.Error(w, "projector is starting", http.StatusServiceUnavailable)
		return
	}
	dashboard.ServeHTTP(w, r)
}

// start reads the user's environment, builds the dashboard and opens the
// window. The config paths depend on the environment, so it comes first.
func (s *shell) start() {
	environ, envErr := UseShellEnvironment(context.Background())
	if envErr != nil {
		slog.Warn("could not read the shell environment", "err", envErr)
	}

	loader, err := config.NewLoader()
	if err != nil {
		s.quitWith(err)
		return
	}
	token, err := web.NewToken()
	if err != nil {
		s.quitWith(err)
		return
	}
	info := web.AppInfo{Version: s.version, Desktop: true}
	if envErr != nil {
		info.Warning = "Your terminal's settings could not be read, so commands may not find tools such as docker. (" + envErr.Error() + ")"
	}
	opts := []web.Option{
		web.WithUI(ui.UI()), web.WithHead(wailsRuntimeTag), web.WithAppInfo(info),
		web.WithFolderPicker(s.pickFolder), web.WithOnRunFinished(s.runFinished),
	}
	if terminal.Available() {
		opts = append(opts, web.WithTerminal(terminal.Run))
	}
	s.startNotifications()
	s.dashboard.Store(web.New(app.New(loader, app.WithEnviron(environ)), token, opts...))

	var prefs Prefs
	if s.prefsPath, err = PrefsPath(); err == nil {
		prefs, err = LoadPrefs(s.prefsPath)
	}
	if err != nil {
		slog.Warn("ignoring desktop prefs", "err", err)
	}
	s.openWindow("/#token="+token, prefs.Window)
}

// mayQuit is asked before every quit. While commands are running it asks the
// user first, and quits again if they agree.
func (s *shell) mayQuit() bool {
	dashboard := s.dashboard.Load()
	if dashboard == nil || s.quitConfirmed.Load() {
		return true
	}
	running := dashboard.Running()
	if running == 0 {
		return true
	}
	go s.confirmQuit(running)
	return false
}

func (s *shell) confirmQuit(running int) {
	if !s.asking.CompareAndSwap(false, true) {
		return
	}
	what := "A command is still running."
	if running > 1 {
		what = fmt.Sprintf("%d commands are still running.", running)
	}
	dialog := s.app.Dialog.Question().
		SetTitle("Quit " + appName + "?").
		SetMessage(what + " Quitting stops them.")
	quit := dialog.AddButton("Stop and quit").OnClick(func() {
		s.asking.Store(false)
		s.quitConfirmed.Store(true)
		s.app.Quit()
	})
	cancel := dialog.AddButton("Cancel").OnClick(func() { s.asking.Store(false) })
	dialog.SetDefaultButton(quit).SetCancelButton(cancel)
	dialog.Show()
}

// pickFolder asks for a project folder with the native dialog.
func (s *shell) pickFolder(context.Context) (string, error) {
	dialog := s.app.Dialog.OpenFile().
		SetTitle("Choose a project folder").
		SetButtonText("Choose").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		CanCreateDirectories(true)
	if w := s.app.Window.Current(); w != nil {
		dialog = dialog.AttachToWindow(w)
	}
	return dialog.PromptForSingleSelection()
}

func (s *shell) showWindow() {
	s.mu.Lock()
	w := s.window
	s.mu.Unlock()
	if w == nil {
		return
	}
	w.Restore()
	w.Show()
	w.Focus()
}

func (s *shell) menu() *application.Menu {
	m := s.app.Menu.New()
	if runtime.GOOS == "darwin" {
		m.AddRole(application.AppMenu)
	}
	m.AddSubmenu("File").Add("Close Window").SetAccelerator("CmdOrCtrl+W").OnClick(func(*application.Context) {
		if w := s.app.Window.Current(); w != nil {
			w.Close()
		}
	})
	// The Edit menu is what makes Cmd+C / Cmd+V work inside the web view.
	m.AddRole(application.EditMenu)
	m.AddRole(application.ViewMenu)
	m.AddRole(application.WindowMenu)
	return m
}

func (s *shell) quitWith(err error) {
	slog.Error("could not start", "err", err)
	s.app.Dialog.Error().SetTitle(appName + " could not start").SetMessage(err.Error()).Show()
	s.app.Quit()
}

// shutdown remembers the window frame and stops the running commands.
func (s *shell) shutdown() {
	s.shutdownOnce.Do(func() {
		s.saveBounds()
		dashboard := s.dashboard.Load()
		if dashboard == nil {
			return
		}
		s.stopNotifications()
		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := dashboard.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
			slog.Warn("could not stop all commands", "err", err)
		}
	})
}

//go:build desktop

package desktop

import (
	"log/slog"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// showDelay is how long a hidden window waits for its page before it is shown
// anyway (the page normally reports ready well within it).
const showDelay = 3 * time.Second

// openWindow opens the main window at url, where it was last time (saved).
func (s *shell) openWindow(url string, saved *Bounds) {
	// Screens are queried outside the lock: it dispatches to the main thread.
	opts, place := s.windowOptions(url, saved)
	w := s.app.Window.NewWithOptions(opts)
	s.trackBounds(w)
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !s.mayQuit() { // closing the only window quits
			e.Cancel()
		}
	})
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		slog.Info("page ready") // packaging/linux/smoke-test.sh waits for it
	})
	if place != nil {
		s.placeWhenReady(w, *place)
	}

	s.mu.Lock()
	s.window = w
	s.mu.Unlock()
}

// windowOptions returns the main window's options. When the window was saved
// somewhere still visible it also returns that placement, and the window starts
// hidden so it can be placed before it appears.
func (s *shell) windowOptions(url string, saved *Bounds) (application.WebviewWindowOptions, *Placement) {
	opts := application.WebviewWindowOptions{
		Title:     appName,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
		URL:       url,
	}
	if saved == nil {
		return opts, nil
	}
	screens := s.app.Screen.GetAll()
	areas := make([]Rect, len(screens))
	for i, sc := range screens {
		areas[i] = Rect{X: sc.WorkArea.X, Y: sc.WorkArea.Y, Width: sc.WorkArea.Width, Height: sc.WorkArea.Height}
	}
	p, ok := PlaceWindow(*saved, areas, Size{Width: windowMinWidth, Height: windowMinHeight})
	if !ok {
		slog.Info("saved window position is off-screen, centring", "bounds", *saved)
		return opts, nil
	}
	opts.Hidden = true
	return opts, &p
}

// placeWhenReady moves a hidden window to p and shows it once the page is ready
// (or after showDelay). SetBounds takes the same coordinates Bounds reports,
// unlike the initial-position options, which treat X/Y as pixels on Retina
// screens and size the content area, not the frame.
func (s *shell) placeWhenReady(w *application.WebviewWindow, p Placement) {
	var once sync.Once
	place := func() {
		once.Do(func() {
			w.SetBounds(application.Rect{X: p.X, Y: p.Y, Width: p.Width, Height: p.Height})
			s.setBounds(Bounds(p))
			if p.Maximised {
				w.Maximise()
			}
			w.Show()
		})
	}
	w.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) { place() })
	time.AfterFunc(showDelay, place)
}

func (s *shell) setBounds(b Bounds) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bounds = &b
}

// trackBounds remembers the window's normal frame as it moves and resizes, and
// whether it is maximised on top of it. Full screen is not remembered.
func (s *shell) trackBounds(w *application.WebviewWindow) {
	record := func(*application.WindowEvent) {
		if w.IsFullscreen() {
			return
		}
		maximised := w.IsMaximised()
		b := w.Bounds()
		s.mu.Lock()
		defer s.mu.Unlock()
		if maximised {
			if s.bounds != nil {
				normal := *s.bounds
				normal.Maximised = true
				s.bounds = &normal
			}
			return
		}
		if b.Width > 0 && b.Height > 0 {
			s.bounds = &Bounds{X: b.X, Y: b.Y, Width: b.Width, Height: b.Height}
		}
	}
	for _, e := range []events.WindowEventType{
		events.Common.WindowShow,
		events.Common.WindowRuntimeReady, // first frame, even if never moved
		events.Common.WindowDidMove,
		events.Common.WindowDidResize,
		events.Common.WindowMaximise,
		events.Common.WindowUnMaximise,
	} {
		w.OnWindowEvent(e, record)
	}
}

// saveBounds writes the last known window frame to the prefs.
func (s *shell) saveBounds() {
	s.mu.Lock()
	bounds := s.bounds
	s.mu.Unlock()
	if bounds == nil || s.prefsPath == "" {
		return
	}
	if err := SavePrefs(s.prefsPath, Prefs{Window: bounds}); err != nil {
		slog.Warn("could not remember the window position", "err", err)
	}
}

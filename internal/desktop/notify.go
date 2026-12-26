//go:build desktop

package desktop

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"github.com/akyrey/projector/internal/runs"
)

// runIDKey holds the run a notification is about.
const runIDKey = "run"

// startNotifications prepares system notifications. They are optional: macOS
// refuses them outside a signed app bundle, for instance.
func (s *shell) startNotifications() {
	service := notifications.New()
	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		slog.Info("notifications are off", "reason", err)
		return
	}
	service.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			slog.Warn("notification response", "err", result.Error)
			return
		}
		s.showWindow()
		if id, ok := result.Response.UserInfo[runIDKey].(string); ok {
			s.showRun(id)
		}
	})
	s.notifier = service
}

func (s *shell) stopNotifications() {
	if s.notifier == nil {
		return
	}
	if err := s.notifier.ServiceShutdown(); err != nil {
		slog.Warn("stop notifications", "err", err)
	}
}

// runFinished notifies about a run that ended while the user was in another
// app. Runs the user stopped are not announced.
func (s *shell) runFinished(run runs.Info) {
	s.mu.Lock()
	w := s.window
	s.mu.Unlock()
	if s.notifier == nil || w == nil || run.Status == runs.Cancelled || w.IsFocused() {
		return
	}
	// macOS asks the user the first time only.
	if ok, err := s.notifier.RequestNotificationAuthorization(); err != nil || !ok {
		slog.Info("not allowed to notify", "err", err)
		return
	}
	title, body := Announcement(run)
	err := s.notifier.SendNotification(notifications.NotificationOptions{
		ID: "run-" + run.ID, Title: title, Body: body, Data: map[string]any{runIDKey: run.ID},
	})
	if err != nil {
		slog.Warn("could not notify", "err", err)
	}
}

// showRun selects a run in the page (see web/src/App.svelte).
func (s *shell) showRun(id string) {
	detail, err := json.Marshal(id)
	if err != nil {
		return // a string always encodes
	}
	s.mu.Lock()
	w := s.window
	s.mu.Unlock()
	if w != nil {
		w.ExecJS("window.dispatchEvent(new CustomEvent('projector:show-run', { detail: " + string(detail) + " }));")
	}
}

package desktop_test

import (
	"testing"
	"time"

	"github.com/akyrey/projector/internal/desktop"
	"github.com/akyrey/projector/internal/runs"
)

func TestAnnouncement(t *testing.T) {
	start := time.Now()
	run := runs.Info{Spec: runs.Spec{Project: "api", Command: "build"}, StartedAt: start, EndedAt: start.Add(95 * time.Second)}
	for status, want := range map[runs.Status]string{runs.Succeeded: "build finished", runs.Failed: "build failed"} {
		run.Status = status
		if title, body := desktop.Announcement(run); title != want || body != "In api, after 1m35s." {
			t.Errorf("%s: %q, %q", status, title, body)
		}
	}
}

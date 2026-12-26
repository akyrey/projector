package desktop

import (
	"fmt"
	"time"

	"github.com/akyrey/projector/internal/runs"
)

// Announcement returns the title and text of the notification for a run that
// ended.
func Announcement(run runs.Info) (title, body string) {
	outcome := "finished"
	if run.Status == runs.Failed {
		outcome = "failed"
	}
	took := run.EndedAt.Sub(run.StartedAt).Round(time.Second)
	return fmt.Sprintf("%s %s", run.Command, outcome), fmt.Sprintf("In %s, after %s.", run.Project, took)
}

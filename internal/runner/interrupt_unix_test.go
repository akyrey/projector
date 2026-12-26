//go:build !windows

package runner_test

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/akyrey/projector/internal/config"
	"github.com/akyrey/projector/internal/runner"
)

func TestWithInterrupt_LetsTheCommandFinishAndSkipsTheRest(t *testing.T) {
	dir := t.TempDir()
	started := filepath.Join(dir, "started")
	recorded := false
	target := runner.Target{
		Name:    "up",
		Dir:     dir,
		Command: config.Command{Cmd: config.NewStringOrList("echo x > "+started+"; sleep 0.3; echo cleaned-up", "echo next-step")},
		FollowUps: []runner.FollowUp{{
			Name: "once", Command: config.Command{Cmd: config.NewStringOrList("true")},
			OnSuccess: func() error { recorded = true; return nil },
		}},
	}
	var out bytes.Buffer
	interrupt := make(chan struct{})
	r := runner.New(nil, &out, &out, runner.WithInterrupt(interrupt))

	done := make(chan error, 1)
	go func() { done <- r.Run(context.Background(), target) }()
	waitForFile(t, started)
	close(interrupt)
	err := <-done

	if !errors.Is(err, runner.ErrInterrupted) {
		t.Errorf("err = %v, want ErrInterrupted", err)
	}
	if got := out.String(); !strings.Contains(got, "cleaned-up") || strings.Contains(got, "next-step") {
		t.Errorf("output = %q, want only the running step to finish", got)
	}
	if recorded {
		t.Error("follow-up ran after the interrupt")
	}
}

func TestRun_CancelSendsSIGTERMFirst(t *testing.T) {
	dir := t.TempDir()
	started := filepath.Join(dir, "started")
	target := runner.Target{
		Name:    "up",
		Dir:     dir,
		Command: config.Command{Cmd: config.NewStringOrList(`trap 'echo cleaned-up; exit 0' TERM; echo x > ` + started + `; while :; do sleep 0.05; done`)},
	}
	var out bytes.Buffer
	r := runner.New(nil, &out, &out)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- r.Run(ctx, target) }()
	waitForFile(t, started)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Error("cancelled run returned nil error")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not return after cancel")
	}
	if !strings.Contains(out.String(), "cleaned-up") {
		t.Errorf("command had no chance to clean up; output: %q", out.String())
	}
}

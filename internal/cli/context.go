package cli

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

// rootContext returns a context that is cancelled when the process receives
// SIGINT or SIGTERM. Use runSignals when running the user's commands.
func rootContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(quit)
		select {
		case <-quit:
			cancel()
		case <-ctx.Done():
		}
	}()

	return ctx
}

// runSignals handles signals while a command runs. SIGINT closes interrupt and
// is otherwise ignored, since the terminal also delivers it to the command (see
// runner.WithInterrupt). SIGTERM reaches projector only, so it cancels ctx,
// which stops the command. Call stop when the command is done.
func runSignals() (ctx context.Context, interrupt <-chan struct{}, stop func()) {
	ctx, cancel := context.WithCancel(context.Background())
	interrupted := make(chan struct{})
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		var once sync.Once
		for {
			select {
			case sig := <-signals:
				if sig == syscall.SIGTERM {
					cancel()
					return
				}
				once.Do(func() { close(interrupted) })
			case <-ctx.Done():
				return
			}
		}
	}()

	return ctx, interrupted, func() {
		signal.Stop(signals)
		cancel()
	}
}

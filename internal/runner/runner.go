// Package runner handles executing shell commands, both in a single directory
// and concurrently across multiple named projects.
package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/akyrey/projector/internal/config"
)

// Target represents a single execution unit: a named context + directory + command.
type Target struct {
	// Name is the display label for this target (project name, or directory).
	Name string

	// CommandName is the key of Command in the command map given to
	// RunWithDeps. Empty means Name.
	CommandName string

	// Dir is the working directory in which to run the command.
	Dir string

	// Command is the resolved command definition to execute.
	Command config.Command

	// ExtraArgs are additional arguments appended to Command.Cmd at runtime.
	// They are shell-quoted and joined with a space before appending.
	ExtraArgs []string

	// DryRun, when true, prints what would be executed without actually running.
	DryRun bool

	// FollowUps run in order after Command succeeds, in the same directory.
	// ExtraArgs do not apply to them.
	FollowUps []FollowUp
}

// FollowUp is a step run after a target's own command succeeds. The runner
// stays stateless: callers persist whatever they need in OnSuccess.
type FollowUp struct {
	// Name is the display label for the step.
	Name string

	// Command is the step to execute. Its own FollowUps are ignored.
	Command config.Command

	// OnSuccess, if set, is called after the step succeeds (never in dry-run).
	// An error stops the remaining follow-ups.
	OnSuccess func() error
}

// killGrace is how long a cancelled command gets to exit after
// SIGTERM before SIGKILL, and how long Wait waits for output pipes held by its
// children. A variable so tests can shorten it.
var killGrace = 5 * time.Second

// Runner executes commands, handling both single and multi-target scenarios.
type Runner struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer

	// processGroup runs each command in its own process group (see WithProcessGroup).
	processGroup bool

	// environ returns the environment commands in a directory start from (see
	// WithEnviron).
	environ func(dir string) []string

	// interrupt, once closed, stops new steps from starting (see WithInterrupt).
	interrupt <-chan struct{}
}

// Option configures a Runner.
type Option func(*Runner)

// WithProcessGroup runs each command in its own process group, so cancelling
// the context stops the shell's children as well (e.g. `docker compose logs -f`
// started by a script). Not for interactive use: a command outside the
// terminal's foreground group cannot read from it.
func WithProcessGroup() Option {
	return func(r *Runner) { r.processGroup = true }
}

// WithEnviron replaces projector's own environment as the base for commands:
// environ returns it for the directory a command runs in. The .env file and the
// command's env still apply on top.
func WithEnviron(environ func(dir string) []string) Option {
	return func(r *Runner) { r.environ = environ }
}

// New creates a Runner with the given I/O streams.
// stdin is connected to single-target executions so that interactive commands
// (e.g. "docker compose exec laravel.test php artisan tinker") work correctly.
// Pass nil to disable stdin (appropriate for concurrent multi-target runs or
// automated/test contexts where no terminal is available).
func New(stdin io.Reader, stdout, stderr io.Writer, opts ...Option) *Runner {
	r := &Runner{
		stdin: stdin, stdout: stdout, stderr: stderr,
		environ: func(string) []string { return os.Environ() },
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// newCommand builds a shell command honouring the runner's options.
func (r *Runner) newCommand(ctx context.Context, dir, shellCmd string, env []string) *exec.Cmd {
	shell, flag := shellAndFlag()
	cmd := exec.CommandContext(ctx, shell, flag, shellCmd)
	cmd.Dir = dir
	cmd.Env = env
	if r.processGroup {
		isolate(cmd)
	} else {
		terminate(cmd)
	}
	return cmd
}

// NewDefault creates a Runner connected to os.Stdin, os.Stdout, and os.Stderr.
func NewDefault(opts ...Option) *Runner {
	return New(os.Stdin, os.Stdout, os.Stderr, opts...)
}

// Run executes a single target, streaming its output directly to the runner's
// stdout/stderr (no prefix). Intended for single-project invocations.
// stdin is forwarded to the subprocess so that interactive commands work
// (e.g. "docker compose exec" requires a TTY or -T when stdin is not a terminal).
func (r *Runner) Run(ctx context.Context, t Target) error {
	return r.runTarget(ctx, t, r.stdin, r.stdout, r.stderr)
}

// RunWithDeps resolves the depends_on chain for t using t.CommandName (or
// t.Name) as the root key, runs each dependency in topological order (sequentially), and then runs t itself.
//
// commands is the full merged command map for t's context; it is used to
// resolve dependency definitions.  If any dependency fails, execution stops
// and the error is returned without running subsequent commands.
func (r *Runner) RunWithDeps(ctx context.Context, t Target, commands map[string]config.Command) error {
	root := t.CommandName
	if root == "" {
		root = t.Name
	}
	order, err := ResolveDependencyOrder([]string{root}, commands)
	if err != nil {
		return fmt.Errorf("resolve dependency order: %w", err)
	}

	// Run each step in order; the last entry is always t itself.
	for i, name := range order {
		cmd, ok := commands[name]
		if !ok {
			return fmt.Errorf("command %q not found in context", name)
		}

		step := Target{
			Name:    name,
			Dir:     t.Dir,
			Command: cmd,
			DryRun:  t.DryRun,
		}

		// Extra args and follow-ups only apply to the root command (last in
		// topo order), not deps.
		isRoot := i == len(order)-1
		if isRoot {
			step.Name = t.Name
			step.ExtraArgs = t.ExtraArgs
			step.FollowUps = t.FollowUps
		}

		if err := r.runTarget(ctx, step, r.stdin, r.stdout, r.stderr); err != nil {
			if isRoot {
				return err
			}
			return fmt.Errorf("dependency %q failed: %w", name, err)
		}
	}

	return nil
}

// DepTarget bundles a Target with the full command map needed to resolve its
// depends_on chain. Used by RunConcurrentWithDeps.
type DepTarget struct {
	Target   Target
	Commands map[string]config.Command
}

// RunConcurrentWithDeps executes all DepTargets concurrently. Within each
// project the depends_on chain is resolved and run sequentially before the
// main command, mirroring RunWithDeps but across multiple projects at once.
// Failures are handled like in RunConcurrent.
func (r *Runner) RunConcurrentWithDeps(ctx context.Context, targets []DepTarget) error {
	if len(targets) == 1 {
		return r.RunWithDeps(ctx, targets[0].Target, targets[0].Commands)
	}

	jobs := make([]prefixedJob, len(targets))
	for i, dt := range targets {
		jobs[i] = prefixedJob{name: dt.Target.Name, run: func(sub *Runner) error {
			return sub.RunWithDeps(ctx, dt.Target, dt.Commands)
		}}
	}
	return r.runPrefixed(jobs)
}

// RunConcurrent executes all targets concurrently, prefixing each line of output
// with the target's name. All targets are started at the same time and the function
// blocks until all have finished (or the context is cancelled).
//
// A failing target does not stop the others; the returned error reports every
// failure.
func (r *Runner) RunConcurrent(ctx context.Context, targets []Target) error {
	if len(targets) == 1 {
		// For a single target, skip prefixes for cleaner output.
		return r.Run(ctx, targets[0])
	}

	jobs := make([]prefixedJob, len(targets))
	for i, t := range targets {
		jobs[i] = prefixedJob{name: t.Name, run: func(sub *Runner) error { return sub.Run(ctx, t) }}
	}
	return r.runPrefixed(jobs)
}

// prefixedJob is one target's work; run gets a Runner whose output is prefixed
// with name and which has no stdin.
type prefixedJob struct {
	name string
	run  func(sub *Runner) error
}

// runPrefixed runs the jobs concurrently, waits for all of them and joins
// their errors in name order.
func (r *Runner) runPrefixed(jobs []prefixedJob) error {
	// Sort by name for deterministic colors and error order.
	sorted := slices.SortedFunc(slices.Values(jobs), func(a, b prefixedJob) int {
		return strings.Compare(a.name, b.name)
	})

	var mu sync.Mutex // serialises writes across all prefix writers
	var wg sync.WaitGroup
	errs := make([]error, len(sorted))
	for i, job := range sorted {
		pw := newPrefixWriter(r.stdout, &mu, job.name, colorFor(i))
		sub := &Runner{stdout: pw, stderr: pw, processGroup: r.processGroup, environ: r.environ, interrupt: r.interrupt}
		wg.Go(func() { errs[i] = finishPrefixed(job.name, pw, job.run(sub)) })
	}
	wg.Wait()

	failed := slices.DeleteFunc(errs, func(err error) bool { return err == nil })
	if len(failed) == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d projects failed:\n%w", len(failed), len(jobs), errors.Join(failed...))
}

// finishPrefixed flushes a target's last unterminated output line and labels
// its error with the target name.
func finishPrefixed(name string, pw *prefixWriter, runErr error) error {
	flushErr := pw.Flush()
	if runErr != nil {
		return fmt.Errorf("[%s] %w", name, runErr)
	}
	if flushErr != nil {
		return fmt.Errorf("[%s] write output: %w", name, flushErr)
	}
	return nil
}

// runTarget executes a single target and then its follow-ups, reading from inR
// and writing stdout/stderr to outW/errW. If inR is nil the subprocess receives
// no stdin (appropriate for concurrent multi-target runs). If t.DryRun is true
// commands are printed but not executed.
func (r *Runner) runTarget(ctx context.Context, t Target, inR io.Reader, outW, errW io.Writer) error {
	if err := r.runCommand(ctx, t, inR, outW, errW); err != nil {
		return err
	}
	return r.runFollowUps(ctx, t, inR, outW, errW)
}

// runFollowUps runs t.FollowUps in order, calling each OnSuccess after its step
// succeeds. The first failure stops the remaining steps.
func (r *Runner) runFollowUps(ctx context.Context, t Target, inR io.Reader, outW, errW io.Writer) error {
	for _, f := range t.FollowUps {
		step := Target{Name: f.Name, Dir: t.Dir, Command: f.Command, DryRun: t.DryRun}
		if !t.DryRun {
			if _, err := fmt.Fprintf(outW, "→ %s\n", f.Name); err != nil {
				return err
			}
		}
		if err := r.runCommand(ctx, step, inR, outW, errW); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
		if t.DryRun || f.OnSuccess == nil {
			continue
		}
		if r.interrupted() {
			// The step may have stopped early and still exited 0.
			return fmt.Errorf("%s: %w", f.Name, ErrInterrupted)
		}
		if err := f.OnSuccess(); err != nil {
			return fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	return nil
}

// runCommand executes t.Command (preconditions, then each shell string),
// ignoring t.FollowUps.
func (r *Runner) runCommand(ctx context.Context, t Target, inR io.Reader, outW, errW io.Writer) error {
	shell, flag := shellAndFlag()

	if r.interrupted() {
		return ErrInterrupted
	}

	// Resolve the list of shell command strings.
	// ExtraArgs are appended only to the last command in the list.
	cmds := t.Command.Cmd.Values()
	if len(cmds) == 0 {
		// Nothing to run — treat as a no-op (e.g. service metadata-only entry).
		return nil
	}

	// Build env: base env → .env file → command-specific vars (highest priority).
	// We build this before checking preconditions so they share the same env.
	baseEnv := slices.Clone(r.environ(t.Dir))

	// Load .env from the target directory; missing file is silently skipped.
	dotEnv, err := config.LoadDotEnv(t.Dir)
	if err != nil {
		return fmt.Errorf("load .env: %w", err)
	}
	for k, v := range dotEnv {
		baseEnv = append(baseEnv, fmt.Sprintf("%s=%s", k, v))
	}

	// Command-specific env overrides .env values.
	for k, v := range t.Command.Env {
		baseEnv = append(baseEnv, fmt.Sprintf("%s=%s", k, v))
	}

	label := t.Name
	if label == "" {
		label = t.Dir
	}

	if t.DryRun {
		// Print preconditions and each command in the list; don't execute anything.
		for _, pre := range t.Command.Preconditions {
			if _, err := fmt.Fprintf(outW, "[dry-run] %s: precondition: %s %s %q\n", label, shell, flag, pre); err != nil {
				return err
			}
		}
		for i, shellCmd := range cmds {
			if i == len(cmds)-1 && len(t.ExtraArgs) > 0 {
				shellCmd = shellCmd + " " + strings.Join(t.ExtraArgs, " ")
			}
			if _, err := fmt.Fprintf(outW, "[dry-run] %s: %s %s %q\n", label, shell, flag, shellCmd); err != nil {
				return err
			}
		}
		return nil
	}

	// Check preconditions before running the command.
	for _, pre := range t.Command.Preconditions {
		if r.interrupted() {
			return ErrInterrupted
		}
		preCmd := r.newCommand(ctx, t.Dir, pre, baseEnv)
		preCmd.Stdin = inR
		// Precondition output goes to stderr so it doesn't pollute stdout.
		preCmd.Stderr = errW
		if err := preCmd.Run(); err != nil {
			return fmt.Errorf("precondition %q failed for %q: %w", pre, t.Name, err)
		}
	}

	// Execute each command in order, aborting on first failure.
	// ExtraArgs are appended only to the last command.
	for i, shellCmd := range cmds {
		if r.interrupted() {
			return ErrInterrupted
		}
		if i == len(cmds)-1 && len(t.ExtraArgs) > 0 {
			shellCmd = shellCmd + " " + strings.Join(t.ExtraArgs, " ")
		}

		cmd := r.newCommand(ctx, t.Dir, shellCmd, baseEnv)
		cmd.Stdin = inR
		cmd.Stdout = outW
		cmd.Stderr = errW

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("command %q failed: %w", shellCmd, err)
		}
	}

	return nil
}

// shellAndFlag returns the shell binary and the flag used to pass a command string.
// On Windows this is "cmd" and "/C"; on all other platforms "sh" and "-c".
func shellAndFlag() (string, string) {
	if runtime.GOOS == "windows" {
		return "cmd", "/C"
	}
	return "sh", "-c"
}

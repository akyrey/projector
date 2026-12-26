# Changelog

All notable changes to projector are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

Releases take their notes from the matching `## [vX.Y.Z]` section below, so
add a section before pushing a tag.

## [Unreleased]

## [v0.2.0-rc1] - 2026-12-26

Pre-release for testing the packages. Homebrew keeps serving the previous
version: on a Mac, use the zip attached to this release.

### Added

- **Desktop app** for macOS and Ubuntu 24.04+: the dashboard in its own window,
  for people who would rather not use a terminal. Install it with `brew install
  --cask akyrey/tap/projector-app` or the `.deb` attached to the release. No
  port is opened.
  Commands get the environment of your login shell, started in the project's
  folder, so they find the same tools as in a terminal. Quitting while commands
  run asks first, then stops them.
- Projects can be added to and removed from the dashboard.
- Dashboard favourites: starred commands come first in their project and run
  from the sidebar, whichever project is open.
- Dashboard search (⌘K or Ctrl+K) to open any project or run any command.
- A failed run says in plain words what went wrong when the cause is a common
  one (Docker stopped, port in use, missing program...), and "Copy output"
  includes the command and the error.
- "Open in terminal" runs a command that asks for input in your terminal.
- The desktop app sends a system notification when a command ends while you are
  in another app.
- `make build`, `make install` and releases build the dashboard with Node. `go
  install` and `make build-cli` give a binary without its page.

### Changed

- The dashboard has a new interface: commands are listed with their description
  first and the shell command under Details, extra arguments belong to one
  command, a running command can be stopped from its row, and output can be
  copied.
- `projector list` prints one line per command, with aliases next to the
  command they stand for instead of repeated as separate entries. `projector
  list <command>` shows one full definition and `projector list -v` all of
  them.
- Commands run without project names run in the project root (the nearest
  registered project, git repository or directory with a `.projector.yaml`)
  instead of the current subdirectory. Relative paths in extra args are
  relative to that root, and its `.env` is the one loaded.
- When a command runs in several projects, a failing one no longer stops the
  others; every failure is reported at the end.
- An alias inherited from a farther config follows a closer redefinition of its
  command. Use `exclude` to drop it.
- `projector config set` on an existing command keeps the fields not given as
  flags (`once`, `env`, `description`...).

### Fixed

- Ctrl+C lets the running command clean up and exit instead of killing it;
  projector waits for it and starts no further step. SIGTERM is passed on,
  followed by SIGKILL after 5s.
- `run --filter` with no matching project is an error; it used to run the
  command in the current directory.
- Commands with local `depends_on` work when run by project name or as a
  cross-project dependency. They failed with "unknown dependency", or ran the
  command named like the project.
- A local dependency may have cross-project dependencies of its own.
- A project named on the command line that is also a dependency of another one
  runs once, and so do its once steps.
- An alias of a service-generated command runs it instead of doing nothing.
- An alias, command or service sharing a name with another no longer wins at
  random: closer files win, then commands over aliases, then the first by name.
- Saving a config file keeps keys projector does not know and the file's
  permissions.
- A malformed `.env` line is no longer printed in the error message.
- Quoted `.env` values may span several lines (private keys, JSON); they made
  every command fail.
- Output of commands run in several projects at once no longer splits a line
  across several prefixed lines when it arrives in chunks, and no longer adds
  a line break after a partial line.
- The dashboard no longer risks dropping the end of a run's output when the
  browser fell behind just as the run finished.
- Saving a config file (`project add`/`remove`, config commands) keeps its
  comments and key order, replaces the file atomically, and keeps a symlinked
  config file a symlink.

## [v0.1.0] - 2026-10-09

### Added

- **Web dashboard (`projector serve`)**: a local dashboard to see and drive all
  registered projects.
  - Project status: git branch, ahead/behind, uncommitted changes, compose
    containers and pending once steps, refreshed every 15s.
  - Run any resolved command with optional extra args, with live output and a
    stop button, so long-running commands (`logs`, dev servers) work too.
  - **Dependencies** tab: the `^project:command` graph, filterable by command,
    with container state per project. `/#view=graph` links to it.
  - Desktop notification when a run you started finishes in a background tab.
  - `--open` opens the browser; `--addr` sets the (loopback-only) address.
  - Local only: loopback listener and `Host` check, a per-start token carried
    in the URL fragment, bearer-only API (no cookies), strict
    Content-Security-Policy, and extra args passed as literal words.
- **`projector status`**: a table of git, container and once-step state for
  all or the named projects.
- **Once steps** (`once:`): per-command steps that run after the command at
  most once per machine, for one-off actions after a pull (e.g. a backfill).
  Recorded under `$XDG_STATE_HOME/projector`; subdirectories, symlinks, project
  names and aliases share one record.
- **`exclude:`**: drop inherited or service-generated commands (and their
  aliases) from a project.
- **`info:`**: named read-only commands whose output the dashboard shows per
  project (pending migrations, recent commits...). Merged by name across config
  files; an item with no `cmd` removes an inherited one. Each runs for at most
  30s and keeps at most 256 KB of output.

### Fixed

- Cross-project dependencies reachable through several paths run once per
  invocation. Before, `webshop → core-api` ran shared dependencies such as
  `core` and `traefik` several times.

### Changed

- The run, cross-project dependency and once-step logic moved from
  `internal/cli` to a new `internal/app` layer shared by the CLI and the
  dashboard.
- New `runner.WithProcessGroup` option: stopping a command terminates its whole
  process tree (SIGTERM, then SIGKILL after 5s). Used by the dashboard, not by
  the CLI.
- `make test-js` runs the dashboard's graph layout tests in Node; CI runs them.
- Releases use this file for their notes.

## [v0.0.2] - 2026-04-01

### Added

- Command sequences: `cmd` accepts a list of commands run in order, stopping at
  the first failure.

## [v0.0.1] - 2026-03-24

### Added

- Named commands per project, resolved from the global config, ancestor
  directories and the current directory.
- Running a command in several registered projects concurrently, with
  prefixed output, `--filter` glob patterns and `--dry-run`.
- `depends_on`, including cross-project dependencies (`^project:command`).
- `services` to generate commands from a shared exec prefix.
- CI workflows and goreleaser release builds.

[v0.2.0-rc1]: https://github.com/akyrey/projector/compare/v0.1.0...v0.2.0-rc1
[v0.1.0]: https://github.com/akyrey/projector/compare/v0.0.2...v0.1.0
[v0.0.2]: https://github.com/akyrey/projector/compare/v0.0.1...v0.0.2
[v0.0.1]: https://github.com/akyrey/projector/releases/tag/v0.0.1

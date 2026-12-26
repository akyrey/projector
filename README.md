# projector

A command runner for developers who work across multiple projects.

Define named commands once, run them across multiple directories concurrently — each project using its own local variant of the command. Inspired by [ThePrimeagen's ts-go-rust-projector](https://github.com/ThePrimeagen/ts-go-rust-projector) course project, rebuilt as a production-grade Go CLI tool.

## The problem it solves

You have several projects. Each has its own way to start, stop, build, or deploy:

```
~/work/my-api        → sail up -d
~/work/my-frontend   → npm run dev
~/work/my-worker     → docker compose up -d worker
```

With projector you define a `start` command in each project's local config and then run them all at once:

```
$ projector start my-api my-frontend my-worker
[my-api]      ... sail output ...
[my-frontend] ... npm output ...
[my-worker]   ... docker output ...
```

Each project's output is prefixed with its name and colored distinctly. All three run concurrently.

## Installation

### Desktop app

For people who would rather not use a terminal. On a Mac, with
[Homebrew](https://brew.sh):

```bash
brew install --cask akyrey/tap/projector-app
```

On Ubuntu 24.04 or later, download the `.deb` for your processor (`amd64` for
most computers) from the [Releases](https://github.com/akyrey/projector/releases)
page, then:

```bash
sudo apt install ./projector-app_*_amd64.deb
```

The Ubuntu package also includes the `projector` command. On a Mac that is a
separate cask, `akyrey/tap/projector`.

### From source

```bash
git clone https://github.com/akyrey/projector
cd projector
make install   # installs to $(go env GOPATH)/bin; needs Node for the dashboard
```

`go install github.com/akyrey/projector/cmd/projector@latest` works without Node,
but `projector serve` then has no page to show.

### Build locally

```bash
make build     # produces ./bin/projector
```

### goreleaser (cross-platform)

```bash
goreleaser release --snapshot --clean   # dry run, no tag required
goreleaser release --clean              # requires a git tag
```

Pre-built binaries for Linux, macOS (Intel + Apple Silicon), and Windows are published on the [Releases](https://github.com/akyrey/projector/releases) page.

## Quick start

**1. Define a global default command:**

```bash
projector config set start "docker compose up -d" --global --description "Start services"
projector config set stop  "docker compose down"  --global
```

**2. Override the command for a specific project:**

```bash
cd ~/work/my-api
projector config set start "sail up -d"
```

**3. Register named projects:**

```bash
projector project add my-api      ~/work/my-api
projector project add my-frontend ~/work/my-frontend
```

**4. Run across all of them:**

```bash
projector run start my-api my-frontend
# or with the shorthand:
projector start my-api my-frontend
```

## Configuration

### File locations

Projector merges configs from least to most specific. A closer (more specific) definition always wins:

| Priority | Location |
|----------|----------|
| Lowest   | `~/.config/projector/config.yaml` — global defaults and project registry |
| …        | `<ancestor>/.projector.yaml` — for each directory walking up from cwd |
| Highest  | `<cwd>/.projector.yaml` — the current directory |

`XDG_CONFIG_HOME` is respected; if unset it falls back to `~/.config`.

### File format

```yaml
# Global config: ~/.config/projector/config.yaml

projects:
  my-api:
    path: /home/user/work/my-api
  my-frontend:
    path: /home/user/work/my-frontend

commands:
  start:
    cmd: "docker compose up -d"
    description: "Start all services"
  stop:
    cmd: "docker compose down"
  logs:
    cmd: "docker compose logs -f"
    description: "Follow service logs"
```

```yaml
# Local override: ~/work/my-api/.projector.yaml

commands:
  start:
    cmd: "sail up -d"
    description: "Start Laravel via Sail"
    env:
      SAIL_XDEBUG: "1"
  build:
    cmd: "sail artisan build"
    depends_on:
      - start
```

### Command fields

| Field | Type | Description |
|-------|------|-------------|
| `cmd` | string or list | Shell command(s) to execute (via `sh -c`). A list runs steps sequentially; the chain aborts on the first non-zero exit. |
| `description` | string | Optional human-readable summary |
| `env` | map | Extra environment variables set for this command only |
| `depends_on` | list | Other command names that must complete (successfully) before this one runs |
| `aliases` | list | Alternative names that invoke the same command |
| `preconditions` | list | Shell expressions that must exit 0 before the command runs |
| `once` | list | Steps that run after `cmd`, each at most once per machine (see [Once steps](#once-steps)) |

A config file can also list `exclude`: command names inherited from farther
configs that do not apply here (see [Excluding inherited commands](#excluding-inherited-commands)).

### Multi-step commands

`cmd` accepts either a single string or a YAML list of strings. When a list is
given, each step runs sequentially via `sh -c`; the chain aborts on the first
non-zero exit. Extra arguments passed on the CLI are appended to the **last**
step only.

```yaml
commands:
  restart:
    cmd:
      - "./vendor/bin/sail down"
      - "./vendor/bin/sail up -d"
    description: "Restart Laravel Sail"

  deploy:
    cmd:
      - "npm run build"
      - "rsync -az dist/ user@host:/var/www/app"
      - "ssh user@host systemctl restart app"
```

```bash
projector restart
# executes: ./vendor/bin/sail down
#       then: ./vendor/bin/sail up -d
```

The single-string form remains fully supported and is unchanged:

```yaml
commands:
  start:
    cmd: "docker compose up -d"
```

### Aliases

A command can declare one or more aliases. Each alias is registered as its own
entry and resolves to the same command definition:

```yaml
commands:
  down:
    cmd: "docker compose down"
    aliases: [stop]
```

Both `projector down` and `projector stop` run `docker compose down`.

A closer config that redefines `down` keeps its inherited aliases, which then
run the new definition; list an alias under `exclude` to drop it. When names
clash, the closest file wins; within a file a command beats an alias, and an
alias declared twice goes to the first command by name.

### Services

`services` auto-generates commands from a shared execution prefix, eliminating
the need to repeat container boilerplate across many command definitions.

```yaml
services:
  sail:
    exec: "docker compose exec laravel.test"
    commands:
      artisan:  "php artisan"
      composer: "composer"
      pnpm:     "pnpm"
      node:     "node"
      npm:      "npm"
```

This is equivalent to defining each command explicitly:

```yaml
commands:
  artisan:  { cmd: "docker compose exec laravel.test php artisan" }
  composer: { cmd: "docker compose exec laravel.test composer" }
  pnpm:     { cmd: "docker compose exec laravel.test pnpm" }
  node:     { cmd: "docker compose exec laravel.test node" }
  npm:      { cmd: "docker compose exec laravel.test npm" }
```

Then use them naturally, passing extra arguments after the command name:

```bash
projector artisan cache:clear
# → docker compose exec laravel.test php artisan cache:clear

projector composer install
# → docker compose exec laravel.test composer install

projector pnpm i --frozen-lockfile
# → docker compose exec laravel.test pnpm i --frozen-lockfile
```

**Layering metadata on service-generated commands**

You can annotate a service-generated command (add a description, `depends_on`,
`aliases`, `env`, etc.) without repeating the exec prefix. Leave the `cmd`
field empty — projector fills it in from the service:

```yaml
services:
  sail:
    exec: "docker compose exec laravel.test"
    commands:
      artisan: "php artisan"

commands:
  artisan:
    # No cmd: field — the generated cmd is used
    description: "Run artisan inside the Laravel container"
    depends_on: [build-assets]
    aliases: [art]
```

If you do set `cmd`, it fully overrides the service-generated command:

```yaml
commands:
  composer:
    cmd: "composer"           # run locally, not inside the container
    description: "Run composer locally"
```

Multiple services can be defined, and they follow the same config hierarchy as
commands — a closer (more specific) service definition overrides a farther one
with the same name.

### Shared defaults and excluding inherited commands

Because every `.projector.yaml` from `/` down to the project is merged, a file in
a folder that holds several repos (e.g. `~/work/.projector.yaml`) is a good place
for defaults they share, without leaking them into unrelated projects the way
the global config would. Each repo then only overrides what differs.

#### Excluding inherited commands

`exclude` removes commands inherited from farther configs, both explicit and
service-generated ones, for example in a repo that does not use the shared
container tooling:

```yaml
# ~/work/webshop/.projector.yaml
exclude: [xdebug, migrate, artisan, composer]

commands:
  start:
    cmd: pnpm next
```

Aliases of an excluded command are removed too. A closer config can define an
excluded command again with an explicit `commands` entry (a closer service
generating that name does not bring it back).

### Once steps

`once` lists steps that run after a command's `cmd`, each at most once per
machine. It is meant for one-off actions every developer must apply after
pulling a change (a data backfill, a re-seed...), alongside the steps that are
safe to repeat:

```yaml
commands:
  update:
    cmd:                        # runs every time
      - ./xenv composer install
      - ./xenv artisan migrate
    once:                       # runs once per machine, in order
      - id: 2026-10-09-backfill-wallets
        description: Backfill wallet balances
        cmd: ./xenv artisan wallets:backfill
```

- A step is recorded as applied only when it succeeds; a failing step stops the
  remaining ones and runs again next time.
- Applied steps are recorded per project and command under
  `$XDG_STATE_HOME/projector` (default `~/.local/state/projector`), never in the
  repository. The project is the nearest directory with a `.projector.yaml`
  (symlinks resolved), so running from a subdirectory, through a symlink, by
  project name, or through an alias all share the same record.
- Make steps safe to re-run where you can: a step whose `cmd` fails halfway is
  not recorded and starts over next time.
- Only the command you invoke runs its once steps; those of its `depends_on`
  commands are not run.
- Avoid running the same command in the same project from two terminals at
  once: both may run a pending step.
- `id` must be unique within the command and must not change once published, or
  the step runs again. A date prefix keeps IDs unique and readable. Remove old
  steps once everyone has applied them, so fresh setups don't replay them.
- `--dry-run` prints pending steps without running or recording them.
- `projector status` shows how many steps are pending in each project.

### Info items

`info` lists read-only commands whose output the [dashboard](#web-dashboard)
shows for a project, such as pending migrations or recent commits:

```yaml
info:
  - name: Pending migrations
    description: Migrations not applied to the local database
    cmd: ./xenv artisan migrate:status --pending
  - name: Recent commits
    cmd: git log --oneline -n 10
```

- Items merge by `name` across config files: a closer item replaces the one
  with the same name in place, new names are appended, and an item with a name
  but no `cmd` removes an inherited one.
- They run in the project directory without stdin, concurrently (at most 8 at
  once), each limited to 30 seconds and 256 KB of output. A failing item shows
  its output and error.
- To reuse a command that differs per project, call projector itself:
  `cmd: projector artisan about`.

## Usage

### Running commands

```bash
# Run in the current directory
projector run start
projector start           # shorthand — any unrecognised subcommand is treated as `run`

# Run in specific registered projects (concurrently)
projector run start my-api my-frontend my-worker
projector start my-api my-frontend my-worker    # shorthand

# Override the working directory
projector run start --pwd /path/to/project
```

Without project names, the command runs in the **project root**, also when you
are in a subdirectory: the nearest directory, going up, that is a registered
project, a git repository, or holds a `.projector.yaml`. The search stops below
your home directory; if nothing matches, the command runs where you are.
Relative paths in extra args are relative to the project root.

Ctrl+C goes to the running command, which can clean up before it exits;
projector waits for it and starts no further step.

When multiple projects are given, each one resolves its own version of the command from its own `.projector.yaml` hierarchy. Output lines are prefixed `[project-name]` and colored distinctly. If one project fails the others still finish, and all failures are reported at the end.

### depends_on

Dependencies are resolved into a topological order and run sequentially before the main command. Cycles are detected and reported clearly.

```yaml
commands:
  install:
    cmd: "npm ci"
  build:
    cmd: "npm run build"
    depends_on: [install]
  deploy:
    cmd: "./scripts/deploy.sh"
    depends_on: [build]
```

```bash
$ projector run deploy
# executes: install → build → deploy
```

Dependency execution happens per-project when running across multiple projects, so each project's chain is isolated.

#### Cross-project dependencies

A `depends_on` entry prefixed with `^` references a command in another registered project:

```yaml
commands:
  deploy:
    cmd: "./scripts/deploy.sh"
    depends_on:
      - "^lib:build"     # run 'build' in the registered project named 'lib' first
      - run-migrations   # local command, unchanged
```

The syntax is `^<project-name>:<command-name>`. The project must be registered via `projector project add`.

Cross-project deps run **before** the local dep chain and the main command. Local deps can have cross-project deps too. Each cross-project dep runs at most once per invocation, even when it is also one of the projects you named, several projects share it, or it is reachable through several transitive paths.

Transitive cross-project deps are supported: if `^lib:build` itself depends on `^shared:compile`, the chain resolves correctly (`shared:compile → lib:build → deploy`). Cycles across projects are detected and reported as an error.

### Managing projects

```bash
projector project add    <name> <path>   # register a project
projector project remove <name>          # alias: rm
projector project list                   # list all registered projects
```

Projects are stored in the global config (`~/.config/projector/config.yaml`).

### Managing configuration

```bash
# Add or update a command (updating keeps the fields not given as flags)
projector config set start "sail up -d"
projector config set start "sail up -d" --description "Start Laravel"
projector config set start "sail up -d" --env SAIL_XDEBUG=1 --env APP_ENV=local
projector config set start "sail up -d" --depends-on install
projector config set start "docker compose up -d" --global   # write to global config

# Remove a command
projector config remove start
projector config remove start --global

# Open in $EDITOR (creates the file with a starter skeleton if absent)
projector config edit           # local .projector.yaml
projector config edit --global  # global config

# Inspect the fully resolved (merged) config for the current directory
projector config show
```

### Project status

```bash
projector status                   # all registered projects
projector status core-api webshop  # only these
```

```
PROJECT   BRANCH        GIT                CONTAINERS   ONCE STEPS
api       main          ↓2 3 changed       3/3 running  1 pending
proxy     -             not a git repo     2/2 running  -
```

- **GIT**: commits ahead (↑) / behind (↓) upstream and uncommitted changes.
- **CONTAINERS**: docker compose containers whose project directory is the
  project path (`?` when docker is unavailable).
- **ONCE STEPS**: [once steps](#once-steps) not yet applied on this machine.

### Web dashboard

```bash
projector serve            # prints the dashboard link
projector serve --open     # and opens it in the browser
projector serve --addr 127.0.0.1:9000
```

The dashboard lists every registered project, and projects can be added and
removed there. Opening one shows its git, container and once-step status
(refreshed every 15 seconds), its commands, each with a Run button, and its
[info items](#info-items). **Details** under a command shows what it runs and
takes extra arguments. They are split like a shell would (quotes and backslashes
work) and each one reaches the command as a single literal argument, so `;`,
`$(...)` and the like are never interpreted.

Starred commands come first in their project and appear under **Favourites** in
the sidebar, where they run whichever project is open. They are kept with
projector's machine-local state. **Search** (⌘K or Ctrl+K) opens any project and
runs any command.

When a run fails, the dashboard explains common causes in plain words, and "Copy
output" includes the command and the error, ready to send to a colleague.

**Dependencies** draws the cross-project graph declared with
`depends_on: [^project:command]`, filtered by command (`start` by default):
each project sits above what it depends on, its border shows whether its
containers are running, and clicking it opens the project. Projects that are
referenced but not registered are drawn dashed in red. `/#view=graph` links to
it.

Runs stream their output live and can be stopped, so long-running commands
work too: `logs` to read container logs, or a dev server. Stopping a run sends
SIGTERM to its whole process tree, then SIGKILL after 5 seconds. Runs have no
stdin, so interactive commands (`shell`, `mysql`) belong in a terminal: "Open in
terminal" under Details starts them there. Up to
16 runs can be in progress at once. Recent runs and the last 2 MB of their
output are kept in memory until the server exits, which stops every run still
going. When a run you started finishes while the tab is in the background, the
browser shows a desktop notification (it asks for permission on your first run).

The server is for your machine only:

- It listens on loopback addresses only and rejects requests whose `Host` is
  not `localhost`, `127.0.0.1` or `::1` (DNS rebinding).
- The API needs a token, new on every start, sent as
  `Authorization: Bearer <token>`. The printed link carries it in the URL
  fragment (`/#token=...`), which browsers never send to a server; the page
  moves it to `localStorage` (readable only by that exact host and port) and
  strips it from the address bar. Restarting the server signs every tab out.
- No cookies are used: they are shared by every port on `localhost`, so a dev
  server on another port would receive them. Without an ambient credential,
  other sites cannot make authenticated requests (no CSRF).
- Responses carry a strict Content-Security-Policy, and the page renders all
  data as text.

### Desktop app

The same dashboard in its own window, for people who would rather not use a
terminal. See [Installation](#installation) for the packages. To build it from
source (needs Node, and Xcode's command line tools on a Mac or
`libgtk-4-dev libwebkitgtk-6.0-dev dpkg-dev` on Ubuntu):

```bash
make desktop                 # macOS: produces bin/Projector.app
make deb                     # Ubuntu: produces bin/projector-app_<version>_<arch>.deb
```

It opens no port. Apps started from Finder or a dock have a minimal environment, so
commands get the one of your login shell (`$SHELL -ilc`), started in the
project's folder: they find the same tools as in a terminal, with the versions
that mise or asdf choose for that project. Quitting while commands are running
asks first, then stops them. A notification tells you when a command ends while
you are in another app (macOS asks for permission the first time). The app logs to
`~/Library/Logs/projector.log`, or `~/.cache/projector/projector.log` on Linux.

### Listing resolved commands

```bash
projector list           # one line per command
projector list start     # full definition of one command (aliases work too)
projector list -v        # full definition of every command
```

```
Available commands (4):

  artisan (art)  Run artisan in the container
  composer       $ docker compose exec laravel.test composer
  down (stop)    Stop all services
  start (s, up)  Start Laravel via Sail
```

Shows the commands available in the current context after merging all applicable
config files. A command without a description shows what it runs (`$ ...`).

### Shell completions

```bash
# Bash
source <(projector completion bash)

# Zsh (add to ~/.zshrc for permanent setup)
source <(projector completion zsh)

# Fish
projector completion fish | source

# PowerShell
projector completion powershell | Out-String | Invoke-Expression
```

## Development

### Prerequisites

- Go 1.26+
- Node 22+ (for the dashboard's frontend)
- [golangci-lint](https://golangci-lint.run/) (optional, for `make lint`)
- [goreleaser](https://goreleaser.com/) (optional, for release builds)

### Common tasks

```bash
make build        # build ./bin/projector with the dashboard (needs Node)
make build-cli    # the same without the dashboard's page
make desktop      # build bin/Projector.app (macOS)
make deb          # build the app's package (Ubuntu)
make install      # install to $GOPATH/bin
make test         # run tests
make test-web     # run the frontend's unit tests
make check-web    # type-check the frontend
make e2e          # browser tests against `projector serve`
make test-race    # run tests with the race detector
make test-cover   # run tests and print coverage
make vet          # run go vet
make fmt          # gofmt -w -s .
make lint         # golangci-lint run
make tidy         # go mod tidy && go mod verify
make clean        # remove build artifacts
```

### Project layout

```
projector/
├── cmd/projector/main.go       # entry point; sets version via -ldflags
├── internal/
│   ├── cli/                    # all cobra command definitions
│   │   ├── root.go             # root command, global --pwd flag, shorthand dispatch
│   │   ├── run.go              # `projector run` + shared runCommand logic
│   │   ├── list.go             # `projector list`
│   │   ├── list_render.go      # list output: summary lines and command details
│   │   ├── status.go           # `projector status`
│   │   ├── serve.go            # `projector serve`
│   │   ├── desktop.go          # `projector desktop`
│   │   ├── project.go          # `projector project add/remove/list`
│   │   ├── config_cmd.go       # `projector config edit/set/remove/show`
│   │   ├── completion.go       # `projector completion`
│   │   └── context.go          # SIGINT/SIGTERM handling
│   ├── app/                    # use cases shared by the CLI and the dashboard
│   │   ├── run.go              # run a command: cross-project deps, local deps, once steps
│   │   ├── rundir.go           # project root a command runs in
│   │   ├── once.go             # once steps → runner follow-ups + state recording
│   │   ├── projects.go         # validate and add projects
│   │   ├── info.go             # run a project's info items
│   │   └── graph.go            # cross-project dependency graph
│   ├── config/
│   │   ├── types.go            # Config, Command, OnceStep, InfoItem, Project, MergedConfig types
│   │   ├── once.go             # once step validation + pending filter
│   │   ├── info.go             # info item merge + validation
│   │   ├── file.go             # LoadFile / SaveFile / GlobalConfigPath
│   │   └── loader.go           # hierarchical load + merge (global → ancestors → cwd)
│   ├── project/
│   │   └── registry.go         # add/remove/get/list projects in global config
│   ├── state/
│   │   └── store.go            # per-machine record of applied once steps
│   ├── status/
│   │   └── status.go           # git / docker / once-step status table
│   ├── runs/
│   │   └── manager.go          # background runs: status, output buffer, subscribers
│   ├── web/
│   │   ├── server.go           # routes, JSON helpers
│   │   ├── auth.go             # security headers, loopback Host, bearer token
│   │   ├── projects.go         # project status, detail and info endpoints
│   │   ├── runs.go             # start/stop runs, SSE output stream
│   │   ├── manage.go           # add/remove projects, folder picker, app info
│   │   ├── page.go             # the page and its assets
│   │   └── listen.go           # loopback-only listener, per-start token
│   ├── desktop/                # native window (Wails, -tags desktop), prefs, log
│   ├── terminal/               # open a command in the user's terminal
│   ├── shellenv/               # environment of the user's login shell
│   ├── runner/
│   │   ├── runner.go           # Run, RunConcurrent, RunWithDeps, RunConcurrentWithDeps, follow-ups
│   │   ├── processgroup_*.go   # cancellation: SIGTERM then SIGKILL, optionally the whole process tree
│   │   ├── interrupt.go        # WithInterrupt: stop starting steps after Ctrl+C
│   │   ├── deps.go             # topological sort + cycle detection for depends_on
│   │   └── output.go           # thread-safe prefixed + colored output writer
│   └── editor/
│       └── editor.go           # $VISUAL / $EDITOR / fallback resolution
├── web/                        # dashboard frontend: Svelte + TypeScript, embedded with -tags embedui
├── packaging/                  # app icon, macOS bundle, Homebrew cask, Ubuntu package
├── .goreleaser.yaml
├── Makefile
├── go.mod
└── go.sum
```

### Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/spf13/cobra` | CLI framework |
| `gopkg.in/yaml.v3` | YAML parsing and serialization |
| `github.com/fatih/color` | Colored terminal output |
| `github.com/wailsapp/wails/v3` | Desktop window (only in `-tags desktop` builds) |

## License

GNU General Public License

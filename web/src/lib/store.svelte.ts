import { get, send, SignedOutError } from './api';
import { splitArgs } from './args';
import { askToNotify, notifyFinished } from './notify';
import type { AppInfo, Favourite, Project, ProjectCommand, ProjectDetail, Run } from './types';

// Polling intervals (ms).
const PROJECTS_INTERVAL = 15_000;
const RUNS_INTERVAL = 2_000;

const TOAST_TIME = 6_000;

/** Links to the dependencies view; "=" keeps it apart from project names. */
const GRAPH_HASH = '#view=graph';

const projectPath = (name: string) => `/api/projects/${encodeURIComponent(name)}`;
const messageOf = (err: unknown) => (err instanceof Error ? err.message : String(err));

class Store {
  signedOut = $state(false);
  info = $state.raw<AppInfo | null>(null);
  /** null until loaded */
  projects = $state.raw<Project[] | null>(null);
  /** The commands of every project. */
  commands = $state.raw<ProjectCommand[]>([]);
  #favourites = $state.raw<Favourite[]>([]);
  view = $state<'project' | 'graph'>('project');
  selected = $state<string | null>(null);
  detail = $state.raw<ProjectDetail | null>(null);
  detailError = $state('');
  runs = $state.raw<Run[]>([]);
  activeRun = $state<string | null>(null);
  toast = $state('');

  readonly project = $derived(this.projects?.find((p) => p.name === this.selected) ?? null);

  /** Favourites that still exist, in the order they were added. */
  readonly favourites = $derived(
    this.#favourites.filter((f) => this.commands.some((c) => c.project === f.project && c.name === f.command)),
  );

  /** Counts the user's changes, so that a refresh begun before one cannot undo it. */
  #favouritesChange = 0;

  /** Runs started here, to notify about; others belong to another window. */
  #mine = new Set<string>();
  #toastTimer: ReturnType<typeof setTimeout> | undefined;

  /** Loads everything and keeps it fresh. Returns a function that stops. */
  start(): () => void {
    const wanted = location.hash;
    if (wanted === GRAPH_HASH) this.view = 'graph';
    this.#try(async () => (this.info = await get<AppInfo>('/api/app')));
    void this.refresh().then(() => {
      if (this.selected) return;
      const name = safeDecode(wanted.slice(1));
      const first = this.projects?.find((p) => p.name === name) ?? this.projects?.[0];
      if (first) this.#open(first.name);
    });
    this.#try(() => this.#loadRuns());
    const timers = [
      setInterval(() => this.refresh(), PROJECTS_INTERVAL),
      setInterval(() => this.#try(() => this.#loadRuns()), RUNS_INTERVAL),
    ];
    return () => timers.forEach(clearInterval);
  }

  /** Reloads the projects and the open one. */
  async refresh(): Promise<void> {
    await this.#try(async () => {
      const change = this.#favouritesChange;
      const [projects, commands, favourites] = await Promise.all([
        get<Project[]>('/api/projects'),
        get<ProjectCommand[]>('/api/commands'),
        get<Favourite[]>('/api/favourites'),
      ]);
      this.projects = projects;
      this.commands = commands;
      if (change === this.#favouritesChange) this.#favourites = favourites;
      if (this.selected && !this.project) this.#close();
    });
    await this.#loadDetail();
  }

  select(name: string): void {
    this.view = 'project';
    this.#open(name);
  }

  showGraph(): void {
    this.view = 'graph';
    history.replaceState(null, '', GRAPH_HASH);
  }

  async addProject(name: string, path: string): Promise<void> {
    await send('POST', '/api/projects', { name, path });
    this.select(name);
    await this.refresh();
  }

  async removeProject(name: string): Promise<void> {
    await send('DELETE', projectPath(name));
    await this.refresh();
    const first = this.projects?.[0];
    if (!this.selected && first) this.#open(first.name);
  }

  async run(project: string, command: string, args = ''): Promise<void> {
    if (!this.info?.desktop) askToNotify(); // the desktop app notifies by itself
    await this.#try(async () => {
      const run = await send<Run>('POST', '/api/runs', { project, command, args: splitArgs(args) });
      this.#mine.add(run.id);
      this.runs = [run, ...this.runs.filter((r) => r.id !== run.id)];
      this.activeRun = run.id;
    });
  }

  /** Runs a command in the user's terminal, where it can ask for input. */
  async openTerminal(project: string, command: string, args: string[]): Promise<void> {
    await this.#try(() => send('POST', '/api/terminal', { project, command, args }));
  }

  isFavourite(project: string, command: string): boolean {
    return this.#favourites.some((f) => f.project === project && f.command === command);
  }

  async toggleFavourite(project: string, command: string): Promise<void> {
    const path = `/api/favourites/${encodeURIComponent(project)}/${encodeURIComponent(command)}`;
    await this.#try(async () => {
      this.#favouritesChange++;
      await send(this.isFavourite(project, command) ? 'DELETE' : 'PUT', path);
      this.#favourites = await get<Favourite[]>('/api/favourites');
    });
  }

  async stop(id: string): Promise<void> {
    await this.#try(() => send<Run>('POST', `/api/runs/${encodeURIComponent(id)}/stop`));
  }

  /** The newest run of command still in progress. */
  running(project: string, command: string): Run | undefined {
    return this.runs.find((r) => r.project === project && r.command === command && r.status === 'running');
  }

  /** Records that a run ended. Repeated reports are ignored. */
  finished(run: Run): void {
    const before = this.runs.find((r) => r.id === run.id);
    if (before?.status !== 'running') return;
    this.runs = this.runs.map((r) => (r.id === run.id ? run : r));
    if (this.#mine.has(run.id) && !this.info?.desktop) notifyFinished(run, () => (this.activeRun = run.id));
    void this.refresh(); // containers, git state or one-time steps may have changed
  }

  /** Reports a failure, unless the user is signed out: that has its own page. */
  fail(err: unknown): void {
    if (err instanceof SignedOutError) {
      this.signedOut = true;
      return;
    }
    this.toast = messageOf(err);
    clearTimeout(this.#toastTimer);
    this.#toastTimer = setTimeout(() => (this.toast = ''), TOAST_TIME);
  }

  async #try(action: () => Promise<unknown>): Promise<void> {
    try {
      await action();
    } catch (err) {
      this.fail(err);
    }
  }

  #open(name: string): void {
    if (this.view === 'project') history.replaceState(null, '', `#${encodeURIComponent(name)}`);
    if (this.selected === name) return;
    this.selected = name;
    this.detail = null;
    this.detailError = '';
    void this.#loadDetail();
  }

  #close(): void {
    this.selected = null;
    this.detail = null;
    history.replaceState(null, '', location.pathname);
  }

  async #loadDetail(): Promise<void> {
    const name = this.selected;
    if (!name) return;
    try {
      const detail = await get<ProjectDetail>(projectPath(name));
      if (this.selected !== name) return;
      this.detail = detail;
      this.detailError = '';
    } catch (err) {
      if (err instanceof SignedOutError) this.fail(err);
      else if (this.selected === name) this.detailError = messageOf(err);
    }
  }

  async #loadRuns(): Promise<void> {
    const runs = await get<Run[]>('/api/runs');
    const ended = runs.filter((r) => r.status !== 'running' && this.runs.some((o) => o.id === r.id && o.status === 'running'));
    ended.forEach((r) => this.finished(r));
    this.runs = runs;
    this.activeRun ??= runs[0]?.id ?? null;
  }
}

function safeDecode(text: string): string {
  try {
    return decodeURIComponent(text);
  } catch {
    return '';
  }
}

export const store = new Store();

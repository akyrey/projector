import type { Project, Run, RunStatus } from './types';

export type Tone = '' | 'ok' | 'warn' | 'err' | 'info';

export interface Badge {
  text: string;
  tone: Tone;
  title?: string;
}

const files = (n: number) => `${n} changed file${n === 1 ? '' : 's'}`;

export function gitBadges(p: Project): Badge[] {
  if (p.gitError) return [{ text: 'folder or git problem', tone: 'err', title: p.gitError }];
  if (!p.git.isRepo) return [];
  const { branch, ahead, behind, changed, hasUpstream } = p.git;
  const badges: Badge[] = [{ text: branch || '?', tone: 'info', title: 'Current git branch' }];
  if (changed) badges.push({ text: files(changed), tone: 'warn', title: 'Not committed yet' });
  if (ahead) badges.push({ text: `${ahead} to push`, tone: 'warn' });
  if (behind) badges.push({ text: `${behind} to pull`, tone: 'warn' });
  if (!hasUpstream) badges.push({ text: 'not published', tone: '', title: 'The branch has no upstream' });
  else if (!changed && !ahead && !behind) badges.push({ text: 'up to date', tone: 'ok', title: 'As of the last fetch' });
  return badges;
}

export type Containers = 'up' | 'partial' | 'down' | 'none' | 'unknown';

export function containersState(p: Project): Containers {
  if (!p.containers) return 'unknown';
  const { running, total } = p.containers;
  if (total === 0) return 'none';
  if (running === total) return 'up';
  return running > 0 ? 'partial' : 'down';
}

export function containersBadge(p: Project): Badge | null {
  const { running = 0, total = 0 } = p.containers ?? {};
  switch (containersState(p)) {
    case 'unknown':
      return { text: 'Docker not available', tone: '' };
    case 'none':
      return null;
    case 'up':
      return { text: `${total} container${total === 1 ? '' : 's'} running`, tone: 'ok' };
    case 'partial':
      return { text: `${running} of ${total} containers running`, tone: 'warn' };
    case 'down':
      return { text: 'containers stopped', tone: '' };
  }
}

export function setupBadge(p: Project): Badge | null {
  if (p.pendingError) return { text: 'config problem', tone: 'err', title: p.pendingError };
  if (!p.pending) return null;
  return {
    text: `${p.pending} one-time step${p.pending === 1 ? '' : 's'} to run`,
    tone: 'warn',
    title: 'They run once on this computer, after their command',
  };
}

export function projectBadges(p: Project): Badge[] {
  return [...gitBadges(p), containersBadge(p), setupBadge(p)].filter((b) => b !== null);
}

export const RUN_TONE: Record<RunStatus, Tone> = { running: 'info', succeeded: 'ok', failed: 'err', cancelled: 'warn' };

export const RUN_TEXT: Record<RunStatus, string> = {
  running: 'running',
  succeeded: 'done',
  failed: 'failed',
  cancelled: 'stopped',
};

export function runLabel(r: Run): string {
  return [r.project, r.command, ...r.args].join(' ');
}

/** `^lib:build` is the command build of the project lib. */
export function dependencyLabel(dep: string): string {
  const match = /^\^([^:]+):(.+)$/.exec(dep);
  return match ? `${match[2]} in ${match[1]}` : dep;
}

/** The last folder of a path, as the suggested project name. */
export function folderName(path: string): string {
  return path.split(/[\\/]/).filter(Boolean).at(-1) ?? '';
}

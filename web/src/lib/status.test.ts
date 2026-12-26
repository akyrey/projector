import { describe, expect, test } from 'vitest';
import { containersBadge, containersState, dependencyLabel, folderName, gitBadges, projectBadges } from './status';
import type { Project } from './types';

const project = (over: Partial<Project> = {}, git: Partial<Project['git']> = {}): Project => ({
  name: 'api',
  dir: '/code/api',
  containers: { running: 0, total: 0 },
  pending: 0,
  ...over,
  git: { isRepo: true, branch: 'main', hasUpstream: true, ahead: 0, behind: 0, changed: 0, ...git },
});
const texts = (p: Project) => gitBadges(p).map((b) => b.text);

describe('git', () => {
  test('clean', () => expect(texts(project())).toEqual(['main', 'up to date']));
  test('busy', () =>
    expect(texts(project({}, { ahead: 2, behind: 1, changed: 1 }))).toEqual(['main', '1 changed file', '2 to push', '1 to pull']));
  test('no upstream', () => expect(texts(project({}, { hasUpstream: false }))).toEqual(['main', 'not published']));
  test('not a repository', () => expect(texts(project({}, { isRepo: false }))).toEqual([]));
});

test.each([
  [null, 'unknown', 'Docker not available'],
  [{ running: 0, total: 0 }, 'none', undefined],
  [{ running: 0, total: 2 }, 'down', 'containers stopped'],
  [{ running: 1, total: 2 }, 'partial', '1 of 2 containers running'],
  [{ running: 1, total: 1 }, 'up', '1 container running'],
] as const)('containers %j', (containers, state, text) => {
  expect(containersState(project({ containers }))).toBe(state);
  expect(containersBadge(project({ containers }))?.text).toBe(text);
});

test('one-time steps and config problems show up', () => {
  expect(projectBadges(project({ pending: 1 })).at(-1)?.text).toBe('1 one-time step to run');
  expect(projectBadges(project({ pendingError: 'bad yaml' })).at(-1)?.title).toBe('bad yaml');
});

test('labels', () => {
  expect(dependencyLabel('^lib:build')).toBe('build in lib');
  expect(dependencyLabel('install')).toBe('install');
  expect(folderName('/code/my api/')).toBe('my api');
  expect(folderName('C:\\code\\api')).toBe('api');
  expect(folderName('/')).toBe('');
});

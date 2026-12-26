import { expect, test } from 'vitest';
import { search } from './search';
import type { Project, ProjectCommand } from './types';

const projects = ['api', 'webshop'].map((name) => ({ name }) as Project);
const command = (project: string, name: string, description = '', aliases: string[] = []): ProjectCommand => ({ project, name, description, aliases });
const commands = [
  command('api', 'restart'),
  command('api', 'start', 'Start the server', ['up']),
  command('webshop', 'start'),
  command('webshop', 'test', 'Run the webshop tests'),
];
const find = (query: string, favourites: { project: string; command: string }[] = []) =>
  search(query, projects, commands, favourites).map((i) => [i.project, i.command].filter(Boolean).join(' '));

test.each([
  ['start', ['api start', 'webshop start', 'api restart']],
  ['web', ['webshop', 'webshop start', 'webshop test']],
  ['webshop start', ['webshop start']],
  ['up', ['api start']],
  ['server', ['api start']],
  ['nothing', []],
])('finds %j', (query, want) => expect(find(query)).toEqual(want));

test('puts favourites first among equals', () => {
  const favourites = [{ project: 'webshop', command: 'start' }];
  expect(find('start', favourites)[0]).toBe('webshop start');
  expect(find('', favourites)[0]).toBe('webshop start');
  expect(find('')).toHaveLength(6);
});

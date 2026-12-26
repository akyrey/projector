import { expect, test } from 'vitest';
import { explain, report } from './explain';
import type { Run } from './types';

const EXIT_1 = 'command "x" failed: exit status 1';

test.each([
  ['Cannot connect to the Docker daemon at unix:///var/run/docker.sock.', EXIT_1, 'Docker is not running'],
  ['Bind for 0.0.0.0:80 failed: port is already allocated', EXIT_1, 'using a port'],
  ['service "laravel.test" is not running', EXIT_1, '"laravel.test" is not running'],
  ['curl: (6) Could not resolve host: example.com', EXIT_1, 'internet connection'],
  ['sh: composer: command not found', 'exit status 127', '"composer" is not installed'],
  ['/bin/sh: 1: pnpm: not found', 'exit status 127', '"pnpm" is not installed'],
  ['zsh: command not found: node', 'exit status 127', '"node" is not installed'],
  ['', 'exit status 127', 'A program that it needs'],
  ['open /x: permission denied', EXIT_1, 'not allowed'],
  ['3 tests failed', EXIT_1, 'The end of the output'],
])('explains %j (%s)', (output, error, want) => {
  expect(explain(error, output).advice).toContain(want);
});

test('offers the terminal to commands that ask for input', () => {
  expect(explain(EXIT_1, 'the input device is not a TTY').needsTerminal).toBe(true);
  expect(explain(EXIT_1, 'nope').needsTerminal).toBe(false);
});

test('shows the exit code when there is one', () => {
  expect(explain(EXIT_1, '').title).toBe('failed (code 1)');
  expect(explain('load config: bad', '').title).toBe('failed');
});

test('the copied report says what failed', () => {
  const run: Run = { id: '1', project: 'api', command: 'test', args: ['-v'], status: 'failed', error: EXIT_1, startedAt: '2026-12-26' };
  expect(report(run, 'out')).toBe(`Command: api test -v\nResult: failed: ${EXIT_1}\nStarted: 2026-12-26\n\nout`);
  expect(report({ ...run, status: 'succeeded' }, 'out')).toBe('out');
});

import { expect, test } from 'vitest';
import { splitArgs } from './args';

test.each([
  ['', []],
  ['  on   off ', ['on', 'off']],
  [`--filter='Foo bar'`, ['--filter=Foo bar']],
  [`"a \\"b\\" \\n" c`, ['a "b" \\n', 'c']],
  [`a\\ b ''`, ['a b', '']],
  ['$HOME; rm', ['$HOME;', 'rm']],
])('splits %j', (line, want) => {
  expect(splitArgs(line)).toEqual(want);
});

test('reports an unclosed quote', () => {
  expect(() => splitArgs(`'abc`)).toThrow("Unclosed '");
});

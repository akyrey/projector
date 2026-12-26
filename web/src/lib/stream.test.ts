import { expect, test } from 'vitest';
import { plainText, plainTextFilter } from './output';
import { parseEvents } from './sse';

test('parses complete events and keeps the unfinished one', () => {
  const { events, rest } = parseEvents('event: reset\ndata: ""\n\nevent: output\ndata: "a\\n"\n\nevent: ou');
  expect(events).toEqual([
    { name: 'reset', data: '""' },
    { name: 'output', data: '"a\\n"' },
  ]);
  expect(rest).toBe('event: ou');
});

test('drops colours, titles and carriage returns', () => {
  expect(plainText('\x1b[1;32mok\x1b[0m\r\n\x1b]0;title\x07done\r100%')).toBe('ok\ndone\n100%');
});

test.each([
  ['a colour', ['a\x1b[3', '1mred\x1b', '[0m!'], 'ared!'],
  ['a line ending', ['one\r', '\ntwo'], 'one\ntwo'],
  ['a title', ['\x1b]0;ti', 'tle\x07x'], 'x'],
])('handles %s split over chunks', (_, chunks, want) => {
  const filter = plainTextFilter();
  expect(chunks.map(filter).join('')).toBe(want);
});

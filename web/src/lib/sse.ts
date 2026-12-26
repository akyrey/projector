export interface ServerEvent {
  name: string;
  data: string;
}

/**
 * Splits buffered text into the complete server-sent events it holds and the
 * unfinished rest, to be prepended to the next chunk.
 */
export function parseEvents(buffer: string): { events: ServerEvent[]; rest: string } {
  const blocks = buffer.split('\n\n');
  const rest = blocks.pop() ?? '';
  const events = blocks.map((block) => {
    const field = (key: string) =>
      block.split('\n').find((l) => l.startsWith(`${key}: `))?.slice(key.length + 2) ?? '';
    return { name: field('event'), data: field('data') };
  });
  return { events, rest };
}

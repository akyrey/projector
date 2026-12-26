// Terminal escape sequences: colours and cursor moves, and window titles.
const ESCAPES = /\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g;

// The start of a sequence cut off at the end of a chunk.
const UNFINISHED = /\x1b(?:\[[0-9;?]*[ -/]*|\][^\x07\x1b]*\x1b?)?$/;

/** An unfinished sequence longer than this is just text. */
const MAX_CARRY = 256;

/**
 * Returns a function that turns chunks of terminal output into plain text.
 * Escape sequences are dropped, also when split over two chunks, and lines
 * redrawn with a carriage return become separate lines.
 */
export function plainTextFilter(): (chunk: string) => string {
  let carry = '';
  return (chunk) => {
    let text = carry + chunk;
    carry = '';
    const cut = text.endsWith('\r') ? text.length - 1 : text.search(UNFINISHED);
    if (cut >= 0 && text.length - cut <= MAX_CARRY) {
      carry = text.slice(cut);
      text = text.slice(0, cut);
    }
    return text.replace(ESCAPES, '').replace(/\r\n?/g, '\n');
  };
}

export function plainText(text: string): string {
  return text.replace(ESCAPES, '').replace(/\r\n?/g, '\n');
}

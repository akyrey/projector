import { RUN_TEXT, runLabel } from './status';
import type { Run } from './types';

export interface Explanation {
  /** Follows the command's name: "failed (code 1)". */
  title: string;
  advice: string;
  /** The command asks for input, which it can only get in a terminal. */
  needsTerminal: boolean;
}

/** The reason is near the end; older output may hold unrelated messages. */
const LOOK_BACK = 20_000;

const missingProgram = (name: string) => `The program "${name}" is not installed on this computer, or cannot be found.`;

// The first match wins, so the more specific causes come first.
const CAUSES: { pattern: RegExp; advice: (match: RegExpExecArray) => string; needsTerminal?: boolean }[] = [
  {
    pattern: /cannot connect to the docker daemon|is the docker daemon running|failed to connect to the docker api/i,
    advice: () => 'Docker is not running. Start it, wait until it is ready, and run the command again.',
  },
  {
    pattern: /port is already allocated|address already in use|EADDRINUSE|ports are not available/i,
    advice: () => 'Something else is using a port that this command needs, often another project. Stop that one and try again.',
  },
  {
    pattern: /not a tty|not a terminal|inappropriate ioctl for device|no tty present|terminal is required/i,
    advice: () => 'This command asks for input, so it only works in a terminal.',
    needsTerminal: true,
  },
  {
    pattern: /service "([^"]+)" is not running/i,
    advice: ([, name]) => `Its container "${name}" is not running. Start the project first.`,
  },
  {
    pattern: /could not resolve host|temporary failure in name resolution|ENOTFOUND|no such host|network is unreachable/i,
    advice: () => 'It could not reach a server. Check your internet connection, and the VPN if you use one.',
  },
  {
    pattern: /no space left on device|ENOSPC/i,
    advice: () => 'The disk is full. Free some space and try again.',
  },
  {
    pattern: /command not found: (\S+)/i, // zsh
    advice: ([, name]) => missingProgram(name),
  },
  {
    pattern: /(?:^|[\s:])([\w./-]+): (?:command )?not found/im, // bash, dash
    advice: ([, name]) => missingProgram(name),
  },
  {
    pattern: /exit status 127/,
    advice: () => 'A program that it needs is not installed on this computer, or cannot be found.',
  },
  {
    pattern: /permission denied|EACCES|exit status 126/i,
    advice: () => 'It was not allowed to open a file or start a program. The output shows which one.',
  },
];

const UNKNOWN = 'The end of the output usually shows why. If you ask someone for help, send them "Copy output".';

/** Says in plain words why a command failed, from its error and its output. */
export function explain(error: string, output: string): Explanation {
  const code = /exit status (\d+)/.exec(error)?.[1];
  const title = code ? `failed (code ${code})` : 'failed';
  const text = `${output.slice(-LOOK_BACK)}\n${error}`;
  for (const { pattern, advice, needsTerminal = false } of CAUSES) {
    const match = pattern.exec(text);
    if (match) return { title, advice: advice(match), needsTerminal };
  }
  return { title, advice: UNKNOWN, needsTerminal: false };
}

/** The output to copy. A failed run says what it was, for whoever helps. */
export function report(run: Run, output: string): string {
  if (run.status !== 'failed') return output;
  const result = [RUN_TEXT[run.status], run.error].filter(Boolean).join(': ');
  return `Command: ${runLabel(run)}\nResult: ${result}\nStarted: ${run.startedAt}\n\n${output}`;
}

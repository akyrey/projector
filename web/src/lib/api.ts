import { plainTextFilter } from './output';
import { parseEvents } from './sse';
import type { Run } from './types';

// The token arrives in the URL fragment (never sent to a server) and is kept in
// localStorage, which only this origin (host and port) can read.
const TOKEN_KEY = 'projector.token';

/** The server does not accept our token: it was restarted, or there is none. */
export class SignedOutError extends Error {}

let token = takeToken();

function takeToken(): string {
  const match = /^#token=([0-9a-f]+)$/.exec(location.hash);
  try {
    if (!match) return localStorage.getItem(TOKEN_KEY) ?? '';
    localStorage.setItem(TOKEN_KEY, match[1]);
  } catch {
    // Storage unavailable: the token lives only in memory for this tab.
  }
  if (match) history.replaceState(null, '', location.pathname);
  return match?.[1] ?? '';
}

async function request(method: string, path: string, body?: unknown, signal?: AbortSignal): Promise<Response> {
  if (!token) throw new SignedOutError();
  const res = await fetch(path, {
    method,
    signal,
    headers: { Authorization: `Bearer ${token}`, ...(body ? { 'Content-Type': 'application/json' } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  });
  if (res.status === 401) {
    token = '';
    throw new SignedOutError();
  }
  if (!res.ok) {
    const data = (await res.json().catch(() => null)) as { error?: string } | null;
    throw new Error(data?.error ?? `${res.status} ${res.statusText}`);
  }
  return res;
}

export async function get<T>(path: string): Promise<T> {
  return (await request('GET', path)).json() as Promise<T>;
}

/** Sends a request whose answer, if any, is JSON. */
export async function send<T = void>(method: 'POST' | 'PUT' | 'DELETE', path: string, body?: unknown): Promise<T> {
  const res = await request(method, path, body);
  return (res.status === 204 ? undefined : await res.json()) as T;
}

export interface OutputHandlers {
  /** Replaces everything shown so far. */
  reset: (text: string) => void;
  append: (text: string) => void;
  end: (run: Run) => void;
}

/**
 * Follows the output of a run until it ends or signal aborts. It uses fetch
 * because EventSource cannot send the Authorization header.
 */
export async function followRun(id: string, on: OutputHandlers, signal: AbortSignal): Promise<void> {
  const res = await request('GET', `/api/runs/${encodeURIComponent(id)}/stream`, undefined, signal);
  if (!res.body) throw new Error('The output cannot be read.');
  const reader = res.body.getReader();
  const decoder = new TextDecoder();
  let filter = plainTextFilter();
  let buffer = '';
  for (;;) {
    const { value, done } = await reader.read();
    if (done) return;
    const { events, rest } = parseEvents(buffer + decoder.decode(value, { stream: true }));
    buffer = rest;
    for (const event of events) {
      const data: unknown = JSON.parse(event.data);
      if (event.name === 'end') {
        on.end(data as Run);
      } else if (event.name === 'reset') {
        filter = plainTextFilter();
        on.reset(filter(data as string));
      } else if (event.name === 'output') {
        on.append(filter(data as string));
      }
    }
  }
}


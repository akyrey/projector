import { RUN_TEXT, runLabel } from './status';
import type { Run } from './types';

const supported = () => 'Notification' in window;

/** Must be called from a click: browsers ignore it otherwise. */
export function askToNotify(): void {
  if (supported() && Notification.permission === 'default') {
    Notification.requestPermission().catch(() => undefined);
  }
}

/** Tells the user that a run ended while they were looking elsewhere. */
export function notifyFinished(run: Run, onclick: () => void): void {
  if (run.status === 'cancelled' || !document.hidden || !supported() || Notification.permission !== 'granted') return;
  try {
    const n = new Notification(`${runLabel(run)}: ${RUN_TEXT[run.status]}`, { body: run.error, tag: `run-${run.id}` });
    n.onclick = () => {
      window.focus();
      onclick();
      n.close();
    };
  } catch {
    // Some platforms only allow notifications from a service worker.
  }
}

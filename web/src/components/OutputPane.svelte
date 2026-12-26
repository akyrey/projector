<script lang="ts">
  import { followRun } from '../lib/api';
  import { store } from '../lib/store.svelte';

  interface Props {
    runId: string;
    /** Returns the output shown so far. */
    text?: () => string;
    /** Called once the output is complete. */
    onend?: () => void;
  }
  let { runId, text = $bindable(), onend }: Props = $props();

  /** Oldest text is dropped beyond this many characters, to stay responsive. */
  const MAX_SHOWN = 2_000_000;
  /** How close to the end counts as "at the end", in px. */
  const END_SLACK = 24;

  // Compared by value: the run behind runId is replaced as its status changes,
  // which must not start the stream again.
  const id = $derived(runId);

  let pane: HTMLPreElement;
  let length = 0;
  let atEnd = true;

  function show(chunk: string) {
    if (!chunk) return;
    pane.append(chunk);
    length += chunk.length;
    while (length > MAX_SHOWN && pane.childNodes.length > 1) {
      length -= pane.firstChild?.textContent?.length ?? 0;
      pane.firstChild?.remove();
    }
    if (atEnd) pane.scrollTop = pane.scrollHeight;
  }

  function replace(all: string) {
    const top = pane.scrollTop;
    pane.replaceChildren();
    length = 0;
    show(all);
    if (!atEnd) pane.scrollTop = top;
  }

  $effect(() => {
    text = () => pane.textContent ?? '';
    atEnd = true;
    replace('');
    const controller = new AbortController();
    followRun(id, { reset: replace, append: show, end: (run) => { store.finished(run); onend?.(); } }, controller.signal).catch((err) => {
      if (!controller.signal.aborted) store.fail(err);
    });
    return () => controller.abort();
  });
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex (keyboard users must be able to scroll it) -->
<pre
  class="output"
  tabindex="0"
  aria-label="Output"
  data-testid="output"
  bind:this={pane}
  onscroll={() => (atEnd = pane.scrollHeight - pane.scrollTop - pane.clientHeight < END_SLACK)}
></pre>

<style>
  pre { flex: 1; min-height: 0; }
</style>

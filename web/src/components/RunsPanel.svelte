<script lang="ts">
  import { RUN_TEXT, RUN_TONE, runLabel } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import { explain, report } from '../lib/explain';
  import Badges from './Badges.svelte';
  import Icon from './Icon.svelte';
  import OutputPane from './OutputPane.svelte';

  const COPIED_TIME = 1_500;

  let outputText = $state.raw<() => string>();
  let copied = $state(false);
  const active = $derived(store.runs.find((r) => r.id === store.activeRun));
  // The output of the run it belongs to, once complete: the reason for a
  // failure is usually in there.
  let ended = $state.raw({ id: '', output: '' });
  const failure = $derived(
    active?.status === 'failed' ? explain(active.error ?? '', ended.id === active.id ? ended.output : '') : null,
  );

  async function copy() {
    try {
      await navigator.clipboard.writeText(active ? report(active, outputText?.() ?? '') : '');
      copied = true;
      setTimeout(() => (copied = false), COPIED_TIME);
    } catch {
      store.fail(new Error('Could not copy. Select the output and copy it instead.'));
    }
  }
</script>

<section aria-label="Activity">
  <h2>Activity</h2>
  {#if store.runs.length}
    <ul>
      {#each store.runs as r (r.id)}
        <li>
          <button class={['ghost', { current: r.id === store.activeRun }]} title={r.error} onclick={() => (store.activeRun = r.id)}>
            <Badges badges={[{ text: RUN_TEXT[r.status], tone: RUN_TONE[r.status] }]} />
            <span class="label">{runLabel(r)}</span>
            <time class="muted" datetime={r.startedAt}>{new Date(r.startedAt).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</time>
          </button>
        </li>
      {/each}
    </ul>
  {:else}
    <p class="muted">Run a command to see its output here.</p>
  {/if}

  {#if active}
    <header>
      <strong>{runLabel(active)}</strong>
      <button class="ghost" onclick={copy}><Icon name="copy" /> {copied ? 'Copied' : 'Copy output'}</button>
      {#if active.status === 'running'}
        <button class="danger" onclick={() => store.stop(active.id)}><Icon name="stop" /> Stop</button>
      {/if}
    </header>
    {#if failure}
      <div class="err-box failure" role="alert">
        <strong>{active.command} {failure.title}</strong>
        <p>{failure.advice}</p>
        {#if failure.needsTerminal && store.info?.canOpenTerminal}
          <button onclick={() => store.openTerminal(active.project, active.command, active.args)}><Icon name="terminal" /> Open in terminal</button>
        {/if}
        {#if active.error}
          <details><summary>Technical details</summary><code>{active.error}</code></details>
        {/if}
      </div>
    {/if}
    <OutputPane runId={active.id} bind:text={outputText} onend={() => (ended = { id: active.id, output: outputText?.() ?? '' })} />
  {/if}
</section>

<style>
  section { display: flex; flex-direction: column; gap: 8px; padding: 12px; border-left: 1px solid var(--border); background: var(--panel); min-height: 0; min-width: 0; }
  h2 { font-size: 13px; }
  ul { list-style: none; margin: 0; padding: 0; max-height: 28%; overflow: auto; flex: none; }
  li button { width: 100%; justify-content: flex-start; padding: 4px 6px; gap: 8px; }
  li button.current { background: var(--accent-soft); }
  .label { flex: 1; min-width: 0; text-align: left; overflow: hidden; text-overflow: ellipsis; }
  time { font-size: 11.5px; }
  header { display: flex; align-items: center; gap: 6px; border-top: 1px solid var(--border); padding-top: 8px; }
  .failure { display: flex; flex-direction: column; gap: 6px; align-items: flex-start; }
  .failure summary { cursor: pointer; }
  .failure code { white-space: pre-wrap; }
  header strong { flex: 1; min-width: 0; overflow-wrap: anywhere; }
</style>

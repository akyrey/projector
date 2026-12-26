<script lang="ts">
  import { splitArgs } from '../lib/args';
  import { dependencyLabel } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import type { Command } from '../lib/types';
  import Icon from './Icon.svelte';

  let { project, command }: { project: string; command: Command } = $props();

  let args = $state('');
  const running = $derived(store.running(project, command.name));
  const pending = $derived(command.once.filter((o) => o.pending).length);
  const favourite = $derived(store.isFavourite(project, command.name));
  const run = () => store.run(project, command.name, args);

  function openTerminal() {
    try {
      void store.openTerminal(project, command.name, splitArgs(args));
    } catch (err) {
      store.fail(err); // an unclosed quote
    }
  }
</script>

<li data-testid="command-{command.name}">
  <div class="row">
    <button
      class={['ghost star', { on: favourite }]}
      aria-pressed={favourite}
      aria-label="Favourite {command.name}"
      title={favourite ? 'Remove from favourites' : 'Add to favourites'}
      onclick={() => store.toggleFavourite(project, command.name)}><Icon name="star" filled={favourite} /></button
    >
    <div class="text">
      <h3>
        {command.name}
        {#if pending}<span class="steps" title="One-time steps run after this command">+ {pending} one-time step{pending === 1 ? '' : 's'}</span>{/if}
      </h3>
      {#if command.description}<p class="muted">{command.description}</p>{/if}
    </div>
    {#if running}
      <button class="ghost" onclick={() => (store.activeRun = running.id)}>Show output</button>
      <button class="danger" onclick={() => store.stop(running.id)} aria-label="Stop {command.name}"><Icon name="stop" /> Stop</button>
    {:else}
      <button class="primary" onclick={run} aria-label="Run {command.name}"><Icon name="play" /> Run</button>
    {/if}
  </div>
  <details>
    <summary class="muted">Details</summary>
    <dl>
      {#if command.dependsOn.length}
        <dt>Runs first</dt>
        <dd>{command.dependsOn.map(dependencyLabel).join(', ')}</dd>
      {/if}
      {#if command.cmd}
        <dt>Runs</dt>
        <dd><code>{command.cmd}</code></dd>
      {/if}
      {#each command.once as step (step.id)}
        <dt>One time</dt>
        <dd>{step.description || step.id} <span class="muted">({step.pending ? 'still to run' : 'already done'})</span><br /><code>{step.cmd}</code></dd>
      {/each}
      {#if command.aliases.length}
        <dt>Also called</dt>
        <dd>{command.aliases.join(', ')}</dd>
      {/if}
    </dl>
    <form onsubmit={(e) => { e.preventDefault(); void run(); }}>
      <label>
        <span class="muted">Extra arguments</span>
        <input class="mono" bind:value={args} placeholder="--filter 'Foo bar'" autocomplete="off" spellcheck="false" />
      </label>
      {#if args.trim()}<button>Run with these</button>{/if}
      {#if store.info?.canOpenTerminal}
        <button type="button" onclick={openTerminal} title="For commands that ask questions"><Icon name="terminal" /> Open in terminal</button>
      {/if}
    </form>
  </details>
</li>

<style>
  li { background: var(--panel); border: 1px solid var(--border); border-radius: 8px; padding: 10px 12px; }
  .row { display: flex; align-items: center; gap: 8px; }
  .text { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  h3 { font-size: 14px; }
  .steps { font-weight: 400; font-size: 11.5px; color: var(--warn); margin-left: 4px; }
  .star { padding: 5px; margin-left: -6px; color: var(--muted); }
  .star.on { color: var(--warn); }
  details { margin: 4px 0 0 26px; }
  summary { cursor: pointer; font-size: 12px; width: fit-content; }
  dl { display: grid; grid-template-columns: max-content minmax(0, 1fr); gap: 5px 12px; margin: 8px 0; }
  dt { color: var(--muted); }
  dd { margin: 0; overflow-wrap: anywhere; }
  dd code { white-space: pre-wrap; user-select: text; }
  form { display: flex; align-items: end; gap: 8px; }
  label { flex: 1; display: flex; flex-direction: column; gap: 3px; }
</style>

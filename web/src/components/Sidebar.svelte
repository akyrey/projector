<script lang="ts">
  import { containersBadge, containersState, gitBadges, setupBadge } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import type { Project } from '../lib/types';
  import Icon from './Icon.svelte';

  let { onadd }: { onadd: () => void } = $props();

  /** Below this many projects a filter is just noise. */
  const FILTER_FROM = 8;

  let filter = $state('');
  const projects = $derived(store.projects ?? []);
  const shown = $derived(projects.filter((p) => p.name.toLowerCase().includes(filter.trim().toLowerCase())));

  // The one thing worth knowing about a project from the list.
  function summary(p: Project): string {
    const problem = [...gitBadges(p), setupBadge(p)].find((b) => b?.tone === 'err');
    return problem?.text ?? p.git.branch ?? (p.containers && containersBadge(p)?.text) ?? '';
  }
  const isCurrent = (name: string) => store.view === 'project' && store.selected === name;
  const runningIn = (name: string) => store.runs.filter((r) => r.project === name && r.status === 'running').length;
</script>

<nav aria-label="Projects">
  <h2>Projects</h2>
  {#if projects.length >= FILTER_FROM}
    <input type="search" placeholder="Find a project" aria-label="Find a project" bind:value={filter} />
  {/if}
  <ul>
    {#each shown as p (p.name)}
      <li>
        <button class={['ghost item', { current: isCurrent(p.name) }]} aria-current={isCurrent(p.name) ? 'page' : undefined} title={p.dir} onclick={() => store.select(p.name)}>
          <span class="dot {containersState(p)}" title={containersBadge(p)?.text ?? 'No containers'}></span>
          <span class="text">
            <span class="name">{p.name}</span>
            <span class="muted sub">{summary(p)}</span>
          </span>
          {#if runningIn(p.name)}<span class="count" title="Commands running">{runningIn(p.name)}</span>{/if}
        </button>
      </li>
    {:else}
      {#if projects.length}<li class="muted">No project matches.</li>{/if}
    {/each}
  </ul>
  <button onclick={onadd}><Icon name="plus" /> Add project</button>
  <button class={['ghost', { current: store.view === 'graph' }]} onclick={() => store.showGraph()}><Icon name="graph" /> Dependencies</button>
</nav>

<style>
  nav { display: flex; flex-direction: column; gap: 8px; padding: 12px 10px; background: var(--panel); border-right: 1px solid var(--border); min-height: 0; }
  h2 { font-size: 13px; padding-left: 6px; }
  ul { list-style: none; margin: 0; padding: 0; flex: 1; overflow: auto; display: flex; flex-direction: column; gap: 2px; }
  li.muted { padding: 6px; }
  .item { width: 100%; justify-content: flex-start; text-align: left; gap: 9px; padding: 6px 8px; }
  button.current { background: var(--accent-soft); }
  .text { flex: 1; min-width: 0; display: flex; flex-direction: column; }
  .text span { overflow: hidden; text-overflow: ellipsis; }
  .name { font-weight: 600; }
  .sub { font-size: 11.5px; }
  .dot { width: 8px; height: 8px; border-radius: 50%; flex: none; border: 1.5px solid var(--muted); }
  .dot.up { background: var(--ok); border-color: var(--ok); }
  .dot.partial { background: var(--warn); border-color: var(--warn); }
  .dot.none, .dot.unknown { opacity: 0.35; }
  .count { background: var(--accent); color: var(--accent-text); border-radius: 999px; font-size: 11px; min-width: 18px; line-height: 18px; text-align: center; }
</style>

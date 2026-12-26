<script lang="ts">
  import { containersBadge, containersState, gitBadges, setupBadge } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import type { Project } from '../lib/types';
  import Icon from './Icon.svelte';

  let { onadd, onsearch }: { onadd: () => void; onsearch: () => void } = $props();

  const projects = $derived(store.projects ?? []);
  const shortcut = $derived(store.info?.os === 'darwin' ? '⌘K' : 'Ctrl K');

  // The one thing worth knowing about a project from the list.
  function summary(p: Project): string {
    const problem = [...gitBadges(p), setupBadge(p)].find((b) => b?.tone === 'err');
    return problem?.text ?? p.git.branch ?? (p.containers && containersBadge(p)?.text) ?? '';
  }
  const isCurrent = (name: string) => store.view === 'project' && store.selected === name;
  const runningIn = (name: string) => store.runs.filter((r) => r.project === name && r.status === 'running').length;
</script>

<nav aria-label="Projects">
  <button class="search" onclick={onsearch}><Icon name="search" /> Search <kbd class="muted">{shortcut}</kbd></button>
  {#if store.favourites.length}
    <h2>Favourites</h2>
    <ul class="favourites" data-testid="favourites">
      {#each store.favourites as f (`${f.project}\n${f.command}`)}
        <li class="favourite">
          <button class="ghost item" title="Open {f.project}" onclick={() => store.select(f.project)}>
            <span class="text"><span class="name">{f.command}</span><span class="muted sub">{f.project}</span></span>
          </button>
          {#if store.running(f.project, f.command)}
            <button class="ghost act danger" aria-label="Stop {f.command} in {f.project}" onclick={() => store.stop(store.running(f.project, f.command)?.id ?? '')}><Icon name="stop" /></button>
          {:else}
            <button class="ghost act" aria-label="Run {f.command} in {f.project}" onclick={() => store.run(f.project, f.command)}><Icon name="play" /></button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  <h2>Projects</h2>
  <ul>
    {#each projects as p (p.name)}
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
    {/each}
  </ul>
  <button onclick={onadd}><Icon name="plus" /> Add project</button>
  <button class={['ghost', { current: store.view === 'graph' }]} onclick={() => store.showGraph()}><Icon name="graph" /> Dependencies</button>
</nav>

<style>
  nav { display: flex; flex-direction: column; gap: 8px; padding: 12px 10px; background: var(--panel); border-right: 1px solid var(--border); min-height: 0; }
  h2 { font-size: 13px; padding-left: 6px; }
  ul { list-style: none; margin: 0; padding: 0; flex: 1; overflow: auto; display: flex; flex-direction: column; gap: 2px; }
  .favourites { flex: none; max-height: 40%; }
  .favourite { display: flex; align-items: center; }
  .act { padding: 6px; color: var(--accent); }
  .act.danger { color: var(--danger); }
  .search { justify-content: flex-start; color: var(--muted); }
  kbd { margin-left: auto; font: inherit; font-size: 11.5px; }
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

<script lang="ts">
  import { onMount } from 'svelte';
  import { get } from '../lib/api';
  import { layoutGraph } from '../lib/graph';
  import { containersState } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import type { Graph } from '../lib/types';

  let graph = $state.raw<Graph | null>(null);
  let command = $state(''); // '' shows every command

  const commands = $derived([...new Set(graph?.edges.map((e) => e.fromCommand))].sort());
  const layout = $derived(graph && layoutGraph(graph.projects, graph.edges, command || null));

  onMount(async () => {
    try {
      graph = await get<Graph>('/api/graph');
      // "start" is the usual dependency chain.
      if (graph.edges.some((e) => e.fromCommand === 'start')) command = 'start';
    } catch (err) {
      store.fail(err);
    }
  });

  function stateOf(name: string): string {
    const p = store.projects?.find((x) => x.name === name);
    return p ? containersState(p) : '';
  }
  function onkeydown(e: KeyboardEvent, name: string) {
    if (e.key !== 'Enter' && e.key !== ' ') return;
    e.preventDefault();
    store.select(name);
  }
</script>

<header>
  <h1>Dependencies</h1>
  <label>Command
    <select bind:value={command}>
      <option value="">all commands</option>
      {#each commands as c (c)}<option>{c}</option>{/each}
    </select>
  </label>
</header>
<p class="muted">An arrow points from a project to what it needs. Starting the first also starts the second.</p>

{#if layout?.nodes.length}
  <div class="graph">
    <svg width={layout.width} height={layout.height} viewBox="0 0 {layout.width} {layout.height}" role="group" aria-label="Dependencies between projects">
      <defs>
        <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M 0 0 L 10 5 L 0 10 z" class="arrow" /></marker>
      </defs>
      {#each layout.edges as e (`${e.from}>${e.to}`)}
        <path class="edge" d="M {e.x1} {e.y1} C {e.c1x} {e.c1y}, {e.c2x} {e.c2y}, {e.x2} {e.y2}" marker-end="url(#arrow)"><title>{e.from} → {e.to}: {e.commands.join(', ')}</title></path>
      {/each}
      {#each layout.nodes as n (n.id)}
        {#if n.missing}
          <g class="node missing">
            <title>{n.id} is not in your projects</title>
            <rect x={n.x} y={n.y} width={n.w} height={n.h} rx="7" />
            <text x={n.x + n.w / 2} y={n.y + n.h / 2}>{n.id}</text>
          </g>
        {:else}
          <g class="node {stateOf(n.id)}" role="button" tabindex="0" aria-label="Open {n.id}" onclick={() => store.select(n.id)} onkeydown={(e) => onkeydown(e, n.id)}>
            <rect x={n.x} y={n.y} width={n.w} height={n.h} rx="7" />
            <text x={n.x + n.w / 2} y={n.y + n.h / 2}>{n.id}</text>
          </g>
        {/if}
      {/each}
    </svg>
  </div>
{:else if graph}
  <p class="muted">No project depends on another one{command ? ' for this command' : ''}.</p>
{/if}
{#each Object.entries(graph?.errors ?? {}) as [name, error] (name)}
  <div class="err-box">{name}: {error}</div>
{/each}

<style>
  header { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  h1 { font-size: 20px; }
  .graph { overflow: auto; }
  svg { display: block; margin: 0 auto; max-width: 100%; height: auto; }
  .edge { fill: none; stroke: var(--muted); stroke-width: 1.3; opacity: 0.7; }
  .arrow { fill: var(--muted); }
  .node[role='button'] { cursor: pointer; }
  rect { fill: var(--panel); stroke: var(--border); stroke-width: 1.5; }
  .up rect { stroke: var(--ok); }
  .partial rect { stroke: var(--warn); }
  .missing rect { stroke: var(--danger); stroke-dasharray: 4 3; }
  .node[role='button']:hover rect { fill: var(--accent-soft); }
  text { fill: var(--text); font-size: 12.5px; font-weight: 600; text-anchor: middle; dominant-baseline: central; }
</style>

<script lang="ts">
  import { get } from '../lib/api';
  import { plainText } from '../lib/output';
  import { store } from '../lib/store.svelte';
  import type { InfoItem } from '../lib/types';

  let { project }: { project: string } = $props();

  let items = $state.raw<InfoItem[] | null>(null);
  let loading = $state(false);

  async function load() {
    loading = true;
    try {
      items = await get<InfoItem[]>(`/api/projects/${encodeURIComponent(project)}/info`);
    } catch (err) {
      store.fail(err);
    } finally {
      loading = false;
    }
  }
</script>

<section>
  <header>
    <h2>Info</h2>
    <button onclick={load} disabled={loading}>{loading ? 'Loading…' : items ? 'Reload' : 'Show'}</button>
  </header>
  {#each items ?? [] as item (item.name)}
    <article>
      <h3>{item.name}</h3>
      {#if item.description}<p class="muted">{item.description}</p>{/if}
      {#if item.error}<div class="err-box">{item.error}</div>{/if}
      <pre class="output">{plainText(item.output) || '(no output)'}</pre>
    </article>
  {/each}
</section>

<style>
  section { display: flex; flex-direction: column; gap: 10px; }
  header { display: flex; align-items: center; gap: 10px; }
  h2 { font-size: 14px; }
  article { display: flex; flex-direction: column; gap: 4px; }
  .output { max-height: 260px; }
</style>

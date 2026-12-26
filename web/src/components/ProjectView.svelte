<script lang="ts">
  import { projectBadges } from '../lib/status';
  import { store } from '../lib/store.svelte';
  import Badges from './Badges.svelte';
  import CommandRow from './CommandRow.svelte';
  import Icon from './Icon.svelte';
  import InfoPanel from './InfoPanel.svelte';

  let { onremove }: { onremove: () => void } = $props();

  let refreshing = $state(false);
  const project = $derived(store.project);
  const detail = $derived(store.detail);
  // Favourites first, otherwise by name.
  const commands = $derived(
    detail?.commands.toSorted((a, b) => Number(store.isFavourite(detail.name, b.name)) - Number(store.isFavourite(detail.name, a.name))) ?? [],
  );

  async function refresh() {
    refreshing = true;
    await store.refresh();
    refreshing = false;
  }
</script>

{#if project}
  <header>
    <div class="title">
      <h1>{project.name}</h1>
      <button class="ghost" onclick={refresh} disabled={refreshing}><Icon name="refresh" /> Refresh</button>
      <button class="ghost" onclick={onremove}>Remove…</button>
    </div>
    <code class="muted">{project.dir}</code>
    <Badges badges={projectBadges(project)} />
  </header>

  {#if store.detailError}
    <div class="err-box" role="alert"><strong>This project's commands cannot be read.</strong><br />{store.detailError}</div>
  {/if}
  {#if detail}
    {#key detail.name}
      {#if detail.commands.length}
        <ul>
          {#each commands as command (command.name)}
            <CommandRow project={detail.name} {command} />
          {/each}
        </ul>
      {:else}
        <div class="empty">
          <h2>No commands yet</h2>
          <p class="muted">Commands come from a <code>.projector.yaml</code> file in the project's folder. If your team has one, get the latest version of the project, then refresh.</p>
        </div>
      {/if}
      {#if detail.hasInfo}<InfoPanel project={detail.name} />{/if}
    {/key}
  {/if}
{/if}

<style>
  header { display: flex; flex-direction: column; gap: 6px; align-items: flex-start; }
  .title { display: flex; align-items: center; gap: 4px; width: 100%; }
  h1 { font-size: 20px; margin-right: auto; overflow-wrap: anywhere; }
  code { overflow-wrap: anywhere; }
  ul { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 8px; }
  .empty { padding: 24px 0; display: flex; flex-direction: column; gap: 6px; max-width: 460px; }
  .empty h2 { font-size: 15px; }
</style>

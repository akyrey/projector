<script lang="ts">
  import { onMount } from 'svelte';
  import AddProjectDialog from './components/AddProjectDialog.svelte';
  import GraphView from './components/GraphView.svelte';
  import Icon from './components/Icon.svelte';
  import ProjectView from './components/ProjectView.svelte';
  import RemoveProjectDialog from './components/RemoveProjectDialog.svelte';
  import RunsPanel from './components/RunsPanel.svelte';
  import SearchDialog from './components/SearchDialog.svelte';
  import Sidebar from './components/Sidebar.svelte';
  import { store } from './lib/store.svelte';

  let adding = $state(false);
  let removing = $state('');
  let searching = $state(false);

  onMount(() => store.start());

  function onkeydown(e: KeyboardEvent) {
    if (e.key.toLowerCase() !== 'k' || !(e.metaKey || e.ctrlKey) || e.altKey || e.shiftKey) return;
    e.preventDefault();
    if (!store.signedOut && !document.querySelector('dialog[open]')) searching = true;
  }

  // The desktop app sends this when its notification about a run is clicked.
  function onshowrun(e: Event) {
    store.activeRun = (e as CustomEvent<string>).detail;
  }
  onMount(() => {
    window.addEventListener('projector:show-run', onshowrun);
    return () => window.removeEventListener('projector:show-run', onshowrun);
  });
</script>

<svelte:window {onkeydown} />

{#if store.signedOut}
  <main class="message">
    <h1>Not signed in</h1>
    <p>Open the link printed by <code>projector serve</code> in your terminal. It changes every time the server starts.</p>
  </main>
{:else}
  <div class="layout">
    <Sidebar onadd={() => (adding = true)} onsearch={() => (searching = true)} />
    <main>
      {#if store.info?.warning}<div class="warn-box">{store.info.warning}</div>{/if}
      {#if store.view === 'graph'}
        <GraphView />
      {:else if store.projects?.length === 0}
        <div class="message">
          <h1>Add your first project</h1>
          <p class="muted">Choose the folder of a project. The commands your team shares for it appear here, each with a Run button.</p>
          <button class="primary" onclick={() => (adding = true)}><Icon name="plus" /> Add project</button>
        </div>
      {:else}
        <ProjectView onremove={() => (removing = store.selected ?? '')} />
      {/if}
    </main>
    <RunsPanel />
  </div>
{/if}

{#if searching}<SearchDialog onclose={() => (searching = false)} />{/if}
{#if adding}<AddProjectDialog onclose={() => (adding = false)} />{/if}
{#if removing}<RemoveProjectDialog name={removing} onclose={() => (removing = '')} />{/if}
<div class="toast" role="alert">{#if store.toast}<p>{store.toast}</p>{/if}</div>

<style>
  .layout { height: 100%; display: grid; grid-template-columns: 220px minmax(300px, 1fr) minmax(300px, 1.1fr); }
  main { padding: 16px; overflow: auto; display: flex; flex-direction: column; gap: 14px; min-width: 0; }
  .message { max-width: 460px; margin: 12vh auto 0; display: flex; flex-direction: column; align-items: flex-start; gap: 10px; }
  .message h1 { font-size: 20px; }
  .toast { position: fixed; right: 16px; bottom: 16px; max-width: min(420px, calc(100vw - 32px)); }
  .toast p { background: var(--danger-soft); border: 1px solid var(--danger); border-radius: 8px; padding: 10px 14px; box-shadow: 0 4px 16px rgb(0 0 0 / 0.2); overflow-wrap: anywhere; }
  @media (max-width: 800px) {
    .layout { height: auto; grid-template-columns: minmax(0, 1fr); }
  }
</style>

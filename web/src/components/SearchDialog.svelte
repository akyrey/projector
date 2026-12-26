<script lang="ts">
  import { search, type SearchItem } from '../lib/search';
  import { store } from '../lib/store.svelte';
  import Icon from './Icon.svelte';

  let { onclose }: { onclose: () => void } = $props();

  let query = $state('');
  let active = $state(0);
  let dialog: HTMLDialogElement;
  let list: HTMLUListElement;
  const items = $derived(search(query, store.projects ?? [], store.commands, store.favourites));

  const open = (node: HTMLDialogElement) => {
    dialog = node;
    node.showModal();
  };

  function choose(item: SearchItem) {
    dialog.close();
    store.select(item.project);
    if (item.kind === 'command') void store.run(item.project, item.command);
  }

  function onkeydown(e: KeyboardEvent) {
    const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (step && items.length) {
      e.preventDefault();
      active = (active + step + items.length) % items.length;
      list.children[active]?.scrollIntoView({ block: 'nearest' });
    } else if (e.key === 'Enter' && !e.isComposing && items[active]) {
      e.preventDefault();
      choose(items[active]);
    }
  }

  // A click on the backdrop has the dialog itself as target; its content fills
  // it to the edges.
  const onbackdrop = (e: MouseEvent) => e.target === dialog && dialog.close();
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions (Esc closes it too) -->
<dialog {@attach open} {onclose} onclick={onbackdrop} aria-label="Search">
  <div class="content">
    <input
      role="combobox"
      aria-label="Search projects and commands"
      aria-expanded="true"
      aria-controls="search-results"
      aria-activedescendant={items.length ? `search-${active}` : undefined}
      placeholder="Search projects and commands"
      autocomplete="off"
      spellcheck="false"
      bind:value={query}
      oninput={() => (active = 0)}
      {onkeydown}
    />
    <ul id="search-results" role="listbox" aria-label="Results" bind:this={list}>
      {#each items as item, i (`${item.project}\n${item.command}`)}
        <!-- svelte-ignore a11y_click_events_have_key_events (the input handles the keys) -->
        <li id="search-{i}" role="option" aria-selected={i === active} onclick={() => choose(item)} onpointermove={() => (active = i)}>
          <span class="name">{item.command || item.project}</span>
          <span class="muted rest">{[item.command && item.project, item.description].filter(Boolean).join(' · ')}</span>
          <span class="action">
            {#if item.kind === 'command'}<Icon name="play" /> Run{:else}Open{/if}
          </span>
        </li>
      {/each}
    </ul>
    {#if !items.length}<p class="muted">Nothing matches.</p>{/if}
  </div>
</dialog>

<style>
  dialog { padding: 0; margin-top: 12vh; width: min(560px, calc(100vw - 32px)); }
  .content { padding: 10px; display: flex; flex-direction: column; gap: 8px; }
  input { font-size: 15px; padding: 8px 10px; }
  ul { list-style: none; margin: 0; padding: 0; max-height: 50vh; overflow: auto; }
  li { display: flex; align-items: center; gap: 10px; padding: 7px 10px; border-radius: var(--radius); cursor: pointer; }
  li[aria-selected='true'] { background: var(--accent-soft); }
  .name { font-weight: 600; white-space: nowrap; }
  .rest { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .action { visibility: hidden; display: inline-flex; align-items: center; gap: 4px; font-size: 12px; color: var(--accent); }
  li[aria-selected='true'] .action { visibility: visible; }
  p { padding: 0 10px 6px; }
</style>

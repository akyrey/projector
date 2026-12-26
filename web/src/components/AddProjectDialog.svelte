<script lang="ts">
  import { send } from '../lib/api';
  import { folderName } from '../lib/status';
  import { store } from '../lib/store.svelte';

  let { onclose }: { onclose: () => void } = $props();

  let path = $state('');
  let name = $state('');
  let named = $state(false); // the user typed a name: stop suggesting one
  let error = $state('');
  let busy = $state(false);

  const open = (dialog: HTMLDialogElement) => dialog.showModal();

  function setPath(value: string) {
    path = value;
    if (!named) name = folderName(value);
  }

  async function choose() {
    error = '';
    try {
      const picked = await send<{ path: string }>('POST', '/api/pick-folder');
      if (picked.path) setPath(picked.path);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    }
  }

  async function add(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await store.addProject(name.trim(), path.trim());
      onclose();
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err);
      error = message.replace(/^invalid project: /, '');
    } finally {
      busy = false;
    }
  }
</script>

<dialog {@attach open} {onclose} aria-labelledby="add-title">
  <form onsubmit={add}>
    <h1 id="add-title">Add a project</h1>
    <label>
      Folder
      <span class="folder">
        <input class="mono" value={path} oninput={(e) => setPath(e.currentTarget.value)} placeholder="/home/me/code/my-project" required spellcheck="false" autocomplete="off" />
        {#if store.info?.canPickFolder}<button type="button" onclick={choose}>Choose…</button>{/if}
      </span>
    </label>
    <label>
      Name
      <input bind:value={name} oninput={() => (named = name !== '')} required autocomplete="off" />
    </label>
    {#if error}<div class="err-box" role="alert">{error}</div>{/if}
    <div class="buttons">
      <button type="button" onclick={(e) => e.currentTarget.closest('dialog')?.close()}>Cancel</button>
      <button class="primary" disabled={busy}>Add project</button>
    </div>
  </form>
</dialog>

<style>
  label { display: flex; flex-direction: column; gap: 4px; font-weight: 600; }
  input { font-weight: 400; min-width: 0; }
  .folder { display: flex; gap: 6px; }
  .folder input { flex: 1; }
</style>

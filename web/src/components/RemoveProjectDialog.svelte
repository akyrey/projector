<script lang="ts">
  import { store } from '../lib/store.svelte';

  let { name, onclose }: { name: string; onclose: () => void } = $props();

  const open = (dialog: HTMLDialogElement) => dialog.showModal();

  async function remove() {
    try {
      await store.removeProject(name);
    } catch (err) {
      store.fail(err);
    }
    onclose();
  }
</script>

<dialog {@attach open} {onclose} aria-labelledby="remove-title">
  <form method="dialog">
    <h1 id="remove-title">Remove {name} from the list?</h1>
    <p>Its folder and files stay where they are. You can add it again later.</p>
    <div class="buttons">
      <!-- svelte-ignore a11y_autofocus (the safe choice gets the focus when the dialog opens) -->
      <button autofocus>Cancel</button>
      <button type="button" class="danger" onclick={remove}>Remove</button>
    </div>
  </form>
</dialog>

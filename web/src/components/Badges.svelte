<script lang="ts">
  import type { Badge } from '../lib/status';
  let { badges }: { badges: Badge[] } = $props();
</script>

<span class="badges">
  {#each badges as b (b.text)}
    <span class="badge {b.tone}" title={b.title}>{b.text}</span>
  {/each}
</span>

<style>
  .badges { display: inline-flex; flex-wrap: wrap; gap: 5px; }
  .badge {
    border: 1px solid var(--border); border-radius: 999px; padding: 0 8px;
    background: var(--panel-2); font-size: 11.5px; line-height: 19px; white-space: nowrap;
  }
  .ok { color: var(--ok); }
  .warn { color: var(--warn); }
  .err { color: var(--danger); }
  .info { color: var(--info); }
</style>

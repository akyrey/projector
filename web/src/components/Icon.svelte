<script lang="ts" module>
  export type IconName = 'plus' | 'play' | 'stop' | 'refresh' | 'graph' | 'copy';

  // Stroke paths on a 24px grid.
  const PATHS: Record<IconName, string> = {
    plus: 'M12 5v14M5 12h14',
    play: 'M7 4.5v15l12-7.5z',
    stop: 'M6 6h12v12H6z',
    refresh: 'M21 12a9 9 0 1 1-2.64-6.36M21 3v6h-6',
    graph: 'M12 8v4M6 16v-4h12v4M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6z',
    copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  };
</script>

<script lang="ts">
  let { name }: { name: IconName } = $props();
</script>

<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={PATHS[name]} />
</svg>

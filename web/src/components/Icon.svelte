<script lang="ts" module>
  export type IconName = 'plus' | 'play' | 'stop' | 'refresh' | 'graph' | 'copy' | 'star' | 'search' | 'terminal';

  // Stroke paths on a 24px grid.
  const PATHS: Record<IconName, string> = {
    plus: 'M12 5v14M5 12h14',
    play: 'M7 4.5v15l12-7.5z',
    stop: 'M6 6h12v12H6z',
    refresh: 'M21 12a9 9 0 1 1-2.64-6.36M21 3v6h-6',
    graph: 'M12 8v4M6 16v-4h12v4M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6z',
    star: 'M12 3l2.7 5.8 6.3.8-4.6 4.3 1.2 6.3L12 17.1l-5.6 3.1 1.2-6.3L3 9.6l6.3-.8z',
    search: 'M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM16 16l5 5',
    terminal: 'M4 6l6 6-6 6M12 18h8',
    copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  };
</script>

<script lang="ts">
  let { name, filled = false }: { name: IconName; filled?: boolean } = $props();
</script>

<svg width="14" height="14" viewBox="0 0 24 24" fill={filled ? 'currentColor' : 'none'} stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
  <path d={PATHS[name]} />
</svg>

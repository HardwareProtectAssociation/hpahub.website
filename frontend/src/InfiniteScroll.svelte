<script>
  import { createEventDispatcher, onDestroy, onMount } from 'svelte';
  import { t } from './i18n.js';

  export let hasMore = false;
  export let loading = false;
  export let error = '';
  export let label = '正在加载…';
  $: loadingLabel = $t(label);

  const dispatch = createEventDispatcher();
  let sentinel;
  let visible = false;
  let requested = false;
  let observer;

  onMount(() => {
    if (!sentinel || !('IntersectionObserver' in window)) return;
    observer = new IntersectionObserver(([entry]) => {
      visible = entry.isIntersecting;
    }, { rootMargin: '320px 0px' });
    observer.observe(sentinel);
  });

  $: if (!loading) requested = false;
  $: if (visible && hasMore && !loading && !error && !requested) {
    requested = true;
    dispatch('load');
  }

  onDestroy(() => observer?.disconnect());
</script>

<div bind:this={sentinel} class="infinite-scroll-sentinel" aria-live="polite">
  {#if loading}<span role="status">{loadingLabel}</span>{/if}
</div>

<style>
  .infinite-scroll-sentinel { min-height: 1px; display: grid; place-items: center; color: var(--ink-muted); font-size: 13px; }
</style>

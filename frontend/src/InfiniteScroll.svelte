<script>
  import { createEventDispatcher, onDestroy, onMount, tick } from 'svelte';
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

  async function reobserve() {
    await tick();
    if (!observer || !sentinel || loading) return;
    observer.unobserve(sentinel);
    observer.observe(sentinel);
  }
  function retry() {
    const container = sentinel?.parentElement;
    if (container) {
      if (!container.hasAttribute('tabindex')) container.tabIndex = -1;
      container.focus({ preventScroll: true });
    }
    dispatch('load');
  }
  $: if (!loading) {
    requested = false;
    visible = false;
    reobserve();
  }
  $: if (visible && hasMore && !loading && !error && !requested) {
    requested = true;
    visible = false;
    dispatch('load');
  }

  onDestroy(() => { observer?.disconnect(); observer = null; });
</script>

<div bind:this={sentinel} class="infinite-scroll-sentinel" aria-live="polite" tabindex="-1">
  {#if loading}<span role="status">{loadingLabel}</span>{/if}
  {#if error && hasMore && !loading}<button type="button" on:click={retry}>{$t('重试')}</button>{/if}
</div>

<style>
  .infinite-scroll-sentinel { min-height: 1px; display: grid; place-items: center; color: var(--ink-muted); font-size: 13px; }
  button { min-height: 44px; padding: 8px 16px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); }
  button:hover { border-color: var(--border-strong); background: var(--surface-tint); }
</style>

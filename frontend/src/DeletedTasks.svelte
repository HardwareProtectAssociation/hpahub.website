<script>
  import { onMount } from 'svelte';
  import { createEventDispatcher } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let token = '';
  const dispatch = createEventDispatcher();
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}`;
  let items = [], offset = 0, hasMore = true, loading = false, error = '', busy = false;
  async function load(reset = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`${base}/deleted-tasks?offset=${reset ? 0 : offset}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('已删除任务加载失败。');
      const page = await response.json();
      items = reset ? page.items : [...items, ...page.items]; offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  async function restore(item) {
    if (busy) return;
    busy = true; error = '';
    try {
      const response = await fetch(`${base}/tasks/${encodeURIComponent(item.id)}/restore`, { method: 'POST', headers: { Authorization: `Bearer ${token}` } });
      if (!response.ok) throw new Error('任务恢复失败。');
      await load(true); dispatch('restored');
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => load(true));
</script>
<section aria-label={$t('已删除任务')}>
  {#if error}<p role="alert">{$t(error)}</p>{/if}
  {#if !items.length && !loading && !error}<p>{$t('没有可恢复的任务。')}</p>{/if}
  <ul>{#each items as item (item.id)}<li><span>{item.title} <time>{item.deletedAt}</time></span><button class="secondary" type="button" disabled={busy} on:click={() => restore(item)}>{$t('恢复')}</button></li>{/each}</ul>
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load()} />{/if}
</section>
<style>ul { padding: 0; list-style: none; } li { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 8px 0; } time { color: var(--ink-muted); font-size: 12px; }</style>

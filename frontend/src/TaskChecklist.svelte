<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let taskId;
  export let token = '';
  export let canWrite = false;
  const dispatch = createEventDispatcher();
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(taskId)}/checklist`;
  let items = [], offset = 0, hasMore = true, loading = false, busy = false, error = '', title = '';
  async function load(reset = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`${base}?offset=${reset ? 0 : offset}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('清单加载失败。');
      const page = await response.json();
      items = reset ? page.items : [...items, ...page.items]; offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  async function change(method, item = null) {
    if (busy || loading || (method === 'POST' && !title.trim())) return;
    busy = true; error = '';
    try {
      const payload = method === 'POST' ? { title: title.trim(), done: false } : { title: item?.title, done: !item?.done };
      const response = await fetch(base + (item ? `/${encodeURIComponent(item.id)}` : ''), { method, headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, ...(method === 'DELETE' ? {} : { body: JSON.stringify(payload) }) });
      if (!response.ok) throw new Error('清单保存失败。');
      if (method === 'POST') title = '';
      await load(true); dispatch('updated');
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => load(true));
</script>
<section aria-label={$t('任务清单')}>
  <h4>{$t('任务清单')}</h4>
  {#if error}<p role="alert">{$t(error)}</p>{/if}
  {#if !items.length && !loading && !error}<p>{$t('暂无清单项目。')}</p>{/if}
  <ul>{#each items as item (item.id)}<li><label><input type="checkbox" checked={item.done} disabled={!canWrite || busy || loading} on:change={() => change('PATCH', item)} /> <span>{item.title}</span></label>{#if canWrite}<button type="button" class="secondary" disabled={busy || loading} on:click={() => change('DELETE', item)}>{$t('移除')}</button>{/if}</li>{/each}</ul>
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load()} />{/if}
  {#if canWrite}<div class="add"><label>{$t('新增清单项目')}<input bind:value={title} maxlength="500" /></label><button class="primary" type="button" disabled={busy || loading || !title.trim()} on:click={() => change('POST')}>{$t('添加')}</button></div>{/if}
</section>
<style>
  h4 { margin: 0 0 8px; } ul { padding: 0; list-style: none; } li { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 6px 0; } li label { display: flex; align-items: center; gap: 8px; } input[type="checkbox"] { width: auto; } .add { display: flex; align-items: end; gap: 8px; } .add label { flex: 1; }
</style>

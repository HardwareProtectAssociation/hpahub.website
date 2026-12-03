<script>
  import { createEventDispatcher, onDestroy, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let token;
  export let selected = [];
  const dispatch = createEventDispatcher();
  let query = '', items = [], offset = 0, hasMore = false, loading = false, error = '', timer, controller;
  let names = {};
  async function load(append = false) {
    if (append && loading) return;
    controller?.abort(); controller = new AbortController(); const active = controller;
    loading = true; error = '';
    try {
      const params = new URLSearchParams({ offset: String(append ? offset : 0), q: query.trim() });
      const response = await fetch(`/api/hpahub/me/profile-visibility/members?${params}`, { signal: active.signal, headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('成员加载失败。');
      const data = await response.json();
      if (active !== controller) return;
      items = append ? [...items, ...data.items] : data.items; offset = data.nextOffset; hasMore = data.hasMore;
      names = { ...names, ...Object.fromEntries(data.items.map(item => [item.id, item.name || item.identityCode || item.id])) };
    } catch (err) { if (err.name !== 'AbortError') error = err.message; }
    finally { if (active === controller) loading = false; }
  }
  function search() {
    clearTimeout(timer); controller?.abort(); controller = null;
    items = []; offset = 0; hasMore = false; loading = true; error = '';
    timer = setTimeout(() => load(), 250);
  }
  function toggle(id, checked) { dispatch('change', checked ? [...new Set([...selected, id])] : selected.filter((item) => item !== id)); }
  onMount(() => load());
  onDestroy(() => { clearTimeout(timer); controller?.abort(); });
</script>
<div class="picker">
  <label>{$t('指定成员')}<input type="search" bind:value={query} on:input={search} placeholder={$t('搜索成员或编号')} /></label>
  {#if selected.length}<div class="selected">{#each selected as id}<button type="button" on:click={() => toggle(id, false)} aria-label={$t('移除成员 {name}', { name: names[id] || id })}>{names[id] || id} ×</button>{/each}</div>{/if}
  <div class="results">{#each items as member (member.id)}<label><input type="checkbox" checked={selected.includes(member.id)} on:change={(event) => toggle(member.id, event.currentTarget.checked)} /> {member.name} · {member.identityCode}</label>{/each}{#if !items.length && !loading && !error}<p>{$t('没有匹配的成员。')}</p>{/if}{#if loading}<p role="status">{$t('正在加载…')}</p>{/if}{#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}</div>
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !hasMore}<button type="button" class="secondary" on:click={() => load()}>{$t('重试')}</button>{/if}{/if}
</div>
<style>
  .picker, .picker > label { display:grid; gap:8px; } input[type="search"] { width:100%; padding:8px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-primary); font:inherit; } .results { max-height:220px; overflow:auto; padding:8px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); } .results label { display:block; padding:6px; } .results p { margin:6px; color:var(--ink-muted); } .selected { display:flex; gap:6px; flex-wrap:wrap; }
</style>

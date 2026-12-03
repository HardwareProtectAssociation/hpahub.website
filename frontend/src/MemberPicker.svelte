<script>
  import { onDestroy, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';

  export let token = '';
  export let value = '';
  export let excludeId = '';
  export let selectedName = '';
  let items = [], offset = 0, hasMore = true, loading = false, error = '';
  const controller = new AbortController();

  async function load() {
    if (loading || !hasMore) return;
    loading = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/members?offset=${offset}`, { signal: controller.signal, headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) throw new Error('成员加载失败。');
      const page = await response.json();
      items = [...items, ...page.items.filter((item) => item.id && item.id !== excludeId)];
      offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { if (err.name !== 'AbortError') error = err.message; } finally { loading = false; }
  }
  onMount(load);
  onDestroy(() => controller.abort());
</script>

<fieldset class="member-picker">
  <legend>{$t('收件人')}</legend>
  <div class="results">
    {#if value && selectedName && !items.some((item) => item.id === value)}
      <label><input type="radio" bind:group={value} value={value} /> {selectedName}</label>
    {/if}
    {#each items as member (member.id)}
      <label><input type="radio" bind:group={value} value={member.id} on:change={() => selectedName = member.name || member.identityCode} /> <span>{member.name || member.identityCode}</span>{#if member.identityCode}<small>{member.identityCode}</small>{/if}</label>
    {/each}
    {#if error}<p role="alert">{$t(error)}</p>{:else if !items.length && !loading && !hasMore}<p>{$t('没有匹配的成员。')}</p>{/if}
    <InfiniteScroll {hasMore} {loading} {error} on:load={load} />
  </div>
</fieldset>

<style>
  .member-picker { min-width: 0; margin: 0; padding: 0; border: 0; color: var(--ink-secondary); }
  legend { margin-bottom: 7px; }
  .results { max-height: 240px; overflow: auto; padding: 6px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); }
  label { display: flex; align-items: center; gap: 10px; min-height: 44px; padding: 8px; border-radius: var(--radius-sm); cursor: pointer; }
  label:hover { background: var(--surface-tint); }
  label:has(input:checked) { background: var(--surface-tint); color: var(--ink-primary); }
  small { margin-left: auto; color: var(--ink-muted); }
  p { margin: 8px; }
</style>

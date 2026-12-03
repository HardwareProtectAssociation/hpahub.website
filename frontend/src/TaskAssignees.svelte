<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let token = '';
  export let value = [];
  export let disabled = false;

  const dispatch = createEventDispatcher();
  let participants = [], offset = 0, hasMore = false, loading = false, error = '';
  async function load(append = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/projects/${encodeURIComponent(projectId)}/participants?offset=${append ? offset : 0}`, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) throw new Error('协作者加载失败。');
      const page = await response.json();
      participants = append ? [...participants, ...page.items] : page.items;
      offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  function toggle(id, checked) {
    if (disabled) return;
    const next = checked ? [...new Set([...value, id])] : value.filter((item) => item !== id);
    if (next.length > 10) { error = '每个任务最多添加 10 位负责人。'; return; }
    value = next; dispatch('change', value);
  }
  onMount(() => load());
</script>

<fieldset class="assignees" disabled={disabled}>
  <legend>{$t('负责人')}</legend>
  {#each participants as person (person.id)}
    <label>{#if person.avatarUrl}<img src={person.avatarUrl} alt="" loading="lazy" />{:else}<span class="avatar" aria-hidden="true"></span>{/if}<input type="checkbox" checked={value.includes(person.id)} on:change={(event) => toggle(person.id, event.currentTarget.checked)} />{person.name}</label>
  {/each}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if error}<p class="error" role="alert">{$t(error)}</p>{/if}
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
</fieldset>

<style>
  .assignees { display:flex; flex-wrap:wrap; gap:10px 14px; margin:0; padding:10px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); }
  legend { padding:0 4px; color:var(--ink-secondary); font-size:13px; }
  label { display:inline-flex; align-items:center; gap:6px; font-size:13px; }
  img,.avatar { width:24px; height:24px; border-radius:50%; object-fit:cover; background:var(--surface-tint); }
  .error { width:100%; color:var(--color-danger); }
</style>

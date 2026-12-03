<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let taskId;
  export let token = '';
  export let canWrite = false;
  const dispatch = createEventDispatcher();
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks`;
  const endpoint = `${base}/${encodeURIComponent(taskId)}/predecessors`;
  let selected = [], candidates = [], selectedOffset = 0, candidateOffset = 0, selectedMore = true, candidateMore = true;
  let selectedLoading = false, candidateLoading = false, selectedError = '', candidateError = '', busy = false, actionError = '';

  async function loadSelected(reset = false) {
    if (selectedLoading) return;
    selectedLoading = true; selectedError = '';
    try {
      const response = await fetch(`${endpoint}?offset=${reset ? 0 : selectedOffset}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('前置任务加载失败。');
      const page = await response.json();
      selected = reset ? page.items : [...selected, ...page.items];
      selectedOffset = page.nextOffset; selectedMore = page.hasMore;
      dispatch('change', { hasPredecessors: selected.length > 0 });
    } catch (err) { selectedError = err.message; } finally { selectedLoading = false; }
  }
  async function loadCandidates() {
    if (candidateLoading || !candidateMore) return;
    candidateLoading = true; candidateError = '';
    try {
      const response = await fetch(`${base}?offset=${candidateOffset}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('任务加载失败。');
      const page = await response.json();
      candidates = [...candidates, ...page.items.filter((item) => item.id !== taskId)];
      candidateOffset = page.nextOffset; candidateMore = page.hasMore;
    } catch (err) { candidateError = err.message; } finally { candidateLoading = false; }
  }
  async function change(id, method) {
    if (busy) return;
    busy = true; actionError = '';
    try {
      const response = await fetch(`${endpoint}/${encodeURIComponent(id)}`, { method, headers: { Authorization: `Bearer ${token}` } });
      if (!response.ok) throw new Error('前置任务更新失败，请检查任务日期与依赖关系。');
      await loadSelected(true);
      dispatch('updated');
    } catch (err) { actionError = err.message; } finally { busy = false; }
  }
  onMount(() => { loadSelected(true); if (canWrite) loadCandidates(); });
</script>

<section aria-label={$t('前置任务')}>
  <h4>{$t('前置任务')}</h4>
  {#if actionError}<p role="alert">{$t(actionError)}</p>{/if}
  {#if selectedError}<p role="alert">{$t(selectedError)}</p>{/if}
  {#if !selected.length && !selectedLoading && !selectedError}<p>{$t('没有前置任务。')}</p>{/if}
  <ul>{#each selected as item (item.id)}<li><span>{item.title}</span>{#if canWrite}<button type="button" class="secondary" disabled={busy} on:click={() => change(item.id, 'DELETE')}>{$t('移除')}</button>{/if}</li>{/each}</ul>
  {#if selectedMore}<InfiniteScroll hasMore={selectedMore} loading={selectedLoading} error={selectedError} on:load={() => loadSelected()} />{/if}
  {#if canWrite}
    <details><summary>{$t('添加前置任务')}</summary><div class="candidates">
      {#each candidates as item (item.id)}<div><span>{item.title}</span><button class="secondary" type="button" disabled={busy || selected.some((row) => row.id === item.id)} on:click={() => change(item.id, 'POST')}>{$t('添加')}</button></div>{/each}
      {#if candidateError}<p role="alert">{$t(candidateError)}</p>{/if}
      {#if !candidateLoading && !candidateMore && !candidates.length}<p>{$t('暂无任务。')}</p>{/if}
      <InfiniteScroll hasMore={candidateMore} loading={candidateLoading} error={candidateError} on:load={loadCandidates} />
    </div></details>
  {/if}
</section>

<style>
  section { margin: 12px 0; } h4 { margin: 0 0 8px; } ul { list-style: none; padding: 0; } li, .candidates > div { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding: 5px 0; } .candidates { max-height: 240px; overflow: auto; } summary { cursor: pointer; }
</style>

<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import Select from './Select.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let token = '';
  export let canWrite = false;

  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}`;
  let items = [], permissions = {}, offset = 0, hasMore = false, loading = false, busy = false, error = '';
  async function load(append = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`${base}/applications?offset=${append ? offset : 0}`, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) throw new Error('申请加载失败。');
      const page = await response.json();
      items = append ? [...items, ...page.items] : page.items;
      offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  async function review(item, status) {
    if (busy || !canWrite) return;
    busy = true; error = '';
    try {
      const body = { status, ...(status === 'accepted' ? { permission: permissions[item.id] || 'read' } : {}) };
      const response = await fetch(`${base}/applications/${encodeURIComponent(item.id)}`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
      if (!response.ok) throw new Error('审批失败，请重试。');
      await load();
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => load());
</script>

<section class="applications" aria-labelledby="applications-title">
  <header><div><p>{$t('项目协作')}</p><h2 id="applications-title">{$t('加入申请')}</h2></div><span>{$t('申请审批')}</span></header>
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
  {#if items.length}
    <ul>{#each items as item (item.id)}<li><div class="applicant"><strong>{item.name}</strong><p>{item.message}</p><small>{[item.profession, item.ability, item.time].filter(Boolean).join(' · ')}</small></div><div class="review-actions">{#if canWrite}<Select value={permissions[item.id] || 'read'} ariaLabel={$t('批准权限')} disabled={busy} options={[{ value:'read', label:$t('只读') }, { value:'write', label:$t('读写') }]} on:value={(event) => permissions = { ...permissions, [item.id]: event.detail }} /><button type="button" class="primary" disabled={busy} on:click={() => review(item, 'accepted')}>{$t('通过')}</button><button type="button" class="secondary" disabled={busy} on:click={() => review(item, 'rejected')}>{$t('拒绝')}</button>{:else}<span>{$t('等待有写权限的参与者审批。')}</span>{/if}</div></li>{/each}</ul>
  {:else if !loading && !error}<p class="empty">{$t('暂无待处理申请。')}</p>{/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
</section>

<style>
  .applications { margin:28px 0; padding:24px; border:1px solid var(--border-subtle); border-radius:var(--radius-md); background:var(--surface); }
  header,li,.review-actions { display:flex; align-items:center; justify-content:space-between; gap:14px; flex-wrap:wrap; }
  header p { margin:0; color:var(--ink-muted); font-size:12px; } h2 { margin:2px 0 0; font-size:22px; }
  header > span { color:var(--ink-muted); font-size:13px; }
  ul { margin:20px 0 0; padding:0; list-style:none; }
  li { align-items:flex-start; padding:16px 0; border-top:1px solid var(--border-subtle); }
  .applicant { flex:1 1 260px; min-width:0; } .applicant p { margin:6px 0; overflow-wrap:anywhere; } .applicant small { color:var(--ink-muted); }
  .review-actions { justify-content:flex-end; } .review-actions > span { color:var(--ink-muted); font-size:13px; }
  .empty { padding:20px 0; color:var(--ink-muted); }
  @media(max-width:600px) { .applications { padding:16px; } .review-actions { justify-content:flex-start; } }
</style>

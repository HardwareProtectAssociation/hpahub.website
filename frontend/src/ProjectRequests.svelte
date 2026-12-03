<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import ProjectRequestComments from './ProjectRequestComments.svelte';
  export let projectId;
  export let token = '';
  let items = [], offset = 0, hasMore = false, loading = false, canWrite = false, error = '', open = false, title = '', description = '', busy = false;
  let expanded = '';
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}/requests`;
  async function load(append = false) {
    if (loading) return; loading = true; error = '';
    try {
      const res = await fetch(`${base}?offset=${append ? offset : 0}`, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!res.ok) throw new Error('资源请求加载失败。');
      const data = await res.json(); items = append ? [...items, ...data.items] : data.items; offset = data.nextOffset; hasMore = data.hasMore; canWrite = data.canWrite;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  async function submit() {
    if (busy || !title.trim() || !description.trim()) return; busy = true; error = '';
    try {
      const res = await fetch(base, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ title: title.trim(), description: description.trim() }) });
      if (!res.ok) throw new Error('资源请求保存失败。');
      title = ''; description = ''; open = false; await load();
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  async function toggle(item, reason = '') {
    if (busy) return; busy = true; error = '';
    try {
      const status = item.status === 'open' ? 'closed' : 'open';
      const res = await fetch(`${base}/${encodeURIComponent(item.id)}`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ status, reason }) });
      if (!res.ok) throw new Error('资源请求保存失败。');
      const updated = await res.json();
      items = items.map((row) => row.id === item.id ? { ...row, ...updated } : row);
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => load());
</script>

<section class="requests project-panel" aria-labelledby="requests-title">
  <header><div><p>{$t('对外协作')}</p><h2 id="requests-title">{$t('资源请求')}</h2></div>{#if canWrite}<button class="primary" type="button" on:click={() => open = !open}>{$t('新建请求')}</button>{/if}</header>
  {#if open}<form on:submit|preventDefault={submit}><label>{$t('请求标题')}<input bind:value={title} maxlength="160" required /></label><label>{$t('请求说明')}<textarea bind:value={description} maxlength="20000" rows="4" required></textarea></label><div class="actions"><button class="primary" disabled={busy}>{$t('提交请求')}</button><button type="button" on:click={() => open = false}>{$t('取消')}</button></div></form>{/if}
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !items.length}<button type="button" class="secondary" on:click={() => load()}>{$t('重试')}</button>{/if}{/if}
  {#if items.length}<ul>{#each items as item (item.id)}<li><div><span class:closed={item.status === 'closed'} class="status">{$t(item.status === 'open' ? '进行中' : item.closeReason === 'resolved' ? '已解决' : item.closeReason === 'not_needed' ? '不再需要' : '已关闭')}</span><h3>{item.title}</h3><p>{item.description}</p>{#if item.closedAt}<p>{$t('关闭人')}：{item.closedBy} · {$t('关闭时间')}：<time>{item.closedAt}</time></p>{/if}</div>{#if canWrite}<div class="actions">{#if item.status === 'open'}<button type="button" disabled={busy} on:click={() => toggle(item, 'resolved')}>{$t('已解决')}</button><button type="button" disabled={busy} on:click={() => toggle(item, 'not_needed')}>{$t('不再需要')}</button>{:else}<button type="button" disabled={busy} on:click={() => toggle(item)}>{$t('重新开启')}</button>{/if}</div>{/if}<button type="button" on:click={() => expanded = expanded === item.id ? '' : item.id}>{$t(expanded === item.id ? '收起评论' : '查看评论')}</button>{#if expanded === item.id}{#key item.id}<ProjectRequestComments url={`${base}/${encodeURIComponent(item.id)}/comments`} {token} />{/key}{/if}</li>{/each}</ul>{:else if !loading && !error}<p class="empty">{$t('暂无资源请求。')}</p>{/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
</section>

<style>
  .requests { margin:28px 0; }
  header, li, .actions { display:flex; justify-content:space-between; align-items:flex-start; gap:16px; flex-wrap:wrap; } header p { margin:0 0 5px; color:var(--ink-muted); font-size:12px; } h2 { margin:0; font-size:24px; } ul { padding:0; margin:20px 0 0; list-style:none; } li { padding:16px 0; border-top:1px solid var(--border-subtle); } h3 { display:inline; margin:0 0 0 8px; font-size:16px; } li p { margin:10px 0 0; color:var(--ink-muted); white-space:pre-wrap; overflow-wrap:anywhere; } .status { display:inline-block; padding:3px 8px; border-radius:999px; background:var(--accent-soft); color:var(--accent-deep); font-size:12px; } .status.closed { background:var(--surface-soft); color:var(--ink-muted); } form { display:grid; gap:14px; margin-top:20px; } label { display:grid; gap:6px; } input, textarea { min-height:44px; padding:10px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-primary); font:inherit; } .actions { justify-content:flex-start; } .actions button:not(.primary):not(.secondary), li > button:not(.primary):not(.secondary) { min-height:40px; padding:0 14px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-secondary); } .actions button:not(.primary):not(.secondary):hover, li > button:not(.primary):not(.secondary):hover { border-color:var(--border-strong); background:var(--surface-tint); } .empty { color:var(--ink-muted); margin:20px 0 0; }
</style>

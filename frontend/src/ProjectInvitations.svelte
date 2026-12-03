<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';

  export let token;
  let invitations = [];
  let offset = 0;
  let hasMore = false;
  let loading = false;
  let error = '';
  let busy = false;
  let notice = '';
  let acceptedProject = null;

  async function load(append = false) {
    if (loading) return;
    loading = true;
    error = '';
    try {
      const response = await fetch(`/api/hpahub/me/project-invitations?offset=${append ? offset : 0}`, {
        headers: { Authorization: `Bearer ${token}` }, cache: 'no-store',
      });
      if (!response.ok) throw new Error('邀请加载失败。');
      const page = await response.json();
      invitations = append ? [...invitations, ...page.items] : page.items;
      offset = page.nextOffset;
      hasMore = page.hasMore;
    } catch (err) {
      error = err.message || String(err);
    } finally {
      loading = false;
    }
  }

  async function respond(item, status) {
    if (busy) return;
    busy = true;
    error = '';
    notice = '';
    try {
      const response = await fetch(`/api/hpahub/me/project-invitations/${encodeURIComponent(item.id)}`, {
        method: 'PATCH',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ status }),
      });
      if (!response.ok) throw new Error('邀请处理失败，请刷新后重试。');
      invitations = invitations.filter((invite) => invite.id !== item.id);
      if (status === 'accepted') {
        acceptedProject = { id: item.projectId, title: item.projectTitle };
        notice = '已加入项目。';
      }
    } catch (err) {
      error = err.message || String(err);
    } finally {
      busy = false;
    }
  }

  onMount(() => load());
</script>

{#if invitations.length || loading || error || notice}
  <section class="invitations" aria-labelledby="invitations-title">
    <header><div><p>{$t('项目协作')}</p><h2 id="invitations-title">{$t('项目邀请')}</h2></div></header>
    {#if notice}<p class="message success" role="status">{$t(notice)} {#if acceptedProject}<a href={'/showcase/' + encodeURIComponent(acceptedProject.id)}>{$t('查看项目')} · {acceptedProject.title}</a>{/if}</p>{/if}
    {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
    {#if invitations.length}
      <ul>{#each invitations as item (item.id)}
        <li>
          <div><h3>{item.projectTitle}</h3><p>{$t('邀请人')}：{item.inviter}</p><small>{$t(item.permission === 'write' ? '读写' : '只读')}</small></div>
          <div class="actions"><button type="button" class="primary" disabled={busy} on:click={() => respond(item, 'accepted')}>{$t('接受邀请')}</button><button type="button" class="secondary" disabled={busy} on:click={() => respond(item, 'declined')}>{$t('拒绝邀请')}</button></div>
        </li>
      {/each}</ul>
    {:else if !loading && !error && !notice}<p class="empty">{$t('暂无待处理邀请。')}</p>{/if}
    {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
    {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}
  </section>
{/if}

<style>
  .invitations { margin: 0 0 24px; padding: 20px 24px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); }
  header, li, .actions { display:flex; align-items:center; justify-content:space-between; gap:14px; flex-wrap:wrap; }
  header p { margin:0; color:var(--ink-muted); font-size:12px; }
  h2 { margin:2px 0 0; font-size:20px; }
  ul { margin:12px 0 0; padding:0; list-style:none; }
  li { padding:14px 0; border-top:1px solid var(--border-subtle); }
  h3 { margin:0; font-size:16px; }
  li p { margin:6px 0; color:var(--ink-secondary); }
  li small, .empty { color:var(--ink-muted); }
  .actions { justify-content:flex-end; }
  .message a { margin-left:8px; color:var(--accent-deep); }
  @media(max-width:600px) { .invitations { padding:16px; } .actions { justify-content:flex-start; } }
</style>

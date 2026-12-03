<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import Select from './Select.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let token;
  let items = [], offset = 0, hasMore = false, loading = false, loaded = false, loadError = false, failedAppend = false, busy = false, error = '', notice = '', isPrivate = false, userId = '', permission = 'read';
  let invitations = [], invitationOffset = 0, invitationsHaveMore = false, invitationsLoading = false, invitationsError = false;
  let heading;
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}`;
  async function load(append = false) {
    if (loading) return; loading = true; error = ''; loadError = false;
    try {
      const res = await fetch(`${base}/collaborators?offset=${append ? offset : 0}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!res.ok) throw new Error('协作者加载失败。');
      const data = await res.json(); items = append ? [...items, ...data.items] : data.items; offset = data.nextOffset; hasMore = data.hasMore; isPrivate = data.private; loaded = true;
    } catch (err) { error = err.message; loadError = true; failedAppend = append; } finally { loading = false; }
  }
  async function loadInvitations(append = false) {
    if (invitationsLoading) return; invitationsLoading = true; invitationsError = false;
    try {
      const res = await fetch(`${base}/invitations?offset=${append ? invitationOffset : 0}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!res.ok) throw new Error('邀请加载失败。');
      const data = await res.json(); invitations = append ? [...invitations, ...data.items] : data.items; invitationOffset = data.nextOffset; invitationsHaveMore = data.hasMore;
    } catch (err) { error = err.message; invitationsError = true; } finally { invitationsLoading = false; }
  }
  async function setPrivacy(value) {
    if (busy) return; busy = true; error = '';
    try {
      const res = await fetch(`${base}/privacy`, { method: 'PATCH', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ private: value }) });
      if (!res.ok) throw new Error('项目可见性更新失败。');
      location.reload();
    } catch (err) { error = err.message; busy = false; }
  }
  async function setPermission(id, access) {
    if (busy || !id.trim()) return; busy = true; error = '';
    try {
      const member = items.some((item) => item.id === id.trim());
      const res = await fetch(`${base}/${member ? 'collaborators' : 'invitations'}`, { method: member ? 'PUT' : 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ userId: id.trim(), permission: access }) });
      if (!res.ok) throw new Error(member ? '协作者保存失败，请检查成员编号和权限。' : '邀请失败，请检查成员编号和权限。');
      userId = ''; notice = member ? '' : '邀请已发送，等待对方接受。'; await Promise.all([load(), loadInvitations()]);
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  async function revokeInvitation(item) {
    if (busy) return; busy = true; error = '';
    try {
      const res = await fetch(`${base}/invitations/${encodeURIComponent(item.id)}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } });
      if (!res.ok) throw new Error('撤回邀请失败。');
      await loadInvitations();
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  async function remove(item) {
    if (busy) return; busy = true; error = '';
    try {
      const res = await fetch(`${base}/collaborators/${encodeURIComponent(item.id)}`, { method: 'DELETE', headers: { Authorization: `Bearer ${token}` } });
      if (!res.ok) throw new Error('移除协作者失败。');
      await load();
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => { load(); loadInvitations(); });
</script>

<section class="collaboration project-panel" aria-labelledby="manage-title">
  <header><p>{$t('项目设置')}</p><h2 id="manage-title" bind:this={heading} tabindex="-1">{$t('管理协作')}</h2></header>
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
  {#if loadError && (!loaded || !failedAppend)}<button type="button" class="secondary" on:click={() => { heading?.focus(); load(); }}>{$t('重试')}</button>{/if}
  {#if loaded && (!loadError || failedAppend)}
  <div class="privacy"><div><h3>{$t('项目可见性')}</h3><p>{$t(isPrivate ? '仅项目协作者可以查看此项目。' : '所有人都可以查看此项目。')}</p></div><button type="button" disabled={busy || loading} on:click={() => setPrivacy(!isPrivate)}>{$t(isPrivate ? '设为公开' : '设为私有')}</button></div>
  <p class="invite-note">{$t('发送邀请后，对方接受后才会加入项目并获得所选权限。')}</p>
  <form on:submit|preventDefault={() => setPermission(userId, permission)}><label>{$t('成员编号')}<input bind:value={userId} required placeholder={$t('输入成员编号')} /></label><div><span>{$t('协作权限')}</span><Select bind:value={permission} ariaLabel={$t('协作权限')} options={[{ value:'read', label:$t('只读') }, { value:'write', label:$t('读写') }]} /></div><button class="primary" disabled={busy || !userId.trim()}>{$t('邀请协作者')}</button></form>
  {#if notice}<p class="message success" role="status">{$t(notice)}</p>{/if}
  {#if invitations.length}<h3>{$t('待处理邀请')}</h3><ul>{#each invitations as item (item.id)}<li><div><strong>{item.name}</strong><small>{$t(item.permission === 'write' ? '读写' : '只读')}</small></div><button type="button" disabled={busy} on:click={() => revokeInvitation(item)}>{$t('撤回邀请')}</button></li>{/each}</ul>{/if}
  {#if invitationsLoading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if invitationsError}<button type="button" class="secondary" on:click={() => loadInvitations()}>{$t('重试')}</button>{/if}
  {#if invitationsHaveMore}<InfiniteScroll hasMore={invitationsHaveMore} loading={invitationsLoading} error="" on:load={() => loadInvitations(true)} />{/if}
  {#if items.length}<ul>{#each items as item (item.id)}<li><div><strong>{item.name}</strong><small>{item.identityCode}</small></div><Select value={item.permission} ariaLabel={$t('协作权限')} disabled={busy} options={[{ value:'read', label:$t('只读') }, { value:'write', label:$t('读写') }]} on:value={(event) => setPermission(item.id, event.detail)} /><button type="button" disabled={busy} on:click={() => remove(item)}>{$t('移除')}</button></li>{/each}</ul>{:else if !loading && !error}<p>{$t('暂无协作者。')}</p>{/if}
  {/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if hasMore && (!loadError || failedAppend)}<InfiniteScroll {hasMore} {loading} error={loadError && failedAppend ? error : ''} on:load={() => load(true)} />{/if}
</section>

<style>
  .collaboration { margin:28px 0; } header p, .privacy p, .invite-note { margin:0 0 5px; color:var(--ink-muted); font-size:13px; } .invite-note { margin:0 0 12px; } h2,h3 { margin:0; } h2 { font-size:24px; } h3 { font-size:16px; } .privacy { display:flex; justify-content:space-between; align-items:center; gap:16px; flex-wrap:wrap; margin:20px 0; padding:16px; background:var(--surface-soft); border-radius:var(--radius-sm); } .privacy p { margin:6px 0 0; } .privacy > button, li > button, section > button { min-height:40px; padding:0 14px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-secondary); } form { display:grid; grid-template-columns:minmax(180px,1fr) minmax(120px,180px) auto; align-items:end; gap:12px; } label, form div { display:grid; gap:6px; } input { min-height:44px; padding:10px; border:1px solid var(--border-default); border-radius:var(--radius-sm); background:var(--surface-elevated); color:var(--ink-primary); font:inherit; } ul { padding:0; list-style:none; } li { display:grid; grid-template-columns:1fr 150px auto; gap:12px; align-items:center; padding:14px 0; border-bottom:1px solid var(--border-subtle); } li small { display:block; color:var(--ink-muted); margin-top:4px; } @media(max-width:600px) { form { grid-template-columns:1fr; } li { grid-template-columns:1fr; } }
</style>

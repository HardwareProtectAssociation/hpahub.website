<script>
  import { createEventDispatcher } from 'svelte';
  import { t } from './i18n.js';
  import ProjectWorkspace from './ProjectWorkspace.svelte';
  import ProjectRequests from './ProjectRequests.svelte';
  import ProjectCollaboration from './ProjectCollaboration.svelte';
  import ProjectApplications from './ProjectApplications.svelte';
  import TabList from './TabList.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import MemberAvatar from './MemberAvatar.svelte';
  export let projectId;
  export let token = '';
  export let project = {};
  export let cover = '';
  export let participants = [];
  export let participantsHasMore = false;
  export let participantsLoading = false;
  export let participantsError = '';
  export let followBusy = false;
  export let followError = '';
  export let terminateBusy = false;
  export let terminateError = '';
  export let terminateNotice = '';
  export let isOwner = false;
  export let canManage = false;
  export let canWrite = false;
  export let canViewApplications = false;
  let view = new URLSearchParams(location.search).get('view') === 'manage' && canManage ? 'manage' : 'home';
  const dispatch = createEventDispatcher();
  const statusLabels = { ongoing: '已启动', completed: '已完成', terminated: '已终止' };
</script>

<TabList bind:value={view} idPrefix="workspace" label={$t('项目视图')} options={[
  { value: 'home', label: $t('项目主页') },
  { value: 'board', label: $t('看板') },
  { value: 'gantt', label: $t('甘特图') },
  { value: 'requests', label: $t('资源请求') },
  ...(canViewApplications ? [{ value: 'applications', label: $t('加入申请') }] : []),
  ...(canManage ? [{ value: 'manage', label: $t('管理项目') }] : [])
]} />
<div id={`workspace-panel-${view}`} role="tabpanel" aria-labelledby={`workspace-tab-${view}`} tabindex="0">
  {#if view === 'home'}
    <section class="workspace-home">
      <header class="workspace-home-head"><div><p class="workspace-eyebrow">{$t('项目主页')}</p><h1>{project.title}</h1>{#if project.status}<span class="project-status">{$t(statusLabels[project.status] || project.status)}</span>{/if}</div>
        {#if project.canManage && project.status !== 'terminated'}<button type="button" class="secondary" on:click={() => dispatch('terminate')} disabled={terminateBusy}>{terminateBusy ? $t('正在处理…') : $t('终止项目')}</button>{/if}
      </header>
      {#if terminateError}<p class="message error" role="alert">{$t(terminateError)}</p>{/if}{#if terminateNotice}<p class="message success" role="status">{$t(terminateNotice)}</p>{/if}
      {#if project.summary}<p class="workspace-summary">{project.summary}</p>{/if}
      {#if cover}<img class="workspace-cover" src={cover} alt={project.title} loading="lazy" />{/if}
      <div class="workspace-home-actions">
        {#if project.canFollow}<button type="button" class="secondary" on:click={() => dispatch('toggleFollow')} disabled={followBusy}><span aria-hidden="true">{project.following ? '♥' : '♡'}</span> {project.following ? $t('已关注') : $t('关注项目')}</button>{/if}
        {#if project.canApply}<a class="primary" href={'/showcase/' + encodeURIComponent(projectId) + '/apply'}>{$t('申请加入')}</a>{/if}
      </div>
      {#if followError}<p class="message error" role="alert">{$t(followError)}</p>{/if}
      <section class="workspace-participants" aria-label={$t('项目参与者')}>
        <h2>{$t('项目参与者')}</h2>
        {#if participants.length}<div class="workspace-participant-grid">{#each participants as member (member.id)}<svelte:element this={member.id ? 'a' : 'article'} class="workspace-participant" class:workspace-participant-link={!!member.id} href={member.id ? '/community/' + encodeURIComponent(member.id) : undefined}><MemberAvatar name={member.name} avatarUrl={member.avatarUrl} size={32} /><span>{member.name}</span></svelte:element>{/each}</div>{:else if participantsLoading}<p role="status">{$t('正在加载…')}</p>{:else if !participantsError}<p class="muted">{$t('暂无协作成员。')}</p>{/if}
        {#if participantsError}<p class="message error" role="alert">{$t(participantsError)}</p>{/if}
        {#if participantsHasMore}<InfiniteScroll hasMore={participantsHasMore} loading={participantsLoading} error={participantsError} on:load={() => dispatch('loadParticipants')} />{/if}
      </section>
    </section>
  {:else if view === 'board' || view === 'gantt'}<ProjectWorkspace {projectId} {token} {view} />{:else if view === 'requests'}<ProjectRequests {projectId} {token} />{:else if view === 'applications'}<ProjectApplications {projectId} {token} {canWrite} />{:else}<ProjectCollaboration {projectId} {token} />{/if}
</div>

<style>
  .workspace-home { display: grid; gap: 18px; }
  .workspace-home-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 18px; padding: 20px 0 4px; }
  .workspace-eyebrow { margin: 0 0 5px; color: var(--accent-deep); font-size: 11px; letter-spacing: .12em; }
  .workspace-home h1 { margin: 0 0 8px; overflow-wrap: anywhere; }
  .workspace-summary { max-width: 72ch; margin: 0; color: var(--ink-secondary); line-height: 1.65; overflow-wrap: anywhere; }
  .workspace-cover { display: block; width: 100%; max-height: 420px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); object-fit: cover; }
  .workspace-home-actions { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
  .workspace-participants { padding-top: 8px; border-top: 1px solid var(--border-subtle); }
  .workspace-participants h2 { margin: 0 0 12px; font-size: 16px; }
  .workspace-participant-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 8px; }
  .workspace-participant { display: flex; align-items: center; gap: 9px; min-width: 0; padding: 8px 10px; border: 1px solid var(--border-subtle); border-radius: var(--radius-sm); background: var(--surface); color: var(--ink-secondary); font-size: 13px; }
  .workspace-participant-link { text-decoration: none; }
  .workspace-participant-link:hover { border-color: var(--border-strong); color: var(--accent-deep); }
  .workspace-participant-link:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
  .workspace-participant img, .workspace-participant-avatar { width: 32px; height: 32px; flex: 0 0 32px; border: 1px solid var(--border-subtle); border-radius: 50%; background: var(--surface-tint); object-fit: cover; }
  .workspace-participant span:last-child { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  @media (max-width: 640px) { .workspace-home-head { flex-direction: column; } .workspace-participant-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>

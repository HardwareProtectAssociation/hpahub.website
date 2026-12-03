<script>
  import { t } from './i18n.js';
  import ProjectWorkspace from './ProjectWorkspace.svelte';
  import ProjectRequests from './ProjectRequests.svelte';
  import ProjectCollaboration from './ProjectCollaboration.svelte';
  export let projectId;
  export let token = '';
  export let isOwner = false;
  let view = 'board';
</script>

<nav class="workspace-tabs" aria-label={$t('项目视图')}>
  <button type="button" aria-current={view === 'board' ? 'page' : undefined} class:active={view === 'board'} on:click={() => view = 'board'}>{$t('看板')}</button>
  <button type="button" aria-current={view === 'gantt' ? 'page' : undefined} class:active={view === 'gantt'} on:click={() => view = 'gantt'}>{$t('甘特图')}</button>
  <button type="button" aria-current={view === 'requests' ? 'page' : undefined} class:active={view === 'requests'} on:click={() => view = 'requests'}>{$t('资源请求')}</button>
  {#if isOwner}<button type="button" aria-current={view === 'manage' ? 'page' : undefined} class:active={view === 'manage'} on:click={() => view = 'manage'}>{$t('管理项目')}</button>{/if}
</nav>
{#if view === 'board' || view === 'gantt'}<ProjectWorkspace {projectId} {token} {view} />{:else if view === 'requests'}<ProjectRequests {projectId} {token} />{:else}<ProjectCollaboration {projectId} {token} />{/if}

<style>
  .workspace-tabs { display:flex; gap:8px; overflow-x:auto; margin-top:24px; border-bottom:1px solid var(--border-subtle); } button { flex:none; padding:12px 16px; border:0; border-bottom:2px solid transparent; background:transparent; color:var(--ink-muted); font:inherit; cursor:pointer; } button.active { color:var(--accent-deep); border-color:var(--accent); font-weight:700; } button:focus-visible { outline:2px solid var(--accent); outline-offset:-3px; }
</style>

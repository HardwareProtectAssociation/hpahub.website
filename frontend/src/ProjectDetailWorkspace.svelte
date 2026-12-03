<script>
  import { t } from './i18n.js';
  import ProjectWorkspace from './ProjectWorkspace.svelte';
  import ProjectRequests from './ProjectRequests.svelte';
  import ProjectCollaboration from './ProjectCollaboration.svelte';
  import TabList from './TabList.svelte';
  export let projectId;
  export let token = '';
  export let isOwner = false;
  let view = 'board';
</script>

<TabList bind:value={view} idPrefix="workspace" label={$t('项目视图')} options={[
  { value: 'board', label: $t('看板') },
  { value: 'gantt', label: $t('甘特图') },
  { value: 'requests', label: $t('资源请求') },
  ...(isOwner ? [{ value: 'manage', label: $t('管理项目') }] : [])
]} />
<div id={`workspace-panel-${view}`} role="tabpanel" aria-labelledby={`workspace-tab-${view}`} tabindex="0">
  {#if view === 'board' || view === 'gantt'}<ProjectWorkspace {projectId} {token} {view} />{:else if view === 'requests'}<ProjectRequests {projectId} {token} />{:else}<ProjectCollaboration {projectId} {token} />{/if}
</div>

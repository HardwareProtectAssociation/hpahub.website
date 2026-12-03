<script>
  import { onDestroy } from 'svelte';
  import { t } from './i18n.js';
  export let token;
  export let embedded = false;
  let title = '', summary = '', error = '', creating = false;
  let cover = null, coverPreview = '', createdId = '';

  async function createProject() {
    if (!title.trim() || creating) return;
    creating = true;
    error = '';
    try {
      const response = await fetch('/api/hpahub/me/projects', {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ title: title.trim(), summary: summary.trim(), executionStatus: 'not_started' }),
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '创建失败，请重试。');
      if (cover) {
        const body = new FormData();
        body.set('cover', cover);
        const upload = await fetch(`/api/hpahub/me/projects/${encodeURIComponent(result.id)}/cover`, {
          method: 'POST',
          headers: { Authorization: `Bearer ${token}` },
          body,
        });
        if (!upload.ok) {
          createdId = result.id;
          const failure = await upload.json().catch(() => ({}));
          throw new Error(failure.message || '项目已创建，但封面上传失败。');
        }
      }
      location.assign('/showcase/' + encodeURIComponent(result.id) + '/workspace?view=manage');
    } catch (err) {
      error = err.message || String(err);
      creating = false;
    }
  }
  function selectCover(event) {
    const file = event.currentTarget.files?.[0] || null;
    if (file && file.size > 2 * 1024 * 1024) {
      error = '封面不能超过 2 MiB。';
      event.currentTarget.value = '';
      return;
    }
    error = '';
    if (coverPreview) URL.revokeObjectURL(coverPreview);
    cover = file;
    coverPreview = file ? URL.createObjectURL(file) : '';
  }
  onDestroy(() => { if (coverPreview) URL.revokeObjectURL(coverPreview); });
</script>

<svelte:element this={embedded ? 'section' : 'main'} class="dashboard create-project project-flow" class:embedded>
  {#if !embedded}<div class="page-heading"><div><h1>{$t('发起项目')}<span class="heading-dot">.</span></h1></div></div>{/if}
  <form on:submit|preventDefault={createProject}>
    <label>{$t('项目名称')}<input bind:value={title} maxlength="160" required /></label>
    <label>{$t('项目简介')}<textarea bind:value={summary} maxlength="2000" rows="4" placeholder={$t('介绍项目目标、内容或参与方式')} /></label>
    <label>{$t('项目封面（可选，最多 2 MiB）')}<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" on:change={selectCover} /></label>
    {#if coverPreview}<img class="cover-preview" src={coverPreview} alt={$t('封面预览')} />{/if}

    {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
    <div class="actions"><button class="primary" type="submit" disabled={creating}>{$t(creating ? '正在创建…' : '创建项目')}</button>{#if createdId}<a class="secondary" href={'/showcase/' + encodeURIComponent(createdId)}>{$t('前往项目')}</a>{/if}{#if !embedded}<a class="secondary" href="/my-projects">{$t('取消')}</a>{/if}</div>
  </form>
</svelte:element>

<style>
  .create-project { width: min(880px, 88%); }
  .cover-preview { display: block; max-width: 100%; max-height: 260px; object-fit: cover; border: 1px solid var(--border-default); border-radius: var(--radius-sm); }
  form { display: grid; gap: 20px; padding: 28px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); }
  label { display: grid; gap: 8px; color: var(--ink-secondary); font-size: 14px; }
  input:not([type="checkbox"]), textarea { width: 100%; padding: 11px 12px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  input:focus, textarea:focus { border-color: var(--accent); outline: 2px solid var(--accent-glow); }
  textarea { resize: vertical; }
  .actions { display: flex; align-items: center; gap: 12px; }
  .actions .secondary { width: auto; min-height: 44px; padding: 0 18px; justify-content: center; }
  @media (max-width: 600px) { form { padding: 18px; } }
</style>

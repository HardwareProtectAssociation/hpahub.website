<script>
  import { createEventDispatcher, onDestroy, onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let projectId;
  export let taskId;
  export let token = '';
  export let canWrite = false;
  const dispatch = createEventDispatcher();
  const base = `/api/hpahub/projects/${encodeURIComponent(projectId)}/tasks/${encodeURIComponent(taskId)}/comments`;
  const controller = new AbortController();
  let items = [], offset = 0, hasMore = true, loading = false, error = '', body = '', files, input, busy = false, sent = false;
  let objectURLs = [];
  async function load(reset = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`${base}?offset=${reset ? 0 : offset}`, { signal: controller.signal, headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('评论加载失败。');
      const page = await response.json();
      for (const item of page.items) {
        item.urls = [];
        for (const file of item.images) {
          const image = await fetch(`${base}/${encodeURIComponent(item.id)}/images/${encodeURIComponent(file)}`, { signal: controller.signal, headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
          if (!image.ok) throw new Error('评论图片加载失败。');
          const url = URL.createObjectURL(await image.blob()); objectURLs.push(url); item.urls.push(url);
        }
      }
      if (reset) { for (const item of items) for (const url of item.urls) { URL.revokeObjectURL(url); objectURLs = objectURLs.filter((entry) => entry !== url); } }
      items = reset ? page.items : [...items, ...page.items]; offset = page.nextOffset; hasMore = page.hasMore;
    } catch (err) { if (err.name !== 'AbortError') error = err.message; } finally { loading = false; }
  }
  async function submit() {
    if (busy || loading || (!body.trim() && !files?.length)) return;
    if (files?.length > 4) { error = '每条评论最多上传四张图片。'; return; }
    busy = true; error = ''; sent = false;
    try {
      const data = new FormData(); data.set('body', body.trim());
      for (const file of files || []) data.append('images', file);
      const response = await fetch(base, { method: 'POST', headers: { Authorization: `Bearer ${token}` }, body: data });
      if (!response.ok) throw new Error('评论发送失败。');
      body = ''; if (input) { input.value = ''; files = input.files; }
      await load(true); sent = hasMore; dispatch('updated');
    } catch (err) { error = err.message; } finally { busy = false; }
  }
  onMount(() => load(true));
  onDestroy(() => { controller.abort(); objectURLs.forEach((url) => URL.revokeObjectURL(url)); });
</script>
<section class="task-comments" aria-label={$t('评论')}>
  <h4>{$t('评论')}</h4>
  {#if error}<p role="alert">{$t(error)}</p>{/if}
  {#if sent}<p role="status">{$t('评论已发送，请继续向下查看。')}</p>{/if}
  {#if !items.length && !loading && !error}<p>{$t('暂无评论。')}</p>{/if}
  <ol>{#each items as item (item.id)}<li><strong>{item.author}</strong> <time>{item.created}</time><p>{item.body}</p><div class="images">{#each item.urls as url}<a href={url} target="_blank" rel="noopener noreferrer"><img src={url} alt={$t('评论图片')} /></a>{/each}</div></li>{/each}</ol>
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load()} />{/if}
  {#if canWrite}<div class="compose"><label>{$t('发表评论')}<textarea bind:value={body} maxlength="20000" rows="3"></textarea></label><label>{$t('添加图片（最多四张）')}<input bind:this={input} type="file" accept="image/jpeg,image/png,image/webp,image/gif" multiple bind:files /></label><button class="primary" type="button" disabled={busy || loading || (!body.trim() && !files?.length)} on:click={submit}>{$t('发送')}</button></div>{/if}
</section>
<style>
  .task-comments { padding-top:18px; border-top:1px solid var(--border-default); }
  h4 { margin: 0 0 8px; } ol { list-style: none; padding: 0; } li { display: block; border-top: 1px solid var(--border-subtle); padding: 10px 0; } li p { white-space: pre-wrap; overflow-wrap: anywhere; } time { color: var(--ink-muted); font-size: 12px; } .images { display: flex; flex-wrap: wrap; gap: 8px; } img { max-width: 140px; max-height: 140px; object-fit: contain; } .compose { display: grid; gap: 8px; } .compose button { justify-self: start; }
</style>

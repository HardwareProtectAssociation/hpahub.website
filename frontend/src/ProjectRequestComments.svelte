<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let url;
  export let token = '';
  let items = [], offset = 0, hasMore = false, loading = false, canComment = false, error = '', body = '', saving = false, sent = false;

  async function load(append = false) {
    if (loading) return;
    loading = true; error = '';
    try {
      const response = await fetch(`${url}?offset=${append ? offset : 0}`, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) throw new Error('评论加载失败。');
      const data = await response.json();
      items = append ? [...items, ...data.items] : data.items;
      offset = data.nextOffset; hasMore = data.hasMore; canComment = data.canComment;
    } catch (err) { error = err.message; } finally { loading = false; }
  }

  async function submit() {
    if (saving || loading || !body.trim()) return;
    saving = true; error = ''; sent = false;
    try {
      const response = await fetch(url, { method: 'POST', headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' }, body: JSON.stringify({ body: body.trim() }) });
      if (!response.ok) throw new Error('评论发送失败。');
      const comment = await response.json();
      body = '';
      if (!hasMore) { items = [...items, comment]; offset += 1; }
      else sent = true;
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  onMount(() => load());
</script>

<section aria-label={$t('评论')}>
  <h4>{$t('评论')}</h4>
  {#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !items.length}<button type="button" class="secondary" on:click={() => load()}>{$t('重试')}</button>{/if}{/if}
  {#if sent}<p role="status">{$t('评论已发送，请继续向下查看。')}</p>{/if}
  {#if !loading && !error && !items.length}<p>{$t('暂无评论。')}</p>{/if}
  <ol>{#each items as item (item.id)}<li><strong>{item.author}</strong> <time>{item.created}</time><p>{item.body}</p></li>{/each}</ol>
  {#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{:else if loading}<p role="status">{$t('正在加载…')}</p>{/if}
  {#if canComment}<form on:submit|preventDefault={submit}><label>{$t('发表评论')}<textarea bind:value={body} maxlength="20000" required rows="3"></textarea></label><button class="primary" type="submit" disabled={saving || loading || !body.trim()}>{$t('发送')}</button></form>{/if}
</section>

<style>
  section { width: 100%; padding-top: 12px; }
  h4 { margin: 0 0 12px; }
  ol { list-style: none; margin: 0; padding: 0; }
  li { display: block; padding: 12px 0; border-top: 1px solid var(--border-subtle); }
  li p { white-space: pre-wrap; overflow-wrap: anywhere; }
  time { color: var(--ink-muted); font-size: 12px; }
  form, label { display: grid; gap: 8px; }
  textarea { width: 100%; padding: 10px; border: 1px solid var(--border-default); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  button { justify-self: start; }
</style>

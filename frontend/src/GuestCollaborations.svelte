<script>
  import { onMount } from 'svelte';
  import { t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  export let token;
  let items = [], offset = 0, hasMore = false, loading = false, error = '';
  let heading;
  async function load(append = false) {
    if (loading) return; loading = true; error = '';
    try {
      const response = await fetch(`/api/hpahub/me/collaborations?offset=${append ? offset : 0}`, { headers: { Authorization: `Bearer ${token}` }, cache: 'no-store' });
      if (!response.ok) throw new Error('协作项目加载失败。');
      const data = await response.json(); items = append ? [...items, ...data.items] : data.items; offset = data.nextOffset; hasMore = data.hasMore;
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  onMount(() => load());
</script>
<section class="collaborations"><h2 bind:this={heading} tabindex="-1">{$t('协作项目')}</h2>{#if error}<p class="message error" role="alert">{$t(error)}</p>{#if !items.length}<button type="button" class="secondary" on:click={() => { heading?.focus(); load(); }}>{$t('重试')}</button>{/if}{/if}{#if items.length}<ul>{#each items as item (item.id)}<li><a href={'/showcase/' + encodeURIComponent(item.id)}>{item.title}</a><p>{item.summary}</p></li>{/each}</ul>{:else if !loading && !error}<p>{$t('暂无协作项目。')}</p>{/if}{#if loading}<p role="status">{$t('正在加载…')}</p>{/if}{#if hasMore}<InfiniteScroll {hasMore} {loading} {error} on:load={() => load(true)} />{/if}</section>
<style>.collaborations { margin:28px 0; padding:24px; border:1px solid var(--border-subtle); border-radius:var(--radius-md); background:var(--surface); } h2 { margin:0 0 16px; } ul { list-style:none; padding:0; margin:0; } li { padding:12px 0; border-top:1px solid var(--border-subtle); } a { color:var(--accent-deep); font-weight:700; } p { color:var(--ink-muted); margin:6px 0 0; }</style>

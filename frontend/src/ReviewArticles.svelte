<script>
  import { onMount, onDestroy } from 'svelte';
  import { get } from 'svelte/store';
  import { locale, t } from './i18n.js';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import MarkdownContent from './MarkdownContent.svelte';
  import CreateProject from './CreateProject.svelte';
  export let pathname = '/articles';
  export let token = '';
  export let adminPanel = false;
  const headers = () => token ? { Authorization: `Bearer ${token}` } : {};
  let items = [], offset = 0, hasMore = false, loading = true, loadingMore = false, error = '', detail = null;
  let hardware = [], hwPage = 1, hwHasMore = true, hwLoading = false, selectedHardware = [];
  let hardwareQuery = '', hwError = '', hwVersion = 0, searchTimer;
  let title = '', body = '', visibility = 'public', files = [], saving = false;
  let publishType = 'review';
  const translate = (key, params) => get(t)(key, params);
  $: parts = pathname.split('/').filter(Boolean);
  $: mode = parts[0] === 'publish' ? 'publish' : parts[1] ? 'detail' : 'list';
  $: articleId = mode === 'detail' ? parts[1] : '';
  $: articleDate = detail?.created ? new Intl.DateTimeFormat($locale, { dateStyle: 'medium' }).format(new Date(detail.created)) : '';
  async function request(url, options = {}) {
    const response = await fetch(url, { ...options, headers: { ...headers(), ...(options.headers || {}) }, cache: 'no-store' });
    const result = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(result.message ? translate(result.message, {}) : translate('请求失败（{status}）', { status: response.status }));
    return result;
  }
  async function loadArticles() {
    if (loadingMore || (offset > 0 && !hasMore)) return;
    loadingMore = true; error = '';
    try { const page = await request(`/api/hpahub/review-articles?offset=${offset}`); items = [...items, ...page.items]; offset = page.nextOffset; hasMore = page.hasMore; }
    catch (err) { error = err.message; } finally { loading = false; loadingMore = false; }
  }
  async function loadHardware() {
    if (hwLoading || !hwHasMore) return;
    hwLoading = true; hwError = ''; const version = hwVersion;
    try {
      const page = await request(`/api/hardware/items?page=${hwPage}&q=${encodeURIComponent(hardwareQuery.trim())}`);
      if (version === hwVersion) { hardware = [...hardware, ...page.items]; hwPage += 1; hwHasMore = page.hasMore; }
    } catch (err) { if (version === hwVersion) hwError = err.message; }
    finally { if (version === hwVersion) hwLoading = false; }
  }
  function searchHardware() {
    clearTimeout(searchTimer); hwVersion += 1; hardware = []; hwPage = 1; hwHasMore = false; hwLoading = true; hwError = '';
    searchTimer = setTimeout(() => { hwHasMore = true; hwLoading = false; loadHardware(); }, 250);
  }
  function toggleHardware(item) {
    selectedHardware = selectedHardware.some((selected) => selected.id === item.id) ? selectedHardware.filter((selected) => selected.id !== item.id) : [...selectedHardware, item];
  }
  onDestroy(() => clearTimeout(searchTimer));
  async function publish() {
    saving = true; error = '';
    try {
      const form = new FormData(); form.set('title', title); form.set('body', body); form.set('visibility', visibility); form.set('hardwareIds', JSON.stringify(selectedHardware.map((item) => item.id)));
      files.forEach((file) => form.append('images', file));
      const result = await request('/api/hpahub/review-articles', { method: 'POST', body: form });
      location.href = `/articles/${encodeURIComponent(result.id)}`;
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  onMount(async () => {
    if (mode === 'list') await loadArticles();
    else if (mode === 'detail') { loading = true; try { detail = await request(`/api/hpahub/review-articles/${encodeURIComponent(articleId)}`); } catch (err) { error = err.message; } finally { loading = false; } }
    else { loading = false; if (token) loadHardware(); }
  });
</script>

<svelte:element this={adminPanel ? 'section' : 'main'} class="dashboard article-page">
  {#if mode === 'publish'}
    <header class="page-heading"><div><h1>{$t('发布信息')}<span class="heading-dot">.</span></h1><p>{$t('选择要发布的信息类型。')}</p></div></header>
    <div class="publish-tabs" role="tablist" aria-label={$t('发布类型')} tabindex="-1">
      <button id="publish-tab-review" type="button" role="tab" aria-controls="publish-panel-review" aria-selected={publishType === 'review'} class:active={publishType === 'review'} on:click={() => publishType = 'review'}>{$t('评测')}</button>
      <button id="publish-tab-project" type="button" role="tab" aria-controls="publish-panel-project" aria-selected={publishType === 'project'} class:active={publishType === 'project'} on:click={() => publishType = 'project'}>{$t('项目')}</button>
    </div>
    {#if !token}<p class="message">{$t('请先登录后发布内容。')} <a href="/sign-in">{$t('登录')}</a></p>{:else if publishType === 'project'}
      <div id="publish-panel-project" role="tabpanel" aria-labelledby="publish-tab-project" tabindex="0"><CreateProject {token} embedded={true} /></div>
    {:else}
      <div id="publish-panel-review" role="tabpanel" aria-labelledby="publish-tab-review" tabindex="0"><form class="article-form" on:submit|preventDefault={publish}>
        <label>{$t('文章标题')}<input bind:value={title} maxlength="160" required /></label>
        <label>{$t('正文（支持 Markdown）')}<textarea bind:value={body} maxlength="1000000" rows="16" required></textarea></label>
        <label>{$t('文章图片')}<input type="file" accept="image/jpeg,image/png,image/webp,image/gif" multiple on:change={(event) => files = Array.from(event.currentTarget.files || []).slice(0, 20)} /></label>
        <fieldset><legend>{$t('关联硬件（可多选）')}</legend>
          <label class="hardware-search">{$t('搜索硬件')}<input type="search" bind:value={hardwareQuery} on:input={searchHardware} /></label>
          {#if selectedHardware.length}<div class="selected-hardware"><strong>{$t('已选择的硬件')}</strong>{#each selectedHardware as item (item.id)}<label class="hardware-option"><input type="checkbox" checked on:change={() => toggleHardware(item)} /><span>{item.brand} {item.name}</span></label>{/each}</div>{/if}
          <div class="hardware-results">{#each hardware as item (item.id)}<label class="hardware-option"><input type="checkbox" checked={selectedHardware.some((selected) => selected.id === item.id)} on:change={() => toggleHardware(item)} /><span>{item.brand} {item.name}</span></label>{/each}
            {#if hwError}<p role="alert">{hwError}</p><button type="button" on:click={loadHardware}>{$t('重试')}</button>{:else if !hardware.length && !hwLoading && !hwHasMore}<p>{$t('暂无可关联硬件。')}</p>{/if}
            <InfiniteScroll hasMore={hwHasMore} loading={hwLoading} error={hwError} on:load={loadHardware} />
          </div>
        </fieldset>
        <label class="visibility-option"><input type="checkbox" checked={visibility === 'internal'} on:change={(event) => visibility = event.currentTarget.checked ? 'internal' : 'public'} />{$t('仅内部成员可见')}</label>
        {#if error}<p class="message error" role="alert">{error}</p>{/if}<button class="primary" disabled={saving}>{saving ? $t('正在发布…') : $t('发布评测文章')}</button>
      </form></div>
    {/if}
  {:else if mode === 'detail'}
    {#if loading}<p role="status">{$t('正在加载…')}</p>{:else if detail}<article class="review-detail"><a href="/articles">{$t('返回评测文章')}</a><header><p class="eyebrow">{$t('评测文章')} · {detail.visibility === 'internal' ? $t('仅内部成员可见') : $t('公开')}</p><h1>{detail.title}</h1><p>{detail.summary}</p><small>{articleDate} <span class="identity-code">{detail.identityCode}</span></small></header>
      {#if detail.hardware?.length}<div class="linked-hardware"><strong>{$t('关联硬件')}</strong>{#each detail.hardware as item (item.id)}<a href={`/hardware?item=${encodeURIComponent(item.id)}`}>{item.brand} {item.name}</a>{/each}</div>{/if}
      {#if detail.body?.markdown}<MarkdownContent text={detail.body.markdown} />{/if}{#each detail.images || [] as image}<img class="article-image" src={`/api/hpahub/review-articles/${encodeURIComponent(detail.id)}/images/${encodeURIComponent(image)}`} alt="" />{/each}
    </article>{:else}<p class="message error">{error || $t('文章不存在或不可见。')}</p>{/if}
  {:else}
    <header class="page-heading"><div><h1>{adminPanel ? $t('评测文章管理') : $t('评测文章')}<span class="heading-dot">.</span></h1><p>{$t('成员发布的硬件评测与体验。')}</p></div></header>
    {#if error}<p class="message error" role="alert">{error}</p>{/if}
    {#if loading && !items.length}<p role="status">{$t('正在加载…')}</p>{:else if items.length}<div class="article-list">{#each items as item (item.id)}<article><p class="eyebrow">{$t('评测文章')}{#if item.visibility === 'internal'} · {$t('内部')}{/if}</p><a href={`/articles/${encodeURIComponent(item.identityCode || item.id)}`}><h2>{item.title}</h2></a><p>{item.summary}</p>{#if item.hardware?.length}<small>{item.hardware.map((part) => `${part.brand} ${part.name}`).join(' · ')}</small>{/if}</article>{/each}</div>{:else}<p class="empty">{$t('暂无评测文章。')}</p>{/if}
    {#if hasMore}<InfiniteScroll hasMore={hasMore} loading={loadingMore} error={error} on:load={loadArticles} />{/if}
  {/if}
</svelte:element>
<style>
  .article-page{max-width:900px}.article-list article{padding:22px 0;border-bottom:1px solid var(--border-subtle)}.article-list a{color:var(--ink-primary);text-decoration:none}.article-list h2{margin:8px 0}.article-list p,.review-detail header p{color:var(--ink-secondary)}.eyebrow{font-size:11px;letter-spacing:.12em;color:var(--accent-deep)}.publish-tabs{display:flex;gap:8px;margin:0 0 20px;border-bottom:1px solid var(--border-subtle)}.publish-tabs button{padding:10px 16px;border:0;border-bottom:2px solid transparent;background:transparent;color:var(--ink-secondary);font:inherit;cursor:pointer}.publish-tabs button.active{border-color:var(--accent);color:var(--accent-deep);font-weight:600}.article-form{display:grid;gap:16px;padding:22px;border:1px solid var(--border-subtle);border-radius:14px;background:var(--surface)}.article-form>label{display:grid;gap:7px;color:var(--ink-secondary)}.article-form input:not([type=checkbox]),.article-form textarea{width:100%;padding:10px 12px;border:1px solid var(--border-default);border-radius:8px;background:var(--surface-elevated);color:var(--ink-primary);font:inherit}.article-form fieldset{min-width:0;border:1px solid var(--border-default);border-radius:8px;padding:12px}.hardware-search{display:grid;gap:7px}.hardware-results{max-height:240px;overflow:auto}.selected-hardware{padding:10px 0;border-bottom:1px solid var(--border-subtle)}.identity-code{margin-left:8px;color:var(--ink-muted);font-size:11px}.hardware-option{display:flex;align-items:center;gap:8px;padding:7px}.visibility-option{display:flex;gap:8px;align-items:center}.review-detail header{padding:28px 0}.review-detail header h1{font-size:clamp(30px,5vw,48px)}.linked-hardware{display:flex;gap:12px;flex-wrap:wrap;padding:14px;background:var(--surface-tint);border-radius:8px}.article-image{display:block;max-width:100%;max-height:700px;margin:20px auto}.empty{padding:50px;text-align:center;color:var(--ink-muted)}
</style>

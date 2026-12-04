<script>
  import { onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { t } from './i18n.js';
  import Select from './Select.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';
  import MarkdownContent from './MarkdownContent.svelte';

  export let token = '';
  export let admin = false;
  export let embedded = false;
  let memberId = '', types = [], items = [], selectedType = '', selected = null;
  let articles = [], articleOffset = 0, articleHasMore = false, articleLoading = false, itemLoading = false;
  let page = 1, hasMore = false, loading = true, initialized = false, saving = false, error = '', notice = '', view = 'browse';
  let articleVersion = 0;
  let heading;
  let form = { kind: 'cpu', customKind: '', name: '', brand: '', subtitle: '', remark: '' };
  const headers = () => token ? { Authorization: `Bearer ${token}` } : {};
  const translate = (key, params) => get(t)(key, params);
  async function api(url, options = {}) {
    const response = await fetch(url, { ...options, headers: { ...headers(), ...(options.headers || {}) }, cache: 'no-store' });
    if (!response.ok) { const body = await response.json().catch(() => ({})); throw new Error(body.message ? translate(body.message, {}) : translate('请求失败（{status}）', { status: response.status })); }
    return response.status === 204 ? null : response.json();
  }
  async function load() {
    loading = true; error = '';
    try {
      const [schema, list] = await Promise.all([api('/api/hardware/schema'), api(`/api/hardware/items?page=1${admin ? '&all=true' : ''}`)]);
      types = schema.items || []; items = list.items || []; page = 1; hasMore = list.hasMore; initialized = true;
      if (token) { try { memberId = (await api('/api/hpahub/me/center')).profile?.id || ''; } catch { memberId = ''; } }
      const requestedId = new URLSearchParams(location.search).get('item');
      if (requestedId) { const requested = await api(`/api/hardware/items/${encodeURIComponent(requestedId)}`); open(requested); }
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  $: canPublish = admin || !!memberId;
  $: visibleItems = items;
  $: categoryOptions = types.map(({ key, label }) => ({ value: key, label: $t(label) }));
  function itemsURL(nextPage, kind = selectedType) { return `/api/hardware/items?page=${nextPage}${admin ? '&all=true' : ''}${kind ? `&type=${encodeURIComponent(kind)}` : ''}`; }
  let filterVersion = 0;
  async function changeFilter(kind) {
    selectedType = kind; const version = ++filterVersion; itemLoading = true; error = ''; items = []; hasMore = false;
    try { const result = await api(itemsURL(1, kind)); if (version === filterVersion) { items = result.items; page = 1; hasMore = result.hasMore; } }
    catch (err) { if (version === filterVersion) error = err.message; } finally { if (version === filterVersion) itemLoading = false; }
  }
  async function loadMoreItems() {
    if (itemLoading || !hasMore) return;
    itemLoading = true; error = ''; const version = filterVersion;
    try { const result = await api(itemsURL(page + 1)); if (version === filterVersion) { items = [...items, ...result.items]; page += 1; hasMore = result.hasMore; } }
    catch (err) { if (version === filterVersion) error = err.message; } finally { if (version === filterVersion) itemLoading = false; }
  }
  async function loadArticles() {
    if (articleLoading || !articleHasMore) return;
    articleLoading = true; error = ''; const version = articleVersion;
    try { const result = await api(`/api/hardware/items/${selected.id}/articles?offset=${articleOffset}`); if (version === articleVersion) { articles = [...articles, ...result.items]; articleOffset = result.nextOffset; articleHasMore = result.hasMore; } }
    catch (err) { if (version === articleVersion) error = err.message; } finally { if (version === articleVersion) articleLoading = false; }
  }
  function open(item) { articleVersion += 1; selected = item; articles = []; articleOffset = 0; articleHasMore = true; articleLoading = false; view = 'detail'; error = ''; loadArticles(); }
  function newHardware() { form = { kind: selectedType || 'cpu', customKind: '', name: '', brand: '', subtitle: '', remark: '' }; selected = null; view = 'edit'; }
  function editHardware(item) { form = { kind: item.kind, customKind: item.customKind || '', name: item.name, brand: item.brand || '', subtitle: item.subtitle || '', remark: item.remark || '' }; selected = item; view = 'edit'; }
  async function saveHardware() {
    saving = true; error = '';
    try {
      const saved = await api(`/api/hardware/items${selected ? `/${selected.id}` : ''}`, { method: selected ? 'PATCH' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(form) });
      const index = items.findIndex((item) => item.id === saved.id); items = index < 0 ? [saved, ...items] : items.map((item) => item.id === saved.id ? saved : item); open(saved);
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  onMount(load);
</script>

<svelte:element this={embedded ? 'section' : 'main'} class="hardware-page dashboard">
  <header class="page-head"><div><p class="eyebrow">HPA LAB</p><h1 bind:this={heading} tabindex="-1">{$t('硬件数据库')}</h1><p>{$t('硬件基本信息及其关联的评测文章。')}</p></div>{#if canPublish}<button class="primary" on:click={newHardware}>{$t('添加硬件')}</button>{/if}</header>
  {#if error}<p class="message error" role="alert">{error}</p>{/if}{#if notice}<p class="message success" role="status">{notice}</p>{/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{:else if !initialized}<button type="button" class="secondary" on:click={() => { heading?.focus(); load(); }}>{$t('重试')}</button>{:else}
    {#if view === 'edit'}
      <section class="panel"><div class="panel-head"><h2>{selected ? $t('编辑硬件') : $t('添加硬件')}</h2><button on:click={() => view = selected ? 'detail' : 'browse'}>{$t('返回')}</button></div>
        <form on:submit|preventDefault={saveHardware}><div class="fields"><div class="select-field"><span>{$t('分类')}</span>{#if form.kind === 'other'}<div class="custom-kind"><input aria-label={$t('自定义分类')} bind:value={form.customKind} maxlength="80" required placeholder={$t('例如：采集卡')} /><button type="button" on:click={() => form.kind = 'cpu'}>{$t('返回')}</button></div>{:else}<Select bind:value={form.kind} ariaLabel={$t('分类')} options={categoryOptions} />{/if}</div>
          <label>{$t('品牌')}<input bind:value={form.brand} maxlength="120" /></label><label>{$t('型号')}<input bind:value={form.name} maxlength="160" required /></label><label>{$t('副标题（可选）')}<input bind:value={form.subtitle} maxlength="200" /></label>
        </div><label>{$t('备注（可选）')}<textarea bind:value={form.remark} maxlength="2000" rows="4"></textarea><small>{$t('支持 Markdown：标题、列表、粗体、斜体、行内代码和链接。')}</small></label>
        <div class="actions"><button class="primary" disabled={saving}>{saving ? $t('正在保存…') : $t('保存硬件')}</button><button type="button" on:click={() => view = selected ? 'detail' : 'browse'}>{$t('取消')}</button></div></form>
      </section>
    {:else if view === 'detail' && selected}
      <section class="panel"><div class="panel-head"><div><p class="eyebrow">{$t(types.find((item) => item.key === selected.kind)?.label || selected.customKind)} · {selected.brand}</p><h2>{selected.name}</h2><p>{selected.subtitle}</p><small class="identity-code">{selected.identityCode}</small></div>{#if admin || selected.submittedBy === memberId}<button on:click={() => editHardware(selected)}>{$t('编辑硬件')}</button>{/if}</div>
        {#if selected.remark}<section class="remark"><h3>{$t('备注')}</h3><MarkdownContent text={selected.remark} /></section>{/if}
        <h3>{$t('关联')}</h3>{#if articles.length}<div class="related">{#each articles as article (article.id)}<a href={`/articles/${encodeURIComponent(article.id)}`}>{article.title}</a>{/each}</div>{:else if !articleHasMore}<p class="empty">{$t('暂无关联评测文章。')}</p>{/if}
        {#if articleHasMore}<InfiniteScroll hasMore={articleHasMore} loading={articleLoading} error={error} on:load={loadArticles} />{/if}<button on:click={() => view = 'browse'}>{$t('返回列表')}</button>
      </section>
    {:else}
      <div class="catalog-head"><div class="filter"><span>{$t('分类')}</span><Select value={selectedType} on:value={(event) => changeFilter(event.detail)} ariaLabel={$t('分类')} options={[{ value: '', label: $t('全部') }, ...categoryOptions]} /></div></div>
      {#if visibleItems.length}<div class="hardware-grid">{#each visibleItems as item (item.id)}<button class="hardware-card" on:click={() => open(item)}>{#if item.cover}<img src={item.cover} alt="" />{:else}<div class="cover-placeholder">HPA / LAB</div>{/if}<span class="badge">{item.kind === 'other' ? item.customKind : $t(types.find((type) => type.key === item.kind)?.label || '硬件')}</span><div class="card-body"><small>{item.brand}</small><h3>{item.name}</h3><p>{item.subtitle}</p></div></button>{/each}</div>{:else if !itemLoading && !error}<p class="empty">{$t('暂无硬件记录。')}</p>{/if}
      {#if error && !visibleItems.length && !itemLoading}<button type="button" class="secondary" on:click={() => { heading?.focus(); changeFilter(selectedType); }} >{$t('重试')}</button>{/if}
      {#if itemLoading}<p role="status">{$t('正在加载…')}</p>{/if}
      {#if hasMore}<InfiniteScroll hasMore={hasMore} loading={itemLoading} error={error} on:load={loadMoreItems} />{/if}
    {/if}
  {/if}
</svelte:element>
<style>
  .hardware-page{max-width:1100px}.page-head,.panel-head,.catalog-head{display:flex;justify-content:space-between;align-items:center;gap:18px}.page-head{margin-bottom:24px}.eyebrow{font-size:11px;letter-spacing:.14em;color:var(--accent-deep)}.panel button{padding:8px 14px;border:1px solid var(--border-default);border-radius:8px;background:var(--surface);color:var(--ink-secondary);cursor:pointer}button.primary{background:var(--accent);color:#062414;border:0}.panel{padding:22px;border:1px solid var(--border-subtle);border-radius:14px;background:var(--surface);margin:16px 0}.panel label,.select-field{display:grid;gap:6px;margin:10px 0;color:var(--ink-secondary)}.panel input,.panel textarea{width:100%;padding:9px 11px;border:1px solid var(--border-default);border-radius:7px;background:var(--surface-elevated);color:var(--ink-primary);font:inherit}.fields{display:grid;grid-template-columns:1fr;gap:0}.actions{display:flex;gap:10px;margin-top:18px}.hardware-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:16px}.hardware-card{position:relative;overflow:hidden;text-align:left;border:1px solid var(--border-subtle);border-radius:12px;background:var(--surface);color:var(--ink-primary);padding:0 0 16px;cursor:pointer}.hardware-card img,.cover-placeholder{display:grid;width:100%;height:150px;object-fit:cover;background:var(--surface-tint);place-items:center;color:var(--ink-subtle)}.card-body{padding:12px 14px;display:grid;grid-template-rows:1.3em 2.8em 2.8em;gap:6px}.card-body small,.card-body h3,.card-body p{margin:0;overflow:hidden;overflow-wrap:anywhere}.card-body h3,.card-body p{display:-webkit-box;-webkit-box-orient:vertical;-webkit-line-clamp:2;line-height:1.4}.identity-code{color:var(--ink-muted);font-size:11px}.badge{position:absolute;top:10px;right:10px;padding:4px 8px;border-radius:6px;background:var(--surface);color:var(--ink-primary);font-size:12px}.filter{width:min(260px,100%);margin:16px 0}.filter span{display:block;margin-bottom:6px}.custom-kind{display:flex;gap:8px}.custom-kind button{flex:none}.related{display:grid;gap:6px;margin:10px 0 20px}.related a{color:var(--accent-deep)}.hardware-card p,.remark p{color:var(--ink-muted)}.remark{padding:12px 0}.empty{padding:30px;text-align:center;color:var(--ink-muted)}@media(max-width:680px){.fields{grid-template-columns:1fr}.page-head,.catalog-head{align-items:flex-start;flex-direction:column}}
</style>

<script>
  import { onMount } from 'svelte';
  import { get } from 'svelte/store';
  import { t } from './i18n.js';
  import Select from './Select.svelte';
  import InfiniteScroll from './InfiniteScroll.svelte';

  export let token = '';
  export let admin = false;
  export let embedded = false;
  let memberId = '', types = [], items = [], selectedType = 'cpu', selected = null;
  let articles = [], articleOffset = 0, articleHasMore = false, articleLoading = false, itemLoading = false;
  let page = 1, hasMore = false, loading = true, saving = false, error = '', notice = '', view = 'browse';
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
      types = schema.items || []; items = list.items || []; page = 1; hasMore = list.hasMore;
      if (!types.some((item) => item.key === selectedType)) selectedType = types[0]?.key || '';
      if (token) { try { memberId = (await api('/api/hpahub/me/center')).profile?.id || ''; } catch { memberId = ''; } }
      const requestedId = new URLSearchParams(location.search).get('item');
      if (requestedId) { const requested = await api(`/api/hardware/items/${encodeURIComponent(requestedId)}`); open(requested); }
    } catch (err) { error = err.message; } finally { loading = false; }
  }
  $: canPublish = admin || !!memberId;
  $: activeType = types.find((item) => item.key === selectedType);
  $: visibleItems = items.filter((item) => item.kind === selectedType);
  $: categoryOptions = types.map(({ key, label }) => ({ value: key, label: $t(label) }));
  async function loadMoreItems() {
    if (itemLoading || !hasMore) return;
    itemLoading = true;
    try { const result = await api(`/api/hardware/items?page=${page + 1}${admin ? '&all=true' : ''}`); items = [...items, ...result.items]; page += 1; hasMore = result.hasMore; }
    catch (err) { error = err.message; } finally { itemLoading = false; }
  }
  async function loadArticles() {
    if (articleLoading || !articleHasMore) return;
    articleLoading = true;
    try { const result = await api(`/api/hardware/items/${selected.id}/articles?offset=${articleOffset}`); articles = [...articles, ...result.items]; articleOffset = result.nextOffset; articleHasMore = result.hasMore; }
    catch (err) { error = err.message; } finally { articleLoading = false; }
  }
  function open(item) { selected = item; articles = []; articleOffset = 0; articleHasMore = true; view = 'detail'; error = ''; loadArticles(); }
  function newHardware() { form = { kind: selectedType, customKind: '', name: '', brand: '', subtitle: '', remark: '' }; selected = null; view = 'edit'; }
  function editHardware(item) { form = { kind: item.kind, customKind: item.customKind || '', name: item.name, brand: item.brand || '', subtitle: item.subtitle || '', remark: item.remark || '' }; selected = item; view = 'edit'; }
  async function saveHardware() {
    saving = true; error = '';
    try {
      const saved = await api(`/api/hardware/items${selected ? `/${selected.id}` : ''}`, { method: selected ? 'PATCH' : 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(form) });
      const index = items.findIndex((item) => item.id === saved.id); items = index < 0 ? [saved, ...items] : items.map((item) => item.id === saved.id ? saved : item); selected = saved; view = 'detail';
    } catch (err) { error = err.message; } finally { saving = false; }
  }
  onMount(load);
</script>

<svelte:element this={embedded ? 'section' : 'main'} class="hardware-page dashboard">
  <header class="page-head"><div><p class="eyebrow">HPA LAB</p><h1>{$t('硬件数据库')}</h1><p>{$t('硬件基本信息及其关联的评测文章。')}</p></div>{#if canPublish}<button class="primary" on:click={newHardware}>{$t('添加硬件')}</button>{/if}</header>
  {#if error}<p class="message error" role="alert">{error}</p>{/if}{#if notice}<p class="message success" role="status">{notice}</p>{/if}
  {#if loading}<p role="status">{$t('正在加载…')}</p>{:else}
    {#if view === 'edit'}
      <section class="panel"><div class="panel-head"><h2>{selected ? $t('编辑硬件') : $t('添加硬件')}</h2><button on:click={() => view = selected ? 'detail' : 'browse'}>{$t('返回')}</button></div>
        <form on:submit|preventDefault={saveHardware}><div class="fields"><div class="select-field"><span>{$t('分类')}</span><Select bind:value={form.kind} ariaLabel={$t('分类')} options={categoryOptions} /></div>
          {#if form.kind === 'other'}<label>{$t('自定义分类')}<input bind:value={form.customKind} maxlength="80" required placeholder={$t('例如：采集卡')} /></label>{/if}
          <label>{$t('名称')}<input bind:value={form.name} maxlength="160" required /></label><label>{$t('品牌')}<input bind:value={form.brand} maxlength="120" /></label><label>{$t('型号 / 副标题')}<input bind:value={form.subtitle} maxlength="200" /></label>
        </div><label>{$t('备注（可选）')}<textarea bind:value={form.remark} maxlength="2000" rows="4"></textarea></label>
        <div class="actions"><button class="primary" disabled={saving}>{saving ? $t('正在保存…') : $t('保存硬件')}</button><button type="button" on:click={() => view = selected ? 'detail' : 'browse'}>{$t('取消')}</button></div></form>
      </section>
    {:else if view === 'detail' && selected}
      <section class="panel"><div class="panel-head"><div><p class="eyebrow">{selected.identityCode} · {$t(types.find((item) => item.key === selected.kind)?.label || selected.customKind)} · {selected.brand}</p><h2>{selected.name}</h2><p>{selected.subtitle}</p></div>{#if admin || selected.submittedBy === memberId}<button on:click={() => editHardware(selected)}>{$t('编辑硬件')}</button>{/if}</div>
        {#if selected.remark}<section class="remark"><h3>{$t('备注')}</h3><p>{selected.remark}</p></section>{/if}
        <h3>{$t('相关评测文章')}</h3>{#if articles.length}{#each articles as article (article.id)}<article class="article"><a href={`/articles/${encodeURIComponent(article.id)}`}><h4>{article.title}</h4></a><p>{article.summary}</p><small>{article.hardware?.map((item) => item.name).join(' · ')}</small></article>{/each}{:else if !articleHasMore}<p class="empty">{$t('暂无关联评测文章。')}</p>{/if}
        {#if articleHasMore}<InfiniteScroll hasMore={articleHasMore} loading={articleLoading} error={error} on:load={loadArticles} />{/if}<button on:click={() => view = 'browse'}>{$t('返回列表')}</button>
      </section>
    {:else}
      <nav class="types" aria-label={$t('硬件分类')}>{#each types as type}<button class:active={selectedType === type.key} on:click={() => selectedType = type.key}>{$t(type.label)}</button>{/each}</nav>
      <section class="catalog-head"><div><h2>{$t(activeType?.label || '硬件')}</h2><p>{$t('{count} 条记录', { count: visibleItems.length })}</p></div></section>
      {#if visibleItems.length}<div class="hardware-grid">{#each visibleItems as item (item.id)}<button class="hardware-card" on:click={() => open(item)}>{#if item.cover}<img src={item.cover} alt="" />{:else}<div class="cover-placeholder">HPA / LAB</div>{/if}<span>{item.brand || item.customKind || $t(activeType?.label || '硬件')}</span><small>{item.identityCode}</small><h3>{item.name}</h3><p>{item.subtitle}</p><small>{$t('查看硬件信息')}</small></button>{/each}</div>{:else}<p class="empty">{$t('暂无硬件记录。')}</p>{/if}
      {#if hasMore}<InfiniteScroll hasMore={hasMore} loading={itemLoading} error={error} on:load={loadMoreItems} />{/if}
    {/if}
  {/if}
</svelte:element>
<style>
  .hardware-page{max-width:1100px}.page-head,.panel-head,.catalog-head{display:flex;justify-content:space-between;align-items:center;gap:18px}.page-head{margin-bottom:24px}.eyebrow{font-size:11px;letter-spacing:.14em;color:var(--accent-deep)}.types{display:flex;gap:8px;flex-wrap:wrap;margin:18px 0 24px}.types button,.panel button{padding:8px 14px;border:1px solid var(--border-default);border-radius:8px;background:var(--surface);color:var(--ink-secondary);cursor:pointer}.types button.active{background:var(--accent-soft);color:var(--accent-deep);border-color:var(--accent)}button.primary{background:var(--accent);color:#062414;border:0}.panel{padding:22px;border:1px solid var(--border-subtle);border-radius:14px;background:var(--surface);margin:16px 0}.panel label,.select-field{display:grid;gap:6px;margin:10px 0;color:var(--ink-secondary)}.panel input,.panel textarea{width:100%;padding:9px 11px;border:1px solid var(--border-default);border-radius:7px;background:var(--surface-elevated);color:var(--ink-primary);font:inherit}.fields{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px}.actions{display:flex;gap:10px;margin-top:18px}.hardware-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:16px}.hardware-card{overflow:hidden;text-align:left;border:1px solid var(--border-subtle);border-radius:12px;background:var(--surface);color:var(--ink-primary);padding:0 0 16px;cursor:pointer}.hardware-card img,.cover-placeholder{display:grid;width:100%;height:150px;object-fit:cover;background:var(--surface-tint);place-items:center;color:var(--ink-subtle)}.hardware-card span,.hardware-card h3,.hardware-card p,.hardware-card small{display:block;margin:10px 14px}.hardware-card p,.article p,.remark p{color:var(--ink-muted)}.article{padding:16px 0;border-top:1px solid var(--border-subtle)}.article a{color:var(--ink-primary);text-decoration:none}.remark{padding:12px 0}.empty{padding:30px;text-align:center;color:var(--ink-muted)}@media(max-width:680px){.fields{grid-template-columns:1fr}.page-head,.catalog-head{align-items:flex-start;flex-direction:column}}
</style>

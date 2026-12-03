<script>
  import { onMount, onDestroy, tick } from 'svelte';
  import { locale, languages, t } from './i18n.js';
  import Hardware from './Hardware.svelte';
  import ReviewArticles from './ReviewArticles.svelte';
  import PersonalCenter from './PersonalCenter.svelte';
  import SkillEditor from './SkillEditor.svelte';
  import AdminDirectory from './AdminDirectory.svelte';
  import MyProjects from './MyProjects.svelte';
  import Messages from './Messages.svelte';
  import PublicPages from './PublicPages.svelte';
  import Editors from './Editors.svelte';
  import ProfileVisibility from './ProfileVisibility.svelte';
  import PasswordSettings from './PasswordSettings.svelte';
  import Select from './Select.svelte';

  const pathname = location.pathname.replace(/\/+$/, '') || '/';
  if (pathname === '/gpu') location.replace('/hardware');
  if (pathname === '/manage/showcase') location.replace('/?console=1&section=official');

  const authCookie = 'hpahub_auth_token';
  const collectionCookie = 'hpahub_auth_collection';
  function readCookie(name) {
    const prefix = `${name}=`;
    const entry = document.cookie.split(';').map((value) => value.trim()).find((value) => value.startsWith(prefix));
    if (!entry) return '';
    try { return decodeURIComponent(entry.slice(prefix.length)); } catch { return ''; }
  }
  function persistAuthSession() {
    if (!token || !collection) return;
    try {
      const payload = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
      const maxAge = Math.floor(Number(payload.exp) - Date.now() / 1000);
      if (!Number.isFinite(maxAge) || maxAge <= 0) return;
      const secure = location.protocol === 'https:' ? '; Secure' : '';
      const attributes = `Path=/; Max-Age=${maxAge}; SameSite=Lax${secure}`;
      document.cookie = `${authCookie}=${encodeURIComponent(token)}; ${attributes}`;
      document.cookie = `${collectionCookie}=${encodeURIComponent(collection)}; ${attributes}`;
      sessionStorage.setItem('authToken', token);
      sessionStorage.setItem('authCollection', collection);
    } catch { /* Keep the in-memory session if browser storage is unavailable. */ }
  }
  function clearAuthSession() {
    const secure = location.protocol === 'https:' ? '; Secure' : '';
    document.cookie = `${authCookie}=; Path=/; Max-Age=0; SameSite=Lax${secure}`;
    document.cookie = `${collectionCookie}=; Path=/; Max-Age=0; SameSite=Lax${secure}`;
    sessionStorage.removeItem('authToken');
    sessionStorage.removeItem('authCollection');
  }

  let token = readCookie(authCookie) || sessionStorage.getItem('authToken') || '';
  let collection = readCookie(collectionCookie) || sessionStorage.getItem('authCollection') || '';
  if (token && collection) persistAuthSession();
  let checking = !!token;
  let page = 'home';
  let consoleSection = 'members';
  let menuOpen = false;
  let menuButton;
  let mainNavigation;
  async function toggleMenu() {
    menuOpen = !menuOpen;
    if (menuOpen) {
      await tick();
      mainNavigation?.querySelector('a')?.focus();
    }
  }
  let accountOpen = false;
  let accountMenu, accountButton;
  let accountName = '';
  let accountAvatar = '';
  let mode = pathname === '/join' ? 'register' : 'login';
  let inviteCode = '';
  let requestingMembership = false;
  let membershipApplicationName = '';
  let membershipApplicationReason = '';
  let passwordConfirm = '';
  let identity = '';
  let password = '';
  let role = 'guest';
  $: isAdmin = role === 'admin' || role === 'octopus';
  let unreadMessages = 0;
  let messagePollTimer = null;
  $: isOctopus = role === 'octopus';
  let policy = { intervalHours: 0, retainCount: 10 };
  let backups = [];
  let loading = false;
  let saving = false;
  let creating = false;
  let downloading = '';
  let error = '';
  let notice = '';
  let expiryTimer;

  function scheduleExpiry() {
    clearTimeout(expiryTimer);
    try {
      const payload = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/')));
      const delay = payload.exp * 1000 - Date.now();
      if (!Number.isFinite(delay)) throw new Error('Invalid token');
      if (delay <= 0) {
        logout();
        error = $t('登录已失效，请重新登录。');
      } else {
        expiryTimer = setTimeout(scheduleExpiry, Math.min(delay, 2147483647));
      }
    } catch {
      logout();
      error = $t('登录已失效，请重新登录。');
    }
  }

  async function request(path, options = {}) {
    const response = await fetch(path, {
      ...options,
      headers: {
        ...(options.body && !(options.body instanceof FormData) ? { 'Content-Type': 'application/json' } : {}),
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...options.headers,
      },
    });
    if (!response.ok) {
      const data = await response.json().catch(() => ({}));
      if (response.status === 401 && token) {
        logout();
        error = $t('登录已失效，请重新登录。');
      }
      throw new Error(data.message || $t('请求失败（{status}）', { status: response.status }));
    }
    return response.status === 204 ? null : response.json();
  }

  async function refresh() {
    loading = true;
    error = '';
    try {
      const [nextPolicy, nextBackups] = await Promise.all([
        request('/api/backup-policy'), request('/api/backups'),
      ]);
      policy = nextPolicy;
      backups = nextBackups.sort((a, b) => new Date(b.modified) - new Date(a.modified));
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function login() {
    loading = true;
    error = '';
    try {
      const result = await request('/api/hpahub/login', {
        method: 'POST', body: JSON.stringify({ email: identity, password }),
      });
      collection = result.record.collectionName;
      token = result.token;
      persistAuthSession();
      scheduleExpiry();
      checking = true;
      role = (await request('/api/hpahub/me')).role;
      password = '';
      page = 'home';
      location.href = '/';
    } catch (err) {
      if (token && role === 'guest') logout();
      error = err.message;
    } finally {
      checking = false;
      loading = false;
    }
  }

  async function register() {
    loading = true;
    error = '';
    try {
      const result = await request('/api/hpahub/register', {
        method: 'POST', body: JSON.stringify({ email: identity, password, passwordConfirm, inviteCode }),
      });
      collection = result.record.collectionName;
      token = result.token;
      persistAuthSession();
      scheduleExpiry();
      checking = true;
      role = (await request('/api/hpahub/me')).role;
      password = '';
      passwordConfirm = '';
      inviteCode = '';
      page = 'home';
      location.href = '/';
    } catch (err) {
      if (token && role === 'guest') logout();
      error = err.message;
    } finally {
      loading = false;
      checking = false;
    }
  }

  async function submitMembershipApplication() {
    loading = true;
    error = '';
    notice = '';
    try {
      await request('/api/hpahub/membership-applications', {
        method: 'POST',
        body: JSON.stringify({ email: identity, name: membershipApplicationName, reason: membershipApplicationReason }),
      });
      notice = '申请已提交。管理员通过后会生成邀请码，并通过你留下的邮箱联系你。';
      identity = '';
      membershipApplicationName = '';
      membershipApplicationReason = '';
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }

  async function openConsole(section = '') {
    menuOpen = false;
    page = 'console';
    error = '';
    const aliases = { directory: 'members', backup: 'settings' };
    const requestedSection = aliases[section] || section;
    const defaultSection = isOctopus ? 'settings' : 'members';
    consoleSection = ['settings', 'members', 'projects', 'database', 'reviews', 'votes', 'official'].includes(requestedSection) ? requestedSection : defaultSection;
    if (consoleSection === 'settings' && !isOctopus) consoleSection = 'members';
    history.replaceState(null, '', `/?console=1&section=${encodeURIComponent(consoleSection)}`);
    if (consoleSection === 'settings' && isOctopus) await refresh();
  }

  function selectConsoleSection(section) {
    if (section === 'settings' && !isOctopus) return;
    consoleSection = section;
    error = '';
    notice = '';
    history.replaceState(null, '', `/?console=1&section=${encodeURIComponent(section)}`);
    if (section === 'settings') refresh();
  }

  function logout() {
    menuOpen = false;
    clearTimeout(expiryTimer);
    if (messagePollTimer) clearInterval(messagePollTimer);
    token = '';
    collection = '';
    role = 'guest';
    accountOpen = false; accountName = '';
    if (accountAvatar) URL.revokeObjectURL(accountAvatar);
    accountAvatar = '';
    clearAuthSession();
    sessionStorage.removeItem('adminToken');
    backups = [];
    password = '';
    page = 'home';
    error = '';
    notice = '';
    if (pathname !== '/') location.assign('/');
  }

  function refreshAuthToken(event) {
    token = event.detail;
    persistAuthSession();
    scheduleExpiry();
  }

  async function savePolicy() {
    saving = true;
    error = '';
    notice = '';
    try {
      policy = await request('/api/backup-policy', {
        method: 'PUT', body: JSON.stringify({ intervalHours: Number(policy.intervalHours), retainCount: Number(policy.retainCount) }),
      });
      notice = $t('备份策略已保存。');
    } catch (err) {
      error = err.message;
    } finally {
      saving = false;
    }
  }

  async function createBackup() {
    creating = true;
    error = '';
    notice = '';
    try {
      await request('/api/backups', { method: 'POST', body: JSON.stringify({ name: '' }) });
      await refresh();
      if (!error) notice = $t('备份已创建。');
    } catch (err) {
      error = err.message;
    } finally {
      creating = false;
    }
  }

  async function download(key) {
    downloading = key;
    error = '';
    try {
      const fileToken = await request('/api/files/token', { method: 'POST' });
      const link = document.createElement('a');
      link.href = `/api/backups/${encodeURIComponent(key)}?token=${encodeURIComponent(fileToken.token)}`;
      link.download = key;
      document.body.appendChild(link);
      link.click();
      link.remove();
    } catch (err) {
      error = err.message;
    } finally {
      downloading = '';
    }
  }

  function formatSize(bytes) {
    if (!bytes) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    const index = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
    return `${(bytes / 1024 ** index).toFixed(index ? 1 : 0)} ${units[index]}`;
  }

  function formatDate(value, language) {
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? value : new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeStyle: 'short' }).format(date);
  }

  onMount(async () => {
    sessionStorage.removeItem('adminToken');
    if (!token) return;
    if (!['_superusers', 'users'].includes(collection)) {
      logout();
      checking = false;
      return;
    }
    try {
      const result = await request(`/api/collections/${collection}/auth-refresh`, { method: 'POST' });
      token = result.token;
      persistAuthSession();
      scheduleExpiry();
      const me = await request('/api/hpahub/me');
      role = me.role;
      accountName = result.record?.display_name || result.record?.name || result.record?.email || '';
      if (collection === '_superusers') loadSuperuserName();
      loadAccountAvatar();
      fetchUnreadMessages();
      messagePollTimer = setInterval(fetchUnreadMessages, 60000);
      if (['admin', 'octopus'].includes(role) && new URLSearchParams(location.search).has('console')) {
        await openConsole(new URLSearchParams(location.search).get('section') || '');
      }
    } catch (err) {
      logout();
      error = $t('无法验证登录状态，请重新登录。');
    } finally {
      checking = false;
    }
  });

  async function loadSuperuserName() {
    const currentToken = token;
    try {
      const center = await request('/api/hpahub/me/center');
      if (token === currentToken) accountName = center.profile?.name || accountName;
    } catch {}
  }

  async function loadAccountAvatar() {
    try {
      const currentToken = token;
      const response = await fetch('/api/hpahub/me/center/avatar', { headers: { Authorization: `Bearer ${currentToken}` } });
      if (!response.ok || token !== currentToken) return;
      const blob = await response.blob();
      if (token === currentToken) accountAvatar = URL.createObjectURL(blob);
    } catch {}
  }
  onDestroy(() => { if (accountAvatar) URL.revokeObjectURL(accountAvatar); });

  async function fetchUnreadMessages() {
    if (!token) return;
    try {
      const result = await request('/api/hpahub/me/messages/unread-count');
      unreadMessages = result.unreadCount || 0;
    } catch {}
  }
</script>

<svelte:head><title>HPA Hub</title></svelte:head>

<svelte:window on:keydown={(event) => { if (event.key === 'Escape') { if (accountOpen) { accountOpen = false; accountButton?.focus(); } else if (menuOpen) { menuOpen = false; menuButton?.focus(); } } }} on:click={(event) => { if (accountOpen && accountMenu && !accountMenu.contains(event.target)) accountOpen = false; }} />

<div class="app-shell">
  {#if menuOpen}<button class="menu-backdrop" aria-label={$t('关闭导航菜单')} on:click={() => menuOpen = false}></button>{/if}
  <header class:menu-open={menuOpen} class="topbar">
    <a class="brand" href="/" aria-label={$t('HPA Hub 首页')}><span class="brand-mark" aria-hidden="true"><i></i><i></i><i></i></span><span>HPA<span class="brand-light">HUB</span></span></a>
    <nav id="main-navigation" class="topbar-right" bind:this={mainNavigation} aria-label={$t('主导航')}>
      <a class="text-button" href="/" aria-current={pathname === '/' && page === 'home' ? 'page' : undefined}>{$t('首页')}</a>
      <a class="text-button" href="/showcase" aria-current={pathname === '/showcase' || pathname.startsWith('/showcase/') ? 'page' : undefined}>{$t('项目大厅')}</a>
      <a class="text-button" href="/community" aria-current={pathname === '/community' || pathname.startsWith('/community/') ? 'page' : undefined}>{$t('成员列表')}</a>
      <a class="text-button" href="/hardware" aria-current={pathname === '/hardware' ? 'page' : undefined}>{$t('硬件数据库')}</a>
      <a class="text-button" href="/articles" aria-current={pathname === '/articles' || pathname.startsWith('/articles/') ? 'page' : undefined}>{$t('评测文章')}</a>
      {#if token && !checking}
        {#if isAdmin}
          {#if pathname === '/'}<button class="text-button" aria-current={page === 'console' ? 'page' : undefined} on:click={() => openConsole()}>{$t('管理控制台')}</button>
          {:else}<a class="text-button" href="/?console=1">{$t('管理控制台')}</a>{/if}
        {/if}
      {/if}
      <div class="sidebar-footer">
        {#if token && !checking}
          <div class="account-menu" bind:this={accountMenu}>
            <button type="button" class="account-button" bind:this={accountButton} aria-expanded={accountOpen} aria-controls="account-menu" on:click={() => accountOpen = !accountOpen}>
              {#if accountAvatar}<img src={accountAvatar} alt="" />{:else}<span class="account-avatar-default" aria-hidden="true"></span>{/if}
              <span class="account-id">{accountName}</span>
            </button>
            {#if accountOpen}
              <div id="account-menu" class="account-popover">
                <a href="/me">{$t('个人中心')}</a>
                <a href="/settings">{$t('账户设置')}</a>
                {#if ['member', 'elite', 'admin', 'octopus'].includes(role)}<a href="/my-projects">{$t('我的项目')}</a>{/if}
                {#if ['member', 'elite', 'admin', 'octopus'].includes(role)}<a href="/publish">{$t('发布')}</a><a href="/messages">{$t('站内消息')}{#if unreadMessages > 0}<span class="nav-badge">{unreadMessages}</span>{/if}</a>{/if}
                <button type="button" on:click={logout}>{$t('退出登录')}</button>
              </div>
            {/if}
          </div>
        {:else if !checking}
          <a class="text-button" href="/sign-in">{$t('登录')}</a>
        {/if}
        <div class="language-select"><Select bind:value={$locale} ariaLabel={$t('语言')} options={Object.entries(languages).map(([value, label]) => ({ value, label }))} /></div>
      </div>
    </nav>
  </header>
  <button class="menu-toggle" bind:this={menuButton} aria-label={menuOpen ? $t('关闭导航菜单') : $t('打开导航菜单')} aria-expanded={menuOpen} aria-controls="main-navigation" on:click={toggleMenu}>
    <span aria-hidden="true">{menuOpen ? '×' : '☰'}</span>
  </button>

  {#if checking}
    <main class="dashboard"><p role="status">{$t('正在验证登录状态…')}</p></main>
  {:else if pathname === '/hardware'}
    <Hardware {token} admin={isAdmin} />
  {:else if pathname === '/articles' || pathname.startsWith('/articles/') || pathname === '/publish'}
    <ReviewArticles {pathname} {token} />
  {:else if pathname === '/me/skills'}
    {#if token}
      <SkillEditor {token} />
    {:else}
      <main class="dashboard"><h1>{$t('技能管理')}</h1><p>{$t('请先登录后管理技能。')}</p><a href="/sign-in">{$t('登录')}</a></main>
    {/if}
  {:else if pathname === '/messages'}
    {#if token}
      <Messages {token} />
    {:else}
      <main class="dashboard"><h1>{$t('站内消息')}</h1><p>{$t('请先登录后查看消息。')}</p><a href="/sign-in">{$t('登录')}</a></main>
    {/if}
  {:else if pathname === '/my-projects'}
    {#if token}
      <MyProjects {token} />
    {:else}
      <main class="dashboard"><h1>{$t('我的项目')}</h1><p>{$t('请先登录后查看我的项目。')}</p><a href="/sign-in">{$t('登录')}</a></main>
    {/if}
  {:else if pathname === '/me'}
    {#if token}
      <PersonalCenter {token} on:profileSaved={(event) => { accountName = event.detail.name || accountName; }} />
    {:else}
      <main class="dashboard"><h1>{$t('个人中心')}</h1><p>{$t('请先登录后查看个人中心。')}</p><a href="/sign-in">{$t('登录')}</a></main>
    {/if}
  {:else if pathname === '/me/home'}
    {#if token && ['member', 'elite', 'admin', 'octopus'].includes(role)}
      <ProfileVisibility {token} /><div class="dashboard"><h2>{$t('编辑主页内容')}</h2><Editors {token} cardsOnly={true} /></div>
    {:else}
      <main class="dashboard"><h1>{$t('无权访问')}</h1><p>{$t('请使用有权限的账户登录。')}</p><a href="/sign-in">{$t('登录')}</a></main>
    {/if}
  {:else if pathname === '/settings'}
    {#if token}<PasswordSettings {token} on:tokenChanged={refreshAuthToken} />{:else}<main class="dashboard"><h1>{$t('无权访问')}</h1><a href="/sign-in">{$t('登录')}</a></main>{/if}
  {:else if pathname === '/sign-in' || pathname === '/join'}
    <main class="login-layout">
      <section class="login-intro">
        <h1>{$t('欢迎来到')}<br /><em>HPA Hub。</em></h1>
        <p>{$t('登录你的账户，开始使用 HPA Hub。新成员可使用邀请码注册或提交加入申请。')}</p>
        <div class="archive-art" aria-hidden="true"><div class="art-label">HPA<br />HUB</div><div class="art-rings"><span></span><span></span><span></span></div><div class="art-bottom">WELCOME <span>✳</span></div></div>
      </section>
      <section class="login-panel" aria-labelledby="login-title">
        <div class="panel-top"><span>{$t('账户访问')}</span><span>HPA HUB</span></div>
        <h2 id="login-title">{mode === 'login' ? $t('登录') : requestingMembership ? $t('申请加入 HPA Hub') : $t('使用邀请码注册')}</h2>
        <p class="muted">{mode === 'login' ? $t('普通用户与管理员使用同一入口登录。') : requestingMembership ? $t('提交邮箱、昵称和申请理由，管理员审核后会发放邀请码。') : $t('邀请码有效期为 24 小时，仅可使用一次。')}</p>
        {#if mode === 'register'}<div class="join-options"><button type="button" class:active={!requestingMembership} on:click={() => { requestingMembership = false; error = ''; notice = ''; }}>{$t('我有邀请码')}</button><button type="button" class:active={requestingMembership} on:click={() => { requestingMembership = true; error = ''; notice = ''; }}>{$t('没有邀请码，申请加入')}</button></div>{/if}
        <form on:submit|preventDefault={mode === 'login' ? login : requestingMembership ? submitMembershipApplication : register} class="login-form">
          <label for="identity">{mode === 'login' ? $t('账号或邮箱') : $t('邮箱')}</label>
          {#if mode === 'login'}
            <input id="identity" type="text" bind:value={identity} autocomplete="username" placeholder={$t('输入账号或邮箱')} required />
          {:else}
            <input id="identity" type="email" bind:value={identity} autocomplete="username" placeholder="name@example.com" required />
          {/if}
          {#if mode !== 'register' || !requestingMembership}
            <label for="password">{$t('密码')}</label>
            <input id="password" type="password" bind:value={password} autocomplete={mode === 'login' ? 'current-password' : 'new-password'} placeholder={$t('输入密码')} required />
          {/if}
          {#if mode === 'register' && requestingMembership}
            <label for="application-name">{$t('昵称')}</label>
            <input id="application-name" bind:value={membershipApplicationName} maxlength="80" required />
            <label for="application-reason">{$t('申请理由')}</label>
            <textarea id="application-reason" bind:value={membershipApplicationReason} maxlength="2000" rows="4" required></textarea>
          {/if}
          {#if mode === 'register' && !requestingMembership}
            <label for="password-confirm">{$t('确认密码')}</label>
            <input id="password-confirm" type="password" bind:value={passwordConfirm} autocomplete="new-password" required />
            <label for="invite-code">{$t('邀请码')}</label>
            <input id="invite-code" bind:value={inviteCode} autocomplete="off" placeholder="HPA-XXXXXXXX" required />
          {/if}
          {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
          {#if notice}<p class="message success" role="status">{$t(notice)}</p>{/if}
          <button class="primary login-submit" type="submit" disabled={loading}>{loading ? $t('请稍候…') : (mode === 'login' ? $t('登录') : requestingMembership ? $t('提交加入申请') : $t('注册'))} <span aria-hidden="true">↗</span></button>
        </form>
        <p class="login-foot">{mode === 'login' ? $t('还没有账户？') : $t('已有账户？')} <a class="text-button" href={mode === 'login' ? '/join' : '/sign-in'}>{mode === 'login' ? $t('使用邀请码注册') : $t('返回登录')}</a></p>
      </section>
    </main>
  {:else if pathname !== '/' || page === 'home' || !isAdmin}
    {#key token}<PublicPages {pathname} {token} {role} />{/key}
  {:else}
    <main class="dashboard">
      <div class="breadcrumb">{$t('管理控制台')} <span>/</span> {$t(consoleSection === 'settings' ? '设置' : consoleSection === 'members' ? '成员管理' : consoleSection === 'projects' ? '项目管理' : consoleSection === 'database' ? '数据库管理' : consoleSection === 'reviews' ? '评测文章管理' : consoleSection === 'votes' ? '投票' : '官方发布')}</div>
      <div class="page-heading"><div><h1>{$t(consoleSection === 'settings' ? '设置' : consoleSection === 'members' ? '成员管理' : consoleSection === 'projects' ? '项目管理' : consoleSection === 'database' ? '数据库管理' : consoleSection === 'reviews' ? '评测文章管理' : consoleSection === 'votes' ? '投票' : '官方发布')}<span class="heading-dot">.</span></h1>{#if consoleSection === 'settings'}<p>{$t('管理自动备份策略，或随时创建一份备份。')}</p>{/if}</div>{#if consoleSection === 'settings' && isOctopus}<button class="primary" on:click={createBackup} disabled={creating || loading}><span class="plus" aria-hidden="true">＋</span> {creating ? $t('正在创建…') : $t('立即备份')}</button>{/if}</div>
      <nav class="console-tabs" aria-label={$t('管理控制台')}>
        {#if isOctopus}<button type="button" class:primary={consoleSection === 'settings'} class:secondary={consoleSection !== 'settings'} aria-pressed={consoleSection === 'settings'} on:click={() => selectConsoleSection('settings')}>{$t('设置')}</button>{/if}
        <button type="button" class:primary={consoleSection === 'members'} class:secondary={consoleSection !== 'members'} aria-pressed={consoleSection === 'members'} on:click={() => selectConsoleSection('members')}>{$t('成员管理')}</button>
        <button type="button" class:primary={consoleSection === 'projects'} class:secondary={consoleSection !== 'projects'} aria-pressed={consoleSection === 'projects'} on:click={() => selectConsoleSection('projects')}>{$t('项目管理')}</button>
        <button type="button" class:primary={consoleSection === 'database'} class:secondary={consoleSection !== 'database'} aria-pressed={consoleSection === 'database'} on:click={() => selectConsoleSection('database')}>{$t('数据库管理')}</button>
        <button type="button" class:primary={consoleSection === 'reviews'} class:secondary={consoleSection !== 'reviews'} aria-pressed={consoleSection === 'reviews'} on:click={() => selectConsoleSection('reviews')}>{$t('评测文章管理')}</button>
        <button type="button" class:primary={consoleSection === 'votes'} class:secondary={consoleSection !== 'votes'} aria-pressed={consoleSection === 'votes'} on:click={() => selectConsoleSection('votes')}>{$t('投票')}</button>
        <button type="button" class:primary={consoleSection === 'official'} class:secondary={consoleSection !== 'official'} aria-pressed={consoleSection === 'official'} on:click={() => selectConsoleSection('official')}>{$t('官方发布')}</button>
      </nav>
      {#if error}<div class="message error" role="alert">{$t(error)}</div>{/if}
      {#if notice}<div class="message success" role="status">{notice}</div>{/if}
      {#if consoleSection === 'settings' && isOctopus}
      <div class="content-grid">
        <section class="policy-section" aria-labelledby="policy-title">
          <div class="section-head"><div><div class="section-icon" aria-hidden="true">◷</div><h2 id="policy-title">{$t('自动备份')}</h2><p>{$t('设置备份频率与保留数量。')}</p></div><span class:enabled={Number(policy.intervalHours) > 0} class="status"><span></span>{Number(policy.intervalHours) > 0 ? $t('已启用') : $t('未启用')}</span></div>
          <form on:submit|preventDefault={savePolicy} class="policy-form">
            <label for="interval">{$t('备份间隔')} <span>{$t('小时')}</span></label>
            <input id="interval" type="number" min="0" max="8760" step="1" bind:value={policy.intervalHours} required disabled={loading} />
            <p class="field-help">{$t('设为 0 时关闭自动备份。')}</p>
            <label for="retention">{$t('保留数量')} <span>{$t('份')}</span></label>
            <input id="retention" type="number" min="1" max="100" step="1" bind:value={policy.retainCount} required disabled={loading} />
            <p class="field-help">{$t('仅限制自动备份数量，不删除手动备份。')}</p>
            <button class="secondary" type="submit" disabled={saving || loading}>{saving ? $t('正在保存…') : $t('保存策略')} <span aria-hidden="true">↗</span></button>
          </form>
          <div class="policy-note"><span aria-hidden="true">✳</span><p>{$t('定期检查备份文件，并将重要副本下载到安全的位置。')}</p></div>
        </section>
        <section class="archive-section" aria-labelledby="archive-title">
          <div class="archive-head"><div><h2 id="archive-title">{$t('备份记录')} <span class="count">{backups.length}</span></h2><p>{$t('查看和下载已保存的备份文件。')}</p></div><button class="refresh" on:click={refresh} disabled={loading} aria-label={$t('刷新备份列表')} title={$t('刷新备份列表')}>↻</button></div>
          <div class="table-wrap"><table><thead><tr><th>{$t('文件名称')}</th><th>{$t('创建时间')}</th><th>{$t('大小')}</th><th><span class="sr-only">{$t('操作')}</span></th></tr></thead><tbody>
            {#each backups as backup (backup.key)}<tr><td><div class="file-name"><span class="file-icon" aria-hidden="true">▤</span><span>{backup.key}</span></div></td><td>{formatDate(backup.modified, $locale)}</td><td class="size">{formatSize(backup.size)}</td><td><button class="download" on:click={() => download(backup.key)} disabled={!!downloading}>{downloading === backup.key ? $t('准备中…') : $t('下载')} <span aria-hidden="true">↓</span></button></td></tr>{/each}
          </tbody></table></div>
          {#if !backups.length}<div class="empty"><div class="empty-symbol" aria-hidden="true">⌑</div><h3>{loading ? $t('正在加载备份') : $t('还没有备份记录')}</h3><p>{loading ? $t('请稍候。') : $t('创建第一份备份，文件将显示在这里。')}</p></div>{/if}
          <div class="archive-footer"><span>{$t('备份文件存储于服务器')}</span><span>HPA HUB / ARCHIVE</span></div>
        </section>
      </div>
      {:else if consoleSection === 'members'}
        <AdminDirectory {token} view="members" />
      {:else if consoleSection === 'projects'}
        <AdminDirectory {token} view="projects" />
      {:else if consoleSection === 'database'}
        <Hardware {token} admin={true} embedded={true} />
      {:else if consoleSection === 'reviews'}
        <ReviewArticles {token} pathname="/articles" adminPanel={true} />
      {:else if consoleSection === 'votes'}
        <Editors {token} manage={true} votesOnly={true} />
      {:else if consoleSection === 'official'}
        <Editors {token} manage={true} />
      {:else}
        <AdminDirectory {token} view="members" />
      {/if}
    </main>
  {/if}
  <footer class="site-footer"><span>HPA HUB</span><span>{$t('欢迎来到 HPA Hub。')}</span></footer>
</div>

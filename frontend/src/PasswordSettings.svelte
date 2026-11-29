<script>
  import { createEventDispatcher } from 'svelte';
  import { t } from './i18n.js';

  export let token;
  const dispatch = createEventDispatcher();
  let currentPassword = '';
  let newPassword = '';
  let confirmPassword = '';
  let busy = false;
  let error = '';
  let notice = '';

  async function changePassword() {
    busy = true;
    error = '';
    notice = '';
    try {
      const response = await fetch('/api/hpahub/me/password', {
        method: 'POST',
        headers: { Authorization: `Bearer ${token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ currentPassword, newPassword, confirmPassword }),
        cache: 'no-store',
      });
      const result = await response.json().catch(() => ({}));
      if (!response.ok) throw new Error(result.message || '无法修改密码，请稍后重试。');
      dispatch('tokenChanged', result.token);
      currentPassword = '';
      newPassword = '';
      confirmPassword = '';
      notice = '密码修改成功。';
    } catch (err) {
      error = err.message || '无法修改密码，请稍后重试。';
    } finally {
      busy = false;
    }
  }
</script>

<main class="dashboard password-settings">
  <section class="password-panel">
    <div class="panel-heading">
      <div><h2>{$t('修改密码')}</h2><p>{$t('先验证当前密码，再设置新密码。')}</p></div>
    </div>
    {#if error}<p class="message error" role="alert">{$t(error)}</p>{/if}
    {#if notice}<p class="message success" role="status">{$t(notice)}</p>{/if}
    <form on:submit|preventDefault={changePassword}>
      <label>{$t('当前密码')}<input type="password" bind:value={currentPassword} autocomplete="current-password" required /></label>
      <div class="password-fields">
        <label>{$t('新密码')}<input type="password" bind:value={newPassword} autocomplete="new-password" minlength="8" maxlength="71" required /></label>
        <label>{$t('确认新密码')}<input type="password" bind:value={confirmPassword} autocomplete="new-password" minlength="8" maxlength="71" required /></label>
      </div>
      {#if newPassword && confirmPassword && newPassword !== confirmPassword}<p class="password-hint">{$t('两次输入的新密码不一致。')}</p>{/if}
      <button class="primary" type="submit" disabled={busy || !currentPassword || !newPassword || !confirmPassword || newPassword !== confirmPassword}>
        {busy ? $t('正在修改…') : $t('保存新密码')}
      </button>
    </form>
  </section>
</main>

<style>
  .password-panel { padding: 22px; border: 1px solid var(--border-subtle); border-radius: var(--radius-md); background: var(--surface); }
  .panel-heading h2 { margin: 0; font-size: 18px; }
  .panel-heading p { margin: 6px 0 18px; color: var(--ink-muted); font-size: 13px; }
  form { display: grid; gap: 14px; max-width: 680px; }
  label { display: grid; gap: 6px; color: var(--ink-secondary); font-size: 13px; }
  input { width: 100%; padding: 10px 12px; border: 1px solid var(--border-default); border-radius: var(--radius-sm); background: var(--surface-elevated); color: var(--ink-primary); font: inherit; }
  .password-fields { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 14px; }
  .password-hint { margin: -6px 0 0; color: var(--danger); font-size: 12px; }
  button { justify-self: start; }
  @media (max-width: 600px) { .password-fields { grid-template-columns: 1fr; } }
</style>

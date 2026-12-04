<script>
  import { onDestroy } from 'svelte';
  import { t } from './i18n.js';

  export let id = '';
  export let name = '';
  export let avatarUrl = '';
  export let size = 32;
  export let token = '';
  export let ring = false;
  export let hoverCard = false;

  let trigger;
  let details;
  let open = false;
  let loading = false;
  let position = { left: 12, top: 12 };
  let closeTimer;
  const tooltipId = `member-avatar-${Math.random().toString(36).slice(2)}`;
  const genderLabels = { male: '男', female: '女', nonbinary: '非二元', ftm: 'FtM', mtf: 'MtF' };
  const roleLabels = { octopus: '章鱼', admin: '管理', elite: '精英干员', member: '干员', visitor: '访客', user: '访客' };

  function positionCard() {
    if (!trigger || typeof window === 'undefined') return;
    const rect = trigger.getBoundingClientRect();
    const width = Math.min(280, window.innerWidth - 24);
    const left = Math.max(12, Math.min(rect.left + rect.width / 2 - width / 2, window.innerWidth - width - 12));
    const top = rect.bottom + 188 > window.innerHeight ? Math.max(12, rect.top - 178) : rect.bottom + 8;
    position = { left, top };
  }

  async function showCard() {
    if (!id) return;
    clearTimeout(closeTimer);
    open = true;
    positionCard();
    if (details || loading) return;
    loading = true;
    try {
      const response = await fetch(`/api/hpahub/members/${encodeURIComponent(id)}/summary`, {
        cache: 'no-store',
        headers: token ? { Authorization: `Bearer ${token}` } : {},
      });
      if (response.ok) details = await response.json();
    } catch { /* The avatar remains usable when the compact card cannot load. */ }
    finally { loading = false; }
  }

  function hideSoon() {
    clearTimeout(closeTimer);
    closeTimer = setTimeout(() => open = false, 180);
  }

  function portal(node) {
    document.body.appendChild(node);
    return { destroy: () => node.remove() };
  }

  onDestroy(() => clearTimeout(closeTimer));
</script>

<svelte:window on:scroll|capture={hoverCard ? positionCard : undefined} on:resize={hoverCard ? positionCard : undefined} />
<svelte:element
  this={id ? 'a' : 'span'}
  bind:this={trigger}
  class="member-avatar"
  class:with-ring={ring}
  style={`--avatar-size:${size}px`}
  href={id ? `/community/${encodeURIComponent(id)}` : undefined}
  aria-label={name || undefined}
  aria-describedby={hoverCard && open && id ? tooltipId : undefined}
  on:mouseenter={hoverCard ? showCard : undefined}
  on:mouseleave={hoverCard ? hideSoon : undefined}
  on:focusin={hoverCard ? showCard : undefined}
  on:focusout={hoverCard ? hideSoon : undefined}
>
  {#if avatarUrl}<img src={avatarUrl} alt="" loading="lazy" />{:else}<span class="avatar-placeholder" aria-hidden="true"></span>{/if}
</svelte:element>

{#if hoverCard && open && id}
  <aside
    use:portal
    id={tooltipId}
    class="member-avatar-card"
    role="tooltip"
    style={`left:${position.left}px;top:${position.top}px`}
    on:mouseenter={() => clearTimeout(closeTimer)}
    on:mouseleave={hideSoon}
  >
    <strong>{details?.name || name}</strong>
    <div class="badges">
      {#if details?.gender}<span>{$t(genderLabels[details.gender] || details.gender)}</span>{/if}
      {#if details?.role}<span>{$t(roleLabels[details.role] || details.role)}</span>{/if}
      {#if details?.smallCard?.profession}<span>{details.smallCard.profession}</span>{/if}
      {#each details?.smallCard?.titles || [] as title}<span>{title}</span>{/each}
    </div>
  </aside>
{/if}

<style>
  .member-avatar { position: relative; z-index: 1; display: inline-flex; flex: none; width: var(--avatar-size); height: var(--avatar-size); vertical-align: middle; border-radius: 50%; }
  .member-avatar:hover, .member-avatar:focus-visible { z-index: 2; }
  .member-avatar img, .avatar-placeholder { display: block; width: 100%; height: 100%; flex: none; border: 1px solid var(--border-subtle); border-radius: 50%; background: linear-gradient(135deg, #d7eee1, #b3dec6); object-fit: cover; }
  .with-ring img, .with-ring .avatar-placeholder { border: 2px solid var(--surface); }
  .member-avatar-card { position: fixed; z-index: 10000; width: min(280px, calc(100vw - 24px)); padding: 12px; border: 1px solid var(--border-default); border-radius: var(--radius-md); background: var(--surface-elevated); box-shadow: var(--shadow-md); color: var(--ink-primary); font: 13px/1.4 var(--font-sans); }
  .member-avatar-card strong { display: block; margin-bottom: 9px; overflow-wrap: anywhere; font-size: 14px; }
  .badges { display: flex; flex-wrap: wrap; gap: 6px; }
  .badges span { max-width: 100%; padding: 3px 8px; overflow: hidden; border: 1px solid var(--border-subtle); border-radius: 999px; background: var(--surface-soft); color: var(--ink-secondary); text-overflow: ellipsis; white-space: nowrap; }
</style>

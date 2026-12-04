<script>
  import MemberAvatar from './MemberAvatar.svelte';

  export let member = {};
</script>

<svelte:element
  this={member.id ? 'a' : 'article'}
  class="member-participant-card"
  class:member-participant-card-link={!!member.id}
  href={member.id ? `/community/${encodeURIComponent(member.id)}` : undefined}
  aria-label={member.id ? member.name : undefined}
>
  <MemberAvatar name={member.name} avatarUrl={member.avatarUrl} size={32} />
  <span class="member-name">{member.name}</span>
</svelte:element>

<style>
  .member-participant-card { display:flex; align-items:center; gap:9px; min-width:0; padding:8px 10px; border:1px solid var(--border-subtle); border-radius:var(--radius-sm); background:var(--surface); color:var(--ink-secondary); font-size:13px; }
  .member-participant-card-link { text-decoration:none; }
  .member-participant-card-link:hover { border-color:var(--border-strong); color:var(--accent-deep); }
  .member-participant-card-link:focus-visible { outline:2px solid var(--accent); outline-offset:2px; }
  .member-name { min-width:0; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; }
</style>

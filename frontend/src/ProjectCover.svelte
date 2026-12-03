<script>
  import { onDestroy } from 'svelte';
  export let url = '';
  export let token = '';
  export let alt = '';
  let src = '', previous = '', sequence = 0;
  $: if (url !== previous) { previous = url; load(url); }
  async function load(value) {
    const current = ++sequence;
    if (src.startsWith('blob:')) URL.revokeObjectURL(src);
    src = '';
    if (!value) return;
    try {
      const response = await fetch(value, { headers: token ? { Authorization: `Bearer ${token}` } : {}, cache: 'no-store' });
      if (!response.ok) return;
      const blob = await response.blob();
      if (current === sequence) src = URL.createObjectURL(blob);
    } catch { /* Image is optional. */ }
  }
  onDestroy(() => { sequence++; if (src.startsWith('blob:')) URL.revokeObjectURL(src); });
</script>
{#if src}<img {src} {alt} />{/if}
<style>img { display:block; max-width:100%; max-height:260px; object-fit:cover; border:1px solid var(--border-default); border-radius:var(--radius-sm); }</style>

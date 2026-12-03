<script>
  import { tick } from 'svelte';

  export let value;
  export let options = [];
  export let label;
  export let idPrefix;
  let buttons = [];

  async function navigate(event, index) {
    let next;
    if (event.key === 'ArrowRight') next = (index + 1) % options.length;
    else if (event.key === 'ArrowLeft') next = (index - 1 + options.length) % options.length;
    else if (event.key === 'Home') next = 0;
    else if (event.key === 'End') next = options.length - 1;
    else return;
    event.preventDefault();
    value = options[next].value;
    await tick();
    buttons[next]?.focus();
  }
</script>

<div class="tab-list" role="tablist" aria-label={label} tabindex="-1">
  {#each options as option, index (option.value)}
    <button bind:this={buttons[index]} type="button" role="tab" id={`${idPrefix}-tab-${option.value}`}
      aria-controls={value === option.value ? `${idPrefix}-panel-${option.value}` : undefined} aria-selected={value === option.value}
      tabindex={value === option.value ? 0 : -1} class:active={value === option.value}
      on:click={() => value = option.value} on:keydown={(event) => navigate(event, index)}>{option.label}</button>
  {/each}
</div>

<style>
  .tab-list { display: flex; gap: 4px; margin-bottom: 20px; overflow-x: auto; border-bottom: 1px solid var(--border-subtle); }
  button { flex: none; min-height: 44px; padding: 10px 16px; border: 0; border-bottom: 2px solid transparent; background: transparent; color: var(--ink-secondary); font: inherit; cursor: pointer; }
  button:hover { background: var(--surface-tint); color: var(--ink-primary); }
  button.active { border-color: var(--accent-bright); color: var(--ink-primary); font-weight: 600; }
  button:focus-visible { outline: 2px solid var(--accent-bright); outline-offset: -3px; }
</style>

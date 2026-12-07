<script>
  import { createEventDispatcher } from 'svelte';
  import { Star, Send } from 'lucide-svelte';

  export let title = 'Baholash (0.1 / 5.0)';
  export let loading = false;
  export let initialScore = 4.5;

  const dispatch = createEventDispatcher();
  let score = initialScore;
  let comment = '';

  const presets = [0.5, 1.0, 2.5, 4.0, 5.0];

  function handleSubmit() {
    const normalized = Math.round(Number(score) * 10) / 10;
    dispatch('submit', { score: normalized, comment });
    comment = '';
  }
</script>

<div class="cyber-card p-4 space-y-3">
  <div class="flex items-center justify-between">
    <h4 class="font-display font-bold text-sm uppercase tracking-wider text-cyber-cyan flex items-center gap-1.5">
      <Star class="w-4 h-4 text-cyber-amber fill-cyber-amber" />
      {title}
    </h4>
    <div class="font-mono text-lg font-bold text-cyber-amber px-2.5 py-0.5 rounded bg-cyber-elevated border border-cyber-amber/40">
      {Number(score).toFixed(1)} <span class="text-xs text-cyber-muted">/ 5.0</span>
    </div>
  </div>

  <div>
    <input
      type="range"
      min="0.1"
      max="5.0"
      step="0.1"
      bind:value={score}
      class="w-full accent-cyber-cyan cursor-pointer"
    />
    <div class="flex items-center justify-between text-[11px] font-mono text-cyber-muted mt-1">
      <span>0.1 (eng past)</span>
      <div class="flex gap-1.5">
        {#each presets as p}
          <button
            type="button"
            on:click={() => (score = p)}
            class="px-2 py-0.5 rounded border text-[10px] transition {Number(score).toFixed(1) === p.toFixed(1)
              ? 'bg-cyber-amber/20 text-cyber-amber border-cyber-amber'
              : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20 hover:text-cyber-text'}"
          >
            {p.toFixed(1)}
          </button>
        {/each}
      </div>
      <span>5.0 (a'lo)</span>
    </div>
  </div>

  <textarea
    rows="2"
    bind:value={comment}
    placeholder="Izoh qoldiring (ixtiyoriy)..."
    class="cyber-input resize-none"
  ></textarea>

  <button type="button" on:click={handleSubmit} disabled={loading} class="cyber-btn-primary w-full">
    <Send class="w-4 h-4" />
    {loading ? 'Yuborilmoqda...' : 'Bahoni Saqlash'}
  </button>
</div>

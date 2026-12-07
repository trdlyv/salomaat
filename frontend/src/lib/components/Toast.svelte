<script>
  import { toasts } from '../stores/toast.js';
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2 max-w-sm">
  {#each $toasts as t (t.id)}
    <div
      class="px-4 py-2.5 rounded-md border font-mono text-xs backdrop-blur-md shadow-lg transition {t.type === 'error'
        ? 'bg-cyber-void/95 border-cyber-magenta text-cyber-magenta shadow-neon-magenta'
        : t.type === 'success'
        ? 'bg-cyber-void/95 border-cyber-lime text-cyber-lime shadow-neon-lime'
        : 'bg-cyber-void/95 border-cyber-cyan text-cyber-cyan shadow-neon-cyan'}"
    >
      {t.message}
    </div>
  {/each}
</div>

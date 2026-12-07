<script>
  import { Search, User, Star, ShieldCheck, ArrowRight } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';
  import { formatScore } from '../lib/utils/format.js';

  let query = '';
  let foundUser = null;
  let loading = false;

  async function handleSearch() {
    if (!query.trim()) return;
    loading = true;
    foundUser = null;
    try {
      const res = await api.lookupUser(query);
      foundUser = res.data;
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      loading = false;
    }
  }
</script>

<section class="max-w-2xl mx-auto px-4 py-10 space-y-6">
  <div class="cyber-card p-6 space-y-4">
    <div>
      <h1 class="font-display font-bold text-2xl text-cyber-text">
        FOYDALANUVCHINI <span class="text-cyber-cyan">ID</span> YOKI <span class="text-cyber-magenta">LOGIN</span> ORQALI TOPISH
      </h1>
      <p class="text-xs text-cyber-muted mt-1">
        Masalan: <span class="font-mono text-cyber-cyan">2</span> yoki <span class="font-mono text-cyber-cyan">cyber_host</span>
      </p>
    </div>

    <form on:submit|preventDefault={handleSearch} class="flex gap-2">
      <div class="relative flex-1">
        <Search class="w-4 h-4 text-cyber-cyan absolute left-3 top-2.5" />
        <input
          type="text"
          bind:value={query}
          placeholder="Foydalanuvchi ID raqami yoki logini..."
          class="cyber-input pl-9 font-mono"
        />
      </div>
      <button type="submit" disabled={loading} class="cyber-btn-primary">
        {loading ? 'Qidirilmoqda...' : 'Topish'}
      </button>
    </form>
  </div>

  {#if foundUser}
    <div class="cyber-card p-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4 border-cyber-cyan/50">
      <div class="space-y-1.5">
        <div class="flex items-center gap-2">
          <User class="w-5 h-5 text-cyber-cyan" />
          <span class="font-display font-bold text-xl text-cyber-text">
            {foundUser.full_name || foundUser.login}
          </span>
          <span class="font-mono text-xs px-2 py-0.5 rounded bg-cyber-cyan/15 text-cyber-cyan">
            ID #{foundUser.id}
          </span>
          {#if foundUser.privileges?.some((p) => p.privilege_key === 'verified_host')}
            <ShieldCheck class="w-4 h-4 text-cyber-lime" />
          {/if}
        </div>
        <div class="font-mono text-xs text-cyber-muted">
          @{foundUser.login} · Rol: <span class="text-cyber-text">{foundUser.role}</span>
        </div>
        <div class="flex items-center gap-1.5 font-mono text-sm text-cyber-amber">
          <Star class="w-4 h-4 fill-cyber-amber" />
          {formatScore(foundUser.rating_avg)} / 5.0
          <span class="text-xs text-cyber-muted">({foundUser.rating_count} ta baho)</span>
        </div>
      </div>

      <button type="button" on:click={() => navigate(`/users/${foundUser.id}`)} class="cyber-btn-primary text-xs">
        Profil va Baholash
        <ArrowRight class="w-4 h-4 icon-slide-hover" />
      </button>
    </div>
  {/if}
</section>

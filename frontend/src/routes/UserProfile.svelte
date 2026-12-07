<script>
  import { onMount } from 'svelte';
  import { User, Star, Shield, Phone, Award } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { currentUser } from '../lib/stores/auth.js';
  import { pushToast } from '../lib/stores/toast.js';
  import { formatScore } from '../lib/utils/format.js';
  import RatingSlider from '../lib/components/RatingSlider.svelte';

  export let userId;

  let profile = null;
  let ratings = [];
  let loading = true;
  let ratingBusy = false;
  let targetType = 'landlord'; // 'landlord' | 'user'

  onMount(loadProfile);
  $: if (userId) loadProfile();

  async function loadProfile() {
    loading = true;
    try {
      const [uRes, rRes] = await Promise.all([api.getUser(userId), api.getUserRatings(userId)]);
      profile = uRes.data;
      ratings = rRes.data || [];
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      loading = false;
    }
  }

  async function handleRate(e) {
    ratingBusy = true;
    try {
      await api.submitRating({
        target_type: targetType,
        target_user_id: Number(userId),
        score: e.detail.score,
        comment: e.detail.comment,
      });
      pushToast(`Baho yuborildi: ${e.detail.score.toFixed(1)} / 5.0`, 'success');
      await loadProfile();
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      ratingBusy = false;
    }
  }
</script>

<section class="max-w-4xl mx-auto px-4 py-8 space-y-6">
  {#if loading}
    <div class="cyber-card p-10 text-center font-mono text-cyber-cyan animate-pulse">LOADING PROFILE...</div>
  {:else if !profile}
    <div class="cyber-card p-10 text-center font-mono text-cyber-magenta">Foydalanuvchi topilmadi</div>
  {:else}
    <div class="cyber-card p-6 flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div class="space-y-2">
        <div class="flex flex-wrap items-center gap-2">
          <div class="w-11 h-11 rounded-md bg-cyber-cyan/15 border border-cyber-cyan/40 flex items-center justify-center">
            <User class="w-6 h-6 text-cyber-cyan" />
          </div>
          <div>
            <h1 class="font-display font-bold text-2xl text-cyber-text">
              {profile.full_name || profile.login}
            </h1>
            <div class="font-mono text-xs text-cyber-cyan">
              @{profile.login} · ID #{profile.id} · {profile.role.toUpperCase()}
            </div>
          </div>
        </div>

        {#if profile.phone}
          <div class="font-mono text-xs text-cyber-lime flex items-center gap-1.5">
            <Phone class="w-3.5 h-3.5" /> {profile.phone}
          </div>
        {/if}

        {#if profile.privileges?.length}
          <div class="flex flex-wrap gap-1.5 pt-1">
            {#each profile.privileges as p}
              <span class="px-2.5 py-0.5 rounded bg-cyber-lime/15 border border-cyber-lime/40 font-mono text-[11px] text-cyber-lime flex items-center gap-1">
                <Award class="w-3 h-3" /> {p.privilege_key}
              </span>
            {/each}
          </div>
        {/if}
      </div>

      <div class="p-4 rounded-lg bg-cyber-elevated border border-cyber-amber/40 text-center min-w-[150px]">
        <div class="font-mono text-[11px] text-cyber-muted uppercase">Umumiy Reyting</div>
        <div class="font-mono text-3xl font-bold text-cyber-amber flex items-center justify-center gap-1.5 mt-1">
          <Star class="w-6 h-6 fill-cyber-amber" />
          {formatScore(profile.rating_avg)}
        </div>
        <div class="font-mono text-xs text-cyber-muted">{profile.rating_count} ta baho (/ 5.0)</div>
      </div>
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
      {#if $currentUser && Number($currentUser.id) !== Number(profile.id)}
        <div class="space-y-3">
          <div class="flex gap-2">
            <button
              type="button"
              on:click={() => (targetType = 'landlord')}
              class="flex-1 py-2 rounded font-mono text-xs border transition {targetType === 'landlord'
                ? 'bg-cyber-cyan/20 text-cyber-cyan border-cyber-cyan'
                : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
            >
              Ijarachi sifatida baholash
            </button>
            <button
              type="button"
              on:click={() => (targetType = 'user')}
              class="flex-1 py-2 rounded font-mono text-xs border transition {targetType === 'user'
                ? 'bg-cyber-magenta/20 text-cyber-magenta border-cyber-magenta'
                : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
            >
              Foydalanuvchi sifatida baholash
            </button>
          </div>

          <RatingSlider
            title={targetType === 'landlord' ? 'Ijarachini Baholash (0.1 / 5.0)' : 'Foydalanuvchini Baholash (0.1 / 5.0)'}
            loading={ratingBusy}
            on:submit={handleRate}
          />
        </div>
      {:else if $currentUser && Number($currentUser.id) === Number(profile.id)}
        <div class="cyber-card p-5 flex items-center gap-3 text-cyber-muted text-sm">
          <Shield class="w-5 h-5 text-cyber-cyan shrink-0" />
          Bu sizning shaxsiy profilingiz. Boshqa foydalanuvchilar sizga 0.1–5.0 oralig'ida baho berishi mumkin.
        </div>
      {/if}

      <div class="cyber-card p-5 space-y-3">
        <h3 class="font-display font-bold text-base uppercase tracking-wider text-cyber-text">
          Olingan Baholar ({ratings.length})
        </h3>
        {#if ratings.length === 0}
          <p class="text-xs text-cyber-muted">Hali baholar berilmagan.</p>
        {:else}
          <div class="space-y-2.5 max-h-80 overflow-y-auto pr-1">
            {#each ratings as r}
              <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/15 space-y-1">
                <div class="flex items-center justify-between font-mono text-xs">
                  <span class="text-cyber-cyan">
                    @{r.rater_login}
                    <span class="text-cyber-muted">[{r.target_type === 'landlord' ? 'Ijarachi' : 'Foydalanuvchi'}]</span>
                  </span>
                  <span class="text-cyber-amber font-bold">★ {Number(r.score).toFixed(1)} / 5.0</span>
                </div>
                {#if r.comment}
                  <p class="text-xs text-cyber-text/90">{r.comment}</p>
                {/if}
              </div>
            {/each}
          </div>
        {/if}
      </div>
    </div>
  {/if}
</section>

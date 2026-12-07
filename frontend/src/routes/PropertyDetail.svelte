<script>
  import { onMount } from 'svelte';
  import { ArrowLeft, MapPin, Phone, Star, BedDouble, Users, ShieldCheck, User, CarTaxiFront } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { isAuthenticated } from '../lib/stores/auth.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';
  import { formatPrice, formatScore, parseExtraData } from '../lib/utils/format.js';
  import CyberMap from '../lib/components/CyberMap.svelte';
  import RatingSlider from '../lib/components/RatingSlider.svelte';

  export let propertyId;

  let property = null;
  let ratings = [];
  let loading = true;
  let ratingBusy = false;
  let activeMediaIdx = 0;

  onMount(loadData);

  $: if (propertyId) {
    loadData();
  }

  async function loadData() {
    loading = true;
    try {
      const [propRes, ratRes] = await Promise.all([
        api.getProperty(propertyId),
        api.getPropertyRatings(propertyId),
      ]);
      property = propRes.data;
      ratings = ratRes.data || [];
      activeMediaIdx = 0;
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      loading = false;
    }
  }

  async function handleRateProperty(e) {
    ratingBusy = true;
    try {
      await api.submitRating({
        target_type: 'property',
        property_id: Number(propertyId),
        score: e.detail.score,
        comment: e.detail.comment,
      });
      pushToast(`Baho saqlandi: ${e.detail.score.toFixed(1)} / 5.0`, 'success');
      await loadData();
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      ratingBusy = false;
    }
  }

  $: extraEntries = Object.entries(parseExtraData(property?.extra_data));
</script>

<section class="max-w-6xl mx-auto px-4 py-6 space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <button type="button" on:click={() => navigate('/')} class="cyber-btn-secondary text-xs">
      <ArrowLeft class="w-4 h-4 icon-slide-left-hover" />
      Xaritaga qaytish
    </button>
    {#if property}
      <button
        type="button"
        on:click={() => navigate(`/taxi?property_id=${property.id}`)}
        class="cyber-btn-amber text-xs"
      >
        <CarTaxiFront class="w-4 h-4 icon-drive-hover" />
        Shu manzilga Taxi chaqirish
      </button>
    {/if}
  </div>

  {#if loading}
    <div class="cyber-card p-10 text-center font-mono text-cyber-cyan animate-pulse">LOADING NODE DATA...</div>
  {:else if !property}
    <div class="cyber-card p-10 text-center text-cyber-magenta font-mono">Obyekt topilmadi</div>
  {:else}
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
      <!-- Left: Media + Info -->
      <div class="lg:col-span-7 space-y-5">
        <div class="cyber-card overflow-hidden">
          {#if property.media?.length}
            {@const current = property.media[activeMediaIdx] || property.media[0]}
            <div class="h-80 md:h-96 bg-cyber-void flex items-center justify-center relative">
              {#if current.media_type === 'video'}
                <video src={current.url} controls class="w-full h-full object-contain">
                  <track kind="captions" />
                </video>
              {:else}
                <img src={current.url} alt={property.title} class="w-full h-full object-cover" />
              {/if}
            </div>
            {#if property.media.length > 1}
              <div class="p-3 flex gap-2 overflow-x-auto bg-cyber-elevated/60">
                {#each property.media as m, idx}
                  <button
                    type="button"
                    on:click={() => (activeMediaIdx = idx)}
                    class="w-20 h-14 rounded overflow-hidden border-2 shrink-0 transition {idx === activeMediaIdx
                      ? 'border-cyber-cyan shadow-neon-cyan'
                      : 'border-transparent opacity-60 hover:opacity-100'}"
                  >
                    {#if m.media_type === 'video'}
                      <div class="w-full h-full bg-cyber-void flex items-center justify-center font-mono text-[10px] text-cyber-magenta">VIDEO</div>
                    {:else}
                      <img src={m.url} alt="" class="w-full h-full object-cover" />
                    {/if}
                  </button>
                {/each}
              </div>
            {/if}
          {:else}
            <div class="h-64 flex items-center justify-center bg-cyber-elevated font-mono text-xs text-cyber-muted">
              [ MEDIA FAYLLAR YUKLANMAGAN ]
            </div>
          {/if}
        </div>

        <div class="cyber-card p-5 space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <span
              class="px-2.5 py-1 rounded font-mono text-xs font-bold uppercase border {property.type === 'hotel'
                ? 'bg-cyber-cyan/15 text-cyber-cyan border-cyber-cyan/50'
                : 'bg-cyber-magenta/15 text-cyber-magenta border-cyber-magenta/50'}"
            >
              {property.type === 'hotel' ? 'Hotel' : 'Ijara xonadon'} // #{property.id}
            </span>
            <div class="flex items-center gap-1.5 font-mono text-cyber-amber">
              <Star class="w-4 h-4 fill-cyber-amber" />
              <span class="text-lg font-bold">{formatScore(property.rating_avg)}</span>
              <span class="text-xs text-cyber-muted">/ 5.0 ({property.rating_count} baho)</span>
            </div>
          </div>

          <h1 class="font-display font-bold text-2xl md:text-3xl text-cyber-text">{property.title}</h1>

          <div class="flex flex-wrap gap-4 text-sm text-cyber-muted">
            <span class="flex items-center gap-1.5">
              <MapPin class="w-4 h-4 text-cyber-cyan" />
              {property.address}
              {#if property.region_name}
                <span class="text-cyber-cyan font-mono text-xs">({property.region_name})</span>
              {/if}
            </span>
            {#if property.contact_phone}
              <span class="flex items-center gap-1.5 font-mono text-cyber-lime">
                <Phone class="w-4 h-4" />
                {property.contact_phone}
              </span>
            {/if}
          </div>

          <p class="text-sm text-cyber-text/90 leading-relaxed whitespace-pre-line">
            {property.description || 'Tavsif kiritilmagan.'}
          </p>

          <div class="grid grid-cols-3 gap-3 pt-2">
            <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/20">
              <div class="text-[11px] font-mono text-cyber-muted">NARX</div>
              <div class="font-mono font-bold text-sm text-cyber-amber mt-0.5">
                {formatPrice(property.price_amount, property.price_currency, property.price_period)}
              </div>
            </div>
            <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/20">
              <div class="text-[11px] font-mono text-cyber-muted">XONALAR</div>
              <div class="font-mono font-bold text-sm text-cyber-text mt-0.5 flex items-center gap-1.5">
                <BedDouble class="w-4 h-4 text-cyber-cyan" /> {property.rooms_count} ta
              </div>
            </div>
            <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/20">
              <div class="text-[11px] font-mono text-cyber-muted">MEHMONLAR</div>
              <div class="font-mono font-bold text-sm text-cyber-text mt-0.5 flex items-center gap-1.5">
                <Users class="w-4 h-4 text-cyber-cyan" /> {property.max_guests} kishi
              </div>
            </div>
          </div>

          {#if property.features?.length}
            <div class="pt-3 border-t border-cyber-cyan/15 space-y-2">
              <div class="font-mono text-xs text-cyber-cyan uppercase">Qulayliklar va Funksiyalar</div>
              <div class="flex flex-wrap gap-2">
                {#each property.features as feat}
                  <span class="px-3 py-1 rounded bg-cyber-elevated border border-cyber-cyan/25 font-mono text-xs text-cyber-text">
                    {feat.name}
                    {#if feat.value && feat.value !== 'true'}
                      : <span class="text-cyber-cyan">{feat.value}</span>
                    {/if}
                  </span>
                {/each}
              </div>
            </div>
          {/if}

          {#if extraEntries.length}
            <div class="pt-3 border-t border-cyber-cyan/15 space-y-2">
              <div class="font-mono text-xs text-cyber-muted uppercase">Qo'shimcha Ma'lumotlar</div>
              <div class="grid grid-cols-2 gap-2">
                {#each extraEntries as [k, v]}
                  <div class="px-3 py-1.5 rounded bg-cyber-void border border-cyber-cyan/15 font-mono text-xs">
                    <span class="text-cyber-muted">{k}:</span> <span class="text-cyber-text">{v}</span>
                  </div>
                {/each}
              </div>
            </div>
          {/if}
        </div>
      </div>

      <!-- Right: Map + Owner + Ratings -->
      <div class="lg:col-span-5 space-y-5">
        <CyberMap
          properties={[property]}
          center={[property.latitude, property.longitude]}
          zoom={15}
          heightClass="h-64"
        />

        {#if property.owner}
          <div class="cyber-card p-4 flex items-center justify-between gap-3">
            <div>
              <div class="font-mono text-[11px] text-cyber-muted uppercase">Ijarachi / Mas'ul</div>
              <div class="font-display font-bold text-lg text-cyber-text flex items-center gap-1.5">
                {property.owner.full_name || property.owner.login}
                {#if property.owner.verified}
                  <ShieldCheck class="w-4 h-4 text-cyber-lime" />
                {/if}
              </div>
              <div class="font-mono text-xs text-cyber-cyan">
                @{property.owner.login} · ID #{property.owner.id} · ★ {formatScore(property.owner.rating_avg)}
              </div>
            </div>
            {#if $isAuthenticated}
              <button
                type="button"
                on:click={() => navigate(`/users/${property.owner.id}`)}
                class="cyber-btn-secondary text-xs"
              >
                <User class="w-4 h-4" />
                Profil & Baho
              </button>
            {/if}
          </div>
        {/if}

        {#if $isAuthenticated}
          <RatingSlider
            title="Obyektni Baholash (0.1 / 5.0)"
            loading={ratingBusy}
            on:submit={handleRateProperty}
          />
        {:else}
          <div class="cyber-card p-4 text-center space-y-2">
            <p class="text-xs text-cyber-muted">Obyekt yoki ijarachini baholash uchun tizimga kiring.</p>
            <button type="button" on:click={() => navigate('/auth/login')} class="cyber-btn-primary text-xs">
              Kirish
            </button>
          </div>
        {/if}

        <div class="cyber-card p-4 space-y-3">
          <h3 class="font-display font-bold text-sm uppercase tracking-wider text-cyber-text">
            Bildirilgan Baholar ({ratings.length})
          </h3>
          {#if ratings.length === 0}
            <p class="text-xs text-cyber-muted">Hali baholar yo'q.</p>
          {:else}
            <div class="space-y-2.5 max-h-72 overflow-y-auto pr-1">
              {#each ratings as r}
                <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/15 space-y-1">
                  <div class="flex items-center justify-between font-mono text-xs">
                    <span class="text-cyber-cyan">@{r.rater_login || `user_${r.rater_id}`}</span>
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
    </div>
  {/if}
</section>

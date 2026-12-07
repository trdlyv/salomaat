<script>
  import { onMount } from 'svelte';
  import { Crosshair, Search, SlidersHorizontal, Building2, Home, Layers, CarTaxiFront, Bot } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';
  import CyberMap from '../lib/components/CyberMap.svelte';
  import PropertyCard from '../lib/components/PropertyCard.svelte';

  let regions = [];
  let features = [];
  let properties = [];
  let loading = true;

  let searchQ = '';
  let selectedType = ''; // '' | 'hotel' | 'apartment'
  let selectedRegionId = '';
  let maxPrice = '';
  let selectedFeatureKeys = [];

  let userLocation = null;
  let radiusKm = 5;
  let mapCenter = [41.311081, 69.279737];
  let mapZoom = 12;

  onMount(async () => {
    await Promise.all([loadMeta(), loadProperties()]);
  });

  async function loadMeta() {
    try {
      const [regRes, featRes] = await Promise.all([api.listRegions(), api.listFeatures()]);
      regions = regRes.data || [];
      features = featRes.data || [];
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function loadProperties() {
    loading = true;
    try {
      const params = {
        q: searchQ,
        type: selectedType,
        region_id: selectedRegionId,
        max_price: maxPrice,
        features: selectedFeatureKeys.join(','),
      };
      if (userLocation) {
        params.lat = userLocation.lat;
        params.lng = userLocation.lng;
        params.radius_km = radiusKm;
      }
      const res = await api.listProperties(params);
      properties = res.data || [];
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      loading = false;
    }
  }

  function locateMe() {
    if (!navigator.geolocation) {
      pushToast('Brauzeringiz geolokatsiyani qo\'llab-quvvatlamaydi', 'error');
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        userLocation = {
          lat: Number(pos.coords.latitude.toFixed(6)),
          lng: Number(pos.coords.longitude.toFixed(6)),
        };
        mapCenter = [userLocation.lat, userLocation.lng];
        mapZoom = 13;
        selectedRegionId = '';
        pushToast('Joylashuvingiz aniqlandi! Yaqin obyektlar saralandi.', 'success');
        loadProperties();
      },
      () => {
        pushToast('Joylashuvga ruxsat berilmadi', 'error');
      }
    );
  }

  function clearGeo() {
    userLocation = null;
    loadProperties();
  }

  function selectRegion(reg) {
    if (String(selectedRegionId) === String(reg.id)) {
      selectedRegionId = '';
    } else {
      selectedRegionId = String(reg.id);
      userLocation = null;
      mapCenter = [reg.center_lat, reg.center_lng];
      mapZoom = 13;
    }
    loadProperties();
  }

  function toggleFeature(key) {
    if (selectedFeatureKeys.includes(key)) {
      selectedFeatureKeys = selectedFeatureKeys.filter((k) => k !== key);
    } else {
      selectedFeatureKeys = [...selectedFeatureKeys, key];
    }
    loadProperties();
  }
</script>

<section class="max-w-7xl mx-auto px-4 py-6 space-y-5">
  <!-- Hero / Search Command Bar -->
  <div class="cyber-card p-4 space-y-4">
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
      <div>
        <h1 class="font-display font-bold text-2xl md:text-3xl tracking-wide text-cyber-text">
          YAQIN ATROFDAGI <span class="text-cyber-cyan">IJARA XONADON</span> VA <span class="text-cyber-magenta">HOTELLAR</span>
        </h1>
        <p class="text-xs text-cyber-muted mt-0.5">
          Turistlar va shaharga yangi kelganlar uchun interaktiv Cyber xarita va tezkor qidiruv
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button type="button" on:click={locateMe} class="cyber-btn-primary text-xs">
          <Crosshair class="w-4 h-4 icon-spin-hover" />
          Mening joylashuvim
        </button>
        <button type="button" on:click={() => navigate('/taxi')} class="cyber-btn-amber text-xs">
          <CarTaxiFront class="w-4 h-4 icon-drive-hover" />
          Taxi Chaqirish
        </button>
        <button type="button" on:click={() => navigate('/ai')} class="cyber-btn-magenta text-xs">
          <Bot class="w-4 h-4 icon-brain-hover" />
          AI Maslahat
        </button>
        {#if userLocation}
          <select
            bind:value={radiusKm}
            on:change={loadProperties}
            class="cyber-input w-28 py-2 text-xs font-mono"
          >
            <option value={1}>1 km</option>
            <option value={3}>3 km</option>
            <option value={5}>5 km</option>
            <option value={10}>10 km</option>
            <option value={25}>25 km</option>
          </select>
          <button type="button" on:click={clearGeo} class="cyber-btn-secondary text-xs">
            GPS tozalash
          </button>
        {/if}
      </div>
    </div>

    <!-- Filters Row -->
    <form on:submit|preventDefault={loadProperties} class="grid grid-cols-1 md:grid-cols-12 gap-2.5">
      <div class="md:col-span-5 relative">
        <Search class="w-4 h-4 text-cyber-cyan absolute left-3 top-2.5" />
        <input
          type="text"
          bind:value={searchQ}
          placeholder="Nom, manzil yoki tavsif bo'yicha qidirish..."
          class="cyber-input pl-9"
        />
      </div>

      <div class="md:col-span-3 flex gap-1.5">
        <button
          type="button"
          on:click={() => { selectedType = ''; loadProperties(); }}
          class="cyber-chip flex-1 py-2 px-2 rounded-md font-mono text-xs border transition {selectedType === ''
            ? 'bg-cyber-cyan/20 text-cyber-cyan border-cyber-cyan'
            : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
        >
          Hammasi
        </button>
        <button
          type="button"
          on:click={() => { selectedType = 'apartment'; loadProperties(); }}
          class="cyber-chip flex-1 py-2 px-2 rounded-md font-mono text-xs border flex items-center justify-center gap-1 transition {selectedType === 'apartment'
            ? 'bg-cyber-magenta/20 text-cyber-magenta border-cyber-magenta'
            : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
        >
          <Home class="w-3.5 h-3.5 icon-pop-hover" /> Ijara
        </button>
        <button
          type="button"
          on:click={() => { selectedType = 'hotel'; loadProperties(); }}
          class="cyber-chip flex-1 py-2 px-2 rounded-md font-mono text-xs border flex items-center justify-center gap-1 transition {selectedType === 'hotel'
            ? 'bg-cyber-cyan/20 text-cyber-cyan border-cyber-cyan'
            : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
        >
          <Building2 class="w-3.5 h-3.5 icon-pop-hover" /> Hotel
        </button>
      </div>

      <div class="md:col-span-2">
        <input
          type="number"
          bind:value={maxPrice}
          placeholder="Maks. narx"
          class="cyber-input font-mono"
        />
      </div>

      <div class="md:col-span-2">
        <button type="submit" class="cyber-btn-secondary w-full h-full">
          <SlidersHorizontal class="w-4 h-4 icon-wiggle-hover" />
          Qidirish
        </button>
      </div>
    </form>

    <!-- Region Chips -->
    {#if regions.length}
      <div class="flex flex-wrap items-center gap-2 pt-1">
        <span class="font-mono text-[11px] text-cyber-muted flex items-center gap-1">
          <Layers class="w-3.5 h-3.5 text-cyber-cyan" /> Hududlar:
        </span>
        {#each regions as reg}
          <button
            type="button"
            on:click={() => selectRegion(reg)}
            class="cyber-chip px-2.5 py-1 rounded-full font-mono text-xs border transition {String(selectedRegionId) === String(reg.id)
              ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
              : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25 hover:border-cyber-cyan'}"
          >
            {reg.name}
          </button>
        {/each}
      </div>
    {/if}

    <!-- Dynamic Features Chips -->
    {#if features.length}
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="font-mono text-[11px] text-cyber-muted mr-1">Qulayliklar:</span>
        {#each features as feat}
          <button
            type="button"
            on:click={() => toggleFeature(feat.key)}
            class="cyber-chip px-2 py-0.5 rounded font-mono text-[11px] border transition {selectedFeatureKeys.includes(feat.key)
              ? 'bg-cyber-lime/20 text-cyber-lime border-cyber-lime'
              : 'bg-cyber-void text-cyber-muted border-cyber-cyan/15 hover:text-cyber-text'}"
          >
            {feat.name}
          </button>
        {/each}
      </div>
    {/if}
  </div>

  <!-- Split View: Map + Results -->
  <div class="grid grid-cols-1 lg:grid-cols-12 gap-5 items-start">
    <div class="lg:col-span-7 lg:sticky lg:top-20">
      <CyberMap
        {properties}
        {regions}
        center={mapCenter}
        zoom={mapZoom}
        {userLocation}
        {radiusKm}
        heightClass="h-[460px] lg:h-[620px]"
        on:selectProperty={(e) => navigate(`/property/${e.detail.id}`)}
      />
    </div>

    <div class="lg:col-span-5 space-y-4">
      <div class="flex items-center justify-between font-mono text-xs text-cyber-muted px-1">
        <span>TOPILGAN OBYEKTLAR: <strong class="text-cyber-cyan">{properties.length}</strong></span>
        {#if userLocation}
          <span class="text-cyber-lime">Masofa bo'yicha saralangan</span>
        {/if}
      </div>

      {#if loading}
        <div class="cyber-card p-8 text-center font-mono text-sm text-cyber-cyan animate-pulse">
          SCANNING MATRIX...
        </div>
      {:else if properties.length === 0}
        <div class="cyber-card p-8 text-center space-y-2">
          <div class="font-display font-bold text-lg text-cyber-text">Obyektlar topilmadi</div>
          <p class="text-xs text-cyber-muted">
            Qidiruv filtrlarini yoki radiusni kengaytirib ko'ring.
          </p>
        </div>
      {:else}
        <div class="grid grid-cols-1 gap-4">
          {#each properties as prop (prop.id)}
            <PropertyCard property={prop} />
          {/each}
        </div>
      {/if}
    </div>
  </div>
</section>

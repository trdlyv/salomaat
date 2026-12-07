<script>
  import { onMount } from 'svelte';
  import {
    CarTaxiFront,
    Navigation,
    MapPin,
    Sparkles,
    Crosshair,
    Clock,
    CheckCircle2,
    ArrowLeft,
    Phone,
    ShieldCheck,
    Zap,
  } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { currentUser, isAuthenticated } from '../lib/stores/auth.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';
  import CyberMap from '../lib/components/CyberMap.svelte';

  let properties = [];
  let regions = [];
  let myRides = [];
  let activeRide = null;
  let searchingAnim = false;
  let booking = false;

  let pickTarget = 'dropoff'; // 'pickup' | 'dropoff'
  let mapCenter = [41.311081, 69.279737];
  let mapZoom = 12;

  let form = {
    passenger_name: '',
    passenger_phone: '',
    pickup_address: 'Joriy joylashuvim',
    pickup_lat: 41.311081,
    pickup_lng: 69.279737,
    dropoff_address: '',
    dropoff_lat: 41.326,
    dropoff_lng: 69.288,
    property_id: null,
    tariff: 'comfort',
    notes: '',
  };

  const tariffs = [
    { id: 'start', name: 'Start', base: 5000, perKm: 2200, desc: 'Tezkor va arzon' },
    { id: 'comfort', name: 'Comfort', base: 8000, perKm: 3000, desc: 'Konditsioner + keng salon' },
    { id: 'cyber_vip', name: 'Cyber VIP', base: 15000, perKm: 4800, desc: 'Elektro / Business klass' },
    { id: 'van', name: 'Turist Van', base: 18000, perKm: 5200, desc: '6 kishilik + bagaj' },
  ];

  $: if ($currentUser) {
    if (!form.passenger_name) form.passenger_name = $currentUser.full_name || $currentUser.login || '';
    if (!form.passenger_phone && $currentUser.phone) form.passenger_phone = $currentUser.phone;
  }

  $: estDistance = computeDistanceKm(form.pickup_lat, form.pickup_lng, form.dropoff_lat, form.dropoff_lng);
  $: selectedTariff = tariffs.find((t) => t.id === form.tariff) || tariffs[1];
  $: estFare = Math.round((selectedTariff.base + estDistance * selectedTariff.perKm) / 500) * 500;

  function computeDistanceKm(lat1, lng1, lat2, lng2) {
    const R = 6371;
    const dLat = ((lat2 - lat1) * Math.PI) / 180;
    const dLng = ((lng2 - lng1) * Math.PI) / 180;
    const a =
      Math.sin(dLat / 2) ** 2 +
      Math.cos((lat1 * Math.PI) / 180) * Math.cos((lat2 * Math.PI) / 180) * Math.sin(dLng / 2) ** 2;
    const d = R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
    return Math.max(1.5, Math.round(d * 10) / 10);
  }

  onMount(async () => {
    try {
      const [regRes, propRes] = await Promise.all([api.listRegions(), api.listProperties({ limit: 50 })]);
      regions = regRes.data || [];
      properties = propRes.data || [];

      if (typeof window !== 'undefined') {
        const qs = new URLSearchParams(window.location.search);
        const propId = qs.get('property_id');
        if (propId) {
          const found = properties.find((p) => String(p.id) === String(propId));
          if (found) selectPropertyDestination(found);
        }
      }
    } catch {
      // ignore
    }

    if ($isAuthenticated) {
      await loadMyRides();
    }
  });

  async function loadMyRides() {
    try {
      const res = await api.listMyTaxiRides();
      myRides = res.data || [];
    } catch {
      myRides = [];
    }
  }

  function locatePickup() {
    if (!navigator.geolocation) {
      pushToast('Geolokatsiya mavjud emas', 'error');
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        form.pickup_lat = Number(pos.coords.latitude.toFixed(6));
        form.pickup_lng = Number(pos.coords.longitude.toFixed(6));
        form.pickup_address = `GPS (${form.pickup_lat}, ${form.pickup_lng})`;
        mapCenter = [form.pickup_lat, form.pickup_lng];
        mapZoom = 14;
        pushToast('Ketish nuqtasi GPS orqali belgilandi', 'success');
      },
      () => pushToast('GPS ruxsati berilmadi', 'error')
    );
  }

  function selectPropertyDestination(prop) {
    form.property_id = prop.id;
    form.dropoff_address = `${prop.title} (${prop.address})`;
    form.dropoff_lat = prop.latitude;
    form.dropoff_lng = prop.longitude;
    form.pickup_lat = Number((prop.latitude - 0.018).toFixed(6));
    form.pickup_lng = Number((prop.longitude - 0.015).toFixed(6));
    mapCenter = [prop.latitude, prop.longitude];
    mapZoom = 13;
  }

  function handleMapPick(e) {
    const { lat, lng } = e.detail;
    if (pickTarget === 'pickup') {
      form.pickup_lat = lat;
      form.pickup_lng = lng;
      form.pickup_address = `Xarita nuqtasi (${lat}, ${lng})`;
      pushToast('Ketish manzili xaritadan tanlandi', 'info');
    } else {
      form.dropoff_lat = lat;
      form.dropoff_lng = lng;
      form.dropoff_address = `Xarita nuqtasi (${lat}, ${lng})`;
      form.property_id = null;
      pushToast('Borish manzili xaritadan tanlandi', 'info');
    }
  }

  async function handleBookTaxi() {
    booking = true;
    searchingAnim = true;
    try {
      const [res] = await Promise.all([
        api.createTaxiRide({
          ...form,
          pickup_lat: Number(form.pickup_lat),
          pickup_lng: Number(form.pickup_lng),
          dropoff_lat: Number(form.dropoff_lat),
          dropoff_lng: Number(form.dropoff_lng),
        }),
        new Promise((r) => setTimeout(r, 1100)),
      ]);
      activeRide = res.data;
      pushToast(`Taxi topildi! ${activeRide.driver_name} (${activeRide.eta_minutes} daqiqa)`, 'success');
      if ($isAuthenticated) {
        await loadMyRides();
      }
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      searchingAnim = false;
      booking = false;
    }
  }
</script>

<section class="max-w-7xl mx-auto px-4 py-6 space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <button type="button" on:click={() => navigate('/')} class="cyber-btn-secondary text-xs">
      <ArrowLeft class="w-4 h-4 icon-slide-left-hover" />
      Xaritaga qaytish
    </button>
    <span class="font-mono text-xs text-cyber-amber px-3 py-1 rounded-full bg-cyber-amber/10 border border-cyber-amber/35 flex items-center gap-1.5">
      <Zap class="w-3.5 h-3.5 animate-pulse" /> CYBER TAXI // 24/7 TRANSFER
    </span>
  </div>

  <!-- Animated Cyber Taxi Highway Banner -->
  <div class="cyber-card p-5 overflow-hidden relative border-cyber-amber/40">
    <div class="flex flex-col md:flex-row md:items-center justify-between gap-4 relative z-10">
      <div class="space-y-1">
        <div class="font-mono text-xs text-cyber-amber uppercase tracking-widest flex items-center gap-1.5">
          <Sparkles class="w-3.5 h-3.5" /> Toshkent · Samarqand · Namangan · Farg'ona
        </div>
        <h1 class="font-display font-bold text-2xl md:text-3xl text-cyber-text">
          CYBERSTAY <span class="text-cyber-amber">TAXI</span> XIZMATI
        </h1>
        <p class="text-xs text-cyber-muted">
          Ijara xonadon yoki hotelga tez, xavfsiz va shaffof narxda yetib boring
        </p>
      </div>

      <!-- Moving Cyber Car Animation Stage -->
      <div class="relative w-full md:w-96 h-20 rounded-lg bg-cyber-void/90 border border-cyber-amber/30 overflow-hidden flex items-center px-4">
        <div class="absolute inset-x-0 bottom-3 h-1 taxi-road-track opacity-80"></div>
        <div class="absolute right-3 top-2 font-mono text-[10px] text-cyber-lime flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-cyber-lime animate-ping"></span>
          ONLINE // {estDistance} km
        </div>
        <div class="taxi-car-cruising flex items-center gap-2 relative z-10">
          <div class="w-12 h-12 rounded-full bg-cyber-amber/15 border border-cyber-amber/60 flex items-center justify-center shadow-lg">
            <CarTaxiFront class="w-7 h-7 text-cyber-amber" />
          </div>
          <div class="h-0.5 w-16 bg-gradient-to-r from-cyber-amber via-cyber-cyan to-transparent opacity-80"></div>
        </div>
      </div>
    </div>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <!-- Left: Booking Form -->
    <form on:submit|preventDefault={handleBookTaxi} class="lg:col-span-5 cyber-card p-5 space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="font-display font-bold text-lg text-cyber-amber uppercase">Taxi Chaqirish</h2>
        <button type="button" on:click={locatePickup} class="cyber-btn-secondary py-1 px-2.5 text-[11px]">
          <Crosshair class="w-3.5 h-3.5 icon-spin-hover" /> GPS Ketish
        </button>
      </div>

      <div class="grid grid-cols-2 gap-3">
        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-muted mb-1">Yo'lovchi ismi *</span>
          <input type="text" required bind:value={form.passenger_name} placeholder="Ismingiz" class="cyber-input" />
        </label>
        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-muted mb-1">Telefon *</span>
          <input type="text" required bind:value={form.passenger_phone} placeholder="+998 90 123 45 67" class="cyber-input font-mono" />
        </label>
      </div>

      <div class="space-y-2">
        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-lime mb-1">Qayerdan (Ketish manzili) *</span>
          <input type="text" required bind:value={form.pickup_address} placeholder="Masalan: Amir Temur maydoni" class="cyber-input" />
        </label>

        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-cyan mb-1">Qayerga (Xonadon / Hotel / Manzil) *</span>
          <input type="text" required bind:value={form.dropoff_address} placeholder="Manzil yoki pastdan obyekt tanlang" class="cyber-input" />
        </label>
      </div>

      {#if properties.length}
        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-muted mb-1">Yoki tayyor obyektga borish:</span>
          <select
            class="cyber-input text-xs"
            on:change={(e) => {
              const p = properties.find((x) => String(x.id) === e.target.value);
              if (p) selectPropertyDestination(p);
            }}
          >
            <option value="">-- Xonadon yoki hotel tanlang --</option>
            {#each properties as p}
              <option value={p.id} selected={String(form.property_id) === String(p.id)}>
                {p.title} ({p.region_name || p.address})
              </option>
            {/each}
          </select>
        </label>
      {/if}

      <!-- Tariff Selection -->
      <div class="space-y-1.5">
        <span class="block font-mono text-[11px] text-cyber-muted uppercase">Tarifni tanlang</span>
        <div class="grid grid-cols-2 gap-2">
          {#each tariffs as t}
            <button
              type="button"
              on:click={() => (form.tariff = t.id)}
              class="cyber-chip p-2.5 rounded-md border text-left transition {form.tariff === t.id
                ? 'bg-cyber-amber/20 border-cyber-amber text-cyber-text shadow-md'
                : 'bg-cyber-elevated border-cyber-cyan/20 text-cyber-muted hover:border-cyber-amber/50'}"
            >
              <div class="flex items-center justify-between">
                <span class="font-display font-bold text-sm text-cyber-text">{t.name}</span>
                <CarTaxiFront class="w-4 h-4 text-cyber-amber icon-drive-hover" />
              </div>
              <div class="font-mono text-[10px] text-cyber-amber mt-0.5">{t.base.toLocaleString()} so'mdan</div>
              <div class="text-[10px] opacity-80">{t.desc}</div>
            </button>
          {/each}
        </div>
      </div>

      <!-- Fare Estimate Box -->
      <div class="p-3.5 rounded-lg bg-cyber-void/80 border border-cyber-amber/35 flex items-center justify-between">
        <div>
          <div class="font-mono text-[10px] text-cyber-muted uppercase">Taxminiy masofa va narx</div>
          <div class="font-mono text-xs text-cyber-cyan flex items-center gap-1 mt-0.5">
            <Navigation class="w-3.5 h-3.5" /> {estDistance} km · {selectedTariff.name}
          </div>
        </div>
        <div class="font-mono font-bold text-xl text-cyber-amber">
          {estFare.toLocaleString()} <span class="text-xs">UZS</span>
        </div>
      </div>

      <label class="block">
        <span class="block font-mono text-[11px] text-cyber-muted mb-1">Haydovchiga izoh</span>
        <input type="text" bind:value={form.notes} placeholder="Masalan: 2 ta chamadon bor..." class="cyber-input text-xs" />
      </label>

      <button type="submit" disabled={booking} class="cyber-btn-amber w-full py-2.5">
        <CarTaxiFront class="w-4 h-4 icon-drive-hover" />
        {booking ? 'Eng yaqin haydovchi qidirilmoqda...' : 'Taxi Chaqirish'}
      </button>

      <!-- Radar Searching Animation -->
      {#if searchingAnim}
        <div class="p-4 rounded-lg bg-cyber-elevated border border-cyber-cyan/40 flex items-center gap-4">
          <div class="relative w-12 h-12 rounded-full border-2 border-cyber-cyan/50 flex items-center justify-center shrink-0 overflow-hidden">
            <div class="absolute inset-0 bg-gradient-to-tr from-cyber-cyan/40 to-transparent taxi-radar-sweep"></div>
            <CarTaxiFront class="w-5 h-5 text-cyber-cyan relative z-10" />
          </div>
          <div>
            <div class="font-mono text-xs text-cyber-cyan font-bold animate-pulse">RADAR: HAYDOVCHI QIDIRILMOQDA...</div>
            <div class="text-[11px] text-cyber-muted">Sizning hududingizdagi bo'sh mashinalar tekshirilmoqda</div>
          </div>
        </div>
      {/if}

      <!-- Active Assigned Driver Card -->
      {#if activeRide && !searchingAnim}
        <div class="p-4 rounded-lg bg-cyber-elevated border border-cyber-lime/50 space-y-2.5">
          <div class="flex items-center justify-between">
            <span class="font-mono text-xs text-cyber-lime font-bold flex items-center gap-1.5">
              <CheckCircle2 class="w-4 h-4" /> MASHINA YO'LDA (#{activeRide.id})
            </span>
            <span class="px-2 py-0.5 rounded bg-cyber-amber/20 text-cyber-amber font-mono text-xs font-bold flex items-center gap-1">
              <Clock class="w-3 h-3" /> {activeRide.eta_minutes} daq.
            </span>
          </div>
          <div class="text-sm font-bold text-cyber-text">{activeRide.car_model}</div>
          <div class="flex flex-wrap items-center justify-between gap-2 font-mono text-xs">
            <span class="text-cyber-cyan flex items-center gap-1">
              <ShieldCheck class="w-3.5 h-3.5 text-cyber-lime" /> Haydovchi: {activeRide.driver_name}
            </span>
            <span class="px-2 py-0.5 rounded bg-cyber-void border border-cyber-cyan/40 text-cyber-text font-bold">
              {activeRide.car_plate}
            </span>
          </div>
          <div class="text-xs text-cyber-muted border-t border-cyber-cyan/15 pt-2 flex justify-between">
            <span>Narx: <strong class="text-cyber-amber">{Number(activeRide.estimated_price).toLocaleString()} UZS</strong></span>
            <span>Masofa: {activeRide.distance_km} km</span>
          </div>
        </div>
      {/if}
    </form>

    <!-- Right: Interactive Leaflet Pick Map + Ride History -->
    <div class="lg:col-span-7 space-y-5">
      <div class="cyber-card p-3 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2 px-1">
          <div class="font-mono text-xs text-cyber-text flex items-center gap-1.5">
            <MapPin class="w-4 h-4 text-cyber-amber" />
            Xaritadan nuqta tanlash rejimi:
          </div>
          <div class="flex gap-2">
            <button
              type="button"
              on:click={() => (pickTarget = 'pickup')}
              class="cyber-chip px-2.5 py-1 rounded font-mono text-xs border {pickTarget === 'pickup'
                ? 'bg-cyber-lime/20 text-cyber-lime border-cyber-lime'
                : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
            >
              Ketish nuqtasi
            </button>
            <button
              type="button"
              on:click={() => (pickTarget = 'dropoff')}
              class="cyber-chip px-2.5 py-1 rounded font-mono text-xs border {pickTarget === 'dropoff'
                ? 'bg-cyber-amber/20 text-cyber-amber border-cyber-amber'
                : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
            >
              Borish nuqtasi
            </button>
          </div>
        </div>

        <CyberMap
          {properties}
          {regions}
          center={mapCenter}
          zoom={mapZoom}
          userLocation={{ lat: form.pickup_lat, lng: form.pickup_lng }}
          radiusKm={0}
          pickMode={true}
          pickedCoord={{ lat: form.dropoff_lat, lng: form.dropoff_lng }}
          heightClass="h-[420px]"
          on:pick={handleMapPick}
          on:selectProperty={(e) => selectPropertyDestination(e.detail)}
        />
      </div>

      {#if $isAuthenticated}
        <div class="cyber-card p-5 space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="font-display font-bold text-base uppercase tracking-wider text-cyber-text">
              Mening Taxi Buyurtmalarim ({myRides.length})
            </h3>
            <button type="button" on:click={loadMyRides} class="cyber-btn-secondary py-1 px-2.5 text-[11px]">
              Yangilash
            </button>
          </div>
          {#if myRides.length === 0}
            <p class="text-xs text-cyber-muted">Hali taxi buyurtma qilinmagan.</p>
          {:else}
            <div class="space-y-2.5 max-h-64 overflow-y-auto pr-1">
              {#each myRides as r}
                <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/20 flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <div class="font-bold text-xs text-cyber-text">#{r.id} · {r.pickup_address} → {r.dropoff_address}</div>
                    <div class="font-mono text-[11px] text-cyber-muted mt-0.5">
                      {r.car_model} ({r.car_plate}) · {r.distance_km} km
                    </div>
                  </div>
                  <div class="text-right">
                    <div class="font-mono text-xs font-bold text-cyber-amber">{Number(r.estimated_price).toLocaleString()} UZS</div>
                    <span class="font-mono text-[10px] uppercase text-cyber-lime">{r.status}</span>
                  </div>
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
</section>

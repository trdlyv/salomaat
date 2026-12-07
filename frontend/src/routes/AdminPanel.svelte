<script>
  import { onMount } from 'svelte';
  import { Shield, Map, Building2, Users, Cpu, Plus, Trash2, Upload, Lock, Unlock, Award, Headset, Send, CarTaxiFront } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { isAdmin } from '../lib/stores/auth.js';
  import { pushToast } from '../lib/stores/toast.js';
  import { formatPrice, formatScore } from '../lib/utils/format.js';
  import CyberMap from '../lib/components/CyberMap.svelte';

  let activeTab = 'properties'; // 'properties' | 'regions' | 'users' | 'features' | 'support' | 'taxi'

  let regions = [];
  let features = [];
  let properties = [];
  let users = [];
  let supportMessages = [];
  let supportReplyDrafts = {};
  let taxiRides = [];

  // Region form
  let regForm = {
    name: '',
    slug: '',
    description: '',
    center_lat: 41.311081,
    center_lng: 69.279737,
    radius_km: 5,
  };

  // Property form
  let propForm = {
    type: 'apartment',
    title: '',
    description: '',
    address: '',
    region_id: '',
    owner_id: '',
    latitude: 41.311081,
    longitude: 69.279737,
    price_amount: 300000,
    price_currency: 'UZS',
    price_period: 'night',
    rooms_count: 2,
    max_guests: 4,
    contact_phone: '+99890',
    extra_data: '{"check_in":"14:00"}',
    selectedFeatures: [],
  };
  let mediaFiles = [];
  let selectedPropForMedia = null;
  let busy = false;

  // Users management
  let userSearchQuery = '';
  let inspectedUser = null;
  let newPrivKey = 'can_list_property';
  let newPrivNote = '';
  let blockReason = '';
  let userExtraData = '{}';

  // Feature form
  let featForm = {
    key: '',
    name: '',
    category: 'amenity',
    value_type: 'boolean',
  };

  onMount(loadAll);

  async function loadAll() {
    try {
      const [regRes, featRes, propRes, userRes, supRes, taxiRes] = await Promise.all([
        api.listRegions(true),
        api.adminListFeatures(),
        api.listProperties({ include_unpublished: 'true', limit: 100 }),
        api.adminListUsers(),
        api.adminListSupportMessages(),
        api.adminListTaxiRides(),
      ]);
      regions = regRes.data || [];
      features = featRes.data || [];
      properties = propRes.data || [];
      users = userRes.data || [];
      supportMessages = supRes.data || [];
      taxiRides = taxiRes.data || [];
      for (const m of supportMessages) {
        if (supportReplyDrafts[m.id] === undefined) {
          supportReplyDrafts[m.id] = m.admin_reply || '';
        }
      }
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  // --- Regions ---
  async function handleCreateRegion() {
    busy = true;
    try {
      await api.createRegion({
        ...regForm,
        center_lat: Number(regForm.center_lat),
        center_lng: Number(regForm.center_lng),
        radius_km: Number(regForm.radius_km),
      });
      pushToast('Hudud qo\'shildi', 'success');
      regForm.name = '';
      regForm.slug = '';
      regForm.description = '';
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      busy = false;
    }
  }

  async function handleDeleteRegion(id) {
    try {
      await api.deleteRegion(id);
      pushToast('Hudud o\'chirildi', 'info');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  // --- Properties ---
  function togglePropFeature(f) {
    if (propForm.selectedFeatures.includes(f.id)) {
      propForm.selectedFeatures = propForm.selectedFeatures.filter((id) => id !== f.id);
    } else {
      propForm.selectedFeatures = [...propForm.selectedFeatures, f.id];
    }
  }

  async function handleCreateProperty() {
    busy = true;
    try {
      const payload = {
        type: propForm.type,
        title: propForm.title,
        description: propForm.description,
        address: propForm.address,
        region_id: propForm.region_id ? Number(propForm.region_id) : null,
        owner_id: propForm.owner_id ? Number(propForm.owner_id) : null,
        latitude: Number(propForm.latitude),
        longitude: Number(propForm.longitude),
        price_amount: Number(propForm.price_amount),
        price_currency: propForm.price_currency,
        price_period: propForm.price_period,
        rooms_count: Number(propForm.rooms_count),
        max_guests: Number(propForm.max_guests),
        contact_phone: propForm.contact_phone,
        extra_data: propForm.extra_data || '{}',
        features: propForm.selectedFeatures.map((fid) => ({ feature_id: fid, value: 'true' })),
      };
      const res = await api.createProperty(payload);
      const created = res.data;

      if (mediaFiles?.length && created?.id) {
        await api.uploadPropertyMedia(created.id, mediaFiles);
      }

      pushToast('Yangi obyekt saqlandi!', 'success');
      propForm.title = '';
      propForm.description = '';
      propForm.address = '';
      mediaFiles = [];
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      busy = false;
    }
  }

  async function handleUploadMoreMedia(propId, event) {
    const files = event.target.files;
    if (!files?.length) return;
    busy = true;
    try {
      await api.uploadPropertyMedia(propId, files);
      pushToast('Media fayllar yuklandi', 'success');
      await loadAll();
      selectedPropForMedia = properties.find((p) => p.id === propId) || null;
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      busy = false;
      event.target.value = '';
    }
  }

  async function handleDeleteMedia(propId, mediaId) {
    try {
      await api.deletePropertyMedia(propId, mediaId);
      pushToast('Media o\'chirildi', 'info');
      await loadAll();
      selectedPropForMedia = properties.find((p) => p.id === propId) || null;
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleDeleteProperty(id) {
    try {
      await api.deleteProperty(id);
      pushToast('Obyekt o\'chirildi', 'info');
      if (selectedPropForMedia?.id === id) selectedPropForMedia = null;
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  // --- Users ---
  async function handleFindUser() {
    if (!userSearchQuery.trim()) {
      const res = await api.adminListUsers();
      users = res.data || [];
      return;
    }
    try {
      const res = await api.adminFindUser(userSearchQuery.trim());
      selectUserForInspect(res.data);
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  function selectUserForInspect(u) {
    inspectedUser = u;
    blockReason = u.block_reason || '';
    userExtraData = u.extra_data || '{}';
  }

  async function handleGrantPrivilege() {
    if (!inspectedUser || !newPrivKey.trim()) return;
    try {
      const res = await api.adminGrantPrivilege(inspectedUser.id, {
        privilege_key: newPrivKey.trim(),
        note: newPrivNote,
      });
      selectUserForInspect(res.data);
      pushToast('Imtiyoz berildi', 'success');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleRevokePrivilege(key) {
    if (!inspectedUser) return;
    try {
      const res = await api.adminRevokePrivilege(inspectedUser.id, key);
      selectUserForInspect(res.data);
      pushToast('Imtiyoz olib tashlandi', 'info');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleToggleBlock(blockState) {
    if (!inspectedUser) return;
    try {
      const res = await api.adminBlockUser(inspectedUser.id, {
        is_blocked: blockState,
        block_reason: blockReason,
      });
      selectUserForInspect(res.data);
      pushToast(blockState ? 'Foydalanuvchi bloklandi' : 'Blokdan chiqarildi', 'info');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleSaveUserExtra() {
    if (!inspectedUser) return;
    try {
      const res = await api.adminUpdateUserExtraData(inspectedUser.id, userExtraData);
      selectUserForInspect(res.data);
      pushToast('Foydalanuvchi qo\'shimcha ma\'lumotlari saqlandi', 'success');
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  // --- Features ---
  async function handleCreateFeature() {
    try {
      await api.createFeature(featForm);
      pushToast('Yangi funksiya qo\'shildi', 'success');
      featForm = { key: '', name: '', category: 'amenity', value_type: 'boolean' };
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleToggleFeature(feat) {
    try {
      await api.updateFeature(feat.id, { is_active: !feat.is_active });
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleReplySupport(msg, status) {
    try {
      await api.adminReplySupportMessage(msg.id, {
        status,
        admin_reply: supportReplyDrafts[msg.id] || '',
      });
      pushToast(`Murojaat #${msg.id} yangilandi`, 'success');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }

  async function handleUpdateTaxiStatus(rideId, status) {
    try {
      await api.adminUpdateTaxiRide(rideId, status);
      pushToast(`Taxi #${rideId} holati: ${status}`, 'info');
      await loadAll();
    } catch (err) {
      pushToast(err.message, 'error');
    }
  }
</script>

<section class="max-w-7xl mx-auto px-4 py-6 space-y-6">
  {#if !$isAdmin}
    <div class="cyber-card p-10 text-center font-mono text-cyber-magenta">
      KIRISH RAD ETILDI: Faqat Adminlar uchun ruxsat etilgan.
    </div>
  {:else}
    <!-- Admin Header & Tabs -->
    <div class="cyber-card p-4 flex flex-col md:flex-row md:items-center justify-between gap-4">
      <div class="flex items-center gap-3">
        <div class="w-10 h-10 rounded-md bg-cyber-magenta/20 border border-cyber-magenta/50 flex items-center justify-center">
          <Shield class="w-5 h-5 text-cyber-magenta" />
        </div>
        <div>
          <h1 class="font-display font-bold text-2xl text-cyber-text">CYBER COMMAND CENTER</h1>
          <p class="font-mono text-xs text-cyber-muted">Hududlar, Obyektlar, Foydalanuvchilar va Dinamik Funksiyalar</p>
        </div>
      </div>

      <div class="flex flex-wrap gap-2">
        <button
          type="button"
          on:click={() => (activeTab = 'properties')}
          class="px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'properties'
            ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
            : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25'}"
        >
          <Building2 class="w-4 h-4" /> Xonadon & Hotellar
        </button>
        <button
          type="button"
          on:click={() => (activeTab = 'regions')}
          class="px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'regions'
            ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
            : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25'}"
        >
          <Map class="w-4 h-4" /> Hududlar
        </button>
        <button
          type="button"
          on:click={() => (activeTab = 'users')}
          class="px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'users'
            ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
            : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25'}"
        >
          <Users class="w-4 h-4" /> Foydalanuvchilar
        </button>
        <button
          type="button"
          on:click={() => (activeTab = 'features')}
          class="cyber-tab px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'features'
            ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
            : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25'}"
        >
          <Cpu class="w-4 h-4 icon-spin-hover" /> Funksiyalar
        </button>
        <button
          type="button"
          on:click={() => (activeTab = 'support')}
          class="cyber-tab px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'support'
            ? 'bg-cyber-cyan text-cyber-void border-cyber-cyan font-bold'
            : 'bg-cyber-elevated text-cyber-text border-cyber-cyan/25'}"
        >
          <Headset class="w-4 h-4 icon-wiggle-hover" /> Murojaatlar ({supportMessages.filter((m) => m.status === 'new').length})
        </button>
        <button
          type="button"
          on:click={() => (activeTab = 'taxi')}
          class="cyber-tab px-3 py-2 rounded font-mono text-xs border flex items-center gap-1.5 transition {activeTab === 'taxi'
            ? 'bg-cyber-amber text-cyber-void border-cyber-amber font-bold'
            : 'bg-cyber-elevated text-cyber-amber border-cyber-amber/30'}"
        >
          <CarTaxiFront class="w-4 h-4 icon-drive-hover" /> Taxi ({taxiRides.length})
        </button>
      </div>
    </div>

    <!-- TAB 1: PROPERTIES & MEDIA -->
    {#if activeTab === 'properties'}
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <form on:submit|preventDefault={handleCreateProperty} class="lg:col-span-6 cyber-card p-5 space-y-3.5">
          <h2 class="font-display font-bold text-lg text-cyber-cyan uppercase">Yangi Ijara Xonadon / Hotel Qo'shish</h2>

          <div class="grid grid-cols-2 gap-3">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Turi *</span>
              <select bind:value={propForm.type} class="cyber-input">
                <option value="apartment">Ijara xonadon</option>
                <option value="hotel">Hotel</option>
              </select>
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Hudud</span>
              <select bind:value={propForm.region_id} class="cyber-input">
                <option value="">Tanlanmagan</option>
                {#each regions as r}
                  <option value={r.id}>{r.name}</option>
                {/each}
              </select>
            </label>
          </div>

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Sarlavha *</span>
            <input type="text" required bind:value={propForm.title} placeholder="Masalan: Cyber Loft #12" class="cyber-input" />
          </label>

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Manzil *</span>
            <input type="text" required bind:value={propForm.address} placeholder="Ko'cha va uy raqami" class="cyber-input" />
          </label>

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Tavsif</span>
            <textarea rows="2" bind:value={propForm.description} class="cyber-input"></textarea>
          </label>

          <div class="grid grid-cols-3 gap-2">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Narx</span>
              <input type="number" bind:value={propForm.price_amount} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Valyuta</span>
              <select bind:value={propForm.price_currency} class="cyber-input font-mono">
                <option value="UZS">UZS</option>
                <option value="USD">USD</option>
              </select>
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Davr</span>
              <select bind:value={propForm.price_period} class="cyber-input font-mono">
                <option value="night">Kecha</option>
                <option value="day">Kun</option>
                <option value="month">Oy</option>
              </select>
            </label>
          </div>

          <div class="grid grid-cols-3 gap-2">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Xonalar</span>
              <input type="number" min="1" bind:value={propForm.rooms_count} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Mehmonlar</span>
              <input type="number" min="1" bind:value={propForm.max_guests} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Ijarachi User ID</span>
              <input type="number" bind:value={propForm.owner_id} placeholder="Ixtiyoriy" class="cyber-input font-mono" />
            </label>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Latitude</span>
              <input type="number" step="any" bind:value={propForm.latitude} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Longitude</span>
              <input type="number" step="any" bind:value={propForm.longitude} class="cyber-input font-mono" />
            </label>
          </div>

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Telefon</span>
            <input type="text" bind:value={propForm.contact_phone} class="cyber-input font-mono" />
          </label>

          {#if features.length}
            <div>
              <div class="font-mono text-[11px] text-cyber-muted mb-1.5">Funksiyalar:</div>
              <div class="flex flex-wrap gap-1.5">
                {#each features.filter((f) => f.is_active) as feat}
                  <button
                    type="button"
                    on:click={() => togglePropFeature(feat)}
                    class="px-2.5 py-1 rounded font-mono text-xs border transition {propForm.selectedFeatures.includes(feat.id)
                      ? 'bg-cyber-lime/20 text-cyber-lime border-cyber-lime'
                      : 'bg-cyber-elevated text-cyber-muted border-cyber-cyan/20'}"
                  >
                    {feat.name}
                  </button>
                {/each}
              </div>
            </div>
          {/if}

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Qo'shimcha JSON Ma'lumot (extra_data)</span>
            <input type="text" bind:value={propForm.extra_data} class="cyber-input font-mono text-xs" />
          </label>

          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Media Fayllar (Rasm/Video)</span>
            <input
              type="file"
              multiple
              accept="image/jpeg,image/png,image/webp,video/mp4,video/webm"
              on:change={(e) => (mediaFiles = Array.from(e.target.files || []))}
              class="cyber-input text-xs"
            />
          </label>

          <button type="submit" disabled={busy} class="cyber-btn-primary w-full">
            <Plus class="w-4 h-4" /> {busy ? 'Saqlanmoqda...' : 'Obyektni Qo\'shish'}
          </button>
        </form>

        <div class="lg:col-span-6 space-y-5">
          <CyberMap
            {properties}
            {regions}
            pickMode={true}
            pickedCoord={{ lat: propForm.latitude, lng: propForm.longitude }}
            center={[propForm.latitude, propForm.longitude]}
            zoom={12}
            heightClass="h-72"
            on:pick={(e) => {
              propForm.latitude = e.detail.lat;
              propForm.longitude = e.detail.lng;
            }}
          />

          <div class="cyber-card p-4 space-y-3">
            <h3 class="font-display font-bold text-base text-cyber-text">Mavjud Obyektlar ({properties.length})</h3>
            <div class="space-y-2 max-h-80 overflow-y-auto pr-1">
              {#each properties as p}
                <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/15 flex items-center justify-between gap-2">
                  <div>
                    <div class="font-bold text-sm text-cyber-text">
                      #{p.id} · {p.title}
                      <span class="font-mono text-[10px] text-cyber-cyan ml-1">[{p.type}]</span>
                    </div>
                    <div class="font-mono text-[11px] text-cyber-muted">
                      {formatPrice(p.price_amount, p.price_currency, p.price_period)} · Media: {p.media?.length || 0}
                    </div>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <button
                      type="button"
                      on:click={() => (selectedPropForMedia = p)}
                      class="cyber-btn-secondary py-1 px-2 text-[11px]"
                    >
                      <Upload class="w-3.5 h-3.5" /> Media
                    </button>
                    <button
                      type="button"
                      on:click={() => handleDeleteProperty(p.id)}
                      class="p-1.5 rounded border border-cyber-magenta/40 text-cyber-magenta hover:bg-cyber-magenta/10"
                    >
                      <Trash2 class="w-4 h-4" />
                    </button>
                  </div>
                </div>
              {/each}
            </div>
          </div>

          {#if selectedPropForMedia}
            <div class="cyber-card p-4 space-y-3 border-cyber-cyan/60">
              <div class="flex items-center justify-between">
                <h4 class="font-mono text-xs text-cyber-cyan">
                  MEDIA BOSHQARUVI: #{selectedPropForMedia.id} {selectedPropForMedia.title}
                </h4>
                <label class="cyber-btn-primary py-1 px-2.5 text-[11px] cursor-pointer">
                  <Upload class="w-3.5 h-3.5" /> Fayl Yuklash
                  <input
                    type="file"
                    multiple
                    accept="image/*,video/*"
                    class="hidden"
                    on:change={(e) => handleUploadMoreMedia(selectedPropForMedia.id, e)}
                  />
                </label>
              </div>
              <div class="grid grid-cols-3 gap-2">
                {#each selectedPropForMedia.media || [] as m}
                  <div class="relative rounded overflow-hidden border border-cyber-cyan/25 h-20 bg-cyber-void">
                    {#if m.media_type === 'video'}
                      <div class="w-full h-full flex items-center justify-center font-mono text-[10px] text-cyber-magenta">VIDEO</div>
                    {:else}
                      <img src={m.url} alt="" class="w-full h-full object-cover" />
                    {/if}
                    <button
                      type="button"
                      on:click={() => handleDeleteMedia(selectedPropForMedia.id, m.id)}
                      class="absolute top-1 right-1 p-1 rounded bg-cyber-void/80 text-cyber-magenta"
                    >
                      <Trash2 class="w-3 h-3" />
                    </button>
                  </div>
                {/each}
              </div>
            </div>
          {/if}
        </div>
      </div>

    <!-- TAB 2: REGIONS -->
    {:else if activeTab === 'regions'}
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <form on:submit|preventDefault={handleCreateRegion} class="lg:col-span-5 cyber-card p-5 space-y-3.5">
          <h2 class="font-display font-bold text-lg text-cyber-cyan uppercase">Hududni Belgilash va Qo'shish</h2>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Hudud nomi *</span>
            <input type="text" required bind:value={regForm.name} placeholder="Toshkent — Yunusobod" class="cyber-input" />
          </label>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Slug (ixtiyoriy)</span>
            <input type="text" bind:value={regForm.slug} placeholder="toshkent-yunusobod" class="cyber-input font-mono" />
          </label>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Tavsif</span>
            <textarea rows="2" bind:value={regForm.description} class="cyber-input"></textarea>
          </label>
          <div class="grid grid-cols-3 gap-2">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Lat</span>
              <input type="number" step="any" bind:value={regForm.center_lat} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Lng</span>
              <input type="number" step="any" bind:value={regForm.center_lng} class="cyber-input font-mono" />
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Radius (km)</span>
              <input type="number" step="0.5" bind:value={regForm.radius_km} class="cyber-input font-mono" />
            </label>
          </div>
          <button type="submit" disabled={busy} class="cyber-btn-primary w-full">
            <Plus class="w-4 h-4" /> Hudud Qo'shish
          </button>
        </form>

        <div class="lg:col-span-7 space-y-4">
          <CyberMap
            {regions}
            pickMode={true}
            pickedCoord={{ lat: regForm.center_lat, lng: regForm.center_lng }}
            center={[regForm.center_lat, regForm.center_lng]}
            zoom={11}
            heightClass="h-72"
            on:pick={(e) => {
              regForm.center_lat = e.detail.lat;
              regForm.center_lng = e.detail.lng;
            }}
          />

          <div class="cyber-card p-4 space-y-2">
            <h3 class="font-display font-bold text-base text-cyber-text">Belgilangan Hududlar ({regions.length})</h3>
            {#each regions as r}
              <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/15 flex items-center justify-between">
                <div>
                  <div class="font-bold text-sm text-cyber-text">{r.name}</div>
                  <div class="font-mono text-[11px] text-cyber-muted">
                    {r.center_lat.toFixed(4)}, {r.center_lng.toFixed(4)} · Radius: {r.radius_km} km
                  </div>
                </div>
                <button
                  type="button"
                  on:click={() => handleDeleteRegion(r.id)}
                  class="p-1.5 rounded border border-cyber-magenta/40 text-cyber-magenta hover:bg-cyber-magenta/10"
                >
                  <Trash2 class="w-4 h-4" />
                </button>
              </div>
            {/each}
          </div>
        </div>
      </div>

    <!-- TAB 3: USERS, PRIVILEGES & BLOCKING -->
    {:else if activeTab === 'users'}
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-6">
        <div class="lg:col-span-6 space-y-4">
          <form on:submit|preventDefault={handleFindUser} class="cyber-card p-4 flex gap-2">
            <input
              type="text"
              bind:value={userSearchQuery}
              placeholder="Foydalanuvchi ID yoki login orqali topish..."
              class="cyber-input font-mono"
            />
            <button type="submit" class="cyber-btn-primary text-xs shrink-0">Topish</button>
          </form>

          <div class="cyber-card p-4 space-y-2 max-h-[500px] overflow-y-auto">
            <h3 class="font-display font-bold text-sm uppercase text-cyber-muted">Foydalanuvchilar Ro'yxati ({users.length})</h3>
            {#each users as u}
              <button
                type="button"
                on:click={() => selectUserForInspect(u)}
                class="w-full text-left p-3 rounded bg-cyber-elevated border transition flex items-center justify-between {inspectedUser?.id === u.id
                  ? 'border-cyber-cyan shadow-neon-cyan'
                  : 'border-cyber-cyan/15 hover:border-cyber-cyan/40'}"
              >
                <div>
                  <div class="font-mono text-sm font-bold text-cyber-text flex items-center gap-2">
                    #{u.id} @{u.login}
                    {#if u.is_blocked}
                      <span class="px-1.5 py-0.5 rounded bg-cyber-magenta/20 text-cyber-magenta text-[10px]">BLOKLANGAN</span>
                    {/if}
                  </div>
                  <div class="text-xs text-cyber-muted">{u.full_name || 'Ismsiz'} · {u.role}</div>
                </div>
                <div class="font-mono text-xs text-cyber-amber">★ {formatScore(u.rating_avg)}</div>
              </button>
            {/each}
          </div>
        </div>

        <div class="lg:col-span-6">
          {#if inspectedUser}
            <div class="cyber-card p-5 space-y-5">
              <div class="flex items-start justify-between border-b border-cyber-cyan/20 pb-3">
                <div>
                  <h3 class="font-display font-bold text-xl text-cyber-text">
                    {inspectedUser.full_name || inspectedUser.login}
                  </h3>
                  <div class="font-mono text-xs text-cyber-cyan">
                    ID #{inspectedUser.id} · @{inspectedUser.login} · {inspectedUser.phone || 'Telefon yo\'q'}
                  </div>
                </div>
                <span class="font-mono text-xs px-2 py-1 rounded bg-cyber-elevated text-cyber-amber">
                  ★ {formatScore(inspectedUser.rating_avg)} ({inspectedUser.rating_count})
                </span>
              </div>

              <!-- Privileges -->
              <div class="space-y-2.5">
                <div class="font-mono text-xs text-cyber-lime uppercase flex items-center gap-1.5">
                  <Award class="w-4 h-4" /> Qo'shimcha Imtiyozlar
                </div>
                <div class="flex flex-wrap gap-1.5">
                  {#each inspectedUser.privileges || [] as priv}
                    <span class="px-2.5 py-1 rounded bg-cyber-lime/15 border border-cyber-lime/40 font-mono text-xs text-cyber-lime flex items-center gap-2">
                      {priv.privilege_key}
                      <button type="button" on:click={() => handleRevokePrivilege(priv.privilege_key)} class="text-cyber-magenta hover:underline">×</button>
                    </span>
                  {:else}
                    <span class="text-xs text-cyber-muted">Imtiyozlar biriktirilmagan</span>
                  {/each}
                </div>

                <div class="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1">
                  <select bind:value={newPrivKey} class="cyber-input font-mono text-xs">
                    <option value="can_list_property">can_list_property</option>
                    <option value="verified_host">verified_host</option>
                    <option value="vip_support">vip_support</option>
                  </select>
                  <input type="text" bind:value={newPrivNote} placeholder="Izoh..." class="cyber-input text-xs" />
                  <button type="button" on:click={handleGrantPrivilege} class="cyber-btn-secondary text-xs">
                    Imtiyoz Berish
                  </button>
                </div>
              </div>

              <!-- Extra Data -->
              <label class="block space-y-2 pt-3 border-t border-cyber-cyan/15">
                <span class="block font-mono text-xs text-cyber-cyan uppercase">Qo'shimcha Ma'lumotlar (JSON)</span>
                <div class="flex gap-2">
                  <input type="text" bind:value={userExtraData} class="cyber-input font-mono text-xs" />
                  <button type="button" on:click={handleSaveUserExtra} class="cyber-btn-secondary text-xs shrink-0">Saqlash</button>
                </div>
              </label>

              <!-- Blocking -->
              <div class="space-y-2 pt-3 border-t border-cyber-cyan/15">
                <div class="font-mono text-xs text-cyber-magenta uppercase">Bloklash Boshqaruvi</div>
                <input type="text" bind:value={blockReason} placeholder="Bloklash sababi..." class="cyber-input text-xs" />
                {#if inspectedUser.is_blocked}
                  <button type="button" on:click={() => handleToggleBlock(false)} class="cyber-btn-primary w-full text-xs">
                    <Unlock class="w-4 h-4" /> Blokdan Chiqarish
                  </button>
                {:else}
                  <button type="button" on:click={() => handleToggleBlock(true)} class="cyber-btn-magenta w-full text-xs">
                    <Lock class="w-4 h-4" /> Foydalanuvchini Bloklash
                  </button>
                {/if}
              </div>
            </div>
          {:else}
            <div class="cyber-card p-10 text-center font-mono text-xs text-cyber-muted">
              Boshqarish uchun chap ro'yxatdan foydalanuvchi tanlang yoki ID/login orqali qidiring.
            </div>
          {/if}
        </div>
      </div>

    <!-- TAB 4: DYNAMIC FEATURES -->
    {:else if activeTab === 'features'}
      <div class="grid grid-cols-1 md:grid-cols-12 gap-6">
        <form on:submit|preventDefault={handleCreateFeature} class="md:col-span-5 cyber-card p-5 space-y-3.5">
          <h2 class="font-display font-bold text-lg text-cyber-cyan uppercase">Yangi Funksiya Qo'shish</h2>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Nomi *</span>
            <input type="text" required bind:value={featForm.name} placeholder="Masalan: Sauna, Tezkor Wi-Fi" class="cyber-input" />
          </label>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Kalit (key)</span>
            <input type="text" bind:value={featForm.key} placeholder="sauna (avtomatik ham yaratiladi)" class="cyber-input font-mono" />
          </label>
          <div class="grid grid-cols-2 gap-2">
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Kategoriya</span>
              <select bind:value={featForm.category} class="cyber-input">
                <option value="amenity">Qulaylik</option>
                <option value="service">Xizmat</option>
                <option value="rule">Qoida</option>
                <option value="general">Umumiy</option>
              </select>
            </label>
            <label class="block">
              <span class="block font-mono text-[11px] text-cyber-muted mb-1">Qiymat turi</span>
              <select bind:value={featForm.value_type} class="cyber-input">
                <option value="boolean">Ha/Yo'q</option>
                <option value="text">Matn</option>
                <option value="number">Raqam</option>
              </select>
            </label>
          </div>
          <button type="submit" class="cyber-btn-primary w-full">
            <Plus class="w-4 h-4" /> Funksiya Qo'shish
          </button>
        </form>

        <div class="md:col-span-7 cyber-card p-5 space-y-3">
          <h3 class="font-display font-bold text-base text-cyber-text">Barcha Funksiyalar ({features.length})</h3>
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            {#each features as feat}
              <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/20 flex items-center justify-between">
                <div>
                  <div class="font-bold text-sm text-cyber-text">{feat.name}</div>
                  <div class="font-mono text-[11px] text-cyber-muted">{feat.key} · {feat.category}</div>
                </div>
                <button
                  type="button"
                  on:click={() => handleToggleFeature(feat)}
                  class="px-2.5 py-1 rounded font-mono text-[11px] border {feat.is_active
                    ? 'bg-cyber-lime/15 text-cyber-lime border-cyber-lime/40'
                    : 'bg-cyber-void text-cyber-muted border-cyber-cyan/20'}"
                >
                  {feat.is_active ? 'Faol' : 'Nofaol'}
                </button>
              </div>
            {/each}
          </div>
        </div>
      </div>

    <!-- TAB 5: SUPPORT MESSAGES -->
    {:else if activeTab === 'support'}
      <div class="cyber-card p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="font-display font-bold text-lg text-cyber-cyan uppercase">Foydalanuvchi Murojaatlari ({supportMessages.length})</h2>
            <p class="font-mono text-xs text-cyber-muted">Foydalanuvchilardan kelgan xabarlarga javob berish va holatini boshqarish</p>
          </div>
          <button type="button" on:click={loadAll} class="cyber-btn-secondary text-xs">
            Yangilash
          </button>
        </div>

        {#if supportMessages.length === 0}
          <div class="p-8 text-center font-mono text-xs text-cyber-muted">Hali murojaatlar kelib tushmagan.</div>
        {:else}
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            {#each supportMessages as msg}
              <div class="p-4 rounded-lg bg-cyber-elevated border border-cyber-cyan/20 space-y-3">
                <div class="flex items-start justify-between gap-2">
                  <div>
                    <div class="font-bold text-sm text-cyber-text">#{msg.id} · {msg.subject}</div>
                    <div class="font-mono text-[11px] text-cyber-cyan mt-0.5">
                      {msg.sender_name} ({msg.sender_contact})
                      {#if msg.user_login}
                        · @{msg.user_login}
                      {/if}
                    </div>
                  </div>
                  <span
                    class="px-2 py-0.5 rounded border font-mono text-[10px] uppercase {msg.status === 'resolved'
                      ? 'bg-cyber-lime/15 text-cyber-lime border-cyber-lime/40'
                      : msg.status === 'in_progress'
                        ? 'bg-cyber-amber/15 text-cyber-amber border-cyber-amber/40'
                        : 'bg-cyber-magenta/15 text-cyber-magenta border-cyber-magenta/40'}"
                  >
                    {msg.status}
                  </span>
                </div>

                <p class="text-xs text-cyber-text/90 bg-cyber-void/60 p-2.5 rounded border border-cyber-cyan/10 whitespace-pre-line">
                  {msg.message}
                </p>

                <div class="space-y-2">
                  <textarea
                    rows="2"
                    bind:value={supportReplyDrafts[msg.id]}
                    placeholder="Admin javobi..."
                    class="cyber-input text-xs"
                  ></textarea>
                  <div class="flex flex-wrap gap-2">
                    <button
                      type="button"
                      on:click={() => handleReplySupport(msg, 'resolved')}
                      class="cyber-btn-primary py-1.5 px-3 text-xs flex-1"
                    >
                      <Send class="w-3.5 h-3.5 icon-send-hover" /> Javob Yuborish & Hal Qilish
                    </button>
                    <button
                      type="button"
                      on:click={() => handleReplySupport(msg, 'in_progress')}
                      class="cyber-btn-secondary py-1.5 px-3 text-xs"
                    >
                      Jarayonda
                    </button>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>

    <!-- TAB 6: TAXI DISPATCH -->
    {:else if activeTab === 'taxi'}
      <div class="cyber-card p-5 space-y-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="font-display font-bold text-lg text-cyber-amber uppercase">Taxi Buyurtmalari ({taxiRides.length})</h2>
            <p class="font-mono text-xs text-cyber-muted">Foydalanuvchilar chaqirgan barcha taxi buyurtmalarini boshqarish</p>
          </div>
          <button type="button" on:click={loadAll} class="cyber-btn-secondary text-xs">
            Yangilash
          </button>
        </div>

        {#if taxiRides.length === 0}
          <div class="p-8 text-center font-mono text-xs text-cyber-muted">Hali taxi buyurtmalari yo'q.</div>
        {:else}
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            {#each taxiRides as ride}
              <div class="p-4 rounded-lg bg-cyber-elevated border border-cyber-amber/25 space-y-2.5">
                <div class="flex items-start justify-between gap-2">
                  <div>
                    <div class="font-bold text-sm text-cyber-text">#{ride.id} · {ride.passenger_name} ({ride.passenger_phone})</div>
                    <div class="font-mono text-[11px] text-cyber-cyan mt-0.5">
                      {ride.pickup_address} → {ride.dropoff_address}
                    </div>
                  </div>
                  <span class="px-2 py-0.5 rounded bg-cyber-amber/20 text-cyber-amber font-mono text-[10px] uppercase">
                    {ride.status}
                  </span>
                </div>
                <div class="font-mono text-xs text-cyber-muted flex flex-wrap justify-between gap-2">
                  <span>{ride.car_model} ({ride.car_plate})</span>
                  <span class="text-cyber-amber font-bold">{Number(ride.estimated_price).toLocaleString()} UZS · {ride.distance_km} km</span>
                </div>
                <div class="flex flex-wrap gap-1.5 pt-1">
                  {#each ['assigned', 'arriving', 'in_ride', 'completed', 'cancelled'] as st}
                    <button
                      type="button"
                      on:click={() => handleUpdateTaxiStatus(ride.id, st)}
                      class="cyber-chip px-2 py-1 rounded font-mono text-[10px] border {ride.status === st
                        ? 'bg-cyber-amber text-cyber-void border-cyber-amber font-bold'
                        : 'bg-cyber-void text-cyber-muted border-cyber-cyan/20 hover:text-cyber-text'}"
                    >
                      {st}
                    </button>
                  {/each}
                </div>
              </div>
            {/each}
          </div>
        {/if}
      </div>
    {/if}
  {/if}
</section>

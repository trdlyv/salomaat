<script>
  import { onMount, onDestroy, createEventDispatcher } from 'svelte';
  import L from 'leaflet';
  import { Layers, LocateFixed } from 'lucide-svelte';
  import { formatPrice, formatScore } from '../utils/format.js';

  export let properties = [];
  export let regions = [];
  export let center = [41.311081, 69.279737];
  export let zoom = 12;
  export let userLocation = null; // { lat, lng }
  export let radiusKm = 5;
  export let pickMode = false;
  export let pickedCoord = null; // { lat, lng }
  export let heightClass = 'h-[520px]';

  const dispatch = createEventDispatcher();

  let mapEl;
  let map;
  let markersLayer;
  let overlayLayer;
  let pickedMarker;
  let resizeObserver;
  let lastViewKey = '';

  let activeLayerKey = 'osm'; // 'osm' | 'dark' | 'satellite'
  let tileLayers = {};

  onMount(() => {
    map = L.map(mapEl, {
      center,
      zoom,
      zoomControl: true,
    });

    tileLayers = {
      osm: L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
        attribution: '&copy; OpenStreetMap contributors | Leaflet',
        maxZoom: 19,
      }),
      dark: L.tileLayer('https://{s}.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png', {
        attribution: '&copy; OpenStreetMap &copy; CARTO | Leaflet',
        maxZoom: 19,
      }),
      satellite: L.tileLayer(
        'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
        {
          attribution: 'Tiles &copy; Esri | Leaflet',
          maxZoom: 19,
        }
      ),
    };

    // Standard Leaflet OpenStreetMap as default base layer
    tileLayers[activeLayerKey].addTo(map);

    L.control
      .layers(
        {
          'Leaflet Xarita (OSM)': tileLayers.osm,
          'Cyber Tungi': tileLayers.dark,
          "Sun'iy yo'ldosh": tileLayers.satellite,
        },
        null,
        { position: 'topleft' }
      )
      .addTo(map);

    L.control.scale({ imperial: false, position: 'bottomleft' }).addTo(map);

    map.on('baselayerchange', (e) => {
      if (e.name === 'Cyber Tungi') activeLayerKey = 'dark';
      else if (e.name === "Sun'iy yo'ldosh") activeLayerKey = 'satellite';
      else activeLayerKey = 'osm';
    });

    markersLayer = L.layerGroup().addTo(map);
    overlayLayer = L.layerGroup().addTo(map);

    if (pickMode) {
      map.on('click', (e) => {
        const { lat, lng } = e.latlng;
        dispatch('pick', { lat: Number(lat.toFixed(6)), lng: Number(lng.toFixed(6)) });
      });
    }

    lastViewKey = `${center[0]},${center[1]},${zoom}`;
    renderLayers();

    setTimeout(() => map?.invalidateSize(), 150);
    if (typeof ResizeObserver !== 'undefined' && mapEl) {
      resizeObserver = new ResizeObserver(() => {
        map?.invalidateSize();
      });
      resizeObserver.observe(mapEl);
    }
  });

  onDestroy(() => {
    if (resizeObserver) {
      resizeObserver.disconnect();
    }
    if (map) {
      map.remove();
    }
  });

  $: if (map && center) {
    const viewKey = `${center[0]},${center[1]},${zoom}`;
    if (viewKey !== lastViewKey) {
      lastViewKey = viewKey;
      map.flyTo(center, zoom, { duration: 0.6 });
    }
  }

  $: if (map && (properties || regions || userLocation || radiusKm || pickedCoord)) {
    renderLayers();
  }

  function switchLayer(key) {
    if (!map || !tileLayers[key] || activeLayerKey === key) return;
    if (tileLayers[activeLayerKey]) {
      map.removeLayer(tileLayers[activeLayerKey]);
    }
    tileLayers[key].addTo(map);
    activeLayerKey = key;
  }

  function recenterMap() {
    if (!map || !center) return;
    map.flyTo(center, zoom, { duration: 0.5 });
  }

  function createCyberPin(type) {
    const isHotel = type === 'hotel';
    const color = isHotel ? '#00F0FF' : '#FF2A85';
    const label = isHotel ? 'H' : 'A';
    return L.divIcon({
      className: 'cyber-marker-wrapper',
      html: `<div class="cyber-leaflet-pin" style="
        width: 32px; height: 32px; border-radius: 50%;
        background: rgba(14, 19, 32, 0.95);
        border: 2.5px solid ${color};
        color: ${color};
        display: flex; align-items: center; justify-content: center;
        font-family: 'JetBrains Mono', monospace; font-weight: 700; font-size: 13px;
        box-shadow: 0 0 14px ${color}, 0 2px 8px rgba(0,0,0,0.6);
      ">${label}</div>`,
      iconSize: [32, 32],
      iconAnchor: [16, 16],
      popupAnchor: [0, -18],
    });
  }

  function renderLayers() {
    if (!map || !markersLayer || !overlayLayer) return;
    markersLayer.clearLayers();
    overlayLayer.clearLayers();

    if (userLocation) {
      const userIcon = L.divIcon({
        className: 'user-radar-pin',
        html: `<div style="position:relative;width:18px;height:18px;">
          <span style="
            position:absolute;inset:-6px;border-radius:50%;
            border:2px solid #39FF14;opacity:0.65;
            animation:ping 1.8s cubic-bezier(0,0,0.2,1) infinite;
          "></span>
          <span style="
            position:relative;display:block;width:18px;height:18px;border-radius:50%;
            background:#39FF14;border:2.5px solid #07090F;
            box-shadow:0 0 14px #39FF14;
          "></span>
        </div>`,
        iconSize: [18, 18],
        iconAnchor: [9, 9],
      });
      L.marker([userLocation.lat, userLocation.lng], { icon: userIcon })
        .bindPopup('<div class="font-mono text-xs text-cyber-lime">Sizning joylashuvingiz</div>')
        .addTo(overlayLayer);

      if (radiusKm > 0) {
        L.circle([userLocation.lat, userLocation.lng], {
          radius: radiusKm * 1000,
          color: '#00F0FF',
          weight: 2,
          dashArray: '6 6',
          fillColor: '#00F0FF',
          fillOpacity: 0.08,
        }).addTo(overlayLayer);
      }
    }

    for (const reg of regions || []) {
      if (!reg.is_active) continue;
      L.circle([reg.center_lat, reg.center_lng], {
        radius: (reg.radius_km || 5) * 1000,
        color: '#00F0FF',
        opacity: 0.45,
        weight: 1.25,
        dashArray: '4 5',
        fillColor: '#00F0FF',
        fillOpacity: 0.03,
      })
        .bindTooltip(reg.name, { direction: 'top' })
        .addTo(overlayLayer);
    }

    for (const prop of properties || []) {
      const marker = L.marker([prop.latitude, prop.longitude], {
        icon: createCyberPin(prop.type),
      });

      const badge = prop.type === 'hotel' ? 'HOTEL' : 'IJARA';
      const colorClass = prop.type === 'hotel' ? 'color:#00F0FF' : 'color:#FF2A85';
      const distLine =
        prop.distance_km !== undefined && prop.distance_km !== null
          ? `<div style="font-size:11px;color:#39FF14;margin-top:2px;">Masofa: ${prop.distance_km} km</div>`
          : '';

      const container = document.createElement('div');
      container.style.minWidth = '200px';
      container.innerHTML = `
        <div style="font-family:'JetBrains Mono',monospace;font-size:10px;${colorClass};letter-spacing:1px;">${badge} // ★ ${formatScore(prop.rating_avg)}</div>
        <div style="font-weight:700;font-size:13px;margin:3px 0;color:#E6F1FF;">${escapeHtml(prop.title)}</div>
        <div style="font-size:11px;color:#7A88A8;">${escapeHtml(prop.address)}</div>
        <div style="font-family:'JetBrains Mono',monospace;font-size:12px;color:#FFB800;margin-top:4px;">${formatPrice(prop.price_amount, prop.price_currency, prop.price_period)}</div>
        ${distLine}
        <button type="button" data-prop-id="${prop.id}" class="cyber-popup-btn" style="
          margin-top:8px;width:100%;padding:6px 10px;border-radius:4px;
          background:#00F0FF;color:#07090F;font-weight:700;font-size:11px;cursor:pointer;border:none;
          transition:transform 0.15s ease, box-shadow 0.2s ease;
        ">BATAFSIL KO'RISH →</button>
      `;

      const btn = container.querySelector('button[data-prop-id]');
      if (btn) {
        btn.addEventListener('click', () => {
          dispatch('selectProperty', prop);
        });
      }

      marker.bindPopup(container);
      marker.addTo(markersLayer);
    }

    if (pickMode && pickedCoord) {
      if (pickedMarker) {
        overlayLayer.removeLayer(pickedMarker);
      }
      const pickIcon = L.divIcon({
        className: 'pick-pin',
        html: `<div style="
          width: 22px; height: 22px; border-radius: 50%;
          background: #FFB800; border: 3px solid #07090F;
          box-shadow: 0 0 16px #FFB800;
        "></div>`,
        iconSize: [22, 22],
        iconAnchor: [11, 11],
      });
      pickedMarker = L.marker([pickedCoord.lat, pickedCoord.lng], { icon: pickIcon }).addTo(overlayLayer);
    }
  }

  function escapeHtml(str) {
    return String(str || '')
      .replaceAll('&', '&amp;')
      .replaceAll('<', '&lt;')
      .replaceAll('>', '&gt;')
      .replaceAll('"', '&quot;');
  }
</script>

<div class="relative rounded-lg overflow-hidden border border-cyber-cyan/30 shadow-neon-cyan {heightClass}">
  <div bind:this={mapEl} class="w-full h-full z-10"></div>

  <!-- Leaflet Quick Layer Switcher & Legend -->
  <div class="absolute top-3 right-3 z-20 flex flex-col items-end gap-2">
    <div class="flex items-center gap-1 bg-cyber-void/90 border border-cyber-cyan/30 rounded-md p-1 backdrop-blur-md">
      <Layers class="w-3.5 h-3.5 text-cyber-cyan ml-1 mr-0.5" />
      <button
        type="button"
        on:click={() => switchLayer('osm')}
        class="cyber-chip px-2 py-0.5 rounded font-mono text-[10px] {activeLayerKey === 'osm'
          ? 'bg-cyber-cyan text-cyber-void font-bold'
          : 'text-cyber-muted hover:text-cyber-text'}"
      >
        Leaflet OSM
      </button>
      <button
        type="button"
        on:click={() => switchLayer('dark')}
        class="cyber-chip px-2 py-0.5 rounded font-mono text-[10px] {activeLayerKey === 'dark'
          ? 'bg-cyber-cyan text-cyber-void font-bold'
          : 'text-cyber-muted hover:text-cyber-text'}"
      >
        Cyber Dark
      </button>
      <button
        type="button"
        on:click={() => switchLayer('satellite')}
        class="cyber-chip px-2 py-0.5 rounded font-mono text-[10px] {activeLayerKey === 'satellite'
          ? 'bg-cyber-cyan text-cyber-void font-bold'
          : 'text-cyber-muted hover:text-cyber-text'}"
      >
        Satellite
      </button>
      <button
        type="button"
        on:click={recenterMap}
        title="Xaritani markazlash"
        class="cyber-icon-btn p-1 rounded text-cyber-cyan hover:bg-cyber-cyan/15"
      >
        <LocateFixed class="w-3.5 h-3.5 icon-spin-hover" />
      </button>
    </div>

    <div class="pointer-events-none flex flex-col gap-1.5 bg-cyber-void/85 border border-cyber-cyan/25 rounded-md px-2.5 py-2 text-[11px] font-mono backdrop-blur-sm">
      <div class="flex items-center gap-2">
        <span class="w-2.5 h-2.5 rounded-full bg-cyber-cyan shadow-neon-cyan inline-block"></span>
        <span class="text-cyber-text">Hotel (H)</span>
      </div>
      <div class="flex items-center gap-2">
        <span class="w-2.5 h-2.5 rounded-full bg-cyber-magenta shadow-neon-magenta inline-block"></span>
        <span class="text-cyber-text">Ijara xonadon (A)</span>
      </div>
      {#if pickMode}
        <div class="text-cyber-amber pt-1 border-t border-cyber-cyan/20">
          Xaritaga bosib koordinata tanlang
        </div>
      {/if}
    </div>
  </div>
</div>

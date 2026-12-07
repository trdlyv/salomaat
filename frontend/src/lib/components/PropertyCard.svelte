<script>
  import { MapPin, Star, BedDouble, Users, ShieldCheck, Navigation } from 'lucide-svelte';
  import { navigate } from '../stores/router.js';
  import { formatPrice, formatScore } from '../utils/format.js';

  export let property;

  $: isHotel = property.type === 'hotel';
</script>

<button
  type="button"
  on:click={() => navigate(`/property/${property.id}`)}
  class="cyber-card overflow-hidden hover:border-cyber-cyan/70 transition group cursor-pointer flex flex-col text-left w-full"
>
  <div class="relative h-44 bg-cyber-elevated overflow-hidden">
    {#if property.cover_image}
      <img
        src={property.cover_image}
        alt={property.title}
        class="w-full h-full object-cover group-hover:scale-105 transition duration-300"
      />
    {:else}
      <div class="w-full h-full flex flex-col items-center justify-center bg-gradient-to-br from-cyber-elevated to-cyber-void text-cyber-muted">
        <span class="font-mono text-xs tracking-widest uppercase">
          {isHotel ? '[ HOTEL // NO_MEDIA ]' : '[ IJARA // NO_MEDIA ]'}
        </span>
      </div>
    {/if}

    <div class="absolute top-2.5 left-2.5 flex items-center gap-1.5">
      <span
        class="px-2 py-0.5 rounded font-mono text-[11px] font-bold uppercase tracking-wider border {isHotel
          ? 'bg-cyber-void/85 text-cyber-cyan border-cyber-cyan/60'
          : 'bg-cyber-void/85 text-cyber-magenta border-cyber-magenta/60'}"
      >
        {isHotel ? 'Hotel' : 'Ijara xonadon'}
      </span>
      {#if property.distance_km !== undefined && property.distance_km !== null}
        <span class="px-2 py-0.5 rounded font-mono text-[11px] bg-cyber-void/85 text-cyber-lime border border-cyber-lime/40 flex items-center gap-1">
          <Navigation class="w-3 h-3" />
          {property.distance_km} km
        </span>
      {/if}
    </div>

    <div class="absolute top-2.5 right-2.5 px-2 py-0.5 rounded bg-cyber-void/85 border border-cyber-amber/50 flex items-center gap-1 font-mono text-xs text-cyber-amber">
      <Star class="w-3.5 h-3.5 fill-cyber-amber text-cyber-amber" />
      <span>{formatScore(property.rating_avg)}</span>
      <span class="text-cyber-muted text-[10px]">({property.rating_count})</span>
    </div>
  </div>

  <div class="p-4 flex-1 flex flex-col justify-between gap-3">
    <div>
      <div class="flex items-start justify-between gap-2">
        <h3 class="font-display font-bold text-lg text-cyber-text group-hover:text-cyber-cyan transition line-clamp-1">
          {property.title}
        </h3>
        <span class="font-mono text-[11px] text-cyber-muted shrink-0">#{property.id}</span>
      </div>

      <p class="text-xs text-cyber-muted flex items-center gap-1 mt-1 line-clamp-1">
        <MapPin class="w-3.5 h-3.5 text-cyber-cyan shrink-0" />
        {property.address}
      </p>

      {#if property.features?.length}
        <div class="flex flex-wrap gap-1 mt-2.5">
          {#each property.features.slice(0, 4) as feat}
            <span class="px-2 py-0.5 rounded bg-cyber-elevated border border-cyber-cyan/15 font-mono text-[10px] text-cyber-text">
              {feat.name}
            </span>
          {/each}
        </div>
      {/if}
    </div>

    <div class="pt-3 border-t border-cyber-cyan/15 flex items-center justify-between gap-2">
      <div>
        <div class="font-mono font-bold text-sm text-cyber-amber">
          {formatPrice(property.price_amount, property.price_currency, property.price_period)}
        </div>
        <div class="flex items-center gap-3 text-[11px] text-cyber-muted mt-0.5">
          <span class="flex items-center gap-1"><BedDouble class="w-3 h-3" /> {property.rooms_count} xona</span>
          <span class="flex items-center gap-1"><Users class="w-3 h-3" /> {property.max_guests} kishi</span>
        </div>
      </div>

      {#if property.owner}
        <div class="text-right">
          <div class="text-[11px] font-mono text-cyber-text flex items-center justify-end gap-1">
            {#if property.owner.verified}
              <ShieldCheck class="w-3.5 h-3.5 text-cyber-lime" />
            {/if}
            @{property.owner.login}
          </div>
          <div class="text-[10px] font-mono text-cyber-amber">★ {formatScore(property.owner.rating_avg)}</div>
        </div>
      {/if}
    </div>
  </div>
</button>

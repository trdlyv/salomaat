<script>
  import { onMount, onDestroy } from 'svelte';
  import { Headset, Bot, CarTaxiFront } from 'lucide-svelte';
  import { initAuth } from './lib/stores/auth.js';
  import { currentPath, matchRoute, navigate } from './lib/stores/router.js';
  import CyberBackground from './lib/components/CyberBackground.svelte';
  import Navbar from './lib/components/Navbar.svelte';
  import Toast from './lib/components/Toast.svelte';
  import HomeMap from './routes/HomeMap.svelte';
  import PropertyDetail from './routes/PropertyDetail.svelte';
  import UserLookup from './routes/UserLookup.svelte';
  import UserProfile from './routes/UserProfile.svelte';
  import AuthPage from './routes/AuthPage.svelte';
  import AdminPanel from './routes/AdminPanel.svelte';
  import ContactAdmin from './routes/ContactAdmin.svelte';
  import TaxiPanel from './routes/TaxiPanel.svelte';
  import AIPanel from './routes/AIPanel.svelte';

  function handleGlobalButtonRipple(e) {
    const btn = e.target?.closest?.('button');
    if (!btn || btn.disabled) return;
    // Skip Leaflet internal zoom/control anchors and non-clipped tiny buttons if needed
    const style = window.getComputedStyle(btn);
    if (style.position === 'static') {
      btn.style.position = 'relative';
    }
    if (style.overflow !== 'hidden') {
      btn.style.overflow = 'hidden';
    }
    const rect = btn.getBoundingClientRect();
    const size = Math.max(rect.width, rect.height) * 0.9;
    const ripple = document.createElement('span');
    ripple.className = 'cyber-ripple';
    ripple.style.width = `${size}px`;
    ripple.style.height = `${size}px`;
    ripple.style.left = `${e.clientX - rect.left}px`;
    ripple.style.top = `${e.clientY - rect.top}px`;
    btn.appendChild(ripple);
    setTimeout(() => ripple.remove(), 550);
  }

  onMount(() => {
    initAuth();
    document.addEventListener('pointerdown', handleGlobalButtonRipple);
  });

  onDestroy(() => {
    if (typeof document !== 'undefined') {
      document.removeEventListener('pointerdown', handleGlobalButtonRipple);
    }
  });

  $: route = matchRoute($currentPath);
</script>

<CyberBackground />

<div class="relative z-10 min-h-screen flex flex-col">
  <Navbar />

  <main class="flex-1">
    {#if route.name === 'home'}
      <HomeMap />
    {:else if route.name === 'property-detail'}
      <PropertyDetail propertyId={route.params.id} />
    {:else if route.name === 'user-lookup'}
      <UserLookup />
    {:else if route.name === 'user-profile'}
      <UserProfile userId={route.params.id} />
    {:else if route.name === 'contact-admin'}
      <ContactAdmin />
    {:else if route.name === 'taxi'}
      <TaxiPanel />
    {:else if route.name === 'ai'}
      <AIPanel />
    {:else if route.name === 'login'}
      <AuthPage mode="login" />
    {:else if route.name === 'register'}
      <AuthPage mode="register" />
    {:else if route.name === 'admin'}
      <AdminPanel />
    {/if}
  </main>

  <footer class="border-t border-cyber-cyan/15 py-4 px-4 text-center font-mono text-xs text-cyber-muted flex flex-wrap items-center justify-center gap-3">
    <span>CYBERSTAY // Go + Svelte + Tailwind CSS + Leaflet + SQLite</span>
    <button
      type="button"
      on:click={() => navigate('/contact-admin')}
      class="cyber-chip px-2.5 py-1 rounded border border-cyber-cyan/30 text-cyber-cyan hover:bg-cyber-cyan/10 inline-flex items-center gap-1.5"
    >
      <Headset class="w-3.5 h-3.5 icon-wiggle-hover" />
      Admin bilan aloqa
    </button>
  </footer>

  <div class="fixed bottom-5 right-5 z-40 flex flex-col items-end gap-2.5">
    {#if route.name !== 'ai'}
      <button
        type="button"
        on:click={() => navigate('/ai')}
        title="AI Yordamchi"
        class="cyber-btn-magenta rounded-full px-4 py-2.5 shadow-neon-magenta"
      >
        <Bot class="w-4 h-4 icon-brain-hover" />
        <span class="hidden sm:inline text-xs">AI Yordamchi</span>
      </button>
    {/if}
    {#if route.name !== 'taxi'}
      <button
        type="button"
        on:click={() => navigate('/taxi')}
        title="Taxi Xizmati"
        class="cyber-btn-amber rounded-full px-4 py-2.5"
      >
        <CarTaxiFront class="w-4 h-4 icon-drive-hover" />
        <span class="hidden sm:inline text-xs">Taxi</span>
      </button>
    {/if}
    {#if route.name !== 'contact-admin'}
      <button
        type="button"
        on:click={() => navigate('/contact-admin')}
        title="Admin bilan bog'lanish"
        class="cyber-btn-primary rounded-full px-4 py-2.5 shadow-neon-cyan"
      >
        <Headset class="w-4 h-4 icon-wiggle-hover" />
        <span class="hidden sm:inline text-xs">Admin bilan aloqa</span>
      </button>
    {/if}
  </div>

  <Toast />
</div>

<script>
  import { MapPin, Search, Shield, User, LogOut, LogIn, UserPlus, Cpu, Headset, CarTaxiFront, Bot } from 'lucide-svelte';
  import { currentUser, isAuthenticated, isAdmin, logout } from '../stores/auth.js';
  import { currentPath, navigate } from '../stores/router.js';
  import { pushToast } from '../stores/toast.js';

  function handleLogout() {
    logout();
    pushToast('Tizimdan chiqildi', 'info');
    navigate('/');
  }
</script>

<header class="sticky top-0 z-40 border-b border-cyber-cyan/25 bg-cyber-void/90 backdrop-blur-md">
  <div class="max-w-7xl mx-auto px-4 h-16 flex items-center justify-between gap-4">
    <button
      type="button"
      on:click={() => navigate('/')}
      class="cyber-nav-btn flex items-center gap-2.5 group text-left rounded-md px-1.5 py-1"
    >
      <div class="w-9 h-9 rounded-md bg-cyber-cyan/15 border border-cyber-cyan/50 flex items-center justify-center shadow-neon-cyan group-hover:bg-cyber-cyan/25 transition">
        <Cpu class="w-5 h-5 text-cyber-cyan icon-spin-hover" />
      </div>
      <div>
        <div class="font-display font-bold text-lg tracking-widest text-cyber-text leading-none">
          CYBER<span class="text-cyber-cyan">STAY</span>
        </div>
        <div class="font-mono text-[10px] text-cyber-muted tracking-wider">GEO-RENT // MATRIX</div>
      </div>
    </button>

    <nav class="hidden md:flex items-center gap-2">
      <button
        type="button"
        on:click={() => navigate('/')}
        class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath === '/' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted hover:text-cyber-text'}"
      >
        <MapPin class="w-4 h-4 icon-pulse-hover" />
        Xarita
      </button>

      {#if $isAuthenticated}
        <button
          type="button"
          on:click={() => navigate('/users/lookup')}
          class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath.startsWith('/users') ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted hover:text-cyber-text'}"
        >
          <Search class="w-4 h-4 icon-pop-hover" />
          ID / Login Qidiruv
        </button>
      {/if}

      <button
        type="button"
        on:click={() => navigate('/taxi')}
        class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath === '/taxi' ? 'bg-cyber-amber/20 text-cyber-amber border border-cyber-amber/50' : 'text-cyber-amber/85 hover:text-cyber-amber'}"
      >
        <CarTaxiFront class="w-4 h-4 icon-drive-hover" />
        Taxi
      </button>

      <button
        type="button"
        on:click={() => navigate('/ai')}
        class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath === '/ai' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted hover:text-cyber-cyan'}"
      >
        <Bot class="w-4 h-4 icon-brain-hover" />
        AI Panel
      </button>

      <button
        type="button"
        on:click={() => navigate('/contact-admin')}
        class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath === '/contact-admin' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted hover:text-cyber-text'}"
      >
        <Headset class="w-4 h-4 icon-wiggle-hover" />
        Admin bilan aloqa
      </button>

      {#if $isAdmin}
        <button
          type="button"
          on:click={() => navigate('/admin')}
          class="cyber-nav-btn px-3 py-1.5 rounded-md text-sm font-display font-semibold tracking-wider uppercase flex items-center gap-1.5 transition {$currentPath === '/admin' ? 'bg-cyber-magenta/20 text-cyber-magenta border border-cyber-magenta/50' : 'text-cyber-magenta/80 hover:text-cyber-magenta'}"
        >
          <Shield class="w-4 h-4 icon-pop-hover" />
          Admin Panel
        </button>
      {/if}
    </nav>

    <div class="flex items-center gap-2">
      {#if $isAuthenticated && $currentUser}
        <button
          type="button"
          on:click={() => navigate(`/users/${$currentUser.id}`)}
          class="cyber-nav-btn flex items-center gap-2 px-3 py-1.5 rounded-md bg-cyber-elevated border border-cyber-cyan/25 hover:border-cyber-cyan transition"
        >
          <User class="w-4 h-4 text-cyber-cyan icon-pop-hover" />
          <span class="font-mono text-xs text-cyber-text">{$currentUser.login}</span>
          <span class="font-mono text-[10px] px-1.5 py-0.5 rounded bg-cyber-cyan/15 text-cyber-cyan">
            #{$currentUser.id}
          </span>
        </button>
        <button
          type="button"
          on:click={handleLogout}
          title="Chiqish"
          class="cyber-icon-btn p-2 rounded-md border border-cyber-magenta/30 text-cyber-magenta hover:bg-cyber-magenta/10 transition"
        >
          <LogOut class="w-4 h-4 icon-slide-hover" />
        </button>
      {:else}
        <button
          type="button"
          on:click={() => navigate('/auth/login')}
          class="cyber-btn-secondary py-1.5 px-3 text-xs"
        >
          <LogIn class="w-3.5 h-3.5 icon-slide-hover" />
          Kirish
        </button>
        <button
          type="button"
          on:click={() => navigate('/auth/register')}
          class="cyber-btn-primary py-1.5 px-3 text-xs"
        >
          <UserPlus class="w-3.5 h-3.5 icon-pop-hover" />
          Ro'yxatdan o'tish
        </button>
      {/if}
    </div>
  </div>

  <!-- Mobile quick navigation -->
  <div class="md:hidden border-t border-cyber-cyan/15 px-4 py-2 flex items-center gap-2 overflow-x-auto">
    <button
      type="button"
      on:click={() => navigate('/')}
      class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath === '/' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted'}"
    >
      <MapPin class="w-3.5 h-3.5 icon-pulse-hover" /> Xarita
    </button>
    {#if $isAuthenticated}
      <button
        type="button"
        on:click={() => navigate('/users/lookup')}
        class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath.startsWith('/users') ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted'}"
      >
        <Search class="w-3.5 h-3.5 icon-pop-hover" /> ID / Login
      </button>
    {/if}
    <button
      type="button"
      on:click={() => navigate('/taxi')}
      class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath === '/taxi' ? 'bg-cyber-amber/20 text-cyber-amber border border-cyber-amber/50' : 'text-cyber-amber/80'}"
    >
      <CarTaxiFront class="w-3.5 h-3.5 icon-drive-hover" /> Taxi
    </button>
    <button
      type="button"
      on:click={() => navigate('/ai')}
      class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath === '/ai' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted'}"
    >
      <Bot class="w-3.5 h-3.5 icon-brain-hover" /> AI
    </button>
    <button
      type="button"
      on:click={() => navigate('/contact-admin')}
      class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath === '/contact-admin' ? 'bg-cyber-cyan/15 text-cyber-cyan border border-cyber-cyan/40' : 'text-cyber-muted'}"
    >
      <Headset class="w-3.5 h-3.5 icon-wiggle-hover" /> Admin Aloqa
    </button>
    {#if $isAdmin}
      <button
        type="button"
        on:click={() => navigate('/admin')}
        class="cyber-chip px-2.5 py-1 rounded text-xs font-display font-semibold uppercase flex items-center gap-1 shrink-0 {$currentPath === '/admin' ? 'bg-cyber-magenta/20 text-cyber-magenta border border-cyber-magenta/50' : 'text-cyber-magenta/80'}"
      >
        <Shield class="w-3.5 h-3.5 icon-pop-hover" /> Admin
      </button>
    {/if}
  </div>
</header>

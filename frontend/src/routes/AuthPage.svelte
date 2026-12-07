<script>
  import { LogIn, UserPlus } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { setSession } from '../lib/stores/auth.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';

  export let mode = 'login'; // 'login' | 'register'

  let login = '';
  let password = '';
  let fullName = '';
  let phone = '';
  let loading = false;

  async function handleSubmit() {
    loading = true;
    try {
      const res =
        mode === 'register'
          ? await api.register({ login, password, full_name: fullName, phone })
          : await api.login({ login, password });

      setSession(res.data.token, res.data.user);
      pushToast(mode === 'register' ? 'Muvaffaqiyatli ro\'yxatdan o\'tdingiz!' : 'Tizimga kirdingiz!', 'success');
      navigate('/');
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      loading = false;
    }
  }
</script>

<section class="max-w-md mx-auto px-4 py-12">
  <div class="cyber-card p-6 space-y-5">
    <div class="flex border-b border-cyber-cyan/20 pb-3 gap-2">
      <button
        type="button"
        on:click={() => navigate('/auth/login')}
        class="flex-1 py-2 rounded font-display font-bold text-sm uppercase flex items-center justify-center gap-1.5 transition {mode === 'login'
          ? 'bg-cyber-cyan text-cyber-void'
          : 'text-cyber-muted hover:text-cyber-text'}"
      >
        <LogIn class="w-4 h-4" /> Kirish
      </button>
      <button
        type="button"
        on:click={() => navigate('/auth/register')}
        class="flex-1 py-2 rounded font-display font-bold text-sm uppercase flex items-center justify-center gap-1.5 transition {mode === 'register'
          ? 'bg-cyber-cyan text-cyber-void'
          : 'text-cyber-muted hover:text-cyber-text'}"
      >
        <UserPlus class="w-4 h-4" /> Ro'yxatdan o'tish
      </button>
    </div>

    <form on:submit|preventDefault={handleSubmit} class="space-y-3.5">
      <label class="block">
        <span class="block font-mono text-xs text-cyber-cyan mb-1">Login *</span>
        <input type="text" required bind:value={login} placeholder="masalan: turist_uz" class="cyber-input font-mono" />
      </label>

      {#if mode === 'register'}
        <label class="block">
          <span class="block font-mono text-xs text-cyber-cyan mb-1">To'liq ism</span>
          <input type="text" bind:value={fullName} placeholder="Ism Familiya" class="cyber-input" />
        </label>
        <label class="block">
          <span class="block font-mono text-xs text-cyber-cyan mb-1">Telefon raqam</span>
          <input type="text" bind:value={phone} placeholder="+998 90 123 45 67" class="cyber-input font-mono" />
        </label>
      {/if}

      <label class="block">
        <span class="block font-mono text-xs text-cyber-cyan mb-1">Parol *</span>
        <input type="password" required minlength="6" bind:value={password} placeholder="Kamida 6 ta belgi" class="cyber-input" />
      </label>

      <button type="submit" disabled={loading} class="cyber-btn-primary w-full py-2.5">
        {loading ? 'Kuting...' : mode === 'register' ? 'Hisob Yaratish' : 'Tizimga Kirish'}
      </button>
    </form>

    {#if mode === 'login'}
      <div class="p-3 rounded bg-cyber-elevated border border-cyber-cyan/15 font-mono text-[11px] text-cyber-muted space-y-1">
        <div class="text-cyber-cyan">Demo hisoblar (boshlang'ich seed):</div>
        <div>Admin: <span class="text-cyber-text">admin</span> / <span class="text-cyber-text">admin12345</span></div>
        <div>Ijarachi: <span class="text-cyber-text">cyber_host</span> / <span class="text-cyber-text">host12345</span></div>
      </div>
    {/if}
  </div>
</section>

<script>
  import { onMount } from 'svelte';
  import {
    Headset,
    Send,
    Phone,
    Mail,
    Clock,
    MessageSquare,
    CheckCircle2,
    AlertCircle,
    ArrowLeft,
    Copy,
    ShieldAlert,
  } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { currentUser, isAuthenticated } from '../lib/stores/auth.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';

  let info = {
    admin_name: 'CyberStay Admin',
    admin_login: 'admin',
    phone: '+998900000001',
    telegram: '@cyberstay_admin',
    email: 'support@cyberstay.uz',
    work_hours: '09:00 - 22:00 (Har kuni)',
  };

  let myMessages = [];
  let loadingHistory = false;
  let sending = false;

  let form = {
    sender_name: '',
    sender_contact: '',
    category: 'general',
    subject: '',
    message: '',
  };

  $: if ($currentUser) {
    if (!form.sender_name) {
      form.sender_name = $currentUser.full_name || $currentUser.login || '';
    }
    if (!form.sender_contact && $currentUser.phone) {
      form.sender_contact = $currentUser.phone;
    }
  }

  onMount(async () => {
    try {
      const res = await api.getSupportInfo();
      if (res.data) info = res.data;
    } catch {
      // Fallback to default info
    }
    if ($isAuthenticated) {
      await loadMyMessages();
    }
  });

  async function loadMyMessages() {
    loadingHistory = true;
    try {
      const res = await api.listMySupportMessages();
      myMessages = res.data || [];
    } catch {
      myMessages = [];
    } finally {
      loadingHistory = false;
    }
  }

  async function handleSubmit() {
    sending = true;
    try {
      await api.sendSupportMessage(form);
      pushToast('Xabaringiz adminga yuborildi! Tez orada javob beriladi.', 'success');
      form.subject = '';
      form.message = '';
      if ($isAuthenticated) {
        await loadMyMessages();
      }
    } catch (err) {
      pushToast(err.message, 'error');
    } finally {
      sending = false;
    }
  }

  function copyText(text, label) {
    if (navigator.clipboard) {
      navigator.clipboard.writeText(text);
      pushToast(`${label} nusxalandi: ${text}`, 'info');
    }
  }

  function statusLabel(st) {
    if (st === 'resolved') return 'Hal qilindi';
    if (st === 'in_progress') return "Ko'rib chiqilmoqda";
    return 'Yangi';
  }

  function statusClass(st) {
    if (st === 'resolved') return 'bg-cyber-lime/15 text-cyber-lime border-cyber-lime/40';
    if (st === 'in_progress') return 'bg-cyber-amber/15 text-cyber-amber border-cyber-amber/40';
    return 'bg-cyber-cyan/15 text-cyber-cyan border-cyber-cyan/40';
  }
</script>

<section class="max-w-6xl mx-auto px-4 py-6 space-y-6">
  <div class="flex items-center justify-between gap-3">
    <button type="button" on:click={() => navigate('/')} class="cyber-btn-secondary text-xs">
      <ArrowLeft class="w-4 h-4 icon-slide-left-hover" />
      Xaritaga qaytish
    </button>
    <span class="font-mono text-xs text-cyber-cyan px-3 py-1 rounded-full bg-cyber-cyan/10 border border-cyber-cyan/30">
      SUPPORT // ADMIN ALOQA KANALI
    </span>
  </div>

  <div class="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
    <!-- Left Column: Direct Admin Contact Info -->
    <div class="lg:col-span-5 space-y-5">
      <div class="cyber-card p-5 space-y-4">
        <div class="flex items-center gap-3">
          <div class="w-11 h-11 rounded-lg bg-cyber-cyan/15 border border-cyber-cyan/50 flex items-center justify-center shadow-neon-cyan">
            <Headset class="w-6 h-6 text-cyber-cyan" />
          </div>
          <div>
            <h1 class="font-display font-bold text-2xl text-cyber-text">ADMIN BILAN BOG'LANISH</h1>
            <p class="font-mono text-xs text-cyber-muted">
              Mas'ul: <span class="text-cyber-cyan">{info.admin_name}</span> (@{info.admin_login})
            </p>
          </div>
        </div>

        <p class="text-xs text-cyber-text/80 leading-relaxed">
          Xonadon yoki hotel qo'shish, ijarachi imtiyozini olish, shikoyat bildirish yoki texnik yordam uchun bevosita adminga murojaat yuboring.
        </p>

        <div class="space-y-2.5 pt-1">
          <div class="p-3 rounded-md bg-cyber-elevated border border-cyber-cyan/20 flex items-center justify-between gap-2">
            <div class="flex items-center gap-2.5">
              <Phone class="w-4 h-4 text-cyber-lime shrink-0" />
              <div>
                <div class="font-mono text-[10px] text-cyber-muted uppercase">Telefon</div>
                <div class="font-mono text-sm text-cyber-text">{info.phone}</div>
              </div>
            </div>
            <button
              type="button"
              on:click={() => copyText(info.phone, 'Telefon raqam')}
              class="cyber-btn-secondary py-1 px-2.5 text-[11px]"
            >
              <Copy class="w-3.5 h-3.5 icon-pop-hover" /> Nusxa
            </button>
          </div>

          <div class="p-3 rounded-md bg-cyber-elevated border border-cyber-cyan/20 flex items-center justify-between gap-2">
            <div class="flex items-center gap-2.5">
              <MessageSquare class="w-4 h-4 text-cyber-cyan shrink-0" />
              <div>
                <div class="font-mono text-[10px] text-cyber-muted uppercase">Telegram</div>
                <div class="font-mono text-sm text-cyber-cyan">{info.telegram}</div>
              </div>
            </div>
            <button
              type="button"
              on:click={() => copyText(info.telegram, 'Telegram')}
              class="cyber-btn-secondary py-1 px-2.5 text-[11px]"
            >
              <Copy class="w-3.5 h-3.5 icon-pop-hover" /> Nusxa
            </button>
          </div>

          <div class="p-3 rounded-md bg-cyber-elevated border border-cyber-cyan/20 flex items-center justify-between gap-2">
            <div class="flex items-center gap-2.5">
              <Mail class="w-4 h-4 text-cyber-magenta shrink-0" />
              <div>
                <div class="font-mono text-[10px] text-cyber-muted uppercase">Email</div>
                <div class="font-mono text-sm text-cyber-text">{info.email}</div>
              </div>
            </div>
            <button
              type="button"
              on:click={() => copyText(info.email, 'Email')}
              class="cyber-btn-secondary py-1 px-2.5 text-[11px]"
            >
              <Copy class="w-3.5 h-3.5 icon-pop-hover" /> Nusxa
            </button>
          </div>

          <div class="p-3 rounded-md bg-cyber-void/70 border border-cyber-cyan/15 flex items-center gap-2.5">
            <Clock class="w-4 h-4 text-cyber-amber shrink-0" />
            <div>
              <div class="font-mono text-[10px] text-cyber-muted uppercase">Ish vaqti</div>
              <div class="font-mono text-xs text-cyber-amber">{info.work_hours}</div>
            </div>
          </div>
        </div>
      </div>

      <div class="cyber-card p-4 border-cyber-magenta/30 flex items-start gap-3">
        <ShieldAlert class="w-5 h-5 text-cyber-magenta shrink-0 mt-0.5" />
        <div class="text-xs text-cyber-muted leading-relaxed">
          <span class="text-cyber-text font-semibold">Tezkor maslahat:</span> Ijarachi sifatida e'lon joylashtirish ruxsatini (<span class="font-mono text-cyber-cyan">can_list_property</span>) olish uchun murojaat turini <span class="text-cyber-cyan">"Xonadon / Hotel joylash"</span> deb tanlang.
        </div>
      </div>
    </div>

    <!-- Right Column: Send Message Form + My History -->
    <div class="lg:col-span-7 space-y-5">
      <form on:submit|preventDefault={handleSubmit} class="cyber-card p-5 space-y-4">
        <div class="flex items-center justify-between">
          <h2 class="font-display font-bold text-lg text-cyber-cyan uppercase tracking-wider">
            Adminga Xabar Yuborish
          </h2>
          {#if $currentUser}
            <span class="font-mono text-[11px] text-cyber-lime">
              Hisob: @{$currentUser.login} (#{$currentUser.id})
            </span>
          {/if}
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Ismingiz *</span>
            <input
              type="text"
              required
              bind:value={form.sender_name}
              placeholder="Ism Familiya"
              class="cyber-input"
            />
          </label>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Telefon yoki Telegram *</span>
            <input
              type="text"
              required
              bind:value={form.sender_contact}
              placeholder="+998 90 123 45 67 / @username"
              class="cyber-input font-mono"
            />
          </label>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Murojaat turi</span>
            <select bind:value={form.category} class="cyber-input">
              <option value="general">Umumiy savol / Yordam</option>
              <option value="listing">Xonadon / Hotel joylash</option>
              <option value="complaint">Shikoyat / Tekshiruv</option>
              <option value="technical">Texnik muammo</option>
            </select>
          </label>
          <label class="block">
            <span class="block font-mono text-[11px] text-cyber-muted mb-1">Mavzu *</span>
            <input
              type="text"
              required
              bind:value={form.subject}
              placeholder="Qisqacha sarlavha"
              class="cyber-input"
            />
          </label>
        </div>

        <label class="block">
          <span class="block font-mono text-[11px] text-cyber-muted mb-1">Xabar matni *</span>
          <textarea
            rows="4"
            required
            bind:value={form.message}
            placeholder="Muammo, taklif yoki so'rovingizni batafsil yozing..."
            class="cyber-input"
          ></textarea>
        </label>

        <button type="submit" disabled={sending} class="cyber-btn-primary w-full py-2.5">
          <Send class="w-4 h-4 icon-send-hover" />
          {sending ? 'Yuborilmoqda...' : 'Adminga Yuborish'}
        </button>
      </form>

      {#if $isAuthenticated}
        <div class="cyber-card p-5 space-y-3">
          <div class="flex items-center justify-between">
            <h3 class="font-display font-bold text-base uppercase tracking-wider text-cyber-text">
              Mening Murojaatlarim ({myMessages.length})
            </h3>
            <button type="button" on:click={loadMyMessages} class="cyber-btn-secondary py-1 px-2.5 text-[11px]">
              Yangilash
            </button>
          </div>

          {#if loadingHistory}
            <div class="font-mono text-xs text-cyber-cyan animate-pulse py-4 text-center">YUKLANMOQDA...</div>
          {:else if myMessages.length === 0}
            <div class="text-xs text-cyber-muted py-3">Hali adminga murojaat yubormagansiz.</div>
          {:else}
            <div class="space-y-3 max-h-96 overflow-y-auto pr-1">
              {#each myMessages as m}
                <div class="p-3.5 rounded-md bg-cyber-elevated border border-cyber-cyan/20 space-y-2">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="font-bold text-sm text-cyber-text">#{m.id} · {m.subject}</div>
                    <span class="px-2 py-0.5 rounded border font-mono text-[10px] uppercase {statusClass(m.status)}">
                      {statusLabel(m.status)}
                    </span>
                  </div>
                  <p class="text-xs text-cyber-text/85 whitespace-pre-line">{m.message}</p>
                  <div class="font-mono text-[10px] text-cyber-muted">
                    Kategoriya: {m.category} · Yuborilgan: {m.created_at}
                  </div>
                  {#if m.admin_reply}
                    <div class="p-2.5 rounded bg-cyber-void/80 border border-cyber-lime/35 space-y-1">
                      <div class="font-mono text-[10px] text-cyber-lime flex items-center gap-1 uppercase">
                        <CheckCircle2 class="w-3.5 h-3.5" /> Admin javobi
                      </div>
                      <p class="text-xs text-cyber-text">{m.admin_reply}</p>
                    </div>
                  {:else}
                    <div class="font-mono text-[10px] text-cyber-amber flex items-center gap-1">
                      <AlertCircle class="w-3 h-3" /> Admin javobi kutilmoqda
                    </div>
                  {/if}
                </div>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    </div>
  </div>
</section>

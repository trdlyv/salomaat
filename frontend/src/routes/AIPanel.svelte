<script>
  import { Bot, Sparkles, Send, ArrowLeft, ArrowRight, Cpu, Trash2 } from 'lucide-svelte';
  import { api } from '../lib/api/client.js';
  import { navigate } from '../lib/stores/router.js';
  import { pushToast } from '../lib/stores/toast.js';

  let question = '';
  let thinking = false;

  let messages = [
    {
      role: 'ai',
      text: "Assalomu alaykum! Men CyberStay AI yordamchisiman.\nHududlar (Toshkent, Samarqand, Namangan, Farg'ona), eng arzon yoki yuqori reytingli xonadon/hotellar, Taxi xizmati va platformadan foydalanish bo'yicha savollaringizga darhol javob beraman.",
      suggestions: [
        { title: 'Namangandagi obyektlar', subtitle: "Xonadon va hotellarni ko'rish", route: '/', badge: 'MAP' },
        { title: 'Taxi Chaqirish', subtitle: 'Tezkor transfer va tariflar', route: '/taxi', badge: 'TAXI' },
      ],
    },
  ];

  const quickPrompts = [
    "Namanganda qanday xonadon va hotellar bor?",
    "Farg'onada qanday turar joylar mavjud?",
    "Eng arzon hotellar va xonadonlar qaysi?",
    "Taxi xizmati narxlari qancha?",
    "Admin bilan qanday bog'lanaman va e'lon joylayman?",
  ];

  async function askQuestion(customText = '') {
    const q = (customText || question).trim();
    if (!q || thinking) return;

    messages = [...messages, { role: 'user', text: q }];
    if (!customText) question = '';
    thinking = true;

    try {
      const res = await api.askAI(q);
      const data = res.data;
      messages = [
        ...messages,
        {
          role: 'ai',
          text: data.answer,
          suggestions: data.suggestions || [],
        },
      ];
    } catch (err) {
      pushToast(err.message, 'error');
      messages = [
        ...messages,
        {
          role: 'ai',
          text: "Kechirasiz, javob olishda vaqtinchalik xatolik yuz berdi. Qayta urinib ko'ring.",
          suggestions: [],
        },
      ];
    } finally {
      thinking = false;
    }
  }

  function clearChat() {
    messages = [messages[0]];
  }
</script>

<section class="max-w-5xl mx-auto px-4 py-6 space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <button type="button" on:click={() => navigate('/')} class="cyber-btn-secondary text-xs">
      <ArrowLeft class="w-4 h-4 icon-slide-left-hover" />
      Xaritaga qaytish
    </button>
    <div class="flex items-center gap-2">
      <span class="font-mono text-xs text-cyber-cyan px-3 py-1 rounded-full bg-cyber-cyan/10 border border-cyber-cyan/35 flex items-center gap-1.5">
        <Cpu class="w-3.5 h-3.5 animate-spin" style="animation-duration: 6s;" /> NEURAL AI // YORDAMCHI
      </span>
      <button type="button" on:click={clearChat} class="cyber-btn-secondary py-1 px-2.5 text-xs">
        <Trash2 class="w-3.5 h-3.5 icon-wiggle-hover" /> Tozalash
      </button>
    </div>
  </div>

  <div class="cyber-card p-5 space-y-5 border-cyber-cyan/40">
    <!-- AI Header -->
    <div class="flex items-center gap-3.5 border-b border-cyber-cyan/20 pb-4">
      <div class="w-12 h-12 rounded-xl bg-gradient-to-br from-cyber-cyan/25 to-cyber-magenta/25 border border-cyber-cyan/60 flex items-center justify-center shadow-neon-cyan">
        <Bot class="w-7 h-7 text-cyber-cyan animate-pulse" />
      </div>
      <div>
        <h1 class="font-display font-bold text-2xl text-cyber-text flex items-center gap-2">
          CYBERSTAY <span class="text-cyber-cyan">AI</span> MASLAHATCHI
          <Sparkles class="w-4 h-4 text-cyber-magenta" />
        </h1>
        <p class="text-xs text-cyber-muted">
          Savollaringizni yozing — AI bazadagi real obyektlar, narxlar, hududlar va xizmatlar asosida yechim topadi
        </p>
      </div>
    </div>

    <!-- Quick Prompt Chips -->
    <div class="flex flex-wrap gap-2">
      {#each quickPrompts as qp}
        <button
          type="button"
          on:click={() => askQuestion(qp)}
          class="cyber-chip px-3 py-1.5 rounded-full bg-cyber-elevated border border-cyber-cyan/25 text-xs text-cyber-text hover:border-cyber-cyan hover:text-cyber-cyan transition"
        >
          <Sparkles class="w-3 h-3 inline mr-1 text-cyber-magenta" />{qp}
        </button>
      {/each}
    </div>

    <!-- Chat Feed -->
    <div class="space-y-4 max-h-[460px] overflow-y-auto pr-1 py-2">
      {#each messages as m}
        {#if m.role === 'user'}
          <div class="flex justify-end">
            <div class="max-w-[82%] rounded-xl rounded-br-sm px-4 py-2.5 bg-cyber-cyan/20 border border-cyber-cyan/50 text-sm text-cyber-text shadow-md">
              {m.text}
            </div>
          </div>
        {:else}
          <div class="flex justify-start">
            <div class="max-w-[88%] rounded-xl rounded-bl-sm p-4 bg-cyber-elevated/95 border border-cyber-magenta/30 space-y-3 shadow-md">
              <div class="flex items-center gap-1.5 font-mono text-[10px] text-cyber-cyan uppercase">
                <Bot class="w-3.5 h-3.5" /> CyberStay AI
              </div>
              <p class="text-sm text-cyber-text/95 whitespace-pre-line leading-relaxed">{m.text}</p>

              {#if m.suggestions?.length}
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 pt-1">
                  {#each m.suggestions as s}
                    <button
                      type="button"
                      on:click={() => navigate(s.route)}
                      class="cyber-chip p-2.5 rounded-md bg-cyber-void/85 border border-cyber-cyan/30 hover:border-cyber-cyan text-left flex items-center justify-between gap-2 transition"
                    >
                      <div class="min-w-0">
                        <div class="font-mono text-[10px] text-cyber-magenta">{s.badge}</div>
                        <div class="font-bold text-xs text-cyber-text truncate">{s.title}</div>
                        <div class="text-[11px] text-cyber-muted truncate">{s.subtitle}</div>
                      </div>
                      <ArrowRight class="w-4 h-4 text-cyber-cyan shrink-0 icon-slide-hover" />
                    </button>
                  {/each}
                </div>
              {/if}
            </div>
          </div>
        {/if}
      {/each}

      {#if thinking}
        <div class="flex justify-start">
          <div class="rounded-xl px-4 py-3 bg-cyber-elevated border border-cyber-cyan/30 flex items-center gap-2 font-mono text-xs text-cyber-cyan">
            <Bot class="w-4 h-4 animate-bounce" />
            <span>AI tahlil qilmoqda</span>
            <span class="inline-flex gap-1">
              <span class="w-1.5 h-1.5 rounded-full bg-cyber-cyan animate-ping"></span>
              <span class="w-1.5 h-1.5 rounded-full bg-cyber-magenta animate-ping" style="animation-delay: 150ms;"></span>
              <span class="w-1.5 h-1.5 rounded-full bg-cyber-lime animate-ping" style="animation-delay: 300ms;"></span>
            </span>
          </div>
        </div>
      {/if}
    </div>

    <!-- Input Bar -->
    <form on:submit|preventDefault={() => askQuestion()} class="flex gap-2 pt-2 border-t border-cyber-cyan/20">
      <input
        type="text"
        bind:value={question}
        placeholder="Savolingizni yozing (masalan: Namanganda arzon hotel bormi?)..."
        class="cyber-input flex-1"
      />
      <button type="submit" disabled={thinking || !question.trim()} class="cyber-btn-primary px-5">
        <Send class="w-4 h-4 icon-send-hover" />
        <span class="hidden sm:inline">So'rash</span>
      </button>
    </form>
  </div>
</section>

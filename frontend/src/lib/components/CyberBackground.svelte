<script>
  import { onMount, onDestroy } from 'svelte';

  let canvas;
  let rafId;
  let pointerX = -9999;
  let pointerY = -9999;

  onMount(() => {
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    let width = (canvas.width = window.innerWidth);
    let height = (canvas.height = window.innerHeight);

    const handleResize = () => {
      width = canvas.width = window.innerWidth;
      height = canvas.height = window.innerHeight;
    };
    const handleMouseMove = (e) => {
      pointerX = e.clientX;
      pointerY = e.clientY;
    };
    const handleMouseLeave = () => {
      pointerX = -9999;
      pointerY = -9999;
    };

    window.addEventListener('resize', handleResize);
    window.addEventListener('mousemove', handleMouseMove, { passive: true });
    window.addEventListener('mouseleave', handleMouseLeave);

    const palette = [
      { fill: 'rgba(0, 240, 255, 0.78)', glow: 'rgba(0, 240, 255, 0.45)' },
      { fill: 'rgba(255, 42, 133, 0.72)', glow: 'rgba(255, 42, 133, 0.4)' },
      { fill: 'rgba(57, 255, 20, 0.65)', glow: 'rgba(57, 255, 20, 0.35)' },
      { fill: 'rgba(255, 184, 0, 0.65)', glow: 'rgba(255, 184, 0, 0.35)' },
    ];

    const count = Math.min(72, Math.max(34, Math.floor((width * height) / 24000)));
    const nodes = Array.from({ length: count }, (_, idx) => ({
      x: Math.random() * width,
      y: Math.random() * height,
      vx: (Math.random() - 0.5) * 0.62,
      vy: (Math.random() - 0.5) * 0.62,
      r: 1.4 + Math.random() * 2.2,
      phase: Math.random() * Math.PI * 2,
      palette: palette[idx % palette.length],
    }));

    // Floating cyber data rain streaks
    const streaks = Array.from({ length: 16 }, () => ({
      x: Math.random() * width,
      y: Math.random() * height,
      len: 40 + Math.random() * 90,
      speed: 0.7 + Math.random() * 1.4,
      alpha: 0.08 + Math.random() * 0.14,
      isMagenta: Math.random() > 0.68,
    }));

    let tick = 0;

    const draw = () => {
      tick += 0.02;
      ctx.clearRect(0, 0, width, height);

      // Soft interactive cursor aurora
      if (pointerX > 0 && pointerY > 0) {
        const grad = ctx.createRadialGradient(pointerX, pointerY, 0, pointerX, pointerY, 220);
        grad.addColorStop(0, 'rgba(0, 240, 255, 0.12)');
        grad.addColorStop(0.5, 'rgba(255, 42, 133, 0.05)');
        grad.addColorStop(1, 'transparent');
        ctx.fillStyle = grad;
        ctx.fillRect(pointerX - 220, pointerY - 220, 440, 440);
      }

      // Vertical cyber data rain streaks
      for (const s of streaks) {
        s.y += s.speed;
        if (s.y - s.len > height) {
          s.y = -20;
          s.x = Math.random() * width;
        }
        const g = ctx.createLinearGradient(s.x, s.y - s.len, s.x, s.y);
        const rgb = s.isMagenta ? '255, 42, 133' : '0, 240, 255';
        g.addColorStop(0, `rgba(${rgb}, 0)`);
        g.addColorStop(1, `rgba(${rgb}, ${s.alpha})`);
        ctx.strokeStyle = g;
        ctx.lineWidth = 1.4;
        ctx.beginPath();
        ctx.moveTo(s.x, s.y - s.len);
        ctx.lineTo(s.x, s.y);
        ctx.stroke();
      }

      // Constellation nodes + cursor interaction
      for (let i = 0; i < nodes.length; i++) {
        const a = nodes[i];
        a.x += a.vx;
        a.y += a.vy;

        if (a.x < 0 || a.x > width) a.vx *= -1;
        if (a.y < 0 || a.y > height) a.vy *= -1;

        if (pointerX > 0) {
          const mdx = pointerX - a.x;
          const mdy = pointerY - a.y;
          const mdist = Math.hypot(mdx, mdy);
          if (mdist < 170 && mdist > 1) {
            // Subtle orbital attraction toward cursor
            a.x += (mdx / mdist) * 0.35;
            a.y += (mdy / mdist) * 0.35;

            ctx.beginPath();
            ctx.moveTo(a.x, a.y);
            ctx.lineTo(pointerX, pointerY);
            ctx.strokeStyle = `rgba(0, 240, 255, ${(1 - mdist / 170) * 0.28})`;
            ctx.lineWidth = 0.9;
            ctx.stroke();
          }
        }

        const pulse = 1 + Math.sin(tick * 2 + a.phase) * 0.32;
        ctx.beginPath();
        ctx.arc(a.x, a.y, a.r * pulse, 0, Math.PI * 2);
        ctx.fillStyle = a.palette.fill;
        ctx.shadowColor = a.palette.glow;
        ctx.shadowBlur = 10;
        ctx.fill();
        ctx.shadowBlur = 0;

        for (let j = i + 1; j < nodes.length; j++) {
          const b = nodes[j];
          const dx = a.x - b.x;
          const dy = a.y - b.y;
          const dist = Math.hypot(dx, dy);
          if (dist < 145) {
            ctx.beginPath();
            ctx.moveTo(a.x, a.y);
            ctx.lineTo(b.x, b.y);
            ctx.strokeStyle = `rgba(0, 240, 255, ${(1 - dist / 145) * 0.18})`;
            ctx.lineWidth = 0.85;
            ctx.stroke();
          }
        }
      }

      rafId = requestAnimationFrame(draw);
    };

    rafId = requestAnimationFrame(draw);

    return () => {
      window.removeEventListener('resize', handleResize);
      window.removeEventListener('mousemove', handleMouseMove);
      window.removeEventListener('mouseleave', handleMouseLeave);
      if (rafId) cancelAnimationFrame(rafId);
    };
  });

  onDestroy(() => {
    if (rafId) cancelAnimationFrame(rafId);
  });
</script>

<div class="pointer-events-none fixed inset-0 z-0 overflow-hidden" aria-hidden="true">
  <!-- Drifting Cyber Grid -->
  <div class="cyber-bg-grid"></div>

  <!-- 3D Perspective Cyber Horizon Grid -->
  <div class="cyber-horizon-wrap">
    <div class="cyber-horizon-grid"></div>
  </div>

  <!-- Rotating Neon Geometric HUD Rings -->
  <div class="cyber-hud-ring cyber-hud-ring-a"></div>
  <div class="cyber-hud-ring cyber-hud-ring-b"></div>

  <!-- Ambient Floating Neon Aurora Orbs -->
  <div class="cyber-orb cyber-orb-cyan"></div>
  <div class="cyber-orb cyber-orb-magenta"></div>
  <div class="cyber-orb cyber-orb-lime"></div>
  <div class="cyber-orb cyber-orb-amber"></div>

  <!-- Moving Horizontal Radar Scanlines -->
  <div class="cyber-scanline"></div>
  <div class="cyber-scanline cyber-scanline-magenta"></div>

  <!-- Interactive Constellation & Data Rain Canvas -->
  <canvas bind:this={canvas} class="absolute inset-0 w-full h-full opacity-90"></canvas>
</div>

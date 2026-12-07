/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{html,js,svelte,ts}'],
  theme: {
    extend: {
      colors: {
        cyber: {
          void: '#07090F',
          panel: '#0E1320',
          elevated: '#161E31',
          cyan: '#00F0FF',
          magenta: '#FF2A85',
          lime: '#39FF14',
          amber: '#FFB800',
          text: '#E6F1FF',
          muted: '#7A88A8',
        },
      },
      fontFamily: {
        display: ['Rajdhani', 'Orbitron', 'sans-serif'],
        mono: ['JetBrains Mono', 'monospace'],
        sans: ['Inter', 'sans-serif'],
      },
      boxShadow: {
        'neon-cyan': '0 0 18px rgba(0, 240, 255, 0.35)',
        'neon-magenta': '0 0 18px rgba(255, 42, 133, 0.35)',
        'neon-lime': '0 0 15px rgba(57, 255, 20, 0.3)',
      },
    },
  },
  plugins: [],
};

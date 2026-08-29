/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        /*
         * Tema oscuro. `ink` sigue llamándose así pero ahora es texto claro
         * sobre superficies oscuras; el resto de nombres conserva su papel.
         */
        brand: {
          50: '#2a1512',
          100: '#3a1c18',
          200: '#5c2a23',
          300: '#8a3c31',
          400: '#d15a4a',
          500: '#ff6d5a',
          600: '#ff806f',
          700: '#ff9d8f',
          800: '#ffc0b6',
          900: '#ffdcd6',
        },
        // Violeta reservado para lo que todavía no está disponible (Plan Pro).
        accent: {
          50: '#1c1830',
          100: '#241f42',
          200: '#332b63',
          300: '#4b3f92',
          400: '#7a68d6',
          500: '#9b86f5',
          600: '#b3a2f8',
          700: '#c9befa',
          800: '#ded8fc',
          900: '#efeafe',
        },
        ink: {
          DEFAULT: '#f5f5f5',
          soft: '#a3a3a3',
          // #737373 (el de la paleta) da 4.1:1 sobre #0d0d0d y no llega a AA;
          // #808080 sube a 4.85:1 manteniendo el mismo papel visual.
          muted: '#808080',
        },
        surface: {
          DEFAULT: '#0d0d0d',
          soft: '#141414',
          panel: '#1a1a1a',
          sunken: '#202020',
          raised: '#242424',
          sidebar: '#111111',
        },
        line: {
          DEFAULT: '#2a2a2a',
          soft: '#232323',
          strong: '#3a3a3a',
        },
        mint: {
          50: '#122016',
          100: '#16301f',
          500: '#7ee787',
          600: '#93eb9b',
          700: '#aef0b4',
        },
        warn: {
          50: '#221a10',
          100: '#2e2415',
          500: '#ffb86b',
          600: '#ffc684',
        },
        danger: {
          50: '#241414',
          100: '#301a1a',
          500: '#ff6b6b',
          600: '#ff8585',
        },
      },
      fontFamily: {
        sans: [
          'Inter',
          'Geist',
          'ui-sans-serif',
          'system-ui',
          '-apple-system',
          'Segoe UI',
          'Roboto',
          'Helvetica Neue',
          'Arial',
          'sans-serif',
        ],
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Consolas', 'monospace'],
      },
      borderRadius: {
        // Aspecto técnico: nada excesivamente redondeado.
        DEFAULT: '8px',
        lg: '8px',
        xl: '10px',
        '2xl': '12px',
        '3xl': '16px',
        '4xl': '20px',
      },
      boxShadow: {
        // En oscuro la jerarquía la marcan los bordes, no las sombras.
        soft: '0 1px 2px rgba(0,0,0,.4)',
        lift: '0 1px 2px rgba(0,0,0,.4), 0 10px 24px -14px rgba(0,0,0,.8)',
        ring: '0 0 0 1px rgba(255,255,255,.04)',
        panel: '0 1px 3px rgba(0,0,0,.5), 0 18px 36px -26px rgba(0,0,0,.9)',
      },
      backgroundImage: {
        // Retícula sutil tipo lienzo de automatización.
        'grid-dots': 'radial-gradient(circle at 1px 1px, rgba(255,255,255,.05) 1px, transparent 0)',
      },
      backgroundSize: {
        'grid-dots': '22px 22px',
      },
      keyframes: {
        'fade-up': {
          from: { opacity: '0', transform: 'translateY(12px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        blink: {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '0' },
        },
        'pop-in': {
          '0%': { opacity: '0', transform: 'scale(.97)' },
          '100%': { opacity: '1', transform: 'scale(1)' },
        },
        'flow-dash': {
          to: { strokeDashoffset: '-16' },
        },
        'pulse-node': {
          '0%, 100%': { opacity: '.4' },
          '50%': { opacity: '1' },
        },
      },
      animation: {
        // Transiciones discretas: 150–250 ms.
        'fade-up': 'fade-up .25s cubic-bezier(.16,1,.3,1) both',
        blink: 'blink 1s step-end infinite',
        'pop-in': 'pop-in .18s cubic-bezier(.16,1,.3,1) both',
        'flow-dash': 'flow-dash 1.2s linear infinite',
        'pulse-node': 'pulse-node 2.4s ease-in-out infinite',
      },
    },
  },
  plugins: [],
}

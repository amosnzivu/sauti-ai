export default {
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', 'sans-serif']
      },
      colors: {
        ink: '#050505',
        field: '#f7f7f4',
        paper: '#ffffff',
        line: '#deded8',
        moss: '#006b54',
        clay: '#c43e2f',
        marigold: '#f2b705',
        lagoon: '#0057b8',
        plum: '#4b4b4b'
      },
      boxShadow: {
        panel: '0 12px 34px rgba(0, 0, 0, 0.08)'
      }
    }
  },
  plugins: []
};

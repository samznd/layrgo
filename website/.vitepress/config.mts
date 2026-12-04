import { defineConfig } from 'vitepress'

// Served from GitHub Pages at /layrgo/. Override with DOCS_BASE=/ for a custom
// domain or a local preview at the root.
const base = process.env.DOCS_BASE ?? '/layrgo/'

export default defineConfig({
  base,
  lang: 'en',
  title: 'Layrgo',
  description: 'AI builds it. You press go. Spec-driven development for AI coding agents, explained for people who don\'t write code.',
  cleanUrls: true,
  lastUpdated: true,

  head: [
    ['link', { rel: 'icon', href: `${base}favicon.ico` }],
    ['link', { rel: 'icon', type: 'image/svg+xml', href: `${base}icon.svg` }],
    ['meta', { property: 'og:image', content: `${base}social-preview.png` }],
    ['link', { rel: 'preconnect', href: 'https://fonts.googleapis.com' }],
    ['link', { rel: 'stylesheet', href: 'https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@500;700;800&display=swap' }],
  ],

  themeConfig: {
    logo: { light: '/logo-light.svg', dark: '/logo-dark.svg', alt: 'Layrgo' },
    siteTitle: false,

    nav: [
      { text: 'How it works', link: '/guide/how-it-works' },
      { text: 'Guided mode', link: '/guide/guided-mode' },
      { text: 'What works today', link: '/what-works-today' },
    ],

    sidebar: [
      {
        text: 'Start here',
        items: [
          { text: 'How it works', link: '/guide/how-it-works' },
          { text: 'Guided mode', link: '/guide/guided-mode' },
          { text: 'Getting started', link: '/guide/getting-started' },
        ],
      },
      {
        text: 'Status',
        items: [{ text: 'What works today', link: '/what-works-today' }],
      },
    ],

    socialLinks: [{ icon: 'github', link: 'https://github.com/samznd/layrgo' }],

    editLink: {
      pattern: 'https://github.com/samznd/layrgo/edit/master/website/:path',
      text: 'Suggest a change to this page',
    },

    footer: {
      message: 'MIT licensed',
      copyright: 'Layrgo',
    },

    search: { provider: 'local' },
  },
})

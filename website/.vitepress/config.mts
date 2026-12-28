import { defineConfig } from 'vitepress'

// Served from GitHub Pages at /layrgo/. Override with DOCS_BASE=/ for a custom
// domain or a local preview at the root.
const base = process.env.DOCS_BASE ?? '/layrgo/'

export default defineConfig({
  base,
  lang: 'en',
  title: 'Layrgo',
  description: 'Layrgo sets up software projects where the AI assistant asks before it builds. A guide for people who don\'t write code.',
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
      { text: 'How it works', link: '/guide/how-it-works', activeMatch: '/guide/' },
      { text: 'For developers', link: '/developers/', activeMatch: '/developers/' },
      { text: 'What works today', link: '/what-works-today' },
    ],

    sidebar: {
      '/developers/': [
        {
          text: 'For developers',
          items: [{ text: 'Overview', link: '/developers/' }],
        },
        {
          text: 'Making changes',
          items: [
            { text: 'Build a feature by hand', link: '/developers/build-a-feature' },
            { text: 'Small changes', link: '/developers/small-changes' },
            { text: 'Larger work', link: '/developers/larger-work' },
          ],
        },
        {
          text: 'Commands',
          items: [
            { text: 'layrgo init', link: '/developers/cli/init' },
            { text: 'layrgo update agents', link: '/developers/cli/update-agents' },
          ],
        },
        {
          text: 'Reference',
          items: [
            { text: 'The generated project', link: '/developers/project-layout' },
            { text: 'layrgo.yaml', link: '/developers/layrgo-yaml' },
            { text: 'The workflow', link: '/developers/sdd-workflow' },
          ],
        },
        {
          text: 'How-to',
          items: [
            { text: 'Recipes', link: '/developers/recipes' },
            { text: 'Upgrading a project', link: '/developers/upgrading' },
          ],
        },
        {
          text: 'Working with an agent',
          items: [{ text: 'Skills and agents', link: '/developers/skills-and-agents' }],
        },
      ],
      '/': [
        {
          text: 'Start here',
          items: [
            { text: 'How it works', link: '/guide/how-it-works' },
            { text: 'Guided mode', link: '/guide/guided-mode' },
            { text: 'Getting started', link: '/guide/getting-started' },
          ],
        },
        {
          text: 'More',
          items: [
            { text: 'What works today', link: '/what-works-today' },
            { text: 'For developers', link: '/developers/' },
          ],
        },
      ],
    },

    socialLinks: [{ icon: 'github', link: 'https://github.com/samznd/layrgo' }],

    editLink: {
      pattern: 'https://github.com/samznd/layrgo/edit/master/website/:path',
      text: 'Suggest a change to this page',
    },

    search: { provider: 'local' },
  },
})

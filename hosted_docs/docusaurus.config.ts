// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

const releaseVersion = (
  process.env.NEMOCUA_VERSION ||
  '__NEMOCUA_VERSION__'
).replace(/^v/, '');

const config = {
  title: 'NeMoCUA CLI',
  tagline: 'Computer control for agents',
  favicon: 'img/nemocua-logo.svg',

  url: process.env.NEMOCUA_DOCS_URL || 'https://nvidia.github.io',
  baseUrl: process.env.NEMOCUA_DOCS_BASE_URL || '/NemoCUA/',

  organizationName: 'NVIDIA',
  projectName: 'NemoCUA',
  customFields: {
    releaseVersion,
  },

  onBrokenLinks: 'throw',
  trailingSlash: true,
  markdown: {
    mermaid: true,
    hooks: {
      onBrokenMarkdownLinks: 'throw',
    },
  },

  themes: ['@docusaurus/theme-mermaid'],

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.ts',
          editUrl: undefined,
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      },
    ],
  ],

  themeConfig: {
    image: 'img/nemocua-logo.svg',
    navbar: {
      title: 'NeMoCUA CLI',
      logo: {
        alt: 'NeMoCUA CLI logo',
        src: 'img/nemocua-logo.svg',
      },
      items: [
        {to: '/docs/overview', label: 'Handbook', position: 'left'},
        {to: '/docs/quickstart', label: 'Quickstart', position: 'left'},
        {to: '/docs/docs/cli-reference', label: 'CLI Reference', position: 'left'},
        {href: 'https://github.com/NVIDIA/NemoCUA', label: 'GitHub', position: 'right'},
        {href: 'https://github.com/NVIDIA/NemoCUA/releases', label: 'Releases', position: 'right'},
      ],
    },
    footer: {
      style: 'light',
      links: [
        {
          title: 'Docs',
          items: [
            {label: 'Quickstart', to: '/docs/quickstart'},
            {label: 'Docs', to: '/docs/docs/'},
            {label: 'Architecture', to: '/docs/architecture'},
          ],
        },
        {
          title: 'Artifacts',
          items: [
            {label: 'GitHub Releases', href: 'https://github.com/NVIDIA/NemoCUA/releases'},
            {label: 'Installation and checksums', to: '/docs/quickstart/installation'},
            {label: 'Artifact authentication', to: '/docs/quickstart/access'},
          ],
        },
      ],
    },
    prism: {
      additionalLanguages: ['bash', 'toml', 'yaml', 'json'],
    },
  },
};

export default config;

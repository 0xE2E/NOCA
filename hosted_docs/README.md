# NeMoCUA CLI Docusaurus Docs

This directory contains the Docusaurus site validated by the documentation job in `.github/workflows/ci.yml`. Site publication is not configured in this branch.

## Local development

```bash
npm install
npm run start
```

## Production build

```bash
npm run build
npm run serve
```

The site URL is a placeholder pending GitHub migration:

```text
https://docs-migration-pending.invalid/nemocua-cli/
```

The GitHub Actions docs job builds the site but does not deploy it. Replace the `.invalid` site and installer URLs after migration. These placeholders are not download endpoints; CLI archives and checksums are packaged by `.github/workflows/release.yml`.

## URI resolver override

Addresses BDSA-2026-33753 (`uri-js`) and BDSA-2026-32596 (`fast-uri`).

The webpack loaders use Ajv 6, which depends on `uri-js` for schema URI handling. `uri-js` 4.4.1 has an [infinite-loop vulnerability](https://github.com/garycourt/uri-js/issues/105) and no fixed npm release. The `package.json` override aliases this transitive dependency to `fast-uri` 3.1.8, which provides the URI APIs Ajv uses. A separate override pins every direct `fast-uri` installation to 3.1.8, which fixes [inconsistent host case normalization](https://github.com/fastify/fast-uri/security/advisories/GHSA-hrr3-gc8f-f4qj). Keep the `uri-js` alias until the loader dependency chain no longer installs `uri-js` or a fixed upstream release is available.

## Brace pattern depth guard

Addresses BDSA-2026-33749 (`braces`).

The docs toolchain uses `braces` through `micromatch` and `chokidar`. Upstream `braces` 3.0.3 has a [stack overflow vulnerability](https://github.com/micromatch/braces/issues/70) and no fixed npm release. `vendor/braces` is a local fork with a 100-level nesting limit in its parser and AST walkers, based on [upstream pull request #72](https://github.com/micromatch/braces/pull/72). The direct development dependency and override make both transitive callers use this fork. Replace it with an upstream release once one is available and validated.

The separate transitive `brace-expansion` 1.x package is pinned to 1.1.21 to address [quadratic parsing](https://github.com/advisories/GHSA-q2hr-2g5m-vwhr) and [nested-group stack exhaustion](https://github.com/advisories/GHSA-qhr7-859c-m2p7).

## Image parser override

Addresses BDSA-2026-15685 (JXL/HEIF) and BDSA-2025-124305 (ICNS).

Docusaurus uses `image-size` to inspect local documentation images during the build. The override pins version 2.0.4, which fixes the [JXL/HEIF](https://github.com/advisories/GHSA-5p2g-fcmc-qvqq) and [ICNS](https://github.com/advisories/GHSA-w3rx-r6r6-pgpr) infinite-loop advisories. `check:image-size-parsers` verifies that the previously hanging inputs complete.

## React Server advisory

BDSA-2026-23494 ([CVE-2026-44907](https://github.com/advisories/GHSA-wx67-qw84-cm4g)) affects React Server Components packages and server function endpoints. This site uses React for static Docusaurus pages and does not install `react-server-dom-webpack`, `react-server-dom-parcel`, or `react-server-dom-turbopack`. The advisory does not apply to the current dependency graph. Reassess this when adding React Server Components or a framework that supports them.

## Security validation

The GitHub Actions documentation job runs a clean install, a zero-advisory npm audit, all three regression checks, and the production docs build. Additional dependency overrides preserve the same audited docs toolchain used by the original fixes. Compatible lockfile updates also clear findings in `baseline-browser-mapping`, `browserslist`, `dompurify`, `joi`, `nanoid`, and `postcss`.

Run the checks locally with Node.js 20 or newer:

```bash
npm ci
npm run audit:ci
npm run check:braces-depth
npm run check:fast-uri-host
npm run check:image-size-parsers
npm run build
```

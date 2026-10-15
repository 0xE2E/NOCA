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

## Architecture playground

From the repository root:

```bash
cd hosted_docs
npm ci
npm run build
npm run serve -- --host 127.0.0.1 --port 4174
```

Open **[the interactive explorer](http://127.0.0.1:4174/nemocua-cli/explorer/)**, or choose **Explorer** in the documentation navbar. Maps support pan, zoom, component drill-down and public CLI source links. Trace animates six curated flows; Playground illustrates native Full/Lite execution, approval decisions, explicit resume, optional input checks, component failures and proposed extensions. It does not run infrastructure or models.

GitHub README rendering cannot run the explorer's JavaScript. For this local trial, both the root README's static SVG preview and its "Try" link open `http://127.0.0.1:4174/nemocua-cli/explorer/` directly. Start the server above before opening either link. Before publishing, change both links to the hosted site's `/nemocua-cli/explorer/` URL. The current site base path is `/nemocua-cli/`; its publishing URL remains the placeholder described above. This integration does not deploy or enable GitHub Pages.

The explorer was reviewed on 2026-10-15 against public CLI commit `53dfa19d939fb5893ce228559fd4c3698693daef` and the available native-agent and service contracts. It describes source behavior, not the versions installed in a running sandbox. Native tasks use `tasks.sqlite3`; Lite uses `lite.sqlite3`. The snapshot does not automatically track `main`.

The Full playground illustrates an action that requires approval. Approve or deny saves a decision; **Resume task** continues the illustration. A denied call is skipped, not treated as proof that the whole task failed. Host-relayed MCP calls require host-owned approval even when native tools were pre-approved. Lite requests are supplied by an external reasoner and do not pass through the autonomous approval or inference loop.

The guardrail scenarios cover a user-text inference request: disabled, passed, blocked (403), or unavailable (503). The safety model is a separate direct endpoint. Input guardrails do not inspect model output, tool arguments/results, images or parser requests. For an unavailable check, the diagram stops before assuming a safety-model request occurred.

### Updating the explorer

The explorer is maintained in this repository under `hosted_docs/static/explorer/`.

- `index.html`: application shell.
- `app.js` and `style.css`: diagram interactions and appearance.
- `graph.js`: component relationships, ownership boundaries, diagram layouts, and simulation gates.
- `knowledge.json`: the single component-label catalog, current/legacy status, concise details, six trace flows, and public CLI source links pinned to a commit.

Review the native launcher/Lite adapters, MCP authorization/relay, router guardrails, sandbox image verification and service-link contracts before updating the data. Agent scheduling and storage, and service action contracts, need a separate source review; do not infer them from an old diagram. Keep private repository paths and revision metadata out of this public bundle. Update the date and public commit only after that review.

Edit those files directly. After changing the system diagram, regenerate both SVG previews and build the site from the repository root:

```bash
node hosted_docs/scripts/render-explorer-preview.mjs
npm --prefix hosted_docs run build
```

Keep the dataset limited to architecture metadata and public CLI source links. It must not contain embedded source code, internal repository URLs, internal branches and commits, or local paths. Agent and services components show their connections instead of internal files.

`npm run test:explorer` (from `hosted_docs/`) checks public assets and source paths, graph ownership/connections, native and legacy separation, approval/resume behavior, denial non-execution, guardrail outcomes, Lite independence, failure ordering, and matching generated SVG previews. These checks do not replace source review or deployed-runtime qualification. It runs automatically before every production build. The preview generator updates both `docs/architecture-explorer.svg` and `hosted_docs/static/img/architecture-explorer.svg`.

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

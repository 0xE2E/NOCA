# NeMoCUA CLI operator handbook

The default local preview uses Fern 5.168.0 with the layout, organization, shared NVIDIA theme configuration, and article-style overview from PR #30. The expanded CLI handbook remains in `docs/`; `docs/index.yml` controls the Fern navigation.

## Local preview

Use Node.js 22 or newer:

```bash
npm ci
npm start
```

Open `http://localhost:3000/nemocua`. Fern provides the sidebar, search, Latest selector, page tools, and contents rail. The preview downloads a runtime on first use and needs internet access. Stop it with Ctrl+C.

For the private shared NVIDIA theme, use `npx fern login` with an authorized account or provide `FERN_TOKEN` from your credential environment. Without access, local NVIDIA-color branding is used. Authentication is also required for checks against previously published redirect history.

## Demo media

The overview video is stored in Git LFS. After installing Git LFS, hydrate it from the repository root before previewing:

```bash
git lfs install --local
git lfs pull --include="hosted_docs/static/videos/nemocua.mp4"
```

## Validation and static publishing

```bash
npm run check:fern
npm run build
```

`build` runs Fern configuration/MDX/link validation and the retained static build. `npm run build:static` builds only Docusaurus for the existing GitHub Pages workflow; `npm run serve -- --host 127.0.0.1` previews that static output. `npm run start:static` opens the earlier static-site development view.

The Fern preview uses `/nemocua`; the existing static build keeps its configured Pages base path, defaulting to `/NemoCUA/`. The Pages workflow resolves its actual origin/base path during deployment. Fern's configured destination is reserved and is not published by these commands.

The dependency graph retains Docusaurus for that publisher and adds the same 11 Fern-related lockfile entries as PR #30. Versions of existing packages are unchanged. Scope and notices are recorded in `THIRD_PARTY_NOTICES.md` and `third_party/licenses/npm/FERN_NOTICES.md`.

## Fern automation

The workflows from PR #30 use the `nvidia` Fern organization and the pinned CLI version in `fern/fern.config.json`:

- `check-docs.yml` validates PRs, default-branch pushes, manual runs, and reusable calls from the publisher. It checks configuration, MDX, and strict links; authentication enables the published redirect-history check.
- `preview-docs.yml` publishes a preview and updates its URL comment for documentation PRs from this repository. Fork PRs are skipped.
- `staging-docs.yml` publishes a staging preview for default-branch documentation changes or a manual run on that branch.
- `publish-docs.yml` validates before publishing release and docs-only tags. Manual publication is restricted to the default branch or a tag and uses the `production` GitHub environment.

Publishing requires the repository's `FERN_TOKEN` for the NVIDIA organization. Configure the `production` environment's reviewers and branch/tag rules before using it. These workflows coexist with the retained Pages publisher; running local preview or build commands does not run them or publish documentation.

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

Run the checks locally with Node.js 22 or newer:

```bash
npm ci
npm run audit:ci
npm run check:braces-depth
npm run check:fast-uri-host
npm run check:image-size-parsers
npm run build
```

## Command-reference maintenance

The handbook describes the GitHub CLI implementation. Build the intended CLI revision and run:

```bash
python3 scripts/render_cli_reference.py --binary /absolute/path/to/nemocua
python3 scripts/render_cli_reference.py --binary /absolute/path/to/nemocua --check
```

The Go CI job checks this reference against the compiled binary. The generator includes reviewed runtime/implementation notes; help text alone is a syntax source. Keep semantic corrections in the generator rather than editing generated tables. See [Maintain documentation](docs/docs/maintaining.md) for workflow validation and hosting boundaries.

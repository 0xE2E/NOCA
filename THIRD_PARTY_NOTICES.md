# Third-party notices

NeMoCUA includes and uses third-party open-source software. Each component retains its own license terms; the NeMoCUA Apache License does not replace them.

The Go and npm inventories cover the current source manifests. Separate service and agent image collections describe the inspected release artifacts. Components installed from unpinned OS packages or container images require an inventory of the resolved release environment for each shipped build.

## Go runtime and modules

The GitHub release workflow selects Go 1.26.10. Its runtime and standard-library license, patent grant, and applicable third-party notices are retained under [third_party/licenses/go-stdlib/go1.26.10](third_party/licenses/go-stdlib/go1.26.10/). The minimum Go version in [go.mod](go.mod) is 1.26.1. A build with another toolchain needs the notices for that toolchain before distribution.

[THIRD_PARTY_DEPENDENCIES.csv](THIRD_PARTY_DEPENDENCIES.csv) lists all 70 modules declared in the current `go.mod`, at their selected versions. The CGO-disabled amd64/arm64 builds use 66 of them on Linux and 67 on macOS. `github.com/erikgeiser/coninput`, `github.com/inconshreveable/mousetrap`, and `github.com/mattn/go-localereader` are Windows-only dependencies retained in the module manifest; they are not compiled into these release targets. Upstream license, notice, and patent files are copied without changes under [third_party/licenses/go](third_party/licenses/go/). The pinned `go-localereader` source declares MIT in its README but has no separate license file; that README is retained as the declaration.

Gorilla WebSocket is pinned to upstream commit `e064f32e3674` (`v1.5.4-0.20250319132907-e064f32e3674`), which uses `crypto/rand` for frame mask keys. The latest tagged release, `v1.5.3`, still uses `math/rand`.

The native host MCP relay adds the official Go MCP SDK and a CGO-free SQLite driver. The MCP SDK is transitioning from MIT to Apache-2.0 for code; its root license retains both code licenses and the CC-BY-4.0 terms for documentation. SQLite and modernc dependencies retain their root licenses and incorporated-software notices, including public-domain SQLite, musl and other permissive code. The complete upstream notices are copied without changes, including references to optional packages that this CLI does not import.

## Vendored browser code

The VM dashboard embeds noVNC 1.6.0, based on upstream commit `a8dfd6a3ea3c74244f5ebdaa5a7f1023007a7820`, under `internal/vmdashboard/assets/vendor/novnc/`. noVNC uses MPL-2.0 and applicable BSD-2-Clause/BSD-3-Clause terms for incorporated code. Its pako library, regenerator-runtime, and Babel helpers use MIT. The corresponding license and attribution files are retained beside the vendored source and under [third_party/licenses/vendor](third_party/licenses/vendor/).

NeMoCUA modifies `lib/util/browser.js` to replace top-level `await` with asynchronous promise handling and generates `core/rfb.js` from the vendored `lib/` tree. Binary recipients can obtain the corresponding Source Code Form from the source archive for the matching NeMoCUA tag on [NVIDIA/NemoCUA Releases](https://github.com/NVIDIA/NemoCUA/releases), at the same vendored source path. Preserve this source availability and the upstream copyright headers when publishing.

## Documentation and separately installed components

The documentation dependency graph is pinned by [hosted_docs/package-lock.json](hosted_docs/package-lock.json). [THIRD_PARTY_NPM_DEPENDENCIES.csv](THIRD_PARTY_NPM_DEPENDENCIES.csv) records all non-root package paths, resolved versions, and license metadata, including nested copies, npm aliases, and the local `braces` link. The local `braces` package is version `3.0.4-nemocua.1`, a modified MIT-licensed dependency. The local `deepmerge` package is version `4.3.1-nemocua.1`, based on MIT-licensed upstream 4.3.1 with a prototype-poisoning fix; its changes are documented in `hosted_docs/vendor/deepmerge/README.md`, and its unchanged license is retained there as `license.txt` and under `third_party/licenses/vendor/deepmerge/LICENSE`. The braces license is retained in `hosted_docs/vendor/braces/LICENSE` and under `third_party/licenses/vendor/braces/`.

The local `minimatch` package is version `11.0.4-nemocua.1`, an NVIDIA-authored Apache-2.0 compatibility adapter. It exposes the callable CommonJS export required by `serve-handler` 6.1.7. It loads the unmodified registry package `minimatch` 11.0.4 through the `minimatch-upstream` alias. That upstream version and its `@isaacs/nonrecursive-glob-match` 1.0.3 dependency use BlueOak-1.0.0. Their license texts are retained under [third_party/licenses/npm](third_party/licenses/npm/), along with the MIT licenses and attributions for `brace-expansion` 5.0.12 and `balanced-match` 4.0.4. The adapter contains no copied matching code; see [its README](hosted_docs/vendor/minimatch/README.md).

Four packages omit `license` in the lock metadata: `eval` 0.1.8, `format` 0.2.2, `khroma` 2.1.0, and `require-like` 0.1.2. Their matching upstream license files or README declarations are retained under [third_party/licenses/npm](third_party/licenses/npm/). The inventory records their MIT declarations rather than treating absent metadata as an absent license. npm packages are not embedded in the CLI executable or bundled in its release archives; their code can be incorporated into the separately built documentation website.

The main inventory also lists OpenShell, Docker/Moby, Multipass, Cosign, AWS CLI, Python, NeMo Guardrails, sandbox image additions, VM desktop packages, and developer/CI tools. These are separately installed components, not code linked into the Go executable. Docker Desktop and other proprietary alternatives have their own terms; the Apache-2.0 entry for Docker applies only to the OSS Docker CLI/Moby engine.

NeMo Guardrails is pinned to `nemoguardrails[server]==0.24.1` in `examples/guardrails/Dockerfile`; its [upstream license](https://github.com/NVIDIA-NeMo/Guardrails/blob/v0.24.1/LICENSE.md) is Apache-2.0. The `python:3.12-slim` base tag does not pin a patch version or image digest. Python uses the [Python license and incorporated-software notices](https://docs.python.org/3.12/license.html). Cosign uses [Apache-2.0](https://github.com/sigstore/cosign/blob/main/LICENSE); AWS CLI uses [Apache-2.0](https://github.com/aws/aws-cli/blob/v2/LICENSE.txt).

For unpinned Linux packages, `Distribution-specific` means the exact license set must be read from the selected distribution's package metadata and installed copyright/license files, such as `/usr/share/doc/<package>/copyright` on Debian/Ubuntu. Meta-packages and desktop groups select multiple components with different licenses. Distribution aliases are listed separately where the provisioning script uses different package names. Do not substitute a single guessed license for a desktop group.

The OS base images, unpinned `httpx`/`websockets` installations, and Guardrails transitive Python dependencies need a resolved package inventory and notices for each shipped image. Agent images and signed service archives are separate NVIDIA products; their embedded dependencies and notices belong to their own release inventories. User-selected MCP servers and model providers also require their own dependency and terms review.

## Agent image v0.0.3

[third_party/licenses/agent_image/README.md](third_party/licenses/agent_image/README.md) records licenses and attributions for both Linux AMD64 and ARM64 images under `ghcr.io/nvidia/nemocua:v0.0.3`, pinned to image index `sha256:3a2f722881d25b443e6e1db3bb88225001f6df330b18c068e11e7c57d41f6dea`. Each platform has 100 Debian packages and 65 third-party Python distributions. The collection also retains pip vendoring notices, incorporated-code notices, publisher SBOMs, Rust source references, and the JPEG/FreeType acknowledgments.

The [package inventory](third_party/licenses/agent_image/DEPENDENCIES.csv) links each package to its notices. Copyright files, author lists, license and permission texts, and disclaimers are copied without changes. Three missing distribution license files are supplied from their exact upstream release tags. Publisher SBOM and source-lock records remain separate from installed-package evidence because they can include optional or build dependencies. Source delivery, applicable relinking conditions, and release approvals remain review tasks. The first-party agent application's outbound terms are not inferred from the CLI license.

## Services v0.1.0 binaries

[The full service package review](third_party/licenses/services/FULL_RELEASE_REVIEW.md) inventories the packages identified in all nine executables from the Linux ARM64, Linux x86-64, and Windows archives. [RELEASE_DEPENDENCIES.csv](third_party/licenses/services/RELEASE_DEPENDENCIES.csv) records 257 component/version entries. The retained collection includes Python and vendored package notices, native libraries, Rust components, compiler and packager runtimes, Unicode data, and Microsoft runtime terms. Supplemental Rust source-lock dependencies are listed separately from artifact-derived components.

Archive member hashes and module classification cover all inspected executable contents. Missing version metadata is recorded as `UNRESOLVED`, with a separate notice reference version. Open items include the SDK's absent license text, conflicting PyMsgBox license declarations, the Windows liblzma version/license, exact build and distribution-source records, and applicable source/relinking and redistribution conditions. This collection does not establish a fully verified build SBOM or release approval.

[third_party/licenses/services/README.md](third_party/licenses/services/README.md) records a targeted review of ten reported findings in the Linux ARM64, Linux x86-64, and Windows services v0.1.0 archives. It includes retained upstream notices, source provenance, archive and embedded-file hashes, proposed component/license corrections, and open review items. Service-scoped rows in the main dependency inventory describe these separate executables; they are not libraries linked into the Go CLI.

The inspected Google package is `google-api-core` 2.43.2 under Apache-2.0; the reported 2.43.1 wheel is also Apache-2.0. The observed native components include GCC's `libstdc++` runtime with its Runtime Library Exception, BSD-2-Clause LZ4, LGPL util-linux libraries at two different versions, and 0BSD `liblzma`. See the service record for the full component table and the limits of these corrections.

This collection does not establish OSRB approval or complete service compliance. The nine required OSRB bug IDs, exact distribution sources and patches, applicable source delivery and LGPL replacement/relinking rights, complete service SBOMs, and inclusion of notices in service archives remain open. Published service archives were not changed. Any changed service archive must pass the release checksum and signing process.

## Release packaging

The GitHub release workflow and GoReleaser template include `LICENSE`, `NOTICE`, this notice, both dependency inventories, their license sidecars, and the collected `third_party/licenses/` tree. Validate these files against the actual toolchain and built artifacts before publishing. NVIDIA's legal review and the separate image/service inventories remain required.

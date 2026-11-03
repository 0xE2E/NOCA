# Agent image licenses and attributions

This collection records third-party licenses and attributions for
`ghcr.io/nvidia/nemocua:v0.0.3` on `linux/amd64` and `linux/arm64`.

The inspected image index is:

```text
sha256:3a2f722881d25b443e6e1db3bb88225001f6df330b18c068e11e7c57d41f6dea
```

| Platform | Immutable image manifest |
| --- | --- |
| `linux/amd64` | `sha256:00331e96bb5bb4e9b6661a0c630e700330f5514b353f7f08a454b33e6104da81` |
| `linux/arm64` | `sha256:c00a5eab7257df9a7a6f6d6b1ff6d40751d1ae21f6fa680ce122cbbf831895c5` |

[IMAGE.json](IMAGE.json) records the platform manifests, image configuration
digests, layer identities, and inspection method. The registry manifests are
retained under `registry/`. Each image was inspected through a stopped-container
filesystem export. No container process or package build/install code was run.

## Inventories

| Record | Content |
| --- | --- |
| [SUMMARY.csv](SUMMARY.csv) | Combined summary of 189 package records and 283 Rust records: package, version, licenses, license file locations, and evidence scope. |
| [DEPENDENCIES.csv](DEPENDENCIES.csv) | 189 package/version and supplemental notice records, with platforms and notice paths. |
| [PACKAGES.json](PACKAGES.json) | Installed versions, metadata evidence, per-file Debian declarations, vendored-package identities, notice paths, and first-party scope. |
| [BUNDLED_COMPONENTS.json](BUNDLED_COMPONENTS.json) | Original publisher SBOM declarations, linked parent notices, Rust component evidence, and separate source references. |
| [RUST_COMPONENTS.csv](RUST_COMPONENTS.csv) | Rust crate and runtime notices, with the evidence scope for each record. |
| [COVERAGE.json](COVERAGE.json) | Package counts, native-object ownership and hashes, and the ensurepip wheel identities. |
| [LICENSE_SOURCES.json](LICENSE_SOURCES.json) | Provenance and hashes for 1,168 retained license, attribution, manifest, and evidence files. |
| [ATTRIBUTIONS.md](ATTRIBUTIONS.md) | Attribution guidance and the JPEG/FreeType acknowledgments. |

Summary file locations are relative to the repository root. Multiple paths use
semicolon separators. The `Scope` column marks source references and any
declaration-only evidence. Debian license labels retain their per-file scope.
Publisher-only optional component declarations remain in `BUNDLED_COMPONENTS.json`.

Each platform contains 100 installed Debian packages and 66 installed Python
distributions. One Python distribution is the NVIDIA application; the other 65
are third-party packages. The combined inventory has 102 Debian package/version
records because `grep` and `sshpass` have different Debian build revisions on
the two architectures.

The collection also covers pip's 18 vendored dependencies, OpenAI's vendored
`httpx_aiohttp` source, CPython 3.12.15, and OpenSSL 4.0.3 declared by the
cryptography wheel. That OpenSSL copy is separate from Debian's OpenSSL 3.5.7
packages. A supplemental Unicode data license is retained.

The 1,657 native objects have package owners: 829 in the AMD64 image and 828 in
the ARM64 image. These include ELF executables, libraries, Python extensions,
object files, and the Windows launcher templates shipped by pip's distlib copy.
There are no unowned native objects in the recorded coverage check.

## Notice files

`image_files/` retains the image's copyright, license, author, patent, NOTICE,
and SBOM files. `usr/share/common-licenses` texts and aliases are included.
Debian documentation links are resolved to their contents; original and resolved
paths remain in the provenance records. Identical files shared by both platforms
are stored once with both image origins recorded.

`embedded_wheels/` retains notices from the pip 25.0.1 wheel shipped by ensurepip.
`upstream/python/` supplies exact-version source notices, including notices for
pip's vendored copies. Their versions come from the image's `vendor.txt`, so a
vendored version remains separate from an independently installed version.

Three distributions omit a standalone license text from both their installed
files and the inspected PyPI archive. Their exact upstream release notices are
retained:

- dnspython 2.9.0: ISC license from `rthalley/dnspython`, tag `v2.9.0`.
- fastmcp-slim 4.1.4: Apache-2.0 license from `PrefectHQ/fastmcp`, tag `v4.1.4`.
- logfire-api 5.4.0: MIT license from `pydantic/logfire`, tag `v5.4.0`.

`upstream/rust/`, `upstream/rust-runtime/`, and `source_locks/` retain the
available Rust notices, in-tree copyright metadata, and matching dependency
locks. PyPI source hashes were checked against published metadata. Rust source
lock checksums were checked where available. Retained-file hashes identify the
copied bytes. Upstream text was not changed.

Six Rust crate archives omit license texts. Notices from their recorded upstream
Git revisions are retained with the archive's VCS metadata. The `vex-sdk` 0.27.1
source reference records a dirty VCS state; confirm its changes against the
recorded baseline. This is a source-reference entry, not an installed-package
finding.

## Evidence scope

Installed Debian and Python package records come from the image's package
metadata. Debian copyright labels are per-file source declarations; they must
not be read as a combined license expression for every binary from that source
project. Preserve the complete copyright files and their referenced common
license texts when assessing the applicable terms.

The embedded SBOMs declare 196 distinct component identities. These declarations
can include optional components and build dependencies. For example, Pillow's
publisher SBOM lists libimagequant and FriBidi; that declaration alone does not
prove that those libraries are linked into the shipped wheel. The actual native
files and their owners are recorded separately in `COVERAGE.json`.

Rust records distinguish 167 crate identities identified by publisher SBOMs or
compiled source markers, 112 additional source-lock references, and four
standard-library compiler commits. Source-lock references can include optional,
test, build, or other-target dependencies. They are not promoted to installed
runtime packages. The final static linker graph still requires build records.

The version of OpenAI's vendored `httpx_aiohttp` copy is not declared. Its BSD
notice is retained, and its version is recorded as `UNREPORTED`.

The first-party `nemocua-agent` 0.1.0 distribution has no license declaration in
its installed metadata. It is recorded separately. This collection does not
apply the CLI repository's Apache license to that application.

## Distribution review

Retain the applicable licenses, copyright notices, author credits, permission
notices, and disclaimers together. The publisher SBOM and source-reference
records help review incorporated code; they do not establish the exact linked
subset or provide release approval.

Matching sources and patches, applicable GPL/LGPL source delivery and relinking
information, and internal license approvals remain release review tasks.
NVIDIA-authored inventories and documentation have Apache-2.0 sidecars. Those
sidecars do not change the licenses of upstream files.

The existing CLI release process copies the complete `third_party` tree.
Include the applicable notices and source information through the agent image's
release process as well. This repository update does not change the inspected
registry image.

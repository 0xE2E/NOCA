# minimatch compatibility export

This package exposes minimatch 11.0.4's patched matcher as a callable CommonJS
export for serve-handler 6.1.7. It also preserves the upstream named exports.
The matching implementation comes from the pinned `minimatch-upstream` npm alias.

Versions before minimatch 11.0.1 are affected by globparts amplification
([GHSA-g3hv-75wg-m249](https://github.com/advisories/GHSA-g3hv-75wg-m249)).
serve-handler still pins minimatch 3 and calls its default export. Overriding
that dependency with the modern module directly would break glob matching.

The root package override routes serve-handler through this adapter. The
`minimatch-upstream` alias remains an independently installed and audited
registry dependency. No glob parsing or matching code is copied or modified.

The adapter is NVIDIA-authored Apache-2.0 code; see the repository `LICENSE`.
Upstream minimatch 11.0.4 uses BlueOak-1.0.0. Keep its license and those of its
dependencies when distributing them.

`npm run check:serve-handler-globs` verifies the resolved dependency, glob
matching, and static-server behavior. Remove this adapter when serve-handler
supports a patched minimatch release directly.

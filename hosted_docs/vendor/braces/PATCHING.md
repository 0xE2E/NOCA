# Local braces patch

This private package starts from the published `braces@3.0.3` npm package. Its
`lib/` files include the depth guard from
[micromatch/braces#72](https://github.com/micromatch/braces/pull/72), commit
`d0d575e55e74a4e0218e5248fafb79efc3e54ebb`. The package version
`3.0.4-nemocua.1` identifies this local fork; it is not an upstream release.

The parser rejects nesting beyond 100 braces or parentheses. The compile,
expand, and stringify walkers also limit caller-supplied ASTs to 100 levels.
The original MIT license is preserved in `LICENSE`.

When an upstream fix is released, replace this fork, remove the direct
dependency and override in `../../package.json`, and regenerate the lockfile and
run the docs security checks.

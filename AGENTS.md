# Agent notes

## Commits

Commits must be conventional: `type(scope): subject`. The commit-msg hook
requires a scope from `cog.toml`.

Scopes label domains; Cocogitto's package path allowlist in `cog.toml` gates
`v*` releases. Prefer `feat`/`fix` with product scopes when the binary or image
changes; prefer `chore`/`ci` for ops and meta.

| Segment | Scopes                                                                                        | Bumps `v*`?                                                                             |
| ------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| Product | `cmd`, `collector`, `config`, `exporter`, `httpapi`, `logging`, `unleashed`, `deps`, `docker` | Yes (when paths under `cmd/**`, `internal/**`, `Dockerfile`, `go.mod`, `go.sum` change) |
| Ops     | `chart`, `ci`, `mise`, `pre-commit`, `release`                                                | No                                                                                      |
| Meta    | `docs`, `version`                                                                             | No                                                                                      |

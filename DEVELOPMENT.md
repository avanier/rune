# Development

## Tooling

```bash
mise trust
mise install
```

Tools pinned in `mise.toml`: Go, golangci-lint, gofumpt, goimports, pre-commit,
cocogitto, Helm, node.

## Pre-commit

```bash
mise exec -- pre-commit install --install-hooks
```

```bash
mise run pre-commit
```

CI runs the same hooks on pull requests, limited to the diff against `main`
(`pre-commit run --from-ref origin/main --to-ref HEAD`).

## Local run

```bash
export RUNE_TARGET_URL=https://unleashed.example.local
export RUNE_TARGET_USERNAME=admin
export RUNE_TARGET_PASSWORD=secret
mise run run
```

## Quality gates

| Task       | Command               |
| ---------- | --------------------- |
| Test       | `mise run test`       |
| Vet        | `mise run vet`        |
| Lint       | `mise run lint`       |
| Chart lint | `mise run chart-lint` |
| Format     | `mise run fmt`        |
| Build      | `mise run build`      |
| Tidy       | `mise run tidy`       |

CI (`.github/workflows/ci.yml`) runs **pre-commit** (PRs), **chart-lint**,
**test**, and **vet**.

## Release notes (for maintainers)

Conventional commits and cocogitto drive `.github/workflows/release.yml`. Scopes
label domains; only product paths (`cmd/**`, `internal/**`, `Dockerfile`,
`go.mod`, `go.sum`) can trigger a `v*` bump. Chart, CI, docs, and tooling
commits do not release. See `AGENTS.md` for the product / ops / meta scope
table.

Each bump rewrites `charts/rune/Chart.yaml` `version` and `appVersion` to the
new semver; leave `image.tag` empty so the chart follows `appVersion`.

The version commit is pushed straight to `main`, which otherwise requires pull
requests. The workflow uses a write-enabled deploy key for this, stored in the
`RELEASE_DEPLOY_KEY` Actions secret; the `main` ruleset must list deploy keys as
a bypass actor.

```bash
mise run release   # dry-run next version
```

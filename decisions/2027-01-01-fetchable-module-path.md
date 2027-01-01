## Decision: The module path is `github.com/yo61/go-udap/v3`, for `go install`

The path changes from the bare `go-udap` so that
`go install github.com/yo61/go-udap/v3@latest` installs the CLI.

- Packages stay public, but semver covers only the CLI.
- It ships as `feat:`, not `feat!:`. The old path could not be fetched, so
  no published import breaks, and a `!` would release v4 from a `/v3` path.
- `--version` falls back to the module version Go records, because
  `go install` does not apply our linker stamp.
- `scripts/check-module-path.sh` (a prek hook, so CI runs it) fails when
  the path is behind the release major or an `-X` flag names another
  module. The linker ignores an `-X` for a package that does not exist.

## Context: #313 and #315

Links to pkg.go.dev/go-udap returned 404, and the README offered a
`go install` route that could not work. Go only fetches modules whose path
starts with a host name.

## Alternatives considered:

- Keep `go-udap` and only fix the links: leaves no `go install` route.
- `github.com/yo61/go-udap` without `/v3`: Go rejects v3 tags on it.
- Restart at v1 in a new repository, or move the module to another path:
  avoids the suffix now, but it returns with the next major version.
- Move packages under `internal/`: churn, and drops the Library API page.
- Require the path and release majors to be equal: blocks the PR that
  prepares the next major, since the manifest still has the old one.

## Reasoning: `go install` is the goal; library use is a side effect

No external importer was found, so the API gets no stability promise.

## Trade-offs accepted:

Each major release rewrites every import. Tags up to v3.0.3 declare
`module go-udap` and cannot be fetched.

## Supersedes: none

## Decision: Pin every `go install` / `go run` tool in CI and the Taskfile to an exact version

`govulncheck` (x/vuln v1.11.0) and `goimports` (x/tools v0.54.0) are
pinned in `.github/workflows/{security,ci}.yaml` and `Taskfile.yaml`.
`@latest` is not used for tools CI runs.

## Context: The Security workflow failed on main with no commit

The scheduled Security runs on 2026-12-10 and 2026-12-11 failed at
Upload SARIF ("stacks contains duplicate item"). The `@latest` install
looked like the cause because x/vuln v1.11.0 was published hours before
the first failure. That was wrong: v1.10.0 emits the same duplicate
stacks. The trigger was three new reachable stdlib advisories against
go 1.27.3 (GO-2026-7052, -7038, -6859). It showed that Actions were
SHA-pinned but tools installed inside `run:` steps were not, and that
neither Dependabot nor `jactionlint --online` sees those.

The same investigation found the vulnerability gate never fired:
`govulncheck -format sarif` exits 0 with findings, so the old
`continue-on-error` + re-fail step was dead. The gate is now a separate
text-mode `govulncheck ./...` run, which exits 3 on called symbols, and
the SARIF is passed through `jq '... .stacks |= unique'` before upload.

## Alternatives considered:

- Keep `@latest`: a new tool release can break main between commits,
  with nothing in the repo's history to bisect.
- Pin only govulncheck: leaves `goimports@latest` with the same exposure.
- A `tools.go` / `go tool` directive in go.mod so Dependabot's gomod
  ecosystem bumps the pins: adds x/vuln and x/tools to the module graph
  that govulncheck and Grype then scan, for two CI-only tools.

## Reasoning: Reproducibility over freshness for CI tools

A CI failure should come from a commit or from new advisory data, not
from a tool release. Pinning makes the tool version part of the diff.

## Trade-offs accepted:

Dependabot does not update these pins. Bumps are manual: check
`go list -m golang.org/x/vuln@latest golang.org/x/tools@latest` when
touching these files.

## Supersedes: none

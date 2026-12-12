# Quality Criteria — go-udap

Testable checks evaluated before marking a task complete. `blocking`
criteria must pass; `warning` criteria are surfaced but do not stop the
work. See the global CLAUDE.md "Quality Gate" section for how these are
promoted, pruned, and maintained.

---

## Category: CLI error UX

## Criteria:

    - No error surfaced to the user leaks Go internals: no "context
      deadline exceeded", "context canceled", struct dumps, or raw
      "%!v(...)" from a device-facing command.
    - Every user-facing error names the operation and, where relevant,
      the device MAC and the actionable value (e.g. the --timeout used).
    - Error phrasing lives in the CLI layer; the udap package stays
      UI-agnostic (returns wrapped errors, not user prose).

## Severity: blocking

## Source: issue #110; decision 2026-07-21-cli-timeout-error-layer

## Last triggered: 2026-07-21 (#110 — timeout messages leaked the
context wrap chain)

---

## Category: Exit-code contract

## Criteria:

    - Exit 0 only on success; 1 for operation failures; 2 for
      usage/validation errors. No other codes.
    - Every non-happy-path branch returns an *ExitError with the correct
      code, and a test asserts that code.
    - A test asserting a failure exit code also asserts which failure it
      is (message or error type), so it cannot pass because an earlier,
      unrelated check failed.

## Severity: blocking

## Source: CLAUDE.md "Output ... Exit codes: 0 success, 1 operation failure, 2 usage error" (flipped in #252)

## Last triggered: 2026-10-09 (#252 — cobra's own parse/validation
errors were untyped and fell through to the operation-failure code;
#245 — review found four error branches with no test asserting their
code; #246 — a new failure test asserted exit 1 without the cause)

Third criterion added 2026-10-09 (#252): the mutual-exclusion test
passed `eth0`, which macOS lacks, so it exited non-zero from interface
validation without reaching the flag conflict it was named for.

---

## Category: Test determinism

## Criteria:

    - Timeout / failure behaviour is exercised via mocksbr injection
      knobs (DropGetData, DropGetIP, FailOn, Unreachable), not via
      wall-clock races where a fast machine and a slow machine disagree.
    - New tests pass under `go test -race ./...`.
    - Tests assert behaviour (output, exit code, wire effect), not
      implementation details that a refactor would break.

## Severity: blocking

## Source: CLAUDE.md Testing standards; #110 (DropGetData added to avoid a timing-based test)

## Last triggered: 2026-07-21 (#110 — added DropGetData knob rather than a Slow-timing test)

---

## Category: Protocol correctness

## Criteria:

    - All UDAP wire fields are big-endian; TLV encode/decode round-trips.
    - New wire behaviour is checked against a Net::UDAP reference capture
      or an explicit citation, not assumed.

## Severity: blocking

## Source: CLAUDE.md "Key Protocol Details"; udap/getdata_response.go provenance note

## Last triggered: never

---

## Category: Cross-platform

## Criteria:

    - Platform-specific socket behaviour lives in socket_{unix,darwin,linux,windows}.go
      behind a shared signature; no build breaks on any target in
      `task build:all`.
    - Features that cannot work on a platform (e.g. --bind-interface on
      Windows) fail with an explicit "not supported" message, not a
      silent no-op.

## Severity: warning

## Source: CLAUDE.md "Cross-Platform Support"

## Last triggered: never

---

## Category: Supply-chain scan findings

## Criteria:

    - Every entry in docs/site/pnpm-workspace.yaml overrides names the
      advisory (or advisories) it mitigates and the version that fixes
      them. A package already listed there is a likely repeat offender,
      not a solved problem: `pkg@<X: ^X` is a floor, not a ceiling, and
      does nothing once X itself is found vulnerable. Always checked: the
      `pnpm-overrides-cite-advisory` prek hook fails on an override with
      no GHSA or CVE ID in the comment above it.
    - Before trusting a post-fix clean scan, the PRE-fix tree is scanned
      and the finding confirmed to reproduce, and `grype db status`
      matches the DB build the failing CI run logged. Grype scans with a
      stale DB and reports "No vulnerabilities found" after only a WARN,
      so a clean result on its own is not evidence.
    - govulncheck findings are verified with the toolchain pinned
      (`GOTOOLCHAIN=goX.Y.Z`), never the local default. CI installs the
      exact go.mod directive, so a newer local toolchain masks the
      alerts CI reports. Always checked: `task security` pins
      `GOTOOLCHAIN` to the directive.
    - When a stdlib alert is open in the Security tab, go.mod's go
      directive is moved to a release that fixes it.
    - Before merging a release-please PR, there are no open govulncheck
      alerts. goreleaser builds with `go-version-file: go.mod`, so a
      release cut while stdlib alerts are open ships binaries on the
      vulnerable stdlib even though CI is green.
    - Before overriding a transitive dep across a major version, both are
      checked: the vulnerable code exists in the major actually resolved
      (search the installed package for the functions the advisory names),
      and the forced major keeps the API the consumer calls. Advisory
      ranges like `< latest-fix` often sweep in old majors nobody tested;
      a false positive is dismissed with the evidence, not overridden.

## Severity: warning

## Source: PR #213 (fast-uri re-pin + Go 1.27.1); recurring across #115,
#129, #171, #179, #188, #241, #242, #269, #270

## Last triggered: 2026-12-11 (GO-2026-7052/-7038/-6859 against go
1.27.3; directive moved to 1.27.5; reproduced on main's tree with
`GOTOOLCHAIN=go1.27.3` before trusting the clean result). Previously
2026-11-03 (Dependabot alert #14 — GHSA-g3hv-75wg-m249
flagged minimatch@3.1.5, but the vulnerable code starts at 7.0.0, and a
^11 override would have broken serve-handler's `require('minimatch')()`
call; dismissed as inaccurate). Previously 2026-10-23 (#269 —
GO-2026-6809 against go 1.27.2, directive moved to 1.27.3, verified with
`GOTOOLCHAIN` pinned; #270 — three next 16.4.0 advisories, Grype
reproduced on the pre-fix lockfile before trusting the clean post-fix
scan)

---

## Category: Generated packaging

## Criteria:

    - A change to how the Homebrew cask is generated is verified by an
      actual `goreleaser release --snapshot` render, then `brew style
      --fix` and `brew style` over the rendered file — never by reading
      `.goreleaser.yaml` and reasoning about the output. GoReleaser
      templates every `homebrew_casks` string field, so literal `{{...}}`
      in a cask stanza fails the release unless escaped.
    - Any stanza the cask relies on is proven to *execute*, not merely to
      parse: install the cask, and confirm a deliberately broken variant
      fails. `brew style` passing says nothing about runtime.
    - Homebrew cask cops and DSL deprecations move independently of this
      repo. When a `brew` command warns about the cask, fix the generator
      in `.goreleaser.yaml` as well as the tap's checked-in copy —
      regenerating on the next release leaves the tap's daily sweep red
      until then.

## Severity: warning

## Source: decision 2026-09-05-cask-postflight-steps (postflight →
postflight_steps deprecation)

## Last triggered: 2026-09-05 (`postflight` deprecated; `brew style --fix`
could not autocorrect it, so the tap's daily sweep failed)

---

## Category: Documentation accuracy

## Criteria:

    - When a change alters behaviour that a page covering several
      commands also states (`docs/site/content/docs/reference/global-flags.mdx`,
      `CLAUDE.md`, `CONTEXT.md`), that page is updated in the same
      change. Check by searching the docs for the old behaviour's
      wording or value (e.g. `rg -n '\[\]' docs/site/content`), not only
      the pages of the commands touched.

## Severity: warning

## Source: #247 review — the per-command pages documented `{}` for an
empty `read`, but `global-flags.mdx` still said empty results give `[]`

## Last triggered: 2026-10-09 (#247)

---

## Category: Dev tooling fidelity

## Criteria:

    - A local tool that stands in for production (docs preview server,
      mocksbr, a fake transport) is checked against production's
      behaviour on the cases that matter, not only shown to run. For the
      docs preview, that means requesting the same URLs from the local
      server and from https://yo61.github.io/go-udap/ and comparing status
      codes, redirect targets and 404 handling.
    - Any known difference from production is written down (in the
      decision or the PR), not left for someone to rediscover.

## Severity: warning

## Source: PR #282 / decision 2026-11-03-docs-preview-go-fileserver —
`serve` served `/concepts` with 200 where Pages redirects to
`/concepts/`, so the preview could hide relative-link bugs

## Last triggered: 2026-11-03 (#282 — the comparison showed serve and
sirv-cli both skipped Pages' trailing-slash redirect)

---

## Category: CI gates and tool pinning

## Criteria:

    - A scanner step that gates CI is shown to exit non-zero on a tree
      with a known finding, not only to pass on a clean one. A gate whose
      tool exits 0 in the mode CI runs (govulncheck `-format sarif`) is
      dead even though the job looks wired up.
    - A tool installed inside a CI `run:` step or a Taskfile command is
      pinned to an exact version, not `@latest`. Dependabot and
      `jactionlint --online` only see `uses:` refs, so nothing else
      catches a floating install.

## Severity: warning

## Source: PR #300 / decision 2026-12-11-pin-go-install-tools — the
govulncheck gate never failed because SARIF mode exits 0, and
`govulncheck@latest` / `goimports@latest` floated outside every pin check

## Last triggered: 2026-12-11 (#300)

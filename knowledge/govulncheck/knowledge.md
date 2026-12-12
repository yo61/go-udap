# govulncheck: verified behaviour

Checked against golang.org/x/vuln v1.10.0 and v1.11.0 on 2026-12-11
(see #300). Re-check after a govulncheck upgrade.

- `-format sarif` (and `-format json`) exits 0 even with called
  findings. Only the default text mode exits 3. A CI gate must run text
  mode, or count results itself; SARIF exit status gates nothing.
- With called findings, SARIF output can repeat identical stacks within
  one result. upload-sarif rejects that as `stacks contains duplicate
  item`. Both versions do it; it shows up only when a finding is
  reachable, so a clean tree never exercises it.
- On a clean tree, each run still carries `results: []`, not null.
- Two releases landing on the same day as a CI break are not evidence of
  cause: rerun the old tool version against the old tree before blaming
  the new one.

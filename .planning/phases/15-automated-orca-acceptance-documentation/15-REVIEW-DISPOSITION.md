---
phase: 15
review: 15-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: fixed
    title: "Account level fallback fabricates `low` instead of using the model's advertised level"
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "The account fallback is only asserted against its own constant; no fixture validates the level contract"
  - id: WR-02
    severity: warning
    disposition: open
    title: "The \"explicit Electron fallback\" E2E cannot detect a broken disable flag"
  - id: WR-03
    severity: warning
    disposition: open
    title: "The `account:` family prefix is duplicated across packages"
  - id: IN-01
    severity: info
    disposition: open
    title: "README claims the release workflow is inert and has no `.goreleaser.yaml`"
  - id: IN-02
    severity: info
    disposition: open
    title: "macOS limitations are buried inside the Version floor paragraph"
  - id: IN-03
    severity: info
    disposition: open
    title: "Fixture shell scripts use Go `%q` as if it were POSIX shell quoting"
open: 5
total: 7
recorded: 2026-12-03T20:31:11.646Z
---

# Phase 15: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | fixed | 2e5ad62 — level resolved from the auth probe catalog; fabricated default removed |
| WR-01 | warning | fixed | 2e5ad62 — fallback table asserts default/first/omit from a seeded catalog |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

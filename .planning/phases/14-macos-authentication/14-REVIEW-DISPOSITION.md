---
phase: 14
review: 14-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: open
    title: "Keychain account derivation uses EvalSymlinks while the verified desktop formula is path.resolve"
  - id: WR-02
    severity: warning
    disposition: open
    title: "The Darwin Keychain probe duplicates the Linux prober instead of the planned shared generalization"
  - id: WR-03
    severity: warning
    disposition: open
    title: "The production Keychain exec seam (15 s bound) is never tested, and the plan's verify command is vacuous off Darwin"
  - id: WR-04
    severity: warning
    disposition: open
    title: "The 5 s probe bound races the documented one-time macOS Keychain approval/unlock prompt"
  - id: IN-01
    severity: info
    disposition: open
    title: "`DefaultSecretToolBin` is dead, and an empty binary path reports \"credentials path is empty\""
  - id: IN-02
    severity: info
    disposition: open
    title: "Phase artifacts name files that were never created/changed, so the phase scope cannot be resolved"
  - id: IN-03
    severity: info
    disposition: open
    title: "Probe treats any non-empty Keychain answer as usable, so a malformed key surfaces as \"no desktop login\""
open: 7
total: 7
recorded: 2026-12-03T20:12:39.736Z
---

# Phase 14: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| WR-04 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

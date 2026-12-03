---
phase: 12
review: 12-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: open
    title: "Invalid `.app` override is silently discarded and reported as \"no override configured\""
  - id: WR-02
    severity: warning
    disposition: open
    title: "Some inside-bundle override spellings fall through to the unvalidated explicit install"
  - id: WR-03
    severity: warning
    disposition: open
    title: "`Info.plist` is read without a regular-file guard — a FIFO blocks discovery indefinitely"
  - id: WR-04
    severity: warning
    disposition: open
    title: "Every phase-12 test is Darwin-tagged; the platform-neutral resolver is untested on the Linux gate"
  - id: WR-05
    severity: warning
    disposition: open
    title: "Plan-required coverage is missing — newest-bundle selection, Darwin probe order, and production app-dir wiring are unproven"
  - id: IN-01
    severity: info
    disposition: open
    title: "`scanMacApps` puts `$HOME` inside a `filepath.Glob` pattern"
  - id: IN-02
    severity: info
    disposition: open
    title: "`.app` override interception changes pre-existing Linux/Windows override behavior"
  - id: IN-03
    severity: info
    disposition: open
    title: "Stale/missing documentation around the new macOS layout"
open: 8
total: 8
recorded: 2026-12-03T19:17:57.368Z
---

# Phase 12: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| WR-04 | warning | open | - |
| WR-05 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

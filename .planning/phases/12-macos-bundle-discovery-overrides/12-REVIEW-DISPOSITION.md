---
phase: 12
review: 12-REVIEW.md
titles: json
findings:
  - id: WR-02
    severity: warning
    disposition: open
    title: "A symlink into a bundle without an `.app` component still maps to an unvalidated explicit install"
  - id: WR-06
    severity: warning
    disposition: open
    title: "FIFO `zcode-builtin.json` blocks `Discover` indefinitely via `describeRevision`"
  - id: IN-04
    severity: info
    disposition: open
    title: "Stale comments contradict the gap change"
  - id: IN-05
    severity: info
    disposition: open
    title: "The 4 MiB `Info.plist` cap has no test; the D4 coverage claim overstates verification"
  - id: IN-06
    severity: info
    disposition: open
    title: "The stat-then-open window still lets a swapped FIFO block the plist read"
  - id: WR-01
    severity: warning
    disposition: open
    title: "Invalid `.app` override is silently discarded and reported as \"no override configured\""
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
open: 12
total: 12
recorded: 2026-12-04T22:04:21.684Z
---

# Phase 12: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-02 | warning | open | - |
| WR-06 | warning | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |
| WR-01 | warning | open | - (not in the current review) |
| WR-03 | warning | open | - (not in the current review) |
| WR-04 | warning | open | - (not in the current review) |
| WR-05 | warning | open | - (not in the current review) |
| IN-01 | info | open | - (not in the current review) |
| IN-02 | info | open | - (not in the current review) |
| IN-03 | info | open | - (not in the current review) |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

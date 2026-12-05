---
phase: 11
review: 11-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: fixed
    title: "Version-stamp verification is vacuous — unstamped binaries pass the release gate"
  - id: WR-01
    severity: warning
    disposition: open
    title: "PR gate claims five CGO-free cross-builds but runs four — linux/amd64 is untested"
  - id: IN-01
    severity: info
    disposition: open
    title: "Dead symlink branch in resolveDist"
open: 2
total: 3
recorded: 2026-12-03T18:59:15.194Z
---

# Phase 11: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | fixed | 78635e5 — archive version now derived from the basename; exact stamp required |
| WR-01 | warning | open | - |
| IN-01 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

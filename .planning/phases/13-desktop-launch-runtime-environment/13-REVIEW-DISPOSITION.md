---
phase: 13
review: 13-REVIEW.md
titles: json
findings:
  - id: WR-01
    severity: warning
    disposition: open
    title: "Login-shell probe discards a valid PATH when exec's WaitDelay expires"
  - id: WR-02
    severity: warning
    disposition: open
    title: "`safeLoginShell` validates only the basename, so any executable named zsh/bash/sh is run"
  - id: WR-03
    severity: warning
    disposition: open
    title: "PATH extraction trusts the last non-empty line and ignores cap truncation"
  - id: WR-04
    severity: warning
    disposition: open
    title: "`TestMacAppSpawnContract` locks the fallback argv, not the shipping launcher"
  - id: WR-05
    severity: warning
    disposition: open
    title: "The Darwin host provider-platform mapping is never exercised by a test"
  - id: WR-06
    severity: warning
    disposition: open
    title: "`ProviderPlatformDir`'s Linux arm64 mapping is unwired and contradicts the Linux probe"
  - id: WR-07
    severity: warning
    disposition: open
    title: "`TestLoginShellRunnerDescendantStdout` can pass on a context timeout instead of the WaitDelay path"
  - id: IN-01
    severity: info
    disposition: open
    title: "\"Node not found on PATH\" warning also fires when the Node launcher was explicitly disabled"
  - id: IN-02
    severity: info
    disposition: open
    title: "`startSupervised` comment still describes the pre-Phase-13 spawn inputs"
  - id: IN-03
    severity: info
    disposition: open
    title: "`main.go` duplicates the `\"mac-app\"` layout literal"
  - id: IN-04
    severity: info
    disposition: open
    title: "`cappedWriter` duplicates the package's existing `cappedBuffer`"
open: 11
total: 11
recorded: 2026-12-03T19:58:30.973Z
---

# Phase 13: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| WR-04 | warning | open | - |
| WR-05 | warning | open | - |
| WR-06 | warning | open | - |
| WR-07 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.

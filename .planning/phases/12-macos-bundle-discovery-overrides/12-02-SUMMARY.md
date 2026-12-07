---
phase: 12-macos-bundle-discovery-overrides
plan: "02"
subsystem: discovery
tags: [go, darwin, macos, app-bundle, plist, discovery, override, tdd, gap-closure]
requires:
  - phase: 12-macos-bundle-discovery-overrides
    provides: 12-01 macOS bundle resolver, standard-location discovery, and override forms
  - phase: 11-darwin-build-test-release-gates
    provides: Darwin builds and cross-platform test gates
provides:
  - three-state reason-carrying override seam with terminal rejection
  - unsupported inside-bundle override spellings rejected with actionable reasons
  - special-file-safe, size-bounded Info.plist read
  - platform-neutral mac stage rules executed by the Linux gate
  - untagged bundle_test.go and a !windows bundle_unix_test.go companion
  - newest-selection, stage-row-order, macAppDirs, and Darwin probe-order coverage
affects: [12-macos-bundle-discovery-overrides, 13-desktop-launch-runtime-environment, MDISC-01, MDISC-02]
actuals:
  tokens: 19531
  tasks: 3
  commits: 4
plan_head_before: 61c9e96526f488d6293d7214a8a047cc0f39847e
plan_head_after: 392b69c6773996c528a7166a7780884ea551e731
tech-stack:
  added: []
  patterns:
    - "Three-state override seam: ok=true resolved; ok=false with reason = configured-but-rejected (terminal); ok=false without reason = absent"
    - "Configured override either wins or discovery fails loud — never a silent substitute"
    - "Untrusted plist read: stat -> IsRegular -> open -> descriptor re-check -> LimitReader + size cap"
    - "Untagged platform-neutral stage rules; darwin-tagged OS contact only"
key-files:
  created:
    - internal/supervisor/bundle_test.go
    - internal/supervisor/bundle_unix_test.go
    - internal/supervisor/discovery_mac_model.go
    - .planning/tdd/12-02-task1-red.json
  modified:
    - internal/supervisor/bundle.go
    - internal/supervisor/discover.go
    - internal/supervisor/discovery_darwin.go
    - internal/supervisor/discovery_linux.go
    - internal/supervisor/discovery_windows_model.go
    - internal/supervisor/discover_test.go
    - internal/supervisor/discover_mac_test.go
    - internal/supervisor/discovery_windows_test.go
    - internal/supervisor/e2e_test.go
    - internal/supervisor/bundle_internal_test.go
    - cmd/zcode-acp/main.go
    - test/realdesktop/apicycle_test.go
key-decisions:
  - "A configured-but-invalid override is terminal: Discover returns ErrNoInstall carrying only the override rejection row; no platform/builtin probes run and no other install is substituted."
  - "One mapper implementation: OverrideInstallContextReason carries the reason; OverrideInstallContext delegates and keeps its exported (Install, bool) signature."
  - "The terminal path emits only the override row (deliberate divergence from 12-PATTERNS.md's optional not-consulted rows): a rejected override is a configuration error, not a discovery-capacity report."
  - "A basename ending .app (or a path inside one) is a macOS bundle on every platform; the shape is unambiguous and a rejection now fails loud (IN-02, pinned by TestMacAppNamedDirectoryIsRejected)."
  - "macAppOverridePath absolutizes before matching, so CWD-relative .app/Contents/Contents-MacOS spellings resolve; unsupported inside-bundle spellings are rejected with the accepted forms."
  - "Info.plist is read only after a regular-file check and under a 4 MiB cap; a FIFO plist can never block discovery."
  - "probeMacApp, macAppDirs, scanMacApps, and dedupeStrings moved to untagged discovery_mac_model.go so the Linux gate executes the mac stage rules; discovery_darwin.go keeps only the Darwin wiring."
  - "scanMacApps uses os.ReadDir (never filepath.Glob), so a home path with [ ] * ? is scanned literally (IN-01)."
  - "The Windows gate runs the untagged Windows-safe bundle tests; POSIX-executable-bit and FIFO assertions live only in //go:build !windows."
requirements-completed: [MDISC-01, MDISC-02]
coverage:
  - id: D1
    description: "An invalid explicit .app override is terminal: ErrNoInstall with 'rejected override: <reason>' and no substituted install."
    requirement: MDISC-02
    verification:
      - kind: unit
        ref: "go test ./internal/supervisor -run 'TestRejectedMacOverrideIsTerminal|TestMacAppInvalidOverrideIsTerminal'"
        status: pass
    human_judgment: false
  - id: D2
    description: "The untagged bundle_test.go executes the plist-parser, resolver-rejection, override-path, scan, and standard-directory tests on the Linux gate."
    requirement: MDISC-01
    verification:
      - kind: unit
        ref: "go test ./internal/supervisor -run 'TestParsePlist|TestMacAppInstallRejections|TestMacAppOverridePath|TestScanMacApps|TestMacAppDirs|TestMacAppNamedDirectoryIsRejected'"
        status: pass
    human_judgment: false
  - id: D3
    description: "Newest-candidate selection and the mac stage row sequence are proven on the Linux gate; the full Darwin fixed-row order is proven by a Darwin test."
    requirement: MDISC-01
    verification:
      - kind: unit
        ref: "go test ./internal/supervisor -run 'TestMacAppNewestSelection|TestMacStageRowOrder'"
        status: pass
      - kind: unit
        ref: "internal/supervisor/discover_mac_test.go#TestMacProbeOrder (Darwin gate; darwin vet/build green)"
        status: pass
    human_judgment: false
  - id: D4
    description: "A FIFO Contents/Info.plist is rejected as a non-regular file without blocking discovery; reads are capped at 4 MiB."
    requirement: MDISC-01
    verification:
      - kind: unit
        ref: "go test ./internal/supervisor -run TestReadBundleInfoRejectsFIFO"
        status: pass
    human_judgment: false
  - id: D5
    description: "Unsupported inside-bundle spellings (Contents/MacOS directory, CWD-relative forms) resolve correctly or are rejected with a reason naming the accepted forms."
    requirement: MDISC-02
    verification:
      - kind: unit
        ref: "go test ./internal/supervisor -run 'TestMacAppOverrideForms|TestMacAppOverridePath'"
        status: pass
    human_judgment: false
  - id: D6
    description: "Install.Layout, the Discover stage comment, OverrideInstall docs, and both --app-server help strings describe the implemented macOS surface."
    requirement: MDISC-02
    verification:
      - kind: other
        ref: "code inspection: internal/supervisor/discover.go comments + cmd/zcode-acp/main.go help strings; mise run ci green"
        status: pass
    human_judgment: false
duration: 16min
completed: 2026-12-05
status: complete
---

# Phase 12 Plan 02: macOS Bundle Discovery & Overrides Gap Closure Summary

**An invalid explicit `.app` override now fails discovery loud with its validation reason instead of silently starting another bundle, the Info.plist read is FIFO-safe and size-bounded, and the platform-neutral bundle/mac-stage tests execute in the Linux gate while Windows stays green.**

## Performance

- **Duration:** 16 min (2026-12-04T21:28:32Z -> 2026-12-04T21:44:52Z)
- **Tasks:** 3/3
- **Commits:** 4 (1 RED + 3 task commits)
- **Files touched:** 15 (12 source/test + 1 TDD evidence; 3 new files)

## Accomplishments

- Gap 1 closed: `Probers.Override` is `func() (Install, string, bool)`; `probeOverride` records `rejected override: <reason>`; `Discover` returns `ErrNoInstall` immediately after a rejected override, so a valid on-disk install can never replace a configured override.
- Gap 2 closed: `internal/supervisor/bundle_test.go` exists untagged (parser, override-path, Windows-safe rejection, scan, `macAppDirs` tests) and `bundle_unix_test.go` holds the executable-bit/FIFO assertions; the Linux required gate now executes them.
- WR-02 closed: `macAppOverridePath` absolutizes, recognizes CWD-relative spellings, and rejects unsupported inside-bundle spellings (for example the `Contents/MacOS` directory) with a reason naming the accepted forms.
- WR-03 closed: `readBundleInfo` stats before opening, rejects non-regular files, re-checks the opened descriptor, caps the read at 4 MiB; a FIFO plist returns `not a regular file` without blocking.
- WR-05 closed: newest selection (both candidate orders), mac stage row order, and `macAppDirs` wiring are asserted on the Linux gate; `TestMacProbeOrder` asserts the Darwin fixed-row order and candidate contiguity.
- IN-01 closed: `scanMacApps` uses `os.ReadDir`; no `filepath.Glob` remains in `discovery_darwin.go`.
- IN-02 and IN-03 closed: the cross-platform `.app` interception is documented and pinned; `Install.Layout`, the Discover stage comment, `OverrideInstall` docs, and both `--app-server` help strings match the implementation.
- Every seam site migrated: Linux/Darwin/Windows test stubs, E2E, the `realdesktop` manual tier, and production `main.go`.

## Task Commits

Each task was committed atomically (Task 1 is a RED/GREEN pair):

1. **Task 1 RED: failing terminal-override test** - `e3a90ee` (test)
2. **Task 1 GREEN: reason-carrying override seam, terminal Discover** - `76a3688` (feat)
3. **Task 2: inside-bundle rejection + untagged bundle tests** - `d0f8a20` (feat)
4. **Task 3: plist guard + mac stage rules on the Linux gate** - `392b69c` (feat)

**Plan metadata:** final docs commit created after this SUMMARY.

## Gate Evidence

| Gate | Command | Result |
|------|---------|--------|
| Task 1 | `go test -race -v ./internal/supervisor -run 'TestRejectedMacOverrideIsTerminal\|TestOverrideInstall\|TestOverrideProbe\|TestDiscover'` | PASS (1 named test + all Discover*/TestOverrideInstall arms) |
| Task 1 cross-platform | Darwin arm64 vet, Windows amd64 vet, `go vet -tags realdesktop ./test/realdesktop` | PASS |
| Task 2 | 8 named top-level tests | PASS (8/8 PASS lines) |
| Task 3 | 7 named top-level tests | PASS (7/7 PASS lines) |
| Package | `go test -race -count=1 ./internal/supervisor` | PASS |
| Builds | `go build ./...`, Darwin arm64/amd64 `go build ./...` | PASS |
| Vet | Windows + Darwin `go vet ./internal/supervisor`; `go vet -tags realdesktop ./test/realdesktop` | PASS |
| Lint | `golangci-lint run ./internal/supervisor/... ./cmd/zcode-acp/...` | 0 issues |
| Full CI | `mise run ci` (build, vet, lint, test, test-experiments, secret-scan, check-docs) | PASS (all packages green; test-experiments 47 pass / 1 expected skip) |

### Recorded baselines

| Baseline | HEAD before | Expected | Observed |
|----------|-------------|----------|----------|
| `OverrideInstallContextReason` in `discover.go` (comments excluded) | 0 | >= 1 | 2 (definition + delegate call) |
| `maxInfoPlistBytes` in `bundle.go` (comments excluded) | 0 | >= 1 | 2 (constant + call) |
| `filepath.Glob` in `discovery_darwin.go` | 1 | 0 | 0 |

## Files Created/Modified

- `internal/supervisor/discover.go` - three-state override seam, terminal rejection, `OverrideInstallContextReason`, IN-02 doc, `mac-app` layout/comment updates, shared `probeNotConsulted`.
- `internal/supervisor/bundle.go` - inside-bundle rejection (`enclosingMacApp`), stat-before-open + 4 MiB bounded plist read, corrected coverage header.
- `internal/supervisor/discovery_mac_model.go` (new) - `probeMacApp`, `macAppDirs`, `os.ReadDir`-based `scanMacApps`, `dedupeStrings`, row constants.
- `internal/supervisor/discovery_darwin.go` - Darwin wiring only (`probeInstallStage`, `defaultMacApps`, provider/platform facts).
- `internal/supervisor/bundle_test.go` (new) - untagged parser, override-path, Windows-safe rejection, `.app`-named-directory, `macAppDirs`, and relocated `TestScanMacApps`.
- `internal/supervisor/bundle_unix_test.go` (new) - executable-bit resolver tests, extended override forms, FIFO regression, newest selection, stage row order.
- `internal/supervisor/bundle_internal_test.go` - slimmed to the Darwin-only plutil/context test.
- `internal/supervisor/discover_test.go` - `TestRejectedMacOverrideIsTerminal` (Linux gate) and seam stubs.
- `internal/supervisor/discover_mac_test.go` - terminal Darwin regression, `TestMacProbeOrder`, version-parameterized fixture, relocated forms test removed.
- `internal/supervisor/discovery_windows_test.go`, `internal/supervisor/e2e_test.go` - three-value seam stubs.
- `cmd/zcode-acp/main.go` - production reason-carrying override wiring and macOS `--app-server` help.
- `test/realdesktop/apicycle_test.go` - manual-tier closure now calls `OverrideInstallContextReason` and reports the real rejection reason.
- `.planning/tdd/12-02-task1-red.json` - RED evidence record.

## TDD Gate Compliance

The plan frontmatter is `type: execute`, so the plan-level `type: tdd` gate does not apply. Task-level TDD was followed:

- **Task 1** (`tdd="true"`, tracer): RED commit `e3a90ee` added `TestRejectedMacOverrideIsTerminal`; the persisted record `.planning/tdd/12-02-task1-red.json` verified `RED_EVIDENCE_OK / target_test_failed` with semantic assessment (Discover returned nil because the old two-value seam discarded `macAppInstall`'s reason). GREEN `76a3688` made it pass under `-race`.
- **Tasks 2 and 3**: tests and implementation landed in one `feat` commit per task. A RED-first commit was not possible for the signature/placement changes: the new `(appPath, reason, matched)` triple, `macAppDirs`, `readRegularFileBounded`, and the `scanMacApps` move across build tags cannot compile against HEAD, so the record would be `build_failure` (INVALID_RED) rather than a genuine assertion failure. The plan gates these tasks by positive top-level PASS counts (8 and 7), both observed. Existing behavior moved into the new files (parser, resolver, forms) is covered by those same gates.

## Decisions Made

- A configured-but-invalid override is terminal; the terminal path lists only the `override` rejection row (documented divergence from 12-PATTERNS.md's optional not-consulted rows).
- Single mapper implementation (`OverrideInstallContextReason`) with `OverrideInstallContext` delegating, so the exported no-reason surface cannot drift.
- `.app` interception stays platform-neutral and is now documented and pinned (IN-02).
- The mac stage rules moved to an untagged model file; the real OS contact (`plutil`, default dirs) stays Darwin-gated.
- Shared `probeNotConsulted` constant keeps the diagnostics vocabulary single-sourced across Linux/Windows/macOS stages.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Shared diagnostics constant to keep the strict lint gate green**
- **Found during:** Task 3 (full lint after moving `probeMacApp` untagged)
- **Issue:** Moving `probeMacApp` into an untagged file made `"not consulted; an earlier probe resolved the install"` a third occurrence in the package; `goconst` (linters.default: all) failed `mise run lint`.
- **Fix:** Added `probeNotConsulted` in `discover.go` and replaced the literal in `discover_linux.go`, `discovery_windows_model.go`, and `discovery_mac_model.go`.
- **Files modified:** `internal/supervisor/discover.go`, `internal/supervisor/discover_linux.go`, `internal/supervisor/discovery_windows_model.go`, `internal/supervisor/discovery_mac_model.go`
- **Verification:** `golangci-lint run` 0 issues; `mise run ci` green.
- **Committed in:** `392b69c` (part of Task 3)

**2. [Rule 3 - Blocking] Static sentinel for the plist size cap**
- **Found during:** Task 3 (lint)
- **Issue:** `err113` rejects dynamic `fmt.Errorf` errors; the size-cap error had no static sentinel.
- **Fix:** Added `errInfoPlistTooLarge` and wrapped it: `<path>: bundle Info.plist exceeds the size cap (4194304 bytes max)`.
- **Files modified:** `internal/supervisor/bundle.go`
- **Verification:** lint 0 issues; FIFO test and full suite green.
- **Committed in:** `392b69c` (part of Task 3)

**3. [Rule 1 - Bug] Gofmt on a migrated Windows stub**
- **Found during:** Task 1 (after the multiline stub edit)
- **Issue:** `gofmt -l` flagged `discovery_windows_test.go`.
- **Fix:** `gofmt -w`.
- **Files modified:** `internal/supervisor/discovery_windows_test.go`
- **Verification:** `gofmt -l` clean; Windows vet green.
- **Committed in:** `76a3688` (part of Task 1 GREEN)

### Plan-documented divergence

- The terminal rejection emits only the `override` row and deliberately does not add "not consulted" rows for the skipped platform/builtin stages (the plan's Task 1 action records this divergence from 12-PATTERNS.md; a rejected override is a configuration error, not a discovery-capacity report).

---

**Total deviations:** 3 auto-fixed (2 blocking, 1 bug) plus 1 plan-documented divergence.
**Impact on plan:** No scope creep; the two lint fixes were forced by the repo's strict `linters.default: all` gate on the newly untagged code.

## Issues Encountered

- `TestMacAppNamedDirectoryIsRejected` initially asserted the third `OverrideInstallContextReason` return as "matched"; that return is `ok/resolved`. The rejection arm now asserts `ok == false` plus a reason naming `Info.plist` — the observable outcome is equivalent and does not depend on an unexported flag.
- The first Task 3 commit omitted `discover_linux.go` because the staging pathspec mistyped the filename; the commit was amended (local, unpushed) to include it, so Task 3 remains one atomic commit (`392b69c`).

## Threat Flags

None — no new network endpoint, auth path, or trust-boundary surface. The plan's T-12-05/06/07 mitigations are implemented (bounded plist read, inside-bundle rejection, terminal override) and covered by tests; zero new dependencies (`go.mod`/`go.sum` unchanged).

## Known Stubs

None.

## Next Phase Readiness

- Both blocking gaps from `12-VERIFICATION.md` are closed with named tests and recorded gate evidence; the two EDGE-PROBE items the plan flagged (equal-version tie-break; a symlink pointing at a file inside a bundle without an `.app` path component) remain unresolvable by this plan and stay flagged for the verifier.
- Darwin, Windows, Linux, and the `realdesktop` manual tier all compile; existing Linux directory/AppImage/binary override behavior is unchanged (the full Linux override matrix passes untouched).
- No blockers for re-verification.

## Self-Check: PASSED

- `internal/supervisor/bundle_test.go` — FOUND
- `internal/supervisor/bundle_unix_test.go` — FOUND
- `internal/supervisor/discovery_mac_model.go` — FOUND
- `.planning/tdd/12-02-task1-red.json` — FOUND
- Commits `e3a90ee`, `76a3688`, `d0f8a20`, `392b69c` — FOUND (ancestors of HEAD)
- `go test -race -count=1 ./internal/supervisor` — PASS
- `mise run ci` — PASS

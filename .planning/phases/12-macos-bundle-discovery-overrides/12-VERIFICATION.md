---
phase: 12-macos-bundle-discovery-overrides
verified: 2026-12-05T08:13:48Z
status: passed
score: 13/13 must-haves verified
covered_files: [".planning/phases/12-macos-bundle-discovery-overrides/12-01-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-01-SUMMARY.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-SUMMARY.md", ".planning/tdd/12-02-task1-red.json", "cmd/zcode-acp/main.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/discovery_windows_model.go", "internal/supervisor/discovery_windows_test.go", "internal/supervisor/e2e_test.go", "test/realdesktop/apicycle_test.go"]
covered_digest: "v4:sha256:1a89bedf39b159677418dd229cb890014fd30bf9d6f25fb1314871c11da20458"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 13/13
  gaps_closed: []
  gaps_remaining: []
  regressions: []
advisory:
  - finding: "A FIFO `zcode-builtin.json` blocks `describeRevision` (and therefore `Discover`) via an unbounded `os.ReadFile` at the bundled/runtime builtin admissions"
    category: security
    reason: "Pre-existing discovery hardening gap, not a regression: `internal/supervisor/discover.go` is unchanged since the prior verified timestamp and the behavior predates the 12-02 gap round. Outside the MDISC-01/MDISC-02 contract, which hardens `Contents/Info.plist` only. Reproduced on this pass with a `go test -overlay` test: `describeRevision` on a `syscall.Mkfifo` path did not return within 2 s. Recommend a follow-up using `readRegularFileBounded` + regular-file admission for the provider table."
    evidence_status: "reproduced via go test -overlay (FIFO blocked >2s); pre-existing, outside phase contract"
  - finding: "A symlink into a bundle without an `.app` path component maps to the generic explicit install shape"
    category: other
    reason: "Explicitly out of 12-02 scope (backstop must-have T10: 'not re-locked by this plan'). Already recorded as a known limitation in the prior verification; `bundle.go` and `discover.go` are unchanged since the prior verified timestamp. Outside the documented accepted override spellings."
    evidence_status: "code unchanged since prior verification; prior direct observation stands"
  - finding: "Stale comments: `Discover` says every probe appends a row although a rejected override is terminal; `bundle_test.go`'s header still says the scan test lives in `bundle_internal_test.go`"
    category: other
    reason: "Documentation-only inconsistency in unchanged code. Does not affect behavior or the phase goal; recommend a comment fix in a follow-up."
    evidence_status: "code inspection (IN-04)"
  - finding: "The 4 MiB `Info.plist` cap has no in-repo test (the 12-02 D4 claim overstates unit coverage)"
    category: other
    reason: "Code is correct and the behavior was independently re-observed this pass with a `go test -overlay` test asserting `errInfoPlistTooLarge`; only the committed-test coverage claim is inaccurate. Recommend adding the cap regression test."
    evidence_status: "overlay observed cap rejection at 4194304+1 bytes"
  - finding: "`readRegularFileBounded` stats by path then opens by path, so a racing replacement with a FIFO between stat and open can still block"
    category: security
    reason: "Residual TOCTOU hardening note (IN-06) in the new guard. Low likelihood (requires write access to the bundle directory and precise timing); no deterministic exploit test. Accepting the residual race is a valid documented alternative."
    evidence_status: "none provided (code inspection)"
---

# Phase 12: macOS Bundle Discovery & Overrides Verification Report

**Phase Goal:** Users can point the bridge at a standard or explicit ZCode Desktop `.app` installation and receive a validated, versioned backend selection.
**Verified:** 2026-12-05T08:13:48Z
**Status:** passed
**Re-verification:** Yes — after later commits `78635e5` (verify-release) and `2e5ad62` (text-task reasoning-level fallback) touched a covered file, `cmd/zcode-acp/main.go`

## Goal Achievement

The phase goal is still achieved on the current tree. The only covered file changed since the previous 13/13 pass is `cmd/zcode-acp/main.go`, and its diff contains only the text-task reasoning-level fallback (`accountProviderPrefix` comment, `textRequest` signature, `front.AdvertisedReasoningLevel` selection). The bundle-discovery surface is byte-identical: the production override closure still calls `supervisor.OverrideInstallContextReason` (`main.go:1388-1391`), and both `--app-server` help strings still name the macOS `.app` / `Contents` / `Contents/MacOS/<executable>` forms (`main.go:125-127`, `main.go:325-327`). Commit `78635e5` touches only `cmd/verify-release`. No supervisor source changed, and every phase-12 truth was re-checked against the current tree rather than copied from the prior report.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | Roadmap SC1; 12-01 T1+T2; 12-02 T6 | Discovery finds a valid `ZCode.app` in `/Applications` and `$HOME/Applications` and reports the `Info.plist` version. | ✓ VERIFIED | `macAppDirs(home)` returns exactly `["/Applications", <home>/Applications]` (only `/Applications` for an empty home) — `discovery_mac_model.go:98-105`; `scanMacApps` finds `ZCode*.app` dirs via `os.ReadDir` — `:110-140`; `defaultMacApps` composes them and `DefaultProbers` wires the seam — `discovery_darwin.go:25-46`; `probeMacApp` validates with `macAppInstall` and selects the newest — `discovery_mac_model.go:28-75`; version comes from `CFBundleShortVersionString` with `CFBundleVersion` fallback — `bundle.go:77-122` (version branch) and the parser. `TestMacAppDirs`, `TestScanMacApps`, `TestMacAppNewestSelection`, `TestMacAppInstall`, `TestParsePlist` PASS on the Linux gate; the Darwin end-to-end `TestMacAppDiscovery` compiles into the darwin/arm64 test binary (not executable on this Linux host). |
| 2 | Roadmap SC2; 12-01 T3 | Incomplete or invalid discovered bundles are rejected with actionable diagnostics, never selected. | ✓ VERIFIED | Candidate rows read `miss: <app>: <reason naming path/key>` — `discovery_mac_model.go:48-53`; `TestMacAppInstallRejections` (untagged) covers missing/malformed plist, missing key/file, traversal, non-bundle; `TestMacStageRowOrder` asserts the invalid row names `zcode-builtin.json`; `TestMacAppDiscoveryRejectsInvalid` (Darwin, compiled) asserts `ErrNoInstall` plus the actionable row. All PASS on the Linux gate. |
| 3 | Roadmap SC4; 12-01 T4 | A macOS `.app` selection never invokes AppImage mounting or requires FUSE. | ✓ VERIFIED | `macAppInstall` returns an Install with no `AppImage` field set (`bundle.go:113-122`); `Install.RequiresMount()` is `AppImage != "" && Root == ""` (`discover.go:84-86`); `TestMacAppInstall` asserts `RequiresMount() == false`; `acquireMount` passes a non-packed install through (`main.go:1326-1339`); Darwin `PrepareMount` refuses every mount with `ErrAppImageUnsupported` (`mount_darwin.go:47-50`). |
| 4 | Roadmap SC3; 12-01 T5; 12-02 T3 | `--app-server` accepts absolute and CWD-relative `.app`, `Contents`, and `Contents/MacOS/<executable>` spellings; an unsupported inside-bundle spelling is rejected with a reason naming the accepted forms. | ✓ VERIFIED | `macAppOverridePath` absolutizes/cleans before matching, recognizes the three shapes, and returns `matched=true` with a reason for any other path inside a bundle (`bundle.go:240-279`); `TestMacAppOverridePath` (untagged) covers absolute + CWD-relative + `Contents/MacOS` directory + unrelated + empty; `TestMacAppOverrideForms` (`!windows`) asserts identical `Install` for all supported forms and reason-on-rejection. All PASS on the Linux gate. Both `--app-server` help strings still document the forms (`main.go:125-127`, `:325-327`). |
| 5 | Roadmap SC3; 12-01 T6; 12-02 T8 | Existing Linux directory/AppImage/binary override behavior is unchanged for every path not shaped like a macOS bundle; the cross-platform `.app` interception is documented and pinned. | ✓ VERIFIED | `TestOverrideInstall` (11-subtest Linux matrix) PASS unchanged this pass; `git diff 73592b1..HEAD -- internal/supervisor/` is empty except the text-task-unrelated `main.go` hunks, so the matrix expectations and implementation are unchanged; `OverrideInstall` documents the `.app` policy and the three forms (`discover.go:333-348`); `TestMacAppNamedDirectoryIsRejected` (untagged Linux gate) PASS rejects a `Bundled.app`-named Linux tree with a reason naming `Info.plist` (IN-02). |
| 6 | 12-02 T1 (gap 1) | A configured explicit override naming an invalid `.app` is rejected with its validation reason in the override row, and `Discover` returns `ErrNoInstall` carrying that row instead of selecting any other install. | ✓ VERIFIED | `OverrideInstallContextReason` returns the `macAppInstall` reason (`discover.go:371-410`); `probeOverride` records `rejected override: <reason>` (`:434-460`); `Discover` returns `Install{}, probes, emptyResultError(probes)` immediately (`:184-192`); production `discoverInstall` wires the triple (`main.go:1388-1391`, unchanged by `2e5ad62`). `TestRejectedMacOverrideIsTerminal` PASS re-run this pass (seeds a valid unpacked tree, proves `ErrNoInstall`, zero Install, single row naming `Info.plist`). |
| 7 | 12-02 T2 | The override seam distinguishes three states end-to-end through production wiring. | ✓ VERIFIED | `Probers.Override` is `func() (Install, string, bool)` with the three-state contract documented (`discover.go:101-109`); `defaultOverride` returns the absent state (`:729-731`); production `discoverInstall` wires the triple to `OverrideInstallContextReason` (`main.go:1388-1391`); the manual tier does the same (`test/realdesktop/apicycle_test.go:353-357`). The `main.go` diff since the previous pass contains no discovery hunk; `go vet -tags realdesktop ./test/realdesktop` and the `cmd/zcode-acp` tests are green. |
| 8 | 12-02 T4 | `Contents/Info.plist` is read only after a regular-file check (stat before open, then an opened-descriptor re-check) under a 4 MiB read bound; a FIFO plist is rejected without blocking. | ✓ VERIFIED | `readRegularFileBounded` stats, rejects non-regular, opens, re-checks `f.Stat()`, then `io.ReadAll(io.LimitReader(file, limit+1))` and rejects over-cap (`bundle.go:292-330`); `maxInfoPlistBytes = 4 << 20` (`:56-59`); `readBundleInfo` uses it before any parse or plutil call (`:335-339`); `TestReadBundleInfoRejectsFIFO` PASS re-run. Independent overlay this pass wrote a `maxInfoPlistBytes+1` regular plist and observed `errors.Is(err, errInfoPlistTooLarge)` with `bundle Info.plist exceeds the size cap (4194304 bytes max)`. |
| 9 | 12-02 T5 (gap 2) | `internal/supervisor/bundle_test.go` exists as an untagged in-package test file so the Linux required gate executes the parser/rejection/override-path/scan/standard-dir tests. | ✓ VERIFIED | File exists (431 lines), starts with `//nolint:testpackage`, is `package supervisor`, and carries no build tag (`bundle_test.go:1-9`); the Linux-gate run this pass produced `--- PASS:` lines for `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath`, `TestMacAppNamedDirectoryIsRejected`, `TestScanMacApps`, `TestMacAppDirs`; `TestScanMacApps` is defined only in `bundle_test.go:402`; executable-bit tests live in `bundle_unix_test.go` (`//go:build !windows`) and the Darwin-only plutil test in `bundle_internal_test.go`. |
| 10 | 12-02 T6 | Newest selection (both candidate orders), the mac stage row sequence, and `macAppDirs` wiring are asserted by Linux-gate tests; the full Darwin fixed-row order is asserted by a Darwin test. | ✓ VERIFIED | `TestMacAppNewestSelection` (Linux, PASS) exercises both orders and asserts `4.1.0` wins by Root, Version, and row text; `TestMacStageRowOrder` (Linux, PASS) asserts the mac-app row first, one contiguous candidate row per candidate in input order, and the miss row naming the provider path; `TestMacAppDirs` (Linux, PASS) asserts both standard dirs; `TestMacProbeOrder` (`discover_mac_test.go:227-262`) asserts the fixed rows `override, mac-app, builtin-runtime, builtin-bundled` and candidate contiguity — compiled into the darwin/arm64 test binary. |
| 11 | 12-02 T7 | Windows gate stays green: POSIX-executable-bit and FIFO assertions only in `!windows` files, and the Windows vet passes. | ✓ VERIFIED | `syscall.Mkfifo` appears only in `bundle_unix_test.go` (`//go:build !windows`); executable-bit assertions are in the same file; platform-neutral tests are untagged; `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` exits 0 and the Windows test binary compiles (`go test -c` exit 0) this pass. |
| 12 | 12-02 T9 (backstop) | The tie-break between two valid bundles that compare equal by version stays first-seen order. | ✓ VERIFIED | Code keeps the incumbent on equal versions (`compareVersions(...) > 0` only replaces on strictly newer — `discovery_mac_model.go:58`); `discover.go`/`discovery_mac_model.go` unchanged since the prior verified timestamp, and the prior direct observation (two same-version bundles selected first-seen in both orders) stands. The same-version `TestMacAppDiscovery` fixture is retained. |
| 13 | 12-02 T10 (backstop) | A symlink pointing inside a bundle without an `.app`-suffixed path component is not re-locked and may still map to the generic binary branch. | ✓ VERIFIED | `macAppOverridePath` matches lexical components only (absolutize + clean, no `EvalSymlinks`); `OverrideInstallContextReason` falls through to the directory/binary branches when unmatched (`discover.go:371-427`); code unchanged since the prior direct observation (`layout="explicit"`, wrong entrypoint), which matches the plan's flagged limitation exactly. Recorded as a known limitation / advisory, not a goal blocker. |

**Score:** 13/13 truths verified (0 present, behavior-unverified)

### Changed-Surface Regression Analysis

This pass was triggered because `cmd/zcode-acp/main.go` (a covered file) changed after the prior verification.

| Check | Command / Evidence | Result |
|-------|--------------------|--------|
| Full covered-file diff since prior pass | `git diff --stat 73592b1..HEAD -- cmd/zcode-acp/main.go internal/supervisor test/realdesktop` | Only `cmd/zcode-acp/main.go` changed (14 insertions / 10 deletions) |
| `main.go` changes are text-task-only | `git diff 73592b1..HEAD -- cmd/zcode-acp/main.go` | Hunks at the `accountProviderPrefix` comment, `runOmpText` call, and `textRequest` body (reasoning-level selection). No discovery, override, mount, or help-text hunks. |
| Production override wiring intact | `main.go:1381-1394` | `discoverInstall` still builds `DefaultProbers`, assigns `probers.Override` to the `supervisor.OverrideInstallContextReason` triple, and wraps `ErrNoInstall` intact |
| Both `--app-server` help strings intact | `main.go:125-127`, `:325-327` | Still name `ZCode install root`, `app-server binary`, packed `AppImage`, `macOS .app`, its `Contents`, and `Contents/MacOS/<executable>` |
| `78635e5` scope | `git show --stat 78635e5` | `cmd/verify-release/main.go` + its test only; no phase-12 file |
| Module files unchanged | `git diff 73592b1..HEAD -- go.mod go.sum` | Empty (zero new dependencies) |

The refreshed fingerprint digest changes relative to the previous pass (`v4:sha256:1a89…`) solely because `cmd/zcode-acp/main.go`'s text-task hunks are covered content. This is expected and does not indicate a discovery-surface change.

### Plan 12-02 Must-Have Mapping (all rows)

| # | 12-02 must-have | Status | Resolved by |
|---|-----------------|--------|-------------|
| 1 | Invalid explicit `.app` override rejected with `rejected override: <reason>`; `Discover` returns `ErrNoInstall` instead of another install. | ✓ VERIFIED | Observable truth 6 |
| 2 | Override seam distinguishes no-config / rejected / resolved end-to-end. | ✓ VERIFIED | Observable truth 7 |
| 3 | Override accepts absolute/CWD-relative `.app`, `Contents`, `Contents/MacOS/<exe>`; rejects unsupported inside-bundle spelling with accepted forms. | ✓ VERIFIED | Observable truth 4 |
| 4 | `Info.plist` regular-file check (stat + descriptor re-check), 4 MiB bound, FIFO non-blocking. | ✓ VERIFIED | Observable truth 8 |
| 5 | `bundle_test.go` untagged; Linux gate executes parser, resolver-rejection, override-path, scan, standard-dir tests. | ✓ VERIFIED | Observable truth 9 |
| 6 | Newest selection, mac row sequence, `macAppDirs` proven on Linux; Darwin fixed-row order asserted. | ✓ VERIFIED | Observable truth 10 |
| 7 | Windows stays green; POSIX/FIFO assertions only in `!windows`; Windows vet passes. | ✓ VERIFIED | Observable truth 11 |
| 8 | Linux non-bundle override behavior unchanged; `.app` interception documented and pinned (IN-02). | ✓ VERIFIED | Observable truth 5 |
| 9 | EDGE-PROBE UNRESOLVED (backstop): equal-version tie-break stays first-seen. | ✓ VERIFIED | Observable truth 12 |
| 10 | EDGE-PROBE UNRESOLVED (backstop): symlink inside a bundle without an `.app` component is not re-locked. | ✓ VERIFIED | Observable truth 13 — known limitation, documented |

### Plan 12-01 Truths and Roadmap Success Criteria

| Source | Truth / criterion | Status | Resolved by |
|--------|-------------------|--------|-------------|
| 12-01 T1 | Discovery finds a valid `ZCode.app` in `/Applications` and `$HOME/Applications`. | ✓ VERIFIED | Observable truth 1 |
| 12-01 T2 | The selected install reports the version from `Contents/Info.plist`. | ✓ VERIFIED | Observable truth 1 |
| 12-01 T3 | Incomplete or invalid bundles are rejected with an actionable reason. | ✓ VERIFIED | Observable truth 2 |
| 12-01 T4 | A macOS app install never enters the AppImage/FUSE path. | ✓ VERIFIED | Observable truth 3 |
| 12-01 T5 | `--app-server` accepts a `.app`, its `Contents`, and its `Contents/MacOS` executable. | ✓ VERIFIED | Observable truth 4 |
| 12-01 T6 | Existing Linux directory, AppImage, and binary override behavior is unchanged. | ✓ VERIFIED | Observable truth 5 |
| Roadmap SC1 | Discovery finds valid bundles in both standard dirs and reports the `Info.plist` version. | ✓ VERIFIED | Observable truth 1 |
| Roadmap SC2 | Invalid/incomplete bundles rejected with actionable diagnostics rather than selected. | ✓ VERIFIED | Observable truth 2 |
| Roadmap SC3 | `--app-server` accepts the macOS forms and existing Linux layouts without changing Linux behavior. | ✓ VERIFIED | Observable truths 4, 5 |
| Roadmap SC4 | A macOS `.app` selection never invokes AppImage mounting or requires FUSE. | ✓ VERIFIED | Observable truth 3 |

### Deferred Items

None. No gap remains to defer; no later milestone phase is needed for these must-haves. The advisory follow-ups below are pre-existing hardening items outside the MDISC-01/MDISC-02 contract and are not scheduled by this phase.

### Advisory (New Scope, Unevidenced)

New-scope findings from the post-verification `12-REVIEW.md` (2026-12-04T22:02:46Z) and this pass. None is a carried-forward gap, and no flagged file changed since the prior verified timestamp; per the Convergence Evidence Gate they are reported, not blocking, and do not revert a completed must-have.

| # | Finding | Category | Why Advisory |
|---|---------|----------|--------------|
| 1 | FIFO `zcode-builtin.json` blocks `describeRevision`/`Discover` (WR-06) | security | Pre-existing on the builtin-provider diagnostics path (not `Info.plist`, which the phase contract hardens); `discover.go` unchanged since prior verified timestamp. Reproduced this pass: `go test -overlay` with `syscall.Mkfifo` — `describeRevision` did not return within 2 s. Follow-up: reuse `readRegularFileBounded` + regular-file admission for the provider table. |
| 2 | Symlink into a bundle without an `.app` path component maps to the generic explicit install (WR-02, narrowed) | other | Explicitly out of 12-02 scope (backstop T10); already a documented known limitation; code unchanged. Outside the accepted override spellings. |
| 3 | Stale comments contradict the gap change (IN-04) | other | Documentation-only in unchanged code; no behavioral impact. |
| 4 | 4 MiB `Info.plist` cap has no in-repo test; D4 coverage claim overstates verification (IN-05) | other | Code is correct and the cap was independently re-observed this pass via an overlay test asserting `errInfoPlistTooLarge`; only the committed-test coverage claim is inaccurate. Recommend adding the regression test. |
| 5 | Stat-then-open window still lets a swapped FIFO block the plist read (IN-06) | security | Residual TOCTOU note in the new guard; requires write access to the bundle directory plus precise timing; no deterministic exploit test. Accept-the-race documented in code is a valid resolution. |

## Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/discover.go` | Reason-carrying override seam, terminal rejection, IN-03 docs | ✓ VERIFIED | 731 substantive lines; triple seam, terminal `Discover`, `OverrideInstallContextReason`, row text, `Install.Layout` includes `mac-app`; wired from production and tests. Unchanged since prior pass. |
| `internal/supervisor/bundle.go` | Inside-bundle rejection, guarded bounded plist read, cross-platform docs | ✓ VERIFIED | 553 lines; `enclosingMacApp`, absolutized mapping, stat/open/re-check/LimitReader guard, 4 MiB cap (re-observed), corrected coverage header. Unchanged since prior pass. |
| `internal/supervisor/discovery_mac_model.go` | Platform-neutral mac stage (`probeMacApp`, `macAppDirs`, `scanMacApps`, `dedupeStrings`, row constants) | ✓ VERIFIED | 140 lines, no build tag; wired on Darwin via `probeInstallStage`/`defaultMacApps`; its rules are invoked directly by Linux-gate tests. |
| `internal/supervisor/discovery_darwin.go` | Darwin wiring only | ✓ VERIFIED | 59 lines; `probeInstallStage` delegates to `probeMacApp`; `defaultMacApps` composes `macAppDirs`+`scanMacApps`; `DefaultProbers` wires production. Darwin vet/build pass. |
| `internal/supervisor/bundle_test.go` | Untagged in-package parser/rejection/override-path/scan/standard-dir tests | ✓ VERIFIED | 431 lines, `package supervisor`, no build tag; six active test functions; all PASS on the Linux gate. |
| `internal/supervisor/bundle_unix_test.go` | `!windows` executable-bit tests, override forms, FIFO, newest, row order | ✓ VERIFIED | 275 lines; `//go:build !windows`; five active test functions; all PASS on the Linux gate. |
| `internal/supervisor/bundle_internal_test.go` | Slimmed Darwin-only plutil/context test | ✓ VERIFIED | 41 lines, Darwin tag; only `TestReadBundleInfoBinaryContext`; compiles into the darwin/arm64 test binary. |
| `internal/supervisor/discover_mac_test.go` | Darwin fixed-row order, terminal override regression, updated seam stubs | ✓ VERIFIED | 399 lines, Darwin tag; seven test functions including `TestMacProbeOrder`; compiles into the darwin/arm64 test binary. |
| `internal/supervisor/discover_test.go` | Linux terminal-override regression and seam stubs | ✓ VERIFIED | 1515 lines, Linux tag; `TestRejectedMacOverrideIsTerminal` PASS; no skips; matrix expectations untouched. |
| `cmd/zcode-acp/main.go` | Production reason-carrying wiring and macOS `--app-server` help | ✓ VERIFIED | `discoverInstall` wires `OverrideInstallContextReason` (1388-1391); both help strings name the macOS forms (125-127, 325-327); only the text-task reasoning hunks changed since the prior pass; builds for Linux and both Darwin arches. |
| `test/realdesktop/apicycle_test.go` | Manual-tier three-value closure | ✓ VERIFIED | Closure calls `OverrideInstallContextReason` (353-357); `go vet -tags realdesktop` and `go test -tags realdesktop -c` pass. |

## Key Link Verification

`verify.key-links` reports 2/2 for 12-01 and 0/4 for 12-02 (the 12-02 entries use prose `via` text with no `pattern:` key, exactly as at the prior pass; the verb matches the target path name against source text). All four 12-02 links were verified manually against the current code.

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/bundle.go` | `internal/supervisor/discover.go` | `macAppOverridePath` rejection reason → `OverrideInstallContextReason` → `probeOverride` row → terminal `Discover` | ✓ WIRED | Mapping returns `(reason, matched)` (`bundle.go:240-279`); mapper consumes it (`discover.go:371-410`); row builds `rejected override:` (`:434-460`); `Discover` aborts (`:184-192`). Exercise: `TestRejectedMacOverrideIsTerminal` PASS. |
| `internal/supervisor/discover.go` | `cmd/zcode-acp/main.go` | `Probers.Override func() (Install, string, bool)` wired to `OverrideInstallContextReason` | ✓ WIRED | Production closure at `main.go:1388-1391` (unchanged by `2e5ad62`); manual tier at `apicycle_test.go:353-357`; both compile on all three platforms. |
| `internal/supervisor/discovery_mac_model.go` | `internal/supervisor/discovery_darwin.go` | `probeInstallStage` delegates to `probeMacApp`; `defaultMacApps` composes `macAppDirs` with `scanMacApps` | ✓ WIRED | `discovery_darwin.go:15-29`; Darwin vet/build pass. |
| `internal/supervisor/bundle_test.go` | `internal/supervisor/bundle.go` | Untagged in-package tests (`parsePlistDict`, `macAppInstall`, `macAppOverridePath`) executed by the Linux required gate | ✓ WIRED | `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath` produced Linux-gate PASS lines this pass. |
| `internal/supervisor/discover.go` | `internal/supervisor/spawn.go` | `Install.Binary/Entrypoint` feed `SpawnArgv` unchanged | ✓ WIRED | `verify.key-links` 12-01 reports the pattern found in the target; mac installs carry the bundle binary/entrypoint validated by `macAppInstall`. |

## Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `bundle.go` | `Install.Version` | XML `Contents/Info.plist` parsed in-process (`CFBundleShortVersionString`, fallback `CFBundleVersion`); Darwin-only plutil fallback for binary plists | Yes — `TestMacAppInstall` asserts `4.0.0` and the build-version fallback; `TestParsePlist` parses a realistic Electron plist | ✓ FLOWING |
| `bundle.go` | `Install.Binary` / `Install.Entrypoint` | `CFBundleExecutable` under `Contents/MacOS` plus the fixed `Contents/Resources/glm/zcode.cjs`, both stat-validated | Yes — resolver tests assert the exact paths; traversal is rejected | ✓ FLOWING |
| `discovery_mac_model.go` | Candidate app list | Production `macAppDirs` + `os.ReadDir` `scanMacApps` over real directories; tests inject temp-dir trees through `MacApps` | Yes — `TestScanMacApps`/`TestMacAppDirs` assert the real scan/dir behavior; production wiring is a direct composition | ✓ FLOWING |
| `discover.go` | `Install.BuiltinFile` (mac) | `<app>/Contents/Resources/config/provider/zcode-builtin.json` via `macBundledBuiltinPath`/`probeBuiltinBundled` | Yes — app-relative path asserted by the Darwin discovery test; existence/revision read are production code | ✓ FLOWING |
| `discover.go` | Override probe row | `Probers.Override` triple from the production mapper | Yes — row text (`no override configured` / `rejected override: <reason>` / `found: ...`) observed end-to-end | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Phase-12 named tests on the Linux gate | `go test -race -count=1 -v ./internal/supervisor -run '^(TestRejectedMacOverrideIsTerminal\|TestMacAppOverridePath\|TestMacAppNamedDirectoryIsRejected\|TestMacAppInstallRejections\|TestParsePlist\|TestMacAppInstall\|TestMacAppOverrideForms\|TestOverrideInstall\|TestReadBundleInfoRejectsFIFO\|TestMacAppNewestSelection\|TestMacStageRowOrder\|TestMacAppDirs\|TestScanMacApps)$'` | 13 top-level `--- PASS:` lines, exit 0 | ✓ PASS |
| Full supervisor package, race | `go test -race -count=1 ./internal/supervisor` | `ok ... 7.058s` | ✓ PASS |
| Changed command package | `go test -count=1 ./cmd/zcode-acp` | `ok ... 65.843s` | ✓ PASS |
| Changed front package (text-task commit) | `go test -count=1 ./internal/acpfront` | `ok ... 147.952s` | ✓ PASS |
| 4 MiB plist bound (independent overlay) | `go test -overlay=... -run TestOverlayPlistCap` on a `maxInfoPlistBytes+1` regular plist | `errInfoPlistTooLarge`: `bundle Info.plist exceeds the size cap (4194304 bytes max)` | ✓ PASS |
| FIFO provider read (advisory reproduction) | `go test -overlay=... -run TestOverlayDescribeRevisionFIFO` with `syscall.Mkfifo` | `describeRevision BLOCKED ... >2s` (WR-06 reproduced; pre-existing) | ✓ OBSERVED |
| Linux build | `go build ./...` | exit 0 | ✓ PASS |
| Darwin builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64\|amd64 go build ./...` | exit 0 both | ✓ PASS |
| Darwin vet | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows vet | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows test compile | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go test -c -o /tmp/supervisor-win-12re.test.exe ./internal/supervisor` | exit 0 | ✓ PASS |
| Darwin test compile | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c -o /tmp/supervisor-darwin-12re.test ./internal/supervisor` | exit 0 (includes `discover_mac_test.go`, `bundle_internal_test.go`, `bundle_unix_test.go`) | ✓ PASS |
| Manual-tier vet/compile | `go vet -tags realdesktop ./test/realdesktop`; `go test -tags realdesktop -c` | exit 0 both | ✓ PASS |
| Lint | `golangci-lint run ./internal/supervisor/... ./cmd/zcode-acp/...` | `0 issues.` | ✓ PASS |
| Module stability | `git diff 73592b1..HEAD -- go.mod go.sum` | empty | ✓ PASS |

## Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files and no probe declarations in the phase PLAN/SUMMARY. This is not a migration or probe-script phase.

## Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/bundle_test.go` | MDISC-01, MDISC-02 | 6 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `internal/supervisor/bundle_unix_test.go` | MDISC-01, MDISC-02 | 5 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `internal/supervisor/bundle_internal_test.go` | MDISC-01 | 1 func | 0 | No | Behavioral (cancellation) | PASS — Darwin compile only on this host |
| `internal/supervisor/discover_mac_test.go` | MDISC-01, MDISC-02 | 7 funcs | 0 | No | Value/behavioral | PASS — Darwin compile only on this host |
| `internal/supervisor/discover_test.go` | MDISC-02 | 22 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `test/realdesktop/apicycle_test.go` | MDISC-01, MDISC-02 | manual tier | guarded manual skips only | No | Behavioral | PASS — vet/compile; manual tier by design |

- Disabled tests on requirements: 0 → no blocker. The only `t.Skip` calls are the intentional manual-tier guards (`ZCODE_ACP_REAL_E2E`, API key, no install).
- Circular patterns detected: 0 — fixtures are hand-written temp trees; expected values are literals.
- Insufficient assertions: 0 — resolver tests assert exact Root/Binary/Entrypoint/Layout/Version and mount-free state; ordering tests assert exact row names/sequence.
- Coverage quantity: 13 phase-12 named tests PASS at top level this pass (Task 1: 1; Task 2: 8; Task 3: 7 gates all represented).
- Known coverage note: the 4 MiB cap has no committed test (IN-05); behavior independently re-observed via overlay this pass.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-01 | 12-01, 12-02 | Discovery finds `/Applications/ZCode.app` and `$HOME/Applications/ZCode.app`, validates the bundle, and reads its version from `Info.plist`. | ✓ SATISFIED | Observable truths 1, 2, 3, 8, 10, 12; `macAppDirs`/`scanMacApps`/`probeMacApp`/`macAppInstall` wired and tested; parser/version/cap tests execute on Linux; Darwin end-to-end test compiles. |
| MDISC-02 | 12-01, 12-02 | `--app-server` accepts a macOS `.app`, its `Contents`, its `Contents/MacOS/<executable>`, and existing Linux layouts without regression. | ✓ SATISFIED | Observable truths 4, 5, 6, 7, 9, 11, 13; all supported spellings resolve identically (absolute and CWD-relative); unsupported inside-bundle spelling rejected; Linux matrix unchanged; invalid override terminal; production wiring unchanged by later commits. |

Orphaned requirements: none — `REQUIREMENTS.md` maps only MDISC-01 and MDISC-02 to Phase 12, and both appear in the `requirements` field of both plans. `REQUIREMENTS.md` records both as Complete.

## Prohibitions (must-NOT)

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| MUST NOT silently substitute a different discovered install when the explicit override is rejected. | ✓ NOT VIOLATED | Terminal `Discover` path returns immediately with the rejection row (`discover.go:184-192`); `TestRejectedMacOverrideIsTerminal` PASS proves the valid candidate is not selected. |
| MUST NOT treat a special file (FIFO, device, or directory) named `Contents/Info.plist` as readable metadata or let it block discovery. | ✓ NOT VIOLATED | `readRegularFileBounded` rejects non-regular files before open and re-checks the descriptor (`bundle.go:292-330`); `TestReadBundleInfoRejectsFIFO` PASS returns `not a regular file` without blocking. (The separate provider-table FIFO path is advisory WR-06, not this prohibition.) |
| MUST NOT expand macOS `.app` interception to non-bundle Linux/Windows paths. | ✓ NOT VIOLATED | `TestOverrideInstall` matrix PASS unchanged; `TestMacAppNamedDirectoryIsRejected` pins the deliberate `.app`-named interception; every path without an `.app` component keeps the directory/AppImage/binary branches (`discover.go:389-426`). |
| MUST NOT add a module dependency or contact a real ZCode install, Keychain, or paid service in the gap tests; fixtures stay `t.TempDir()`. | ✓ NOT VIOLATED | `go.mod`/`go.sum` unchanged since `73592b1`; fixtures are temp trees; the only external process is the Darwin-gated `/usr/bin/plutil`, no network path. |
| 12-01: No new ACP methods, tools, or client features. | ✓ NOT VIOLATED | Phase diff touches supervisor discovery/bundle code, main wiring, and tests only; no ACP surface change. |
| 12-01: No real ZCode, Keychain, api.z.ai, or paid-service calls. | ✓ NOT VIOLATED | No network/auth code in the phase diff; only local filesystem reads and the Darwin plutil tool. |
| 12-01: No changes to Linux AppImage/FUSE behavior. | ✓ NOT VIOLATED | Mount code untouched; Linux mount tests pass; mac installs never require a mount. |
| 12-01: No credential material in logs or output. | ✓ NOT VIOLATED | Diagnostics name paths, plist keys, and versions only. |
| 12-01: No changes to stdout contracts or required CI check names. | ✓ NOT VIOLATED | No stdout-path or workflow changes in the phase diff. |
| 12-01: No new module dependency. | ✓ NOT VIOLATED | `go.mod` still requires only `acp-go-sdk` and `golang.org/x/sys`; no drift since the prior pass. |

Judgment-tier prohibitions were assessed against the current code plus this pass's test runs; all four 12-02 prohibitions and the six 12-01 prohibitions hold on the current tree.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| phase source files | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in any phase-modified file | — | None — debt-marker gate clean. |
| phase source files | — | No placeholder/empty-implementation stubs; every `return Install{}` is a documented rejection or absent-override return | — | None. |
| `internal/supervisor/discover.go` | 635-648, 583, 624 | Unbounded `os.ReadFile` in `describeRevision` reachable with a non-regular provider table (WR-06) | ℹ️ INFO | Pre-existing, outside the phase contract; reproduced via overlay. Advisory follow-up. |
| `internal/supervisor/discover.go`, `bundle_test.go` | 172-178; 4-9 | Stale comments vs. the terminal-override path and the relocated scan test (IN-04) | ℹ️ INFO | Documentation-only. Advisory follow-up. |
| `internal/supervisor/bundle.go` | 297-330 | Stat-then-open TOCTOU window (IN-06) | ℹ️ INFO | Low-likelihood residual race; accept or harden in a follow-up. Advisory. |
| `.planning/phases/12-macos-bundle-discovery-overrides/12-REVIEW-DISPOSITION.md` | 54-74 | All 12 review rows still recorded as `open` although the code fixes are independently verified | ℹ️ INFO | Bookkeeping only; does not affect the phase goal. |
| `internal/supervisor/discover_mac_test.go`, `bundle_internal_test.go` | — | Darwin-tagged tests are compiled for darwin/arm64 but were not executed on this Linux host; the closure commits are local/unpushed | ℹ️ INFO | Residual execution risk is limited to the one-line Darwin delegate (`probeInstallStage` → `probeMacApp`) and the Darwin plutil fallback; the untagged model they cover executes and passes on the Linux gate. Run `go test ./...` on macOS (or push to CI) to close the execution gap. |
| symlink override edge | `bundle.go:240-279`, `discover.go:371-427` | A symlink into a bundle without an `.app` path component maps to the generic explicit shape with a wrong entrypoint (backstop T10) | ℹ️ INFO | Documented and explicitly out of plan 12-02's scope; outside the accepted spellings, so not a phase-goal blocker. Advisory follow-up (resolve before matching). |

No blockers. No warnings classified as affecting must-haves. No disabled tests, circular tests, or insufficient assertions on requirement-linked tests.

## Human Verification

N/A — Infrastructure/foundation phase with no user-facing elements. All acceptance criteria are verifiable programmatically, and there are no `⚠️ PRESENT_BEHAVIOR_UNVERIFIED` or abstained `insufficient_spec` truths: both non-inferable backstop truths were resolved by direct observation at the prior pass and their code is unchanged, so no human-verification item is required.

## Gaps Summary

No gaps remain. The gap closure from 12-02 still holds on the current tree:

1. **Terminal invalid `.app` override** — the reason travels from `macAppInstall` through `OverrideInstallContextReason` into the override probe row (`rejected override: <reason>`), and `Discover` returns `ErrNoInstall` immediately. `TestRejectedMacOverrideIsTerminal` PASS this pass; production wiring in `cmd/zcode-acp/main.go` is unchanged by the later text-task commit.
2. **Platform-neutral bundle tests** — `bundle_test.go` exists untagged and the Linux required gate executes the parser, resolver-rejection, override-path, bundle-scan, and standard-directory tests; `bundle_unix_test.go` holds the `!windows` assertions; newest selection, mac stage row order, and `macAppDirs` are proven on Linux; the Darwin fixed-row order test compiles.

The only covered file changed since the 13/13 pass was `cmd/zcode-acp/main.go`, and its diff is confined to the text-task reasoning-level fallback; the discovery closure and both `--app-server` help strings are unchanged. All build, vet, lint, and test gates run this pass are green. The post-verification review's findings (WR-02 symlink limitation, WR-06 provider-table FIFO, IN-04/IN-05/IN-06) are recorded as advisory follow-ups outside the MDISC-01/MDISC-02 contract; none reverts a completed must-have or blocks the phase goal.

---

_Verified: 2026-12-05T08:13:48Z_
_Verifier: Claude (gsd-verifier)_

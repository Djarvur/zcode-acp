---
phase: 12-macos-bundle-discovery-overrides
verified: 2026-12-04T21:59:47Z
status: passed
score: 13/13 must-haves verified
covered_files: [".planning/phases/12-macos-bundle-discovery-overrides/12-01-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-01-SUMMARY.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-SUMMARY.md", ".planning/tdd/12-02-task1-red.json", "cmd/zcode-acp/main.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/discovery_windows_model.go", "internal/supervisor/discovery_windows_test.go", "internal/supervisor/e2e_test.go", "test/realdesktop/apicycle_test.go"]
covered_digest: "v4:sha256:c282651f0d9868e6b0206eb2868380591f6bc0059ad64cf1790a922084318033"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 5/6
  gaps_closed:
    - "A configured explicit override naming an invalid `.app` is rejected with its actionable validation reason (`rejected override: <reason>`) and `Discover` returns `ErrNoInstall` carrying that row instead of selecting another discoverable install."
    - "`internal/supervisor/bundle_test.go` exists as an untagged in-package test file, so the Linux required gate executes the plist-parser, resolver-rejection, override-path, bundle-scan, and standard-directory-wiring tests; newest selection, mac stage row order, and `macAppDirs` wiring are also proven on the Linux gate."
  gaps_remaining: []
  regressions: []
---

# Phase 12: macOS Bundle Discovery & Overrides Verification Report

**Phase Goal:** Users can point the bridge at a standard or explicit ZCode Desktop `.app` installation and receive a validated, versioned backend selection.
**Verified:** 2026-12-04T21:59:47Z
**Status:** passed
**Re-verification:** Yes — after gap closure (12-02-PLAN.md, commits `e3a90ee`, `76a3688`, `d0f8a20`, `392b69c`, `fd2318f`)

## Goal Achievement

The phase goal is achieved on the current tree. A valid `ZCode.app` from `/Applications`/`$HOME/Applications` or from any documented explicit spelling resolves to a validated, versioned, AppImage-free `Install`; invalid bundles are rejected with actionable reasons, and an invalid explicit `.app` override is now terminal rather than silently replaced. Both blocking gaps from the 2026-12-03 verification are closed independently of the SUMMARY's claims: the reason-carrying three-state seam is present and exercised end-to-end, and `bundle_test.go` exists untagged with its parser/resolver/override/scan/standard-dir tests executing in the Linux gate.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | Roadmap SC1; 12-01 T1+T2; 12-02 T6 | Discovery finds a valid `ZCode.app` in `/Applications` and `$HOME/Applications` and reports the `Info.plist` version. | ✓ VERIFIED | `macAppDirs(home)` returns exactly `["/Applications", <home>/Applications]` (and only `/Applications` for an empty home) — `discovery_mac_model.go:98-105`, `TestMacAppDirs` PASS; `scanMacApps` finds `ZCode*.app` dirs via `os.ReadDir` — `:110-140`, `TestScanMacApps` PASS; `defaultMacApps` composes the two on Darwin and `DefaultProbers` wires it — `discovery_darwin.go:25-29,38-46`; `probeMacApp` validates each candidate with `macAppInstall` and selects the newest — `discovery_mac_model.go:29-76`, `TestMacAppNewestSelection` PASS; version comes from `CFBundleShortVersionString` with `CFBundleVersion` fallback — `bundle.go:181-191,335-366`, `TestMacAppInstall`/`TestParsePlist` PASS. Darwin end-to-end `TestMacAppDiscovery` compiles for darwin/arm64 (test binary built; not executable on this Linux host). |
| 2 | Roadmap SC2; 12-01 T3 | Incomplete or invalid discovered bundles are rejected with actionable diagnostics, never selected. | ✓ VERIFIED | Candidate rows read `miss: <app>: <reason naming path/key>` (`discovery_mac_model.go:49-52`); `TestMacAppInstallRejections` (untagged, PASS) covers missing/malformed plist, missing key/file, traversal, non-bundle; `TestMacStageRowOrder` (PASS) asserts the invalid row names `zcode-builtin.json`; `TestMacAppDiscoveryRejectsInvalid` (Darwin, compiled) asserts `ErrNoInstall` plus the actionable row through `Discover`. |
| 3 | Roadmap SC4; 12-01 T4 | A macOS `.app` selection never invokes AppImage mounting or requires FUSE. | ✓ VERIFIED | `macAppInstall` returns `AppImage: ""` (`bundle.go:116-122`); `TestMacAppInstall`/`TestMacAppDiscovery` assert `RequiresMount() == false` (PASS/compiled); `acquireMount` passes a non-packed install through (`cmd/zcode-acp/main.go:1332-1335`); Darwin `PrepareMount` refuses every mount with `ErrAppImageUnsupported` (`internal/supervisor/mount_darwin.go:48-51`). |
| 4 | Roadmap SC3; 12-01 T5; 12-02 T3 | `--app-server` accepts absolute and CWD-relative `.app`, `Contents`, and `Contents/MacOS/<executable>` spellings; an unsupported inside-bundle spelling is rejected with a reason naming the accepted forms. | ✓ VERIFIED | `macAppOverridePath` absolutizes/cleans before matching, recognizes the three shapes, and returns `matched=true` with a reason for any other path inside a bundle (`bundle.go:240-290`); `TestMacAppOverridePath` PASS covers absolute + CWD-relative + `Contents/MacOS` directory + unrelated + empty; `TestMacAppOverrideForms` PASS asserts identical `Install` for all supported forms (incl. CWD-relative) and reason-on-rejection for the `Contents/MacOS` directory and a missing `.app`. |
| 5 | Roadmap SC3; 12-01 T6; 12-02 T8 | Existing Linux directory/AppImage/binary override behavior is unchanged for every path not shaped like a macOS bundle; the cross-platform `.app` interception is documented and pinned. | ✓ VERIFIED | `TestOverrideInstall` (11-subtest Linux matrix) PASS; `git diff 61c9e96..HEAD -- internal/supervisor/discover_test.go` shows no change to the matrix expectations (only seam stubs plus the new terminal test); `OverrideInstall` documents the `.app` policy and the three macOS forms (`discover.go:326-348`); `TestMacAppNamedDirectoryIsRejected` (untagged Linux gate) PASS rejects a `Bundled.app`-named Linux tree with a reason naming `Info.plist` (IN-02). |
| 6 | 12-02 T1 (gap 1) | A configured explicit override naming an invalid `.app` is rejected with its validation reason in the override row, and `Discover` returns `ErrNoInstall` carrying that row instead of selecting any other install. | ✓ VERIFIED | `OverrideInstallContextReason` returns the `macAppInstall` reason (`discover.go:371-427`); `probeOverride` records `rejected override: <reason>` (`:434-473`); `Discover` returns `Install{}, probes, emptyResultError(probes)` immediately (`:191-199`); `TestRejectedMacOverrideIsTerminal` (Linux, PASS) seeds a valid unpacked tree and proves the error is `ErrNoInstall`, the install is zero, the row names `Info.plist`, and only one row remains; an independent overlay layer drove a literal stub `(Install{}, "boom", false)` and observed exactly one row `rejected override: boom`. |
| 7 | 12-02 T2 | The override seam distinguishes three states end-to-end through production wiring. | ✓ VERIFIED | `Probers.Override` is `func() (Install, string, bool)` with the three-state contract documented (`discover.go:101-109`); `defaultOverride` returns the absent state (`:729-731`); production `discoverInstall` wires the triple to `OverrideInstallContextReason` (`cmd/zcode-acp/main.go:1385-1387`); the manual tier does the same (`test/realdesktop/apicycle_test.go:354-356`). Independent overlay: nil/absent seam → row `no override configured` and discovery continues (more than one row); rejected seam → exactly one `rejected override: boom` row and `ErrNoInstall`; resolved seam → the install wins. |
| 8 | 12-02 T4 | `Contents/Info.plist` is read only after a regular-file check (stat before open, then an opened-descriptor re-check) under a 4 MiB read bound; a FIFO plist is rejected without blocking. | ✓ VERIFIED | `readRegularFileBounded` stats, rejects non-regular, opens, re-checks `f.Stat()`, then `io.ReadAll(io.LimitReader(file, limit+1))` and rejects over-cap (`bundle.go:297-330`); `maxInfoPlistBytes = 4 << 20` (`:59`); `readBundleInfo` uses it before any parse or plutil call (`:335-339`); `TestReadBundleInfoRejectsFIFO` (Linux, `!windows`) PASS returns `not a regular file` immediately; an independent overlay wrote a `maxInfoPlistBytes+1` regular plist and observed `bundle Info.plist exceeds the size cap (4194304 bytes max)`. |
| 9 | 12-02 T5 (gap 2) | `internal/supervisor/bundle_test.go` exists as an untagged in-package test file so the Linux required gate executes the parser/rejection/override-path/scan/standard-dir tests. | ✓ VERIFIED | File exists (431 lines), starts with `//nolint:testpackage`, is `package supervisor`, and carries no build tag (`internal/supervisor/bundle_test.go:1-9`); the Linux-gate run produced `--- PASS:` lines for `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath`, `TestScanMacApps`, and `TestMacAppDirs`; `TestScanMacApps` is defined only in `bundle_test.go`; the executable-bit tests live in `bundle_unix_test.go` (`//go:build !windows`) and the Darwin-only plutil test in `bundle_internal_test.go`. |
| 10 | 12-02 T6 | Newest selection (both candidate orders), the mac stage row sequence, and `macAppDirs` wiring are asserted by Linux-gate tests; the full Darwin fixed-row order is asserted by a Darwin test. | ✓ VERIFIED | `TestMacAppNewestSelection` (Linux, PASS) exercises both orders and asserts `4.1.0` wins by Root, Version, and row text; `TestMacStageRowOrder` (Linux, PASS) asserts the mac-app row first, one contiguous candidate row per candidate in input order, and the miss row naming the provider path; `TestMacAppDirs` (Linux, PASS) asserts both standard dirs; `TestMacProbeOrder` (`discover_mac_test.go:227-262`, Darwin) asserts the fixed rows `override, mac-app, builtin-runtime, builtin-bundled` and candidate contiguity — compiled into the darwin/arm64 test binary. |
| 11 | 12-02 T7 | Windows gate stays green: POSIX-executable-bit and FIFO assertions only in `!windows` files, and the Windows vet passes. | ✓ VERIFIED | `syscall.Mkfifo` appears only in `bundle_unix_test.go:195` (`//go:build !windows`); executable-bit assertions are in the same file; `TestMacAppInstallRejections`/`TestMacAppDirs`/`TestScanMacApps`/`TestParsePlist` are platform-neutral; `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` exits 0; the Windows test binary compiles (`go test -c` exit 0). |
| 12 | 12-02 T9 (backstop) | The tie-break between two valid bundles that compare equal by version stays first-seen order. | ✓ VERIFIED | Code keeps the incumbent on equal versions (`compareVersions(...) > 0` only replaces on strictly newer — `discovery_mac_model.go:58`); independent overlay with two same-version valid bundles observed first-seen in both candidate orders (each order selected its own first element). No repository test asserts the equal-version arm's root; the backstop was resolved by direct observation. |
| 13 | 12-02 T10 (backstop) | A symlink pointing inside a bundle without an `.app`-suffixed path component is not re-locked and may still map to the generic binary branch. | ✓ VERIFIED | Direct observation: `OverrideInstallContextReason` on a symlink to `ZCode.app/Contents/MacOS/ZCode` returned `ok=true`, `layout="explicit"`, `Root=<link dir>`, `Binary=<link>`, `Entrypoint=<link dir>/resources/glm/zcode.cjs`; a symlink to the `.app` under a non-`.app` name returned `ok=true`, `layout="explicit"`, `Root=<link>`, `Binary=<link>/zcode`, empty `Entrypoint`. This matches the plan's flagged limitation exactly and remains outside the accepted spellings (recorded as a known limitation below). |

**Score:** 13/13 truths verified (0 present, behavior-unverified)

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
| 9 | EDGE-PROBE UNRESOLVED (backstop): equal-version tie-break stays first-seen. | ✓ VERIFIED | Observable truth 12 — direct observation |
| 10 | EDGE-PROBE UNRESOLVED (backstop): symlink inside a bundle without an `.app` component is not re-locked. | ✓ VERIFIED | Observable truth 13 — direct observation |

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

### Gap Closure Detail

| Previous gap | Independent evidence that it is closed | Status |
|--------------|----------------------------------------|--------|
| Gap 1 — rejected explicit `.app` override discarded its reason and discovery could silently select a different bundle (`discover.go:338-345,395/401` at the previous pass). | `OverrideInstallContextReason` now carries the reason; `probeOverride` emits `rejected override: <reason>`; `Discover` returns immediately. `TestRejectedMacOverrideIsTerminal` (Linux gate) PASS; overlay stub with literal reason observed exactly one row and `ErrNoInstall`; production wiring at `cmd/zcode-acp/main.go:1385-1387`. | CLOSED |
| Gap 2 — plan-declared `bundle_test.go` missing; all phase-12 resolver tests Darwin-tagged; newest/row-order/app-dir coverage absent. | `bundle_test.go` exists untagged and its parser/rejection/override-path/scan/dirs tests produced Linux-gate PASS lines; `bundle_unix_test.go` holds the `!windows` executable/FIFO tests; `TestMacAppNewestSelection`, `TestMacStageRowOrder`, `TestMacAppDirs` PASS on Linux; `TestMacProbeOrder` exists and compiles for Darwin. | CLOSED |

### Deferred Items

None. No gap remains to defer; no later milestone phase is needed for these must-haves.

### Known Limitations (documented, not gaps)

| Item | Observation | Impact |
|------|-------------|--------|
| Symlink into a bundle without an `.app` path component (12-02 backstop T10) | Overlay observed the generic explicit shape: a symlink to `Contents/MacOS/ZCode` resolves `ok=true` with `Root=<link dir>` and an entrypoint the bundle does not contain; a symlink to the `.app` under a non-`.app` name resolves `ok=true` with `Root=<link>`, `Binary=<link>/zcode` (nonexistent), empty entrypoint. | Explicitly out of plan 12-02's scope (the plan says this edge is "not re-locked by this plan"). Outside the documented accepted spellings, so it does not affect the phase goal. Recommend a future hardening: resolve the override path before matching and re-route any resolved path through `macAppOverridePath`. |

## Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/discover.go` | Reason-carrying override seam, terminal rejection, IN-03 docs | ✓ VERIFIED | 731 substantive lines; triple seam, terminal `Discover`, `OverrideInstallContextReason`, row text, `Install.Layout` includes `mac-app`; wired from production and tests. L1-L4 pass. |
| `internal/supervisor/bundle.go` | Inside-bundle rejection, guarded bounded plist read, cross-platform docs | ✓ VERIFIED | 553 lines; `enclosingMacApp`, absolutized mapping, stat/open/re-check/LimitReader guard, 4 MiB cap, corrected coverage header; wired from the override mapper and mac resolver. L1-L4 pass. |
| `internal/supervisor/discovery_mac_model.go` | Platform-neutral mac stage (`probeMacApp`, `macAppDirs`, `scanMacApps`, `dedupeStrings`, row constants) | ✓ VERIFIED | 140 lines; no build tag; wired on Darwin via `probeInstallStage`/`defaultMacApps`; compiled and tested on Linux (mac model methods invoked directly by Linux-gate tests). Platform-stage absence on Linux is by design, not orphanhood. |
| `internal/supervisor/discovery_darwin.go` | Darwin wiring only | ✓ VERIFIED | 59 lines; `probeInstallStage` delegates to `probeMacApp`; `defaultMacApps` composes `macAppDirs`+`scanMacApps`; `DefaultProbers` wires it into production. Darwin vet/build pass. |
| `internal/supervisor/bundle_test.go` | Untagged in-package parser/rejection/override-path/scan/standard-dir tests | ✓ VERIFIED | 431 lines, `package supervisor`, no build tag; six active test functions; executed by the Linux gate (PASS). |
| `internal/supervisor/bundle_unix_test.go` | `!windows` executable-bit tests, override forms, FIFO, newest, row order | ✓ VERIFIED | 275 lines; `//go:build !windows`; five active test functions; executed by the Linux gate (PASS). |
| `internal/supervisor/bundle_internal_test.go` | Slimmed Darwin-only plutil/context test | ✓ VERIFIED | 41 lines, Darwin tag; only `TestReadBundleInfoBinaryContext`; compiles into the darwin/arm64 test binary. |
| `internal/supervisor/discover_mac_test.go` | Darwin fixed-row order, terminal override regression, updated seam stubs | ✓ VERIFIED | 399 lines, Darwin tag; `TestMacProbeOrder` and `TestMacAppInvalidOverrideIsTerminal` present with real assertions; compiles into the darwin/arm64 test binary. |
| `internal/supervisor/discover_test.go` | Linux terminal-override regression and seam stubs | ✓ VERIFIED | 1515 lines, Linux tag; `TestRejectedMacOverrideIsTerminal` PASS; no skips; matrix expectations untouched. |
| `cmd/zcode-acp/main.go` | Production reason-carrying wiring and macOS `--app-server` help | ✓ VERIFIED | `discoverInstall` wires `OverrideInstallContextReason` (1385-1387); both help strings name the macOS forms (125-127, 325-327); built for Linux and both Darwin arches. |
| `test/realdesktop/apicycle_test.go` | Manual-tier three-value closure | ✓ VERIFIED | Closure calls `OverrideInstallContextReason` (354-356); `go vet -tags realdesktop` and `go test -tags realdesktop -c` pass. |

## Key Link Verification

`verify.key-links` reported 0/4 because the 12-02 entries use prose `via` text with no `pattern:` key; the verb matched the target path name against the source text. All four links were verified manually against the code.

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/bundle.go` | `internal/supervisor/discover.go` | `macAppOverridePath` rejection reason → `OverrideInstallContextReason` → `probeOverride` row → terminal `Discover` | ✓ WIRED | Mapping returns `(reason, matched)` (`bundle.go:240-276`); mapper consumes it (`discover.go:376-387`); row builds `rejected override:` (`:444-450`); `Discover` aborts (`:191-199`). Exercise: `TestRejectedMacOverrideIsTerminal` PASS + overlay. |
| `internal/supervisor/discover.go` | `cmd/zcode-acp/main.go` | `Probers.Override func() (Install, string, bool)` wired to `OverrideInstallContextReason` | ✓ WIRED | Production closure at `main.go:1385-1387`; manual tier at `apicycle_test.go:354-356`; both compile on all three platforms. |
| `internal/supervisor/discovery_mac_model.go` | `internal/supervisor/discovery_darwin.go` | `probeInstallStage` delegates to `probeMacApp`; `defaultMacApps` composes `macAppDirs` with `scanMacApps` | ✓ WIRED | `discovery_darwin.go:19-29`; Darwin vet/build pass. |
| `internal/supervisor/bundle_test.go` | `internal/supervisor/bundle.go` | Untagged in-package tests (`parsePlistDict`, `macAppInstall`, `macAppOverridePath`) executed by the Linux required gate | ✓ WIRED | `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath` produced Linux-gate PASS lines against the unexported symbols. |

## Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `bundle.go` | `Install.Version` | XML `Contents/Info.plist` parsed in-process (`CFBundleShortVersionString`, fallback `CFBundleVersion`); Darwin-only plutil fallback for binary plists | Yes — `TestMacAppInstall` asserts `4.0.0`, the build-version fallback `4.0.0.10870`, and a realistic Electron plist parses `4.0.0` | ✓ FLOWING |
| `bundle.go` | `Install.Binary` / `Install.Entrypoint` | `CFBundleExecutable` under `Contents/MacOS` plus the fixed `Contents/Resources/glm/zcode.cjs`, both `os.Stat`-validated | Yes — resolver tests assert the exact paths; traversal is rejected | ✓ FLOWING |
| `discovery_mac_model.go` | Candidate app list | Production `macAppDirs` + `os.ReadDir` `scanMacApps` over real directories; tests inject temp-dir trees through `MacApps` | Yes — `TestScanMacApps` and `TestMacAppDirs` assert the real scan/dir behavior; production wiring is a direct composition | ✓ FLOWING |
| `discover.go` | `Install.BuiltinFile` (mac) | `<app>/Contents/Resources/config/provider/zcode-builtin.json` via `macBundledBuiltinPath`/`probeBuiltinBundled` | Yes — the app-relative query and path are asserted by `TestMacAppDiscovery`; the file existence check and revision read are production code | ✓ FLOWING |
| `discover.go` | Override probe row | `Probers.Override` triple from the production mapper | Yes — row text (`no override configured` / `rejected override: <reason>` / `found: ...`) observed end-to-end | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Phase-12 named tests on the Linux gate | `go test -race -count=1 -v ./internal/supervisor -run '^(TestRejectedMacOverrideIsTerminal|TestMacAppOverridePath|TestMacAppNamedDirectoryIsRejected|TestMacAppInstallRejections|TestParsePlist|TestMacAppInstall|TestMacAppOverrideForms|TestOverrideInstall|TestReadBundleInfoRejectsFIFO|TestMacAppNewestSelection|TestMacStageRowOrder|TestMacAppDirs|TestScanMacApps|TestDiscover.*|TestOverrideProbe.*)$'` | 31 top-level `--- PASS:` lines, exit 0 | ✓ PASS |
| Full supervisor package, race | `go test -race -count=1 ./internal/supervisor` | `ok ... 6.902s` | ✓ PASS |
| Full repository suite, race | `go test -race -count=1 ./...` | all packages `ok` (no failures, no flakes) | ✓ PASS |
| Three-state override seam | overlay test driving `Discover` with nil / `(zero,"boom",false)` / `(install,"",true)` seams | absent → `no override configured` and discovery continues; rejected → exactly one `rejected override: boom` row + `ErrNoInstall`; resolved → install wins | ✓ PASS |
| Equal-version tie-break (backstop) | overlay `probeMacApp` with two `4.0.0` bundles, both orders | first-seen wins in each order | ✓ PASS |
| 4 MiB plist bound | overlay `readBundleInfo` on a `maxInfoPlistBytes+1` regular plist | `bundle Info.plist exceeds the size cap (4194304 bytes max)` | ✓ PASS |
| Symlink-inside-bundle edge (backstop) | overlay `OverrideInstallContextReason` on a symlink to `Contents/MacOS/ZCode` and to the `.app` under a non-`.app` name | both map to the generic explicit shape (documented limitation) | ✓ OBSERVED |
| Linux builds | `go build ./...` | exit 0 | ✓ PASS |
| Darwin builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64|amd64 go build ./...` | exit 0 both | ✓ PASS |
| Darwin vet | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows vet | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows test compile | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go test -c -o /tmp/supervisor-win.test.exe ./internal/supervisor` | exit 0 | ✓ PASS |
| Darwin test compile | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c -o /tmp/supervisor-darwin.test ./internal/supervisor` | exit 0 (includes `discover_mac_test.go`, `bundle_internal_test.go`, `bundle_unix_test.go`) | ✓ PASS |
| Manual-tier vet/compile | `go vet -tags realdesktop ./test/realdesktop`; `go test -tags realdesktop -c` | exit 0 both | ✓ PASS |
| Lint | `golangci-lint run ./internal/supervisor/... ./cmd/zcode-acp/...` | `0 issues.` | ✓ PASS |
| Experiments | `node --test experiments/*.test.mjs` | 48 tests, 47 pass, 1 expected skip, 0 fail | ✓ PASS |
| Secret scan | `go run ./cmd/scan-secrets` | exit 0 | ✓ PASS |
| Docs check | `go run ./cmd/check-docs` | exit 0 | ✓ PASS |
| Tidy drift | `go mod tidy` + diff against pre-run `go.mod`/`go.sum` | no drift | ✓ PASS |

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
- Circular patterns detected: 0 — fixtures are hand-written trees; expected values are literals.
- Insufficient assertions: 0 — resolver tests assert exact Root/Binary/Entrypoint/Layout/Version and mount-free state; ordering tests assert exact row names/sequence.
- Coverage quantity: Task 1 named test present; Task 2 gate observed 8/8 PASS lines; Task 3 gate observed 7/7 PASS lines (superset run above).
- Expected-value provenance: N/A — no external parity requirement; all expectations are hand-authored literals.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-01 | 12-01, 12-02 | Discovery finds `/Applications/ZCode.app` and `$HOME/Applications/ZCode.app`, validates the bundle, and reads its version from `Info.plist`. | ✓ SATISFIED | Observable truths 1, 2, 3, 10, 12; `macAppDirs`/`scanMacApps`/`probeMacApp`/`macAppInstall` wired and tested; parser/version tests execute on Linux; Darwin end-to-end test compiles. |
| MDISC-02 | 12-01, 12-02 | `--app-server` accepts a macOS `.app`, its `Contents`, its `Contents/MacOS/<executable>`, and existing Linux layouts without regression. | ✓ SATISFIED | Observable truths 4, 5, 6, 7, 8, 9, 11; all supported spellings resolve identically (absolute and CWD-relative); unsupported inside-bundle spelling rejected; Linux matrix unchanged; invalid override terminal. |

Orphaned requirements: none — `REQUIREMENTS.md` maps only MDISC-01 and MDISC-02 to Phase 12, and both appear in the `requirements` field of both plans. `REQUIREMENTS.md` already records both as Complete.

## Prohibitions (must-NOT)

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| MUST NOT silently substitute a different discovered install when the explicit override is rejected. | ✓ NOT VIOLATED | Terminal `Discover` path returns immediately with the rejection row (`discover.go:191-199`); `TestRejectedMacOverrideIsTerminal` PASS proves the valid candidate is not selected; overlay confirmed zero install and exactly one row. |
| MUST NOT treat a special file (FIFO, device, or directory) named `Contents/Info.plist` as readable metadata or let it block discovery. | ✓ NOT VIOLATED | `readRegularFileBounded` rejects non-regular files before open and re-checks the descriptor (`bundle.go:297-330`); `TestReadBundleInfoRejectsFIFO` PASS returns `not a regular file` without blocking. |
| MUST NOT expand macOS `.app` interception to non-bundle Linux/Windows paths. | ✓ NOT VIOLATED | `TestOverrideInstall` matrix PASS unchanged; `TestMacAppNamedDirectoryIsRejected` pins the deliberate `.app`-named interception; every path without a `.app` component keeps the directory/AppImage/binary branches (`discover.go:389-426`). |
| MUST NOT add a module dependency or contact a real ZCode install, Keychain, or paid service in the gap tests; fixtures stay `t.TempDir()`. | ✓ NOT VIOLATED | `go mod tidy` produces no drift; no `go.mod`/`go.sum` change since `61c9e96`; fixtures are temp trees; the only external process is the Darwin-gated `/usr/bin/plutil` (`bundle.go:346-363`), no network path. |
| 12-01: No new ACP methods, tools, or client features. | ✓ NOT VIOLATED | Phase diff touches supervisor discovery/bundle code, main wiring, and tests only; no ACP surface change. |
| 12-01: No real ZCode, Keychain, api.z.ai, or paid-service calls. | ✓ NOT VIOLATED | No network/auth code in the phase diff; only local filesystem reads and the Darwin plutil tool. |
| 12-01: No changes to Linux AppImage/FUSE behavior. | ✓ NOT VIOLATED | Mount code untouched; Linux mount tests pass; mac installs never require a mount. |
| 12-01: No credential material in logs or output. | ✓ NOT VIOLATED | Diagnostics name paths, plist keys, and versions only; `scan-secrets` exits 0. |
| 12-01: No changes to stdout contracts or required CI check names. | ✓ NOT VIOLATED | No stdout-path or workflow changes in the phase diff; CI task names unchanged. |
| 12-01: No new module dependency. | ✓ NOT VIOLATED | `go.mod` still requires only `acp-go-sdk` and `golang.org/x/sys`; tidy-diff clean. |

Judgment-tier prohibitions were assessed against code plus corroborating tests/runs; all four 12-02 prohibitions and the six 12-01 prohibitions hold on the current tree.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `bundle.go`, `discover.go` | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in any phase-modified file | — | None — debt-marker gate clean. |
| phase source files | — | No placeholder/empty-implementation stubs; every `return Install{}` is a documented rejection or absent-override return | — | None. |
| `.planning/phases/12-macos-bundle-discovery-overrides/12-REVIEW-DISPOSITION.md` | 7-14 | All eight review findings still recorded as `open` | ℹ️ INFO | The review record was not updated to `fixed`, although WR-01/WR-02/WR-03/WR-04/WR-05/IN-01/IN-02/IN-03 are independently verified fixed in code. Bookkeeping only; does not affect the phase goal. |
| `internal/supervisor/discover_mac_test.go`, `bundle_internal_test.go` | — | Darwin-tagged tests are compiled for darwin/arm64 but were not executed on this Linux host; the closure commits are local/unpushed, so no hosted macOS CI run exists for them | ℹ️ INFO | Residual execution risk is limited to the one-line Darwin delegate (`probeInstallStage` → `probeMacApp`) and the Darwin plutil fallback; the untagged model they cover is executed and passing on the Linux gate. Run `go test ./...` on macOS (or push to CI) to close the execution gap. |
| symlink override edge | `bundle.go:240-290`, `discover.go:371-426` | A symlink into a bundle without an `.app` path component maps to the generic explicit shape with a wrong entrypoint (backstop T10) | ℹ️ INFO | Documented and explicitly out of plan 12-02's scope; outside the accepted spellings, so not a phase-goal blocker. Recommend a future hardening (resolve before matching). |

No blockers. No warnings classified as affecting must-haves. No disabled tests, circular tests, or insufficient assertions on requirement-linked tests.

## Human Verification

N/A — Infrastructure/foundation phase with no user-facing elements. All acceptance criteria are verifiable programmatically, and there are no `⚠️ PRESENT_BEHAVIOR_UNVERIFIED` or abstained `insufficient_spec` truths: both non-inferable backstop truths were resolved by direct observation (tie-break and symlink edge), so no human-verification item is required.

## Gaps Summary

No gaps remain. Both prior blockers are closed on the current tree:

1. **Terminal invalid `.app` override** — the reason now travels from `macAppInstall` through `OverrideInstallContextReason` into the `override` probe row (`rejected override: <reason>`), and `Discover` returns `ErrNoInstall` immediately. The Linux-gate regression test, the Darwin regression test (compiled), and an independent overlay all confirm that no other install can be substituted.
2. **Platform-neutral bundle tests** — `bundle_test.go` exists untagged and the Linux required gate executes the parser, resolver-rejection, override-path, bundle-scan, and standard-directory tests; `bundle_unix_test.go` holds the `!windows` assertions; newest selection, mac stage row order, and `macAppDirs` are proven on Linux; the Darwin fixed-row order test exists and compiles.

The previously reported warnings are also closed: inside-bundle spellings are rejected with actionable reasons (WR-02), the plist read is regular-file-guarded and size-bounded so a FIFO cannot block (WR-03), newest/row-order/app-dir coverage exists (WR-05), the scan is glob-free (IN-01), the cross-platform `.app` interception is documented and pinned (IN-02), and the comments/help text match the implementation (IN-03). All build, vet, lint, test, experiments, secret-scan, docs, tidy, and cross-platform gates run green; the full repository race suite is green.

---

_Verified: 2026-12-04T21:59:47Z_
_Verifier: Claude (gsd-verifier)_

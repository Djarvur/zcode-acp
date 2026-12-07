---
phase: 12-macos-bundle-discovery-overrides
verified: 2026-12-07T10:58:43Z
status: passed
score: 13/13 must-haves verified
covered_files: [".planning/phases/12-macos-bundle-discovery-overrides/12-01-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-01-SUMMARY.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-02-SUMMARY.md", ".planning/tdd/12-02-task1-red.json", "cmd/zcode-acp/main.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/discovery_windows_model.go", "internal/supervisor/discovery_windows_test.go", "internal/supervisor/e2e_test.go", "internal/supervisor/spawn_test.go", "test/realdesktop/apicycle_test.go"]
covered_digest: "v4:sha256:ea50600f6a761d6562430fcdb74b001da0907bfdf4870333c63dc583339b4788"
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
    reason: "Pre-existing discovery hardening gap, not a regression: `internal/supervisor/discover.go` is unchanged since the prior verified timestamp (last commit `392b69c`) and the behavior predates the 12-02 gap round. Outside the MDISC-01/MDISC-02 contract, which hardens `Contents/Info.plist` only. Reproduced at the prior pass with a `go test -overlay` FIFO test. Recommend a follow-up using `readRegularFileBounded` + regular-file admission for the provider table."
    evidence_status: "reproduced at prior pass via go test -overlay (FIFO blocked >2s); code unchanged"
  - finding: "A symlink into a bundle without an `.app` path component maps to the generic explicit install shape"
    category: other
    reason: "Explicitly out of 12-02 scope (backstop must-have T10: 'not re-locked by this plan'). Re-observed this pass; outside the documented accepted override spellings."
    evidence_status: "re-observed this pass via go test -overlay: layout `explicit`, entrypoint `<linkdir>/resources/glm/zcode.cjs`"
  - finding: "Stale comments: `Discover` says every probe appends a row although a rejected override is terminal; `bundle_test.go`'s header still says the scan test lives in `bundle_internal_test.go`"
    category: other
    reason: "Documentation-only inconsistency in unchanged code. Does not affect behavior or the phase goal; recommend a comment fix in a follow-up."
    evidence_status: "code inspection: discover.go:174-178; bundle_test.go:4-9 vs TestScanMacApps at bundle_test.go:402"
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
**Verified:** 2026-12-07T10:58:43Z
**Status:** passed
**Re-verification:** Yes — the previous report went stale because covered test file `internal/supervisor/discover_mac_test.go` changed in `bb43968`

## Changed-Surface Regression Analysis

This pass was triggered because `internal/supervisor/discover_mac_test.go` (a covered file) changed after the prior verification at 2026-12-05T08:13:48Z. Every truth below was re-examined against the current tree; nothing was copied on trust.

| Check | Command / Evidence | Result |
|-------|--------------------|--------|
| Covered-file diff since prior verified timestamp | per-file `git log --since="2026-12-05T08:13:48Z" -- <covered file>` | Only `internal/supervisor/discover_mac_test.go` and `internal/supervisor/spawn_test.go` changed (`bb43968`); every other covered file has no commit |
| `bb43968` scope | `git show bb43968` | Test-only: two `"mac-app"` literals replaced by the existing `fixtureMacAppLayout` constant in `discover_mac_test.go`; new `fixtureSpawnMacAppLayout = "mac-app"` constant plus one use in `spawn_test.go`. No value or behavior change, no production file touched |
| Production discovery surface unchanged | commits touching `bundle.go`, `discover.go`, `discovery_mac_model.go`, `discovery_darwin.go`, `cmd/zcode-acp/main.go`, `test/realdesktop/apicycle_test.go` since prior timestamp | None |
| Module files unchanged | `git log --since=... -- go.mod go.sum` | Empty; `go.mod` still requires only `acp-go-sdk v0.20.0` and `golang.org/x/sys v0.50.0` |
| Darwin / Windows test compile after the test change | `GOOS=darwin GOARCH=arm64 go test -c ./internal/supervisor`; `GOOS=darwin GOARCH=amd64 go test -c`; `GOOS=windows GOARCH=amd64 go test -c` | Exit 0 for all three (the changed files compile on their target platforms) |
| macOS execution of the Darwin-tagged tests | `gh run view 47799939996` (PR #21) | 7/7 jobs success, including macOS arm64 and amd64 `mise run ci`; head `ec70e97` is a descendant of `bb43968`; the only delta `ec70e97..HEAD` is `README.md` + `.planning` docs, so the run covers the current source |
| Fresh fingerprint | `gsd_run query verification.fingerprint ...` | `v4:sha256:ea50600f…`; differs from `1a89bedf…` solely because of the test-only `bb43968` hunks and the added `spawn_test.go` evidence file |

**Conclusion:** the delta is test-only and value-preserving. The discovery surface that produced the 13/13 verdict is byte-identical.

## Goal Achievement

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | Roadmap SC1; 12-01 T1+T2; 12-02 T6 | Discovery finds a valid `ZCode.app` in `/Applications` and `$HOME/Applications` and reports the `Info.plist` version. | ✓ VERIFIED | `macAppDirs` returns exactly `["/Applications", <home>/Applications]` (only `/Applications` for an empty home) — `discovery_mac_model.go:98-105`; `scanMacApps` finds `ZCode*.app` dirs via `os.ReadDir` — `:110-140`; `defaultMacApps` composes them and `DefaultProbers` wires the seam — `discovery_darwin.go:25-29,38-46`; `probeMacApp` validates with `macAppInstall` and selects the newest — `discovery_mac_model.go:29-76`; version comes from `CFBundleShortVersionString` with `CFBundleVersion` fallback — `bundle.go:180-191`. `TestMacAppDirs`, `TestScanMacApps`, `TestMacAppNewestSelection`, `TestMacAppInstall`, `TestParsePlist` PASS on the Linux gate; the Darwin end-to-end `TestMacAppDiscovery` executed green in macOS CI run 47799939996. |
| 2 | Roadmap SC2; 12-01 T3 | Incomplete or invalid discovered bundles are rejected with actionable diagnostics, never selected. | ✓ VERIFIED | Candidate rows read `miss: <app>: <reason naming path/key>` — `discovery_mac_model.go:48-53`; `TestMacAppInstallRejections` (untagged) covers missing/malformed plist, missing key/file, traversal, non-bundle; `TestMacStageRowOrder` asserts the invalid row names `zcode-builtin.json`; Darwin `TestMacAppDiscoveryRejectsInvalid` asserts `ErrNoInstall` plus the actionable row and ran green in macOS CI. |
| 3 | Roadmap SC4; 12-01 T4 | A macOS `.app` selection never invokes AppImage mounting or requires FUSE. | ✓ VERIFIED | `macAppInstall` returns an Install with no `AppImage` field set — `bundle.go:116-122`; `Install.RequiresMount()` is `AppImage != "" && Root == ""` — `discover.go:84-86`; `TestMacAppInstall` asserts `RequiresMount() == false` — `bundle_unix_test.go:37-39`; `acquireMount` passes a non-packed install through — `main.go:1336-1339`; Darwin `PrepareMount` refuses every mount with `ErrAppImageUnsupported` — `mount_darwin.go:47-50`. |
| 4 | Roadmap SC3; 12-01 T5; 12-02 T3 | `--app-server` accepts absolute and CWD-relative `.app`, `Contents`, and `Contents/MacOS/<executable>` spellings; an unsupported inside-bundle spelling is rejected with a reason naming the accepted forms. | ✓ VERIFIED | `macAppOverridePath` absolutizes/cleans before matching, recognizes the three shapes, and returns `matched=true` with a reason for any other path inside a bundle — `bundle.go:240-276`; `TestMacAppOverridePath` (untagged) covers absolute + CWD-relative + `Contents/MacOS` directory + unrelated + empty; `TestMacAppOverrideForms` (`!windows`) asserts identical `Install` for all supported forms and reason-on-rejection. All PASS on the Linux gate. Both `--app-server` help strings still document the forms — `main.go:126-127,326-327`. |
| 5 | Roadmap SC3; 12-01 T6; 12-02 T8 | Existing Linux directory/AppImage/binary override behavior is unchanged for every path not shaped like a macOS bundle; the cross-platform `.app` interception is documented and pinned. | ✓ VERIFIED | `TestOverrideInstall` (11-subtest Linux matrix) PASS this pass; its file and the implementation have no commit since the prior verified timestamp; `OverrideInstall` documents the `.app` policy and the three forms — `discover.go:326-348`; `TestMacAppNamedDirectoryIsRejected` (untagged Linux gate) PASS rejects a `Bundled.app`-named Linux tree with a reason naming `Info.plist` — `bundle_test.go:366-382`. |
| 6 | 12-02 T1 (gap 1) | A configured explicit override naming an invalid `.app` is rejected with its validation reason in the override row, and `Discover` returns `ErrNoInstall` carrying that row instead of selecting any other install. | ✓ VERIFIED | `OverrideInstallContextReason` returns the `macAppInstall` reason — `discover.go:371-387`; `probeOverride` records `rejected override: <reason>` — `:434-453`; `Discover` returns `Install{}, probes, emptyResultError(probes)` immediately — `:191-199`; production `discoverInstall` wires the triple — `main.go:1381-1392`. `TestRejectedMacOverrideIsTerminal` PASS this pass (seeds a valid unpacked tree, proves `ErrNoInstall`, zero Install, a single row naming `Info.plist`); Darwin `TestMacAppInvalidOverrideIsTerminal` also green in macOS CI. |
| 7 | 12-02 T2 | The override seam distinguishes three states end-to-end through production wiring. | ✓ VERIFIED | `Probers.Override` is `func() (Install, string, bool)` with the three-state contract documented — `discover.go:101-109`; `defaultOverride` returns the absent state — `:729-731`; the absent row is exercised by the `noHitSeams` discovery tests and the resolved row by `testOverrideProbePacked` (`discover_test.go:1397-1413`), the rejected row by truth 6; production `discoverInstall` wires the triple — `main.go:1388-1392`; the manual tier does the same — `test/realdesktop/apicycle_test.go:352-357`. |
| 8 | 12-02 T4 | `Contents/Info.plist` is read only after a regular-file check (stat before open, then an opened-descriptor re-check) under a 4 MiB read bound; a FIFO plist is rejected without blocking. | ✓ VERIFIED | `readRegularFileBounded` stats, rejects non-regular, opens, re-checks `f.Stat()`, then `io.ReadAll(io.LimitReader(file, limit+1))` and rejects over-cap — `bundle.go:297-330`; `maxInfoPlistBytes = 4 << 20` — `:56-59`; `readBundleInfo` uses it before any parse or plutil call — `:335-339`; `TestReadBundleInfoRejectsFIFO` PASS re-run this pass. Independent overlay this pass wrote a `maxInfoPlistBytes+1` regular plist and observed `errors.Is(err, errInfoPlistTooLarge)` with `bundle Info.plist exceeds the size cap (4194304 bytes max)`. |
| 9 | 12-02 T5 (gap 2) | `internal/supervisor/bundle_test.go` exists as an untagged in-package test file so the Linux required gate executes the parser/rejection/override-path/scan/standard-dir tests. | ✓ VERIFIED | File exists (431 lines), starts with `//nolint:testpackage`, is `package supervisor`, and carries no build tag — `bundle_test.go:1-2`; the Linux-gate run this pass produced `--- PASS:` for `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath`, `TestMacAppNamedDirectoryIsRejected`, `TestScanMacApps`, `TestMacAppDirs`; `TestScanMacApps` is defined only at `bundle_test.go:402`; executable-bit tests live in `bundle_unix_test.go` (`//go:build !windows`) and the Darwin-only plutil/context test in `bundle_internal_test.go`. |
| 10 | 12-02 T6 | Newest selection (both candidate orders), the mac stage row sequence, and `macAppDirs` wiring are asserted by Linux-gate tests; the full Darwin fixed-row order is asserted by a Darwin test. | ✓ VERIFIED | `TestMacAppNewestSelection` (Linux, PASS) exercises both orders and asserts `4.1.0` wins by Root, Version, and row text — `bundle_unix_test.go:218-242`; `TestMacStageRowOrder` (Linux, PASS) asserts the mac-app row first, one contiguous candidate row per candidate in input order, and the miss row naming the provider path — `:247-275`; `TestMacAppDirs` (Linux, PASS) asserts both standard dirs; `TestMacProbeOrder` (`discover_mac_test.go:227-262`) asserts the fixed rows `override, mac-app, builtin-runtime, builtin-bundled` and candidate contiguity, and executed green in macOS CI run 47799939996. |
| 11 | 12-02 T7 | Windows gate stays green: POSIX-executable-bit and FIFO assertions only in `!windows` files, and the Windows vet passes. | ✓ VERIFIED | `syscall.Mkfifo` appears only in `bundle_unix_test.go` (`//go:build !windows`) — `:195`; executable-bit assertions are in the same file; platform-neutral tests are untagged; `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` exits 0 and the Windows test binary compiles (`go test -c` exit 0) this pass; the Windows CI job is green. |
| 12 | 12-02 T9 (backstop) | The tie-break between two valid bundles that compare equal by version stays first-seen order. | ✓ VERIFIED | Code keeps the incumbent on equal versions (`compareVersions(inst.Version, winner.Version) > 0` only replaces on strictly newer — `discovery_mac_model.go:58`); re-observed this pass with an overlay test: two same-version bundles selected first-seen in both candidate orders (`TestOverlayEqualVersionTieBreak` PASS). |
| 13 | 12-02 T10 (backstop) | A symlink pointing inside a bundle without an `.app`-suffixed path component is not re-locked and may still map to the generic binary branch. | ✓ VERIFIED | `macAppOverridePath` matches lexical components only (absolutize + clean, no `EvalSymlinks`) — `bundle.go:240-276`; `OverrideInstallContextReason` falls through to the directory/binary branches when unmatched — `discover.go:389-426`. Re-observed this pass with an overlay test: a symlink to `Contents/MacOS/ZCode` under a non-`.app` name resolves `layout="explicit"` with entrypoint `<linkdir>/resources/glm/zcode.cjs` (`TestOverlaySymlinkWithoutAppComponent` PASS), matching the plan's flagged limitation. |

**Score:** 13/13 truths verified (0 present, behavior-unverified)

### Deferred Items

None. No gap remains to defer; no later milestone phase is needed for these must-haves. The advisory follow-ups below are pre-existing hardening items outside the MDISC-01/MDISC-02 contract and are not scheduled by this phase.

### Advisory (New Scope, Unevidenced)

New-scope findings inherited from the prior report and re-checked against the current tree. None is a carried-forward gap, and no flagged file changed since the prior verified timestamp; per the Convergence Evidence Gate they are reported, not blocking, and do not revert a completed must-have.

| # | Finding | Category | Why Advisory |
|---|---------|----------|--------------|
| 1 | FIFO `zcode-builtin.json` blocks `describeRevision`/`Discover` (WR-06) | security | Pre-existing on the builtin-provider diagnostics path (`discover.go:635-648` uses unbounded `os.ReadFile`; not `Info.plist`, which the phase contract hardens); `discover.go` unchanged since the prior verified timestamp. Reproduced at the prior pass via `go test -overlay`. Follow-up: reuse `readRegularFileBounded` + regular-file admission for the provider table. |
| 2 | Symlink into a bundle without an `.app` path component maps to the generic explicit install (WR-02, narrowed) | other | Explicitly out of 12-02 scope (backstop T10); already a documented known limitation; re-observed this pass (`layout="explicit"`, wrong entrypoint). Outside the accepted override spellings. |
| 3 | Stale comments contradict the gap change (IN-04) | other | Documentation-only in unchanged code: `discover.go:174-178` claims every probe appends a row although a rejected override is terminal; `bundle_test.go:4-9` still says the scan test lives in `bundle_internal_test.go` although `TestScanMacApps` is in `bundle_test.go:402`. No behavioral impact. |
| 4 | 4 MiB `Info.plist` cap has no in-repo test; D4 coverage claim overstates verification (IN-05) | other | Code is correct and the cap was independently re-observed this pass via an overlay test asserting `errInfoPlistTooLarge`; only the committed-test coverage claim is inaccurate. Recommend adding the regression test. |
| 5 | Stat-then-open window still lets a swapped FIFO block the plist read (IN-06) | security | Residual TOCTOU note in the new guard (`bundle.go:297-330`); requires write access to the bundle directory plus precise timing; no deterministic exploit test. Accept-the-race documented in code is a valid resolution. |

## Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/discover.go` | Reason-carrying override seam, terminal rejection, IN-03 docs | ✓ VERIFIED | 731 substantive lines; triple seam (`:101-109`), terminal `Discover` (`:191-199`), `OverrideInstallContextReason` (`:371-427`), override rows (`:434-473`), mac stages (`:506-508`, `:551-592`); wired from production and tests. Unchanged since prior pass. |
| `internal/supervisor/bundle.go` | Bundle validation, plist parsing, override mapping, guarded bounded read | ✓ VERIFIED | 553 lines; `macAppInstall` (`:77-123`), `macAppOverridePath` + `enclosingMacApp` (`:240-290`), stat/open/re-check/LimitReader guard (`:297-330`), 4 MiB cap (`:56-59`, re-observed), XML plist parser (`:376-553`). Unchanged since prior pass. |
| `internal/supervisor/discovery_mac_model.go` | Platform-neutral mac stage (`probeMacApp`, `macAppDirs`, `scanMacApps`, `dedupeStrings`, row constants) | ✓ VERIFIED | 140 lines, no build tag; wired on Darwin via `probeInstallStage`/`defaultMacApps`; its rules are invoked directly by Linux-gate tests. |
| `internal/supervisor/discovery_darwin.go` | Darwin wiring only | ✓ VERIFIED | 59 lines; `probeInstallStage` delegates to `probeMacApp` (`:19-21`); `defaultMacApps` composes `macAppDirs`+`scanMacApps` (`:25-29`); `DefaultProbers` wires production (`:38-46`). Darwin build/vet pass; macOS CI green. |
| `internal/supervisor/bundle_test.go` | Untagged in-package parser/rejection/override-path/scan/standard-dir tests | ✓ VERIFIED | 431 lines, `package supervisor`, no build tag; six active test functions; all PASS on the Linux gate. |
| `internal/supervisor/bundle_unix_test.go` | `!windows` executable-bit tests, override forms, FIFO, newest, row order | ✓ VERIFIED | 275 lines; `//go:build !windows`; five active test functions; all PASS on the Linux gate. |
| `internal/supervisor/bundle_internal_test.go` | Darwin-only plutil/context test | ✓ VERIFIED | 41 lines, Darwin tag; only `TestReadBundleInfoBinaryContext`; compiled and executed green in macOS CI. |
| `internal/supervisor/discover_mac_test.go` | Darwin fixed-row order, terminal override regression, updated seam stubs | ✓ VERIFIED | 399 lines, Darwin tag; seven active test functions including `TestMacProbeOrder`; the `bb43968` fixture-constant change is value-preserving; compiled and executed green in macOS CI. |
| `internal/supervisor/spawn_test.go` | Non-Windows spawn contract incl. the mac-app launcher choice | ✓ VERIFIED | 364 lines, `!windows`; `fixtureSpawnMacAppLayout` (`:54-57`) now feeds `TestSpawnArgvForInstallMacApp` (`:324-337`); full supervisor race suite PASS and macOS CI green. |
| `internal/supervisor/discover_test.go` | Linux terminal-override regression and seam stubs | ✓ VERIFIED | 1515 lines, Linux tag; `TestRejectedMacOverrideIsTerminal` PASS (`:1475-1515`); `TestOverrideInstall` matrix PASS; no skips. |
| `cmd/zcode-acp/main.go` | Production reason-carrying wiring and macOS `--app-server` help | ✓ VERIFIED | `discoverInstall` wires `OverrideInstallContextReason` (`:1381-1392`); both help strings name the macOS forms (`:126-127`, `:326-327`); `acquireMount` mount-free pass-through (`:1336-1339`); builds for Linux and both Darwin arches. |
| `test/realdesktop/apicycle_test.go` | Manual-tier three-value closure | ✓ VERIFIED | Closure calls `OverrideInstallContextReason` (`:352-357`); `go vet -tags realdesktop ./test/realdesktop` passes. |

## Key Link Verification

`verify.key-links` reports 2/2 for 12-01 and 0/4 for 12-02 (the 12-02 entries use prose `via` text with no `pattern:` key, exactly as at the prior pass; the verb matches the target path name against source text). All four 12-02 links were verified manually against the current code.

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/bundle.go` | `internal/supervisor/discover.go` | `macAppOverridePath` rejection reason → `OverrideInstallContextReason` → `probeOverride` row → terminal `Discover` | ✓ WIRED | Mapping returns `(reason, matched)` (`bundle.go:240-276`); mapper consumes it (`discover.go:376-387`); row builds `rejected override:` (`:444-453`); `Discover` aborts (`:191-199`). Exercise: `TestRejectedMacOverrideIsTerminal` PASS. |
| `internal/supervisor/discover.go` | `cmd/zcode-acp/main.go` | `Probers.Override func() (Install, string, bool)` wired to `OverrideInstallContextReason` | ✓ WIRED | Production closure at `main.go:1388-1392`; manual tier at `apicycle_test.go:352-357`; both compile on all three platforms. |
| `internal/supervisor/discovery_mac_model.go` | `internal/supervisor/discovery_darwin.go` | `probeInstallStage` delegates to `probeMacApp`; `defaultMacApps` composes `macAppDirs` with `scanMacApps` | ✓ WIRED | `discovery_darwin.go:19-29`; Darwin vet/build pass, macOS CI green. |
| `internal/supervisor/bundle_test.go` | `internal/supervisor/bundle.go` | Untagged in-package tests (`parsePlistDict`, `macAppInstall`, `macAppOverridePath`) executed by the Linux required gate | ✓ WIRED | `TestParsePlist`, `TestMacAppInstallRejections`, `TestMacAppOverridePath` produced Linux-gate PASS lines this pass. |
| `internal/supervisor/discover.go` | `internal/supervisor/spawn.go` | `Install.Binary/Entrypoint` feed `SpawnArgv` unchanged | ✓ WIRED | `verify.key-links` 12-01 reports the pattern found in the target; mac installs carry the bundle binary/entrypoint validated by `macAppInstall`; Darwin `TestMacAppSpawnContract` green in CI. |

## Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `bundle.go` | `Install.Version` | XML `Contents/Info.plist` parsed in-process (`CFBundleShortVersionString`, fallback `CFBundleVersion`); Darwin-only plutil fallback for binary plists | Yes — `TestMacAppInstall` asserts `4.0.0` and the build-version fallback; `TestParsePlist` parses a realistic Electron plist | ✓ FLOWING |
| `bundle.go` | `Install.Binary` / `Install.Entrypoint` | `CFBundleExecutable` under `Contents/MacOS` plus the fixed `Contents/Resources/glm/zcode.cjs`, both stat-validated | Yes — resolver tests assert the exact paths; traversal is rejected | ✓ FLOWING |
| `discovery_mac_model.go` | Candidate app list | Production `macAppDirs` + `os.ReadDir` `scanMacApps` over real directories; tests inject temp-dir trees through `MacApps` | Yes — `TestScanMacApps`/`TestMacAppDirs` assert the real scan/dir behavior; production wiring is a direct composition | ✓ FLOWING |
| `discover.go` | `Install.BuiltinFile` (mac) | `<app>/Contents/Resources/config/provider/zcode-builtin.json` via `macBundledBuiltinPath`/`probeBuiltinBundled` | Yes — app-relative path asserted by `TestMacAppDiscovery` and `TestMacStageRowOrder` | ✓ FLOWING |
| `discover.go` | Override probe row | `Probers.Override` triple from the production mapper | Yes — row text (`no override configured` / `rejected override: <reason>` / `found: ...`) exercised by Linux and Darwin tests | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Phase-12 named tests on the Linux gate | `go test -count=1 -v ./internal/supervisor -run '^(TestRejectedMacOverrideIsTerminal\|TestMacAppOverridePath\|TestMacAppNamedDirectoryIsRejected\|TestMacAppInstallRejections\|TestParsePlist\|TestMacAppInstall\|TestMacAppOverrideForms\|TestOverrideInstall\|TestReadBundleInfoRejectsFIFO\|TestMacAppNewestSelection\|TestMacStageRowOrder\|TestMacAppDirs\|TestScanMacApps)$'` | 13 top-level `--- PASS:` lines, 0 FAIL, exit 0 | ✓ PASS |
| Named tests under the race detector | same set with `-race` | exit 0, `ok ... 1.267s` | ✓ PASS |
| Full supervisor package, race | `go test -race -count=1 ./internal/supervisor` | `ok ... 6.496s` | ✓ PASS |
| Full Linux suite | `go test ./... -count=1` | One unrelated failure: `internal/turn TestStallWatchdogHoldsWhileHumanAskPending` (timing-sensitive watchdog test; `session/stop` frames = 0 under full-suite parallel load). All phase packages green (`internal/supervisor`, `cmd/zcode-acp`, `internal/acpfront`). The failing test passes in isolation (0.538s; package alone 8.435s) and its file predates this phase (last changed 2026-11-29, not in the phase diff); the Linux CI gate passed at `ec70e97`. | ℹ️ INFO — unrelated flake, outside phase scope (passes in isolation and CI) |
| Equal-version tie-break (backstop T9) | `go test -overlay=... -run TestOverlayEqualVersionTieBreak` (two same-version bundles, both orders) | PASS — first-seen wins in both orders | ✓ PASS |
| Symlink-without-`.app` (backstop T10) | `go test -overlay=... -run TestOverlaySymlinkWithoutAppComponent` | PASS — `layout="explicit"`, entrypoint `<linkdir>/resources/glm/zcode.cjs` (known limitation reproduced) | ✓ PASS |
| 4 MiB plist bound | `go test -overlay=... -run TestOverlayPlistSizeCap` on a `maxInfoPlistBytes+1` regular plist | PASS — `errInfoPlistTooLarge`: `bundle Info.plist exceeds the size cap (4194304 bytes max)` | ✓ PASS |
| Linux build | `go build ./...` | exit 0 | ✓ PASS |
| Darwin builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64\|amd64 go build ./...` | exit 0 both | ✓ PASS |
| Darwin vet | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows vet | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go vet ./internal/supervisor` | exit 0 | ✓ PASS |
| Windows test compile | `CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go test -c -o /tmp/supervisor-win-12re.test.exe ./internal/supervisor` | exit 0 | ✓ PASS |
| Darwin test compile | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64\|amd64 go test -c -o /tmp/supervisor-darwin-12re.test ./internal/supervisor` | exit 0 both (includes `discover_mac_test.go`, `bundle_internal_test.go`, `bundle_unix_test.go`, `spawn_test.go`) | ✓ PASS |
| macOS CI execution | `gh run view 47799939996` (PR #21) | all 7 jobs success, including macOS arm64 + amd64 `mise run ci` (`go test -race -count=1 ./...` with native tags); head `ec70e97` contains `bb43968` | ✓ PASS |
| Manual-tier vet | `go vet -tags realdesktop ./test/realdesktop` | exit 0 | ✓ PASS |
| Lint | `golangci-lint run ./internal/supervisor/... ./cmd/zcode-acp/...` | `0 issues.` | ✓ PASS |
| Module stability | `git log --since="2026-12-05T08:13:48Z" -- go.mod go.sum` | empty | ✓ PASS |

## Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files and no probe declarations in the phase PLAN/SUMMARY. This is not a migration or probe-script phase.

## Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/bundle_test.go` | MDISC-01, MDISC-02 | 6 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `internal/supervisor/bundle_unix_test.go` | MDISC-01, MDISC-02 | 5 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `internal/supervisor/bundle_internal_test.go` | MDISC-01 | 1 func | 0 | No | Behavioral (cancellation) | PASS — executed macOS CI |
| `internal/supervisor/discover_mac_test.go` | MDISC-01, MDISC-02 | 7 funcs | 0 | No | Value/behavioral | PASS — executed macOS CI |
| `internal/supervisor/discover_test.go` | MDISC-02 | 22 funcs | 0 | No | Value/behavioral | PASS — executed on Linux gate |
| `test/realdesktop/apicycle_test.go` | MDISC-01, MDISC-02 | manual tier | guarded manual skips only | No | Behavioral | PASS — vet/compile; manual tier by design |

- Disabled tests on requirements: 0 → no blocker. The only `t.Skip` calls in the package are the intentional manual-tier guards in `appimage_realdesktop_test.go` (not part of the phase-12 requirement map).
- Circular patterns detected: 0 — fixtures are hand-written temp trees; expected values are literals.
- Insufficient assertions: 0 — resolver tests assert exact Root/Binary/Entrypoint/Layout/Version and mount-free state; ordering tests assert exact row names/sequence.
- Coverage quantity: 13 phase-12 named tests PASS at top level this pass (Task 1: 1; Task 2: 8; Task 3: 7 gates all represented).
- Known coverage note: the 4 MiB cap has no committed test (IN-05); behavior independently re-observed via overlay this pass.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-01 | 12-01, 12-02 | Discovery finds `/Applications/ZCode.app` and `$HOME/Applications/ZCode.app`, validates the bundle, and reads its version from `Info.plist`. | ✓ SATISFIED | Observable truths 1, 2, 3, 8, 10, 12; `macAppDirs`/`scanMacApps`/`probeMacApp`/`macAppInstall` wired and tested; parser/version/cap behavior executes on Linux; the Darwin end-to-end tests executed green in macOS CI. |
| MDISC-02 | 12-01, 12-02 | `--app-server` accepts a macOS `.app`, its `Contents`, its `Contents/MacOS/<executable>`, and existing Linux layouts without regression. | ✓ SATISFIED | Observable truths 4, 5, 6, 7, 9, 11, 13; all supported spellings resolve identically (absolute and CWD-relative); unsupported inside-bundle spelling rejected; Linux matrix unchanged; invalid override terminal; production wiring unchanged since the prior pass. |

Orphaned requirements: none — `REQUIREMENTS.md` maps only MDISC-01 and MDISC-02 to Phase 12, and both appear in the `requirements` field of both plans. `REQUIREMENTS.md` records both as Complete.

## Prohibitions (must-NOT)

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| 12-02: MUST NOT silently substitute a different discovered install when the explicit override is rejected. | ✓ NOT VIOLATED | Terminal `Discover` path returns immediately with the rejection row (`discover.go:191-199`); `TestRejectedMacOverrideIsTerminal` PASS proves the valid candidate is not selected. |
| 12-02: MUST NOT treat a special file (FIFO, device, or directory) named `Contents/Info.plist` as readable metadata or let it block discovery. | ✓ NOT VIOLATED | `readRegularFileBounded` rejects non-regular files before open and re-checks the descriptor (`bundle.go:297-330`); `TestReadBundleInfoRejectsFIFO` PASS returns `not a regular file` without blocking. (The separate provider-table FIFO path is advisory WR-06, not this prohibition.) |
| 12-02: MUST NOT expand macOS `.app` interception to non-bundle Linux/Windows paths. | ✓ NOT VIOLATED | `TestOverrideInstall` matrix PASS unchanged; `TestMacAppNamedDirectoryIsRejected` pins the deliberate `.app`-named interception; every path without an `.app` component keeps the directory/AppImage/binary branches (`discover.go:389-426`). |
| 12-02: MUST NOT add a module dependency or contact a real ZCode install, Keychain, or paid service in the gap tests; fixtures stay `t.TempDir()`. | ✓ NOT VIOLATED | `go.mod`/`go.sum` unchanged since the prior pass; fixtures are temp trees; the only external process is the Darwin-gated `/usr/bin/plutil`, no network path. |
| 12-01: No new ACP methods, tools, or client features. | ✓ NOT VIOLATED | Phase-12 file set is supervisor discovery/bundle code, main wiring, and tests only; no ACP surface change. |
| 12-01: No real ZCode, Keychain, api.z.ai, or paid-service calls. | ✓ NOT VIOLATED | No network/auth code in the phase surface; only local filesystem reads and the Darwin plutil tool. |
| 12-01: No changes to Linux AppImage/FUSE behavior. | ✓ NOT VIOLATED | Mount code untouched; Linux mount tests pass; mac installs never require a mount (`TestMacAppInstall`). |
| 12-01: No credential material in logs or output. | ✓ NOT VIOLATED | Diagnostics name paths, plist keys, and versions only. |
| 12-01: No changes to stdout contracts or required CI check names. | ✓ NOT VIOLATED | No stdout-path or workflow changes in the phase surface; the CI check set is unchanged. |
| 12-01: No new module dependency. | ✓ NOT VIOLATED | `go.mod` still requires only `acp-go-sdk` and `golang.org/x/sys`; no drift since the prior pass. |

Judgment-tier prohibitions were assessed against the current code plus this pass's test runs; all four 12-02 prohibitions and the six 12-01 prohibitions hold on the current tree.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| phase source files | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in any phase-modified file | — | None — debt-marker gate clean. |
| phase source files | — | No placeholder/empty-implementation stubs; every `return Install{}` / `return []Probe{row}, Install{}, false` is a documented rejection or absent/miss return | — | None. |
| `internal/supervisor/discover.go` | 635-648 | Unbounded `os.ReadFile` in `describeRevision` reachable with a non-regular provider table (WR-06) | ℹ️ INFO | Pre-existing, outside the phase contract; advisory follow-up. |
| `internal/supervisor/discover.go`, `bundle_test.go` | 174-178; 4-9 | Stale comments vs. the terminal-override path and the relocated scan test (IN-04) | ℹ️ INFO | Documentation-only. Advisory follow-up. |
| `internal/supervisor/bundle.go` | 297-330 | Stat-then-open TOCTOU window (IN-06) | ℹ️ INFO | Low-likelihood residual race; accept or harden in a follow-up. Advisory. |
| `internal/turn/humanwait_test.go` | 131 | `TestStallWatchdogHoldsWhileHumanAskPending` flaked once under full-suite parallel load (`session/stop` frames = 0) | ℹ️ INFO | Unrelated to phase 12: file last changed 2026-11-29 (`a505d59`), untouched by this phase; passes in isolation (0.538s) and the Linux CI gate passed at `ec70e97`. Route to the turn owner. |
| `.planning/phases/12-macos-bundle-discovery-overrides/12-REVIEW-DISPOSITION.md` | 54-74 | All 12 review rows still recorded as `open` although the code fixes are independently verified | ℹ️ INFO | Bookkeeping only; does not affect the phase goal. |

No blockers. No warnings classified as affecting must-haves. No disabled tests, circular tests, or insufficient assertions on requirement-linked tests.

## Human Verification

N/A — Infrastructure/foundation phase with no user-facing elements beyond the already-automated CLI mapping. All acceptance criteria are verifiable programmatically, and there are no `⚠️ PRESENT_BEHAVIOR_UNVERIFIED` or abstained `insufficient_spec` truths: all 13 truths have behavioral evidence (Linux-gate tests, macOS CI execution, or direct overlay observation this pass), so no human-verification item is required.

## Gaps Summary

No gaps remain. The gap closure from 12-02 still holds on the current tree:

1. **Terminal invalid `.app` override** — the reason travels from `macAppInstall` through `OverrideInstallContextReason` into the override probe row (`rejected override: <reason>`), and `Discover` returns `ErrNoInstall` immediately. `TestRejectedMacOverrideIsTerminal` PASS this pass; production wiring in `cmd/zcode-acp/main.go` is unchanged.
2. **Platform-neutral bundle tests** — `bundle_test.go` exists untagged and the Linux required gate executes the parser, resolver-rejection, override-path, bundle-scan, and standard-directory tests; `bundle_unix_test.go` holds the `!windows` assertions; newest selection, mac stage row order, and `macAppDirs` are proven on Linux; the Darwin fixed-row order test and all other Darwin-tagged tests executed green in macOS CI run 47799939996.

The only covered files changed since the 13/13 pass are the two test files in `bb43968`, and the change is value-preserving (`"mac-app"` literals replaced by fixture constants). All build, vet, lint, and test gates run this pass are green for the phase surface; the single full-suite failure is an unrelated timing-sensitive test in `internal/turn` that passes in isolation and in CI. The post-verification review's findings (WR-02 symlink limitation, WR-06 provider-table FIFO, IN-04/IN-05/IN-06) are recorded as advisory follow-ups outside the MDISC-01/MDISC-02 contract; none reverts a completed must-have or blocks the phase goal.

### Decision Coverage

Not applicable — no `12-CONTEXT.md` exists for this phase, so there are no trackable decisions to validate.

---

_Verified: 2026-12-07T10:58:43Z_
_Verifier: Claude (gsd-verifier)_

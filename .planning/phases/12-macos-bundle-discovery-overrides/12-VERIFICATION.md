---
phase: 12-macos-bundle-discovery-overrides
verified: 2026-12-03T19:32:23Z
status: gaps_found
score: 5/6 must-haves verified
covered_files: [".planning/phases/12-macos-bundle-discovery-overrides/12-01-PLAN.md", ".planning/phases/12-macos-bundle-discovery-overrides/12-01-SUMMARY.md", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go"]
covered_digest: "v4:sha256:e98990e07e5d757cb85b7ffb6597b078852d0b8c5fced44ec7b4e537da4fc445"
behavior_unverified: 0
overrides_applied: 0
gaps:
  - truth: "Incomplete or invalid bundles are rejected with an actionable reason."
    status: failed
    reason: "Discovered candidates do produce actionable mac-app-candidate rows, but an invalid explicit `.app` override is mapped through macAppInstall and the returned validation reason is discarded. OverrideInstallContext returns (Install{}, false), probeOverride cannot distinguish an unset override from a rejected one, and the row reports 'no override configured'. Discovery then continues and can select a different bundle; the README contract 'the override wins over on-disk discovery' is not kept for invalid overrides."
    artifacts:
      - path: "internal/supervisor/discover.go"
        issue: "OverrideInstallContext (lines 333-357) drops the macAppInstall reason at lines 338-345; probeOverride (lines 389-423) records 'no override configured' at lines 395/401 for both an unset and a rejected override."
      - path: "internal/supervisor/bundle.go"
        issue: "macAppInstall (line 67) produces an actionable path/key-naming reason (verified), but no override caller surfaces it."
    missing:
      - "Carry the rejection reason through the override seam (or a companion seam) and record it in the override probe row, e.g. 'rejected override: <reason>'; fail or loudly report instead of silently falling through to another install."
      - "Add a regression test for an invalid `.app` override (with a valid candidate present on Darwin) proving the rejection reason is surfaced and the explicit override is not silently replaced."
  - truth: "The plan-declared test artifact `internal/supervisor/bundle_test.go` exists and provides bundle-validation and plist-parser coverage."
    status: failed
    reason: "`internal/supervisor/bundle_test.go` does not exist (verify.artifacts: 3/4, exit 1). The equivalent tests live in bundle_internal_test.go and discover_mac_test.go, both behind `//go:build darwin`, so the Linux CI gate compiles bundle.go but executes none of its tests. Plan-required assertions for newest-candidate selection, Darwin fixed-row order, and defaultMacApps standard-dir wiring are also absent."
    artifacts:
      - path: "internal/supervisor/bundle_test.go"
        issue: "File not found."
      - path: "internal/supervisor/bundle_internal_test.go"
        issue: "Holds the resolver/parser tests but is Darwin-tagged (line 1)."
      - path: "internal/supervisor/discover_mac_test.go"
        issue: "Darwin-tagged; TestMacAppDiscovery (lines 128-158) uses two candidates with the same 4.0.0 version, so newest-selection is unproven; there is no fixed-row-order assertion; defaultMacApps (discovery_darwin.go:93) is untested."
    missing:
      - "Add an untagged `internal/supervisor/bundle_test.go` with the platform-neutral macAppInstall/parser table tests (move them off the darwin tag); keep only genuinely Darwin-specific tests (plutil fallback, scanMacApps) tagged, or runtime-skip just those subtests."
      - "Add a Darwin test with two valid candidates of different versions asserting the newest wins by Root and reported version."
      - "Add a Darwin fixed-row-order assertion (override, mac-app, builtin-runtime, builtin-bundled) and a defaultMacApps test asserting /Applications and $HOME/Applications (and /Applications only for an empty home)."
---

# Phase 12: macOS Bundle Discovery & Overrides Verification Report

**Phase Goal:** Users can point the bridge at a standard or explicit ZCode Desktop `.app` installation and receive a validated, versioned backend selection.
**Verified:** 2026-12-03T19:32:23Z
**Status:** gaps_found
**Re-verification:** No — initial verification (no prior VERIFICATION.md existed)

## Goal Achievement

The primary outcome holds: a valid `ZCode.app` (standard-location fixture or explicit `.app`/`Contents`/`Contents/MacOS/<exe>`) resolves to a validated, versioned, AppImage-free `Install`; both Darwin cross-builds compile; the Linux suite is green. Two must-haves fall short: invalid explicit overrides lose their actionable reason, and the plan-declared platform-neutral test artifact is absent while all phase-12 resolver tests are Darwin-tagged.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | Roadmap SC1, plan truth | Discovery finds a valid `ZCode.app` in `/Applications` and `$HOME/Applications`. | ✓ VERIFIED | `defaultMacApps(home)` hardcodes `/Applications` and `<home>/Applications` and globs `ZCode*.app` (`internal/supervisor/discovery_darwin.go:93-123`); `DefaultProbers` wires it (`:136-143`); `probeMacApp` validates every candidate with `macAppInstall` and selects one (`:27-88`); `TestScanMacApps` proves the scan helper. Both hosted macOS jobs (arm64/amd64) ran `mise run ci` green at `df0620d`, whose supervisor tree is byte-identical to HEAD. Caveat: the two-directory list itself has no direct assertion (WR-05). |
| 2 | Roadmap SC1, plan truth | The selected install reports the version from `Contents/Info.plist`. | ✓ VERIFIED | `parsePlistDict` → `bundleVersion` (`internal/supervisor/bundle.go:178-190, 249-472`); Linux overlay harness resolved version `4.0.0` from a realistic Electron plist (booleans, arrays, nested dict) and `4.0.0.10870` via the `CFBundleVersion` fallback; `TestMacAppInstall` asserts `4.0.0`; macOS CI green. |
| 3 | Roadmap SC2, plan truth | Incomplete or invalid bundles are rejected with an actionable reason. | ✗ FAILED | Discovered candidates: yes — `probeMacApp` writes `miss: <app>: <reason>` rows naming the failing path/key, and `TestMacAppDiscoveryRejectsInvalid` asserts the provider path appears. Explicit invalid `.app`: no — the `macAppInstall` reason is discarded (`discover.go:338-345`) and the row says `no override configured` (`discover.go:395/401`); reproduced through production `Discover` on this host. |
| 4 | Roadmap SC4, plan truth | A macOS app install never enters the AppImage/FUSE path. | ✓ VERIFIED | `macAppInstall` returns `AppImage: ""` (`bundle.go:105-112`), so `RequiresMount()` is false; `TestMacAppDiscovery` asserts it; the Linux overlay harness selected a mac-app through `Discover` with `mount=false`; production gate `acquireMount` returns early when `!RequiresMount()` (`cmd/zcode-acp/main.go:1330-1336`); Darwin `PrepareMount` refuses every bundle mount (`internal/supervisor/mount_darwin.go:47-49`). |
| 5 | Roadmap SC3, plan truth | `--app-server` accepts a `.app`, its `Contents` directory, and its `Contents/MacOS` executable. | ✓ VERIFIED | `macAppOverridePath` (`bundle.go:222-247`) maps all three; `OverrideInstallContext` routes them through the validated resolver (`discover.go:333-357`); Linux overlay harness produced an identical `Install` for all three absolute forms plus a symlinked `.app` and an app-rooted relative `<app>/Contents`; `TestMacAppOverrideForms` covers the Darwin matrix. Warning: bare relative inside-bundle spellings and the `Contents/MacOS` directory fall through to an unvalidated explicit shape (WR-02). |
| 6 | Plan truth | Existing Linux directory, AppImage, and binary override behavior is unchanged. | ✓ VERIFIED | Linux `TestOverrideInstall` (11 subtests) passes; full `go test -count=1 ./...` green; Linux overlay harness reproduced the tree, binary, and packed-AppImage shapes. Info: a Linux directory/binary literally named `*.app` is now intercepted and rejected (IN-02), a behavior change for that path class mandated by the plan's Task 3 action; record as a documented deviation. |

**Score:** 5/6 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

| Original phase-12 element | Current shape | Why this is not a gap |
|---|---|---|
| `mac-app` probe and `MacApps` seam inside `discover.go` | `probeMacApp`/`defaultMacApps`/`scanMacApps` in `internal/supervisor/discovery_darwin.go`, dispatched through `Probers.probeInstallStage` | The platform split (Windows/Darwin stages) preserved the ordering contract: override first, then the mac stage, then `builtin-runtime`/`builtin-bundled`; a mac winner still never reaches the AppImage stage. |
| `Install.Binary/Entrypoint` directly fed to `SpawnArgv` | `SpawnArgvForInstall` (phase 13) prefers a host Node launcher for `mac-app` and otherwise falls back to the unchanged `SpawnArgv` | `SpawnArgv` is unchanged and `TestMacAppSpawnContract` still asserts the phase-12 argv `[Contents/MacOS/ZCode, Contents/Resources/glm/zcode.cjs, app-server, --stdio]`. |
| Plan's test files `bundle_test.go` / mac tests in `discover_test.go` | `bundle_internal_test.go` / `discover_mac_test.go` | Coverage exists, but under Darwin build tags — this is reported as a genuine gap above, not waived as evolution. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/bundle.go` | Bundle validation, Info.plist parsing, app Install construction | ✓ VERIFIED | Exists, 470 substantive lines; `macAppInstall`, XML plist parser, bounded `plutil` fallback, path-traversal guard, regular/executable checks; wired from `OverrideInstallContext` and `probeMacApp`; exercised on this host through the exported override path. |
| `internal/supervisor/discover.go` | mac-app probe, override forms, app-relative bundled provider lookup | ✓ VERIFIED | Exists, 681 lines; override mapping and rejection paths, mac-aware `probeOverride` row and `probeBuiltinBundled` query (`<app>/Contents/Resources/config/provider/...`). The Darwin probe itself lives in `discovery_darwin.go` after the platform split. |
| `internal/supervisor/bundle_test.go` | Bundle validation and plist parser coverage | ✗ MISSING | `gsd_run query verify.artifacts`: 3/4 passed, exit 1; "File not found". Equivalent tests exist only in Darwin-tagged `bundle_internal_test.go`. |
| `internal/supervisor/discover_test.go` | Discovery/override regression coverage | ✓ VERIFIED | Exists, 21 active Linux test functions, all pass; `TestOverrideInstall` covers the Linux override matrix unchanged. |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/discover.go` | `internal/supervisor/bundle.go` | `probeMacApp` and `OverrideInstall` call `macAppInstall` | ✓ WIRED | `verify.key-links` found the pattern; call sites at `discover.go:338-345` and `discovery_darwin.go:49-63`; the resolver is reachable from production and the tests. |
| `internal/supervisor/discover.go` | `internal/supervisor/spawn.go` | `Install.Binary/Entrypoint` feed `SpawnArgv` unchanged | ✓ WIRED | `verify.key-links` found the pattern in the target; `SpawnArgv` still emits `[Binary, Entrypoint, "app-server", "--stdio"]`; `TestMacAppSpawnContract` asserts the mac argv. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `bundle.go` | `Install.Version` | XML `Contents/Info.plist` parsed in-process | Yes — harness: `4.0.0`, fallback `4.0.0.10870`; realistic Electron plist accepted | ✓ FLOWING |
| `bundle.go` | `Install.Binary` / `Install.Entrypoint` | `CFBundleExecutable` + fixed Contents paths, `os.Stat`-validated | Yes — harness produced `Contents/MacOS/ZCode` and `Contents/Resources/glm/zcode.cjs` | ✓ FLOWING |
| `discovery_darwin.go` | Candidate app list | `filepath.Glob` over `/Applications` and `<home>/Applications` | Real directories; helper tested with temp-dir fixtures; production dir list inspected | ✓ FLOWING (with WR-05 coverage note) |
| `discover.go` | `Install.BuiltinFile` | `<app>/Contents/Resources/config/provider/zcode-builtin.json` | Yes — harness found the app-relative table, revision 44 | ✓ FLOWING |

### Behavioral Spot-Checks

Executed with a read-only `go test -overlay` harness that injects tests into the package without modifying the tree.

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Valid `.app` resolves to a versioned, mount-free `Install` | overlay `TestVerify12BundleResolver` | `layout=mac-app version=4.0.0 binary=.../Contents/MacOS/ZCode mount=false` | ✓ PASS |
| All three override forms are identical | overlay `TestVerify12BundleResolver` | `Contents`, `Contents/MacOS/ZCode`, symlinked `.app`, app-rooted relative `<app>/Contents` all equal | ✓ PASS |
| Rejection branches reject without a spawnable shape | overlay `TestVerify12BundleRejections` | 9 branches (missing plist/exe key/binary/entrypoint/provider/version, traversal, broken `.app`, missing `.app`) rejected | ✓ PASS |
| Version from a realistic Electron plist | overlay `TestVerify12RealisticElectronPlist` | `version=4.0.0` | ✓ PASS |
| Mac override through production `Discover` | overlay `TestVerify12DiscoverMacOverride` | selected `mac-app 4.0.0`, builtin app-relative `zcode-builtin.json`, `mount=false`; override row names `found: mac-app ... (version 4.0.0)` | ✓ PASS |
| Invalid `.app` override diagnostics | overlay `TestVerify12InvalidMacOverrideDiagnostic` | row = `no override configured`; reason `missing Info.plist` not surfaced | ✗ FAIL (gap 1) |
| `Info.plist` FIFO robustness | overlay `TestVerify12FIFOInfoPlist` | `OverrideInstall` blocked > 3 s | ✗ FAIL (WR-03 warning) |
| Linux override regressions | `go test -count=1 ./internal/supervisor`; overlay `TestVerify12LinuxOverridesUnchanged` | tree/binary/AppImage shapes unchanged | ✓ PASS |
| Darwin mac-stage tests | not runnable on this Linux host | Hosted `pr-sanity` run 45867564207 at `df0620d` succeeded for macOS arm64 and amd64 (`mise run ci` → `go test -race -count=1 ./...`); `internal/supervisor` has no diff `df0620d..HEAD` | ✓ PASS (CI evidence) |

### Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` and no probe declarations in the phase PLAN/SUMMARY; this is not a migration/CLI-probe phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/bundle_internal_test.go` | MDISC-01 | 3 funcs / 12 subtests | 0 | No | Value/behavioral | PASS, but Darwin-tagged only |
| `internal/supervisor/discover_mac_test.go` | MDISC-01, MDISC-02 | 6 funcs | 0 | No | Value/behavioral | PASS, but newest-selection, probe-order, and defaultMacApps assertions absent |
| `internal/supervisor/discover_test.go` | MDISC-02 | 21 funcs | 0 | No | Value/behavioral | PASS |

- Disabled tests on requirements: 0 → no blocker.
- Circular patterns: 0 (fixtures are hand-written; expected values are literal).
- Insufficient assertions: 0 (resolver tests assert exact Root/Binary/Entrypoint/Layout/Version and mount-free state).
- Missing plan-required coverage: 3 (newest-candidate selection, Darwin fixed-row order, `defaultMacApps` standard-dir wiring) → WARNING (folded into gap 2's `missing`).
- Gate coverage: all phase-12 resolver tests are Darwin-tagged; the default Linux gate executes none of them, contradicting `bundle.go`'s header claim ("fully covered on Linux CI"). macOS CI legs do run them.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-01 | 12-01 | Discovery finds `/Applications/ZCode.app` and `$HOME/Applications/ZCode.app`, validates the bundle, and reads its version from `Info.plist`. | ✓ SATISFIED | `defaultMacApps`/`probeMacApp`/`macAppInstall` wired; Linux harness version proof; Darwin tests green in CI (WR-05 coverage note). |
| MDISC-02 | 12-01 | `--app-server` accepts a macOS `.app`, its `Contents`, its `Contents/MacOS/<executable>`, and existing Linux layouts without regression. | ✓ SATISFIED | All three absolute forms resolve identically (harness + `TestMacAppOverrideForms`); Linux override matrix green; Info edge IN-02 (`.app`-named Linux paths) and warning WR-02 (bare relative inside-bundle spellings). |

Orphaned requirements: none — REQUIREMENTS.md maps only MDISC-01 and MDISC-02 to Phase 12, and 12-01-PLAN.md declares both.

### Prohibitions (must-NOT)

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| No new ACP methods, tools, or client features | ✓ NOT VIOLATED | Phase files touch only supervisor discovery/bundle code; no ACP surface changed. |
| No real ZCode, Keychain, api.z.ai, or paid-service calls | ✓ NOT VIOLATED | Bundle code uses `os.Stat`/`ReadFile`/`Glob` and `/usr/bin/plutil` on Darwin only; no network or auth path. |
| No changes to Linux AppImage/FUSE behavior | ✓ NOT VIOLATED (AppImage/FUSE) | Mount code untouched; Linux suite and mount tests pass. Info: the override mapper intercepts `*.app` paths on every OS (IN-02). |
| No credential material in logs or output | ✓ NOT VIOLATED | Diagnostics name paths and plist keys only; no contents; `mise run secret-scan` passes. |
| No changes to stdout contracts or required CI check names | ✓ NOT VIOLATED | No `cmd/` or workflow changes in the phase files; CI job names unchanged. |
| No new module dependency | ✓ NOT VIOLATED | `go.mod` still has exactly `acp-go-sdk v0.20.0` and `golang.org/x/sys v0.50.0`; phase files import stdlib only. |

### Decision Coverage

Not applicable — no `12-CONTEXT.md` exists for this phase, so the decision-coverage gate was skipped.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/supervisor/discover.go` | 338-345, 395/401 | Override rejection reason discarded; row misreports `no override configured` | 🛑 BLOCKER | Gap 1: an invalid explicit `.app` can be silently replaced by another install. |
| `internal/supervisor/bundle.go`, `internal/supervisor/discover.go` | 222-247; 347-357 | Inside-bundle spellings that do not lexically match (`Contents` from inside the app, `Contents/MacOS/<exe>` relative to inside the app, the `Contents/MacOS` directory) fall through to the unvalidated explicit shape with a wrong Entrypoint | ⚠️ WARNING | Plan Task 3 `fails_when` ("any macOS override form is treated as a Linux root/binary") fires for these spellings; reproduced on this host. |
| `internal/supervisor/bundle.go` | 252-256 | `os.ReadFile` on `Contents/Info.plist` without a regular-file/size guard; a FIFO in user-writable `$HOME/Applications` blocks discovery indefinitely | ⚠️ WARNING | Reproduced: `OverrideInstall` blocked > 3 s; plan threat T-12-02's "regular files" mitigation is incomplete for the plist. |
| `internal/supervisor/discovery_darwin.go` | 117-124 | `filepath.Glob` treats the home-directory string as pattern syntax; glob errors discarded | ℹ️ INFO | Silent miss for homes containing `[`, `*`, `?` (IN-01). |
| `internal/supervisor/bundle.go`, `internal/supervisor/discover.go` | 224; 338-345 | `.app` override interception runs on every OS; a Linux directory/binary literally named `*.app` that previously mapped to the explicit shape is now rejected | ℹ️ INFO | IN-02; plan Task 3 mandates the `.app` mapping, so treat as a documented deviation. Reproduced. |
| `internal/supervisor/discover.go`, `cmd/zcode-acp/main.go` | 64, 184-187, 309-322; 125-126, 325 | Stale comments/help text: `Discover` says "Darwin answers an honest diagnostic row"; `Install.Layout` omits `mac-app`; `OverrideInstall` and the flag help omit the macOS forms documented in README | ℹ️ INFO | Documentation drift only (IN-03). |

No `TBD`/`FIXME`/`XXX` debt markers in any phase file; no placeholder/empty-implementation stubs; no disabled tests; no credential-shaped strings.

### Human Verification

N/A — infrastructure/foundation phase with no user-facing UI. The discovery/resolver surface is verified programmatically: Linux behavioral harness on the exported override path, Darwin-tagged tests executed by the green hosted macOS CI legs at `df0620d`, and Darwin cross-build/vet. The SUMMARY's real-machine `/Applications` claim was not independently re-run here (this host is Linux); it is not required for the verdict, and the code path is directly inspected.

### Gaps Summary

The phase's primary promise is delivered: a valid standard or explicit macOS bundle resolves to a validated, versioned, AppImage-free install, the Info.plist version flows through to the Install and diagnostics, and the three documented absolute override forms plus the existing Linux override matrix behave correctly. The tree builds for Linux and both Darwin architectures; the full Linux suite and the hosted macOS/Linux CI gates at `df0620d` are green on the byte-identical supervisor tree.

Two must-haves are not met and block a clean pass:

1. **Actionable rejection on the explicit override path.** `macAppInstall` produces an actionable reason, but `OverrideInstallContext` discards it and `probeOverride` records `no override configured`. With another valid bundle installed, `--app-server /path/to/Broken.app` silently proceeds with a different backend, contradicting the must-have truth and the README's "the override wins" contract. Discovery candidates already emit good `mac-app-candidate` rows; the gap is the override route.
2. **The plan-declared platform-neutral test artifact is missing.** `internal/supervisor/bundle_test.go` does not exist; the resolver/parser tests are Darwin-tagged, so the default Linux gate executes none of them. Plan-required assertions for newest-candidate selection, Darwin fixed-row order, and the two standard app directories are also absent, although the macOS CI legs run the existing Darwin tests.

Non-blocking warnings surfaced by the independent checks and the open phase-12 review: relative inside-bundle override spellings produce a spawnable wrong shape (WR-02), and a FIFO `Info.plist` hangs discovery (WR-03). Both deserve a follow-up; neither changes the verdict.

---

_Verified: 2026-12-03T19:32:23Z_
_Verifier: Claude (gsd-verifier)_

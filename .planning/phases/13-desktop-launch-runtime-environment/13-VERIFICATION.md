---
phase: 13-desktop-launch-runtime-environment
verified: 2026-12-03T19:42:58Z
status: passed
score: 5/5 must-haves verified
covered_files: [".planning/phases/13-desktop-launch-runtime-environment/13-01-PLAN.md", ".planning/phases/13-desktop-launch-runtime-environment/13-01-SUMMARY.md", "cmd/zcode-acp/main.go", "internal/supervisor/discover.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/path.go", "internal/supervisor/path_internal_test.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go"]
covered_digest: "v4:sha256:fa2dc74cf4003c628cf25cee0c91f7b98d1febdd4f0e53a3ce3cfd49d3fb8784"
behavior_unverified: 0
overrides_applied: 0
---

# Phase 13: Desktop Launch & Runtime Environment Verification Report

**Phase Goal:** A selected macOS bundle runs the desktop app-server with the correct host inputs, provider cache, and user tool environment.
**Verified:** 2026-12-03T19:42:58Z
**Status:** passed
**Re-verification:** No — initial verification (no prior VERIFICATION.md existed)

## Goal Achievement

The launch path is real and wired end to end: discovery validates a `ZCode.app` and fills `Install.BuiltinFile` (runtime cache first, bundled copy on a fresh machine); the spawn seam emits the exact `[Binary, Entrypoint, app-server, --stdio]` contract with `ELECTRON_RUN_AS_NODE=1` and the provider table; provider discovery selects the Darwin platform cache and prefers the app's exact version; and `startSupervised` enriches the parent env through a bounded, non-interactive login shell before the allowlist child env is built. All five plan truths (covering the four ROADMAP success criteria) verify.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | ROADMAP SC1, plan truth 1 | A discovered `.app` launches its `Contents/MacOS/<executable>` with `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and the bundled provider table. | ✓ VERIFIED | `macAppInstall` validates and constructs `Binary`/`Entrypoint` from the bundle (`internal/supervisor/bundle.go:67-113`); `SpawnArgv` emits exactly `[Binary, Entrypoint, "app-server", "--stdio"]` (`internal/supervisor/spawn.go:154-156`); `ChildEnv` sets `ELECTRON_RUN_AS_NODE=1` and `ZCODE_BUILTIN_PROVIDER_CONFIG_FILE=install.BuiltinFile` (`spawn.go:183-216`); discovery fills the bundled table on a fresh machine (`discover.go:194-203, 501-542`). A read-only in-repo harness exercised the public API on this host: exact argv, `ELECTRON_RUN_AS_NODE=1`, bundled table, caller PATH, proxy/secret scrub all PASS. `TestMacAppSpawnContract` is Darwin-gated but green in hosted macOS CI (run 45867564207, see spot-checks). |
| 2 | ROADMAP SC2, plan truth 2 | Runtime-provider discovery selects `darwin-aarch64` (arm64) or `darwin-x86_64` (amd64), never `linux-x86_64`. | ✓ VERIFIED | `ProviderPlatformDir` maps darwin/arm64→`darwin-aarch64`, darwin/amd64→`darwin-x86_64`, and only linux pairs→linux dirs (`internal/supervisor/provider_platform.go:14-33`); `TestProviderPlatformDir` passes locally. Darwin `DefaultProbers` sets `RuntimeProviderPlatform: hostProviderPlatform()` (`discovery_darwin.go:129-144`) and `probeBuiltinRuntime` honors that override (`discover.go:432-444`). Harness discovery with the Darwin platform selected the Darwin cache and the `builtin-runtime` row never named `linux-x86_64`. |
| 3 | ROADMAP SC2, plan truth 3 | The builtin path used for the revision is the exact `BuiltinFile` passed to the backend. | ✓ VERIFIED | `cmd/zcode-acp/main.go` passes the same discovered `inst` to `startSupervised` (`:1083`) and `buildFront`/`AuthConfig.Install` (`:1110, :972`); `ChildEnv` writes `install.BuiltinFile` (`spawn.go:202-204`); `SnapshotBuilder.Build`/`BuildAccount` read that file and compute `supervisor.BuiltinRevision(install.BuiltinFile, rev)` (`internal/hostsvc/snapshot.go:145-160, 250`). Harness proved the revision hashes the exact path and differs for a different path; `TestSnapshotBuildUsesRecordedBuiltinFile` and `TestAccountBuildUsesRecordedBuiltinFile` pass. |
| 4 | ROADMAP SC3, plan truth 4 | A GUI-launched Orca receives the user's login-shell PATH unioned with the caller PATH. | ✓ VERIFIED | `startSupervised` computes `parentEnv := supervisor.EnrichParentPATH(spawnCtx, os.Environ())` before `ChildEnv` and `SpawnArgvForInstall` (`cmd/zcode-acp/main.go:1420-1422`); `EnrichParentPATH` is Darwin-gated and runs the `-lc` probe, then unions shell entries before caller entries with dedup (`internal/supervisor/path.go:50-82, 266-285`). `TestEnrichParentPATHUnion`, the four fallback subtests, `TestUnionPATH`, and `TestLastNonEmptyLine` pass locally; the real bounded runner is exercised by `TestLoginShellRunnerDescendantStdout` (PASS). `EnrichParentPATH` is a byte-for-byte no-op off Darwin (harness PASS), preserving Linux. |
| 5 | ROADMAP SC4, plan truth 5 | The login-shell probe is non-interactive, bounded, and only PATH reaches the child env; proxies and secrets stay scrubbed. | ✓ VERIFIED | `loginShellArgs` returns exactly `-lc` (never `-i`) and sources `.zshrc`/`.bashrc` with both streams discarded (`path.go:99-111`); bounds are 2 s, 250 ms wait delay, and 64 KiB stdout (`path.go:19-35, 168-220`); the probe env allowlist is PATH/HOME/SHELL/USER/LOGNAME/LANG/LC_ALL (`path.go:117-135`). The backend `ChildEnv` allowlist copies only PATH/HOME and explicitly sets the contract vars, so proxy/arbitrary parent variables never cross (`spawn.go:178-216`). Tests assert `HTTP_PROXY`/`SECRET` do not reach the probe or the child; harness reproduced the same. |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

| Original phase-13 element | Current shape | Why this is not a gap |
|---|---|---|
| Production spawn always used the canonical Electron argv | `startSupervised` now calls `SpawnArgvForInstall`, which prefers a host `node` on the enriched PATH for `mac-app` and otherwise falls back to the unchanged `SpawnArgv`; `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` forces the fallback (`internal/supervisor/spawn.go:158-176`) | The same `Contents/Resources/glm/zcode.cjs` entrypoint runs with `ELECTRON_RUN_AS_NODE=1` and the same bundled provider table; `SpawnArgv` is unchanged and still asserted by `TestMacAppSpawnContract`; the Node choice is covered locally by `TestSpawnArgvForInstallMacApp` and documented in README. Phase 12's verification already recorded this as evolution, not a gap. |
| `hostProviderPlatform` expected in `discover.go` | It lives in the platform-split `discovery_darwin.go` and reaches `probeBuiltinRuntime` through `builtinProviderRelForPlatform()`; `Probers.RuntimeProviderPlatform` remains the override route | The functional wiring — discovery consuming the host platform mapping — is intact and exercised. The plan's key-link literal pattern is simply in the platform file after the split. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/provider_platform.go` | GOOS/GOARCH → runtime-provider platform directory mapping | ✓ VERIFIED | Exists, 33 substantive lines; four supported pairs, empty honest miss otherwise; consumed by Darwin `hostProviderPlatform` and `DefaultProbers`; table test passes. |
| `internal/supervisor/path.go` | Bounded non-interactive login-shell PATH union | ✓ VERIFIED | Exists, 339 substantive lines; Darwin-gated `EnrichParentPATH`, `-lc` probe, env allowlist, 2 s/64 KiB bounds, process-tree cleanup, shell-first dedup union, caller-env fallback; wired from `startSupervised`; unit and real-runner tests pass. |
| `cmd/zcode-acp/main.go` | Enriched parent env before ChildEnv allowlisting | ✓ VERIFIED | `startSupervised` enriches `os.Environ()` and feeds both `ChildEnv` and `SpawnArgvForInstall` (`:1420-1422`); no other app-server spawn path exists (the other `SpawnChild` call is the AppImage mount helper). |

`gsd_run query verify.artifacts`: `all_passed: true`, 3/3, exit 0.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/discover.go` | `internal/supervisor/provider_platform.go` | `probeBuiltinRuntime` uses `builtinProviderRelForPlatform` / the `Probers.RuntimeProviderPlatform` override | ✓ WIRED (manual) | `discover.go:435-444` calls `builtinProviderRelForPlatform()`; Darwin's implementation returns `builtinProviderRoot + "/" + hostProviderPlatform()` (`discovery_darwin.go:146-154`), and `hostProviderPlatform` calls `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`:129-132`). `gsd_run query verify.key-links` reports this link unverified only because the literal pattern `hostProviderPlatform` is not in the two named files; the functional chain is present in the platform file. |
| `cmd/zcode-acp/main.go` | `internal/supervisor/path.go` | `EnrichParentPATH` feeds `ChildEnv` | ✓ WIRED | `main.go:1420-1422` calls `supervisor.EnrichParentPATH(spawnCtx, os.Environ())`, then `supervisor.ChildEnv(inst, parentEnv)`; `verify.key-links` verified the pattern in source. |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `provider_platform.go` | provider platform directory | `runtime.GOOS`/`runtime.GOARCH` via `hostProviderPlatform`; `Probers.RuntimeProviderPlatform` seam | Yes — harness selected `darwin-aarch64`; no hardcoded Linux literal on Darwin | ✓ FLOWING |
| `path.go` | enriched `PATH` | `os.Environ()` → login-shell `-lc` probe → last non-empty line → shell-first union | Yes — union and fallbacks proven with fixture runners; real bounded runner test passes | ✓ FLOWING |
| `spawn.go` | child env (`PATH`, `ELECTRON_RUN_AS_NODE`, `BuiltinFile`) | discovered `Install` + enriched parent env | Yes — bundled table and runtime-cache paths both reach the child; proxies/secrets absent | ✓ FLOWING |
| `hostsvc/snapshot.go` | `basedOnZCodeBuiltinRevision` | `supervisor.BuiltinRevision(install.BuiltinFile, rev)` over the same install used at launch | Yes — hostsvc tests pass; harness showed path-sensitive hashing | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Platform mapping, PATH union/fallbacks, last-line extraction | `go test ./internal/supervisor -run 'TestProviderPlatformDir\|TestEnrichParentPATH\|TestUnionPATH\|TestLastNonEmptyLine' -count=1 -v` | All tests/subtests PASS | ✓ PASS |
| Full supervisor package | `go test -count=1 ./internal/supervisor`; `go test -race -count=1 ./internal/supervisor` | `ok` 3.906 s; `ok` 6.823 s | ✓ PASS |
| Real bounded probe cannot hang on a descendant-held stdout | `go test ./internal/supervisor -run TestLoginShellRunnerDescendantStdout -count=1 -v` | PASS (0.11 s) | ✓ PASS |
| Builtin revision from the recorded file | `go test -count=1 ./internal/hostsvc`; targeted `TestSnapshotBuildUsesRecordedBuiltinFile` / `TestAccountBuildUsesRecordedBuiltinFile` | `ok` 0.389 s; both PASS | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...`; `... amd64 ...` | Both exit 0 | ✓ PASS |
| Darwin tests compile | `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./internal/supervisor`; amd64 | Both compile | ✓ PASS |
| Darwin tests execute on macOS | Hosted `pr-sanity` run 45867564207 at `df0620d`: `macos-arm64` and `macos-amd64` jobs success, `cross-build` success; `mise run ci` includes `go test -race -count=1 ./...` | All jobs success (2026-11-26) | ✓ PASS (CI evidence) |
| macOS CI ran this code | `git diff df0620d..HEAD -- internal/supervisor` (empty); `cmd/zcode-acp/main.go` differs only by the unrelated human-wait observer added after the run | Supervisor tree byte-identical; run covers `TestMacAppSpawnContract`, `TestMacAppProviderCache`, and the Darwin discovery/override tests | ✓ PASS |
| Public-API launch harness (temporary, removed after run) | in-repo `go run` harness over `OverrideInstall`/`Discover`/`SpawnArgv`/`ChildEnv`/`BuiltinRevision` | 23/23 checks PASS: exact argv, `ELECTRON_RUN_AS_NODE=1`, bundled table, fresh-machine fallback, caller PATH verbatim, proxy/secret scrub, exact-version cache preference, Darwin row not linux, Linux selection unchanged, revision path-sensitivity | ✓ PASS |

### Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files exist and the phase PLAN/SUMMARY declare no probes; this is not a migration/CLI-probe phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-03 | 13-01 | A discovered macOS bundle launches the desktop app-server with the correct executable, `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and bundled provider table. | ✓ SATISFIED | Truth 1: bundle validation, exact `SpawnArgv`, `ChildEnv` contract, bundled fallback; harness and tests pass; Node launcher refinement preserves the same entrypoint/env/provider table and keeps the canonical fallback. |
| MDISC-04 | 13-01 | Runtime-provider discovery selects the macOS OS/architecture cache instead of `linux-x86_64`, and the builtin revision matches the path used by the backend. | ✓ SATISFIED | Truths 2 and 3: `ProviderPlatformDir`, Darwin `DefaultProbers`, `probeBuiltinRuntime` exact-version preference, and the same `install.BuiltinFile` feeding both `ChildEnv` and `supervisor.BuiltinRevision`. |
| MDISC-05 | 13-01 | A GUI-launched Orca gives the backend the user's tool `PATH` through a bounded, non-interactive login-shell union while preserving secret/proxy scrubbing. | ✓ SATISFIED | Truths 4 and 5: `EnrichParentPATH` wiring, `-lc` probe, 2 s/64 KiB bounds, env allowlist, shell-first dedup union, `ChildEnv` scrub boundary; tests and harness pass. |

No other requirement IDs are mapped to Phase 13 in `.planning/REQUIREMENTS.md`; no orphaned requirements.

### Test Quality Audit

| Test File | Requirement | Active | Skipped | Circular | Verdict |
|-----------|-------------|--------|---------|----------|---------|
| `internal/supervisor/provider_platform_test.go` | MDISC-04 | 6 subtests | 0 | No | PASS — literal mapping table |
| `internal/supervisor/path_internal_test.go` | MDISC-05 | 6 funcs + subtests | 0 | No | PASS — union/fallbacks/fake-runner assertions; real bounded runner test |
| `internal/supervisor/discover_mac_test.go` | MDISC-03, MDISC-04 | 6 funcs | 0 | No | PASS — Darwin-gated; green in hosted macOS CI on this tree |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`) | MDISC-03 | 1 | 0 | No | PASS — ran locally; Node default plus canonical fallback and non-mac invariance |
| `internal/hostsvc/snapshot_builtinfile_test.go` | MDISC-04 | 2 funcs | 0 | No | PASS — revision derived from the recorded `BuiltinFile` |

No disabled/skipped tests linked to the phase requirements; no circular expected-value generation (fixtures build app trees and assert literal contract values).

### Decision Coverage

SKIPPED — no `13-*-CONTEXT.md` exists, so there is no decisions block to check.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| — | — | None | — | No `TBD`/`FIXME`/`XXX`, no placeholder/coming-soon text, no empty implementations in the phase files. The `return env` fallbacks in `path.go` and the empty-string unknown-platform return are intentional honest-failure paths, not stubs. |

### Human Verification Required

None. Every must-have resolved to VERIFIED. The live end-to-end Orca run against real ZCode (`MORCA-02`) belongs to Phase 16 and is explicitly out of this phase's scope; this phase's mechanism is covered by unit tests, the public-API harness, and hosted macOS CI.

### Gaps Summary

No gaps. All five must-haves behind the four ROADMAP success criteria are verified, all three declared artifacts pass `verify.artifacts` 3/3, and both key links are wired (the `hostProviderPlatform` tool miss is a literal-pattern location issue after the platform split, not a missing connection). Phase 12's own open verification gaps (invalid-override diagnostics, untagged bundle test artifact) concern rejected/invalid overrides and test placement; they do not affect this phase's valid-bundle launch path.

---

_Verified: 2026-12-03T19:42:58Z_
_Verifier: Claude (gsd-verifier)_

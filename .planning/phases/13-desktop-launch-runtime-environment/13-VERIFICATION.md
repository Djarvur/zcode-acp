---
phase: 13-desktop-launch-runtime-environment
verified: 2026-12-05T08:16:01Z
status: passed
score: 5/5 must-haves verified
covered_files: [".planning/phases/13-desktop-launch-runtime-environment/13-01-PLAN.md", ".planning/phases/13-desktop-launch-runtime-environment/13-01-SUMMARY.md", "cmd/zcode-acp/main.go", "internal/acpfront/auth.go", "internal/acpfront/front.go", "internal/acpfront/probe_catalog_internal_test.go", "internal/hostsvc/snapshot.go", "internal/hostsvc/snapshot_builtinfile_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/e2e_test.go", "internal/supervisor/path.go", "internal/supervisor/path_internal_test.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:baab8490417d306b5b5605250618bf589602c09369b718c6e676e98740a234a8"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 5/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 13: Desktop Launch & Runtime Environment Verification Report

**Phase Goal:** A selected macOS bundle runs the desktop app-server with the correct host inputs, provider cache, and user tool environment.
**Verified:** 2026-12-05T08:16:01Z
**Status:** passed
**Re-verification:** Yes — stale-coverage re-check after two later fixes. The prior report (`2026-12-04T22:16:25Z`, passed, 5/5) predates commits `2e5ad62` (text-task reasoning-level fallback; touches `cmd/zcode-acp/main.go`, `internal/acpfront/{front,auth}.go`, a new probe-catalog test) and `78635e5` (verify-release exact version stamp; touches only `cmd/verify-release`). `main.go` is a covered file, so the whole fingerprint was regenerated and all five truths re-checked, not only the previously failed items (the prior report had no `gaps:` list).

## Goal Achievement

The phase-13 launch chain is unchanged at HEAD `83022f1`. The current override seam maps a `.app` to a validated `mac-app` `Install`; discovery fills `BuiltinFile` from the Darwin runtime cache (exact app version first) or the bundle's provider table on a fresh machine; the spawn contract emits the bundle binary/entrypoint with `ELECTRON_RUN_AS_NODE=1` and the paired provider table; the same `Install` feeds the child env and `BuiltinRevision`; and `startSupervised` enriches the parent env through a bounded, non-interactive login shell before the child env allowlist is built.

### Non-interference analysis for the later fixes

`2e5ad62` changed only the text-task arm: the account-provider constants (`main.go:98-107`), the `runOmpText` assembly call site (`main.go:563`), and `textRequest` (`main.go:697-716`), plus the new catalog accessor used exclusively from there. `AdvertisedReasoningLevel` has exactly one non-test caller — `main.go:706` inside `textRequest` — and `recordAdvertisedModels` is reached only from the auth probe reply (`internal/acpfront/auth.go:629`) and the test seam. No diff hunk lands in `discoverInstall` (`main.go:1381`), `startBackend` (`main.go:1067`), `acquireMount` (`main.go:1336`), `startSupervised` (`main.go:1418`), or any supervisor/discovery/PATH file. The only app-server spawn remains `main.go:1448`. `78635e5` is a standalone release-archive checker (`cmd/verify-release`) with no import path into the launch chain. The launch/provider-cache/PATH behavior is therefore unchanged, and its full test set was re-run to confirm no regression.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | ROADMAP SC1, plan truth 1 | A discovered `.app` launches its `Contents/MacOS/<executable>` with `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and the bundled provider table. | ✓ VERIFIED | `macAppInstall` validates the bundle binary from `CFBundleExecutable`, the `glm/zcode.cjs` entrypoint, the `.app` version and the bundled `config/provider/zcode-builtin.json` (`internal/supervisor/bundle.go:77-123`); `SpawnArgv` is exactly `[Binary, Entrypoint, "app-server", "--stdio"]` (`spawn.go:154-156`); `ChildEnv` sets `ELECTRON_RUN_AS_NODE=1` and `ZCODE_BUILTIN_PROVIDER_CONFIG_FILE=install.BuiltinFile` (`spawn.go:183-216`); `Discover` fills the runtime cache first and the bundled table on a fresh machine (`discover.go:179-226, 482-521, 551-592`). Tests `TestMacAppInstall`, `TestMacAppOverrideForms`, `TestSpawnArgvForInstallMacApp` pass; the Darwin-only `TestMacAppSpawnContract` cross-compiles for both Darwin architectures. |
| 2 | ROADMAP SC2, plan truth 2 | Runtime-provider discovery selects `darwin-aarch64` (arm64) or `darwin-x86_64` (amd64), never `linux-x86_64`. | ✓ VERIFIED | `ProviderPlatformDir` maps darwin/arm64→`darwin-aarch64`, darwin/amd64→`darwin-x86_64`, linux pairs→linux dirs, unknown pairs→empty (`internal/supervisor/provider_platform.go:14-35`); `TestProviderPlatformDir` passes all six subtests. Darwin `DefaultProbers` sets `RuntimeProviderPlatform: hostProviderPlatform()` (`discovery_darwin.go:38-46`), `hostProviderPlatform` delegates to `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`discovery_darwin.go:32-34`), and `builtinProviderRelForPlatform` builds the cache root from it (`discovery_darwin.go:49-56`); `probeBuiltinRuntime` also honors the `Probers.RuntimeProviderPlatform` override (`discover.go:484-489`). |
| 3 | ROADMAP SC2, plan truth 3 | The builtin path used for the revision is the exact `BuiltinFile` passed to the backend. | ✓ VERIFIED | `startBackend` resolves `inst`, `acquireMount` returns it unchanged for a non-AppImage `mac-app` (`cmd/zcode-acp/main.go:1067-1077, 1336-1348`), and the same value goes to `startSupervised` and `buildFront` (`main.go:1089, 1112`); `ChildEnv` writes `install.BuiltinFile` (`spawn.go:202-204`); `Build`/`BuildAccount` call `supervisor.BuiltinRevision(install.BuiltinFile, rev)` (`internal/hostsvc/snapshot.go:160, 250`). `TestSnapshotBuildUsesRecordedBuiltinFile` and `TestAccountBuildUsesRecordedBuiltinFile` pass; the hostsvc package is `ok`. |
| 4 | ROADMAP SC3, plan truth 4 | A GUI-launched Orca receives the user's login-shell PATH unioned with the caller PATH. | ✓ VERIFIED | `startSupervised` computes `parentEnv := supervisor.EnrichParentPATH(spawnCtx, os.Environ())` before `ChildEnv` and `SpawnArgvForInstall` (`cmd/zcode-acp/main.go:1428-1430`). `EnrichParentPATH` is Darwin-gated and delegates to `enrichParentPATH`, which runs the `-lc` probe and unions shell entries before caller entries with dedup (`internal/supervisor/path.go:50-82, 266-285`). `TestEnrichParentPATHUnion`, the four fallback subtests, `TestUnionPATH`, `TestLastNonEmptyLine`, and the real bounded runner test `TestLoginShellRunnerDescendantStdout` (PASS, 0.11 s) all pass; the Linux no-op gate keeps non-Darwin PATH byte-for-byte unchanged. |
| 5 | ROADMAP SC4, plan truth 5 | The login-shell probe is non-interactive, bounded, and only PATH reaches the child env; proxies and secrets stay scrubbed. | ✓ VERIFIED | `loginShellArgs` returns exactly `-lc` (never `-i`) and sources `.zshrc`/`.bashrc` with both streams discarded (`path.go:99-114`); bounds are 2 s timeout (`path.go:22`), 250 ms `WaitDelay` (`path.go:24-25`), and 64 KiB stdout (`path.go:28-29`, enforced by `cappedWriter`/`runLoginShell` at `path.go:137-158, 168-220`); the probe env allowlist is PATH/HOME/SHELL/USER/LOGNAME/LANG/LC_ALL (`path.go:117-134`). Backend `ChildEnv` copies only PATH/HOME and explicitly sets the contract vars, so proxy and arbitrary parent variables never cross (`spawn.go:183-216`); `TestSpawnEnv` asserts the scrub boundary. |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

| Original phase-13 element | Current shape | Why this is not a gap |
|---|---|---|
| Production spawn always used the canonical Electron argv | `startSupervised` calls `SpawnArgvForInstall`, which prefers a host `node` on the enriched PATH for `mac-app` and otherwise falls back to the unchanged `SpawnArgv`; `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` forces the Electron argv (`internal/supervisor/spawn.go:164-176`) | The same `Contents/Resources/glm/zcode.cjs` entrypoint runs with `ELECTRON_RUN_AS_NODE=1` and the same provider table; `SpawnArgv` is unchanged; the Node choice and canonical fallback are covered by `TestSpawnArgvForInstallMacApp`. Recorded as evolution by the prior report and by Phase 12. |
| Override seam was `func() (Install, bool)` | Phase-12 gap closure made it `func() (Install, string, bool)`; `main.go` wires `OverrideInstallContextReason`; an invalid configured override is terminal and never substituted (`discover.go:179-200, 434-475`; `main.go:1381-1398`) | For a valid `.app` the override still resolves the same validated `mac-app` Install; the phase-13 valid-bundle launch path is unchanged. |
| `probeMacApp` and the `.app` scan lived in `discovery_darwin.go` | Moved to the platform-neutral `discovery_mac_model.go`; the Darwin file keeps the OS contact (`probeInstallStage`, `defaultMacApps`, `hostProviderPlatform`) | The stage logic is the same and is executed by the Linux gate (`TestMacStageRowOrder`, `TestMacAppNewestSelection`, `TestMacAppDirs`, `TestScanMacApps` pass); the Darwin wiring is a one-line delegation. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/provider_platform.go` | GOOS/GOARCH → runtime-provider platform directory mapping | ✓ VERIFIED | Exists, substantive; four supported pairs, honest empty miss otherwise; consumed by Darwin `hostProviderPlatform` and the `Probers.RuntimeProviderPlatform` route; table test passes. |
| `internal/supervisor/path.go` | Bounded non-interactive login-shell PATH union | ✓ VERIFIED | Exists, substantive; Darwin-gated `EnrichParentPATH`, `-lc` probe with `.zshrc`/`.bashrc` sourcing, env allowlist, 2 s/250 ms/64 KiB bounds, process-tree cleanup, shell-first dedup union, caller-env fallback; wired from `startSupervised`; unit and real-runner tests pass. |
| `cmd/zcode-acp/main.go` | Enriched parent env before ChildEnv allowlisting | ✓ VERIFIED | `startSupervised` enriches `os.Environ()` and feeds both `ChildEnv` and `SpawnArgvForInstall` (`:1428-1430`); the discovery seam uses `OverrideInstallContextReason` while preserving the same resolved install flow (`:1381-1398, 1067-1112`). No other app-server spawn path exists (the other `SpawnChild` call is the AppImage mount helper). The `2e5ad62` hunks are confined to the text-task arm (see Non-interference analysis). |

`gsd_run query verify.artifacts`: `all_passed: true`, 3/3, exit 0.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/discover.go` | `internal/supervisor/provider_platform.go` | `probeBuiltinRuntime` uses `builtinProviderRelForPlatform` / the `Probers.RuntimeProviderPlatform` override | ✓ WIRED (manual) | `discover.go:484-489` calls `builtinProviderRelForPlatform()` or uses the override; the Darwin implementation (`discovery_darwin.go:49-56`) calls `hostProviderPlatform` (`:32-34`), which calls `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`provider_platform.go:14-35`). `gsd_run query verify.key-links` reports this link unverified only because the plan's literal pattern `hostProviderPlatform` is not in the two named files after the Phase-12 platform split; the functional chain is present, compiled for Darwin, and exercised through the override route by the passing tests. |
| `cmd/zcode-acp/main.go` | `internal/supervisor/path.go` | `EnrichParentPATH` feeds `ChildEnv` | ✓ WIRED | `main.go:1428-1429` calls `supervisor.EnrichParentPATH(spawnCtx, os.Environ())`, then `supervisor.ChildEnv(inst, parentEnv)`; `verify.key-links` verified the pattern in source (exit 0 for this link). |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `provider_platform.go` | provider platform directory | `runtime.GOOS`/`runtime.GOARCH` via `hostProviderPlatform`; `Probers.RuntimeProviderPlatform` seam | Yes — table-tested mapping and override route; no hardcoded Linux literal on the Darwin route | ✓ FLOWING |
| `path.go` | enriched `PATH` | `os.Environ()` → login-shell `-lc` probe → last non-empty line → shell-first union | Yes — union and fallbacks proven with fixture runners; real bounded runner test passes | ✓ FLOWING |
| `spawn.go` | child env (`PATH`, `HOME`, `ELECTRON_RUN_AS_NODE`, builtin/personal provider paths) | discovered `Install` + enriched parent env | Yes — `TestSpawnEnv` proves only allowlisted vars and contract vars reach the child; proxy/env fixtures stay absent | ✓ FLOWING |
| `bundle.go` / `discover.go` | `Install.BuiltinFile` | runtime-provider cache (exact app version preferred) or `Contents/Resources/config/provider/zcode-builtin.json` | Yes — `TestMacAppProviderCache` (Darwin-gated, cross-compiled) exercises exact-version preference; `TestMacAppInstall` proves the bundled table requirement | ✓ FLOWING |
| `hostsvc/snapshot.go` | `basedOnZCodeBuiltinRevision` | `supervisor.BuiltinRevision(install.BuiltinFile, rev)` over the same install used at launch | Yes — hostsvc revision tests pass | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Platform mapping, PATH union/fallbacks/last-line, descendant bound, launcher selection, macOS bundle rules | `go test ./internal/supervisor -run 'TestProviderPlatformDir\|TestEnrichParentPATH\|TestUnionPATH\|TestLastNonEmptyLine\|TestLoginShellRunnerDescendantStdout\|TestSpawnArgvForInstallMacApp\|TestMacAppInstall\|TestMacAppOverrideForms\|TestMacAppNamedDirectoryIsRejected\|TestMacAppDirs\|TestScanMacApps\|TestMacStageRowOrder\|TestMacAppNewestSelection' -count=1 -v` | All tests/subtests PASS (0.132 s) | ✓ PASS |
| Full supervisor package | `go test -count=1 ./internal/supervisor`; `go test -race -count=1 ./internal/supervisor` | `ok` 3.487 s; `ok` 6.938 s | ✓ PASS |
| Builtin revision from the recorded file | `go test -count=1 ./internal/hostsvc` | `ok` 0.359 s | ✓ PASS |
| Text-task fallback is confined to its own path (non-interference regression) | `go test -count=1 ./internal/acpfront`; `go test -count=1 ./cmd/zcode-acp`; targeted `TestAdvertisedReasoningLevel`, `TestOmpTextAccountLevelFallback` | `ok` 148.429 s; `ok` 67.380 s; all new subtests PASS | ✓ PASS |
| Release checker after `78635e5` | `go test -count=1 ./cmd/verify-release` | `ok` 0.130 s | ✓ PASS |
| Full default suite | `go test -count=1 ./...` | All packages `ok`, including `internal/turn` 8.424 s and `cmd/zcode-acp` 69.298 s | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...`; `... amd64 ...`; Linux amd64 | All exit 0 | ✓ PASS |
| Darwin tests compile | `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./internal/supervisor`; amd64; `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./cmd/zcode-acp` | All compile | ✓ PASS |
| Vet on affected packages | `go vet ./internal/supervisor ./internal/hostsvc ./cmd/zcode-acp ./internal/acpfront` | Exit 0 | ✓ PASS |

**Hosted macOS CI status:** the latest `pr-sanity` success is still `46059125535` (2026-11-27), predating the 2026-12-05 commits. Darwin-only tests were therefore cross-compiled but not executed on this Linux verifier host; the platform-neutral macOS rules and the launch/env/revision mechanics were executed here, and the Darwin-specific wiring remains limited to one-line delegations (`probeInstallStage`, `defaultMacApps`, `hostProviderPlatform`) plus the `runtime.GOOS` gate in `EnrichParentPATH`. This is an evidence limitation, not an observed failure.

### Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files exist and the phase PLAN/SUMMARY declare no probes; this is not a migration/CLI-probe phase.

### Test Quality Audit

| Test File | Linked Requirement | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|--------------------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/provider_platform_test.go` | MDISC-04 | 6 subtests | 0 | No | Value | PASS — literal mapping table |
| `internal/supervisor/path_internal_test.go` | MDISC-05 | 6 funcs + subtests | 0 | No | Value/Behavioral | PASS — union/fallbacks/fake-runner assertions; real bounded runner test. WR-07 notes the descendant test asserts only an error, so its error identity is weaker than ideal. |
| `internal/supervisor/discover_mac_test.go` | MDISC-03, MDISC-04 | 7 funcs | 0 | No | Value/Behavioral | PASS — Darwin-gated; the provider-cache test injects the platform override (WR-05), and the spawn-contract test asserts the canonical fallback rather than the shipping Node selector (WR-04). Both gaps are covered by `TestSpawnArgvForInstallMacApp` and the platform-neutral tests. |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`, `TestSpawnEnv`) | MDISC-03 | 2 | 0 | No | Value/Behavioral | PASS — Node default plus canonical fallback, non-mac invariance, and the child env scrub boundary; ran locally. |
| `internal/supervisor/bundle_test.go`, `bundle_unix_test.go` | MDISC-03 (bundle resolution) | 11 funcs | 0 | No | Value/Behavioral | PASS — platform-neutral macOS bundle/override contract tests; ran locally on Linux. |
| `internal/hostsvc/snapshot_builtinfile_test.go` | MDISC-04 | 2 funcs | 0 | No | Value | PASS — revision derived from the recorded `BuiltinFile`. |

**Disabled tests on requirements:** 0 → no blocker. The only `t.Skip` calls in the supervisor package are the manual `realdesktop` acceptance tests, which are unrelated to these requirements.
**Circular patterns detected:** 0 → no blocker. Fixtures build app trees and assert literal contract values; no expected value is generated by the system under test.
**Insufficient assertions:** 0 blockers; 3 warnings (WR-04, WR-05, WR-07) recorded below.

### Decision Coverage

SKIPPED — no `13-*-CONTEXT.md` exists, so there is no decisions block to check.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-03 | 13-01 | A discovered macOS bundle launches the desktop app-server with the correct executable, `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and bundled provider table. | ✓ SATISFIED | Truth 1: bundle validation, exact `SpawnArgv`, `ChildEnv` contract, runtime/bundled provider table; tests pass. The Node launcher refinement preserves the same entrypoint/env/provider table and keeps the canonical fallback. |
| MDISC-04 | 13-01 | Runtime-provider discovery selects the macOS OS/architecture cache instead of `linux-x86_64`, and the builtin revision matches the path used by the backend. | ✓ SATISFIED | Truths 2 and 3: `ProviderPlatformDir`, Darwin `DefaultProbers`, `probeBuiltinRuntime` exact-version preference, and the same `install.BuiltinFile` feeding `ChildEnv` and `supervisor.BuiltinRevision`; tests pass. |
| MDISC-05 | 13-01 | A GUI-launched Orca gives the backend the user's tool `PATH` through a bounded, non-interactive login-shell union while preserving secret/proxy scrubbing. | ✓ SATISFIED | Truths 4 and 5: `EnrichParentPATH` wiring, `-lc` probe, 2 s/250 ms/64 KiB bounds, env allowlist, shell-first dedup union, `ChildEnv` scrub boundary; tests pass. |

No other requirement IDs are mapped to Phase 13 in `.planning/REQUIREMENTS.md`; no orphaned requirements. The only open milestone requirement, `MORCA-02` (live Orca acceptance), is mapped to Phase 16 and is outside this phase's scope.

### Anti-Patterns Found

No `TBD`/`FIXME`/`XXX` markers, no placeholder/coming-soon text, and no empty implementations in the phase files. The `return env` fallbacks in `path.go` and the empty-string unknown-platform return are intentional honest-failure paths, not stubs.

Open code-review findings from `13-REVIEW.md` (`13-REVIEW-DISPOSITION.md`: 11 open, 0 critical) are reported here for visibility. They are pre-existing warnings/info, none is a blocker for the phase goal, and none was introduced by the later fixes:

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/supervisor/path.go` | 210-217 | WR-01: `ErrWaitDelay` discards already-captured PATH | ⚠️ Warning | The union can fall back to the caller PATH when an rc-file descendant holds stdout; normal union behavior is proven and the fallback is bounded/safe. |
| `internal/supervisor/path.go` | 86-96 | WR-02: `safeLoginShell` validates only the basename | ⚠️ Warning | A path-shaped `$SHELL` whose basename is zsh/bash/sh is executed; trusted-environment hardening opportunity. |
| `internal/supervisor/path.go` | 71-81, 99-114, 168-220 | WR-03: last-non-empty-line extraction ignores cap truncation | ⚠️ Warning | A capped/chatty rc file can feed a partial line into PATH; normal single-line probe output is proven. |
| `internal/supervisor/discover_mac_test.go` | 352-416 | WR-04: spawn test locks the fallback, not the shipping launcher | ⚠️ Warning | Test-accuracy gap; shipping selector is covered by `TestSpawnArgvForInstallMacApp`. |
| `internal/supervisor/discover_mac_test.go` | 321-350 | WR-05: Darwin host platform mapping not exercised by a test | ⚠️ Warning | The injected override test does not prove `hostProviderPlatform`; the mapping helper is table-tested and the wiring is inspection-verified. |
| `internal/supervisor/provider_platform.go` | 23-29 | WR-06: Linux arm64 mapping unwired / contradicts Linux probe | ⚠️ Warning | Phase-13 goal is the macOS route; Linux behavior is intentionally unchanged (fixed `linux-x86_64` probe). |
| `internal/supervisor/path_internal_test.go` | 132-152 | WR-07: descendant test can pass on a context timeout | ⚠️ Warning | Test can pass for the wrong reason if `WaitDelay` regresses; the current run completed in 0.11 s, consistent with the intended path. |
| `cmd/zcode-acp/main.go` | 1435-1438 | IN-01: “Node not found” also fires when the Node launcher is disabled | ℹ️ Info | Misleading log message only. |
| `cmd/zcode-acp/main.go` | 1414-1417 | IN-02: `startSupervised` comment describes pre-Phase-13 inputs | ℹ️ Info | Documentation drift. |
| `cmd/zcode-acp/main.go` | 1435 | IN-03: duplicated `"mac-app"` layout literal | ℹ️ Info | Maintainability. |
| `internal/supervisor/path.go` | 137-158 | IN-04: `cappedWriter` duplicates `cappedBuffer` | ℹ️ Info | Duplication. |

No new-scope blocker was raised by this re-verification pass; the `2e5ad62`/`78635e5` diffs contained no debt markers and no stub patterns.

### Advisory (New Scope, Unevidenced)

None. No Step 7 blocker was downgraded; the open review findings above are warnings/info with recorded evidence and do not meet the blocker bar.

### Human Verification Required

N/A — infrastructure/foundation phase with no user-facing elements. All acceptance criteria are verifiable programmatically. The Darwin-only wiring was cross-compiled rather than executed on this host (see the hosted-CI note under Behavioral Spot-Checks); this is an automated-environment evidence limitation, not a manual acceptance item.

### Deferred Items

None. The phase's must-haves are complete; `MORCA-02`'s live Orca run is a separate Phase-16 requirement.

### Gaps Summary

No gaps. The later fixes did not touch the launch chain: `2e5ad62` adds a reasoning-level catalog lookup used only by the text-task `textRequest` arm, and `78635e5` changes only the standalone release-archive checker. Re-running the phase tests, the full supervisor/hostsvc suites, the `cmd/zcode-acp` and `internal/acpfront` suites, the full default suite, and the Darwin cross-builds produced no regression. A valid `.app` still resolves to the validated bundle install, discovery still fills the Darwin cache/bundled provider table and prefers the app's exact version, the same `BuiltinFile` still feeds both the child env and the snapshot revision, and the bounded login-shell PATH union is still wired before `ChildEnv` with the scrub boundary intact.

---

_Verified: 2026-12-05T08:16:01Z_
_Verifier: Claude (gsd-verifier)_

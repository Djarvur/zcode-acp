---
phase: 13-desktop-launch-runtime-environment
verified: 2026-12-04T22:16:25Z
status: passed
score: 5/5 must-haves verified
covered_files: [".planning/phases/13-desktop-launch-runtime-environment/13-01-PLAN.md", ".planning/phases/13-desktop-launch-runtime-environment/13-01-SUMMARY.md", "cmd/zcode-acp/main.go", "internal/hostsvc/snapshot.go", "internal/hostsvc/snapshot_builtinfile_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/e2e_test.go", "internal/supervisor/path.go", "internal/supervisor/path_internal_test.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:b90566380f458ac7a15e17677905d9f734558ed8122b0e7f6c33bc500fa838d7"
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
**Verified:** 2026-12-04T22:16:25Z
**Status:** passed
**Re-verification:** Yes — stale-coverage re-check after the phase-12 gap closure. The previous report (`2026-12-03T19:42:58Z`, passed, 5/5) predates commits `e3a90ee..fd2318f`, which changed covered shared files (`internal/supervisor/discover.go`, `discovery_darwin.go`, `cmd/zcode-acp/main.go`, new `discovery_mac_model.go` and bundle tests) and moved `covered_digest` from `fa2dc74c…` to `b9056638…`. The prior report had no `gaps:` list; the full five truths were re-verified rather than only regression-checked.

## Goal Achievement

The launch chain is still real and wired after the phase-12 gap closure: the current override seam maps a `.app` to a validated `mac-app` `Install`; discovery fills `BuiltinFile` from the Darwin runtime cache (exact app version first) or the bundle's provider table on a fresh machine; the spawn contract emits the bundle binary/entrypoint with `ELECTRON_RUN_AS_NODE=1` and the paired provider table; the same `Install` feeds the child env and `BuiltinRevision`; and `startSupervised` enriches the parent env through a bounded, non-interactive login shell before the allowlist child env is built. A temporary public-API harness on this Linux host reproduced the launch/provider-cache/revision/scrub behavior (34/34 checks); the Darwin-only production wiring is thin and cross-compiles for both Darwin architectures.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | ROADMAP SC1, plan truth 1 | A discovered `.app` launches its `Contents/MacOS/<executable>` with `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and the bundled provider table. | ✓ VERIFIED | `macAppInstall` validates the bundle binary from `CFBundleExecutable`, the `glm/zcode.cjs` entrypoint, the `.app`-version and the bundled `config/provider/zcode-builtin.json` (`internal/supervisor/bundle.go:77-126`); `SpawnArgv` is exactly `[Binary, Entrypoint, "app-server", "--stdio"]` (`spawn.go:154-156`); `ChildEnv` sets `ELECTRON_RUN_AS_NODE=1` and `ZCODE_BUILTIN_PROVIDER_CONFIG_FILE=install.BuiltinFile` (`spawn.go:183-216`); `Discover` fills the runtime cache first and the bundled table on a fresh machine (`discover.go:179-226, 482-547, 551-591`). Harness: exact argv, `ELECTRON_RUN_AS_NODE=1`, paired builtin/personal env, bundled fallback, caller PATH copied, proxy/secret scrub all PASS. Production selects host Node on a `mac-app` when available (see Post-phase Evolution); it still executes the bundle entrypoint with the same contract env and falls back to the unchanged Electron argv. |
| 2 | ROADMAP SC2, plan truth 2 | Runtime-provider discovery selects `darwin-aarch64` (arm64) or `darwin-x86_64` (amd64), never `linux-x86_64`. | ✓ VERIFIED | `ProviderPlatformDir` maps darwin/arm64→`darwin-aarch64`, darwin/amd64→`darwin-x86_64`, linux pairs→linux dirs, unknown pairs→empty (`internal/supervisor/provider_platform.go:14-35`); `TestProviderPlatformDir` passes. Darwin `DefaultProbers` sets `RuntimeProviderPlatform: hostProviderPlatform()` (`discovery_darwin.go:32-46`), `hostProviderPlatform` delegates to `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)`, and `builtinProviderRelForPlatform` builds the cache root from it (`discovery_darwin.go:49-56`); `probeBuiltinRuntime` also honors the `Probers.RuntimeProviderPlatform` override (`discover.go:485-488`). Harness: discovery selected the `darwin-aarch64` cache and the `builtin-runtime` row named `darwin-aarch64`, never `linux-x86_64`. |
| 3 | ROADMAP SC2, plan truth 3 | The builtin path used for the revision is the exact `BuiltinFile` passed to the backend. | ✓ VERIFIED | `startBackend` resolves `inst`, `acquireMount` returns it unchanged for a non-AppImage `mac-app` (`cmd/zcode-acp/main.go:1063-1071, 1332-1349`), and the same value goes to `startSupervised` and `buildFront`/`AuthConfig.Install` (`main.go:1085, 1112`); `ChildEnv` writes `install.BuiltinFile` (`spawn.go:202-204`); `Build`/`BuildAccount` call `supervisor.BuiltinRevision(install.BuiltinFile, rev)` (`internal/hostsvc/snapshot.go:160, 250`). Harness: the revision equals `zcode-builtin:<rev>:sha256(abs(BuiltinFile))` for the exact cache path and differs for the bundled path; both hostsvc revision tests pass. |
| 4 | ROADMAP SC3, plan truth 4 | A GUI-launched Orca receives the user's login-shell PATH unioned with the caller PATH. | ✓ VERIFIED | `startSupervised` computes `parentEnv := supervisor.EnrichParentPATH(spawnCtx, os.Environ())` before `ChildEnv` and `SpawnArgvForInstall` (`cmd/zcode-acp/main.go:1424-1426`). `EnrichParentPATH` is Darwin-gated and delegates to `enrichParentPATH`, which runs the `-lc` probe and unions shell entries before caller entries with dedup (`internal/supervisor/path.go:50-81, 266-285`). `TestEnrichParentPATHUnion`, the four fallback subtests, `TestUnionPATH`, and `TestLastNonEmptyLine` pass; the real bounded runner is exercised by `TestLoginShellRunnerDescendantStdout` (PASS, 0.11 s). Harness: `EnrichParentPATH` is a byte-for-byte no-op on Linux, and `ChildEnv` copies the enriched PATH verbatim. |
| 5 | ROADMAP SC4, plan truth 5 | The login-shell probe is non-interactive, bounded, and only PATH reaches the child env; proxies and secrets stay scrubbed. | ✓ VERIFIED | `loginShellArgs` returns exactly `-lc` (never `-i`) and sources `.zshrc`/`.bashrc` with both streams discarded (`path.go:99-111`); bounds are 2 s timeout, 250 ms `WaitDelay`, and 64 KiB stdout (`path.go:19-35, 159-220`); the probe env allowlist is PATH/HOME/SHELL/USER/LOGNAME/LANG/LC_ALL (`path.go:117-135`). Backend `ChildEnv` copies only PATH/HOME and explicitly sets the contract vars, so proxy and arbitrary parent variables never cross (`spawn.go:183-216`). Tests assert `HTTP_PROXY`/`SECRET` do not reach the probe or the child; harness reproduced the same for `HTTP_PROXY`, `HTTPS_PROXY`, `ALL_PROXY`, `SECRET`, and an arbitrary variable. |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

| Original phase-13 element | Current shape | Why this is not a gap |
|---|---|---|
| Production spawn always used the canonical Electron argv | `startSupervised` calls `SpawnArgvForInstall`, which prefers a host `node` on the enriched PATH for `mac-app` and otherwise falls back to the unchanged `SpawnArgv`; `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` forces the Electron argv (`internal/supervisor/spawn.go:158-176`) | The same `Contents/Resources/glm/zcode.cjs` entrypoint runs with `ELECTRON_RUN_AS_NODE=1` and the same provider table; `SpawnArgv` is unchanged; the Node choice is covered locally by `TestSpawnArgvForInstallMacApp` and the harness, and the canonical fallback by `SpawnArgv`/the no-Node harness case. Recorded as evolution by the prior report and by Phase 12. |
| Override seam was `func() (Install, bool)` | Phase-12 gap closure made it `func() (Install, string, bool)`; `main.go` now wires `OverrideInstallContextReason`; an invalid configured override is terminal and never substituted (`discover.go:179-200, 434-475`; `main.go:1377-1397`) | For a valid `.app` the override still resolves the same validated `mac-app` Install; the harness exercised the current seam end to end and confirmed an invalid bundle fails terminal with the actionable reason. The phase-13 valid-bundle launch path is unchanged. |
| `probeMacApp` and the `.app` scan lived in `discovery_darwin.go` | Moved to the platform-neutral `discovery_mac_model.go`; the Darwin file keeps the OS contact (`probeInstallStage`, `defaultMacApps`, `hostProviderPlatform`) | The stage logic is the same and is now executed by the Linux gate (`TestMacStageRowOrder`, `TestMacAppNewestSelection`, `TestMacAppDirs`, `TestScanMacApps` pass); the Darwin wiring is a one-line delegation. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/provider_platform.go` | GOOS/GOARCH → runtime-provider platform directory mapping | ✓ VERIFIED | Exists, 36 substantive lines; four supported pairs, honest empty miss otherwise; consumed by Darwin `hostProviderPlatform` and the `Probers.RuntimeProviderPlatform` route; table test passes. |
| `internal/supervisor/path.go` | Bounded non-interactive login-shell PATH union | ✓ VERIFIED | Exists, 339 substantive lines; Darwin-gated `EnrichParentPATH`, `-lc` probe with `.zshrc`/`.bashrc` sourcing, env allowlist, 2 s/250 ms/64 KiB bounds, process-tree cleanup, shell-first dedup union, caller-env fallback; wired from `startSupervised`; unit and real-runner tests pass. |
| `cmd/zcode-acp/main.go` | Enriched parent env before ChildEnv allowlisting | ✓ VERIFIED | `startSupervised` enriches `os.Environ()` and feeds both `ChildEnv` and `SpawnArgvForInstall` (`:1424-1426`); the discovery seam now uses `OverrideInstallContextReason` while preserving the same resolved install flow (`:1377-1397, 1063-1112`). No other app-server spawn path exists (the other `SpawnChild` call is the AppImage mount helper). |

`gsd_run query verify.artifacts`: `all_passed: true`, 3/3, exit 0.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/discover.go` | `internal/supervisor/provider_platform.go` | `probeBuiltinRuntime` uses `builtinProviderRelForPlatform` / the `Probers.RuntimeProviderPlatform` override | ✓ WIRED (manual) | `discover.go:482-488` calls `builtinProviderRelForPlatform()` or uses the override; the Darwin implementation (`discovery_darwin.go:49-56`) calls `hostProviderPlatform` (`:32-34`), which calls `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`provider_platform.go:14-35`). `gsd_run query verify.key-links` reports this link unverified only because the plan's literal pattern `hostProviderPlatform` is not in the two named files after the Phase-12 platform split; the functional chain is present and the harness exercised both the host-mapping helper and the override route. |
| `cmd/zcode-acp/main.go` | `internal/supervisor/path.go` | `EnrichParentPATH` feeds `ChildEnv` | ✓ WIRED | `main.go:1424-1425` calls `supervisor.EnrichParentPATH(spawnCtx, os.Environ())`, then `supervisor.ChildEnv(inst, parentEnv)`; `verify.key-links` verified the pattern in source (exit 0 for this link). |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `provider_platform.go` | provider platform directory | `runtime.GOOS`/`runtime.GOARCH` via `hostProviderPlatform`; `Probers.RuntimeProviderPlatform` seam | Yes — harness selected `darwin-aarch64`; no hardcoded Linux literal on the Darwin route | ✓ FLOWING |
| `path.go` | enriched `PATH` | `os.Environ()` → login-shell `-lc` probe → last non-empty line → shell-first union | Yes — union and fallbacks proven with fixture runners; real bounded runner test passes | ✓ FLOWING |
| `spawn.go` | child env (`PATH`, `HOME`, `ELECTRON_RUN_AS_NODE`, builtin/personal provider paths) | discovered `Install` + enriched parent env | Yes — harness: bundled and runtime-cache paths both reach the child; proxies/arbitrary vars absent | ✓ FLOWING |
| `bundle.go` / `discover.go` | `Install.BuiltinFile` | runtime-provider cache (exact app version preferred) or `Contents/Resources/config/provider/zcode-builtin.json` | Yes — harness selected the `4.0.0` cache over `4.9.0`, and the fresh-home case selected the bundled table | ✓ FLOWING |
| `hostsvc/snapshot.go` | `basedOnZCodeBuiltinRevision` | `supervisor.BuiltinRevision(install.BuiltinFile, rev)` over the same install used at launch | Yes — hostsvc tests pass; harness showed path-sensitive hashing of the exact `BuiltinFile` | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Platform mapping, PATH union/fallbacks/last-line, descendant bound, shipping launcher, macOS bundle rules | `go test ./internal/supervisor -run 'TestProviderPlatformDir\|TestEnrichParentPATH\|TestUnionPATH\|TestLastNonEmptyLine\|TestLoginShellRunnerDescendantStdout\|TestSpawnArgvForInstallMacApp\|TestMacAppInstall\|TestMacAppOverrideForms\|TestMacAppNamedDirectoryIsRejected\|TestMacAppDirs\|TestScanMacApps\|TestMacStageRowOrder\|TestMacAppNewestSelection' -count=1 -v` | All tests/subtests PASS (0.126 s) | ✓ PASS |
| Full supervisor package | `go test -count=1 ./internal/supervisor`; `go test -race -count=1 ./internal/supervisor` | `ok` 3.752 s; `ok` 6.409 s | ✓ PASS |
| Builtin revision from the recorded file | `go test -count=1 ./internal/hostsvc`; targeted `TestSnapshotBuildUsesRecordedBuiltinFile` / `TestAccountBuildUsesRecordedBuiltinFile` | `ok` 0.376 s; both PASS | ✓ PASS |
| Full default suite | `go test -count=1 ./...` | All packages `ok`, including `internal/turn` 8.410 s and `cmd/zcode-acp` 73.503 s | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...`; `... amd64 ...` | Both exit 0 | ✓ PASS |
| Darwin tests compile | `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./internal/supervisor`; amd64; `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./cmd/zcode-acp` | All compile | ✓ PASS |
| Linux/Windows regression builds | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...`; linux/arm64; windows/amd64 | All exit 0 | ✓ PASS |
| Public-API launch harness (temporary, removed after run) | in-repo `go run` over `OverrideInstallContextReason`/`Probers.Discover`/`SpawnArgv`/`SpawnArgvForInstall`/`ChildEnv`/`BuiltinRevision`/`EnrichParentPATH` | 34/34 checks PASS: valid `.app` install, Darwin cache, exact-version preference, canonical argv, Node/fallback/disable launcher, contract env, bundled fallback, revision path-sensitivity, terminal invalid override, Linux no-op PATH gate, Linux platform map | ✓ PASS |

**Hosted macOS CI status:** no `pr-sanity` run exists for this exact HEAD (latest success `46059125535`, 2026-11-27, predates the 2026-12-05 phase-12 gap closure). Darwin-only tests were therefore cross-compiled but not executed on this Linux verifier host; the platform-neutral macOS rules and the launch/env/revision mechanics were executed here, and the Darwin-specific wiring is limited to one-line delegations (`probeInstallStage`, `defaultMacApps`, `hostProviderPlatform`) plus the `runtime.GOOS` gate in `EnrichParentPATH`. This is an evidence limitation, not an observed failure.

### Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files exist and the phase PLAN/SUMMARY declare no probes; this is not a migration/CLI-probe phase.

### Test Quality Audit

| Test File | Linked Requirement | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|--------------------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/provider_platform_test.go` | MDISC-04 | 6 subtests | 0 | No | Value | PASS — literal mapping table |
| `internal/supervisor/path_internal_test.go` | MDISC-05 | 6 funcs + subtests | 0 | No | Value/Behavioral | PASS — union/fallbacks/fake-runner assertions; real bounded runner test. WR-07 notes the descendant test asserts only an error, so its error identity is weaker than ideal. |
| `internal/supervisor/discover_mac_test.go` | MDISC-03, MDISC-04 | 7 funcs | 0 | No | Value/Behavioral | PASS — Darwin-gated; the provider-cache test injects the platform override (WR-05), and the spawn-contract test asserts the canonical fallback rather than the shipping Node selector (WR-04). Both gaps are covered by the local harness plus `TestSpawnArgvForInstallMacApp`. |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`) | MDISC-03 | 1 | 0 | No | Value | PASS — Node default plus canonical fallback and non-mac invariance; ran locally. |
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
| MDISC-03 | 13-01 | A discovered macOS bundle launches the desktop app-server with the correct executable, `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and bundled provider table. | ✓ SATISFIED | Truth 1: bundle validation, exact `SpawnArgv`, `ChildEnv` contract, runtime/bundled provider table; harness and tests pass. The Node launcher refinement preserves the same entrypoint/env/provider table and keeps the canonical fallback. |
| MDISC-04 | 13-01 | Runtime-provider discovery selects the macOS OS/architecture cache instead of `linux-x86_64`, and the builtin revision matches the path used by the backend. | ✓ SATISFIED | Truths 2 and 3: `ProviderPlatformDir`, Darwin `DefaultProbers`, `probeBuiltinRuntime` exact-version preference, and the same `install.BuiltinFile` feeding `ChildEnv` and `supervisor.BuiltinRevision`; harness and hostsvc tests pass. |
| MDISC-05 | 13-01 | A GUI-launched Orca gives the backend the user's tool `PATH` through a bounded, non-interactive login-shell union while preserving secret/proxy scrubbing. | ✓ SATISFIED | Truths 4 and 5: `EnrichParentPATH` wiring, `-lc` probe, 2 s/250 ms/64 KiB bounds, env allowlist, shell-first dedup union, `ChildEnv` scrub boundary; tests and harness pass. |

No other requirement IDs are mapped to Phase 13 in `.planning/REQUIREMENTS.md`; no orphaned requirements. The only open milestone requirement, `MORCA-02` (live Orca acceptance), is mapped to Phase 16 and is outside this phase's scope.

### Anti-Patterns Found

No `TBD`/`FIXME`/`XXX` markers, no placeholder/coming-soon text, and no empty implementations in the phase files. The `return env` fallbacks in `path.go` and the empty-string unknown-platform return are intentional honest-failure paths, not stubs.

Open code-review findings from `13-REVIEW.md` (`13-REVIEW-DISPOSITION.md`: 11 open, 0 critical) are reported here for visibility. They are pre-existing warnings/info, none is a blocker for the phase goal, and none was introduced by the phase-12 gap closure:

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/supervisor/path.go` | 208-217 | WR-01: `ErrWaitDelay` discards already-captured PATH | ⚠️ Warning | The union can fall back to the caller PATH when an rc-file descendant holds stdout; normal union behavior is proven and the fallback is bounded/safe. |
| `internal/supervisor/path.go` | 86-95 | WR-02: `safeLoginShell` validates only the basename | ⚠️ Warning | A path-shaped `$SHELL` whose basename is zsh/bash/sh is executed; trusted-environment hardening opportunity. |
| `internal/supervisor/path.go` | 71-81, 99-112, 139-155 | WR-03: last-non-empty-line extraction ignores cap truncation | ⚠️ Warning | A capped/chatty rc file can feed a partial line into PATH; normal single-line probe output is proven. |
| `internal/supervisor/discover_mac_test.go` | 352-416 | WR-04: spawn test locks the fallback, not the shipping launcher | ⚠️ Warning | Test-accuracy gap; shipping selector is covered by `TestSpawnArgvForInstallMacApp` and the harness. |
| `internal/supervisor/discover_mac_test.go` | 321-350 | WR-05: Darwin host platform mapping not exercised by a test | ⚠️ Warning | The injected override test does not prove `hostProviderPlatform`; the mapping helper is table-tested and the wiring is inspection-verified. |
| `internal/supervisor/provider_platform.go` | 23-29 | WR-06: Linux arm64 mapping unwired / contradicts Linux probe | ⚠️ Warning | Phase-13 goal is the macOS route; Linux behavior is intentionally unchanged (fixed `linux-x86_64` probe). |
| `internal/supervisor/path_internal_test.go` | 132-152 | WR-07: descendant test can pass on a context timeout | ⚠️ Warning | Test can pass for the wrong reason if `WaitDelay` regresses; the current run completed in 0.11 s, consistent with the intended path. |
| `cmd/zcode-acp/main.go` | 1429-1432 | IN-01: “Node not found” also fires when the Node launcher is disabled | ℹ️ Info | Misleading log message only. |
| `cmd/zcode-acp/main.go` | 1408-1413 | IN-02: `startSupervised` comment describes pre-Phase-13 inputs | ℹ️ Info | Documentation drift. |
| `cmd/zcode-acp/main.go` | 1429 | IN-03: duplicated `"mac-app"` layout literal | ℹ️ Info | Maintainability. |
| `internal/supervisor/path.go` | 139-158 | IN-04: `cappedWriter` duplicates `cappedBuffer` | ℹ️ Info | Duplication. |

### Advisory (New Scope, Unevidenced)

None. No Step 7 blocker was downgraded; the open review findings above are warnings/info with recorded evidence and do not meet the blocker bar.

### Human Verification Required

None. This is an infrastructure/launch phase with no user-facing manual step; all acceptance mechanics are covered programmatically. The Darwin-only wiring was cross-compiled rather than executed on this host (see the hosted-CI note under Behavioral Spot-Checks); this is an automated-environment evidence limitation, not a manual acceptance item.

### Deferred Items

None. The phase's must-haves are complete; `MORCA-02`'s live Orca run is a separate Phase-16 requirement.

### Gaps Summary

No gaps. The phase-12 gap closure did not regress the phase-13 launch chain: a valid `.app` still resolves to the validated bundle install, discovery still fills the Darwin cache/bundled provider table and prefers the app's exact version, the same `BuiltinFile` still feeds both the child env and the snapshot revision, and the bounded login-shell PATH union is still wired before `ChildEnv` with the scrub boundary intact. The review warnings remain open as tracked robustness/test-quality items, but none prevents the phase goal.

---

_Verified: 2026-12-04T22:16:25Z_
_Verifier: Claude (gsd-verifier)_

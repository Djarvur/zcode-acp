---
phase: 13-desktop-launch-runtime-environment
verified: 2026-12-07T10:55:45Z
status: passed
score: 5/5 must-haves verified
covered_files: [".planning/phases/13-desktop-launch-runtime-environment/13-01-PLAN.md", ".planning/phases/13-desktop-launch-runtime-environment/13-01-SUMMARY.md", "cmd/zcode-acp/main.go", "internal/acpfront/auth.go", "internal/acpfront/front.go", "internal/acpfront/probe_catalog_internal_test.go", "internal/hostsvc/snapshot.go", "internal/hostsvc/snapshot_builtinfile_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/e2e_test.go", "internal/supervisor/path.go", "internal/supervisor/path_internal_test.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:2f6473f39d35bc60edec844c7b40bcb8dc7b07adaed95287cb229c1e453f49a2"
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
**Verified:** 2026-12-07T10:55:45Z
**Status:** passed
**Re-verification:** Yes — stale-coverage re-check after `bb43968` (goconst fixture constants).

## Goal Achievement

The phase-13 launch chain is unchanged at HEAD `a3fbcaf`. The only covered-file delta since the prior verification (`2026-12-05T08:16:01Z`, passed, 5/5) is commit `bb43968`: two test files now use the existing `fixtureMacAppLayout` / a new non-Windows-local `fixtureSpawnMacAppLayout` constant instead of the repeated `"mac-app"` literal. Both constants have the value `"mac-app"`, so the assertions are byte-identical in meaning. Everything below was re-derived from the current code and fresh test runs; no prior verdict was copied forward unchecked.

### Non-interference analysis for the delta

`bb43968` changes only `internal/supervisor/discover_mac_test.go` (`macDocumentedProbeNames` and the `TestMacProbeOrder` switch case) and `internal/supervisor/spawn_test.go` (a new `fixtureSpawnMacAppLayout = "mac-app"` constant used by `TestSpawnArgvForInstallMacApp`). No production file changed. The separate constant is required because `discover_mac_test.go` is `//go:build darwin` while `spawn_test.go` is `//go:build !windows`. `git log --since="2026-12-05T08:16:01Z" -- internal/supervisor cmd/zcode-acp internal/hostsvc internal/acpfront` returns exactly this commit.

The macOS CI run `47799939996` (PR #21) is green at head `ec70e97`, which `git merge-base --is-ancestor` proves is a descendant of `bb43968`: all seven jobs succeeded, including `mise run ci` on macOS arm64 and amd64 (`go test -race -count=1 ./...`), whose logs report `ok github.com/Djarvur/zcode-acp/internal/supervisor`. The Darwin-gated tests (`TestMacAppSpawnContract`, `TestMacAppProviderCache`, `TestMacAppDirs`, `TestScanMacApps`, `TestMacProbeOrder`) therefore ran for real on macOS, closing the evidence limitation the prior report noted.

### Observable Truths

| # | Source | Truth | Status | Evidence |
|---|--------|-------|--------|----------|
| 1 | ROADMAP SC1, plan truth 1 | A discovered `.app` launches its `Contents/MacOS/<executable>` with `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and the bundled provider table. | ✓ VERIFIED | `macAppInstall` validates the bundle binary from `CFBundleExecutable`, the `glm/zcode.cjs` entrypoint, the `.app` version and the bundled `config/provider/zcode-builtin.json` (`internal/supervisor/bundle.go:77-123`); `SpawnArgv` is exactly `[Binary, Entrypoint, "app-server", "--stdio"]` (`spawn.go:154-156`); `ChildEnv` sets `ELECTRON_RUN_AS_NODE=1` and `ZCODE_BUILTIN_PROVIDER_CONFIG_FILE=install.BuiltinFile` (`spawn.go:183-216`); `Discover` fills the runtime cache first and the bundled table on a fresh machine (`discover.go:179-226, 482-522, 551-600`). `TestMacAppInstall` and `TestMacAppOverrideForms` pass on this Linux host; `TestMacAppSpawnContract` passes on macOS CI (run above). |
| 2 | ROADMAP SC2, plan truth 2 | Runtime-provider discovery selects `darwin-aarch64` (arm64) or `darwin-x86_64` (amd64), never `linux-x86_64`. | ✓ VERIFIED | `ProviderPlatformDir` maps darwin/arm64→`darwin-aarch64`, darwin/amd64→`darwin-x86_64`, linux pairs→linux dirs, unknown pairs→empty (`internal/supervisor/provider_platform.go:14-33`); `TestProviderPlatformDir` passes all six subtests. Darwin `DefaultProbers` sets `RuntimeProviderPlatform: hostProviderPlatform()` (`discovery_darwin.go:38-46`), `hostProviderPlatform` delegates to `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`discovery_darwin.go:32-34`), and `builtinProviderRelForPlatform` builds the cache root from it (`discovery_darwin.go:49-56`); `probeBuiltinRuntime` also honors the `Probers.RuntimeProviderPlatform` override (`discover.go:484-489`). `TestMacAppProviderCache` passes on macOS CI. |
| 3 | ROADMAP SC2, plan truth 3 | The builtin path used for the revision is the exact `BuiltinFile` passed to the backend. | ✓ VERIFIED | `startBackend` resolves `inst` (`cmd/zcode-acp/main.go:1067-1077`), `acquireMount` returns it unchanged for a non-AppImage `mac-app` (`main.go:1336-1348`), and the same value goes to `startSupervised` and `buildFront` (`main.go:1089, 1116`); `ChildEnv` writes `install.BuiltinFile` (`spawn.go:202-204`); `buildFront` passes the install as `AuthConfig.Install` (`main.go:960-987`; `internal/acpfront/auth.go:123-125`), and `Build`/`BuildAccount` call `supervisor.BuiltinRevision(install.BuiltinFile, rev)` over it (`internal/hostsvc/snapshot.go:146-160, 250`). `TestSnapshotBuildUsesRecordedBuiltinFile` and `TestAccountBuildUsesRecordedBuiltinFile` pass; the `internal/hostsvc` package is `ok`. |
| 4 | ROADMAP SC3, plan truth 4 | A GUI-launched Orca receives the user's login-shell PATH unioned with the caller PATH. | ✓ VERIFIED | `startSupervised` computes `parentEnv := supervisor.EnrichParentPATH(spawnCtx, os.Environ())` before `ChildEnv` and `SpawnArgvForInstall` (`cmd/zcode-acp/main.go:1428-1430`). `EnrichParentPATH` is Darwin-gated and delegates to `enrichParentPATH`, which runs the `-lc` probe and unions shell entries before caller entries with dedup (`internal/supervisor/path.go:50-82, 266-285`). `TestEnrichParentPATHUnion`, the four fallback subtests, `TestUnionPATH`, `TestLastNonEmptyLine`, and the real bounded runner test `TestLoginShellRunnerDescendantStdout` (PASS, 0.11 s) all pass; the Linux no-op gate keeps non-Darwin PATH byte-for-byte unchanged. |
| 5 | ROADMAP SC4, plan truth 5 | The login-shell probe is non-interactive, bounded, and only PATH reaches the child env; proxies and secrets stay scrubbed. | ✓ VERIFIED | `loginShellArgs` returns exactly `-lc` (never `-i`) and sources `.zshrc`/`.bashrc` with both streams discarded (`path.go:99-114`); bounds are 2 s timeout (`path.go:21`), 250 ms `WaitDelay` (`path.go:25`), and 64 KiB stdout (`path.go:28`, enforced by `cappedWriter`/`runLoginShell` at `path.go:137-158, 168-220`); the probe env allowlist is PATH/HOME/SHELL/USER/LOGNAME/LANG/LC_ALL (`path.go:117-135`). Backend `ChildEnv` copies only PATH/HOME and explicitly sets the contract vars, so proxy and arbitrary parent variables never cross (`spawn.go:183-216`); `TestSpawnEnv` asserts the scrub boundary. |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

| Original phase-13 element | Current shape | Why this is not a gap |
|---|---|---|
| Production spawn always used the canonical Electron argv | `startSupervised` calls `SpawnArgvForInstall`, which prefers a host `node` on the enriched PATH for `mac-app` and otherwise falls back to the unchanged `SpawnArgv`; `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` forces the Electron argv (`internal/supervisor/spawn.go:164-176`) | The same `Contents/Resources/glm/zcode.cjs` entrypoint runs with `ELECTRON_RUN_AS_NODE=1` and the same provider table; `SpawnArgv` is unchanged and is the shipping fallback when Node is absent or the launcher is disabled. Covered by `TestSpawnArgvForInstallMacApp` and `TestMacAppSpawnContract`. Recorded as evolution by the prior reports and by Phase 12. |
| Override seam was `func() (Install, bool)` | Phase-12 gap closure made it `func() (Install, string, bool)`; `main.go` wires `OverrideInstallContextReason`; an invalid configured override is terminal and never substituted (`discover.go:179-200, 434-475`; `main.go:1381-1398`) | For a valid `.app` the override still resolves the same validated `mac-app` Install; the phase-13 valid-bundle launch path is unchanged. |
| `probeMacApp` and the `.app` scan lived in `discovery_darwin.go` | Moved to the platform-neutral `discovery_mac_model.go`; the Darwin file keeps the OS contact (`probeInstallStage`, `defaultMacApps`, `hostProviderPlatform`) | The stage logic is the same and is executed by the Linux gate (`TestMacStageRowOrder`, `TestMacAppNewestSelection`, `TestMacAppDirs`, `TestScanMacApps` pass) and by the macOS CI run; the Darwin wiring is a one-line delegation. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/supervisor/provider_platform.go` | GOOS/GOARCH → runtime-provider platform directory mapping | ✓ VERIFIED | Exists, substantive; four supported pairs, honest empty miss otherwise; consumed by Darwin `hostProviderPlatform` and the `Probers.RuntimeProviderPlatform` route; table test passes. |
| `internal/supervisor/path.go` | Bounded non-interactive login-shell PATH union | ✓ VERIFIED | Exists, substantive; Darwin-gated `EnrichParentPATH`, `-lc` probe with `.zshrc`/`.bashrc` sourcing, env allowlist, 2 s/250 ms/64 KiB bounds, process-tree cleanup, shell-first dedup union, caller-env fallback; wired from `startSupervised`; unit and real-runner tests pass. |
| `cmd/zcode-acp/main.go` | Enriched parent env before ChildEnv allowlisting | ✓ VERIFIED | `startSupervised` enriches `os.Environ()` and feeds both `ChildEnv` and `SpawnArgvForInstall` (`:1428-1430`); the discovery seam uses `OverrideInstallContextReason` while preserving the same resolved install flow (`:1381-1398, 1067-1116`). No other app-server spawn path exists (the other `SpawnChild` call is the AppImage mount helper). |

`gsd_run query verify.artifacts`: `all_passed: true`, 3/3, exit 0.

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `internal/supervisor/discover.go` | `internal/supervisor/provider_platform.go` | `probeBuiltinRuntime` uses `hostProviderPlatform` or the `Probers` override | ✓ WIRED (manual) | `discover.go:484-489` calls `builtinProviderRelForPlatform()` or uses the override; the Darwin implementation (`discovery_darwin.go:49-56`) calls `hostProviderPlatform` (`:32-34`), which calls `ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)` (`provider_platform.go:14-33`). `gsd_run query verify.key-links` reports this link unverified only because the plan's literal pattern `hostProviderPlatform` is not in the two named files after the Phase-12 platform split; the functional chain is present, compiled for Darwin, and exercised through the override route by the passing tests. |
| `cmd/zcode-acp/main.go` | `internal/supervisor/path.go` | `EnrichParentPATH` feeds `ChildEnv` | ✓ WIRED | `main.go:1428-1429` calls `supervisor.EnrichParentPATH(spawnCtx, os.Environ())`, then `supervisor.ChildEnv(inst, parentEnv)`; `verify.key-links` verified the pattern in source (exit 0 for this link). |

`gsd_run query verify.key-links`: 1/2 literal patterns verified (exit 1); the remaining link is manually verified above and its two-step Darwin delegation is exercised on macOS CI.

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|---------------|--------|--------------------|--------|
| `provider_platform.go` | provider platform directory | `runtime.GOOS`/`runtime.GOARCH` via `hostProviderPlatform`; `Probers.RuntimeProviderPlatform` seam | Yes — table-tested mapping and override route; no hardcoded Linux literal on the Darwin route | ✓ FLOWING |
| `path.go` | enriched `PATH` | `os.Environ()` → login-shell `-lc` probe → last non-empty line → shell-first union | Yes — union and fallbacks proven with fixture runners; real bounded runner test passes | ✓ FLOWING |
| `spawn.go` | child env (`PATH`, `HOME`, `ELECTRON_RUN_AS_NODE`, builtin/personal provider paths) | discovered `Install` + enriched parent env | Yes — `TestSpawnEnv` proves only allowlisted vars and contract vars reach the child; proxy/env fixtures stay absent | ✓ FLOWING |
| `bundle.go` / `discover.go` | `Install.BuiltinFile` | runtime-provider cache (exact app version preferred) or `Contents/Resources/config/provider/zcode-builtin.json` | Yes — `TestMacAppProviderCache` (Darwin, passed on macOS CI) exercises exact-version preference; `TestMacAppInstall` proves the bundled table requirement | ✓ FLOWING |
| `hostsvc/snapshot.go` | `basedOnZCodeBuiltinRevision` | `supervisor.BuiltinRevision(install.BuiltinFile, rev)` over the same install used at launch | Yes — hostsvc revision tests pass | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Platform mapping, PATH union/fallbacks/last-line, descendant bound, launcher selection, macOS bundle rules | `go test ./internal/supervisor -run 'TestProviderPlatformDir\|TestEnrichParentPATH\|TestUnionPATH\|TestLastNonEmptyLine\|TestLoginShellRunnerDescendantStdout\|TestSpawnArgvForInstallMacApp\|TestSpawnEnv\|TestMacAppInstall\|TestMacAppOverrideForms\|TestMacAppNamedDirectoryIsRejected\|TestMacAppDirs\|TestScanMacApps\|TestMacStageRowOrder\|TestMacAppNewestSelection' -count=1 -v` | All tests/subtests PASS (0.139 s) | ✓ PASS |
| Full default suite | `go test -count=1 ./...` | All packages `ok`, including `internal/supervisor` 3.667 s, `internal/hostsvc` 0.333 s, `internal/turn` 8.440 s, `cmd/zcode-acp` 63.883 s, `internal/acpfront` 147.956 s; exit 0 | ✓ PASS |
| Lint after the goconst fix | `golangci-lint run ./internal/supervisor/... ./cmd/zcode-acp/...` | `0 issues`, exit 0 | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...`; `... amd64 ...` | Both exit 0 | ✓ PASS |
| Darwin tests compile | `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./internal/supervisor`; amd64; `GOOS=darwin GOARCH=arm64 go test -c -o /dev/null ./cmd/zcode-acp` | All compile | ✓ PASS |
| Vet on affected packages | `go vet ./internal/supervisor ./internal/hostsvc ./cmd/zcode-acp ./internal/acpfront` | Exit 0 | ✓ PASS |

**Hosted macOS CI status:** run `47799939996` (`pr-sanity`, PR #21) is `completed/success` at head `ec70e9763ba563619702f88f81c92c9fd27c9529`; all seven jobs succeeded, including `build / vet / lint / test / tidy (macOS arm64)` and `(macOS amd64)` whose `Canonical CI gate` step runs `mise run ci` = `go test -race -count=1 ./...`. The macOS arm64 log records `ok github.com/Djarvur/zcode-acp/internal/supervisor 3.641s`, so the Darwin-only tests actually executed. `bb43968` is an ancestor of the CI head (verified with `git merge-base --is-ancestor`), so the fixture-constant change is covered by that run.

### Probe Execution

SKIPPED — no `scripts/*/tests/probe-*.sh` files exist and the phase PLAN/SUMMARY declare no probes; this is not a migration/CLI-probe phase.

### Test Quality Audit

| Test File | Linked Requirement | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|--------------------|--------|---------|----------|-----------------|---------|
| `internal/supervisor/provider_platform_test.go` | MDISC-04 | 6 subtests | 0 | No | Value | PASS — literal mapping table |
| `internal/supervisor/path_internal_test.go` | MDISC-05 | 7 funcs + subtests | 0 | No | Value/Behavioral | PASS — union/fallbacks/fake-runner assertions; real bounded runner test. WR-07 notes the descendant test asserts only an error, so its error identity is weaker than ideal. |
| `internal/supervisor/discover_mac_test.go` | MDISC-03, MDISC-04 | 7 funcs | 0 (Darwin build tag, executed in macOS CI) | No | Value/Behavioral | PASS — the provider-cache test injects the platform override (WR-05), and the spawn-contract test asserts the canonical `SpawnArgv` rather than the shipping Node selector (WR-04). Both gaps are covered by `TestSpawnArgvForInstallMacApp` and the platform-neutral tests. The `bb43968` constants preserve the exact row/layout strings. |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`, `TestSpawnEnv`) | MDISC-03 | 2 | 0 | No | Value/Behavioral | PASS — Node default plus canonical fallback, non-mac invariance, and the child env scrub boundary; ran locally. |
| `internal/supervisor/bundle_test.go`, `bundle_unix_test.go` | MDISC-03 (bundle resolution) | 11 funcs | 0 | No | Value/Behavioral | PASS — platform-neutral macOS bundle/override contract tests; ran locally on Linux and on macOS CI. |
| `internal/hostsvc/snapshot_builtinfile_test.go` | MDISC-04 | 2 funcs | 0 | No | Value | PASS — revision derived from the recorded `BuiltinFile`, with a distinct resources-copy hash as the negative control. |

**Disabled tests on requirements:** 0 → no blocker. The only `t.Skip` calls in the supervisor package are the manual `realdesktop` acceptance tests, which are unrelated to these requirements.
**Circular patterns detected:** 0 → no blocker. Fixtures build app trees and assert literal contract values; no expected value is generated by the system under test.
**Insufficient assertions:** 0 blockers; 3 warnings (WR-04, WR-05, WR-07) recorded below.

### Decision Coverage

SKIPPED — no `13-*-CONTEXT.md` exists, so there is no decisions block to check.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MDISC-03 | 13-01 | A discovered macOS bundle launches the desktop app-server with the correct executable, `Contents/Resources/glm/zcode.cjs`, `ELECTRON_RUN_AS_NODE=1`, and bundled provider table. | ✓ SATISFIED | Truth 1: bundle validation, exact `SpawnArgv`, `ChildEnv` contract, runtime/bundled provider table; tests pass (Darwin contract on macOS CI). The Node launcher refinement preserves the same entrypoint/env/provider table and keeps the canonical fallback. |
| MDISC-04 | 13-01 | Runtime-provider discovery selects the macOS OS/architecture cache instead of `linux-x86_64`, and the builtin revision matches the path used by the backend. | ✓ SATISFIED | Truths 2 and 3: `ProviderPlatformDir`, Darwin `DefaultProbers`, `probeBuiltinRuntime` exact-version preference, and the same `install.BuiltinFile` feeding `ChildEnv` and `supervisor.BuiltinRevision`; tests pass. |
| MDISC-05 | 13-01 | A GUI-launched Orca gives the backend the user's tool `PATH` through a bounded, non-interactive login-shell union while preserving secret/proxy scrubbing. | ✓ SATISFIED | Truths 4 and 5: `EnrichParentPATH` wiring, `-lc` probe, 2 s/250 ms/64 KiB bounds, env allowlist, shell-first dedup union, `ChildEnv` scrub boundary; tests pass. |

No other requirement IDs are mapped to Phase 13 in `.planning/REQUIREMENTS.md`; no orphaned requirements. The only open milestone requirement, `MORCA-02` (live Orca acceptance), is mapped to Phase 16 and is outside this phase's scope.

### Anti-Patterns Found

No `TBD`/`FIXME`/`XXX` markers (the `bb43968` diff contains none), no placeholder/coming-soon text, and no empty implementations in the phase files. The `return env` fallbacks in `path.go` and the empty-string unknown-platform return are intentional honest-failure paths, not stubs.

Open code-review findings from `13-REVIEW.md` (`13-REVIEW-DISPOSITION.md`: 11 open, 0 critical) are reported here for visibility. They are pre-existing warnings/info, none is a blocker for the phase goal, and none was introduced by `bb43968`:

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `internal/supervisor/path.go` | 208-217 | WR-01: `ErrWaitDelay` discards already-captured PATH | ⚠️ Warning | The union can fall back to the caller PATH when an rc-file descendant holds stdout; normal union behavior is proven and the fallback is bounded/safe. |
| `internal/supervisor/path.go` | 86-96 | WR-02: `safeLoginShell` validates only the basename | ⚠️ Warning | A path-shaped `$SHELL` whose basename is zsh/bash/sh is executed; trusted-environment hardening opportunity. |
| `internal/supervisor/path.go` | 71-81, 99-114, 168-220 | WR-03: last-non-empty-line extraction ignores cap truncation | ⚠️ Warning | A capped/chatty rc file can feed a partial line into PATH; normal single-line probe output is proven. |
| `internal/supervisor/discover_mac_test.go` | 352-416 | WR-04: spawn test locks the fallback, not the shipping launcher | ⚠️ Warning | Test-accuracy gap; shipping selector is covered by `TestSpawnArgvForInstallMacApp`. |
| `internal/supervisor/discover_mac_test.go` | 321-350 | WR-05: Darwin host platform mapping not exercised by a test | ⚠️ Warning | The injected override test does not prove `hostProviderPlatform`; the mapping helper is table-tested and the wiring is inspection-verified. |
| `internal/supervisor/provider_platform.go` | 23-29 | WR-06: Linux arm64 mapping unwired / contradicts Linux probe | ⚠️ Warning | Phase-13 goal is the macOS route; Linux behavior is intentionally unchanged (fixed `linux-x86_64` probe). |
| `internal/supervisor/path_internal_test.go` | 105-151 | WR-07: descendant test can pass on a context timeout | ⚠️ Warning | Test can pass for the wrong reason if `WaitDelay` regresses; the current run completed in 0.11 s, consistent with the intended path. |
| `cmd/zcode-acp/main.go` | 1435-1438 | IN-01: "Node not found" also fires when the Node launcher is disabled | ℹ️ Info | Misleading log message only. |
| `cmd/zcode-acp/main.go` | 1412-1416 | IN-02: `startSupervised` comment describes pre-Phase-13 inputs | ℹ️ Info | Documentation drift. |
| `cmd/zcode-acp/main.go` | 1435 | IN-03: duplicated `"mac-app"` layout literal | ℹ️ Info | Maintainability. |
| `internal/supervisor/path.go` | 137-158 | IN-04: `cappedWriter` duplicates `cappedBuffer` | ℹ️ Info | Duplication. |

No new-scope blocker was raised by this re-verification pass; the `bb43968` diff contained no debt markers and no stub patterns.

### Advisory (New Scope, Unevidenced)

None. No Step 7 blocker was downgraded; the open review findings above are warnings/info with recorded evidence and do not meet the blocker bar.

### Human Verification Required

N/A — infrastructure/foundation phase with no user-facing elements. All acceptance criteria are verifiable programmatically; the Darwin-only behavior is now executed by the green macOS CI run rather than only cross-compiled.

### Gaps Summary

No gaps. `bb43968` only replaces a test string literal with two `"mac-app"` fixture constants, and the fresh run of the targeted tests, the full default suite, `golangci-lint`, the Darwin cross-builds/test compiles, and `go vet` produced no regression. The green macOS CI run at a descendant of `bb43968` executes the Darwin-gated bundle, provider-cache, and spawn-contract tests. A valid `.app` still resolves to the validated bundle install, discovery still fills the Darwin cache/bundled provider table and prefers the app's exact version, the same `BuiltinFile` still feeds both the child env and the snapshot revision, and the bounded login-shell PATH union is still wired before `ChildEnv` with the scrub boundary intact.

---

_Verified: 2026-12-07T10:55:45Z_
_Verifier: Claude (gsd-verifier)_

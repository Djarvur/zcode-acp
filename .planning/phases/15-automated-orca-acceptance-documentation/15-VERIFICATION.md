---
phase: 15-automated-orca-acceptance-documentation
verified: 2026-12-07T10:56:54Z
status: passed
score: 4/4 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-PLAN.md", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-SUMMARY.md", "README.md", "cmd/fake-app-server/main.go", "cmd/zcode-acp/macapp_test.go", "cmd/zcode-acp/main.go", "cmd/zcode-acp/main_test.go", "cmd/zcode-acp/testdata/omp-text-e2e.json", "cmd/zcode-acp/text_test.go", "internal/acpfront/auth.go", "internal/acpfront/configoptions.go", "internal/acpfront/front.go", "internal/acpfront/probe_catalog_internal_test.go", "internal/interact/security.go", "internal/interact/security_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:55ef3cd18251e0516b42bbe011dd9b762235b78c05e82fb1cfb6dce10a04c5f6"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 4/4
  gaps_closed: []
  gaps_remaining: []
  regressions: []
advisory: []
---

# Phase 15: Automated Orca Acceptance & Documentation Verification Report

**Phase Goal:** Users can validate the macOS port safely in CI and follow an English guide to build, configure, and launch it with Orca.
**Verified:** 2026-12-07T10:56:54Z
**Status:** passed
**Re-verification:** Yes — after commit `bb43968` (macOS goconst fix in `discover_mac_test.go`/`spawn_test.go`) and commit `a3fbcaf` (README Keychain timeout hint) changed covered files, invalidating the previous digest (`v4:sha256:0e8bd66e…` → `v4:sha256:55ef3cd1…`). Both deltas were re-examined against the code; neither regresses a must-have.

## Goal Achievement

Roadmap success criteria (4) and `15-01-PLAN.md` frontmatter truths (3) were merged and deduplicated: plan truth 1 = roadmap criterion 1, plan truth 2 = criterion 2, plan truth 3 = criterion 4; criterion 3 (Linux regression + zero-spend) is the additional contract.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Automated fixtures cover `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or Keychain in CI (ROADMAP SC1 = PLAN truth 1). | ✓ VERIFIED | Linux-executed fixture subset `go test ./internal/supervisor -run 'TestMacApp|TestScanMacApps|TestMacStageRowOrder|TestSpawnArgvForInstallMacApp|TestProviderPlatform' -count=1 -v` PASS at HEAD: `TestMacAppInstall` (6 subtests), `TestMacAppOverrideForms` (7), `TestMacAppNewestSelection` (2), `TestMacStageRowOrder`, `TestProviderPlatformDir` (6 incl. `darwin/arm64`, `darwin/amd64`), `TestSpawnArgvForInstallMacApp`. The Darwin-tagged `internal/supervisor/discover_mac_test.go` (7 tests incl. `TestMacAppDiscovery`, `TestMacAppInvalidOverrideIsTerminal`, `TestMacAppProviderCache`, `TestMacAppSpawnContract`, `TestMacProbeOrder`) and `internal/interact/security_test.go` (3 tests locking the exact `/usr/bin/security find-generic-password -s "ZCode Credential Encryption" -a <sha256-hex> -w` argv/env, decoded key, and error classes through injected exec) compile for darwin/arm64 (`go test -c` exit 0 each; supervisor also darwin/amd64). They execute in macOS CI: run [47799939996](https://github.com/Djarvur/zcode-acp/actions/runs/47799939996) on PR #21 at `ec70e97` (a descendant of `bb43968`) passed all seven jobs, including macOS arm64 and macOS amd64 `mise run ci` (`go test -race -count=1 ./...`). The prior pass's residual "Darwin tests compiled but not executed" is closed by evidence. All fixtures use `t.TempDir()` and injected seams; no real desktop, Keychain, network, or credential. |
| 2 | `zcode-acp omp --print --mode text @file` completes against a fake macOS `.app` backend with the existing stdout contract and correct exit status (ROADMAP SC2 = PLAN truth 2). | ✓ VERIFIED | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` PASS at HEAD (`shipping Node default` and `explicit Electron fallback` both PASS). The E2E builds the real `zcode-acp` and `cmd/fake-app-server` binaries, builds a fake `ZCode.app` (Info.plist, `Contents/MacOS/ZCode` shim, `Contents/Resources/glm/zcode.cjs`, bundled provider table), and asserts exact stdout (`ompTextReply+"\n"`), exit 0, exactly one `workspace/generateText`, prompt/selection on the wire, zero ACP frames, the exact Node argv `[<app>/Contents/Resources/glm/zcode.cjs app-server --stdio]`, and the Electron shim when `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1`. |
| 3 | Linux AppImage/FUSE regression coverage remains green while macOS `.app` runs bypass that path, and all automated acceptance remains zero-spend with no real credentials (ROADMAP SC3). | ✓ VERIFIED | `go test -race -count=1 ./...` exit 0 at HEAD: all 14 test packages `ok`, including `internal/supervisor` (6.3s; the `TestMount*`/`TestDiscoverRejectsVolatileMounts` AppImage/FUSE suite) and `internal/turn` (9.8s). Darwin discovery asserts `install.AppImage == "" && !install.RequiresMount()` (`discover_mac_test.go:149`) and `internal/supervisor/discovery_darwin.go` contains no mount path. The E2E drives `cmd/fake-app-server` over stdio with committed `testdata/omp-text-e2e.json`; the personal-provider arm passes no API key and the fake backend imports no network package. No external AI service, real desktop, or credential is reached. |
| 4 | The English README documents macOS builds, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations (ROADMAP SC4 = PLAN truth 3). | ✓ VERIFIED | `README.md` (490 lines, English) covers: platform support and build-from-source (Go/mise `go build -o zcode-acp ./cmd/zcode-acp`) plus darwin release artifacts (lines 17–81); macOS discovery of `/Applications/ZCode.app` and `$HOME/Applications/ZCode.app`, Info.plist validation, architecture-matched provider cache, Node launcher (46–69, 85–95); Keychain prerequisites, the four coded macOS arms including the actionable timeout hint, and the one-time allow-access dialog (136–187); Orca per-agent override, macOS launch recipe, and GUI-launched PATH union (267–300); the non-interactive text-task contract (411–419); explicit macOS limitations (239–241). `mise run check-docs` exit 0 at HEAD, including the post-CI `a3fbcaf` README text. |

**Score:** 4/4 truths verified (0 present, behavior-unverified)

### Required Artifacts

`gsd_tools verify.artifacts 15-01-PLAN.md` returned `all_passed: true`, `passed: 2`, `total: 2`.

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Fake ZCode.app text-task E2E | ✓ VERIFIED | 216 lines; builds a fake `ZCode.app` (Info.plist, `Contents/MacOS/ZCode` shim, `Contents/Resources/glm/zcode.cjs`, bundled provider table), runs the built binary in both launcher arms, and asserts argv markers, exact stdout/exit, one generateText, zero ACP frames. Executed at HEAD. |
| `README.md` | macOS user guide | ✓ VERIFIED | 490 lines; all five required macOS topics present in English; consumed by `mise run check-docs` (exit 0). |

**Artifacts:** 2/2 verified

### Key Link Verification

No `must_haves.key_links` were declared in the plan (`verify.key-links` exit 66 / `NO_INPUT`); fallback wiring patterns were verified manually.

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Real `zcode-acp` binary → `internal/supervisor` discovery/`SpawnArgvForInstall` | `--app-server <fake .app>` on the built binary | ✓ WIRED | Test spawns the built binary; Node and Electron marker files prove the `.app` bundle was resolved and the selected launcher executed the fake backend. |
| `cmd/zcode-acp/macapp_test.go` | `cmd/fake-app-server` | built binary + `--scenario`/`--transcript` | ✓ WIRED | Both binaries are built by `e2eBuildBinary` and the transcript proves the served wire. |
| `cmd/zcode-acp/main.go` `textRequest` | `internal/acpfront.Front.AdvertisedReasoningLevel` | Direct call (`main.go:706`) | ✓ WIRED | Guarded by `selection.ReasoningLevel == "" && account:` and sets the level only when `ok && hasLevels`; exercised by `TestOmpTextAccountLevelFallback`. |
| `internal/acpfront/auth.go` `probeCreateSetModelReadback` | `Front.recordAdvertisedModels` | Direct call (`auth.go:629`) after `ParseSettings(res)` | ✓ WIRED | The coding-plan probe's `session/create` reply is the catalog source (`front.go:1661`). `ParseSettings` parses `settings.model.available[].reasoning.{levels,defaultLevel}` (`configoptions.go`). No fabricated fallback constant remains (`defaultAccountReasoningLevel` grep: none). |
| `cmd/zcode-acp/text_test.go` | `cmd/zcode-acp/main.go` `textRequest` | Direct unit call | ✓ WIRED | `TestOmpTextSelectionRebind` (3 subtests) and `TestOmpTextAccountLevelFallback` (4 subtests) PASS. |
| `README.md` | `cmd/check-docs` | `mise run check-docs` | ✓ WIRED | Exit 0 at HEAD. |

**Wiring:** 6/6 connections verified

### Data-Flow Trace (Level 4)

Not applicable — this phase ships test fixtures and documentation, not rendered/user-visible data flows. The E2E's data path (committed scenario → fake app-server → wrapper stdout) was executed end to end and asserted.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Fake `.app` Orca text E2E (both launcher arms) | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` | PASS, 1.53s; both subtests PASS | ✓ PASS |
| Account selection rebind | `go test ./cmd/zcode-acp -run TestOmpTextSelectionRebind -count=1 -v` | PASS, 3 subtests | ✓ PASS |
| Account level fallback (default, first, level-less omit, uncatalogued omit) | `go test ./cmd/zcode-acp -run TestOmpTextAccountLevelFallback -count=1 -v` | PASS, 4 subtests | ✓ PASS |
| Catalog reader (`AdvertisedReasoningLevel` incl. empty catalog) | `go test ./internal/acpfront -run TestAdvertisedReasoningLevel -count=1 -v` | PASS, 5 subtests | ✓ PASS |
| macOS fixture subset on Linux | `go test ./internal/supervisor -run 'TestMacApp\|TestScanMacApps\|TestMacStageRowOrder\|TestSpawnArgvForInstallMacApp\|TestProviderPlatform' -count=1 -v` | PASS (all listed tests/subtests) | ✓ PASS |
| Full default suite (Linux, race) | `go test -race -count=1 ./...` | exit 0; all 14 test packages ok | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64\|amd64 go build ./...` | exit 0 both architectures | ✓ PASS |
| Darwin test binaries compile | `GOOS=darwin GOARCH=arm64 go test -c` for `./internal/acpfront`, `./internal/supervisor`, `./internal/interact`, `./cmd/zcode-acp`; supervisor also amd64 | exit 0 all | ✓ PASS |
| Documentation gate | `mise run check-docs` | exit 0 | ✓ PASS |
| Vet and lint | `mise run vet`, `mise run lint` | exit 0; lint `0 issues` | ✓ PASS |
| macOS CI acceptance | `gh run view 47799939996` (PR #21, `ec70e97`) | conclusion success; all seven jobs success, incl. macOS arm64/amd64 `mise run ci` | ✓ PASS |

### Probe Execution

N/A — no probes are declared in `15-01-PLAN.md`/`15-01-SUMMARY.md`, and no `scripts/*/tests/probe-*.sh` exist. This is a tests/documentation phase, not a migration or tooling phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MTEST-02 | `15-01-PLAN.md` | Automated fixtures cover macOS `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or keychain in CI. | ✓ SATISFIED | Linux-executable fixtures PASS; Darwin-tagged remainder compiles for both macOS architectures and ran green in the macOS CI jobs (run 47799939996). |
| MORCA-01 | `15-01-PLAN.md` | `zcode-acp omp --print --mode text @file` completes through a fake macOS `.app` backend with correct stdout and exit status. | ✓ SATISFIED | `TestOmpTextMacAppEndToEnd` executed at HEAD; exact stdout/exit/frame assertions in both launcher arms. |
| MDOC-01 | `15-01-PLAN.md` | README documents macOS build, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations in English. | ✓ SATISFIED | README sections cited in truth 4; `mise run check-docs` exit 0. |

**Coverage:** 3/3 requirements satisfied. No orphaned requirements: `.planning/REQUIREMENTS.md` maps exactly MTEST-02, MORCA-01, and MDOC-01 to Phase 15; MORCA-02 is Phase 16 and out of scope for this phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `cmd/zcode-acp/macapp_test.go` | MORCA-01 | 1 test / 2 subtests | 0 | None | Behavioral (exact stdout, exit, frame count, launcher argv) | PASS (see WR-02 note) |
| `cmd/zcode-acp/text_test.go` (`TestOmpTextSelectionRebind`, `TestOmpTextAccountLevelFallback`) | MORCA-01 / CR-01 | 2 tests / 7 subtests | 0 | None — expected levels are hand-authored table values | Value (request selection/level) | PASS |
| `internal/acpfront/probe_catalog_internal_test.go` | CR-01 / WR-01 | 1 test / 5 subtests | 0 | None — expected levels hand-authored | Value (level + hasLevels + ok) | PASS |
| `internal/supervisor/discover_mac_test.go` | MTEST-02 | 7 tests | 0 | None | Value + Behavioral (discovery rows, cache path, argv/env) | PASS (compiled darwin; runs in macOS CI) |
| `internal/supervisor/bundle_test.go` | MTEST-02 | 6 macOS-related tests | 0 | None | Value (override spellings, rejection reasons, scan, dirs) | PASS (Linux-executed) |
| `internal/supervisor/bundle_unix_test.go` | MTEST-02 | 5 tests | 0 | None | Value + Behavioral (identical Install across forms, row order) | PASS (Linux-executed) |
| `internal/supervisor/bundle_internal_test.go` | MTEST-02 | 1 test | 0 | None | Value (plist binary context) | PASS (compiled darwin) |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`) | MTEST-02 | 1 test | 0 | None | Value (exact argv; Node/default + explicit disable) | PASS (Linux-executed) |
| `internal/supervisor/provider_platform_test.go` | MTEST-02 | 1 test / 6 subtests | 0 | None | Value (platform dir mapping) | PASS (Linux-executed) |
| `internal/interact/security_test.go` | MTEST-02 | 3 tests | 0 | None | Value (exact argv/env, decoded key, error classes) | PASS (compiled darwin; runs in macOS CI) |

**Disabled tests on requirements:** 0
**Circular patterns detected:** 0 — expected values come from committed, hand-authored scenario JSON and literal test tables, not from the system under test.
**Insufficient assertions:** 0 on the requirement-linked contracts. Review WR-02 notes the explicit-fallback E2E subtest cannot itself detect a broken disable flag; that flag is independently covered by `TestSpawnArgvForInstallMacApp` (`ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` with a node fixture present, `spawn_test.go:352–357`), so no requirement gap. `main_test.go`'s one `t.Skip` is the platform guard for the packed-AppImage/FUSE lifecycle (Linux-only), which runs on the Linux job.

### Decision Coverage

Skipped — the phase directory has no `*-CONTEXT.md` (no `<decisions>` block to check); the gate has nothing to evaluate.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| covered files | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` debt markers in any phase-modified or covered file (the `mktemp …XXXXXX` hits are shell templates, not markers) | — | None — debt-marker gate clean. |
| `README.md` | 427 | Stale release-workflow row ("inert until the release flow lands (no `.goreleaser.yaml` yet)") | ℹ️ Info | Pre-existing (commit `3ca6e96`, Phase 2); `.goreleaser.yaml` exists (since 2026-11-26) and CI validates it with `goreleaser check`. Already recorded as review IN-01; outside MDOC-01's macOS topics. Not a blocker: it does not affect the phase goal or any must-have, and it predates the prior verification. |
| `README.md` | 430 | `e2e-matrix` row calls the workflow a "Placeholder skeleton" | ℹ️ Info | Accurate description of a real, intentionally inert `workflow_dispatch`-only workflow; pre-existing, not a phase-15 implementation stub. |
| `README.md` | 239 | macOS limitations are inside the Version floor paragraph | ℹ️ Info | Review IN-02; discoverable and complete, formatting preference only. |
| `cmd/zcode-acp/macapp_test.go` | 53, 91 | `fmt.Sprintf("%q", …)` used for POSIX shell quoting in fixture shims | ℹ️ Info | Review IN-03; the `t.TempDir()` paths used here contain no characters Go quoting renders unconsumable, and the E2E passes. Stylistic robustness only. |
| `cmd/zcode-acp/macapp_test.go` | 141–164 | Explicit Electron fallback subtest cannot detect a broken disable flag | ℹ️ Info | Review WR-02; independently covered by `TestSpawnArgvForInstallMacApp`, so the requirement is not untested. |
| `15-REVIEW-DISPOSITION.md` | — | WR-03 (duplicated `account:` prefix across packages) remains `open`; IN-01..03 remain `open` | ℹ️ Info | Pre-existing review bookkeeping, not phase-15 must-haves. CR-01 and WR-01 are recorded `fixed` at `2e5ad62`. |

No blocker or warning anti-patterns were found in the covered files.

### Advisory (New Scope, Unevidenced)

None. The previous report's sole advisory — CR-01, the fabricated `low` account level fallback — remains resolved; the remaining review rows are pre-existing info items already recorded as non-blocking and not Step 7 blockers.

## Human Verification Required

N/A — infrastructure/test-and-documentation phase with no user-facing runtime element to observe. All acceptance criteria are programmatic (fixtures, CI jobs, doc gate). There are no ⚠️ PRESENT_BEHAVIOR_UNVERIFIED truths: the E2E, regression suite, and macOS CI jobs were executed. The live macOS Orca run is the separate, still-blocked MORCA-02 / Phase 16 gate, not part of this phase.

## Gaps Summary

**No must-have gaps.** The two delta commits were re-examined rather than accepted on trust:

- `bb43968` only replaces the `"mac-app"` literal with fixtures: `discover_mac_test.go` uses the existing `fixtureMacAppLayout = "mac-app"` and `spawn_test.go` adds `fixtureSpawnMacAppLayout = "mac-app"`. The values are identical, so no test semantics or production behavior changed. `TestSpawnArgvForInstallMacApp` passes on Linux; the Darwin-tagged package compiles for darwin/arm64/amd64; macOS CI run 47799939996 (head `ec70e97`, which includes `bb43968`) passed lint and the full race suite on both macOS architectures.
- `a3fbcaf` only extends the README Keychain paragraph with the actionable timeout hint. The documented text matches `ErrKeychainLookupTimeout` in `internal/interact/keyringprobe_darwin.go` verbatim guidance and the `KeyringProbeTimeout = 5 * time.Second` bound; `mise run check-docs` exit 0 at HEAD covers it.

At the current tree the phase-15 deliverables still hold: the fake `.app` text-task E2E passes both launcher arms with exact stdout/exit and one `generateText`; MTEST-02's fixtures are present, execute their Linux-runnable contracts, and the Darwin-only remainder ran green in macOS CI; the Linux AppImage/FUSE suite is green under `-race`; the acceptance path stays zero-spend; the README guide passes `check-docs`; and the account text-task fallback still resolves `DefaultLevel → first listed level → omit` from the auth probe catalog with no fabricated level.

## Verification Metadata

**Verification approach:** Goal-backward (ROADMAP success criteria + PLAN frontmatter must-haves)
**Must-haves source:** ROADMAP.md Phase 15 success criteria merged with `15-01-PLAN.md` frontmatter (3 plan truths dedupe onto criteria 1, 2, 4)
**Re-verification trigger:** Commits `bb43968` (`internal/supervisor/discover_mac_test.go`, `internal/supervisor/spawn_test.go`) and `a3fbcaf` (`README.md`) modified covered files after the previous `verified:` timestamp, invalidating the previous `covered_digest` (`v4:sha256:0e8bd66e…` → `v4:sha256:55ef3cd1…`)
**Automated checks:** 13 passed, 0 failed
**Human checks required:** 0
**Total verification time:** ~20 min

---
*Verified: 2026-12-07T10:56:54Z*
*Verifier: Claude (gsd-verifier)*

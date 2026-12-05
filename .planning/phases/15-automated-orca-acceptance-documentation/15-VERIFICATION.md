---
phase: 15-automated-orca-acceptance-documentation
verified: 2026-12-05T08:14:40Z
status: passed
score: 4/4 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-PLAN.md", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-SUMMARY.md", "README.md", "cmd/fake-app-server/main.go", "cmd/zcode-acp/macapp_test.go", "cmd/zcode-acp/main.go", "cmd/zcode-acp/main_test.go", "cmd/zcode-acp/testdata/omp-text-e2e.json", "cmd/zcode-acp/text_test.go", "internal/acpfront/auth.go", "internal/acpfront/configoptions.go", "internal/acpfront/front.go", "internal/acpfront/probe_catalog_internal_test.go", "internal/interact/security.go", "internal/interact/security_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:0e8bd66e79acf4ce3d2b47225042df1002aba0e450d8bc98ed108b279d1ff63c"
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
**Verified:** 2026-12-05T08:14:40Z
**Status:** passed
**Re-verification:** Yes — after commit `2e5ad62` (CR-01 fix) changed `cmd/zcode-acp/main.go`, `cmd/zcode-acp/text_test.go`, and `internal/acpfront/{auth,front}.go`, invalidating the previous fingerprint (`v4:sha256:f317fd2b…` → `v4:sha256:0e8bd66e…`).

## Goal Achievement

### Observable Truths

Roadmap success criteria and the `15-01-PLAN.md` frontmatter truths were merged and deduplicated: plan truths 1, 2, and 3 are the same contracts as roadmap criteria 1, 2, and 4; roadmap criterion 3 is the additional regression/zero-spend truth.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Automated fixtures cover `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or Keychain in CI (ROADMAP SC1 = PLAN truth 1). | ✓ VERIFIED | `go test ./internal/supervisor -run 'TestMacApp|TestScanMacApps|TestMacStageRowOrder|TestSpawnArgvForInstallMacApp|TestProviderPlatform' -count=1 -v` PASS: `TestMacAppDirs`, `TestScanMacApps`, `TestMacAppInstall` (6 subtests), `TestMacAppOverrideForms` (7 subtests), `TestMacAppNewestSelection`, `TestMacStageRowOrder`, `TestProviderPlatformDir` (6 subtests incl. `darwin/arm64`, `darwin/amd64`), `TestSpawnArgvForInstallMacApp`. The Darwin-tagged `internal/supervisor/discover_mac_test.go` (7 tests incl. `TestMacAppDiscovery`, `TestMacAppInvalidOverrideIsTerminal`, `TestMacAppProviderCache`, `TestMacAppSpawnContract`) and `internal/interact/security_test.go` (3 tests: exact `/usr/bin/security find-generic-password -s "ZCode Credential Encryption" -a <hex> -w` argv/env, injected exec, error classes) compile for darwin/arm64 (`go test -c` exit 0 each). All fixtures use `t.TempDir()` and injected seams — no real desktop, Keychain, network, or credential. Residual: Darwin-tagged assertions compile but cannot execute on this Linux host; they run in the macOS CI jobs (`.github/workflows/pr-sanity.yml` `macos-arm64`/`macos-amd64` both run `mise run ci`). |
| 2 | `zcode-acp omp --print --mode text @file` completes against a fake macOS `.app` backend with the existing stdout contract and correct exit status (ROADMAP SC2 = PLAN truth 2). | ✓ VERIFIED | `go test ./cmd/zcode-acp -run 'TestOmpTextMacAppEndToEnd|TestOmpTextSelectionRebind|TestOmpTextAccountLevelFallback' -count=1 -v` PASS (3.13s). Both launcher arms ran: "shipping Node default" asserts the exact fake-node argv `[<app>/Contents/Resources/glm/zcode.cjs app-server --stdio]`; "explicit Electron fallback" asserts the bundle-executable shim ran. Both assert exact stdout, exit 0, exactly one `workspace/generateText`, the prompt/selection on the wire, and zero ACP frames (`assertTextStdout`, `assertOmpTextMacAppWire`). The CR-01 fix changed only the account-provider fallback; this E2E uses the personal `OpenCodeGo/deepseek-v4.1-flash` selection, so the contract is unchanged and still green. |
| 3 | Linux AppImage/FUSE regression coverage remains green while macOS `.app` runs bypass that path, and all automated acceptance remains zero-spend with no real credentials (ROADMAP SC3). | ✓ VERIFIED | `go test -race -count=1 ./...` exit 0 with all 14 test packages `ok`, including the full `internal/supervisor` AppImage/FUSE mount suite and `internal/turn` (9.677s, no flake on this run). The E2E uses `cmd/fake-app-server` over stdio with committed scenario JSON (`testdata/omp-text-e2e.json`) and the fixture key `fixture-key-not-a-credential`; macOS `.app` installs never enter the mount path. `mise run vet` exit 0 and `mise run lint` reports `0 issues`. No network, real desktop, or credential store is reached. |
| 4 | The English README documents macOS builds, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations (ROADMAP SC4 = PLAN truth 3). | ✓ VERIFIED | `README.md` (487 lines, English, unchanged by `2e5ad62`): platform support and macOS build (lines 17–69), discovery of `/Applications/ZCode.app` + `$HOME/Applications/ZCode.app`, Info.plist validation, architecture-matched provider cache, Node launcher (46–63), Keychain prerequisites and the four coded macOS failure arms plus one-time access approval (150–155, 177–184), explicit macOS limitations (236–238), Orca per-agent override, GUI-launched PATH union, and the non-interactive text-task contract (264–297, 408–416). `mise run check-docs` exit 0. |

**Score:** 4/4 truths verified (0 present, behavior-unverified)

### Required Artifacts

`gsd-tools verify artifacts 15-01-PLAN.md` returned `all_passed: true`, `passed: 2`, `total: 2`.

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Fake ZCode.app text-task E2E | ✓ VERIFIED | 216 lines; builds a fake `ZCode.app` (Info.plist, `Contents/MacOS/ZCode` shim, `Contents/Resources/glm/zcode.cjs`, bundled provider table), runs the real built binary twice, and asserts argv markers, exact stdout/exit, one generateText, zero ACP frames. Executed at HEAD. |
| `README.md` | macOS user guide | ✓ VERIFIED | 487 lines; all five required macOS topics present in English; consumed by `mise run check-docs` (exit 0). |

**Artifacts:** 2/2 verified

### Key Link Verification

No `must_haves.key_links` were declared in the plan; fallback wiring patterns were verified manually.

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Real `zcode-acp` binary → `internal/supervisor` discovery/`SpawnArgvForInstall` | `--app-server <fake .app>` on the built binary | ✓ WIRED | Test spawns the built binary; the Node/Electron marker files prove the `.app` bundle was resolved and the selected launcher executed the fake backend. |
| `cmd/zcode-acp/main.go` `textRequest` | `internal/acpfront.Front.AdvertisedReasoningLevel` | Direct call (`main.go:706`) | ✓ WIRED | `TestOmpTextAccountLevelFallback` exercises the post-rebind account selection against the catalog; all four cases PASS. |
| `internal/acpfront/auth.go` `probeCreateSetModelReadback` | `Front.recordAdvertisedModels` | Direct call (`auth.go:629`) after `ParseSettings(res)` | ✓ WIRED | The coding-plan probe's `session/create` reply is the catalog source. `ParseSettings` parses `settings.model.available[].reasoning.{levels,defaultLevel}` (`configoptions.go:91–151`). Verified by code path plus an independent overlay test (below) using the review's catalog shape. |
| `cmd/zcode-acp/text_test.go` | `cmd/zcode-acp/main.go` `textRequest` | Direct unit call | ✓ WIRED | `TestOmpTextSelectionRebind` (3 subtests) and `TestOmpTextAccountLevelFallback` (4 subtests) PASS. |
| `README.md` | `cmd/check-docs` | `mise run check-docs` | ✓ WIRED | Exit 0 at HEAD. |

**Wiring:** 5/5 connections verified

### Data-Flow Trace (Level 4)

Not applicable — this phase ships test fixtures and documentation, not rendered/user-visible data flows. The E2E's data path (fake app-server scenario → stdout) was executed and asserted end to end.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Fake `.app` Orca text E2E (both launcher arms) | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` | PASS, 3.13s; both subtests PASS | ✓ PASS |
| Account selection rebind | `go test ./cmd/zcode-acp -run TestOmpTextSelectionRebind -count=1 -v` | PASS, 3 subtests | ✓ PASS |
| Account level fallback (default, first, level-less omit, uncatalogued omit) | `go test ./cmd/zcode-acp -run TestOmpTextAccountLevelFallback -count=1 -v` | PASS, 4 subtests | ✓ PASS |
| Catalog reader (`AdvertisedReasoningLevel` incl. empty catalog) | `go test ./internal/acpfront -run TestAdvertisedReasoningLevel -count=1 -v` | PASS, 5 subtests | ✓ PASS |
| Production catalog composition (parse → record → resolve) with the review's GLM-5.3 high/medium-only and level-less GLM-5.3-Flash shape | `go test -overlay=<temp overlay> ./internal/acpfront -run TestZZCR01ProductionCatalogComposition -count=1 -v` | PASS (independent overlay, repo unmodified) | ✓ PASS |
| Affected package suites | `go test ./internal/acpfront ./internal/supervisor ./internal/interact ./cmd/zcode-acp -count=1` | PASS (148.5s / 3.8s / 1.4s / 66.3s) | ✓ PASS |
| Full default suite (Linux, race) | `go test -race -count=1 ./...` | exit 0; all 14 test packages ok | ✓ PASS |
| macOS fixture subset on Linux gate | `go test ./internal/supervisor -run 'TestMacApp|TestScanMacApps|TestMacStageRowOrder|TestSpawnArgvForInstallMacApp|TestProviderPlatform' -count=1 -v` | PASS (all listed tests) | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64|amd64 go build ./...` | exit 0 both architectures | ✓ PASS |
| Darwin test binaries compile | `GOOS=darwin GOARCH=arm64 go test -c` for `./internal/acpfront`, `./internal/supervisor`, `./internal/interact`, `./cmd/zcode-acp` | exit 0 all four | ✓ PASS |
| Documentation gate | `mise run check-docs` | exit 0 | ✓ PASS |
| Vet and lint | `mise run vet`, `mise run lint` | exit 0; lint `0 issues` | ✓ PASS |

### Review-Fix Verification (CR-01 / WR-01)

Commit `2e5ad62` removes the fabricated `defaultAccountReasoningLevel = "low"` constant (grep finds no remaining reference) and resolves a level-less `account:` text selection from the auth probe's advertised-model catalog in `internal/acpfront`:

- `Front.AdvertisedReasoningLevel` returns the model's `DefaultLevel` when that level is listed, else the first listed level; `hasLevels=false` for a model advertising none; `ok=false` for an uncatalogued model (`front.go:950–981`).
- `textRequest` sets the level only when `ok && hasLevels`, so both a level-less model and an uncatalogued model omit the level — never a fabricated one (`main.go:697–718`).
- The catalog is recorded from the coding-plan auth probe's `session/create` reply (`auth.go:624–630`), the only catalog the zero-session text arm sees.

Independently exercised (not just the shipped assertions): the shipped `TestOmpTextAccountLevelFallback` asserts all four cases against hand-authored expected levels, and a temporary `go test -overlay` test fed a probe-shaped reply containing the review's exact catalog (`GLM-5.3` with `high`/`medium` only, default `medium`; `GLM-5.3-Flash` with no `reasoning`) through `ParseSettings` → `recordAdvertisedModels` → `AdvertisedReasoningLevel`; it resolved `medium`, omitted the level for the level-less model, and omitted it for an uncatalogued model. `TestAdvertisedReasoningLevel` also covers the empty catalog. `15-REVIEW-DISPOSITION.md` now records CR-01 and WR-01 as `fixed`; no new advisory remains from that review.

### Probe Execution

N/A — no probes are declared in `15-01-PLAN.md`/`15-01-SUMMARY.md`, and no `scripts/*/tests/probe-*.sh` exist. This is a tests/documentation phase, not a migration or tooling phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MTEST-02 | `15-01-PLAN.md` | Automated fixtures cover macOS `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or keychain in CI. | ✓ SATISFIED | Linux-executable fixtures PASS; Darwin-tagged remainder compiles for both macOS architectures and runs in the macOS CI jobs. |
| MORCA-01 | `15-01-PLAN.md` | `zcode-acp omp --print --mode text @file` completes through a fake macOS `.app` backend with correct stdout and exit status. | ✓ SATISFIED | `TestOmpTextMacAppEndToEnd` executed at HEAD; exact stdout/exit/frame assertions. |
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
**Insufficient assertions:** 0 on the requirement-linked contracts. Review WR-02 notes the explicit-fallback E2E subtest cannot itself detect a broken disable flag; that flag is independently covered by `TestSpawnArgvForInstallMacApp` (`ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` with a node fixture present), so no requirement gap. The CR-01 fix replaced the previously tautological level assertion with catalog-driven expected values.

### Decision Coverage

Skipped — the phase directory has no `*-CONTEXT.md` (no `<decisions>` block to check); the gate has nothing to evaluate.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| covered files | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` debt markers in any phase-modified or covered file | — | None — debt-marker gate clean. |
| `README.md` | 426 | Stale release-workflow row ("inert until the release flow lands (no `.goreleaser.yaml` yet)") | ℹ️ Info | Pre-existing (commit `3ca6e96`), flagged as review IN-01; file and workflow exist now. Not part of MDOC-01's required macOS topics. |
| `README.md` | 236 | macOS limitations are inside the Version floor paragraph | ℹ️ Info | Review IN-02; discoverable and complete, formatting preference only. Not a content gap. |
| `cmd/zcode-acp/macapp_test.go` | 53, 91 | `fmt.Sprintf("%q", …)` used for POSIX shell quoting in fixture shims | ℹ️ Info | Review IN-03; the `t.TempDir()` paths used here contain no characters Go quoting renders unconsumable, and the E2E passes. Stylistic robustness only. |
| `cmd/zcode-acp/macapp_test.go` | 141–164 | Explicit Electron fallback subtest cannot detect a broken disable flag | ℹ️ Info | Review WR-02; the flag is independently covered by `TestSpawnArgvForInstallMacApp`, so the requirement is not untested. |
| `internal/supervisor/discover_mac_test.go`, `internal/interact/security_test.go` | — | Darwin-tagged tests compiled for darwin/arm64/amd64 but not executed on this Linux host; the commits are local/unpushed, so no hosted macOS CI run exists for HEAD | ℹ️ Info | Residual execution risk; the untagged model/resolver execute and pass on the Linux gate, and the macOS CI jobs run the same `mise run ci`. Run `go test ./...` on macOS (or push to CI) to close this residual. |
| `15-REVIEW-DISPOSITION.md` | — | WR-03 (duplicated `account:` prefix across packages) remains `open`; IN-01..03 remain `open` | ℹ️ Info | Pre-existing review bookkeeping, not phase-15 must-haves. CR-01 and WR-01 are now `fixed` at `2e5ad62`. |

No blocker or warning anti-patterns were found in the covered files.

### Advisory (New Scope, Unevidenced)

None. The previous report's sole advisory — CR-01, the fabricated `low` account level fallback — is resolved and re-verified at `2e5ad62`; the remaining review rows are pre-existing warning/info items already recorded as non-blocking and not Step 7 blockers.

## Human Verification Required

N/A — this is an automated-acceptance and documentation phase with no user-facing runtime element to observe (infrastructure/test-and-documentation scoping). All acceptance criteria are programmatic. The live macOS Orca run is the separate, still-blocked MORCA-02 / Phase 16 gate, and the open Phase 14 live-Keychain gate is unrelated to this phase.

## Gaps Summary

**No must-have gaps.** The CR-01 fix changed `cmd/zcode-acp/main.go`, `cmd/zcode-acp/text_test.go`, and `internal/acpfront/{auth,front}.go` (plus a new internal test). Re-verification at the current tree confirms the phase-15 deliverables still hold:

- the fake `.app` text-task E2E (`TestOmpTextMacAppEndToEnd`) passes both launcher arms with exact stdout/exit and one `generateText`, so the CR-01 change did not regress MORCA-01;
- MTEST-02's fixtures remain present and execute their Linux-runnable contracts, with the Darwin-only remainder compiling for both macOS architectures and running in the macOS CI jobs;
- the Linux AppImage/FUSE regression suite is green under `-race`, and the acceptance path stays zero-spend;
- the README guide is unchanged and passes `check-docs`;
- the account text-task fallback no longer fabricates `low`: it resolves `DefaultLevel → first listed level → omit` from the auth probe catalog, with passing tests for default/first/level-less-omit/uncatalogued-omit and an independent composition check using the review's exact catalog shape.

## Verification Metadata

**Verification approach:** Goal-backward (ROADMAP success criteria + PLAN frontmatter must-haves)
**Must-haves source:** ROADMAP.md Phase 15 success criteria merged with `15-01-PLAN.md` frontmatter (3 plan truths dedupe onto criteria 1, 2, 4)
**Re-verification trigger:** Commit `2e5ad62` (CR-01 fix) modified covered files `cmd/zcode-acp/main.go`, `cmd/zcode-acp/text_test.go`, `internal/acpfront/auth.go`, and `internal/acpfront/front.go`, invalidating the previous `covered_digest` (`v4:sha256:f317fd2b…` → `v4:sha256:0e8bd66e…`)
**Automated checks:** 12 passed, 0 failed
**Human checks required:** 0
**Total verification time:** ~20 min

---
*Verified: 2026-12-05T08:14:40Z*
*Verifier: Claude (gsd-verifier)*

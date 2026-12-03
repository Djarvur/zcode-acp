---
phase: 15-automated-orca-acceptance-documentation
verified: 2026-12-03T20:22:17Z
status: passed
score: 4/4 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-PLAN.md", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-SUMMARY.md", "README.md", "cmd/zcode-acp/macapp_test.go", "cmd/zcode-acp/main.go", "cmd/zcode-acp/text_test.go", "internal/interact/security.go", "internal/interact/security_test.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/provider_platform.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:3452dd37d809a6635f77529e4b201698c4511721794a46f8136429a0d06728ef"
behavior_unverified: 0
overrides_applied: 0
---

# Phase 15: Automated Orca Acceptance & Documentation Verification Report

**Phase Goal:** Users can validate the macOS port safely in CI and follow an English guide to build, configure, and launch it with Orca.
**Verified:** 2026-12-03T20:22:17Z
**Status:** passed
**Re-verification:** No — initial verification (no prior VERIFICATION.md existed)

## Goal Achievement

### Observable Truths

Roadmap success criteria and the `15-01-PLAN.md` frontmatter truths were merged and deduplicated: plan truths 1, 2, and 3 are the same contracts as roadmap criteria 1, 2, and 4; roadmap criterion 3 is an additional regression/zero-spend truth.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Automated fixtures cover `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or Keychain in CI (ROADMAP SC1 = PLAN truth 1). | ✓ VERIFIED | `internal/supervisor/discover_mac_test.go` (`TestMacAppDiscovery`, `TestMacAppDiscoveryRejectsInvalid`, `TestMacAppOverrideForms` for `.app`/`Contents`/`Contents/MacOS/<exe>` spellings, `TestMacAppOverrideProbeRow`, `TestMacAppProviderCache` for `darwin-aarch64`, `TestMacAppSpawnContract` for argv + `ELECTRON_RUN_AS_NODE`/builtin env + proxy scrub), `bundle_internal_test.go` (`TestScanMacApps`, `TestMacAppInstall`), `spawn_test.go` (`TestSpawnArgvForInstallMacApp`), and `security_test.go` (exact `/usr/bin/security find-generic-password -s "ZCode Credential Encryption" -a <hex> -w` argv/env, injected exec) all use temp fixtures and injected seams — no real desktop or Keychain. `GOOS=darwin GOARCH=arm64|amd64 CGO_ENABLED=0 go vet ./...` exits 0 at HEAD; the identical fixture files passed the `pr-sanity` macOS arm64 + macOS amd64 jobs on commits `6259266` (run 45797463917) and `07d1152` (run 46059125535), both 7/7 jobs success. |
| 2 | `zcode-acp omp --print --mode text @file` completes against a fake macOS `.app` backend with the existing stdout contract and correct exit status (ROADMAP SC2 = PLAN truth 2). | ✓ VERIFIED | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` PASS (2.87s): both shipped launcher arms. "shipping Node default" asserts fake-node argv exactly `[<app>/Contents/Resources/glm/zcode.cjs app-server --stdio]`; "explicit Electron fallback" asserts the bundle executable shim ran. Both assert exact stdout `Answer: done\n`, exit 0, exactly one `workspace/generateText`, the prompt/selection on the wire, and zero ACP frames (`assertTextStdout`, `assertOmpTextMacAppWire`). |
| 3 | Linux AppImage/FUSE regression coverage remains green while macOS `.app` runs bypass that path, and all automated acceptance remains zero-spend with no real credentials (ROADMAP SC3). | ✓ VERIFIED | `go test -race -count=1 ./...` PASS at HEAD, including the full `internal/supervisor` AppImage/FUSE mount suite (`TestMountHappyPath`, `TestMountNoExtraction`, `TestMountFailures`, `TestMountLost`, `TestMountGuard`, `TestMountStop`, …). The E2E uses `cmd/fake-app-server` over stdio with committed scenario JSON (`testdata/omp-text-e2e.json`) and the fixture key `fixture-key-not-a-credential`; no network, real desktop, or credential store is reached. README states CI runs offline test tiers only. |
| 4 | The English README documents macOS builds, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations (ROADMAP SC4 = PLAN truth 3). | ✓ VERIFIED | `README.md` (487 lines, English): platform support and macOS build/release artifacts (lines 17–69, 76–81), discovery of `/Applications/ZCode.app` + `$HOME/Applications/ZCode.app`, Info.plist validation, provider cache and Node launcher (46–62, 88–91), Keychain prerequisites and the four coded failure arms plus one-time access approval (93–95, 150–155, 177–184), Orca per-agent override and GUI-launched PATH union (264–297), explicit macOS limitations (236–238). `mise run check-docs` exit 0. |

**Score:** 4/4 truths verified (0 present, behavior-unverified)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Fake ZCode.app text-task E2E | ✓ VERIFIED | 216 lines; builds a fake `ZCode.app` (Info.plist, `Contents/MacOS/ZCode` shim, `Contents/Resources/glm/zcode.cjs`, bundled provider table), runs the real built binary twice, and asserts argv markers, exact stdout/exit, one generateText, zero ACP frames. Executed at HEAD. |
| `README.md` | macOS user guide | ✓ VERIFIED | 487 lines; all five required macOS topics present in English; consumed by `mise run check-docs` (exit 0) and by `go run ./cmd/check-docs`. |

**Artifacts:** 2/2 verified

### Key Link Verification

No `must_haves.key_links` were declared in the plan; fallback wiring patterns were verified manually.

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/macapp_test.go` | Real `zcode-acp` binary → `internal/supervisor` discovery/`SpawnArgvForInstall` | `--app-server <fake .app>` on the built binary | ✓ WIRED | Test spawns the built binary; the Node/Electron marker files prove the `.app` bundle was resolved and the selected launcher executed the fake backend. |
| `cmd/zcode-acp/text_test.go` | `cmd/zcode-acp/main.go` `textRequest` | Direct unit call | ✓ WIRED | `TestOmpTextSelectionRebind` exercises `ApplyCodingPlanRebind` and the level-less account default (`defaultAccountReasoningLevel`). |
| `README.md` | `cmd/check-docs` | `mise run check-docs` | ✓ WIRED | Exit 0 at HEAD. |

**Wiring:** 3/3 connections verified

### Data-Flow Trace (Level 4)

Not applicable — this phase ships test fixtures and documentation, not rendered/user-visible data flows. The E2E's data path (fake app-server scenario → stdout) was executed and asserted end to end.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Fake `.app` Orca text E2E (both launcher arms) | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` | PASS, 2.87s | ✓ PASS |
| Account selection rebind / level fallback | `go test ./cmd/zcode-acp -run TestOmpTextSelectionRebind -count=1 -v` | PASS | ✓ PASS |
| Darwin fixtures compile (all packages incl. tests) | `GOOS=darwin GOARCH=arm64|amd64 CGO_ENABLED=0 go vet ./...` | exit 0 both architectures | ✓ PASS |
| Darwin cross-builds | `GOOS=darwin GOARCH=arm64|amd64 CGO_ENABLED=0 go build ./...` | exit 0 both architectures | ✓ PASS |
| Documentation gate | `mise run check-docs` | exit 0 | ✓ PASS |
| Full default suite (Linux) | `go test -race -count=1 ./...` | exit 0; all packages ok | ✓ PASS |
| CI evidence for macOS-only fixtures | `gh run view 45797463917` / `46059125535` | 7/7 jobs success each, incl. macOS arm64 + macOS amd64 `mise run ci` | ✓ PASS |

### Probe Execution

N/A — no probes are declared in `15-01-PLAN.md`/`15-01-SUMMARY.md`, and no `scripts/*/tests/probe-*.sh` exist. This is a tests/documentation phase, not a migration or tooling phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MTEST-02 | `15-01-PLAN.md` | Automated fixtures cover macOS `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or keychain in CI. | ✓ SATISFIED | Fixtures above; darwin-tagged tests unchanged since a CI run whose macOS jobs passed; all-platform provider mapping and spawn-argv tests executed locally as part of `internal/supervisor`. |
| MORCA-01 | `15-01-PLAN.md` | `zcode-acp omp --print --mode text @file` completes through a fake macOS `.app` backend with correct stdout and exit status. | ✓ SATISFIED | `TestOmpTextMacAppEndToEnd` executed at HEAD; exact stdout/exit/frame assertions. |
| MDOC-01 | `15-01-PLAN.md` | README documents macOS build, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations in English. | ✓ SATISFIED | README sections cited in truth 4; `mise run check-docs` exit 0. |

**Coverage:** 3/3 requirements satisfied. No orphaned requirements: `.planning/REQUIREMENTS.md` maps exactly MTEST-02, MORCA-01, and MDOC-01 to Phase 15; MORCA-02 is Phase 16 and out of scope for this phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `cmd/zcode-acp/macapp_test.go` | MORCA-01 | 1 test / 2 subtests | 0 | None | Behavioral (exact stdout, exit, frame count) | PASS |
| `internal/supervisor/discover_mac_test.go` | MTEST-02 | 6 tests | 0 | None | Value + Behavioral (argv/env, cache path, probe rows) | PASS |
| `internal/supervisor/bundle_internal_test.go` | MTEST-02 | 2 tests | 0 | None | Value (install fields) | PASS |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`) | MTEST-02 | 1 test | 0 | None | Value (exact argv) | PASS |
| `internal/supervisor/provider_platform_test.go` | MTEST-02 | 1 test | 0 | None | Value (platform dir mapping) | PASS |
| `internal/interact/security_test.go` | MTEST-02 | 3 tests | 0 | None | Value (exact argv/env, decoded key, error classes) | PASS |

**Disabled tests on requirements:** 0
**Circular patterns detected:** 0 — expected values come from committed, hand-authored scenario JSON, not from the system under test.
**Insufficient assertions:** 0

### Decision Coverage

Skipped — the phase directory has no `*-CONTEXT.md` (no `<decisions>` block to check); the gate has nothing to evaluate.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `README.md` | 427 | "Placeholder skeleton for the future self-hosted GNOME desktop e2e runner; inert until a runner is registered (Phase 7)" | ℹ️ Info | Pre-existing (commit `3ca6e96`, 2026-11-19), describes an intentionally inert manual workflow and names its follow-up phase; not phase-15 debt and not a rendered user path. |

Debt-marker scan of the phase-modified files (`macapp_test.go`, `main.go`, `text_test.go`, `README.md`) found no `TBD`/`FIXME`/`XXX` markers. No stub returns or hardcoded-empty data are on a user-visible path in the changed code.

**Anti-patterns:** 1 found (0 blockers, 0 warnings, 1 info)

## Human Verification Required

N/A — this is an automated-acceptance and documentation phase with no user-facing runtime element to observe. The CI validation is programmatic, and the README content was verified by inspection plus the check-docs gate. The live macOS Orca run is the separate, still-blocked MORCA-02 / Phase 16 gate, and the open Phase 14 live-Keychain gate is unrelated to this phase.

## Gaps Summary

**No gaps found.** The fake `.app` E2E passes against the real built binary with Orca's argv, the Darwin discovery/override/provider-cache/Keychain fixtures exist, compile for both macOS architectures, and passed in the macOS CI jobs, the Linux AppImage/FUSE regression suite is green, and the English macOS guide covers build, discovery, Keychain prerequisites, Orca launch, and limitations under the passing docs gate. Phase goal achieved; ready to proceed.

## Verification Metadata

**Verification approach:** Goal-backward (ROADMAP success criteria + PLAN frontmatter must-haves)
**Must-haves source:** ROADMAP.md Phase 15 success criteria merged with `15-01-PLAN.md` frontmatter (3 plan truths dedupe onto criteria 1, 2, 4)
**Automated checks:** 7 passed, 0 failed
**Human checks required:** 0
**Total verification time:** ~30 min

---
*Verified: 2026-12-03T20:22:17Z*
*Verifier: Claude (gsd-verifier)*

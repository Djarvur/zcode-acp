---
phase: 15-automated-orca-acceptance-documentation
verified: 2026-12-04T22:14:38Z
status: passed
score: 4/4 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-PLAN.md", ".planning/phases/15-automated-orca-acceptance-documentation/15-01-SUMMARY.md", "README.md", "cmd/fake-app-server/main.go", "cmd/zcode-acp/macapp_test.go", "cmd/zcode-acp/main.go", "cmd/zcode-acp/main_test.go", "cmd/zcode-acp/testdata/omp-text-e2e.json", "cmd/zcode-acp/text_test.go", "internal/interact/security.go", "internal/interact/security_test.go", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/provider_platform.go", "internal/supervisor/provider_platform_test.go", "internal/supervisor/spawn_test.go"]
covered_digest: "v4:sha256:f317fd2b86b49731e89064f591beaa5a3b13ec0b2c6efb495a080475db08f566"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 4/4
  gaps_closed: []
  gaps_remaining: []
  regressions: []
advisory:
  - finding: "Open code-review blocker CR-01: the account level fallback hardcodes `low` instead of the selected model's advertised reasoning level, so a level-less account selection for a model that does not advertise `low` can be refused by the level-strict backend."
    category: other
    reason: "Raised by the separate phase-15 code review (15-REVIEW.md, recorded after the previous verification) and still `open` in 15-REVIEW-DISPOSITION.md. It does not map to a phase-15 ROADMAP success criterion or PLAN must-have, and the review supplied no failing test or reproducible command. Triage through the review/gap-closure flow rather than this must-have gate."
    evidence_status: "none provided (static code reading only; no failing test or repro command). See .planning/phases/15-automated-orca-acceptance-documentation/15-REVIEW.md CR-01."
---

# Phase 15: Automated Orca Acceptance & Documentation Verification Report

**Phase Goal:** Users can validate the macOS port safely in CI and follow an English guide to build, configure, and launch it with Orca.
**Verified:** 2026-12-04T22:14:38Z
**Status:** passed
**Re-verification:** Yes — after the phase-12 gap closure changed shared covered files (`cmd/zcode-acp/main.go`, `internal/supervisor/*`) and made the previous report's fingerprint stale.

## Goal Achievement

### Observable Truths

Roadmap success criteria and the `15-01-PLAN.md` frontmatter truths were merged and deduplicated: plan truths 1, 2, and 3 are the same contracts as roadmap criteria 1, 2, and 4; roadmap criterion 3 is the additional regression/zero-spend truth.

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Automated fixtures cover `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or Keychain in CI (ROADMAP SC1 = PLAN truth 1). | ✓ VERIFIED | Current tree after the phase-12 closure: the untagged `internal/supervisor/bundle_test.go` (`TestMacAppOverridePath`, `TestMacAppInstallRejections`, `TestMacAppNamedDirectoryIsRejected`, `TestMacAppDirs`, `TestScanMacApps`) and `bundle_unix_test.go` (`TestMacAppInstall`, `TestMacAppOverrideForms`, `TestMacAppNewestSelection`, `TestMacStageRowOrder`) now execute on the Linux gate — all PASS. `TestProviderPlatformDir` PASS covers `darwin-aarch64`/`darwin-x86_64`. The Darwin-tagged `discover_mac_test.go` (7 tests incl. `TestMacAppDiscovery`, `TestMacAppInvalidOverrideIsTerminal`, `TestMacAppProviderCache`, `TestMacAppSpawnContract`, `TestMacProbeOrder`) and `internal/interact/security_test.go` (exact `/usr/bin/security find-generic-password -s "ZCode Credential Encryption" -a <hex> -w` argv/env, injected exec) compile for darwin/arm64 (`go test -c` exit 0; `GOOS=darwin GOARCH=arm64|amd64 go vet ./...` exit 0). `TestSpawnArgvForInstallMacApp` PASS on Linux; the E2E asserts the exact Node argv. All fixtures use `t.TempDir()` and injected seams — no real desktop, Keychain, network, or credential. Residual: the Darwin-tagged assertions are compiled but not executable on this Linux host, and the closure commits are local/unpushed so no hosted macOS CI run exists for HEAD (same Info-level residual phase 12 recorded). |
| 2 | `zcode-acp omp --print --mode text @file` completes against a fake macOS `.app` backend with the existing stdout contract and correct exit status (ROADMAP SC2 = PLAN truth 2). | ✓ VERIFIED | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` PASS (2.06s) after the phase-12 gap changes: both launcher arms ran. "shipping Node default" asserts the fake-node argv exactly `[<app>/Contents/Resources/glm/zcode.cjs app-server --stdio]`; "explicit Electron fallback" asserts the bundle executable shim ran. Both assert exact stdout, exit 0, exactly one `workspace/generateText`, the prompt/selection on the wire, and zero ACP frames (`assertTextStdout`, `assertOmpTextMacAppWire`). |
| 3 | Linux AppImage/FUSE regression coverage remains green while macOS `.app` runs bypass that path, and all automated acceptance remains zero-spend with no real credentials (ROADMAP SC3). | ✓ VERIFIED | `go test -race -count=1 ./...` PASS at HEAD, including the full `internal/supervisor` AppImage/FUSE mount suite (`TestMountHappyPath`, `TestMountNoExtraction`, `TestMountFailures`, `TestMountLost`, `TestMountGuard`, `TestMountStop`, …) and the phase-12 plist/override closure tests. The E2E uses `cmd/fake-app-server` over stdio with committed scenario JSON (`testdata/omp-text-e2e.json`) and the fixture key `fixture-key-not-a-credential`; `macAppInstall` returns `AppImage: ""`, so macOS `.app` installs never enter the mount path. No network, real desktop, or credential store is reached. |
| 4 | The English README documents macOS builds, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations (ROADMAP SC4 = PLAN truth 3). | ✓ VERIFIED | `README.md` (487 lines, English, unchanged by the phase-12 closure): platform support and macOS build/release artifacts (lines 17–69, 76–81), discovery of `/Applications/ZCode.app` + `$HOME/Applications/ZCode.app`, Info.plist validation, provider cache and Node launcher (46–62, 86–95), Keychain prerequisites and the four coded failure arms plus one-time access approval (150–155, 177–184), Orca per-agent override and GUI-launched PATH union (264–297), explicit macOS limitations (236–238). `mise run check-docs` exit 0 at HEAD. |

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
| `cmd/zcode-acp/macapp_test.go` | Real `zcode-acp` binary → `internal/supervisor` discovery/`SpawnArgvForInstall` | `--app-server <fake .app>` on the built binary | ✓ WIRED | Test spawns the built binary; the Node/Electron marker files prove the `.app` bundle was resolved and the selected launcher executed the fake backend. Still passes after `main.go` migrated the override seam to `OverrideInstallContextReason` and the phase-12 terminal-rejection semantics. |
| `cmd/zcode-acp/text_test.go` | `cmd/zcode-acp/main.go` `textRequest` | Direct unit call | ✓ WIRED | `TestOmpTextSelectionRebind` exercises `ApplyCodingPlanRebind` and the level-less account default (`defaultAccountReasoningLevel`); PASS at HEAD. |
| `README.md` | `cmd/check-docs` | `mise run check-docs` | ✓ WIRED | Exit 0 at HEAD. |

**Wiring:** 3/3 connections verified

### Data-Flow Trace (Level 4)

Not applicable — this phase ships test fixtures and documentation, not rendered/user-visible data flows. The E2E's data path (fake app-server scenario → stdout) was executed and asserted end to end.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Fake `.app` Orca text E2E (both launcher arms) | `go test ./cmd/zcode-acp -run TestOmpTextMacAppEndToEnd -count=1 -v` | PASS, 2.06s | ✓ PASS |
| Account selection rebind / level fallback | `go test ./cmd/zcode-acp -run TestOmpTextSelectionRebind -count=1 -v` | PASS | ✓ PASS |
| Phase-15/12 package suites | `go test ./internal/supervisor ./internal/interact ./cmd/zcode-acp -count=1` | PASS (3.4s / 1.4s / 66.6s) | ✓ PASS |
| macOS fixture and mount behavior on Linux gate | `go test ./internal/supervisor -run 'TestMount|TestMacApp|TestScanMacApps|TestMacStageRowOrder|TestSpawnArgvForInstallMacApp' -count=1 -v` | PASS (all listed tests) | ✓ PASS |
| Darwin provider-platform mapping | `go test ./internal/supervisor -run TestProviderPlatform -count=1 -v` | PASS (`darwin/arm64`, `darwin/amd64`) | ✓ PASS |
| Darwin fixtures compile (all packages incl. tests) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64|amd64 go vet ./...` | exit 0 both architectures | ✓ PASS |
| Darwin test binaries compile | `GOOS=darwin GOARCH=arm64 go test -c` for `./internal/supervisor`, `./internal/interact`, `./cmd/zcode-acp` | exit 0 all three | ✓ PASS |
| Darwin cross-builds | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64|amd64 go build ./...` | exit 0 both architectures | ✓ PASS |
| Documentation gate | `mise run check-docs` | exit 0 | ✓ PASS |
| Full default suite (Linux) | `go test -race -count=1 ./...` | exit 0; all packages ok | ✓ PASS |

### Probe Execution

N/A — no probes are declared in `15-01-PLAN.md`/`15-01-SUMMARY.md`, and no `scripts/*/tests/probe-*.sh` exist. This is a tests/documentation phase, not a migration or tooling phase.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| MTEST-02 | `15-01-PLAN.md` | Automated fixtures cover macOS `.app` discovery/override, exact app-server argv, provider-cache selection, and the Keychain command contract without touching a real desktop or keychain in CI. | ✓ SATISFIED | Fixtures above; the phase-12 closure relocated the platform-neutral tests to the Linux gate (all PASS) and the Darwin-tagged remainder compiles for both macOS architectures. |
| MORCA-01 | `15-01-PLAN.md` | `zcode-acp omp --print --mode text @file` completes through a fake macOS `.app` backend with correct stdout and exit status. | ✓ SATISFIED | `TestOmpTextMacAppEndToEnd` executed at HEAD; exact stdout/exit/frame assertions. |
| MDOC-01 | `15-01-PLAN.md` | README documents macOS build, ZCode discovery, Keychain prerequisites, Orca launch, and explicit platform limitations in English. | ✓ SATISFIED | README sections cited in truth 4; `mise run check-docs` exit 0. |

**Coverage:** 3/3 requirements satisfied. No orphaned requirements: `.planning/REQUIREMENTS.md` maps exactly MTEST-02, MORCA-01, and MDOC-01 to Phase 15; MORCA-02 is Phase 16 and out of scope for this phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `cmd/zcode-acp/macapp_test.go` | MORCA-01 | 1 test / 2 subtests | 0 | None | Behavioral (exact stdout, exit, frame count, launcher argv) | PASS (see WR-02 note) |
| `internal/supervisor/discover_mac_test.go` | MTEST-02 | 7 tests | 0 | None | Value + Behavioral (discovery rows, cache path, argv/env) | PASS (compiled darwin; not executed here) |
| `internal/supervisor/bundle_test.go` | MTEST-02 | 6 macOS-related tests | 0 | None | Value (override spellings, rejection reasons, scan, dirs) | PASS (Linux-executed) |
| `internal/supervisor/bundle_unix_test.go` | MTEST-02 | 4 tests | 0 | None | Value + Behavioral (identical Install across forms, row order) | PASS (Linux-executed) |
| `internal/supervisor/bundle_internal_test.go` | MTEST-02 | 1 test | 0 | None | Value (plist binary context) | PASS (compiled darwin) |
| `internal/supervisor/spawn_test.go` (`TestSpawnArgvForInstallMacApp`) | MTEST-02 | 1 test | 0 | None | Value (exact argv; Node/default + explicit disable) | PASS (Linux-executed) |
| `internal/supervisor/provider_platform_test.go` | MTEST-02 | 1 test / 6 subtests | 0 | None | Value (platform dir mapping) | PASS (Linux-executed) |
| `internal/interact/security_test.go` | MTEST-02 | 3 tests | 0 | None | Value (exact argv/env, decoded key, error classes) | PASS (compiled darwin) |

**Disabled tests on requirements:** 0
**Circular patterns detected:** 0 — expected values come from committed, hand-authored scenario JSON, not from the system under test.
**Insufficient assertions:** 0 on the requirement-linked contracts. Review WR-01 notes the rebind subtest asserts against `defaultAccountReasoningLevel` itself; the level contract is not a phase-15 must-have and is tracked as CR-01/WR-01 in the review. Review WR-02 notes the explicit-fallback E2E subtest cannot itself detect a broken disable flag; that flag is independently covered by `TestSpawnArgvForInstallMacApp` (`ZCODE_ACP_DISABLE_NODE_LAUNCHER=1` with a node fixture present), so no requirement gap.

### Decision Coverage

Skipped — the phase directory has no `*-CONTEXT.md` (no `<decisions>` block to check); the gate has nothing to evaluate.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| covered files | — | No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` debt markers in any phase-modified or phase-12-relocated covered file | — | None — debt-marker gate clean. |
| `README.md` | 427 | "Placeholder skeleton for the future self-hosted GNOME desktop e2e runner; inert until a runner is registered (Phase 7)" | ℹ️ Info | Pre-existing (commit `3ca6e96`, 2026-11-19), describes an intentionally inert manual workflow and names its follow-up phase; not phase-15 debt and not a rendered user path. |
| `README.md` | 426 | Stale release-workflow row ("inert until the release flow lands (no `.goreleaser.yaml` yet)") | ℹ️ Info | Pre-existing line (commit `3ca6e96`), flagged as review IN-01; file and workflow exist now. Not part of MDOC-01's required macOS topics. |
| `internal/supervisor/discover_mac_test.go`, `internal/interact/security_test.go` | — | Darwin-tagged tests are compiled for darwin/arm64/amd64 but were not executed on this Linux host; the closure commits are local/unpushed, so no hosted macOS CI run exists for HEAD | ℹ️ Info | Residual execution risk matches the phase-12 verification note; the untagged model and resolver they cover execute and pass on the Linux gate. Run `go test ./...` on macOS (or push to CI) to close the execution gap. |
| `.planning/phases/15-automated-orca-acceptance-documentation/15-REVIEW-DISPOSITION.md` | 5–33 | All seven review findings (CR-01, WR-01..03, IN-01..03) still recorded as `open` | ℹ️ Info | Bookkeeping: the separate review gate has not been triaged; CR-01 is surfaced in the Advisory section below. Not a phase-15 must-have failure. |

No blocker or warning anti-patterns were found in the covered files.

### Advisory (New Scope, Unevidenced)

New-scope findings from Step 7 / this re-verification round that lack deterministic evidence — reported, not blocking, and they do not revert a completed must-have.

| # | Finding | Category | Why Advisory |
|---|---------|----------|--------------|
| 1 | Open code-review blocker CR-01: account level fallback fabricates `low` instead of the model's advertised level; a level-less account selection for a model advertising only `high`/`medium` (per the fake catalog fixtures) can be refused by the level-strict backend. | other | Raised by the separate phase-15 code review recorded after the previous verification; it maps to no ROADMAP success criterion or PLAN must-have, and no failing test or reproducible command was supplied. Triage via 15-REVIEW-DISPOSITION.md. |

## Human Verification Required

N/A — this is an automated-acceptance and documentation phase with no user-facing runtime element to observe (infrastructure/test-and-documentation scoping). All acceptance criteria are programmatic. The live macOS Orca run is the separate, still-blocked MORCA-02 / Phase 16 gate, and the open Phase 14 live-Keychain gate is unrelated to this phase.

## Gaps Summary

**No must-have gaps.** The phase-12 gap closure changed `cmd/zcode-acp/main.go` (override help text and the reason-carrying `Probers.Override` seam), `internal/supervisor/{bundle,discover,discovery_*}.go`, and relocated several macOS fixtures from Darwin-tagged files into the untagged Linux gate. Re-verification at the current tree confirms the phase-15 deliverables still hold:

- the fake `.app` text-task E2E (`TestOmpTextMacAppEndToEnd`) passes both launcher arms with exact stdout/exit and one `generateText`, so the phase-12 seam migration did not regress MORCA-01;
- MTEST-02's fixtures remain present and now execute more of their contracts on the Linux gate, with the Darwin-only remainder compiling for both macOS architectures;
- the Linux AppImage/FUSE regression suite is green, and the acceptance path stays zero-spend;
- the README guide is unchanged and passes `check-docs`.

One open code-review finding (CR-01) is recorded as an advisory: it concerns the account level fallback, is not mapped to a phase-15 success criterion or must-have, and carries no failing test or repro command. Recommend triaging it through the review/gap-closure flow.

## Verification Metadata

**Verification approach:** Goal-backward (ROADMAP success criteria + PLAN frontmatter must-haves)
**Must-haves source:** ROADMAP.md Phase 15 success criteria merged with `15-01-PLAN.md` frontmatter (3 plan truths dedupe onto criteria 1, 2, 4)
**Re-verification trigger:** Phase-12 gap closure modified a covered file (`cmd/zcode-acp/main.go`) and shared supervisor fixtures, invalidating the previous `covered_digest` (`v4:sha256:3452dd37…` → `v4:sha256:f317fd2b…`)
**Automated checks:** 10 passed, 0 failed
**Human checks required:** 0
**Total verification time:** ~25 min

---
*Verified: 2026-12-04T22:14:38Z*
*Verifier: Claude (gsd-verifier)*

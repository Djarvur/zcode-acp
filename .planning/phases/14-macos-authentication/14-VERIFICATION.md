---
phase: 14-macos-authentication
verified: 2026-12-07T10:41:05Z
status: passed
score: 5/5 must-haves verified
covered_files:
  - .planning/phases/14-macos-authentication/14-01-PLAN.md
  - .planning/phases/14-macos-authentication/14-01-SUMMARY.md
  - .planning/phases/14-macos-authentication/14-REVIEW-DISPOSITION.md
  - .planning/phases/14-macos-authentication/14-UAT.md
  - cmd/zcode-acp/main.go
  - cmd/zcode-acp/text_test.go
  - internal/acpfront/auth.go
  - internal/acpfront/auth_test.go
  - internal/acpfront/front.go
  - internal/acpfront/probe_catalog_internal_test.go
  - internal/interact/cipherdecrypt.go
  - internal/interact/cipherdecrypt_test.go
  - internal/interact/keyring_darwin.go
  - internal/interact/keyring_linux.go
  - internal/interact/keyring_windows.go
  - internal/interact/keyringprobe.go
  - internal/interact/keyringprobe_classify_internal_test.go
  - internal/interact/keyringprobe_darwin.go
  - internal/interact/keyringprobe_real_internal_test.go
  - internal/interact/keyringprobe_test.go
  - internal/interact/loader_errors.go
  - internal/interact/security.go
  - internal/interact/security_test.go
covered_digest: "v4:sha256:287fd53d376b835b682af1ddf54d439819276838da95fb355a19a0ec2e5fddf5"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 4/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 14: macOS Authentication Verification Report

**Phase Goal:** Users can authenticate through either existing path on macOS, with OAuth secrets handled by Keychain and failures kept actionable and private.
**Verified:** 2026-12-07T10:41:05Z (HEAD `11f0554`; implementation files byte-identical to CI-verified `ec70e97`)
**Status:** passed
**Re-verification:** Yes — after commits `6931120` and `ec70e97` changed covered `internal/interact/keyringprobe_darwin.go` and added the real-Keychain test; `14-UAT.md` completed 2/2.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | The api-key authentication path still completes without touching Keychain. | ✓ VERIFIED | `internal/acpfront/auth.go:415-468` (`authenticateAPIKey`) reads only `auth.Keys`, the snapshot builder, push/refresh and the read-back watcher; it never reads `auth.Probe`, `Creds`, or a `KeyLoader`. Dispatch at `auth.go:192-197` sends only `zai-individual-coding-plan` to `authenticateCodingPlan`; every other method (including `zai-api-key`) goes to `authenticateAPIKey`. `TestAuthenticate` (6/6 subtests) and `TestCodingPlanAuth/api-key_arm_stays_green_with_the_coding-plan_seams_present` pass on the current tree. `internal/acpfront` is unchanged since the prior pass (`git diff --name-status 83022f1..HEAD` lists no acpfront file). |
| 2 | enc:v2:os credentials decrypt through the macOS login Keychain with the existing service/account identity. | ✓ VERIFIED | Identity/command/decode are present and wired: `security find-generic-password -s "ZCode Credential Encryption" -a <hex(sha256(resolveRealPath(credentialsPath)))> -w` (`internal/interact/security.go:79-100`; service constant `cipherdecrypt.go:80`), base64url-to-32-byte decode (`cipherdecrypt.go:346-357`, `security.go:103-115`), Darwin factory (`keyring_darwin.go:9-11`), production wiring at `cmd/zcode-acp/main.go:941` (CredentialStore v2 loader), `main.go:945` (proactive prober) and `main.go:1025` (CredentialDecrypt/cipher responder). The live behavior is now recorded: `14-UAT.md` test 1 (human, macOS, real desktop login) `result: pass`, and macOS CI run `47799939996` at the implemented SHA is green on both macOS jobs. Automated real-`/usr/bin/security` coverage now exists for the probe path (`keyringprobe_real_internal_test.go`), while the desktop-item decrypt itself remains the UAT-1 human evidence. |
| 3 | Keychain lookup uses a bounded /usr/bin/security invocation. | ✓ VERIFIED | `DefaultSecurityBin = "/usr/bin/security"` (`security.go:27`), `SecurityLookupTimeout = 15s` (`security.go:35`), `defaultSecurityExec` applies `context.WithTimeout` + `exec.CommandContext` (`security.go:118-132`). The Darwin probe applies its own 5 s bound (`keyringprobe_darwin.go:37,156-157`). `security_test.go:197-228` asserts the deadline and exact argv; `security_test.go:250-264` proves a hung lookup returns the coded timeout; the new real-Keychain locked arm asserts the lookup returns within `KeyringProbeTimeout+10s` (`keyringprobe_real_internal_test.go:197-216`). |
| 4 | Missing and locked Keychain items produce distinct actionable coded errors. | ✓ VERIFIED | Distinct sentinels `ErrKeychainBinaryMissing`, `ErrKeychainNoEntry`, `ErrKeychainLocked`, `ErrKeychainLookupTimeout` (`keyringprobe_darwin.go:21-34`); the timeout sentinel now carries the unlock hint (`keyringprobe_darwin.go:30-33`, commit `ec70e97`); classifier maps missing binary, missing item, locked/ACL markers, timeout and cancellation (`keyringprobe_darwin.go:144-178`) and never echoes stderr (logs carry only class and latency, `keyringprobe_darwin.go:136-141`). `TestKeychainProbeRealMissingItem` drives the production classifier over real `/usr/bin/security` stderr and asserts `ErrKeychainNoEntry` with no raw stderr echo; `TestKeychainProbeRealLocked` asserts a real locked keychain yields exactly `ErrKeychainLocked` or the bounded, actionable `ErrKeychainLookupTimeout`, with the unlock hint and no raw stderr echo. Both passed macOS arm64/amd64 CI (run `47799939996`; `internal/interact` 8.393 s arm64, 9.957 s amd64 — consistent with the 5 s bound executing rather than skipping). The previous fixture-only reliance is closed: the markers are shared via `keychainLockedMarkers()` (commit `6931120`) and the timeout arm is a production-valid actionable outcome. |
| 5 | No key material or decrypted plaintext reaches logs or stdout. | ✓ VERIFIED | Decrypt logs carry only request ids, lengths and codes (`cipherdecrypt.go:149-196`); loader failures wrap the exec error without captured stdout (`security.go:103-132`); the probe logs only class and latency (`keyringprobe_darwin.go:136-141`); the new real-Keychain tests assert probe errors never echo raw `security` stderr (`keyringprobe_real_internal_test.go:159-161,222-224`). `TestCredentialDecryptLogHygiene` passes on the current tree and asserts the key (base64url/base64/hex) and plaintext never appear in logs. |

**Score:** 5/5 truths verified (0 present, behavior-unverified)

### Re-Verification Scope

The previous pass (`2026-12-05T08:13:06Z`, HEAD `83022f1`) was `human_needed` with 4/5 and no gaps; its single behavior-unverified truth was the live macOS Keychain decrypt, and its second human item was the real locked/missing error distinction.

Since then, the only implementation changes are:

- `internal/interact/keyringprobe_darwin.go` — extracts the locked stderr markers into `keychainLockedMarkers()` (`6931120`) and adds the unlock hint to `ErrKeychainLookupTimeout` (`ec70e97`).
- `internal/interact/keyringprobe_real_internal_test.go` (new, darwin-only) — real-`/usr/bin/security` tests over an isolated throwaway keychain: real missing-item stderr classification, and real locked-keychain behavior accepting the locked marker or the bounded timeout, both asserted actionable and private.
- `internal/supervisor/*_test.go` — unrelated layout-fixture change (`bb43968`), not on the phase path.
- Planning artifacts — `14-UAT.md` completed 2/2 (`11f0554`), `COVERAGE.md` added. `11f0554` changes only `14-UAT.md`; implementation files at HEAD are byte-identical to CI-verified `ec70e97`.

`internal/interact/security.go`, `internal/acpfront/**`, `cmd/zcode-acp/main.go`, `go.mod` and `go.sum` are unchanged since the prior pass. No regression to any previously passed truth was found.

### Plan-Path Deviations (intent verified, literal paths stale)

The PLAN frontmatter names `internal/interact/desktop.go` and the factory pattern `NewDesktopKeyLoader`. That file was added in commit `6a62c96` and then removed by the platform split; the same factory now lives in build-tagged files:

- `internal/interact/keyring_darwin.go:9-17` — `NewPlatformKeyLoader` / `NewPlatformKeyringProber` (Keychain)
- `internal/interact/keyring_linux.go:14-22` — same factory over `secret-tool`
- `internal/interact/keyring_windows.go:80-93` — same factory over Credential Manager

This is a later-phase refactor, not an execution failure: the intent ("Platform key loader/prober factory", "platform factory used by coding-plan machinery and cipher responder") is present and wired. The raw `verify.artifacts` query reports 2/3 (`desktop.go` "File not found", exit 1) and `verify.key-links` reports 0/1 (`Pattern "NewDesktopKeyLoader" not found`, exit 1); those raw results are recorded rather than suppressed, and the equivalent-path verification below is the adjudication. Phase-review finding IN-02 tracks the stale plan artifact names.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/interact/security.go` | macOS Keychain KeyLoader and bounded security invocation | ✓ VERIFIED | 132 substantive lines; implements `KeyLoader`, builds the exact argv identity, 15 s bound, base64url 32-byte decode; wired through `keyring_darwin.go:9-11` and `NewKeychainProber`. `verify.artifacts` passes. Unchanged since the prior pass. |
| `internal/interact/keyringprobe.go` | Keychain-aware probe classification with locked/missing arms | ✓ VERIFIED | 25-line shared seam (`ErrKeyringNoEntry`, `KeyringProber`, probe codes). The Darwin classification arms are in `keyringprobe_darwin.go` (189 lines: four sentinels, shared marker list, bounded exec/classifier). `verify.artifacts` passes. |
| `internal/interact/desktop.go` | Platform key loader/prober factory | ✓ VERIFIED (equivalent) | Planned path absent from the current tree (superseded by the platform split; raw `verify.artifacts` reports "File not found"); equivalent factory present and wired in `keyring_darwin.go`, `keyring_linux.go`, `keyring_windows.go`. See Plan-Path Deviations. |

**Artifacts:** 3/3 verified (one via equivalent current path)

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/main.go` | platform factory (`keyring_{darwin,linux,windows}.go`) | coding-plan machinery and cipher responder use the platform factory | ✓ WIRED (renamed) | `NewPlatformKeyLoader` at `main.go:941` (CredentialStore v2 loader) and `main.go:1025` (CredentialDecrypt/cipher responder); `NewPlatformKeyringProber` at `main.go:945` (proactive prober fed to `acpfront.WithAuth`). No direct `SecretToolKeyLoader`/`NewKeyringProber`/`SecurityKeyLoader` construction remains in `cmd/` (the only direct constructors are inside the platform factory files). Raw `verify.key-links` reports 0/1 for the stale `NewDesktopKeyLoader` pattern; adjudicated as the same connection under the renamed factory. |

**Wiring:** 1/1 connections verified

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| `SecurityKeyLoader.LoadKey` | 32-byte key | `/usr/bin/security find-generic-password … -w` stdout (production); injected exec in unit tests | Yes on production path; the real binary is now exercised by the real-Keychain probe tests, and the live desktop-item decrypt is recorded in UAT test 1 | ✓ FLOWING |
| `CredentialDecrypt.Handle` | `enc:v2:os` plaintext | Key from `KeyLoader` → `kid` check → AES-256-GCM open | Yes — exercised end to end by `TestCredentialDecryptDecrypt` and `TestCredentialDecryptLogHygiene`, passing on the current tree | ✓ FLOWING |
| `NewKeychainProber` | probe verdict | real `security` stdout/stderr classified into coded arms | Yes — exercised by `TestKeychainProbeRealMissingItem` and `TestKeychainProbeRealLocked` against real `/usr/bin/security`; both green in macOS CI | ✓ FLOWING |
| Platform factory | `KeyLoader` / `KeyringProber` | build-tagged per-OS constructors selected at compile time | Yes — Darwin build/vet and both macOS CI jobs pass; Linux/Windows files unchanged | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Interact package (race) | `go test -race -count=1 ./internal/interact` | `ok internal/interact 2.406s` | ✓ PASS |
| Authenticate + coding-plan arms | `go test -count=1 ./internal/acpfront -run 'TestAuthenticate|TestCodingPlanAuth' -v` | `ok internal/acpfront 2.143s`; all subtests PASS including `api-key_arm_stays_green…` | ✓ PASS |
| Linux keyring probe + decrypt/log hygiene | `go test -count=1 ./internal/interact -run 'TestKeyringProbe|TestCredentialDecrypt' -v` | all `TestKeyringProbe` arms and `TestCredentialDecryptLogHygiene` PASS; `ok 0.248s` | ✓ PASS |
| Darwin arm64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` | exit 0 | ✓ PASS |
| Darwin amd64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` | exit 0 | ✓ PASS |
| Darwin test type-check (all packages) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./...` | exit 0 | ✓ PASS |
| Darwin arm64 test compilation (`internal/interact`, includes the new real-Keychain test) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c ./internal/interact -o /tmp/interact-darwin-arm64.test` | exit 0, binary produced (compile only on Linux) | ✓ PASS |
| Darwin arm64 test compilation (`internal/acpfront`) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c ./internal/acpfront -o /tmp/acpfront-darwin-arm64.test` | exit 0, binary produced | ✓ PASS |
| macOS CI run on the implemented SHA (external) | GitHub PR #21, run `47799939996` (`ec70e97`) | 7/7 checks success, including `build / vet / lint / test / tidy (macOS arm64)` and `(macOS amd64)`; `internal/interact` 8.393 s arm64, 9.957 s amd64 | ✓ PASS |

**CI scope note:** The working tree's implementation files (`internal/`, `cmd/`, `go.mod`, `go.sum`) are byte-identical to CI-verified `ec70e97` (`git diff --stat ec70e97..HEAD -- internal/ cmd/ go.mod go.sum` empty); `11f0554` changes only `14-UAT.md`. GitHub Actions sets `CI=true`, so the environment-gated locked-keychain arm executes on the macOS runners; the recorded package durations are consistent with the 5 s probe bound firing.

### Probe Execution

N/A — no phase-declared probes and no `scripts/*/tests/probe-*.sh` exist. This is a Go library/CLI phase, not a migration/tooling probe phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/interact/security_test.go` (darwin) | MAUTH-02, MAUTH-03 | 3 top-level tests + 10 subtests | 0 | No | Value (exact argv, exact decoded key, `errors.Is` sentinels, deadline presence) | PASS |
| `internal/interact/keyringprobe_real_internal_test.go` (darwin, new) | MAUTH-02, MAUTH-03 | 2 tests; missing arm always, locked arm on CI or `ZCODE_ACP_REAL_KEYCHAIN=1` (ran in macOS CI) | 0 in CI (environment gate only) | No — expected values come from real `/usr/bin/security`, not the system under test | Behavioral (real external process; asserts real stderr wording, coded arm, bounded elapsed time, actionable hint, no stderr echo) | PASS |
| `internal/interact/keyringprobe_test.go` (linux) | MAUTH-03, Linux regression | 6 subtests | 0 | No | Value/behavioral | PASS |
| `internal/interact/keyringprobe_classify_internal_test.go` | MAUTH-03, Linux regression | 3 tests + 3 subtests | 0 | No | Value/behavioral | PASS |
| `internal/interact/cipherdecrypt_test.go` | MAUTH-03 | Decrypt engine + log-hygiene tests | 0 | No | Value (exact plaintext) + absence assertions on logs | PASS |
| `internal/acpfront/auth_test.go` | MAUTH-01 | `TestAuthenticate` + `TestCodingPlanAuth` incl. api-key regression | 0 | No | Value (mode recorded, PAT count 0) | PASS |
| `internal/acpfront/probe_catalog_internal_test.go` | non-phase evidence | 5 subtests | 0 | No | Value | PASS |
| `cmd/zcode-acp/text_test.go` | non-phase evidence | `TestOmpTextSelectionRebind` + `TestOmpTextAccountLevelFallback` | 0 | No | Value (exact provider/level) | PASS |

**Disabled tests on requirements:** 0 (the locked real-Keychain arm is environment-gated, not disabled; it ran in the macOS CI jobs recorded above). **Circular patterns:** 0 (fixture writes create placeholder `credentials.json` / throwaway temp keychains, not expected values generated by the system under test). **Insufficient assertions:** 0. Review warning WR-03 notes the production `defaultSecurityExec` (15 s bound) has no direct unit test; the probe's bounded-context and hung-lookup arms cover the same pattern and the Darwin suite passed macOS CI. This is recorded as a non-blocking warning, not a test-quality blocker.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| MAUTH-01 | 14-01 | The existing api-key authentication path completes on macOS without requiring Keychain. | ✓ SATISFIED | `authenticateAPIKey` never touches Keychain seams (`auth.go:415-468`); the coding-plan probe is not consulted on that arm; `TestAuthenticate` and the api-key regression arm pass on the current tree. Platform-independent code; macOS CI green. |
| MAUTH-02 | 14-01 | OAuth coding-plan authentication decrypts `enc:v2:os` credentials through macOS Keychain using the existing service/account identity and bounded `/usr/bin/security` invocation. | ✓ SATISFIED | Identity formula, argv, 15 s bound and decode path verified (`security.go`, `cipherdecrypt.go`); Darwin factory wired from `main.go:941,945,1025`; human UAT test 1 pass on macOS; real-`security` probe tests green in both macOS CI jobs at the implemented SHA. The prior `? NEEDS HUMAN` is resolved by the completed UAT plus automated real-Keychain coverage. |
| MAUTH-03 | 14-01 | Missing or locked Keychain items produce actionable coded errors, and key material is never written to logs or stdout. | ✓ SATISFIED | Distinct sentinels/classifier (`keyringprobe_darwin.go`); real missing-item stderr and real locked-keychain behavior asserted by `keyringprobe_real_internal_test.go`; unlock hint on both locked and timeout sentinels; log-hygiene test passes; macOS CI green. |

**Coverage:** 3/3 satisfied. No orphaned requirements: `REQUIREMENTS.md` maps exactly MAUTH-01..03 to Phase 14, and all three appear in the plan's `requirements` field.

### Decision Coverage

Skipped — no `CONTEXT.md` exists for Phase 14, so there are no recorded decisions to check. The decision-coverage gate is not evaluated.

### Advisory (New Scope, Unevidenced)

None. No Step 7 blocker was found, so no new-scope finding needed downgrading to advisory.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `README.md` | 168, 181-182 | macOS arms table still lists the old timeout text (`keychain probe: keychain lookup did not answer within its bound`) without the new unlock/unpromptable hint | ℹ️ Info (docs-only drift) | The live sentinel is actionable (`keyringprobe_darwin.go:30-33`); users reading the README table see the pre-`ec70e97` wording. Not a truth or requirement failure. |
| `14-REVIEW-DISPOSITION.md` | 18-21 | WR-04 still recorded `open` after `6931120`/`ec70e97` resolved it in code and tests | ℹ️ Info (planning-doc drift) | Review bookkeeping only; does not affect the phase goal. |

**Anti-patterns:** 0 blockers, 0 warnings, 2 info. No `TBD`/`FIXME`/`XXX`/`TODO`/`HACK`/`PLACEHOLDER` markers in `security.go`, `keyringprobe.go`, `keyringprobe_darwin.go`, `keyringprobe_real_internal_test.go`, `keyring_darwin.go`, or `cmd/zcode-acp/main.go`; no placeholder returns, empty handlers, or console-log implementations. The `return []string{…}` matches are literal marker/argv lists, not stubs.

### Prohibitions

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| No plaintext or unofficial credential fallback | ✓ NOT VIOLATED | Keychain/loader failure answers coded declines; no plaintext or alternate-store fallback was added. The legacy `enc:v1` loader is the pre-existing official scheme, not a new plaintext/unofficial path. |
| No key material in logs, stdout, argv, or errors | ✓ NOT VIOLATED | Argv carries only the service plus a path hash; the key stays in memory; logs carry lengths/codes; loader errors exclude captured stdout; real-Keychain tests assert no raw stderr echo; `TestCredentialDecryptLogHygiene` passes. |
| No Linux Secret Service behavior changes | ✓ NOT VIOLATED | `git diff 83022f1..HEAD` shows no Linux keyring/loader change; the Linux prober/loader tests pass on the current tree. |
| No new dependencies | ✓ NOT VIOLATED | `git diff 83022f1..HEAD -- go.mod go.sum` is empty; the later fix added no dependency. |

### Human Verification Required

None pending. `14-UAT.md` records 2/2 passes:

1. **Live macOS Keychain coding-plan authentication** — human-run on the current Mac; `result: pass` (Keychain item found under the desktop service/account identity, `enc:v2:os` decrypted, authenticate recorded read-back-proven success, logs clean).
2. **Real locked/missing Keychain errors** — `source: automated`; now covered by `TestKeychainProbeRealMissingItem` + `TestKeychainProbeRealLocked` against real `/usr/bin/security` on an isolated temp keychain; CI run `47799939996` green on macOS arm64 and amd64.

The previous `human_needed` items are therefore resolved rather than carried forward.

### Gaps Summary

**No gaps found.** All five observable truths are verified in code, tests and CI. The delta since the prior pass is narrow and exactly on the previously weak point: the locked/missing classifier is now exercised against real `/usr/bin/security` output (commit `6931120`), and the timeout arm — the real-world outcome when a GUI unlock prompt blocks the lookup — now carries the same actionable unlock hint as the locked arm (commit `ec70e97`), with the bounded outcome asserted by the test. The live macOS decrypt is recorded as a human UAT pass. The planned `desktop.go` path and `NewDesktopKeyLoader` pattern remain stale after the later platform split; the equivalent factory exists and is wired, recorded as IN-02. Phase goal is achieved.

---

_Verified: 2026-12-07T10:41:05Z_
_Verifier: Claude (gsd-verifier)_

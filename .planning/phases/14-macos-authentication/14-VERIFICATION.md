---
phase: 14-macos-authentication
verified: 2026-12-03T20:07:54Z
status: human_needed
score: 4/5
covered_files:
  - .planning/phases/14-macos-authentication/14-01-PLAN.md
  - .planning/phases/14-macos-authentication/14-01-SUMMARY.md
  - cmd/zcode-acp/main.go
  - internal/interact/cipherdecrypt.go
  - internal/interact/keyring_darwin.go
  - internal/interact/keyring_linux.go
  - internal/interact/keyring_windows.go
  - internal/interact/keyringprobe.go
  - internal/interact/keyringprobe_darwin.go
  - internal/interact/keyringprobe_test.go
  - internal/interact/loader_errors.go
  - internal/interact/security.go
  - internal/interact/security_test.go
covered_digest: "v4:sha256:75c9e618b7ba1cd1d7432321e4dbd1e4009eccc261f746d15aa0a020fd2be0d2"
behavior_unverified: 1
behavior_unverified_items:
  - truth: "enc:v2:os credentials decrypt through the macOS login Keychain with the existing service/account identity."
    test: "On a Mac with the ZCode desktop logged in, run coding-plan authentication so the bridge reads the Keychain item and decrypts an enc:v2:os credential."
    expected: "The lookup under service 'ZCode Credential Encryption' and account sha256(realpath(credentials.json)) succeeds, the credential decrypts, and authentication records a read-back-proven success with no key/plaintext in logs."
    why_human: "No automated test invokes a real Keychain: CI is zero-spend and injects the exec seam, and Linux cannot run the Darwin path. The SUMMARY's manual-run claim is not an artifact the verifier can reproduce."
overrides_applied: 0
coincidental_reliance_items:
  - truth: "Missing and locked Keychain items produce distinct actionable coded errors."
    reason: fixture-only
    harden: "On a real Mac, confirm a locked login Keychain makes /usr/bin/security emit one of the configured locked markers; otherwise a real locked item falls through to the generic no-entry arm."
human_verification:
  - test: "On the current Mac with ZCode Desktop logged in to the intended coding-plan account, run `zcode-acp omp --print --mode text <file>` (or an Orca card) so `authenticate zai-individual-coding-plan` runs end to end while capturing scrubbed bridge logs."
    expected: "The Keychain item is found under service 'ZCode Credential Encryption' / account sha256(realpath(~/.zcode/v2/credentials.json)), the enc:v2:os credential decrypts, authenticate records success (read-back proven), and bridge logs/stdout contain no key material or plaintext."
    why_human: "Real Keychain access is excluded from CI (zero-spend) and cannot run on Linux; automation uses an injected exec seam. This is the central external-service behavior of MAUTH-02."
  - test: "On the same Mac, retry coding-plan authentication with (a) the login Keychain locked or unpromptable, and (b) the Keychain item missing."
    expected: "(a) an actionable locked error ('unlock the login keychain and retry'); (b) an actionable missing error ('log in to the ZCode desktop and retry'); neither echoes raw `security` stderr or key material."
    why_human: "The unit tests classify synthetic stderr markers on macOS CI; the real `security` tool's locked-item stderr text is external-service behavior not exercised automatically."
---

# Phase 14: macOS Authentication Verification Report

**Phase Goal:** Users can authenticate through either existing path on macOS, with OAuth secrets handled by Keychain and failures kept actionable and private.
**Verified:** 2026-12-03T20:07:54Z
**Status:** human_needed
**Re-verification:** No — initial verification

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | The api-key authentication path still completes without touching Keychain. | ✓ VERIFIED | `internal/acpfront/auth.go:415-464` (`authenticateAPIKey`) never reads `AuthConfig.Probe`, `Creds`, or a `KeyLoader`; only `Keys`/snapshot/read-back are used. The coding-plan seams are constructed lazily with no exec (`internal/interact/credstore.go:114-127`, `internal/interact/keyring_darwin.go:9-17`, `internal/hostsvc/patminter.go:348-364`). `testCodingPlanAPIKeyRegression` (`internal/acpfront/auth_test.go:1123-1142`) passes with the coding-plan seams present; it ran green locally and in macOS CI. |
| 2 | enc:v2:os credentials decrypt through the macOS login Keychain with the existing service/account identity. | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | Command identity and decode path are present and tested: `security find-generic-password -s "ZCode Credential Encryption" -a <sha256(realpath(credentials.json))> -w` (`internal/interact/security.go:79-100`), matching the documented desktop formula (`/home/nil/DiskD/W/Djarvur/zcode-acp/.planning/research/REFERENCE-ADAPTERS.md:24`, `ARCHITECTURE.md:525`) and the Linux loader (`internal/interact/cipherdecrypt_linux.go:39-59`). `TestSecurityKeyLoaderLookupCommand` / `TestSecurityKeyLoaderLoadKey` pass on macOS CI with an injected exec. No automated test reads a real Keychain — see Human Verification 1. |
| 3 | Keychain lookup uses a bounded /usr/bin/security invocation. | ✓ VERIFIED | `DefaultSecurityBin = "/usr/bin/security"` (`security.go:27`) and `SecurityLookupTimeout = 15s` (`security.go:35`); `defaultSecurityExec` wraps the call with `context.WithTimeout` and `exec.CommandContext` (`security.go:118-132`). The Darwin probe test asserts the lookup context carries a deadline (`security_test.go:197-228`), and that test ran green on macOS CI. |
| 4 | Missing and locked Keychain items produce distinct actionable coded errors. | ✓ VERIFIED (coincidental-reliance) | Distinct sentinels: `ErrKeychainBinaryMissing`, `ErrKeychainNoEntry`, `ErrKeychainLocked`, `ErrKeychainLookupTimeout` (`internal/interact/keyringprobe_darwin.go:21-32`); classifier maps missing binary/item, locked/ACL markers, timeout, and cancel arms (`keyringprobe_darwin.go:134-168`), with stderr classified by coarse markers and never echoed (`keyringprobe_darwin.go:161-179`). Subtests for success, missing binary, missing item, locked, argv+bounded context, unresolvable path, and timeout (`security_test.go:122-265`) passed on macOS CI. Reliance caveat: the locked marker text is fixture-supplied — see `coincidental_reliance_items` and Human Verification 2. |
| 5 | No key material or decrypted plaintext reaches logs or stdout. | ✓ VERIFIED | Decrypt logs carry only request ids, lengths, and codes (`internal/interact/cipherdecrypt.go:149-195`); loader errors carry only the binary path/exit status, never captured stdout (`security.go:103-132`); probe logs only class/latency (`keyringprobe_darwin.go:122-132`). `TestCredentialDecryptLogHygiene` (`cipherdecrypt_test.go:409-458`) drives a full decrypt and asserts the key (base64url/base64/hex) and plaintext never appear in logs; it passes locally and on macOS CI. |

**Score:** 4/5 truths verified (1 present, behavior-unverified)

### Plan-Path Deviations (intent verified, literal paths stale)

The PLAN frontmatter names `internal/interact/desktop.go` and the factory pattern `NewDesktopKeyLoader`. That file was added in commit `6a62c96` and then removed by the platform split (absent at `5863cc3` and at the final macOS PR commit `6259266`); the same factory now lives in build-tagged files:

- `internal/interact/keyring_darwin.go:9-17` — `NewPlatformKeyLoader` / `NewPlatformKeyringProber` (Keychain)
- `internal/interact/keyring_linux.go:14-22` — same factory over `secret-tool`
- `internal/interact/keyring_windows.go:80-86` — same factory over Credential Manager

This is a later-phase refactor, not an execution failure: the intent ("Platform key loader/prober factory", "platform factory used by coding-plan machinery and cipher responder") is present and wired. The raw `verify.artifacts` / `verify.key-links` verbs report the stale path/pattern as missing/not found; that result is recorded here rather than suppressed, and the equivalent-path verification below is the adjudication.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/interact/security.go` | macOS Keychain KeyLoader and bounded security invocation | ✓ VERIFIED | 132 substantive lines; implements `KeyLoader`, builds the exact argv identity, 15 s bound, base64url 32-byte decode; wired through `keyring_darwin.go:9-11` and `NewKeychainProber`. |
| `internal/interact/keyringprobe.go` | Keychain-aware probe classification with locked/missing arms | ✓ VERIFIED | 25-line shared seam (`ErrKeyringNoEntry`, `KeyringProber`, probe codes). The planned Darwin classification arms were added in the same phase lineage at `internal/interact/keyringprobe_darwin.go` (179 lines: four sentinels, marker classifier, bounded exec). |
| `internal/interact/desktop.go` | Platform key loader/prober factory | ✓ VERIFIED (equivalent) | Planned path absent from current tree (superseded by the platform split); equivalent factory present and wired in `keyring_darwin.go`, `keyring_linux.go`, `keyring_windows.go`. See Plan-Path Deviations. |

**Artifacts:** 3/3 verified (one via equivalent current path)

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/main.go` | platform factory (`keyring_{darwin,linux,windows}.go`) | coding-plan machinery and cipher responder use the platform factory | ✓ WIRED (renamed) | `NewPlatformKeyLoader` at `main.go:935` (CredentialStore v2 loader) and `main.go:1019` (CredentialDecrypt/cipher responder); `NewPlatformKeyringProber` at `main.go:939` (proactive prober fed to `acpfront.WithAuth`). The planned `NewDesktopKeyLoader` name no longer exists after the platform split. |

**Wiring:** 1/1 connections verified

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| `SecurityKeyLoader.LoadKey` | 32-byte key | `/usr/bin/security find-generic-password … -w` stdout (production); injected exec in tests | Yes on production path; synthetic in tests | ✓ FLOWING (production wiring); real Keychain source is the human-verification boundary |
| `CredentialDecrypt.Handle` | `enc:v2:os` plaintext | Key from `KeyLoader` → `kid` check → AES-256-GCM open | Yes — exercised end to end by `TestCredentialDecryptDecrypt` (`cipherdecrypt_test.go:271-289`) | ✓ FLOWING |
| `NewKeychainProber` | probe verdict | `security` stdout/stderr classified into coded arms | Yes — exercised by `TestKeychainProber` (Darwin) | ✓ FLOWING (classification); real stderr markers are the fixture caveat |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Interact + cmd packages (race) | `go test -race -count=1 ./internal/interact ./cmd/zcode-acp` | `ok internal/interact 2.521s`, `ok cmd/zcode-acp 64.294s` | ✓ PASS |
| Authenticate tier (AUTH-01/both methods) | `go test -count=1 ./internal/acpfront -run 'TestAuthenticate'` | `ok internal/acpfront 1.383s` | ✓ PASS |
| Darwin arm64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` | exit 0 | ✓ PASS |
| Darwin amd64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` | exit 0 | ✓ PASS |
| Darwin arm64 test compilation | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c ./internal/interact -o /tmp/interact-darwin-arm64.test` | exit 0, binary produced | ✓ PASS (compile only on Linux) |
| Darwin amd64 test compilation | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go test -c ./internal/interact -o /tmp/interact-darwin-amd64.test` | exit 0, binary produced | ✓ PASS (compile only on Linux) |
| Darwin test type-check (all packages) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./...` | exit 0 | ✓ PASS |
| Hosted macOS arm64 CI on phase commit `6259266` | GitHub Actions job `139831685793` (run `45797463917`) | success; log shows `go test -race -count=1 ./...` and `ok internal/interact 2.257s` | ✓ PASS |
| Hosted macOS amd64 CI on phase commit `6259266` | GitHub Actions job `139831686153` (run `45797463917`) | success | ✓ PASS |

**CI scope note:** Phase files are byte-identical between CI-verified commit `6259266` and current HEAD except unrelated `cmd/zcode-acp/main.go` hunks (version comment and human-wait observer); `git diff --stat 6259266 HEAD -- <phase files>` shows only `main.go | 11 +, 2 -`. Darwin-tagged tests therefore ran and passed on real macOS runners at the phase commit. They still use an injected exec seam, never a real Keychain.

### Probe Execution

N/A — no phase-declared probes and no `scripts/*/tests/probe-*.sh` exist. This is a Go library/CLI phase, not a migration/tooling probe phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/interact/security_test.go` (darwin) | MAUTH-02, MAUTH-03 | 3 top-level tests + 10 subtests | 0 | No | Value (exact argv, exact decoded key, `errors.Is` sentinels, deadline presence) | PASS |
| `internal/interact/keyringprobe_test.go` (linux) | MAUTH-03, Linux regression | 7 subtests | 0 | No | Value/behavioral | PASS |
| `internal/interact/cipherdecrypt_test.go` | MAUTH-03 | Decrypt engine + log-hygiene tests | 0 | No | Value (exact plaintext) + absence assertions on logs | PASS |
| `internal/acpfront/auth_test.go` | MAUTH-01 | `TestAuthenticate` incl. api-key regression | 0 | No | Value (mode recorded, PAT count 0) | PASS |

**Disabled tests on requirements:** 0. **Circular patterns:** 0. **Insufficient assertions:** 0.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| MAUTH-01 | 14-01 | The existing api-key authentication path completes on macOS without requiring Keychain. | ✓ SATISFIED | `authenticateAPIKey` never touches Keychain seams (`auth.go:415-464`); regression test passes with coding-plan seams present; macOS CI green. |
| MAUTH-02 | 14-01 | OAuth coding-plan authentication decrypts `enc:v2:os` credentials through macOS Keychain using the existing service/account identity and bounded `/usr/bin/security` invocation. | ? NEEDS HUMAN | Identity formula, argv, 15 s bound, and decode path verified (`security.go`; Darwin tests on macOS CI). The live Keychain decrypt is not programmatically verified — Human Verification 1. |
| MAUTH-03 | 14-01 | Missing or locked Keychain items produce actionable coded errors, and key material is never written to logs or stdout. | ✓ SATISFIED | Distinct sentinels/classifier + Darwin tests (`keyringprobe_darwin.go`, `security_test.go`); log-hygiene test (`cipherdecrypt_test.go:409-458`); macOS CI green. |

**Coverage:** 2/3 satisfied, 1 needs human (live Keychain). No orphaned requirements: `REQUIREMENTS.md` maps exactly MAUTH-01..03 to Phase 14, and all three appear in the plan's `requirements` field.

### Decision Coverage

Skipped — no `CONTEXT.md` exists for Phase 14, so there are no recorded decisions to check.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| — | — | None | — | No TBD/FIXME/XXX/TODO/PLACEHOLDER markers in phase files; no placeholder returns, empty handlers, or console-log implementations. `keyringprobe.go` is a deliberate shared seam, not a stub. |

**Anti-patterns:** 0 found (0 blockers, 0 warnings)

### Prohibitions

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| No plaintext or unofficial credential fallback | ✓ NOT VIOLATED | Keychain/loader failure answers coded declines; no plaintext or alternate-store fallback was added (`security.go`, `cipherdecrypt.go:201-255`). |
| No key material in logs, stdout, argv, or errors | ✓ NOT VIOLATED | Argv carries only service plus a path hash; key stays in memory; logs carry lengths/codes; loader errors exclude captured stdout; log-hygiene test passes. (The `security -w` child's stdout is the read channel and is captured in-process, never bridged to the wrapper's stdout.) |
| No Linux Secret Service behavior changes | ✓ NOT VIOLATED | Linux sentinels/messages and classifier order match the pre-phase baseline (`keyringprobe_linux.go` vs `git show 6a62c96^:internal/interact/keyringprobe.go`); the only test edit was a shared `fixtureHomeEnv` const; `go test ./internal/interact` green on Linux. |
| No new dependencies | ✓ NOT VIOLATED | `git show 6a62c96 -- go.mod go.sum` is empty; the current `golang.org/x/sys` require is from the later Windows-support split, not Phase 14. |

### Human Verification Required

#### 1. Live macOS Keychain coding-plan authentication

**Test:** On the current Mac with ZCode Desktop logged in to the intended coding-plan account (quota available), run `zcode-acp omp --print --mode text <file>` or an Orca card so `authenticate zai-individual-coding-plan` runs end to end. Capture scrubbed bridge logs.
**Expected:** The Keychain item is found under service `ZCode Credential Encryption` / account `sha256(realpath(~/.zcode/v2/credentials.json))`; the `enc:v2:os` credential decrypts; authenticate reports read-back-proven success; bridge logs/stdout contain no key material or plaintext.
**Why human:** Real Keychain access is excluded from CI (zero-spend) and cannot run on Linux; current automation injects the exec seam. The SUMMARY's manual-run claim is not reproducible evidence for the verifier.

#### 2. Real locked/missing Keychain failure distinction

**Test:** On the same Mac, retry coding-plan authentication with (a) the login Keychain locked or otherwise unpromptable, and (b) the Keychain item missing.
**Expected:** (a) an actionable locked error (`unlock the login keychain and retry`); (b) an actionable missing error (`log in to the ZCode desktop and retry`); neither echoes raw `security` stderr or key material.
**Why human:** Unit tests classify synthetic stderr markers on macOS CI; the real `security` tool's locked-item stderr text is external-service behavior not exercised automatically.

### Gaps Summary

**No gaps found.** All observable truths are present and wired; four pass with code/test/CI evidence and one (real Keychain decrypt) is present, wired, and command-contract-tested but not exercised against a real Keychain. The planned `desktop.go` path and `NewDesktopKeyLoader` pattern are stale after the later platform split; the equivalent factory exists and is wired. Phase goal is achieved in code; two live-Keychain checks remain for a human on macOS.

---

_Verified: 2026-12-03T20:07:54Z_
_Verifier: Claude (gsd-verifier)_

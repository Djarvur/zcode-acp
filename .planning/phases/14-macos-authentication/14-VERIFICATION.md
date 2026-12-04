---
phase: 14-macos-authentication
verified: 2026-12-04T22:13:07Z
status: human_needed
score: 4/5 must-haves verified
covered_files:
  - .planning/phases/14-macos-authentication/14-01-PLAN.md
  - .planning/phases/14-macos-authentication/14-01-SUMMARY.md
  - cmd/zcode-acp/main.go
  - internal/acpfront/auth.go
  - internal/acpfront/auth_test.go
  - internal/interact/cipherdecrypt.go
  - internal/interact/cipherdecrypt_test.go
  - internal/interact/keyring_darwin.go
  - internal/interact/keyring_linux.go
  - internal/interact/keyring_windows.go
  - internal/interact/keyringprobe.go
  - internal/interact/keyringprobe_classify_internal_test.go
  - internal/interact/keyringprobe_darwin.go
  - internal/interact/keyringprobe_test.go
  - internal/interact/loader_errors.go
  - internal/interact/security.go
  - internal/interact/security_test.go
covered_digest: "v4:sha256:af1ce23f54afb4f3200caf4856edb1cdf11946553d36219d80ac642ff9166b07"
behavior_unverified: 1
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 4/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
behavior_unverified_items:
  - truth: "enc:v2:os credentials decrypt through the macOS login Keychain with the existing service/account identity."
    test: "On a Mac with the ZCode desktop logged in, run coding-plan authentication so the bridge reads the Keychain item and decrypts an enc:v2:os credential."
    expected: "The lookup under service 'ZCode Credential Encryption' and account sha256(realpath(credentials.json)) succeeds, the credential decrypts, and authentication records a read-back-proven success with no key/plaintext in logs."
    why_human: "No automated test invokes a real Keychain: CI is zero-spend and injects the exec seam, and Linux cannot run the Darwin path. The SUMMARY's manual-run claim is not an artifact the verifier can reproduce."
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
**Verified:** 2026-12-04T22:13:07Z (HEAD `a2194f3`)
**Status:** human_needed
**Re-verification:** Yes — after the Phase 12 gap closure changed covered `cmd/zcode-acp/main.go`

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | The api-key authentication path still completes without touching Keychain. | ✓ VERIFIED | `internal/acpfront/auth.go:415-468` (`authenticateAPIKey`) reads only `auth.Keys`, the snapshot builder, push/refresh and the read-back watcher; it never reads `AuthConfig.Probe`, `Creds`, or a `KeyLoader`. `f.auth.Probe` is referenced only in the coding-plan arm (`auth.go:358-362`). Construction is I/O-free and lazy (`cmd/zcode-acp/main.go:936-941`, `main.go:1020-1021`). `TestAuthenticate` and the `TestCodingPlanAuth/api-key_arm_stays_green_with_the_coding-plan_seams_present` regression arm pass on the current tree (see Behavioral Spot-Checks). |
| 2 | enc:v2:os credentials decrypt through the macOS login Keychain with the existing service/account identity. | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | The command identity and decode path are present and wired: `security find-generic-password -s "ZCode Credential Encryption" -a <sha256(realpath(credentials.json))> -w` (`internal/interact/security.go:79-100`), base64url-to-32-byte decode (`security.go:103-115`, `cipherdecrypt.go:344-357`), Darwin factory (`internal/interact/keyring_darwin.go:9-11`), and production wiring at `cmd/zcode-acp/main.go:937` (CredentialStore v2 loader) and `main.go:1021` (CredentialDecrypt/cipher responder). Darwin tests compile and the unchanged phase files passed macOS CI at `6259266` (run `45797463917`, both macOS jobs success). No automated test reads a real Keychain — see Human Verification 1. |
| 3 | Keychain lookup uses a bounded /usr/bin/security invocation. | ✓ VERIFIED | `DefaultSecurityBin = "/usr/bin/security"` (`security.go:27`) and `SecurityLookupTimeout = 15s` (`security.go:35`); `defaultSecurityExec` applies `context.WithTimeout` plus `exec.CommandContext` (`security.go:118-132`). The Darwin probe bounds its lookup context and the `argv and bounded context` subtest asserts the deadline (`security_test.go:197-228`); the probe timeout arm proves a hung lookup returns the coded timeout (`security_test.go:250-264`). CI at `6259266` ran these Darwin tests green. Review warning WR-03 (production exec seam not directly unit-tested) is recorded below as non-blocking. |
| 4 | Missing and locked Keychain items produce distinct actionable coded errors. | ✓ VERIFIED (coincidental-reliance) | Distinct sentinels `ErrKeychainBinaryMissing`, `ErrKeychainNoEntry`, `ErrKeychainLocked`, `ErrKeychainLookupTimeout` (`internal/interact/keyringprobe_darwin.go:21-32`); classifier maps missing binary, missing item, locked/ACL markers, timeout and cancellation (`keyringprobe_darwin.go:134-168`), classifying stderr by coarse markers and never echoing it (`keyringprobe_darwin.go:161-179`). Subtests for success, missing binary, missing item, locked, argv+bounded context, unresolvable path and timeout (`security_test.go:122-265`) compile and passed macOS CI. Reliance caveat: the locked marker text is fixture-supplied — see `coincidental_reliance_items` and Human Verification 2. |
| 5 | No key material or decrypted plaintext reaches logs or stdout. | ✓ VERIFIED | Decrypt logs carry only request ids, lengths and codes (`cipherdecrypt.go:149-196`); loader failures carry only the binary path/exit status and never the captured stdout (`security.go:117-132`); the probe logs only class and latency (`keyringprobe_darwin.go:122-132`). `TestCredentialDecryptLogHygiene` (`cipherdecrypt_test.go:409-449`) drives a full decrypt and asserts the key (base64url/base64/hex) and plaintext never appear in logs; it passes on the current tree. |

**Score:** 4/5 truths verified (1 present, behavior-unverified)

### Plan-Path Deviations (intent verified, literal paths stale)

The PLAN frontmatter names `internal/interact/desktop.go` and the factory pattern `NewDesktopKeyLoader`. That file was added in commit `6a62c96` and then removed by the platform split; the same factory now lives in build-tagged files:

- `internal/interact/keyring_darwin.go:9-17` — `NewPlatformKeyLoader` / `NewPlatformKeyringProber` (Keychain)
- `internal/interact/keyring_linux.go:14-22` — same factory over `secret-tool`
- `internal/interact/keyring_windows.go:80-93` — same factory over Credential Manager

This is a later-phase refactor, not an execution failure: the intent ("Platform key loader/prober factory", "platform factory used by coding-plan machinery and cipher responder") is present and wired. The raw `verify.artifacts` query reports 2/3 (`desktop.go` "File not found") and `verify.key-links` reports 0/1 (`Pattern "NewDesktopKeyLoader" not found`); that result is recorded here rather than suppressed, and the equivalent-path verification below is the adjudication. Phase-review finding IN-02 tracks the stale plan artifact names.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `internal/interact/security.go` | macOS Keychain KeyLoader and bounded security invocation | ✓ VERIFIED | 133 substantive lines; implements `KeyLoader`, builds the exact argv identity, 15 s bound, base64url 32-byte decode; wired through `keyring_darwin.go:9-11` and `NewKeychainProber`. |
| `internal/interact/keyringprobe.go` | Keychain-aware probe classification with locked/missing arms | ✓ VERIFIED | 25-line shared seam (`ErrKeyringNoEntry`, `KeyringProber`, probe codes). The planned Darwin classification arms were added in the same phase lineage at `internal/interact/keyringprobe_darwin.go` (180 lines: four sentinels, marker classifier, bounded exec). |
| `internal/interact/desktop.go` | Platform key loader/prober factory | ✓ VERIFIED (equivalent) | Planned path absent from current tree (superseded by the platform split); equivalent factory present and wired in `keyring_darwin.go`, `keyring_linux.go`, `keyring_windows.go`. See Plan-Path Deviations. |

**Artifacts:** 3/3 verified (one via equivalent current path)

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| `cmd/zcode-acp/main.go` | platform factory (`keyring_{darwin,linux,windows}.go`) | coding-plan machinery and cipher responder use the platform factory | ✓ WIRED (renamed) | `NewPlatformKeyLoader` at `main.go:937` (CredentialStore v2 loader) and `main.go:1021` (CredentialDecrypt/cipher responder); `NewPlatformKeyringProber` at `main.go:941` (proactive prober fed to `acpfront.WithAuth`). The planned `NewDesktopKeyLoader` name no longer exists after the platform split. The Phase 12 gap closure did not alter this wiring: `git diff 6259266 HEAD -- cmd/zcode-acp/main.go` hunks are limited to the version comment, `--app-server` help text, the human-wait observer option, and discovery-override plumbing. |

**Wiring:** 1/1 connections verified

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| `SecurityKeyLoader.LoadKey` | 32-byte key | `/usr/bin/security find-generic-password … -w` stdout (production); injected exec in tests | Yes on production path; synthetic in tests | ✓ FLOWING (production wiring); real Keychain source is the human-verification boundary |
| `CredentialDecrypt.Handle` | `enc:v2:os` plaintext | Key from `KeyLoader` → `kid` check → AES-256-GCM open | Yes — exercised end to end by `TestCredentialDecryptDecrypt` (`cipherdecrypt_test.go`), passing on the current tree | ✓ FLOWING |
| `NewKeychainProber` | probe verdict | `security` stdout/stderr classified into coded arms | Yes — exercised by `TestKeychainProber` (Darwin) with synthetic stderr | ✓ FLOWING (classification); real stderr markers are the fixture caveat |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Interact + cmd packages (race) | `go test -race -count=1 ./internal/interact ./cmd/zcode-acp` | `ok internal/interact 2.499s`, `ok cmd/zcode-acp 69.006s` | ✓ PASS |
| Authenticate tier | `go test -count=1 ./internal/acpfront -run 'TestAuthenticate'` | `ok internal/acpfront 1.389s` | ✓ PASS |
| Coding-plan auth incl. api-key regression arm | `go test -count=1 ./internal/acpfront -run 'TestCodingPlanAuth'` | `ok internal/acpfront 0.794s`; `api-key_arm_stays_green…` PASS | ✓ PASS |
| Full interact + acpfront packages | `go test -count=1 ./internal/interact ./internal/acpfront` | `ok internal/interact 1.407s`, `ok internal/acpfront 148.015s` | ✓ PASS |
| Linux keyring probe + decrypt/log hygiene | `go test -count=1 ./internal/interact -run 'TestKeyringProbe|TestCredentialDecrypt' -v` | all `TestKeyringProbe` arms and `TestCredentialDecryptLogHygiene` PASS | ✓ PASS |
| Darwin arm64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` | exit 0 | ✓ PASS |
| Darwin amd64 build | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` | exit 0 | ✓ PASS |
| Darwin test type-check (all packages) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./...` | exit 0 | ✓ PASS |
| Darwin arm64 test compilation | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go test -c ./internal/interact -o /tmp/interact-darwin-arm64.test` | exit 0, binary produced | ✓ PASS (compile only on Linux) |
| Hosted macOS CI on phase commit `6259266` | `gh run view 45797463917` | `conclusion: success`, headSha `6259266`; macOS arm64 and amd64 jobs success | ✓ PASS |

**CI scope note:** Phase files are byte-identical between CI-verified commit `6259266` and current HEAD `a2194f3` except `cmd/zcode-acp/main.go` (`git diff --stat 6259266 HEAD -- <phase files>` → only `main.go | 24 +, 11 -`). The full `main.go` diff contains no keyring-wiring hunks; the loader/prober call sites are unchanged in content. Darwin-tagged tests therefore still have real macOS runner coverage. They use an injected exec seam, never a real Keychain.

### Probe Execution

N/A — no phase-declared probes and no `scripts/*/tests/probe-*.sh` exist. This is a Go library/CLI phase, not a migration/tooling probe phase.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|-----------|--------|---------|----------|-----------------|---------|
| `internal/interact/security_test.go` (darwin) | MAUTH-02, MAUTH-03 | 3 top-level tests + 10 subtests | 0 | No | Value (exact argv, exact decoded key, `errors.Is` sentinels, deadline presence) | PASS |
| `internal/interact/keyringprobe_test.go` (linux) | MAUTH-03, Linux regression | 6 subtests | 0 | No | Value/behavioral | PASS |
| `internal/interact/keyringprobe_classify_internal_test.go` | MAUTH-03, Linux regression | 3 tests + 3 subtests | 0 | No | Value/behavioral | PASS |
| `internal/interact/cipherdecrypt_test.go` | MAUTH-03 | Decrypt engine + log-hygiene tests | 0 | No | Value (exact plaintext) + absence assertions on logs | PASS |
| `internal/acpfront/auth_test.go` | MAUTH-01 | `TestAuthenticate` + `TestCodingPlanAuth` incl. api-key regression | 0 | No | Value (mode recorded, PAT count 0) | PASS |

**Disabled tests on requirements:** 0. **Circular patterns:** 0. **Insufficient assertions:** 0. Review warning WR-03 notes the production `defaultSecurityExec` (15 s bound) has no direct unit test; the probe's bounded-context and hung-lookup arms cover the same pattern and the Darwin suite compiled and passed in macOS CI. This is recorded as a non-blocking warning, not a test-quality blocker.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|------------|-------------|--------|----------|
| MAUTH-01 | 14-01 | The existing api-key authentication path completes on macOS without requiring Keychain. | ✓ SATISFIED | `authenticateAPIKey` never touches Keychain seams (`auth.go:415-468`); the coding-plan probe is not consulted on that arm; `TestAuthenticate` and the api-key regression arm pass on the current tree. |
| MAUTH-02 | 14-01 | OAuth coding-plan authentication decrypts `enc:v2:os` credentials through macOS Keychain using the existing service/account identity and bounded `/usr/bin/security` invocation. | ? NEEDS HUMAN | Identity formula, argv, 15 s bound and decode path verified (`security.go`; Darwin tests compile, macOS CI green). The live Keychain decrypt is not programmatically verified — Human Verification 1. |
| MAUTH-03 | 14-01 | Missing or locked Keychain items produce actionable coded errors, and key material is never written to logs or stdout. | ✓ SATISFIED | Distinct sentinels/classifier + Darwin tests (`keyringprobe_darwin.go`, `security_test.go`); log-hygiene test passes (`cipherdecrypt_test.go:409-449`); macOS CI green. |

**Coverage:** 2/3 satisfied, 1 needs human (live Keychain). No orphaned requirements: `REQUIREMENTS.md` maps exactly MAUTH-01..03 to Phase 14, and all three appear in the plan's `requirements` field.

### Decision Coverage

Skipped — no `CONTEXT.md` exists for Phase 14, so there are no recorded decisions to check. The decision-coverage gate is not evaluated.

### Advisory (New Scope, Unevidenced)

None. No Step 7 blocker was found, so no new-scope finding needed downgrading to advisory. The open code-review warnings below are recorded separately; they are not Step 7 findings.

### Open Review Warnings (non-blocking)

`14-REVIEW-DISPOSITION.md` records seven open findings. None is backed by a failing test or a reproducible defect command, and the live Keychain boundary remains human:

| Finding | Severity | Note |
|---------|----------|------|
| WR-01 — account derivation uses `EvalSymlinks` while the source-confirmed desktop formula is `path.resolve` | warning | Docs conflict: `REFERENCE-ADAPTERS.md:24` says `resolve`, `ARCHITECTURE.md:525` says `realpath`. Normal `~/.zcode/v2/credentials.json` paths are unaffected; symlinked homes could mismatch. Human Verification 1 is the real-keychain adjudication. |
| WR-02 — Darwin prober duplicates the Linux prober instead of a shared generalization | warning | Architectural; both implementations are tested and behave as specified. |
| WR-03 — production Keychain exec seam (15 s bound) is never directly unit-tested; plan verify command is vacuous off Darwin | warning | Probe bound and hung-lookup arms cover the same pattern; Darwin tests compile and passed macOS CI. |
| WR-04 — 5 s probe bound may race the one-time macOS Keychain approval/unlock prompt | warning | Intentional never-hang bound; Human Verification 2 covers the real locked/unpromptable behavior. |
| IN-01 — `DefaultSecretToolBin` is dead; empty binary path reports "credentials path is empty" | info | No functional impact on the Darwin path. |
| IN-02 — phase artifacts name files never created/changed (`desktop.go`) | info | Recorded as the Plan-Path Deviations section. |
| IN-03 — probe treats any non-empty Keychain answer as usable, so a malformed key surfaces as "no desktop login" | info | The cipher path still declines the malformed key; UX wording only. |

**Anti-patterns:** 0 found (0 blockers, 0 warnings). No `TBD`/`FIXME`/`XXX`/`TODO`/`PLACEHOLDER` markers in phase files; no placeholder returns, empty handlers, or console-log implementations. `keyringprobe.go` is a deliberate shared seam, not a stub.

### Prohibitions

| Prohibition | Status | Evidence |
|-------------|--------|----------|
| No plaintext or unofficial credential fallback | ✓ NOT VIOLATED | Keychain/loader failure answers coded declines; no plaintext or alternate-store fallback was added. The legacy `enc:v1` loader (`cipherdecrypt.go:359-476`) is the pre-existing official scheme, not a new plaintext/unofficial path. |
| No key material in logs, stdout, argv, or errors | ✓ NOT VIOLATED | Argv carries only the service plus a path hash; the key stays in memory; logs carry lengths/codes; loader errors exclude captured stdout; `TestCredentialDecryptLogHygiene` passes. The `security -w` child's stdout is the read channel and is captured in-process, never bridged to the wrapper's stdout. |
| No Linux Secret Service behavior changes | ✓ NOT VIOLATED | `keyringprobe_linux.go` is the pre-phase `keyringprobe.go` moved under a `linux` build tag; the only diff is the shared sentinels/type relocated to `keyringprobe.go` and the build tag added. Messages and classifier order are unchanged; Linux probe tests pass on the current tree. |
| No new dependencies | ✓ NOT VIOLATED | `git diff 6259266 HEAD -- go.mod go.sum` is empty; the phase commit added no dependency. |

### Human Verification Required

#### 1. Live macOS Keychain coding-plan authentication

**Test:** On the current Mac with ZCode Desktop logged in to the intended coding-plan account (quota available), run `zcode-acp omp --print --mode text <file>` or an Orca card so `authenticate zai-individual-coding-plan` runs end to end. Capture scrubbed bridge logs.
**Expected:** The Keychain item is found under service `ZCode Credential Encryption` / account `sha256(realpath(~/.zcode/v2/credentials.json))`; the `enc:v2:os` credential decrypts; authenticate reports read-back-proven success; bridge logs/stdout contain no key material or plaintext.
**Why human:** Real Keychain access is excluded from CI (zero-spend) and cannot run on Linux; current automation injects the exec seam. The SUMMARY's manual-run claim is not reproducible evidence for the verifier. This is the same pending item recorded in `14-UAT.md` test 1.

#### 2. Real locked/missing Keychain failure distinction

**Test:** On the same Mac, retry coding-plan authentication with (a) the login Keychain locked or otherwise unpromptable, and (b) the Keychain item missing.
**Expected:** (a) an actionable locked error (`unlock the login keychain and retry`); (b) an actionable missing error (`log in to the ZCode desktop and retry`); neither echoes raw `security` stderr or key material.
**Why human:** Unit tests classify synthetic stderr markers on macOS CI; the real `security` tool's locked-item stderr text is external-service behavior not exercised automatically. This is the same pending item recorded in `14-UAT.md` test 2.

`14-UAT.md` already carries these two items with status `pending`; it was not modified by this re-verification.

### Gaps Summary

**No gaps found.** All observable truths are present and wired; four pass with code/test/CI evidence and one (real Keychain decrypt) is present, wired and command-contract-tested but not exercised against a real Keychain. The Phase 12 gap closure changed `cmd/zcode-acp/main.go` only in unrelated hunks (version comment, help text, human-wait observer, discovery override); the Phase 14 loader/prober wiring at `main.go:937`, `main.go:941` and `main.go:1021` is unchanged. The planned `desktop.go` path and `NewDesktopKeyLoader` pattern remain stale after the later platform split; the equivalent factory exists and is wired. Phase goal is achieved in code; two live-Keychain checks remain for a human on macOS.

---

_Verified: 2026-12-04T22:13:07Z_
_Verifier: Claude (gsd-verifier)_

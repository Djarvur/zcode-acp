---
phase: 14-macos-authentication
reviewed: 2026-12-03T20:11:23Z
depth: standard
files_reviewed: 10
files_reviewed_list:
  - internal/interact/security.go
  - internal/interact/security_test.go
  - internal/interact/keyringprobe.go
  - internal/interact/keyringprobe_test.go
  - internal/interact/keyringprobe_darwin.go
  - internal/interact/keyring_darwin.go
  - internal/interact/loader_errors.go
  - internal/interact/cipherdecrypt.go
  - internal/interact/cipherdecrypt_linux.go
  - cmd/zcode-acp/main.go
findings:
  critical: 0
  warning: 4
  info: 3
  total: 7
  necessity: 0
status: issues_found
---

# Phase 14: Code Review Report

**Reviewed:** 2026-12-03T20:11:23Z
**Depth:** standard
**Files Reviewed:** 10
**Status:** issues_found

## Summary

Scope note: `gsd_run check evaluation-scope --phase 14` returned `status: degraded`
(`source: phase-range`, `reason: no-task-commit-rows`, base `d4d8dea`); its file
union spans the whole macOS squash commit `6259266` (phases 11-16 plus later
fixes), so it cannot isolate this phase. I used the plan-declared files as the
authoritative scope, replaced the non-existent `desktop.go` with the platform
files that actually implement its factories, and added the three files the phase
commit really changed (`keyringprobe_darwin.go`, `keyring_darwin.go`,
`loader_errors.go`) plus the shared-helper files touched by that commit
(`cipherdecrypt.go`, `cipherdecrypt_linux.go`). `internal/interact/keyringprobe.go`
is listed because the plan declared it; the phase commit did not modify it.
Cross-module context read for call chains and type consistency:
`internal/interact/keyring_linux.go`, `keyring_windows.go`, `credstore.go`,
`responder.go`, `internal/acpfront/auth.go`, `internal/zcode/conn.go`,
`internal/interact/keyringprobe_classify_internal_test.go`, the CI workflows, and
`docs/research/reference-adapters.md`. No `<structural_findings>` block was
supplied.

Verification performed on this Linux host: `go build ./...` passes for linux/amd64,
darwin/arm64 and windows/amd64; `go vet ./...` passes; `GOOS=darwin go vet
./internal/interact ./cmd/zcode-acp` and `GOOS=windows go vet` compile the
cross-platform test files; `go test -race -count=1 ./internal/interact
./cmd/zcode-acp` passes; pinned golangci-lint 2.15.0 reports 0 issues for both
the Linux and the GOOS=darwin view of `internal/interact`; `go run
./cmd/scan-secrets` is clean. The Darwin tests themselves cannot execute on this
host (`security_test.go` is `//go:build darwin`); macOS CI (`macos-arm64` and
`macos-amd64` run `mise run ci`) does run them.

The normal path is sound: the Keychain lookup uses the desktop's service name
and the sha256 path account, decodes the 43-char base64url value to exactly 32
bytes, and the probe distinguishes missing/locked/timeout/binary-missing with
sentinel messages that match the README; stderr is classified by coarse markers
and never echoed; the api-key path constructs but never executes the loader, so
it stays Keychain-free; the Linux probe logic is behaviorally unchanged (only
`resolveRealPath` moved to the shared file). No finding met the BLOCKER bar: no
crash, secret leak, data loss, or broken normal path is provable. The four
warnings are a cross-platform identity inconsistency, un-generalized duplicated
probe logic, an untested production exec seam whose plan-level verification is a
false green off Darwin, and the interaction between the 5 s probe bound and the
documented one-time macOS Keychain approval dialog.

## Warnings

### WR-01: Keychain account derivation uses EvalSymlinks while the verified desktop formula is path.resolve

**File:** `internal/interact/security.go:84-97`, `internal/interact/cipherdecrypt.go:326-342`
**Classification:** WARNING
**Issue:** `SecurityKeyLoader.LookupCommand` hashes `resolveRealPath(l.credPath)`,
which is `filepath.Abs` **plus `filepath.EvalSymlinks`**. The repo's verified
reference says the desktop's keyring account is
`hex(sha256(path.resolve(credentials.json)))`
(`docs/research/reference-adapters.md:24`), and Node's `path.resolve` does not
resolve symlinks — the Windows loader deliberately follows that convention for
this exact reason (`internal/interact/keyring_windows.go:129-142`: "path.resolve
does not resolve symlinks, so neither do we", using `filepath.Abs` only). The
macOS loader now takes the opposite convention. When any component of the
credentials path is a symlink (`$HOME` on a linked volume, a symlinked
`~/.zcode`, a macOS temp/redirected path), the lookup hashes the link target
while the desktop hashed the literal resolved path, so the Keychain account
differs. The probe then reports `ErrKeychainNoEntry` ("log in to the ZCode
desktop") for a user who is logged in, and the cipher path cannot decrypt. The
normal non-symlinked `~/.zcode/v2/credentials.json` path is unaffected, which is
why the real-run evidence passes; `securityFixture` derives its expected account
with the same `EvalSymlinks` helper (`security_test.go:35-41`), so the test is
self-consistent and enforces the Unix convention rather than the documented
desktop one (on macOS `t.TempDir()` itself sits under the `/var` →
`/private/var` symlink, so the test would fail if the loader hashed the literal
path).
**Fix:** Decide the convention from the desktop source (or a fixed vector
captured from the real desktop) and make the three platforms agree. If
`path.resolve` is authoritative, hash `filepath.Abs(path)` in the Unix loaders
(preferred: share one helper with the Windows derivation) and keep the
missing-file check as a separate existence check; if realpath is authoritative,
fix the Windows target derivation. Replace the self-derived test expectation
with a fixed hex vector (including a symlinked path component) so drift between
the desktop and the wrapper is detectable.

### WR-02: The Darwin Keychain probe duplicates the Linux prober instead of the planned shared generalization

**File:** `internal/interact/keyringprobe_darwin.go:34-71`, `internal/interact/keyringprobe_darwin.go:99-179`
**Classification:** WARNING
**Issue:** Plan Task 2 required generalizing the prober over `keyLookupCommander`
and per-platform sentinel sets and named `internal/interact/keyringprobe.go` as
the file to change. The phase commit did not touch `keyringprobe.go`; instead
`keyringprobe_darwin.go` is a near-verbatim copy of `keyringprobe_linux.go`:
`KeyringProbeTimeout`, `KeyringProbeExec`, `KeyringProbeOption` and all three
`WithKeyringProbe*` functions (~40 lines), `defaultKeyringProbeExec` (~15 lines),
and the `probe`/`classify` switch (~45 lines). The copies have already diverged
in structure: the Darwin loader is a `keyLookupCommander` interface while Linux
keeps a concrete `*SecretToolKeyLoader`; Darwin factors marker matching into
`containsAny` while Linux inlines `bytes.Contains`; the marker tables and class
constants live in different files. This is security-relevant classification
logic duplicated across build-tagged files, so a future fix to one arm (for
example the locked/timeout ordering in WR-04) will silently miss the other.
**Fix:** Extract one shared `keyringProber`/`classify` into `keyringprobe.go`
over a `keyLookupCommander` loader plus a small per-platform descriptor
(sentinel constructors, coarse markers, class names) that Darwin, Linux and
Windows fill in; keep the Linux sentinel texts byte-compatible. If duplication
is retained deliberately, add a test that runs the same table over both platform
files (where build tags allow) or at least a comment naming the twin.

### WR-03: The production Keychain exec seam (15 s bound) is never tested, and the plan's verify command is vacuous off Darwin

**File:** `internal/interact/security.go:117-131`, `internal/interact/security_test.go:70-118`
**Classification:** WARNING
**Issue:** `SecurityKeyLoader.LoadKey`'s production path is `defaultSecurityExec`,
which is the only place `SecurityLookupTimeout` (15 s), stdout-only capture, and
context wrapping exist. Every test constructs the loader through
`NewSecurityKeyLoaderWithExec` and supplies a fake `KeyLookupExec`, so
`defaultSecurityExec` is never entered: deleting `context.WithTimeout` or
replacing `cmd.Output()` with an inherited stdout/stderr would keep
`TestSecurityKeyLoader` green. The plan's automated verify
(`go test ./internal/interact -run 'TestSecurityKeyLoader'`) is also
host-dependent: `security_test.go` is `//go:build darwin`, so on this Linux host
the same command prints `[no tests to run]` and exits 0 (reproduced); the
phase summary cites that command as unit evidence, and the Linux CI job would
never notice a Darwin-only regression. macOS CI does cover the tests, so the gap
is verification accuracy rather than zero coverage.
**Fix:** Add a test that exercises the production seam with a bounded parent
context, e.g. `defaultSecurityExec(shortCtx, []string{"/bin/sh", "-c", "sleep 5"}, nil)`
and assert it returns promptly and that no stderr text is embedded in the
error; add a wrong-length (valid base64url, not 32 bytes) `LoadKey` case. Make
the plan/summary verification command explicit about its host (or add an
`xcodebuild`-free `GOOS=darwin go vet ./internal/interact` line that type-checks
the Darwin tests on Linux).

### WR-04: The 5 s probe bound races the documented one-time macOS Keychain approval/unlock prompt

**File:** `internal/interact/keyringprobe_darwin.go:34-35`, `internal/interact/keyringprobe_darwin.go:83`, `internal/interact/keyringprobe_darwin.go:146-167`
**Classification:** WARNING
**Issue:** README documents that "the first successful read may require a one-time
macOS 'allow access' dialog; approve it while the login Keychain is unlocked"
(`README.md:183-185`). The first `security find-generic-password -w` invocation
is the proactive probe (it runs before `Creds.LoginToken` in
`internal/acpfront/auth.go:357-375`), and it is bounded by
`KeyringProbeTimeout = 5s`, while the loader path allows 15 s
(`SecurityLookupTimeout`). An item written by the desktop carries an ACL for the
desktop app, so the `security` CLI's read raises an interactive SecurityAgent
prompt (or, on a locked keychain, an unlock prompt) and blocks; the probe kills
it at 5 s and classifies `ErrKeychainLookupTimeout` ("did not answer within its
bound"), not the documented locked/approval outcome. The distinct
`ErrKeychainLocked` arm is only reachable when `security` fails fast with one of
the four marker strings (for example the headless "User interaction is not
allowed" case); the interactive locked/ACL-prompted case collapses into the
timeout sentinel, so the user has a hard 5 s window to approve a dialog that
often appears only after the wrapper has already given up, and first-run
coding-plan authentication becomes a retry race. The phase truth "missing and
locked Keychain items produce distinct actionable coded errors" therefore holds
only for the non-interactive denial.
**Fix:** Let the first (ACL-proving) Keychain read use the loader's 15 s bound —
for example, on an `ErrKeychainLookupTimeout` classify the probe can fall back
to `SecurityKeyLoader.LoadKey` under `SecurityLookupTimeout`, then map its
success to `probeClassOK` — or raise `KeyringProbeTimeout` for the interactive
prompt case (detected by a TTY/GUI session) while keeping the short bound
headless. At minimum, make the timeout sentinel name the approval dialog and
update the README to say the first probe may time out and must be retried.

## Info

### IN-01: `DefaultSecretToolBin` is dead, and an empty binary path reports "credentials path is empty"

**File:** `internal/interact/security.go:30`, `internal/interact/security.go:79-82`
**Classification:** INFO
**Issue:** `DefaultSecretToolBin = "secret-tool"` is never referenced anywhere in
the repo (grep over Go sources only finds its definition) and duplicates the
unexported `secretToolBin` in `internal/interact/keyring_linux.go:8`; the whole
`security.go` file is also compiled into Linux/Windows binaries where no
platform factory can reach `SecurityKeyLoader`. Separately, the `LookupCommand`
guard folds an empty `bin` into `errEmptyCredentialsPath`, whose message names
only the credentials path, so a misconstructed loader reports the wrong cause.
**Fix:** Delete `DefaultSecretToolBin` (or move it next to the Linux loader and
use it), and split the guard into a distinct empty-binary error (or pass
`DefaultSecurityBin` implicitly from the Darwin constructor).

### IN-02: Phase artifacts name files that were never created/changed, so the phase scope cannot be resolved

**File:** `.planning/phases/14-macos-authentication/14-01-PLAN.md:7-13`, `.planning/phases/14-macos-authentication/14-01-SUMMARY.md:26-34`
**Classification:** INFO
**Issue:** The plan's `files_modified` and `must_haves.artifacts` name
`internal/interact/desktop.go` and a `NewDesktopKeyLoader` link, and the summary
claims `desktop.go` was created. That file does not exist on disk and has never
appeared in git history (`git log --all -- internal/interact/desktop.go` is
empty); the factories live in `keyring_darwin.go` / `keyring_linux.go` /
`keyring_windows.go` as `NewPlatformKeyLoader`/`NewPlatformKeyringProber`.
`keyringprobe.go` and `cmd/zcode-acp/main.go` are listed as modified, but commit
`6259266` changed neither for this feature (`main.go`'s platform wiring came with
`5863cc3`), while the files actually changed (`keyringprobe_darwin.go`,
`keyring_darwin.go`, `loader_errors.go`, `cipherdecrypt.go`,
`cipherdecrypt_linux.go`) are absent from the plan. The summary also records
`commits: 0` / `plan_head_before|after: pending` despite the code being
committed. This is what makes `check evaluation-scope` degrade for this phase.
**Fix:** Correct the plan/summary file lists and artifact names and record the
real commit (`6259266`) so the verifier and later reviews can resolve scope;
describe `keyring_darwin.go`/`keyringprobe_darwin.go` as the platform-factory and
probe home.

### IN-03: Probe treats any non-empty Keychain answer as usable, so a malformed key surfaces as "no desktop login"

**File:** `internal/interact/keyringprobe_darwin.go:151-167`
**Classification:** INFO
**Issue:** The success arm is `execErr == nil && len(bytes.TrimSpace(stdout)) > 0`.
A Keychain item that exists but holds a rotated/corrupt value (not 43-char
base64url or not 32 bytes) passes the probe; `codingPlanLogin` then reads the
store, every `enc:v2:os` entry fails the loader/decode and is skipped, and the
user receives `authenticate: no desktop login (log in via the ZCode desktop
first)` (`internal/acpfront/auth.go:366-375`) even though the login exists and
the real fault is a malformed Keychain key. The same shape exists in the Linux
probe, so this is inherited rather than newly introduced, but the Darwin copy
repeats it.
**Fix:** Decode the probe answer with the existing `decodeLoaderKey` contract
(the bytes are already captured) and add a fifth coded arm such as
`ErrKeychainKeyInvalid` when the shape is wrong, so the actionable error names
the malformed item instead of the missing login.

---

_Reviewed: 2026-12-03T20:11:23Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

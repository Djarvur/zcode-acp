---
phase: 13-desktop-launch-runtime-environment
reviewed: 2026-12-03T19:55:59Z
depth: standard
files_reviewed: 7
files_reviewed_list:
  - internal/supervisor/provider_platform.go
  - internal/supervisor/provider_platform_test.go
  - internal/supervisor/path.go
  - internal/supervisor/path_internal_test.go
  - internal/supervisor/discover.go
  - internal/supervisor/discover_mac_test.go
  - cmd/zcode-acp/main.go
findings:
  critical: 0
  warning: 7
  info: 4
  total: 11
  necessity: 0
status: issues_found
---

# Phase 13: Code Review Report

**Reviewed:** 2026-12-03T19:55:59Z
**Depth:** standard
**Files Reviewed:** 7
**Status:** issues_found

## Summary

Scope note: `gsd_run check evaluation-scope --phase 13` returned `status: degraded`
(`source: phase-range`, `reason: no-task-commit-rows`, base `d4d8dea`). Phase 13
landed inside the single macOS squash commit `6259266` together with phases
11-16, so the resolver's file union cannot isolate this phase's changes. I used
the seven plan-declared files above as the authoritative scope and read
cross-module context for call chains and type consistency:
`internal/supervisor/spawn.go`, `discovery_darwin.go`, `discover_linux.go`,
`bundle.go`, `mount.go`, `process_unix.go`, `env_unix.go`, `env_windows.go`,
and `cmd/zcode-acp/macapp_test.go`. The phase metadata is also inconsistent:
`13-01-SUMMARY.md` records `commits: 0` with `plan_head_before/after: pending`
even though the code is committed in `6259266`; the untracked
`13-VERIFICATION.md` (written by the verifier during this review) was treated as
context only, not as source.

Verification performed on this host: `go test ./internal/supervisor
./cmd/zcode-acp -count=1` passes; `go test -race -count=5 -run
'TestLoginShellRunnerDescendantStdout|TestLoginShellDescendantHelper'
./internal/supervisor` passes; `go build ./...` passes for linux/amd64 and for
darwin/arm64 and darwin/amd64; Darwin test binaries for the supervisor and the
command package compile; pinned golangci-lint 2.15.0 reports 0 issues on the
reviewed packages; and the `exec.ErrWaitDelay` output claim in WR-01 was
reproduced with a standalone `os/exec` program (a 150 ms WaitDelay against
`printf PATH; sleep 5 &` returns `ErrWaitDelay` while the captured buffer still
holds the complete PATH line).

The phase's happy path is sound: a discovered `.app` carries the validated
bundle layout, the bundled/runtime builtin is filled, the provider platform is
selectable through `Probers.RuntimeProviderPlatform`, the exact app version is
preferred over a newer cache entry, and `EnrichParentPATH` is wired before
`ChildEnv` so only PATH crosses the allowlist. No finding met the BLOCKER bar
(no crash, data loss, privilege-boundary crossing, or broken normal spawn). The
seven warnings are robustness defects in the login-shell probe (valid output
discarded, unstructured PATH extraction, weak SHELL validation) and
verification-accuracy gaps (the phase's spawn-contract test does not exercise
the shipping launcher, the Darwin host-platform mapping is untested, the Linux
mapping is unwired, and the descendant fixture test can pass for the wrong
reason). The four Info items are logging/naming/duplication cleanup.

## Warnings

### WR-01: Login-shell probe discards a valid PATH when exec's WaitDelay expires

**File:** `internal/supervisor/path.go:208-217`
**Classification:** WARNING
**Issue:** `runLoginShell` returns `(nil, err)` for every non-nil `cmd.Wait`
result. When the direct shell exits cleanly after printing PATH but a descendant
still holds the inherited stdout pipe, `Wait` returns `exec.ErrWaitDelay`; the
captured `out` already contains the complete PATH line (reproduced against the
stdlib: `err=exec.ErrWaitDelay` with the full captured output). The probe then
discards it, `enrichParentPATH` falls back to the launchd-minimal caller PATH
(`path.go:64-69`), and MDISC-05's enrichment silently no-ops for the GUI-launch
scenario it exists for. Login files are the likely source of such descendants:
`.zprofile`/`.zlogin`/`/etc/zprofile` are not redirected, unlike the explicitly
sourced `.zshrc`/`.bashrc`, so a background job that inherits stdout keeps the
pipe open. The failure is logged only at Debug level, making it invisible in a
normal GUI launch. `TestLoginShellRunnerDescendantStdout` currently asserts
`result.err != nil` for this exact condition, encoding the discard as intended
behavior.
**Fix:** Treat `ErrWaitDelay` as a successful probe when the context is still
live and output was captured, after terminating the tree; keep the error for a
real context deadline or start failure, and log the fallback at Info/Warn:

```go
waitErr := cmd.Wait()
if waitErr != nil {
    captured := out.String()
    if errors.Is(waitErr, exec.ErrWaitDelay) && ctx.Err() == nil &&
        strings.TrimSpace(captured) != "" {
        if termErr := tree.terminate(); termErr != nil {
            slog.Debug("supervisor: login-shell descendant cleanup", "err", termErr)
        }

        return []byte(captured), nil // the shell exited; a descendant held the pipe
    }
    // existing deadline/error handling
}
```

Update `TestLoginShellRunnerDescendantStdout` to distinguish success with
captured output from a deadline failure.

### WR-02: `safeLoginShell` validates only the basename, so any executable named zsh/bash/sh is run

**File:** `internal/supervisor/path.go:84-93`
**Classification:** WARNING
**Issue:** The comment says SHELL is "restricted to the shells the probe
supports", but the switch is on `filepath.Base(shell)` only. `SHELL=/tmp/evil/zsh`,
`SHELL=./sh`, or any executable named `sh`, `bash`, or `zsh` anywhere on disk is
executed with `-lc <script>`. The fallback test covers only `/tmp/evil` (basename
`evil`), so it gives false assurance that a path-shaped SHell value is rejected;
the Darwin end-to-end test itself relies on the gap by pointing SHELL at a
temporary shim named `sh` (`cmd/zcode-acp/macapp_test.go:120-127`). If the
wrapper's environment is ever supplied by anything less trusted than the user's
own shell, this is an arbitrary-execution primitive; even with a trusted
environment the security claim in the comment is inaccurate.
**Fix:** Validate the resolved path against the standard shell locations (or
read the user's login shell from the OS) and provide an explicit test seam
instead of accepting arbitrary `$SHELL` values:

```go
func safeLoginShell(shell string) string {
    if !filepath.IsAbs(shell) {
        return macLoginShellFallback
    }

    switch shell {
    case "/bin/zsh", "/bin/bash", "/bin/sh":
        return shell
    default:
        return macLoginShellFallback
    }
}
```

If accepting an arbitrary `$SHELL` path is deliberate (test shims, dotfile
managers), document it as trusted input and remove the "restricts" wording.

### WR-03: PATH extraction trusts the last non-empty line and ignores cap truncation

**File:** `internal/supervisor/path.go:71-81`, `internal/supervisor/path.go:99-112`, `internal/supervisor/path.go:139-155`
**Classification:** WARNING
**Issue:** The probe prints `$PATH` as the final line and the parser takes
`lastNonEmptyLine(out)`. The extraction is fragile in two directions. First,
`cappedWriter` silently drops bytes beyond the 64 KiB cap, so if login-file noise
exceeds the cap the real PATH line is lost and the last (possibly partial) noise
line is used as PATH. Second, login files are not redirected, so a background job
that writes to the inherited stdout after the shell's `printf` can become the
last non-empty line. In either case `enrichParentPATH` builds
`unionPATH(noiseLine, callerPath)` and installs an invalid entry at the front of
the child PATH instead of falling back. `TestLastNonEmptyLine` only covers
benign noise before the PATH line.
**Fix:** Print a unique sentinel and parse only that line, and treat a capped
probe as a failure:

```go
script := rc + `printf 'ZCODE_ACP_LOGIN_PATH=%s\n' "$PATH"`

// in enrichParentPATH
line, ok := lastLineWithPrefix(string(out), "ZCODE_ACP_LOGIN_PATH=")
if !ok || out.truncated {
    return env
}
```

Have `cappedWriter` expose a `truncated` flag (or make it return an error on
overflow) so a capped probe cannot feed a partial line into PATH.

### WR-04: `TestMacAppSpawnContract` locks the fallback argv, not the shipping launcher

**File:** `internal/supervisor/discover_mac_test.go:331-348`
**Classification:** WARNING
**Issue:** The test's stated purpose (plan Task 2 and the phase verification's
truth 1 evidence) is to prove the macOS spawn contract, but it calls
`supervisor.SpawnArgv(install)`. Production (`cmd/zcode-acp/main.go:1422`) calls
`supervisor.SpawnArgvForInstall(inst, parentEnv)`, which for a `mac-app` layout
returns `[<node>, <entrypoint>, app-server, --stdio]` whenever `node` is on the
enriched PATH (`internal/supervisor/spawn.go:164-176`). On a normal macOS host
with Homebrew/mise node present the shipped argv is therefore *not* the Electron
argv this test asserts; the test stays green while the plan truth "A discovered
.app launches Contents/MacOS/<exe>" no longer describes the default path. The
test also never exercises the `EnrichParentPATH` -> `ChildEnv` chain that the
phase wires. Production is covered elsewhere (`TestSpawnArgvForInstallMacApp`
and the `TestOmpTextMacAppEndToEnd` Node/Electron subtests), so this is a
verification-accuracy defect rather than a launch break, but the phase review
evidence is misleading as written.
**Fix:** Exercise the production selector in this test and keep the fallback
explicit:

```go
got := supervisor.SpawnArgvForInstall(install, []string{"PATH=" + t.TempDir()})
// assert got == SpawnArgv(install) (the no-Node fallback)
```

Add a sibling case with a fake `node` on PATH asserting the Node argv, or rename
the test to `TestMacAppSpawnArgvFallback` and correct its comment/plan mapping.

### WR-05: The Darwin host provider-platform mapping is never exercised by a test

**File:** `internal/supervisor/discover_mac_test.go:300-329`, `internal/supervisor/discovery_darwin.go:129-154`
**Classification:** WARNING
**Issue:** MDISC-04's central claim is that discovery selects
`darwin-aarch64`/`darwin-x86_64`, never `linux-x86_64`. The only provider-cache
test sets `Probers.RuntimeProviderPlatform: "darwin-aarch64"` explicitly
(`discover_mac_test.go:309`), which takes the override branch in
`probeBuiltinRuntime` (`discover.go:436-439`); the
`builtinProviderRelForPlatform()`/`hostProviderPlatform()` chain is called but
its value is discarded, and the assertion `strings.Contains(row.Query,
"darwin-aarch64")` is satisfied by the injected string. `TestMacAppDiscovery`
uses the host path only for a fresh-home miss and never asserts the platform
substring. There is no Darwin analog of `TestWindowsDefaultProbers`
(`discovery_windows_test.go:38-48`). A regression changing `hostProviderPlatform`
to `linux-x86_64`, or failing to wire the field, would keep every Darwin test
green.
**Fix:** Add a Darwin test that constructs `Probers{Home: ..., MacApps: ...}`
*without* `RuntimeProviderPlatform`, plants the cache under
`ProviderPlatformDir("darwin", runtime.GOARCH)`, and asserts `install.BuiltinFile`;
add a `TestDarwinDefaultProbers` asserting
`Probers.RuntimeProviderPlatform == ProviderPlatformDir("darwin", runtime.GOARCH)`,
mirroring the Windows wiring test. Keep the injected-override test for the seam.

### WR-06: `ProviderPlatformDir`'s Linux arm64 mapping is unwired and contradicts the Linux probe

**File:** `internal/supervisor/provider_platform.go:23-29`, `internal/supervisor/discover_linux.go:23`, `internal/supervisor/discover_linux.go:674-677`
**Classification:** WARNING
**Issue:** `ProviderPlatformDir("linux", "arm64")` returns `linux-aarch64`, but
the only production consumer on Linux, `builtinProviderRelForPlatform` in
`discover_linux.go`, ignores the helper and returns the fixed
`.zcode/v2/runtime/provider/linux-x86_64`. The only production caller of
`ProviderPlatformDir` is `hostProviderPlatform` in the Darwin-only file
(`discovery_darwin.go:130-132`), so both Linux arms are unreachable from a Linux
build and the repo now carries two contradictory answers: the new helper says an
arm64 host uses a `linux-aarch64` cache, while the probe that actually runs
reads `linux-x86_64`. The doc comment at `provider_platform.go:10-13` repeats
"Linux uses linux-x86_64" immediately above the `linux-aarch64` case. On an
arm64 Linux host this is a cache miss (discovery falls back to the bundled
table, so the active-cache revision is not used); on x86_64 it is dead code
waiting to mislead the next wiring change.
**Fix:** Either route the Linux hook through the helper —
`ProviderPlatformDir(goosLinux, runtime.GOARCH)` with an honest miss for
unsupported pairs — and test it, or delete the two Linux arms and make the
helper/comment Darwin-only. Do not leave both mappings in place. Confirm the
actual ZCode Linux-arm64 directory name before wiring; the recorded evidence only
observes `linux-x86_64`.

### WR-07: `TestLoginShellRunnerDescendantStdout` can pass on a context timeout instead of the WaitDelay path

**File:** `internal/supervisor/path_internal_test.go:34-37`, `internal/supervisor/path_internal_test.go:132-152`
**Classification:** WARNING
**Issue:** The test's purpose is to prove that the production probe cannot hang
on exec's stdout copier after the direct shell exits. It only asserts
`result.err != nil`. Two different failures satisfy that: (a) the intended
`exec.ErrWaitDelay` at the 100 ms WaitDelay, or (b) the test's own
`testLoginShellContextTimeout = 500 * time.Millisecond` firing (which cancels the
group and makes `Wait` return a signal error). If `cmd.WaitDelay` were removed
from the production runner, case (b) would still return an error within the 2 s
watchdog, so the regression the test exists to catch would pass. The 500 ms
deadline is also only ~4x the observed 0.11 s fixture startup and covers two
re-executed test binaries under `-race`, which leaves little headroom on a loaded
macOS runner.
**Fix:** Raise the context deadline well above the WaitDelay (e.g. 5 s) so it
cannot preempt the fixture, and assert the error identity and time bound:

```go
case result := <-resultCh:
    if !errors.Is(result.err, exec.ErrWaitDelay) {
        t.Fatalf("probe error = %v, want exec.ErrWaitDelay", result.err)
    }
    if elapsed := time.Since(start); elapsed > testLoginShellWatchdog {
        t.Fatalf("probe returned after %v", elapsed)
    }
```

## Info

### IN-01: "Node not found on PATH" warning also fires when the Node launcher was explicitly disabled

**File:** `cmd/zcode-acp/main.go:1427-1430`
**Classification:** INFO
**Issue:** The condition is `inst.Layout == "mac-app" && spawnArgv[0] ==
inst.Binary`. When the user sets `ZCODE_ACP_DISABLE_NODE_LAUNCHER=1`,
`SpawnArgvForInstall` deliberately returns the Electron argv, so `spawnArgv[0]`
equals `inst.Binary` and the wrapper logs "Node not found on PATH" even though
Node may be present and the user asked for the fallback. The message is
misleading in exactly the diagnostic case where the user wants to know why the
Electron binary is running.
**Fix:** Check `envSliceValue(parentEnv, "ZCODE_ACP_DISABLE_NODE_LAUNCHER") != "1"`
before emitting the warning (and log a different Info message when the launcher
is disabled), or have `SpawnArgvForInstall` return the selection reason for
logging.

### IN-02: `startSupervised` comment still describes the pre-Phase-13 spawn inputs

**File:** `cmd/zcode-acp/main.go:1404-1409`
**Classification:** INFO
**Issue:** The doc comment says the spawn seam hands `SpawnChild` "the Phase-3
canonical argv (SpawnArgv) and allowlisted env (ChildEnv — the proxy vars
scrubbed by construction)". The code now passes `spawnArgv` from
`SpawnArgvForInstall` and `childEnv` built from the enriched `parentEnv`. The
comment omits both the login-shell enrichment and the Node launcher choice, so
the next reader will not know that production differs from the canonical argv.
**Fix:** Update the comment to name `EnrichParentPATH`, `ChildEnv`, and
`SpawnArgvForInstall`, and state that the Electron argv is only the fallback on
`mac-app` layouts.

### IN-03: `main.go` duplicates the `"mac-app"` layout literal

**File:** `cmd/zcode-acp/main.go:1427`
**Classification:** INFO
**Issue:** The warning condition compares `inst.Layout == "mac-app"`, but the
layout constant is the unexported `layoutMacApp` in
`internal/supervisor/bundle.go:36`. A rename or typo in the constant silently
disables the warning (and any future code copied from this condition), with no
compile error.
**Fix:** Export a predicate (for example `supervisor.IsMacApp(inst)`) or an
exported layout constant and use it here; do not duplicate the string across
packages.

### IN-04: `cappedWriter` duplicates the package's existing `cappedBuffer`

**File:** `internal/supervisor/path.go:139-158`, `internal/supervisor/mount.go:965-1003`
**Classification:** INFO
**Issue:** `cappedBuffer` already implements the same contract ("write always
claims the whole chunk; bytes beyond the limit are dropped") with a mutex and a
zero-value default limit. `cappedWriter` is a second, subtly different
implementation (no default, no mutex, no truncation signal). Two bounded sinks
in one package will drift; WR-03's truncation fix will touch only one of them.
**Fix:** Reuse `cappedBuffer` for the probe stdout (its mutex is harmless for a
single copier) or extract one shared capped sink and add the `truncated` signal
there so both callers share the behavior.

---

_Reviewed: 2026-12-03T19:55:59Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

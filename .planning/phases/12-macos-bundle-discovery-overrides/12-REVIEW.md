---
phase: 12-macos-bundle-discovery-overrides
reviewed: 2026-12-04T22:02:46Z
depth: standard
files_reviewed: 13
files_reviewed_list:
  - internal/supervisor/bundle.go
  - internal/supervisor/bundle_test.go
  - internal/supervisor/bundle_unix_test.go
  - internal/supervisor/bundle_internal_test.go
  - internal/supervisor/discover.go
  - internal/supervisor/discovery_darwin.go
  - internal/supervisor/discovery_mac_model.go
  - internal/supervisor/discover_test.go
  - internal/supervisor/discover_mac_test.go
  - internal/supervisor/discovery_windows_test.go
  - internal/supervisor/e2e_test.go
  - cmd/zcode-acp/main.go
  - test/realdesktop/apicycle_test.go
findings:
  critical: 0
  warning: 2
  info: 3
  total: 5
  necessity: 0
status: issues_found
---

# Phase 12: Code Review Report (12-02 gap-closure re-review)

**Reviewed:** 2026-12-04T22:02:46Z
**Depth:** standard
**Files Reviewed:** 13
**Status:** issues_found

## Summary

Incremental adversarial re-review of the 12-02 gap-closure commits `e3a90ee`, `76a3688`,
`d0f8a20`, `392b69c`, `fd2318f` against the 13 files the workflow named. I re-read every changed
production and test file, re-ran the gates, and reproduced the two remaining defects below without
modifying the source tree (in-package replay tests applied with `go test -overlay`).

The two original blocking gaps are confirmed closed:

1. **Terminal override.** `Probers.Override` is now `func() (Install, string, bool)`; a
   configured-but-invalid `.app` override produces `rejected override: <reason>` and `Discover`
   returns `ErrNoInstall` after the override row only — no other install is substituted
   (`discover.go:101-109`, `:191-199`, `:365-387`, `:434-473`; production wiring
   `cmd/zcode-acp/main.go:1382-1387`; tests `discover_test.go:1474-1515`,
   `discover_mac_test.go:267-299`, `bundle_unix_test.go:155-184`).
2. **Linux-gate coverage.** `bundle_test.go` is untagged and `bundle_unix_test.go` is
   `//go:build !windows`; both execute in the Linux required gate (`go test ./internal/supervisor`),
   and the Windows/Darwin test binaries compile (`GOOS=windows go test -c`, `GOOS=darwin GOARCH=arm64
   go test -c`).

Gates re-run on this host: `go build ./...`; `go test -count=1 ./...` (all packages pass, including
`TestRejectedMacOverrideIsTerminal`, `TestReadBundleInfoRejectsFIFO`, `TestMacAppNewestSelection`,
`TestMacStageRowOrder`); `GOOS=darwin GOARCH=arm64 go vet ./internal/supervisor`; `GOOS=windows
GOARCH=amd64 go vet ./internal/supervisor`; `golangci-lint run ./internal/supervisor/...
./cmd/zcode-acp/...` (0 issues); `gofmt -l` clean; `go run ./cmd/check-docs`. The native
`go vet -tags realdesktop ./test/realdesktop` gate passes.

Remaining defects: the normalized inside-bundle `WR-02` fix does not cover symlinked paths into a
bundle (an unvalidated explicit install is still returned, `ok=true`), and the FIFO hardening was
applied to `Info.plist` only — a FIFO `zcode-builtin.json` still hangs `Discover` indefinitely in
`describeRevision` (`WR-06`). No BLOCKER was found: a valid bundle resolves to the documented
`Install`, a rejected override is terminal end-to-end, and the plist read is regular-file-guarded and
size-capped. The volatile-mount override fall-through is deliberately retained per
`12-02-PLAN.md:215` ("keep the volatile-mount rejection row unchanged") and is not reported as a
defect.

Necessity review (`$HOME/.zcode/gsd-core/references/necessity-review.md`) produced zero findings —
the new guard functions sit on an untrusted-filesystem trust boundary and are reachable; no
impossible-state guards, phantom requirements, or single-instantiation abstractions were found.

## Prior Finding Disposition

| Prior finding | Status | Evidence |
|---------------|--------|----------|
| WR-01 | **fixed** | Reason-carrying seam and terminal `Discover` landed: `discover.go:101-109`, `:191-199`, `:365-387`, `:434-473`; production uses `OverrideInstallContextReason` (`cmd/zcode-acp/main.go:1382-1387`); Linux and Darwin terminal regressions pass. |
| WR-02 | **still open (narrowed)** | Absolute and CWD-relative `.app`/`Contents`/`Contents/MacOS/<exe>` forms and the absolute `Contents/MacOS` directory are now correct/rejected (`bundle_test.go:252-310`, `bundle_unix_test.go:95-185`). A symlink whose lexical path has no `.app` component still bypasses the classifier — carried forward as WR-02 below. |
| WR-03 | **fixed** | `readRegularFileBounded` stat-before-open + descriptor re-check + 4 MiB cap (`bundle.go:292-330`, `:335-366`); FIFO regression passes (`bundle_unix_test.go:187-213`). Residual hardening tracked as IN-05/IN-06. |
| WR-04 | **fixed** | `bundle_test.go` untagged, `bundle_unix_test.go` `!windows`; Linux gate executes parser/resolver/override/scan/app-dir tests; header now matches (`bundle.go:12-16`). |
| WR-05 | **fixed** | Newest selection in both candidate orders (`bundle_unix_test.go:215-242`), stage row sequence/contiguity (`bundle_unix_test.go:244-275`), `macAppDirs` wiring (`bundle_test.go:384-397`), Darwin fixed-row order (`discover_mac_test.go:227-262`). |
| IN-01 | **fixed** | `scanMacApps` uses `os.ReadDir`, no `filepath.Glob` in `discovery_darwin.go`; literal-metacharacter test added (`bundle_test.go:421-430`). |
| IN-02 | **fixed (accepted deviation)** | Cross-platform `.app` interception is now documented on `OverrideInstall` (`discover.go:337-342`) and pinned by `TestMacAppNamedDirectoryIsRejected` (`bundle_test.go:362-382`); no code change is required. |
| IN-03 | **fixed** | `Install.Layout` lists `mac-app` (`discover.go:68`), the Discover stage comment names the Darwin mac-app stage (`:202-205`), `OverrideInstall` documents the three forms (`:326-348`), and both `--app-server` help strings match (`cmd/zcode-acp/main.go:125-127`, `:325-327`). |

## Warnings

### WR-02: A symlink into a bundle without an `.app` component still maps to an unvalidated explicit install

**File:** `internal/supervisor/bundle.go:240-290`, `internal/supervisor/discover.go:376-387`, `internal/supervisor/discover.go:419-426`
**Classification:** WARNING
**Issue:** The 12-02 classifier fixes the lexical spellings but still resolves nothing:
`macAppOverridePath` calls `filepath.Abs` (which does not follow symlinks) and matches only the
literal `.app`/`Contents`/`Contents/MacOS` components. A path that reaches into a bundle *through a
symlink* has no `.app` component, `enclosingMacApp` finds nothing, and
`OverrideInstallContextReason` falls into the generic branches at `discover.go:389-426`, returning
`ok=true` from `probeOverride` ("found: explicit root"). Reproduced with an in-package replay test
(no source changes) against a valid fixture bundle:

- `~/bin/zcode-link -> /Applications/ZCode.app/Contents/MacOS/ZCode` returns
  `Install{Root: ~/bin, Binary: ~/bin/zcode-link, Entrypoint: ~/bin/resources/glm/zcode.cjs,
  Layout: "explicit"}` with `ok=true`. The entrypoint does not exist; discovery reports a hit and
  the failure is deferred to spawn, exactly the wrong-shape failure WR-02 described.
- A symlink named anything other than `Contents` that points at `<bundle>/Contents` resolves as a
  directory and returns the unvalidated explicit shape with an empty `Entrypoint`.

This is the EDGE-PROBE the gap plan explicitly left unresolved (`12-02-PLAN.md` must_haves:
"a symlink that points at a file INSIDE a bundle without passing through an `.app`-suffixed path
component ... may still map to the generic binary branch"), so it must be carried forward rather
than treated as fixed. It also contradicts the new `OverrideInstall` claim that "a path inside such
a component is always treated as a macOS bundle" for the symlink case.
**Fix:** classify the resolved target before the generic fallback (one level is enough), and reuse
the same matched-branch handling:

```go
// after the first macAppOverridePath(path) miss, before the os.Stat dir branch
if abs, err := filepath.Abs(path); err == nil {
    if resolved, err := filepath.EvalSymlinks(abs); err == nil && resolved != abs {
        if appPath, reason, matched := macAppOverridePath(resolved); matched {
            // identical handling to the lexical match: return the reason, or
            // macAppInstall(appPath) and return its result
        }
    }
}
```

Factor the matched branch into a helper so the lexical and resolved paths cannot drift. Add
regression tests for a symlink to `Contents/MacOS/<exe>` and to `Contents` (extend
`TestMacAppOverrideForms`/`TestMacAppOverridePath`).

### WR-06: FIFO `zcode-builtin.json` blocks `Discover` indefinitely via `describeRevision`

**File:** `internal/supervisor/discover.go:635-648` (read at `:636`), call sites `:514`, `:589`; admission at `:583`, `:624`
**Classification:** WARNING
**Issue:** The 12-02 FIFO/size hardening covers `Contents/Info.plist` only. The builtin discovery
path still performs an unbounded `os.ReadFile` in `describeRevision` on paths that are admitted by a
stat check that does not require a regular file:

- `probeBuiltinBundled` admits `<root>/resources/config/provider/zcode-builtin.json` with
  `os.Stat(...); err == nil` (`:583`) and then calls `describeRevision` (`:589`). On Linux the
  unpacked tree lives in user-writable `$HOME/Applications` and `bundleInstall` does not validate
  the provider table as a regular file.
- `newestEndpointBuiltin` admits the runtime cache candidate with `!info.IsDir()` (`:624`);
  `probeBuiltinRuntime` calls `describeRevision` (`:514`).

A FIFO at either path makes `os.ReadFile` wait for a writer forever, so `Discover` hangs at startup
with no diagnostic — the same T-12-05 threat the gap plan neutralized for `Info.plist`. Reproduced
with an in-package replay test using `syscall.Mkfifo`: both the bundled and runtime-cache variants
failed to return from `Discover` within 2 s. A huge regular file is likewise read without a bound.
This code predates 12-02 (not a regression), but `discover.go` is in this plan's scope and the guard
is incomplete on the surface the plan set out to harden.
**Fix:** require regular files at admission and reuse the bounded reader:

```go
// newestEndpointBuiltin
if info, err := os.Stat(cand); err == nil && info.Mode().IsRegular() {
    return cand, true
}

// probeBuiltinBundled
info, err := os.Stat(bundled)
if err != nil || !info.Mode().IsRegular() {
    row.Result = "no regular bundled " + builtinFileName + " under " + winner.Root
    return row, ""
}

// describeRevision — diagnostic read must not block/OOM
data, err := readRegularFileBounded(path, maxBuiltinJSONBytes) // e.g. 1 << 20
```

Add FIFO regressions for both paths alongside `TestReadBundleInfoRejectsFIFO` (see IN-06 for the
residual race inside the bounded reader itself).

## Info

### IN-04: Stale comments contradict the gap change

**File:** `internal/supervisor/discover.go:172-178`, `internal/supervisor/bundle_test.go:4-9`
**Classification:** INFO
**Issue:** `Discover`'s doc says "every probe appends a Probe row whether it hits or misses", but
the new terminal override path appends only the override row and returns before the platform and
builtin stages (`discover.go:191-199`; `TestRejectedMacOverrideIsTerminal` asserts `len(probes)==1`).
`bundle_test.go`'s header says "the genuinely Darwin-only plutil/scan tests stay in
bundle_internal_test.go", but `TestScanMacApps` now lives untagged in `bundle_test.go:402-431` and
`bundle_internal_test.go` keeps only the plutil/context test.
**Fix:** Qualify the `Discover` sentence ("every probe appends a row unless a configured override is
rejected, which is terminal") and correct the `bundle_test.go` header to say the plutil test remains
in `bundle_internal_test.go` while the scan tests are platform-neutral.

### IN-05: The 4 MiB `Info.plist` cap has no test; the D4 coverage claim overstates verification

**File:** `internal/supervisor/bundle.go:56-59`, `:321-327`; `internal/supervisor/bundle_unix_test.go:187-213`
**Classification:** INFO
**Issue:** `maxInfoPlistBytes` and `errInfoPlistTooLarge` are enforced by `readRegularFileBounded`,
but no test references either symbol; `TestReadBundleInfoRejectsFIFO` covers only the non-regular
arm. A regression that drops the cap (or raises it to `math.MaxInt64`) keeps every test green,
while `12-02-SUMMARY.md` D4 claims "reads are capped at 4 MiB" as unit-verified. The current code is
correct by inspection; only the coverage claim is wrong.
**Fix:** Add a test that writes `maxInfoPlistBytes+1` bytes to `Contents/Info.plist` and asserts
`readBundleInfo`/`macAppInstall` rejects with `errInfoPlistTooLarge`, then update D4's verification
reference.

### IN-06: The stat-then-open window still lets a swapped FIFO block the plist read

**File:** `internal/supervisor/bundle.go:297-330`
**Classification:** INFO
**Issue:** `readRegularFileBounded` stats the path, then opens it by path name. If the path is
replaced by a FIFO between `os.Stat` (regular) and `os.Open`, the open itself blocks waiting for a
writer; the descriptor re-check runs only after the blocking open. The comment "A special file
(FIFO, device) can never block discovery" is therefore too strong under a racing writer. Likelihood
is low (it requires local write access to the bundle directory and precise timing), but the
mitigation is cheap and the same trust model as WR-03 applies.
**Fix:** On POSIX open with `O_NONBLOCK` (e.g. a `//go:build !windows` helper
`openNonBlocking(path)`, since regular-file reads are unaffected) and keep the existing fstat
re-check; or state the residual race in the comment and note why it is accepted.

---

_Reviewed: 2026-12-04T22:02:46Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

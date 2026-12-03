---
phase: 12-macos-bundle-discovery-overrides
reviewed: 2026-12-03T19:16:06Z
depth: standard
files_reviewed: 6
files_reviewed_list:
  - internal/supervisor/bundle.go
  - internal/supervisor/bundle_internal_test.go
  - internal/supervisor/discover.go
  - internal/supervisor/discover_mac_test.go
  - internal/supervisor/discover_test.go
  - internal/supervisor/discovery_darwin.go
findings:
  critical: 0
  warning: 5
  info: 3
  total: 8
  necessity: 0
status: issues_found
---

# Phase 12: Code Review Report

**Reviewed:** 2026-12-03T19:16:06Z
**Depth:** standard
**Files Reviewed:** 6
**Status:** issues_found

## Summary

Scope note: `gsd_run check evaluation-scope --phase 12` returned `status: degraded`
(`source: phase-range`, `reason: no-task-commit-rows`) because phase 12 landed in
the squash commit `6259266` together with phases 11-16. The resolver still names
the phase-12 supervisor surface; I reviewed the six files above (the plan's
`bundle.go`/`discover.go`/`discover_test.go` plus the actual Darwin split files
`bundle_internal_test.go`/`discover_mac_test.go`/`discovery_darwin.go`). The
plan-declared `bundle_test.go` does not exist under that name.

The phase implementation is functionally sound in its main paths. I verified on
this host: the Linux supervisor suite passes; `GOOS=darwin` (arm64) `go vet`,
`go test -c`, and `go build ./...` pass; the pinned golangci-lint 2.15.0 reports
0 issues on Linux and with `GOOS=darwin`; the XML plist parser accepts a
realistic Electron `Info.plist` (short/build version, booleans, arrays, nested
dicts, CRLF, comments) and rejects non-plists and truncated documents; a valid
fake bundle resolves to the expected `Install` and override forms; and a `.app`
selection is mount-free. I also reproduced the FIFO hang described in WR-03.

The material defects are diagnostics/robustness problems, not spawn-path
breakage: an invalid explicit `.app` override is silently discarded, some
inside-bundle override spellings fall through to the unvalidated explicit
branch, `Info.plist` is read without a regular-file guard, and the plan-required
test coverage (newest-bundle selection, Darwin probe order, production app-dir
wiring) is missing while every phase-12 test is Darwin-tagged. No BLOCKER was
found: a valid bundle always produces the documented `Install`, never a mount,
and the path-traversal executable check is correct.

## Warnings

### WR-01: Invalid `.app` override is silently discarded and reported as "no override configured"

**File:** `internal/supervisor/discover.go:338-345`, `internal/supervisor/discover.go:399-404`
**Classification:** WARNING
**Issue:** `OverrideInstallContext` maps a `.app`-shaped path through
`macAppInstall` and returns `(Install{}, false)` on any validation failure
(`bundle.go:67-113` produces an actionable reason; the branch throws it away).
`probeOverride` cannot distinguish "no override supplied" from "override
supplied but rejected", so it records `"no override configured"` and discovery
continues. With `/Applications/ZCode.app` installed, `zcode-acp --app-server
/tmp/Broken.app` therefore silently starts a *different* bundle; with nothing
else installed, the user sees "no ZCode desktop install found" rather than the
real reason (missing `Contents/Info.plist`, traversal executable, etc.). This
contradicts the phase truth "incomplete or invalid bundles are rejected with an
actionable reason" and the README's "the override wins over on-disk discovery".
The silent fall-through is the only override form with this behavior: a dangling
`.AppImage` override still fails loud at mount, and an invalid directory still
yields the explicit shape.
**Fix:** Carry the rejection reason through the override seam so discovery can
report it, and fail the override instead of substituting another install:

```go
// Probers
Override func() (Install, string, bool) // reason != "" is the rejection miss
// probeOverride
inst, reason, ok := p.Override()
if !ok {
    if reason != "" {
        row.Result = "rejected override: " + reason
        return row, Install{}, false // and make Discover fail with this row
    }
    row.Result = "no override configured"
    return row, Install{}, false
}
```

If changing the seam is too invasive, add a second seam
(`OverrideReject func() string`) or have `Discover` call
`OverrideInstallContext` directly when configured and treat a rejection as
`ErrNoInstall`; the row must name the failing path/key.

### WR-02: Some inside-bundle override spellings fall through to the unvalidated explicit install

**File:** `internal/supervisor/bundle.go:222-247`, `internal/supervisor/discover.go:347-357`
**Classification:** WARNING
**Issue:** `macAppOverridePath` matches only *lexical* spellings: a basename
ending `.app`, a basename exactly `Contents` whose parent basename ends `.app`,
or a file whose parent is `MacOS` with a `Contents`/`.app` grandparent. Paths
that are inside a bundle but do not contain an `.app` component fail all three
checks and fall through to the generic directory/binary branches, which return
an unvalidated `Install`:

- `--app-server /Applications/ZCode.app/Contents/MacOS` (the directory holding
  the executable; basename `MacOS`, so no branch matches): `bundleInstallBinary`
  fails (entrypoint missing), then `discover.go:352-356` returns
  `Install{Root: .../Contents/MacOS, Binary: .../MacOS/ZCode, Layout: "explicit"}`
  with `Entrypoint: .../MacOS/resources/glm/zcode.cjs`, which does not exist.
- `--app-server Contents` or `Contents/MacOS/ZCode` from a CWD inside the app
  (relative paths): the parent basename is `.`, not `ZCode.app`, so the intended
  forms are not recognized and the same broken shape is produced.

Discovery reports "found: explicit root", `BuiltinFile` stays empty (the
bundled-table probe looks under `.../MacOS/resources/...`), and the failure is
deferred to spawn: Node/Electron reports a missing module or exec, or the
backend exits with the unpaired provider-env failure. The plan's Task 3
`fails_when` explicitly lists "any macOS override form is treated as a Linux
root/binary".
**Fix:** Resolve the path before matching and reject unsupported inside-bundle
spellings instead of returning a spawnable shape:

```go
func macAppOverridePath(path string) (string, bool) {
    abs, err := filepath.Abs(path)
    if err != nil {
        return "", false
    }
    clean := filepath.Clean(abs)
    // existing .app / Contents / Contents/MacOS/<exe> checks on clean
    // ...
    // NEW: if the resolved path is inside an .app but not one of the
    // supported spellings, return an explicit rejection reason.
}
```

Then have `OverrideInstallContext` report that reason (WR-01) and add tests for
the absolute `Contents/MacOS` directory and the CWD-relative `Contents` /
`Contents/MacOS/<exe>` spellings.

### WR-03: `Info.plist` is read without a regular-file guard — a FIFO blocks discovery indefinitely

**File:** `internal/supervisor/bundle.go:252-256` (called from `:76`)
**Classification:** WARNING
**Issue:** `readBundleInfo` calls `os.ReadFile(plistPath)` directly. The plan's
T-12-02 mitigation requires "an existing directory and regular files", and the
binary/entrypoint/provider checks do use `validateRegularFile`, but `Info.plist`
does not. A candidate directory matching `ZCode*.app` in the user-writable
`$HOME/Applications` with a FIFO (or another blocking special file) named
`Contents/Info.plist` makes `os.ReadFile` block forever; discovery runs before
any deadline (only `plutil` is bounded), so the wrapper hangs at startup with no
diagnostic. I reproduced this with `syscall.Mkfifo`: `macAppInstall` did not
return within the test window. A huge regular file is also read without any
size bound.
**Fix:** Open and stat the file first, reject non-regular files, and bound the
read:

```go
f, err := os.Open(path)
if err != nil {
    return nil, fmt.Errorf("read %s: %w", path, err)
}
defer f.Close()

info, err := f.Stat()
if err != nil {
    return nil, fmt.Errorf("stat %s: %w", path, err)
}
if !info.Mode().IsRegular() {
    return nil, fmt.Errorf("%s: %w", path, errMacNotRegular)
}

// Optional: maxInfoPlistSize (e.g. 4 MiB) via io.LimitReader.
data, err := io.ReadAll(f)
```

Add a Unix test that a FIFO `Info.plist` is rejected rather than read.

### WR-04: Every phase-12 test is Darwin-tagged; the platform-neutral resolver is untested on the Linux gate

**File:** `internal/supervisor/bundle_internal_test.go:1`, `internal/supervisor/discover_mac_test.go:1`, `internal/supervisor/bundle.go:12-13`
**Classification:** WARNING
**Issue:** `bundle.go` states it "is intentionally platform-neutral so the
resolver is fully covered on Linux CI; only the production scan is gated to
darwin", but both test files that exercise `macAppInstall`, `parsePlistDict`,
`macAppOverridePath`, and the mac probe carry `//go:build darwin`. On Linux,
`mise run ci` (`build`, `vet`, `lint`, `test`, `test-experiments`, ...) compiles
`bundle.go` (it is reachable through `OverrideInstall`) but executes none of its
tests; the resolver's test coverage is only on the macOS runners. The claim in
the file header is therefore false, and a Linux-side refactor of `bundle.go` or
`discover.go`'s mac branches can pass the required Linux check green.
**Fix:** Move the platform-neutral tests (`TestMacAppInstall` and its fixture
helpers, plus a parser table test) into an untagged `bundle_test.go`; keep only
the genuinely Darwin-specific tests (`TestReadBundleInfoBinaryContext`'s plutil
fallback, `TestScanMacApps`) in the tagged file, or gate those subtests at
runtime with `if runtime.GOOS != "darwin" { t.Skip(...) }`. Correct the
`bundle.go` header comment to match.

### WR-05: Plan-required coverage is missing — newest-bundle selection, Darwin probe order, and production app-dir wiring are unproven

**File:** `internal/supervisor/discover_mac_test.go:128-158`, `internal/supervisor/discovery_darwin.go:93-102`
**Classification:** WARNING
**Issue:** The plan's Task 2 requires tests "proving standard-location
discovery, version selection, rejection rows, probe order". The current tests do
not prove three of those:

- **Version selection:** `TestMacAppDiscovery` builds two candidates, both with
  `fixtureMacAppVersion = "4.0.0"` (`:129-130`), and the selection tie-break
  keeps the first. An implementation that returned the first valid candidate
  instead of the newest would still pass. `TestMacAppProviderCache` exercises
  cache-version preference, not app-candidate selection.
- **Probe order:** the only order assertion, `assertProbeOrder`, lives in the
  Linux-tagged `discover_test.go:173` and its `documentedProbeNames()` (`:48-53`)
  does not include `mac-app`; no Darwin test asserts the fixed row sequence
  (`override`, `mac-app`, `builtin-runtime`, `builtin-bundled`).
- **Standard-location wiring:** `defaultMacApps(home)` (which hardcodes
  `/Applications` and `$HOME/Applications`) has no test; `TestScanMacApps`
  exercises `scanMacApps` with arbitrary temp dirs, so dropping
  `$HOME/Applications` from `defaultMacApps` would leave every test green.

These are precisely the requirement-level assertions the phase summary claims.
**Fix:** Add a mac candidate fixture with a newer version (e.g. `4.1.0`) in
front of/behind a `4.0.0` candidate and assert the selected `Root` and row
version, not just the layout; add a Darwin `assertProbeOrder` over the fixed
rows; and extract the directory list from `defaultMacApps` into a testable
`macAppDirs(home) []string` helper, asserting it yields
`[/Applications, <home>/Applications]` and only `/Applications` for an empty
home.

## Info

### IN-01: `scanMacApps` puts `$HOME` inside a `filepath.Glob` pattern

**File:** `internal/supervisor/discovery_darwin.go:117-124`
**Classification:** INFO
**Issue:** `filepath.Glob(filepath.Join(dir, "ZCode*.app"))` treats `dir` (from
`/Applications` or `$HOME/Applications`) as pattern syntax. A home directory
containing `[`, `*`, or `?` silently mis-globs: for example
`/Users/a[1]/Applications` is interpreted as a character class and matches
nothing (or a wrong sibling directory), and the error is discarded, so the user
sees "no ZCode*.app in the standard application dirs". macOS short names rarely
contain those characters, hence Info, but the failure mode is silent.
**Fix:** Use `os.ReadDir(dir)` and select entries with
`strings.HasPrefix(name, "ZCode") && strings.HasSuffix(name, ".app")`, as
`versionDirs` already does elsewhere.

### IN-02: `.app` override interception changes pre-existing Linux/Windows override behavior

**File:** `internal/supervisor/bundle.go:222-226`, `internal/supervisor/discover.go:338-345`
**Classification:** INFO
**Issue:** `macAppOverridePath` runs unconditionally on every platform. A
Linux/Windows path whose basename ends `.app` that was previously accepted as an
explicit root directory or an arbitrary app-server binary (the generic branches
at `discover.go:347-357`) is now routed to `macAppInstall` and rejected when it
is not a valid bundle. The plan requires "existing Linux directory, AppImage,
and binary override behavior is unchanged" (Task 3), so this is a byte-for-byte
behavior change for that path class; it is very unlikely in practice, hence
Info.
**Fix:** Gate the interception on the host, mirroring the plutil fallback:

```go
if runtime.GOOS == goosDarwin {
    if appPath, ok := macAppOverridePath(path); ok {
        ...
    }
}
```

or document the cross-platform `.app` semantics in the `OverrideInstall` doc and
add a Linux regression test if the new behavior is deliberate.

### IN-03: Stale/missing documentation around the new macOS layout

**File:** `internal/supervisor/discover.go:184-187`, `internal/supervisor/discover.go:64`, `internal/supervisor/discover.go:309-322`
**Classification:** INFO
**Issue:** The `Discover` stage comment still says "Darwin answers an honest
diagnostic row", but on Darwin `probeInstallStage` now runs the full `mac-app`
scan and can select an install. The `Install.Layout` field comment lists
`"unpacked-appimage" | "appimage" | "deb" | "rpm" | "explicit"` but not
`"mac-app"`, and the `OverrideInstall` doc comment describes only directories,
AppImages, and arbitrary binaries — not the three macOS forms. The CLI
`--app-server` help text (`cmd/zcode-acp/main.go:125-126`, `:325`) also omits
the macOS forms that README already documents.
**Fix:** Update the comments to name the Darwin mac-app stage, add `"mac-app"`
to the `Layout` enumeration, document the `.app`/`Contents`/
`Contents/MacOS/<exe>` override forms in `OverrideInstall`, and align the flag
help with README's `--app-server` row.

---

_Reviewed: 2026-12-03T19:16:06Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

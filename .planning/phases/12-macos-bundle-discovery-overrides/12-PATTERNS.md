# Phase 12: macOS Bundle Discovery & Overrides - Gap-Closure Pattern Map

**Mapped:** 2026-12-03
**Scope:** Gap closure for `12-VERIFICATION.md` (gap 1: invalid `.app` override rejection discarded; gap 2: plan-declared `bundle_test.go` missing / all phase-12 tests Darwin-tagged) plus the open review findings on the same surfaces (WR-01, WR-02, WR-03, WR-04, WR-05, IN-01, IN-03).
**Files analyzed:** 11 required (+1 optional)
**Analogs found:** 11 / 11 (one partial: FIFO test)

All analog paths below are git-tracked source (verified with `git ls-files`); no `.gsd/capabilities` mirror is used.

## Gap Closure Targets

| Gap / finding | Surface to change | Files |
|---|---|---|
| Gap 1 / WR-01: invalid `.app` override reports "no override configured" and silently falls through | override seam + probe row + production wiring | `internal/supervisor/discover.go`, `internal/supervisor/bundle.go`, `cmd/zcode-acp/main.go`, `internal/supervisor/discover_mac_test.go`, `internal/supervisor/discover_test.go` |
| Gap 2 / WR-04: `bundle_test.go` absent; every resolver test is Darwin-tagged | test placement | `internal/supervisor/bundle_test.go` (new), `internal/supervisor/bundle_internal_test.go` |
| Gap 2 / WR-05: newest-selection, fixed-row order, `defaultMacApps` wiring unproven | Darwin tests + testable dir helper | `internal/supervisor/discover_mac_test.go`, `internal/supervisor/discovery_darwin.go` |
| WR-02: inside-bundle override spellings fall through to the unvalidated explicit shape | override path mapping | `internal/supervisor/bundle.go`, `internal/supervisor/discover.go`, `internal/supervisor/bundle_test.go` |
| WR-03: FIFO `Contents/Info.plist` blocks `os.ReadFile` forever | plist read guard | `internal/supervisor/bundle.go`, `internal/supervisor/bundle_unix_test.go` (new) |
| IN-01: `$HOME` inside `filepath.Glob` pattern | standard-location scan | `internal/supervisor/discovery_darwin.go` |
| IN-03: stale doc comments / flag help | docs in code | `internal/supervisor/discover.go`, `cmd/zcode-acp/main.go` |
| Seam-signature ripple (only if `Probers.Override` changes) | test stubs | `internal/supervisor/e2e_test.go`, `internal/supervisor/discovery_windows_test.go` |

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| `internal/supervisor/bundle.go` (modify) | utility (resolver) | file-I/O + transform | itself; `internal/texttask/prompt.go` for the read guard | exact + role-match |
| `internal/supervisor/discover.go` (modify) | service (discovery pipeline) | file-I/O + request-response | `internal/supervisor/discover_linux.go` (`probeAppImageStage` rows), `internal/supervisor/discovery_windows_model.go` (stage rows) | role-match |
| `internal/supervisor/discovery_darwin.go` (modify) | provider/platform wiring | file-I/O | `internal/supervisor/discovery_windows.go` + `discovery_windows_model.go` | role-match |
| `cmd/zcode-acp/main.go` (modify) | config/wiring | request-response | itself (`discoverInstall`); `internal/supervisor/path.go` for the exported platform gate | exact |
| `internal/supervisor/bundle_test.go` (create) | test | file-I/O | `internal/supervisor/discovery_windows_model_test.go` (untagged, in-package) | exact |
| `internal/supervisor/bundle_unix_test.go` (create) | test | file-I/O | `internal/supervisor/e2e_unix_test.go` (tag convention); `internal/texttask/prompt.go` (guard under test) | partial |
| `internal/supervisor/bundle_internal_test.go` (modify) | test | file-I/O | itself | exact |
| `internal/supervisor/discover_mac_test.go` (modify) | test | file-I/O | itself; `internal/supervisor/discover_test.go` (`assertProbeOrder`) | role-match |
| `internal/supervisor/discover_test.go` (modify) | test | request-response | itself | exact |
| `internal/supervisor/e2e_test.go` (modify) | test | request-response | itself | exact |
| `internal/supervisor/discovery_windows_test.go` (modify) | test | request-response | itself | exact |
| `internal/supervisor/discovery_mac_model.go` (optional create) | service (platform-neutral rules) | file-I/O | `internal/supervisor/discovery_windows_model.go` | role-match |

## Pattern Assignments

### `internal/supervisor/bundle.go` (utility, file-I/O)

**Analog:** itself for the resolver contract; `internal/texttask/prompt.go:106-131` for the regular-file + bounded-read guard.

**Keep the existing reason-returning resolver contract** (lines 63-113). This is the invariant the gap fix must preserve and surface, not change:

```go
// macAppInstall validates a macOS .app bundle and returns the Install consumed
// by SpawnArgv. A non-empty reason is the actionable miss for diagnostics; the
// Install is zero in that case.
func macAppInstall(ctx context.Context, appPath string) (inst Install, reason string) {
	root, reason := resolveMacAppRoot(appPath)
	...
	props, reason := readBundleProps(ctx, plistPath)
	...
}
```

**WR-02 - extend `macAppOverridePath`** (lines 218-247). Current lexical matching:

```go
func macAppOverridePath(path string) (string, bool) {
	clean := filepath.Clean(path)
	base := filepath.Base(clean)
	if strings.HasSuffix(base, ".app") {
		return clean, true
	}

	if base == appContentsDir {
		app := filepath.Dir(clean)
		if strings.HasSuffix(filepath.Base(app), ".app") {
			return app, true
		}

		return "", false
	}

	if filepath.Base(filepath.Dir(clean)) == appMacOSDir {
		contents := filepath.Dir(filepath.Dir(clean))
		app := filepath.Dir(contents)
		if filepath.Base(contents) == appContentsDir && strings.HasSuffix(filepath.Base(app), ".app") {
			return app, true
		}
	}

	return "", false
}
```

Copy the review's fix shape (`12-REVIEW.md` WR-02): resolve `filepath.Abs(path)` + `filepath.Clean` before matching, then add a fourth branch that detects "inside an `.app` but not a supported spelling" and returns an explicit rejection instead of `("", false)`. The rejection must flow through the same reason channel as `macAppInstall` (see Gap 1 below). Cover: absolute `.../Contents/MacOS` directory, CWD-relative `Contents`, CWD-relative `Contents/MacOS/<exe>`.

**WR-03 - guard the plist read** (lines 249-256). Current code reads without a stat:

```go
func readBundleInfo(ctx context.Context, path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	...
```

Copy the repo's existing bounded-read pattern from `internal/texttask/prompt.go:106-131`:

```go
info, err := os.Stat(path)
if err != nil {
	return nil, fmt.Errorf("%w: stat %s: %w", ErrPromptUnreadable, path, err)
}

if !info.Mode().IsRegular() {
	return nil, fmt.Errorf("%w: %q is not a regular file", ErrPromptUnreadable, path)
}

file, err := os.Open(path)
if err != nil {
	return nil, fmt.Errorf("%w: open %s: %w", ErrPromptUnreadable, path, err)
}

defer func() { _ = file.Close() }()

data, err := io.ReadAll(io.LimitReader(file, maxPromptBytes+1))
if err != nil {
	return nil, fmt.Errorf("%w: read %s: %w", ErrPromptUnreadable, path, err)
}

if len(data) > maxPromptBytes {
	return nil, fmt.Errorf("%w: %s carries more than %d bytes", ErrPromptTooLarge, path, maxPromptBytes)
}
```

Adapt with a `maxInfoPlistBytes` constant (review suggests 4 MiB; the existing prompt cap is `16 << 20` at `internal/texttask/prompt.go:35-39`). Reuse the existing sentinel `errMacNotRegular` (`bundle.go:57-61`) and the existing helper `validateRegularFile` (`bundle.go:199-210`):

```go
func validateRegularFile(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("missing %s: %v", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Sprintf("%s: %v", path, errMacNotRegular)
	}

	return ""
}
```

Note the ordering inside `macAppInstall`: `validateBundleBinary` -> `validateRegularFile(entrypoint)` -> `validateRegularFile(builtin)` -> version. The plist is read before all of them, so the FIFO guard belongs in `readBundleInfo` itself, not in a caller.

**WR-04 header correction** (lines 12-13): after moving the platform-neutral tests off the Darwin tag, correct `"This file is intentionally platform-neutral so the resolver is fully covered on Linux CI"` to describe the actual gate (Linux + macOS, Windows exec-bit subtests skipped) or fix the coverage.

### `internal/supervisor/discover.go` (service, file-I/O)

**Analog:** `probeAppImageStage` (`internal/supervisor/discover_linux.go:191-223`) and `windowsDirStage` (`internal/supervisor/discovery_windows_model.go:74-117`) for "every candidate gets a row, one winner" diagnostics. The reason-returning resolver contract is `bundle.go:67`.

**Gap 1 - carry the rejection reason.** Current seam and discard sites:

```go
// Probers (lines 97-100)
type Probers struct {
	// Override is order step 1: an explicit root or builtin file from the
	// wrapper's own configuration wins over any on-disk discovery.
	Override func() (Install, bool)
```

```go
// OverrideInstallContext (lines 333-345)
func OverrideInstallContext(ctx context.Context, path string) (Install, bool) {
	if path == "" {
		return Install{}, false
	}

	if appPath, ok := macAppOverridePath(path); ok {
		inst, reason := macAppInstall(ctx, appPath)
		if reason != "" {
			return Install{}, false   // <-- reason discarded
		}

		return inst, true
	}
```

```go
// probeOverride (lines 389-404)
func (p Probers) probeOverride() (Probe, Install, bool) {
	row := Probe{
		Name:  "override",
		Query: "wrapper config: explicit root, macOS .app/Contents/executable, or ZCODE_BUILTIN_PROVIDER_CONFIG_FILE",
	}
	if p.Override == nil {
		row.Result = "no override configured"

		return row, Install{}, false
	}
	inst, ok := p.Override()
	if !ok {
		row.Result = "no override configured"   // <-- same text for unset and rejected

		return row, Install{}, false
	}
```

Use the review's recommended shape (`12-REVIEW.md` WR-01): `Override func() (Install, string, bool)` where a non-empty reason is the rejection miss, and:

```go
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

`Discover` (lines 170-209) must make a rejected override terminal (no silent replacement). Reuse the existing diagnostics assembly `emptyResultError` (lines 230-240):

```go
func emptyResultError(probes []Probe) error {
	lines := make([]string, 0, len(probes))
	for _, row := range probes {
		lines = append(lines, "  - "+row.Name+": "+row.Result)
	}

	return fmt.Errorf("%w; probes attempted:\n%s", ErrNoInstall, strings.Join(lines, "\n"))
}
```

Pattern precedent for "not consulted" rows when a stage is intentionally skipped: `probeAppImageStage` (`discover_linux.go:194-197`) and `windowsInstallStage` (`discovery_windows_model.go:51-57`) both emit one `"not consulted; an earlier probe resolved the install"` row. If the rejected override returns early, append analogous not-consulted rows for the remaining fixed probes so the row set stays complete and `probeCount` remains an honest capacity hint.

**Every stub site that must change with the seam signature** (10 sites, mechanical):

| File | Site |
|---|---|
| `internal/supervisor/discover.go` | `Probers.Override` field (97-100), `probeOverride` (394-404), `defaultOverride` (676-681) |
| `internal/supervisor/discover_test.go` | `noHitSeams` (258-267), `overrideProbes` (1450-1466) |
| `internal/supervisor/discover_mac_test.go` | `macNoHitSeams` (26-32), `TestMacAppOverrideProbeRow` (260-262) |
| `internal/supervisor/discovery_windows_test.go` | stubs at 86 and 138 |
| `internal/supervisor/e2e_test.go` | stub at 287-293 |
| `cmd/zcode-acp/main.go` | wiring at 1380-1384 |

`defaultOverride` (lines 676-681) and the three `DefaultProbers` assignments (`discover_linux.go:569`, `discovery_darwin.go:138`, `discovery_windows.go:49`) must match the new signature.

**IN-03 doc drift** (cheap, same edit): `Install.Layout` comment omits `"mac-app"` (line 64); `Discover` says "Darwin answers an honest diagnostic row" (lines 184-187) though the Darwin stage selects installs; `OverrideInstall` doc (309-322) omits the macOS forms.

### `internal/supervisor/discovery_darwin.go` (provider/platform wiring, file-I/O)

**Analog:** `internal/supervisor/discovery_windows.go` (tagged OS contact + `DefaultProbers`) and `internal/supervisor/discovery_windows_model.go` (platform-neutral stage rules tested on Linux).

**`probeMacApp` already implements the required selection** (lines 54-58); the tests, not the code, are what is missing:

```go
for _, app := range apps {
	inst, reason := macAppInstall(ctx, app)
	if reason != "" {
		rows = append(rows, Probe{Name: "mac-app-candidate", Query: app,
			Result: "miss: " + app + ": " + reason})

		continue
	}

	rows = append(rows, Probe{Name: "mac-app-candidate", Query: app,
		Result: "hit: mac-app version " + inst.Version + " " + inst.Root})
	if winner.Root == "" || compareVersions(inst.Version, winner.Version) > 0 {
		winner = inst
	}
}
```

**WR-05 - extract the directory list** from `defaultMacApps` (lines 92-102) so `/Applications` + `$HOME/Applications` wiring is assertable without scanning the real machine:

```go
func defaultMacApps(home string) func() []string {
	return func() []string {
		dirs := []string{"/Applications"}
		if home != "" {
			dirs = append(dirs, filepath.Join(home, "Applications"))
		}

		return scanMacApps(dirs)
	}
}
```

Recommended: `macAppDirs(home) []string` returning `["/Applications", filepath.Join(home, "Applications")]` (only `/Applications` for empty home), with `defaultMacApps` delegating.

**IN-01 - replace the glob** (lines 117-124). `filepath.Glob(filepath.Join(dir, "ZCode*.app"))` treats `home` as pattern syntax and discards errors. Copy the `os.ReadDir` filter used by `versionDirs` in `discover.go:546-559`:

```go
func versionDirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	versions := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			versions = append(versions, entry.Name())
		}
	}

	return versions, nil
}
```

Filter entries with `strings.HasPrefix(name, "ZCode") && strings.HasSuffix(name, ".app")`, preserving the existing dedupe behavior.

**Optional platform-neutral split.** If the planner wants newest-selection and fixed-order tests on the Linux gate (WR-04 spirit), move `probeMacApp`, `macAppDirs`, `scanMacApps`, and `dedupeStrings` into an untagged `discovery_mac_model.go`. The precedent is explicit in `discovery_windows_model.go:1-5`:

```go
// Windows install-model rules: the native directory sources, the
// uninstall-registry records, and the layout-invariant validation that admits
// a candidate root. The stage is pure path/string logic over injectable seams,
// which is what lets the Linux gate execute the Windows rules; the OS contact
// (environment, registry) lives in the windows-tagged file.
```

Keep `probeInstallStage`, `DefaultProbers`, `defaultMacApps`, `hostProviderPlatform`, `builtinProviderRelForPlatform`, and `DefaultOptDir` in the Darwin-tagged file. The verifier only requires the Darwin tests, so this split is optional scope.

### `cmd/zcode-acp/main.go` (config/wiring, request-response)

**Analog:** itself (`discoverInstall`, lines 1373-1402); `internal/supervisor/path.go:50-55` for the exported platform gate shape.

Current wiring discards the rejection exactly like `OverrideInstallContext`:

```go
probers := supervisor.DefaultProbers(home, supervisor.DefaultOptDir())
if appServer != "" {
	probers.Override = func() (supervisor.Install, bool) {
		return supervisor.OverrideInstallContext(ctx, appServer)
	}
}
```

Update this closure to the reason-carrying seam (or call the new reason-returning exported helper directly). Keep `OverrideInstall(path) (Install, bool)` intact for the existing Linux override tests and the real-desktop tier; add a companion such as `OverrideInstallContextReason(ctx, path) (Install, string)` and have both delegate to one implementation so `OverrideInstallContext` cannot drift.

IN-03: flag help omits the macOS forms that README already documents (`cmd/zcode-acp/main.go:125-126`, `324-325`; compare `README.md:124`). Update both help strings.

### `internal/supervisor/bundle_test.go` (create; test, file-I/O)

**Analog:** `internal/supervisor/discovery_windows_model_test.go` - the repo's pattern for testing unexported, platform-neutral rules on every OS. Copy its header exactly (lines 1-15):

```go
//nolint:testpackage // the Windows stage rules are unexported and tested in place on every platform
package supervisor

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Windows install-model contract tests (quick item 261126-2s9). The install
// stage is platform-neutral and seam-fed, so the Windows discovery rules run
// in the Linux gate; the windows-tagged suite in discovery_windows_test.go
// proves the production wiring and the real registry read.
```

`//nolint:testpackage` is required: `.golangci.yml` sets `linters.default: all`, so the `testpackage` linter is on.

**Move from `bundle_internal_test.go`** (untagged now):
- fixture helpers `macAppFixture`, `macCanonicalPath`, `writeMacApp`, `writeMacAppAt`, `writeMacInfo`, `writeMacFile` (lines 15-118);
- `TestMacAppInstall` and `assertMacAppMiss` (lines 164-292);
- add a `TestParsePlist` table (the plan's verify command names it; no parser test exists today) covering: realistic Electron plist with booleans/arrays/nested dicts, `CFBundleVersion` fallback, non-plist bytes, truncated XML, top-level non-dict (`errPlistTopLevel`), and unexpected end (`errPlistUnexpectedEnd`).

**Windows gate caveat (important).** `mise run test` also runs on the native Windows CI leg (`.github/workflows/pr-sanity.yml:107-152`). `validateBundleBinary` requires `info.Mode().Perm()&macExecMask != 0` (`bundle.go:33,184-197`), and Go reports no executable bits on Windows. Therefore every subtest that needs a *valid* bundle (valid bundle, build fallback, missing entrypoint, missing provider, missing version, non-executable binary) fails on Windows. Either:
- keep `TestMacAppInstall` in an untagged file but `t.Skip("POSIX executable bit is not observable on Windows")` when `runtime.GOOS == "windows"`, or
- move the exec-bit-dependent tests to `bundle_unix_test.go` (`//go:build !windows`).

Untagged Windows-safe tests: missing/malformed `Info.plist`, missing `CFBundleExecutable`, traversal executable, not-a-bundle, and the pure `macAppOverridePath` mapping table. The Linux gate still executes the full resolver suite either way.

**Override-spelling tests**: a pure `macAppOverridePath` table can be untagged (paths only, no filesystem); the `OverrideInstall` forms test that builds a real executable fixture must be Windows-skipped or `!windows`.

### `internal/supervisor/bundle_unix_test.go` (create; test, file-I/O)

**Analog:** build-tag convention from `internal/supervisor/e2e_unix_test.go:1` (`//go:build !windows`); timeout assertion shape from `internal/supervisor/reap_assert_test.go:19-30`.

No existing FIFO test exists in the repo. Compose the regression test for WR-03:

```go
//go:build !windows

package supervisor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestReadBundleInfoRejectsFIFO(t *testing.T) {
	fixture := writeMacApp(t) // helper from untagged bundle_test.go
	plistPath := filepath.Join(fixture.App, "Contents", "Info.plist")
	if err := os.Remove(plistPath); err != nil {
		t.Fatalf("remove Info.plist: %v", err)
	}
	if err := syscall.Mkfifo(plistPath, 0o600); err != nil {
		t.Fatalf("mkfifo Info.plist: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := readBundleInfo(context.Background(), plistPath)
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "not a regular file") {
			t.Fatalf("readBundleInfo(FIFO) error = %v, want a regular-file rejection", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("readBundleInfo blocked on a FIFO Info.plist")
	}
}
```

`writeMacApp`/`writeMacFile` live in `bundle_test.go` (same `package supervisor`), so they are visible here. Do not use `syscall.Mkfifo` in an untagged file: the Windows test leg compiles every untagged test.

### `internal/supervisor/bundle_internal_test.go` (modify; test, file-I/O)

**Analog:** itself. Keep the file `//go:build darwin` (line 1) but reduce it to genuinely Darwin-specific tests:
- `TestReadBundleInfoBinaryContext` (lines 120-142) - plutil fallback / context cancellation;
- `TestScanMacApps` (lines 144-162) - unless `scanMacApps` is moved untagged with the optional model split, in which case move this test too.

Delete the moved fixtures and `TestMacAppInstall`/`assertMacAppMiss`. Same-package helpers defined in untagged `bundle_test.go` remain visible to this Darwin-tagged file, so `TestScanMacApps` can keep using `writeMacFile` after the move.

### `internal/supervisor/discover_mac_test.go` (modify; test, file-I/O)

**Analog:** itself plus the `assertProbeOrder` helper in `internal/supervisor/discover_test.go:170-212` (Linux-tagged, so not importable - reimplement locally).

**WR-05 newest-candidate selection.** `writeMacBundleFixture` (lines 75-110) hardcodes `fixtureMacAppVersion = "4.0.0"`, and `TestMacAppDiscovery` passes two same-version candidates (lines 128-132), so newest-selection is unproven. Add a version parameter (e.g. `writeMacBundleFixtureVersion(t, app, version)`) and assert against `probeMacApp`'s selection (`discovery_darwin.go:56-58`):

```go
winner.Root == "" || compareVersions(inst.Version, winner.Version) > 0
```

Test with `4.1.0` and `4.0.0` in both candidate orders; assert `install.Root`, `install.Version`, and `mac-app` row text `"selected: mac-app version 4.1.0 ..."`.

**WR-05 fixed-row order.** Add a Darwin-local fixed list and filter candidate rows, mirroring `assertProbeOrder` (`discover_test.go:170-212`):

```go
func documentedProbeNames() []string {
	return []string{
		"override", "xdg-entry", "appimage-rank",
		"dpkg", "opt-path", "rpm", "builtin-runtime", "builtin-bundled",
	}
}
```

Darwin fixed rows are `override`, `mac-app`, `builtin-runtime`, `builtin-bundled`, with `mac-app-candidate` rows contiguous after `mac-app` and before `builtin-runtime` (the stage row is appended first at `discovery_darwin.go:41-42`). Because `discover_mac_test.go` is `package supervisor_test` and `documentedProbeNames` already exists in the Linux-tagged `package supervisor_test`, use a distinct name (`macDocumentedProbeNames`).

**WR-05 standard-location wiring.** Add a test for `macAppDirs(home)` asserting exactly `["/Applications", filepath.Join(home, "Applications")]`, and only `/Applications` when home is empty. This is why the extraction in `discovery_darwin.go` is required.

**Gap 1 regression.** Build a valid bundle in `MacApps` plus an invalid `.app` override (`Missing.app` or a `Contents` dir without `Info.plist`), run `Discover`, and assert:
- `errors.Is(err, supervisor.ErrNoInstall)`;
- the `override` row starts with `rejected override:` and contains the failing path/key (e.g. `Info.plist`);
- the returned Install is zero (the valid candidate did not replace the explicit override).

**Existing override-row test** (lines 249-278) must be updated if the seam signature changes; it currently stubs `p.Override = func() (supervisor.Install, bool)`.

### `internal/supervisor/discover_test.go` (modify; test, request-response)

**Analog:** itself. Keep the Linux override matrix (lines 1237-1445) byte-for-byte - it is the regression proof for Linux behavior.

Mechanical seam updates:
- `noHitSeams` (lines 258-267): `p.Override = func() (supervisor.Install, string, bool) { return supervisor.Install{}, "", false }`;
- `overrideProbes` (lines 1450-1466): return the new reason-carrying helper.

Recommended Linux-gate regression (mirrors gap 1 without Darwin): an invalid `.app` override plus a valid `AppDirs` tree fixture. Assert discovery fails with `ErrNoInstall`, the override row contains `rejected override:`, and the valid tree is not selected. This runs under the default Linux gate (`mise run test`, `mise.toml:37-39`).

`documentedProbeNames` (lines 42-53) and `assertProbeOrder` (lines 170-212) stay unchanged for the Linux order.

### `internal/supervisor/e2e_test.go` (modify; test, request-response)

**Analog:** itself. Only the seam stub at lines 287-293 changes if `Probers.Override` gains a reason return. No behavior change; the file is untagged and runs on Linux, macOS, and Windows.

### `internal/supervisor/discovery_windows_test.go` (modify; test, request-response)

**Analog:** itself. Update the two stubs at lines 86 and 138 to the new signature. The production-wiring check at line 44 (`if probers.Override == nil`) is unaffected.

## Shared Patterns

### Diagnostics vocabulary

**Sources:** `discovery_darwin.go:48-55` (candidate hits/misses), `discover.go:405-421` (`rejected volatile mount`, `found: ...`), `discovery_windows_model.go:52-56` and `:92-108` (`not consulted`, `not defined on this host`, `found: ...`).
**Apply to:** every new or changed probe row.

Use the existing prefixes exactly: `found:`, `miss:`, `rejected ...`, `not consulted; ...`, `selected: ...`. For the gap-1 override row use `rejected override: <reason>` so it reads like `rejected volatile mount <path>` and `miss: <app>: <reason>`.

### Reason-returning validation

**Source:** `internal/supervisor/bundle.go:63-113`.
**Apply to:** `OverrideInstallContext`/`probeOverride`, `macAppOverridePath`, and any future `.app` validation.

Validators return `(zeroValue, reason string)` and the caller must either put the reason in a `Probe.Result` or return it to the user. Never translate a non-empty reason into a plain `false` with no row (the gap-1 defect).

### Regular-file + bounded-read guard

**Sources:** `bundle.go:199-210` (`validateRegularFile`, `errMacNotRegular`), `internal/texttask/prompt.go:106-131` (stat -> `IsRegular` -> `os.Open` -> `io.LimitReader` -> size check).
**Apply to:** `readBundleInfo` for `Contents/Info.plist`; any future file read of untrusted paths.

Prefer `os.Open` + `f.Stat()` over `os.Stat` + `os.ReadFile` where TOCTOU/FIFO safety matters; the prompt chunk reader is the repo's canonical implementation.

### Platform split: untagged rules, tagged OS contact

**Sources:** `discovery_windows_model.go:1-5` + `discovery_windows.go`; `bundle.go:12-13`; `provider_platform.go:3-33`.
**Apply to:** any mac logic the Linux gate must execute.

Pure path/string/file-tree rules live in an untagged file; the real environment scan / OS tool call lives in the `//go:build darwin` file. Production gates use the existing `runtime.GOOS == goosDarwin` pattern (`bundle.go:263`, `path.go:51`).

### Test gate placement

**Sources:** `discovery_windows_model_test.go:1-15` (untagged in-package + `//nolint:testpackage`), `bundle_internal_test.go:1` (Darwin-only OS contact), `e2e_unix_test.go:1` (`!windows`), `.github/workflows/pr-sanity.yml:107-152` (Windows runs `mise run test`), `mise.toml:37-39`.
**Apply to:** `bundle_test.go`, `bundle_unix_test.go`, `discover_mac_test.go`.

Rules:
- untagged `package supervisor` for unexported platform-neutral code;
- `//go:build !windows` for `syscall.Mkfifo` and any POSIX-executable-bit assertion;
- `//go:build darwin` only for real OS contact (`plutil`, scanning standard dirs) or when the test lives in the Darwin-only `probeInstallStage`;
- every fixture under `t.TempDir()`; never read the real `/Applications` or a real ZCode install.

### Verification commands

From `12-01-PLAN.md` and `mise.toml`; the gap-closure plan should re-run the same set:

```bash
go test -race -count=1 ./internal/supervisor
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...
mise run ci
```

`mise run ci` depends on `build`, `vet`, `lint`, `test`, `test-experiments`, `secret-scan`, `check-docs` (`mise.toml:65-67`).

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `internal/supervisor/bundle_unix_test.go` (FIFO subtest) | test | file-I/O | No existing special-file/FIFO test in the repo. The guard under test has a strong analog (`texttask/prompt.go:106-131`) and the build-tag/timeout conventions come from `e2e_unix_test.go` and `reap_assert_test.go`, but the test itself is new composition. |

Everything else has an exact or role-match analog above.

## Metadata

**Analog search scope:** `internal/supervisor/`, `internal/texttask/`, `cmd/zcode-acp/`, `.github/workflows/`, `mise.toml`, `README.md`
**Files scanned:** 20 source/test files plus CI/config
**Pattern extraction date:** 2026-12-03
**Tracked-source check:** all named analog paths verified with `git ls-files`
**Open decision for planner:** whether `.app` override interception stays unconditional (current phase-12 deviation, IN-02) or is gated to Darwin. This determines whether the gap-1 regression and override-spelling tests live in untagged files (current behavior) or split into Darwin/Linux variants.

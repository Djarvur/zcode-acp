//go:build !windows

//nolint:testpackage // the bundle resolver is unexported and tested in place on every POSIX platform
package supervisor

// POSIX-only macOS bundle tests: every assertion that depends on the
// executable bit (which Windows cannot observe) or on a real CWD lives here.
// The Windows gate skips this file; bundle_test.go carries the Windows-safe
// subset.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

//nolint:funlen // the table of small rejection branches is the test's point
func TestMacAppInstall(t *testing.T) {
	t.Run("valid bundle", func(t *testing.T) {
		fixture := writeMacApp(t)

		inst, reason := macAppInstall(context.Background(), fixture.App)
		if reason != "" {
			t.Fatalf("valid app rejected: %s", reason)
		}

		root := macCanonicalPath(t, fixture.App)
		if inst.Root != root || inst.Binary != filepath.Join(root, "Contents", "MacOS", "ZCode") ||
			inst.Entrypoint != filepath.Join(root, "Contents", "Resources", "glm", "zcode.cjs") ||
			inst.Layout != layoutMacApp || inst.Version != macFixtureVersion {
			t.Fatalf("unexpected install: %+v", inst)
		}
		if inst.AppImage != "" || inst.RequiresMount() {
			t.Fatalf("a mac app must never require a mount: %+v", inst)
		}
	})

	t.Run("build version fallback", func(t *testing.T) {
		fixture := writeMacApp(t)
		writeMacInfo(t, fixture.App, "ZCode", "", "4.0.0.10870")

		inst, reason := macAppInstall(context.Background(), fixture.App)
		if reason != "" {
			t.Fatalf("build-version fallback rejected: %s", reason)
		}
		if inst.Version != "4.0.0.10870" {
			t.Fatalf("version = %q, want CFBundleVersion fallback", inst.Version)
		}
	})

	t.Run("non-executable binary", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.Chmod(fixture.Binary, 0o644); err != nil {
			t.Fatalf("chmod binary: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "not executable")
	})

	t.Run("missing entrypoint", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.Remove(fixture.Entrypoint); err != nil {
			t.Fatalf("remove entrypoint: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "zcode.cjs")
	})

	t.Run("missing bundled provider table", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.Remove(fixture.Provider); err != nil {
			t.Fatalf("remove provider: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "zcode-builtin.json")
	})

	t.Run("missing version", func(t *testing.T) {
		fixture := writeMacApp(t)
		writeMacInfo(t, fixture.App, "ZCode", "", "")

		assertMacAppMiss(t, fixture.App, "CFBundleShortVersionString")
	})
}

// TestMacAppOverrideForms pins the end-to-end override matrix: every supported
// spelling resolves to the identical validated Install, while an unsupported
// inside-bundle spelling and a missing .app are rejected with a reason.
//
//nolint:gocognit,gocyclo,cyclop,funlen // each override spelling is a separate branch
func TestMacAppOverrideForms(t *testing.T) {
	fixture := writeMacApp(t)
	canonical := macCanonicalPath(t, fixture.App)

	want, ok := OverrideInstall(fixture.App)
	if !ok {
		t.Fatal("the .app override must resolve")
	}
	if want.Layout != layoutMacApp || want.Root != canonical || want.Version != macFixtureVersion {
		t.Fatalf("app override = %+v", want)
	}

	for _, tc := range []struct {
		name string
		path string
	}{
		{"Contents", filepath.Join(fixture.App, "Contents")},
		{macSpellingExecutable, filepath.Join(fixture.App, "Contents", "MacOS", "ZCode")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := OverrideInstall(tc.path)
			if !ok {
				t.Fatalf("%s override did not resolve", tc.name)
			}
			if got != want {
				t.Fatalf("%s override = %+v, want %+v", tc.name, got, want)
			}
		})
	}

	t.Run("cwd-relative Contents", func(t *testing.T) {
		t.Chdir(fixture.App)

		got, ok := OverrideInstall("Contents")
		if !ok || got != want {
			t.Fatalf("cwd-relative Contents override = %+v ok=%v, want %+v", got, ok, want)
		}
	})

	t.Run("cwd-relative executable", func(t *testing.T) {
		t.Chdir(fixture.App)

		got, ok := OverrideInstall(filepath.Join("Contents", "MacOS", "ZCode"))
		if !ok || got != want {
			t.Fatalf("cwd-relative executable override = %+v ok=%v, want %+v", got, ok, want)
		}
	})

	t.Run("symlinked .app", func(t *testing.T) {
		link := filepath.Join(t.TempDir(), "ZCode-current.app")
		if err := os.Symlink(fixture.App, link); err != nil {
			t.Fatalf("symlink %s: %v", link, err)
		}

		got, ok := OverrideInstall(link)
		if !ok || got != want {
			t.Fatalf("symlinked app override = %+v ok=%v, want %+v", got, ok, want)
		}
	})

	t.Run("unsupported MacOS directory", func(t *testing.T) {
		dir := filepath.Join(fixture.App, "Contents", "MacOS")

		if inst, ok := OverrideInstall(dir); ok {
			t.Fatalf("the Contents/MacOS directory must not resolve: %+v", inst)
		}

		inst, reason, ok := OverrideInstallContextReason(context.Background(), dir)
		if ok {
			t.Fatalf("the Contents/MacOS directory must be rejected, got %+v", inst)
		}
		for _, wantPart := range []string{"accepted forms", "Contents/MacOS"} {
			if !strings.Contains(reason, wantPart) {
				t.Fatalf("rejection reason %q missing %q", reason, wantPart)
			}
		}
	})

	t.Run("missing .app", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "Missing.app")

		if inst, ok := OverrideInstall(missing); ok {
			t.Fatalf("a missing .app must not resolve: %+v", inst)
		}

		_, reason, ok := OverrideInstallContextReason(context.Background(), missing)
		if ok || reason == "" {
			t.Fatalf("a missing .app must report a reason, ok=%v reason=%q", ok, reason)
		}
	})
}

// TestReadBundleInfoRejectsFIFO proves a FIFO Contents/Info.plist is rejected
// as a non-regular file without blocking discovery (WR-03/T-12-05).
func TestReadBundleInfoRejectsFIFO(t *testing.T) {
	fixture := writeMacApp(t)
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

// TestMacAppNewestSelection proves the stage selects the newest valid bundle
// in both candidate orders (WR-05): 4.1.0 beats 4.0.0 by Root, Version, and
// the selected row text.
func TestMacAppNewestSelection(t *testing.T) {
	for _, order := range []string{"older first", "newer first"} {
		t.Run(order, func(t *testing.T) {
			older := writeMacAppAtVersion(t, filepath.Join(t.TempDir(), "ZCode-old.app"), "4.0.0")
			newer := writeMacAppAtVersion(t, filepath.Join(t.TempDir(), "ZCode-new.app"), "4.1.0")

			apps := []string{older.App, newer.App}
			if order == "newer first" {
				apps = []string{newer.App, older.App}
			}

			rows, winner, ok := Probers{MacApps: func() []string { return apps }}.
				probeMacApp(context.Background(), false)
			if !ok {
				t.Fatalf("a valid candidate pair must resolve: %+v", rows)
			}
			if winner.Root != macCanonicalPath(t, newer.App) || winner.Version != "4.1.0" {
				t.Fatalf("winner = %+v, want the newest 4.1.0 bundle", winner)
			}
			if len(rows) == 0 || !strings.Contains(rows[0].Result, "selected: mac-app version 4.1.0") {
				t.Fatalf("mac-app row = %+v, want the newest selection", rows)
			}
		})
	}
}

// TestMacStageRowOrder pins the stage diagnostics sequence: the mac-app row
// first, then exactly one contiguous mac-app-candidate row per candidate in
// input order, and an invalid candidate's miss row naming the failing path.
func TestMacStageRowOrder(t *testing.T) {
	invalid := writeMacApp(t)
	if err := os.Remove(invalid.Provider); err != nil {
		t.Fatalf("remove provider: %v", err)
	}
	valid := writeMacApp(t)

	apps := []string{valid.App, invalid.App}
	rows, winner, ok := Probers{MacApps: func() []string { return apps }}.
		probeMacApp(context.Background(), false)
	if !ok || winner.Root != macCanonicalPath(t, valid.App) {
		t.Fatalf("stage winner = %+v ok=%v, want the valid bundle %q", winner, ok, valid.App)
	}
	if len(rows) != len(apps)+1 {
		t.Fatalf("stage rows = %+v, want one mac-app row plus one row per candidate", rows)
	}
	if rows[0].Name != rowMacApp || !strings.Contains(rows[0].Result, "selected: mac-app") {
		t.Fatalf("first row = %+v, want the selected mac-app row", rows[0])
	}
	for i, app := range apps {
		if row := rows[i+1]; row.Name != rowMacAppCandidate || row.Query != app {
			t.Fatalf("candidate row %d = %+v, want %s for %s", i, row, rowMacAppCandidate, app)
		}
	}
	if miss := rows[2]; !strings.HasPrefix(miss.Result, "miss:") ||
		!strings.Contains(miss.Result, "zcode-builtin.json") {
		t.Fatalf("invalid candidate row = %+v, want a miss naming the provider path", miss)
	}
}

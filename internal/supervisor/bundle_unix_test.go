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
	"testing"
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

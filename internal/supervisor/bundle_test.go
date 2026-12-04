//nolint:testpackage // the bundle resolver is unexported and tested in place on every platform
package supervisor

// Platform-neutral macOS bundle contract tests (gap 2, MDISC-01/MDISC-02).
// The resolver, the Info.plist parser, and the override-path mapping are pure
// file-tree logic, so the Linux and macOS gates execute them; the Windows gate
// runs the Windows-safe subset here and skips bundle_unix_test.go (the
// POSIX-executable-bit assertions). The genuinely Darwin-only plutil/scan
// tests stay in bundle_internal_test.go.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	// macFixtureVersion is the default Info.plist short version the fixtures
	// write; the parser and resolver assertions share it.
	macFixtureVersion = "4.0.0"

	// macSpellingExecutable labels the Contents/MacOS/<exe> override spelling
	// in the mapping and forms tables.
	macSpellingExecutable = "executable"
)

// macAppFixture is a disposable app bundle tree for discovery tests.
type macAppFixture struct {
	App        string
	Binary     string
	Entrypoint string
	Provider   string
}

// macCanonicalPath mirrors production's EvalSymlinks-resolved expectations
// (macOS /var -> /private/var).
func macCanonicalPath(t *testing.T, path string) string {
	t.Helper()

	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatalf("abs %s: %v", path, err)
	}

	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return abs
	}

	return resolved
}

// writeMacApp lays down a complete ZCode.app bundle with an XML Info.plist.
func writeMacApp(t *testing.T) macAppFixture {
	t.Helper()

	return writeMacAppAt(t, filepath.Join(t.TempDir(), "ZCode.app"))
}

// writeMacAppAt lays down a complete bundle at app.
func writeMacAppAt(t *testing.T, app string) macAppFixture {
	t.Helper()

	return writeMacAppAtVersion(t, app, macFixtureVersion)
}

// writeMacAppAtVersion lays down a complete bundle at app with the given
// CFBundleShortVersionString; the build version stays the default.
func writeMacAppAtVersion(t *testing.T, app, version string) macAppFixture {
	t.Helper()

	fixture := macAppFixture{
		App:        app,
		Binary:     filepath.Join(app, "Contents", "MacOS", "ZCode"),
		Entrypoint: filepath.Join(app, "Contents", "Resources", "glm", "zcode.cjs"),
		Provider: filepath.Join(app, "Contents", "Resources", "config", "provider",
			"zcode-builtin.json"),
	}

	for _, dir := range []string{
		filepath.Dir(fixture.Binary),
		filepath.Dir(fixture.Entrypoint),
		filepath.Dir(fixture.Provider),
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	writeMacInfo(t, app, "ZCode", version, "4.0.0.10870")
	writeMacFile(t, fixture.Binary, 0o755)
	writeMacFile(t, fixture.Entrypoint, 0o644)
	writeMacFile(t, fixture.Provider, 0o644)

	return fixture
}

// writeMacInfo writes a minimal XML Info.plist.
func writeMacInfo(t *testing.T, app, executable, version, build string) {
	t.Helper()

	var body strings.Builder
	body.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	body.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" ` +
		`"http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	body.WriteString(`<plist version="1.0"><dict>` + "\n")
	body.WriteString(`<key>CFBundleIdentifier</key><string>dev.zcode.app</string>` + "\n")
	if executable != "" {
		body.WriteString(`<key>CFBundleExecutable</key><string>` + executable + `</string>` + "\n")
	}
	if version != "" {
		body.WriteString(`<key>CFBundleShortVersionString</key><string>` + version + `</string>` + "\n")
	}
	if build != "" {
		body.WriteString(`<key>CFBundleVersion</key><string>` + build + `</string>` + "\n")
	}
	body.WriteString(`</dict></plist>` + "\n")

	path := filepath.Join(app, "Contents", "Info.plist")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(body.String()), 0o644); err != nil {
		t.Fatalf("write Info.plist: %v", err)
	}
}

// writeMacFile creates a regular file with mode.
func writeMacFile(t *testing.T, path string, mode os.FileMode) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte("fixture\n"), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// assertMacAppMiss requires a rejection whose reason contains want.
func assertMacAppMiss(t *testing.T, app, want string) {
	t.Helper()

	_, reason := macAppInstall(context.Background(), app)
	if reason == "" {
		t.Fatalf("invalid app %s accepted", app)
	}
	if !strings.Contains(reason, want) {
		t.Fatalf("reason %q does not name %q", reason, want)
	}
}

// TestParsePlist pins the XML plist parser contract: a realistic Electron
// document parses its short version and executable, while non-plist bytes,
// truncated XML, a non-dict top level, and a missing value each error.
//
//nolint:funlen // the parser table's document literal is the test's point
func TestParsePlist(t *testing.T) {
	t.Run("realistic electron plist", func(t *testing.T) {
		const plist = `<?xml version="1.0" encoding="UTF-8"?>` + "\r\n" +
			`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" ` +
			`"http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\r\n" +
			`<plist version="1.0">` + "\r\n" +
			`<dict>` + "\r\n" +
			`  <key>CFBundleIdentifier</key><string>dev.zcode.app</string>` + "\r\n" +
			`  <key>CFBundleExecutable</key><string>ZCode</string>` + "\r\n" +
			`  <key>CFBundleShortVersionString</key><string>4.0.0</string>` + "\r\n" +
			`  <key>NSHighResolutionCapable</key><true/>` + "\r\n" +
			`  <key>LSMultipleInstancesProhibited</key><false/>` + "\r\n" +
			`  <key>LSArchitecturePriority</key>` + "\r\n" +
			`  <array><string>arm64</string><string>x86_64</string></array>` + "\r\n" +
			`  <key>ElectronAsarIntegrity</key>` + "\r\n" +
			`  <dict>` + "\r\n" +
			`    <key>Resources/app.asar</key>` + "\r\n" +
			`    <dict><key>algorithm</key><string>SHA256</string>` +
			`<key>hash</key><string>deadbeef</string></dict>` + "\r\n" +
			`  </dict>` + "\r\n" +
			`</dict>` + "\r\n" +
			`</plist>` + "\r\n"

		props, err := parsePlistDict([]byte(plist))
		if err != nil {
			t.Fatalf("parse realistic plist: %v", err)
		}
		if props["CFBundleExecutable"] != "ZCode" {
			t.Fatalf("CFBundleExecutable = %q, want ZCode", props["CFBundleExecutable"])
		}
		if props["CFBundleShortVersionString"] != macFixtureVersion {
			t.Fatalf("CFBundleShortVersionString = %q, want 4.0.0", props["CFBundleShortVersionString"])
		}
	})

	t.Run("non-plist bytes", func(t *testing.T) {
		if _, err := parsePlistDict([]byte("not a plist")); err == nil {
			t.Fatal("non-plist bytes must error")
		}
	})

	t.Run("truncated xml", func(t *testing.T) {
		const truncated = `<plist version="1.0"><dict><key>CFBundleExecutable</key><string>ZCode</string>`

		if _, err := parsePlistDict([]byte(truncated)); err == nil {
			t.Fatal("truncated XML must error")
		}
	})

	t.Run("top-level non-dict", func(t *testing.T) {
		const scalar = `<plist version="1.0"><string>ZCode</string></plist>`

		_, err := parsePlistDict([]byte(scalar))
		if !errors.Is(err, errPlistTopLevel) {
			t.Fatalf("parse scalar plist err = %v, want errPlistTopLevel", err)
		}
	})

	t.Run("unexpected end element", func(t *testing.T) {
		const empty = `<plist version="1.0"></plist>`

		_, err := parsePlistDict([]byte(empty))
		if !errors.Is(err, errPlistUnexpectedEnd) {
			t.Fatalf("parse empty plist err = %v, want errPlistUnexpectedEnd", err)
		}
	})
}

// assertMacOverrideMatch requires the supported-spelling mapping to app.
func assertMacOverrideMatch(t *testing.T, path, app string) {
	t.Helper()

	got, reason, matched := macAppOverridePath(path)
	if !matched || reason != "" {
		t.Fatalf("macAppOverridePath(%q) = (%q, %q, %v), want a supported match", path, got, reason, matched)
	}

	want, err := filepath.Abs(app)
	if err != nil {
		t.Fatalf("abs %s: %v", app, err)
	}
	if got != filepath.Clean(want) {
		t.Fatalf("macAppOverridePath(%q) = %q, want %q", path, got, filepath.Clean(want))
	}
}

// TestMacAppOverridePath pins the pure spelling mapping: absolute and
// CWD-relative .app/Contents/Contents-MacOS-executable forms resolve to the
// app root, an unsupported inside-bundle spelling carries a reason, and a path
// with no .app component (or an empty path) does not match.
func TestMacAppOverridePath(t *testing.T) {
	app := filepath.Join(t.TempDir(), "ZCode.app")

	for _, tc := range []struct {
		name string
		path string
	}{
		{"app", app},
		{"contents", filepath.Join(app, "Contents")},
		{macSpellingExecutable, filepath.Join(app, "Contents", "MacOS", "ZCode")},
	} {
		t.Run("absolute "+tc.name, func(t *testing.T) {
			assertMacOverrideMatch(t, tc.path, app)
		})
	}

	for _, tc := range []struct {
		name string
		path string
	}{
		{"app", "ZCode.app"},
		{"contents", filepath.Join("ZCode.app", "Contents")},
		{macSpellingExecutable, filepath.Join("ZCode.app", "Contents", "MacOS", "ZCode")},
	} {
		t.Run("cwd-relative "+tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			assertMacOverrideMatch(t, tc.path, "ZCode.app")
		})
	}

	t.Run("unsupported MacOS directory", func(t *testing.T) {
		dir := filepath.Join(app, "Contents", "MacOS")

		got, reason, matched := macAppOverridePath(dir)
		if !matched {
			t.Fatalf("the unsupported inside-bundle spelling must match, got %v", matched)
		}
		if got != "" {
			t.Fatalf("an unsupported spelling must not map to an app root: %q", got)
		}
		for _, want := range []string{dir, app, "accepted forms", "Contents/MacOS"} {
			if !strings.Contains(reason, want) {
				t.Fatalf("rejection reason %q missing %q", reason, want)
			}
		}
	})

	t.Run("unrelated path", func(t *testing.T) {
		if _, _, matched := macAppOverridePath(filepath.Join(t.TempDir(), "not-a-bundle")); matched {
			t.Fatal("a path with no .app component must not match")
		}
	})

	t.Run("empty path", func(t *testing.T) {
		if _, _, matched := macAppOverridePath(""); matched {
			t.Fatal("an empty path must not match")
		}
	})
}

// TestMacAppInstallRejections pins the Windows-safe resolver rejection arms:
// each names the failing path or key, so diagnostics stay actionable.
func TestMacAppInstallRejections(t *testing.T) {
	t.Run("missing Info.plist", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.Remove(filepath.Join(fixture.App, "Contents", "Info.plist")); err != nil {
			t.Fatalf("remove Info.plist: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "Info.plist")
	})

	t.Run("malformed Info.plist", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.WriteFile(filepath.Join(fixture.App, "Contents", "Info.plist"),
			[]byte("not a plist"), 0o644); err != nil {
			t.Fatalf("write malformed plist: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "Info.plist")
	})

	t.Run("missing executable key", func(t *testing.T) {
		fixture := writeMacApp(t)
		writeMacInfo(t, fixture.App, "", macFixtureVersion, "4.0.0.10870")

		assertMacAppMiss(t, fixture.App, "CFBundleExecutable")
	})

	t.Run("missing executable file", func(t *testing.T) {
		fixture := writeMacApp(t)
		if err := os.Remove(fixture.Binary); err != nil {
			t.Fatalf("remove binary: %v", err)
		}

		assertMacAppMiss(t, fixture.App, "bundle executable")
	})

	t.Run("executable traversal", func(t *testing.T) {
		fixture := writeMacApp(t)
		writeMacInfo(t, fixture.App, "../ZCode", macFixtureVersion, "")

		assertMacAppMiss(t, fixture.App, "escapes")
	})

	t.Run("not an app bundle", func(t *testing.T) {
		assertMacAppMiss(t, t.TempDir(), "not a .app bundle")
	})
}

// TestMacAppNamedDirectoryIsRejected pins the deliberate cross-platform .app
// interception (IN-02): a Linux-style tree in a directory literally named
// *.app is rejected as a bundle with an actionable reason, never mapped to the
// unvalidated explicit shape.
func TestMacAppNamedDirectoryIsRejected(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Bundled.app")
	writeMacFile(t, filepath.Join(root, "zcode"), 0o755)
	writeMacFile(t, filepath.Join(root, "resources", "glm", "zcode.cjs"), 0o644)

	if inst, ok := OverrideInstall(root); ok {
		t.Fatalf("an invalid .app-named tree must not resolve: %+v", inst)
	}

	_, reason, ok := OverrideInstallContextReason(context.Background(), root)
	if ok {
		t.Fatal("an invalid .app-named tree must not resolve")
	}
	if !strings.Contains(reason, "Info.plist") {
		t.Fatalf("rejection reason %q must name Info.plist", reason)
	}
}

// TestMacAppDirs pins the standard-location wiring (WR-05): /Applications plus
// $HOME/Applications, and only /Applications for an empty home.
func TestMacAppDirs(t *testing.T) {
	home := t.TempDir()

	want := []string{"/Applications", filepath.Join(home, "Applications")}
	if got := macAppDirs(home); !slices.Equal(got, want) {
		t.Fatalf("macAppDirs(%q) = %v, want %v", home, got, want)
	}

	if got := macAppDirs(""); !slices.Equal(got, []string{"/Applications"}) {
		t.Fatalf("macAppDirs(\"\") = %v, want [/Applications]", got)
	}
}

// TestScanMacApps pins the os.ReadDir scan (IN-01): ZCode-named .app dirs
// only, deduplicated across repeated dirs, and glob metacharacters in the
// scanned directory path treated literally.
func TestScanMacApps(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"ZCode.app", "ZCode Preview.app", "Other.app"} {
		if err := os.MkdirAll(filepath.Join(dir, name), 0o750); err != nil {
			t.Fatalf("mkdir %s: %v", name, err)
		}
	}
	writeMacFile(t, filepath.Join(dir, "ZCode.app", "marker"), 0o644)

	got := scanMacApps([]string{dir, dir})
	if len(got) != 2 {
		t.Fatalf("scanMacApps = %v, want two deduplicated ZCode*.app dirs", got)
	}
	for _, app := range got {
		if filepath.Base(app) == "Other.app" {
			t.Fatalf("scanMacApps selected an unrelated app: %v", got)
		}
	}

	t.Run("glob metacharacters are literal", func(t *testing.T) {
		literalDir := filepath.Join(t.TempDir(), "user[1]", "Applications")
		if err := os.MkdirAll(filepath.Join(literalDir, "ZCode.app"), 0o750); err != nil {
			t.Fatalf("mkdir literal app dir: %v", err)
		}

		if found := scanMacApps([]string{literalDir}); len(found) != 1 {
			t.Fatalf("scanMacApps(%q) = %v, want the one literal ZCode.app", literalDir, found)
		}
	})
}

//go:build darwin

package supervisor

// Darwin-only bundle tests: the plutil binary-plist fallback (the OS tool is
// contacted only on macOS) and the standard-directory scan. The platform-
// neutral resolver/parser/override tests run in the Linux gate from
// bundle_test.go; the executable-bit assertions live in bundle_unix_test.go.

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestReadBundleInfoBinaryContext proves a canceled caller context reaches the
// binary-plist fallback. The local fixture is deliberately binary so the XML
// parser cannot accept it; an already-canceled context prevents plutil launch.
func TestReadBundleInfoBinaryContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Info.plist")
	if err := os.WriteFile(path, []byte("bplist00\x00\x08"), 0o600); err != nil {
		t.Fatalf("write binary plist fixture: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	_, err := readBundleInfo(ctx, path)
	elapsed := time.Since(start)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("readBundleInfo() error = %v, want context.Canceled", err)
	}
	if elapsed > time.Second {
		t.Fatalf("readBundleInfo() took %v with an already-canceled context", elapsed)
	}
}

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
}

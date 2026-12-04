//go:build darwin

package supervisor

import (
	"context"
	"runtime"
)

// platformBinaryName is the macOS desktop executable name. An .app bundle is
// resolved through macAppInstall; this name only serves the explicit-root
// fallback for a non-bundle tree.
func platformBinaryName() string { return "ZCode" }

// probeInstallStage is the macOS install-layout stage: evaluate the standard
// ZCode*.app candidates and select the newest valid bundle. The stage rules
// live in the platform-neutral discovery_mac_model.go so the Linux gate
// executes them; this file only wires the OS contact.
func (p Probers) probeInstallStage(ctx context.Context, found bool) ([]Probe, Install, bool) {
	return p.probeMacApp(ctx, found)
}

// defaultMacApps is the production standard-location scan: /Applications plus
// $HOME/Applications, filtered to ZCode*.app directories.
func defaultMacApps(home string) func() []string {
	return func() []string {
		return scanMacApps(macAppDirs(home))
	}
}

// hostProviderPlatform is the current process's cache platform directory.
func hostProviderPlatform() string {
	return ProviderPlatformDir(runtime.GOOS, runtime.GOARCH)
}

// DefaultProbers returns the Darwin seam set: the explicit override plus the
// standard .app scan and the host runtime-provider cache.
func DefaultProbers(home, optDir string) Probers {
	return Probers{
		Override:                defaultOverride,
		MacApps:                 defaultMacApps(home),
		Home:                    home,
		OptDir:                  optDir,
		RuntimeProviderPlatform: hostProviderPlatform(),
	}
}

// builtinProviderRelForPlatform names the Darwin runtime-provider cache dir.
func builtinProviderRelForPlatform() (string, bool) {
	platform := hostProviderPlatform()
	if platform == "" {
		return "", false
	}

	return builtinProviderRoot + "/" + platform, true
}

// DefaultOptDir is empty on macOS: the Linux package layout does not exist.
func DefaultOptDir() string { return "" }

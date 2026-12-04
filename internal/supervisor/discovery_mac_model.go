// macOS install-model rules: the standard application directories, the
// ZCode*.app scan, and the candidate validation/selection stage. The stage is
// pure path/string logic over the injectable MacApps seam, which is what lets
// the Linux gate execute the macOS rules; the OS contact (the darwin plutil
// fallback in bundle.go) lives behind its runtime gate, and discovery_darwin.go
// only wires the production seam.

package supervisor

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// macOS stage diagnostics-row names and the standard-location query.
const (
	rowMacApp          = "mac-app"
	rowMacAppCandidate = "mac-app-candidate"

	queryMacApps = "/Applications/ZCode*.app + $HOME/Applications/ZCode*.app"
)

// probeMacApp evaluates /Applications and $HOME/Applications candidates,
// keeps one diagnostics row per candidate, and selects the newest valid
// bundle. An earlier override wins and the stage records that it was not
// consulted.
func (p Probers) probeMacApp(ctx context.Context, found bool) ([]Probe, Install, bool) {
	row := Probe{Name: rowMacApp, Query: queryMacApps}
	if found {
		row.Result = probeNotConsulted

		return []Probe{row}, Install{}, false
	}
	if p.MacApps == nil {
		row.Result = "macOS app seam not configured (or not a macOS host)"

		return []Probe{row}, Install{}, false
	}

	apps := dedupeStrings(p.MacApps())
	rows := make([]Probe, 0, len(apps)+1)
	rows = append(rows, row)

	var winner Install
	for _, app := range apps {
		inst, reason := macAppInstall(ctx, app)
		if reason != "" {
			rows = append(rows, Probe{Name: rowMacAppCandidate, Query: app,
				Result: "miss: " + app + ": " + reason})

			continue
		}

		rows = append(rows, Probe{Name: rowMacAppCandidate, Query: app,
			Result: "hit: mac-app version " + inst.Version + " " + inst.Root})
		if winner.Root == "" || compareVersions(inst.Version, winner.Version) > 0 {
			winner = inst
		}
	}

	if winner.Root == "" {
		if len(apps) == 0 {
			rows[0].Result = "no ZCode*.app in the standard application dirs"
		} else {
			rows[0].Result = "no valid ZCode*.app; see mac-app-candidate rows"
		}

		return rows, Install{}, false
	}

	rows[0].Result = "selected: mac-app version " + winner.Version + " " + winner.Root

	return rows, winner, true
}

// dedupeStrings preserves first-seen order.
func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))

	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}

	return out
}

// macAppDirs is the standard-location list: /Applications plus
// $HOME/Applications (omitted for an empty home). The list is separate from
// the scan so the production wiring is assertable without touching the real
// machine (WR-05).
func macAppDirs(home string) []string {
	dirs := []string{"/Applications"}
	if home != "" {
		dirs = append(dirs, filepath.Join(home, "Applications"))
	}

	return dirs
}

// scanMacApps finds ZCode*.app bundles in the given application dirs. It uses
// os.ReadDir, never filepath.Glob, so a home path containing glob
// metacharacters ([ ] * ?) is scanned literally (IN-01).
func scanMacApps(dirs []string) []string {
	seen := make(map[string]struct{})
	apps := make([]string, 0, len(dirs))

	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			name := entry.Name()
			if !strings.HasPrefix(name, "ZCode") || !strings.HasSuffix(name, ".app") {
				continue
			}

			path := filepath.Join(dir, name)
			if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
				continue
			}
			if _, ok := seen[path]; ok {
				continue
			}

			seen[path] = struct{}{}
			apps = append(apps, path)
		}
	}

	return apps
}

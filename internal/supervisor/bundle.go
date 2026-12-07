// macOS ZCode Desktop bundle resolution (Phase 12, MDISC-01/MDISC-02).
//
// The desktop build keeps the same Electron spawn contract as the Linux
// layouts — an Electron binary plus resources/glm/zcode.cjs — but packages it
// as an app bundle:
//
//	ZCode.app/Contents/MacOS/ZCode
//	ZCode.app/Contents/Resources/glm/zcode.cjs
//	ZCode.app/Contents/Resources/config/provider/zcode-builtin.json
//	ZCode.app/Contents/Info.plist
//
// This file is intentionally platform-neutral: the Linux and macOS gates
// execute the resolver tests (bundle_test.go, bundle_unix_test.go), while the
// Windows gate runs the Windows-safe untagged subset and skips the !windows
// file. Only the plutil fallback and the standard-directory scan are gated to
// darwin.

package supervisor

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// macExecMask is the executable-bit mask a bundle binary must carry.
	macExecMask = 0o111

	// layoutMacApp marks an Install resolved from a macOS .app bundle.
	layoutMacApp = "mac-app"

	appContentsDir   = "Contents"
	appInfoPlist     = "Info.plist"
	appMacOSDir      = "MacOS"
	appResourcesDir  = "Resources"
	appEntrypointRel = "glm/zcode.cjs"
	appProviderDir   = "config/provider"
	appExecutableKey = "CFBundleExecutable"
	appVersionKey    = "CFBundleShortVersionString"
	appBuildKey      = "CFBundleVersion"

	// plistConversionTimeout bounds the OS converter even when the caller's
	// context has no deadline. Caller cancellation still shortens this window.
	plistConversionTimeout = 5 * time.Second

	// maxInfoPlistBytes bounds the Info.plist read: an Info.plist is bundle
	// metadata, never a multi-megabyte payload, so a larger file is rejected
	// before plutil could see it (T-12-05).
	maxInfoPlistBytes = 4 << 20

	plistKindDict   = "dict"
	plistKindString = "string"
	plistKindArray  = "array"
)

var (
	errMacNotRegular      = errors.New("not a regular file")
	errPlistTopLevel      = errors.New("top-level plist value is not a dict")
	errPlistUnexpectedEnd = errors.New("unexpected end element while reading a value")
	errInfoPlistTooLarge  = errors.New("bundle Info.plist exceeds the size cap")
)

// macAppInstall validates a macOS .app bundle and returns the Install consumed
// by SpawnArgv. A non-empty reason is the actionable miss for diagnostics; the
// Install is zero in that case. The root is EvalSymlinks-resolved so spawn and
// the builtin revision both see the same path.
func macAppInstall(ctx context.Context, appPath string) (inst Install, reason string) {
	root, reason := resolveMacAppRoot(appPath)
	if reason != "" {
		return Install{}, reason
	}

	contents := filepath.Join(root, appContentsDir)
	plistPath := filepath.Join(contents, appInfoPlist)

	props, reason := readBundleProps(ctx, plistPath)
	if reason != "" {
		return Install{}, reason
	}

	executable, reason := bundleExecutable(props, plistPath)
	if reason != "" {
		return Install{}, reason
	}

	binary := filepath.Join(contents, appMacOSDir, executable)
	if reason := validateBundleBinary(binary); reason != "" {
		return Install{}, reason
	}

	entrypoint := filepath.Join(contents, appResourcesDir, filepath.FromSlash(appEntrypointRel))
	if reason := validateRegularFile(entrypoint); reason != "" {
		return Install{}, reason
	}

	builtin := macBundledBuiltinPath(root)
	if reason := validateRegularFile(builtin); reason != "" {
		return Install{}, reason
	}

	version, reason := bundleVersion(props, plistPath)
	if reason != "" {
		return Install{}, reason
	}

	return Install{
		Root:       root,
		Binary:     binary,
		Entrypoint: entrypoint,
		Layout:     layoutMacApp,
		Version:    version,
	}, ""
}

// resolveMacAppRoot validates the app directory and returns its resolved path.
func resolveMacAppRoot(appPath string) (root, reason string) {
	if strings.TrimSpace(appPath) == "" {
		return "", "empty app path"
	}

	resolved, err := filepath.EvalSymlinks(appPath)
	if err != nil {
		return "", fmt.Sprintf("%s is not a readable app bundle: %v", appPath, err)
	}

	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", fmt.Sprintf("resolve %s: %v", appPath, err)
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Sprintf("stat %s: %v", resolved, err)
	}
	if !info.IsDir() {
		return "", resolved + " is not an app bundle directory"
	}
	if !strings.HasSuffix(filepath.Base(resolved), ".app") {
		return "", resolved + " is not a .app bundle"
	}

	return resolved, ""
}

// readBundleProps reads the Info.plist keys and renders a miss reason.
func readBundleProps(ctx context.Context, plistPath string) (props map[string]string, reason string) {
	props, err := readBundleInfo(ctx, plistPath)
	if err != nil {
		return nil, fmt.Sprintf("read %s: %v", plistPath, err)
	}

	return props, ""
}

// bundleExecutable extracts CFBundleExecutable and rejects path escapes.
func bundleExecutable(props map[string]string, plistPath string) (executable, reason string) {
	executable = strings.TrimSpace(props[appExecutableKey])
	if executable == "" {
		return "", plistPath + " has no " + appExecutableKey
	}
	if executable != filepath.Base(executable) || executable == "." || executable == ".." ||
		strings.ContainsAny(executable, `/\`) {
		return "", fmt.Sprintf("%s value %q escapes %s/%s", appExecutableKey, executable,
			appContentsDir, appMacOSDir)
	}

	return executable, ""
}

// bundleVersion reads the short version, falling back to CFBundleVersion.
func bundleVersion(props map[string]string, plistPath string) (version, reason string) {
	version = strings.TrimSpace(props[appVersionKey])
	if version == "" {
		version = strings.TrimSpace(props[appBuildKey])
	}
	if version == "" {
		return "", plistPath + " has no " + appVersionKey + " or " + appBuildKey
	}

	return version, ""
}

// validateBundleBinary requires a regular executable file.
func validateBundleBinary(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("missing bundle executable %s: %v", path, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Sprintf("bundle executable %s: %v", path, errMacNotRegular)
	}
	if info.Mode().Perm()&macExecMask == 0 {
		return path + " is not executable"
	}

	return ""
}

// validateRegularFile refuses a missing, directory, or non-regular path.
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

// macBundledBuiltinPath is the provider table shipped inside the app bundle.
func macBundledBuiltinPath(appRoot string) string {
	return filepath.Join(appRoot, appContentsDir, appResourcesDir,
		filepath.FromSlash(appProviderDir), builtinFileName)
}

// macOverrideForms names the accepted macOS override spellings in rejection
// reasons, so the user learns the supported shapes from the diagnostics row.
const macOverrideForms = "the .app itself, its Contents directory, or its Contents/MacOS/<executable>"

// macAppOverridePath recognizes the three supported macOS override spellings:
// the .app itself, its Contents directory, and its Contents/MacOS/<exe> file.
// The path is absolutized and cleaned first, so CWD-relative spellings resolve
// from inside the bundle. Each supported shape maps to the app root; a path
// inside a bundle that is not one of those shapes is matched=true with a
// rejection reason naming the enclosing bundle and the accepted forms (never a
// spawnable Install with a wrong Entrypoint); matched=false means no .app
// component is involved, so the Linux override branches stay in charge.
func macAppOverridePath(path string) (appPath, reason string, matched bool) {
	if strings.TrimSpace(path) == "" {
		return "", "", false
	}

	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", false
	}

	clean := filepath.Clean(abs)
	base := filepath.Base(clean)
	if strings.HasSuffix(base, ".app") {
		return clean, "", true
	}

	if base == appContentsDir {
		app := filepath.Dir(clean)
		if strings.HasSuffix(filepath.Base(app), ".app") {
			return app, "", true
		}
	} else if filepath.Base(filepath.Dir(clean)) == appMacOSDir {
		contents := filepath.Dir(filepath.Dir(clean))
		app := filepath.Dir(contents)
		if filepath.Base(contents) == appContentsDir && strings.HasSuffix(filepath.Base(app), ".app") {
			return app, "", true
		}
	}

	if app := enclosingMacApp(clean); app != "" {
		return "", fmt.Sprintf(
			"%s is inside the app bundle %s but is not a supported override spelling; accepted forms: %s",
			clean, app, macOverrideForms), true
	}

	return "", "", false
}

// enclosingMacApp returns the nearest ancestor of path (inclusive) whose name
// ends in .app, or "" when the path is not inside a bundle. path must be
// absolute and cleaned.
func enclosingMacApp(path string) string {
	for dir := path; ; dir = filepath.Dir(dir) {
		if strings.HasSuffix(filepath.Base(dir), ".app") {
			return dir
		}
		if parent := filepath.Dir(dir); parent == dir {
			return ""
		}
	}
}

// readRegularFileBounded stats before opening, re-checks the opened descriptor,
// and caps the read. A special file (FIFO, device) can never block discovery:
// os.ReadFile on a FIFO waits for a writer forever, so a non-regular file is
// rejected before any open (WR-03/T-12-05). The stat-before-open plus
// re-check is the repo's bounded-read guard (internal/texttask/prompt.go).
func readRegularFileBounded(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errMacNotRegular)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	defer func() { _ = file.Close() }()

	opened, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	if !opened.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: %w", path, errMacNotRegular)
	}

	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: %w (%d bytes max)", path, errInfoPlistTooLarge, limit)
	}

	return data, nil
}

// readBundleInfo reads the string-valued keys of an Info.plist. XML plists are
// parsed in-process; a binary plist is converted with the macOS plutil tool
// when available. Tests use XML fixtures and never invoke plutil.
func readBundleInfo(ctx context.Context, path string) (map[string]string, error) {
	data, err := readRegularFileBounded(path, maxInfoPlistBytes)
	if err != nil {
		return nil, err
	}

	props, parseErr := parsePlistDict(data)
	if parseErr == nil {
		return props, nil
	}

	if runtime.GOOS == goosDarwin {
		args := []string{"-convert", "xml1", "-o", "-", path}
		conversionCtx, cancel := context.WithTimeout(ctx, plistConversionTimeout)
		out, convErr := exec.CommandContext(conversionCtx, "/usr/bin/plutil", args...).Output()
		conversionErr := errors.Join(convErr, conversionCtx.Err())
		cancel()
		if convErr == nil {
			if converted, err := parsePlistDict(out); err == nil {
				return converted, nil
			}
		}
		if conversionErr != nil {
			return nil, errors.Join(
				fmt.Errorf("parse Info.plist: %w", parseErr),
				fmt.Errorf("convert binary Info.plist with /usr/bin/plutil: %w", conversionErr),
			)
		}
	}

	return nil, fmt.Errorf("parse Info.plist: %w", parseErr)
}

// plistValue is the subset of plist values bundle metadata needs.
type plistValue struct {
	kind string
	text string
	dict map[string]plistValue
}

// parsePlistDict extracts the top-level dict's string values from an XML plist.
func parsePlistDict(data []byte) (map[string]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))

	for {
		tok, err := nextPlistToken(dec)
		if err != nil {
			return nil, err
		}

		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local != "plist" {
			if err := skipPlistElement(dec, start); err != nil {
				return nil, err
			}

			continue
		}

		value, err := parsePlistValue(dec)
		if err != nil {
			return nil, err
		}
		if value.kind != plistKindDict {
			return nil, errPlistTopLevel
		}

		props := make(map[string]string, len(value.dict))
		for key, item := range value.dict {
			if item.kind == plistKindString {
				props[key] = item.text
			}
		}

		return props, nil
	}
}

// parsePlistValue reads the next value element.
func parsePlistValue(dec *xml.Decoder) (plistValue, error) {
	for {
		tok, err := nextPlistToken(dec)
		if err != nil {
			return plistValue{}, err
		}

		switch typed := tok.(type) {
		case xml.StartElement:
			return parsePlistElement(dec, typed)
		case xml.EndElement:
			return plistValue{}, fmt.Errorf("%w: </%s>", errPlistUnexpectedEnd, typed.Name.Local)
		}
	}
}

// parsePlistElement parses one already-opened plist element.
func parsePlistElement(dec *xml.Decoder, start xml.StartElement) (plistValue, error) {
	switch start.Name.Local {
	case plistKindDict:
		return parsePlistDictElement(dec)
	case plistKindArray:
		return parsePlistArray(dec)
	case "string", "integer", "real", "date", "data", "key":
		text, err := decodePlistText(dec, start)
		if err != nil {
			return plistValue{}, err
		}

		return plistValue{kind: plistKindString, text: text}, nil
	case "true", "false":
		if err := skipPlistElement(dec, start); err != nil {
			return plistValue{}, err
		}

		return plistValue{kind: start.Name.Local}, nil
	default:
		if err := skipPlistElement(dec, start); err != nil {
			return plistValue{}, err
		}

		return plistValue{kind: "other"}, nil
	}
}

// parsePlistDictElement parses a dict's key/value pairs.
func parsePlistDictElement(dec *xml.Decoder) (plistValue, error) {
	dict := make(map[string]plistValue)
	var key string

	for {
		tok, err := nextPlistToken(dec)
		if err != nil {
			return plistValue{}, err
		}

		switch typed := tok.(type) {
		case xml.StartElement:
			if typed.Name.Local == "key" {
				key, err = decodePlistText(dec, typed)
				if err != nil {
					return plistValue{}, err
				}

				continue
			}
			if key == "" {
				if err := skipPlistElement(dec, typed); err != nil {
					return plistValue{}, err
				}

				continue
			}

			value, err := parsePlistElement(dec, typed)
			if err != nil {
				return plistValue{}, err
			}
			dict[key] = value
			key = ""
		case xml.EndElement:
			if typed.Name.Local == plistKindDict {
				return plistValue{kind: plistKindDict, dict: dict}, nil
			}
		}
	}
}

// parsePlistArray parses array elements (values are accepted and discarded).
func parsePlistArray(dec *xml.Decoder) (plistValue, error) {
	for {
		tok, err := nextPlistToken(dec)
		if err != nil {
			return plistValue{}, err
		}

		switch typed := tok.(type) {
		case xml.StartElement:
			if _, err := parsePlistElement(dec, typed); err != nil {
				return plistValue{}, err
			}
		case xml.EndElement:
			if typed.Name.Local == plistKindArray {
				return plistValue{kind: plistKindArray}, nil
			}
		}
	}
}

// nextPlistToken reads one decoder token and wraps its error.
func nextPlistToken(dec *xml.Decoder) (xml.Token, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("read plist token: %w", err)
	}

	return tok, nil
}

// skipPlistElement skips the current element subtree.
func skipPlistElement(dec *xml.Decoder, start xml.StartElement) error {
	if err := dec.Skip(); err != nil {
		return fmt.Errorf("skip plist element %s: %w", start.Name.Local, err)
	}

	return nil
}

// decodePlistText decodes a text-only element.
func decodePlistText(dec *xml.Decoder, start xml.StartElement) (string, error) {
	var text string
	if err := dec.DecodeElement(&text, &start); err != nil {
		return "", fmt.Errorf("decode plist element %s: %w", start.Name.Local, err)
	}

	return text, nil
}

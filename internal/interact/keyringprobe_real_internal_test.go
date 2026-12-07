//go:build darwin

package interact

// Real-Keychain classification locks (Phase 14 MAUTH-03).
//
// The missing arm closes the external-service assumption the synthetic suite
// cannot: that the real /usr/bin/security emits text the production marker
// list matches. The locked arm closes the other half — that a locked keychain
// never hangs the caller and always yields an actionable error, whether
// security answers a locked marker (non-interactive context) or blocks on an
// unlock prompt until the probe's own bound fires (GUI-capable session).
//
// Hermeticity: the lookups target a throwaway keychain created under
// t.TempDir() and pass it explicitly as the command's trailing keychain
// argument. The user's login keychain is never queried, locked, or modified —
// only the temp keychain joins the search list while it exists, and
// delete-keychain removes it again.
//
// The locked arm is environment-gated: a GUI session can raise an unlock
// dialog, so it runs on CI or when ZCODE_ACP_REAL_KEYCHAIN=1 explicitly opts
// in. The missing arm is safe anywhere — an unlocked keychain answers
// immediately.

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// Throwaway keychain password and item value — not credentials.
	realKeychainPassword = "zcode-uat-throwaway-keychain"
	realKeychainAccount  = "zcode-uat-real-account"
	realKeychainValue    = "not-a-credential"
	realKeychainTimeout  = 30 * time.Second
)

// realKeychainLoader points the production lookup at an isolated keychain: the
// argv is the production contract plus the explicit trailing keychain path.
type realKeychainLoader struct {
	keychain string
	account  string
}

// LookupCommand returns the production lookup argv targeted at the temp
// keychain.
func (l realKeychainLoader) LookupCommand() (argv, env []string, err error) {
	return []string{
		DefaultSecurityBin, "find-generic-password",
		"-s", credentialKeyringService,
		"-a", l.account,
		"-w", l.keychain,
	}, nil, nil
}

// realKeychainProber builds the production classifier over the isolated loader.
func realKeychainProber(loader keyLookupCommander) *keyringProber {
	return &keyringProber{
		bin:           DefaultSecurityBin,
		loader:        loader,
		lookPath:      exec.LookPath,
		exec:          defaultKeyringProbeExec,
		timeout:       KeyringProbeTimeout,
		lockedMarkers: keychainLockedMarkers(),
	}
}

// securityRun runs one security invocation and returns its captured streams.
// A context timeout is a test failure — it means an interactive prompt blocked
// a non-interactive lookup.
func securityRun(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), realKeychainTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, DefaultSecurityBin, args...)

	var out, errBuf strings.Builder

	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	err = cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("security %v did not return within %s — an interactive unlock prompt is the likely cause",
			args, realKeychainTimeout)
	}

	return out.String(), errBuf.String(), err
}

// securityMust runs a setup command and fails the test on a non-zero exit.
func securityMust(t *testing.T, args ...string) {
	t.Helper()

	if _, stderr, err := securityRun(t, args...); err != nil {
		t.Fatalf("security %v: %v (%q)", args, err, stderr)
	}
}

// newRealKeychain creates a throwaway keychain holding one generic-password
// item and registers its teardown.
func newRealKeychain(t *testing.T) string {
	t.Helper()

	keychain := filepath.Join(t.TempDir(), "zcode-uat.keychain-db")
	securityMust(t, "create-keychain", "-p", realKeychainPassword, keychain)
	// Pin the unlocked precondition explicitly instead of trusting
	// create-keychain's post-create state; the locked arm relies on it for its
	// harness self-check.
	securityMust(t, "unlock-keychain", "-p", realKeychainPassword, keychain)
	t.Cleanup(func() {
		_ = exec.CommandContext(context.Background(), DefaultSecurityBin, "delete-keychain", keychain).Run()
	})

	securityMust(t, "add-generic-password",
		"-a", realKeychainAccount, "-s", credentialKeyringService,
		"-w", realKeychainValue, keychain)

	return keychain
}

// TestKeychainProbeRealMissingItem locks the no-entry arm against the REAL
// security stderr for an item that does not exist.
func TestKeychainProbeRealMissingItem(t *testing.T) {
	if _, err := os.Stat(DefaultSecurityBin); err != nil {
		t.Skipf("%s is unavailable: %v", DefaultSecurityBin, err)
	}

	keychain := newRealKeychain(t)
	loader := realKeychainLoader{keychain: keychain, account: "zcode-uat-no-such-account"}

	argv, _, err := loader.LookupCommand()
	if err != nil {
		t.Fatalf("LookupCommand: %v", err)
	}

	_, stderr, execErr := securityRun(t, argv[1:]...)
	if execErr == nil {
		t.Fatalf("real security answered a missing item with exit 0 (stderr %q)", stderr)
	}

	if !strings.Contains(stderr, "could not be found") {
		t.Fatalf("real missing-item stderr = %q, want the item-not-found wording the classifier relies on", stderr)
	}

	class, probeErr := realKeychainProber(loader).classify(context.Background())
	if class != probeClassNoEntry || !errors.Is(probeErr, ErrKeychainNoEntry) {
		t.Fatalf("classify = (%q, %v), want (%q, ErrKeychainNoEntry)", class, probeErr, probeClassNoEntry)
	}

	if strings.Contains(probeErr.Error(), "security:") {
		t.Fatalf("probe error echoes raw security stderr: %v", probeErr)
	}
}

// TestKeychainProbeRealLocked locks the locked-keychain behavior against the
// REAL security tool: the marker arm when it cannot prompt, or the bounded,
// actionable timeout arm when an unlock prompt blocks the lookup.
func TestKeychainProbeRealLocked(t *testing.T) {
	if os.Getenv("CI") == "" && os.Getenv("ZCODE_ACP_REAL_KEYCHAIN") != "1" {
		t.Skip("locked-keychain lookup can raise a GUI unlock prompt; runs on CI or with ZCODE_ACP_REAL_KEYCHAIN=1")
	}

	if _, err := os.Stat(DefaultSecurityBin); err != nil {
		t.Skipf("%s is unavailable: %v", DefaultSecurityBin, err)
	}

	keychain := newRealKeychain(t)
	loader := realKeychainLoader{keychain: keychain, account: realKeychainAccount}

	// Prove the harness itself: the same lookup is readable while unlocked.
	class, err := realKeychainProber(loader).classify(context.Background())
	if class != probeClassOK || err != nil {
		t.Fatalf("unlocked classify = (%q, %v), want (%q, nil) — the test harness cannot read its own item",
			class, err, probeClassOK)
	}

	securityMust(t, "lock-keychain", keychain)
	t.Cleanup(func() {
		_ = exec.CommandContext(context.Background(),
			DefaultSecurityBin, "unlock-keychain", "-p", realKeychainPassword, keychain).Run()
	})

	// A locked keychain has two production-valid outcomes. In a prompt-capable
	// session the lookup BLOCKS on the unlock dialog, so the probe's own bound
	// turns it into the timeout arm; in a non-interactive context security
	// answers the locked marker immediately. Both must stay actionable — that
	// is the requirement this subtest locks (WR-04).
	started := time.Now()
	class, probeErr := realKeychainProber(loader).classify(context.Background())
	elapsed := time.Since(started)

	switch {
	case errors.Is(probeErr, ErrKeychainLocked):
		if class != probeClassLocked {
			t.Fatalf("locked classify = (%q, %v), want class %q", class, probeErr, probeClassLocked)
		}
	case errors.Is(probeErr, ErrKeychainLookupTimeout):
		if class != probeClassTimeout {
			t.Fatalf("timeout classify = (%q, %v), want class %q", class, probeErr, probeClassTimeout)
		}
	default:
		t.Fatalf("classify = (%q, %v), want ErrKeychainLocked or ErrKeychainLookupTimeout", class, probeErr)
	}

	if elapsed > KeyringProbeTimeout+10*time.Second {
		t.Fatalf("locked lookup took %s, want it bounded by %s", elapsed, KeyringProbeTimeout)
	}

	if !strings.Contains(probeErr.Error(), "unlock the login keychain and retry") {
		t.Fatalf("locked error is not actionable (no unlock hint): %v", probeErr)
	}

	if strings.Contains(probeErr.Error(), "security:") {
		t.Fatalf("probe error echoes raw security stderr: %v", probeErr)
	}
}

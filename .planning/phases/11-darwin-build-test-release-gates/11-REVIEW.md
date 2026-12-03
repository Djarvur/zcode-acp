---
phase: 11-darwin-build-test-release-gates
reviewed: 2026-12-03T18:57:42Z
depth: standard
files_reviewed: 14
files_reviewed_list:
  - .github/workflows/pr-sanity.yml
  - .github/workflows/release.yml
  - .goreleaser.yaml
  - cmd/verify-release/main.go
  - cmd/verify-release/main_test.go
  - cmd/zcode-acp/main.go
  - cmd/zcode-acp/main_test.go
  - experiments/portability.test.mjs
  - experiments/release.test.mjs
  - internal/supervisor/mount.go
  - internal/supervisor/mount_darwin.go
  - internal/supervisor/statfs_type_linux.go
  - mise.toml
  - scripts/check-mise-tool-versions.mjs
findings:
  critical: 1
  warning: 1
  info: 1
  total: 3
  necessity: 0
status: issues_found
---

# Phase 11: Code Review Report

**Reviewed:** 2026-12-03T18:57:42Z
**Depth:** standard
**Files Reviewed:** 14
**Status:** issues_found

## Summary

This review replaces the previous `status: clean` manual review, which predates
commit `df0620d` (the multi-platform release expansion). It re-reviews the
post-`df0620d` surface: the GoReleaser config, the rewritten
`cmd/verify-release` verifier and its tests, the release/snapshot workflow, the
PR cross-build job, the Node static-contract suites, the `mise.toml` gate
wiring, and the persisted binary versions.

Scope substitutions (the request listed three paths that do not exist at
`df0620d` or later):

- `cmd/verify-darwin-release/main.go` and `main_test.go` were renamed/replaced
  by `cmd/verify-release/main.go` and `cmd/verify-release/main_test.go` in
  `df0620d`. Both current files were reviewed.
- `internal/supervisor/statfs_type_darwin.go` is absent from the tree. It is not
  present in the phase's reachable commits either (`git log --all` and
  `git ls-tree` over `6ed80d4`, `5863cc3`, `6259266`, `df0620d`). The prior
  review's "defaultStatfs normalizes Darwin `uint32` and Linux `int64`"
  property is stale: `internal/supervisor/mount.go` is `//go:build linux`, so
  only `statfs_type_linux.go` exists and Darwin never compiles the statfs seam.
  Cross-builds confirm the platform split is sound. That prior claim was
  replaced here, not preserved.

Other confirmed prior properties still hold: detached fixtures use
`SysProcAttr{Setsid: true}` with no `setsid` invocation; archives are
binary-only, checksum-verified, privately staged, and reject unexpected
members/symlinks; `GITHUB_TOKEN` and `contents: write` are confined to the
tag-publish job; the Linux required check names are unchanged.

Evidence gathered this review: `go test ./cmd/verify-release` passes; the Node
suite passes (47 pass, 1 guarded skip); `go build ./...` plus all five
`CGO_ENABLED=0` cross-builds pass; the current verifier passes the real
`dist/` snapshot (six archives); and a synthetic `dist/` built from six
**unstamped** `go build` binaries also passes with exit 0 — the basis of
CR-01.

Residuals (no action requested): the publish job rebuilds and publishes a fresh
build rather than the exact bytes verified in the snapshot job; this is
plan-sanctioned (`needs: snapshot`) but means published artifacts never pass
through the verifier. Hosted-runner labels (`macos-15-intel`, `macos-latest`
architecture) and `workflow_dispatch` behavior remain external observations; the
renamed `darwin-cross-build` job is not marked as a required context in the
workflow, so no required-check name is knowingly broken.

## Narrative Findings (AI reviewer)

### Critical Issues

### CR-01: Version-stamp verification is vacuous — unstamped binaries pass the release gate

**File:** `cmd/verify-release/main.go:444-455` (call site `:375-377`; marker `:36`), with `cmd/zcode-acp/main.go:46`
**Classification:** BLOCKER

**Issue:** `verifyVersionStamp` asserts only that the byte sequence
`18.1.9+zacp.` occurs anywhere in the extracted binary:

```go
if !bytes.Contains(data, []byte(versionStampPrefix)) {
    return failf("binary does not carry the %s version stamp", versionStampPrefix)
}
```

The source default version is `var version = "18.1.9+zacp.0"`
(`cmd/zcode-acp/main.go:46`), so every ordinary `go build` already embeds the
exact marker, independent of GoReleaser's
`-X main.version=18.1.9+zacp.{{ .Version }}` ldflags. The check therefore
passes for binaries that carry no release stamp at all, and it never compares
the embedded stamp to the release version encoded in the archive basename.

Proven end to end: a plain `go build ./cmd/zcode-acp` prints
`zcode-acp 18.1.9+zacp.0`; a synthetic `dist/` containing six such unstamped
archives (named `zcode-acp_1.0.0_<os>_<arch>.*`) exits 0 with
`PASS … version stamp 18.1.9+zacp.`. The existing negative test
(`cmd/verify-release/main_test.go:537-558`) only exercises a wrong-delimiter
marker (`18.1.9+zacpX`), not the source-default marker, so the hole is
uncovered.

**Impact:** MBLD-03's "18.1.9+zacp. version stamp" release assertion is
vacuous at the binary level. If the ldflags silently stop applying (renamed
variable, dropped/broken `ldflags`, GoReleaser behavior change), the snapshot
job still goes green and the release publishes `18.1.9+zacp.0` while the
README promises `18.1.9+zacp.<release>`. The static `.goreleaser.yaml` text
assertion in `experiments/release.test.mjs` narrows the window but cannot
replace the binary check.

**Fix:** Derive the release version from the verified archive basename and
require the exact stamp, then add the missing regression test:

```go
// verifyArchive, after the architecture check:
version, err := versionFromArchiveName(filepath.Base(archivePath), spec)
if err != nil {
    return err
}
if err := verifyVersionStamp(binaryPath, version); err != nil {
    return err
}

func verifyVersionStamp(binary, releaseVersion string) error {
    data, err := os.ReadFile(binary)
    if err != nil {
        return fmt.Errorf("%w: read extracted binary: %w", errVerify, err)
    }
    want := versionStampPrefix + releaseVersion // e.g. 18.1.9+zacp.1.0.0
    if !bytes.Contains(data, []byte(want)) {
        return failf("binary does not carry the %s version stamp", want)
    }
    return nil
}
```

`versionFromArchiveName` strips `zcode-acp_` and the `_<label><extension>`
suffix from the basename; for the real snapshot this yields
`0.23.0-SNAPSHOT-6259266`, matching the binary's actual stamp
`18.1.9+zacp.0.23.0-SNAPSHOT-6259266`. Add a test that archives fixture content
containing only the source default `18.1.9+zacp.0` under a `1.0.0` archive name
and expects rejection.

### Warnings

### WR-01: PR gate claims five CGO-free cross-builds but runs four — linux/amd64 is untested

**File:** `.github/workflows/pr-sanity.yml:16-18,257-267`; mirrored in `experiments/portability.test.mjs:308-350`
**Classification:** WARNING

**Issue:** The workflow header now claims the cross-build job runs "literal
CGO-free cross-builds for all five non-universal release targets (linux
amd64/arm64, darwin amd64/arm64, windows/amd64)", and commit `df0620d`'s
message claims "all five CGO-free cross-builds on PRs". The job only defines
four steps — `linux/arm64`, `darwin/arm64`, `darwin/amd64`, `windows/amd64`.
`linux/amd64` is compiled only by the host `sanity` job's `go build ./...` with
CGO enabled, so the `CGO_ENABLED=0` compile path used by the linux/amd64
release build is not gated on pull requests. The static test
`"cross-build checks tool pins and the GoReleaser config before all five
CGO-free targets"` asserts exactly the same four targets, so it locks the gap
in rather than detecting it.

**Fix:** Add the fifth literal step (and the matching test entry/order item),
or, if omission is deliberate, correct the header comment and the test name —
the commit message cannot be amended after the fact, so adding the step is the
only way to satisfy the stated contract:

```yaml
      - name: Cross-build linux/amd64
        run: mise exec -- env CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...
```

and in `experiments/portability.test.mjs`, prepend
`["Cross-build linux/amd64", "linux", "amd64"]` to `targets` and
`"      - name: Cross-build linux/amd64"` to the ordered list.

### Info

### IN-01: Dead symlink branch in resolveDist

**File:** `cmd/verify-release/main.go:155-166`
**Issue:** The directory is inspected with `os.Lstat`, so a symlink never
satisfies `info.IsDir()`. The explicit
`if info.Mode()&os.ModeSymlink != 0` branch (lines 161-163) is therefore
unreachable in a way that changes behavior: the following `!info.IsDir()`
branch would return the identical error string for the same input. The check
adds a branch without adding a defense (category: dead code, not necessity).
**Fix:**

```go
info, err := os.Lstat(dist)
if err != nil || !info.IsDir() {
    return "", failf("dist path is not a non-symlink directory: %s", dist)
}
```

---

_Reviewed: 2026-12-03T18:57:42Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

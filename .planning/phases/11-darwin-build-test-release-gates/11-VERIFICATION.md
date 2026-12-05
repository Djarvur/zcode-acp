---
phase: 11-darwin-build-test-release-gates
verified: 2026-12-05T08:17:34Z
status: passed
score: 32/32 must-haves verified
covered_files:
  - ".github/workflows/pr-sanity.yml"
  - ".github/workflows/release.yml"
  - ".gitignore"
  - ".goreleaser.yaml"
  - ".planning/phases/11-darwin-build-test-release-gates/11-01-PLAN.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-01-SUMMARY.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-02-PLAN.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-02-SUMMARY.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-03-PLAN.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-03-SUMMARY.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-04-PLAN.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-04-SUMMARY.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-05-PLAN.md"
  - ".planning/phases/11-darwin-build-test-release-gates/11-05-SUMMARY.md"
  - "cmd/check-docs/main.go"
  - "cmd/check-docs/main_test.go"
  - "cmd/scan-secrets/main.go"
  - "cmd/scan-secrets/main_test.go"
  - "cmd/verify-release/main.go"
  - "cmd/verify-release/main_test.go"
  - "cmd/zcode-acp/main.go"
  - "cmd/zcode-acp/main_test.go"
  - "experiments/portability.test.mjs"
  - "experiments/release.test.mjs"
  - "experiments/tool-versions.test.mjs"
  - "internal/supervisor/bundle.go"
  - "internal/supervisor/bundle_internal_test.go"
  - "internal/supervisor/bundle_test.go"
  - "internal/supervisor/bundle_unix_test.go"
  - "internal/supervisor/discover.go"
  - "internal/supervisor/discover_linux.go"
  - "internal/supervisor/discover_mac_test.go"
  - "internal/supervisor/discover_test.go"
  - "internal/supervisor/discovery_darwin.go"
  - "internal/supervisor/discovery_mac_model.go"
  - "internal/supervisor/discovery_windows_model.go"
  - "internal/supervisor/discovery_windows_test.go"
  - "internal/supervisor/e2e_test.go"
  - "internal/supervisor/mount.go"
  - "internal/supervisor/mount_darwin.go"
  - "internal/supervisor/mount_internal_test.go"
  - "internal/supervisor/mount_test.go"
  - "internal/supervisor/statfs_type_linux.go"
  - "internal/zcode/fake/golden_test.go"
  - "mise.toml"
  - "scripts/check-mise-tool-versions.mjs"
  - "test/realdesktop/apicycle_test.go"
covered_digest: "v4:sha256:6b098f4670fc1ff8418c0aac6f567df1ce301a27f8de2739ab7ee4ad06d703ff"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 32/32
  gaps_closed:
    - "Release verification now requires the exact 18.1.9+zacp.<release-version> stamp (review CR-01, fixed in 78635e5 and independently re-proven)"
  gaps_remaining: []
  regressions: []
---

# Phase 11: Darwin Build, Test & Release Gates Verification Report

**Phase Goal:** Developers can build, test, and package the existing bridge for both macOS architectures without Linux-only tool assumptions.
**Verified:** 2026-12-05T08:17:34Z
**Status:** passed
**Re-verification:** Yes — after the CR-01 fix in `78635e5` (`cmd/verify-release` now requires the exact release version stamp). The prior report (`3a39ca8`) had no open gaps; this pass re-checks all 32 truths plus the CR-01 fix independently. Later commits since the prior report also include the unrelated text-task reasoning-level change (`2e5ad62`) and verification-doc refreshes for other phases (`73592b1`..`ca3e9f1`) that touch no phase-11 gate file.

## Review Finding Disposition — CR-01

**Finding (critical):** `verifyVersionStamp` accepted the bare prefix `18.1.9+zacp.`, which the source default `var version = "18.1.9+zacp.0"` already contains, so an ordinary `go build` archive named as a release passed the gate.

**Fix present in the current tree:**

- `archiveReleaseVersion` (`cmd/verify-release/main.go:453-466`) derives the release version from the archive basename `zcode-acp_<version>_<label><ext>`: it strips the fixed `zcode-acp_` prefix and the `_<label><extension>` suffix, rejects names that do not match, and rejects an empty version.
- `verifyVersionStamp` (`cmd/verify-release/main.go:468-480`) now requires the full `18.1.9+zacp.<releaseVersion>` byte sequence, not the bare prefix.
- The call site (`cmd/verify-release/main.go:375-381`) runs for every archive spec after architecture validation. `stageArchives` preserves the source basename (line 311), so the version survives staging.
- Regression tests added in `78635e5`:
  - `TestVerifierRejectsMissingVersionStamp/source_default_stamp` — a binary containing only `18.1.9+zacp.0` is rejected.
  - `TestVerifierRejectsMissingVersionStamp/wrong_release_version` — a binary stamped `18.1.9+zacp.1.0.0` under an archive named with the fixture version is rejected.
  - `TestArchiveReleaseVersion` — positive parse for all six platform labels plus rejection of wrong prefix, wrong extension, wrong label, and empty version.
  - `TestVerifierAcceptsValidPlatformArchives` now asserts the full exact stamp in every PASS marker.

**Independent re-proof (verifier-side probe):** a copy of the package (`/tmp/zcode-verify-probe-cr01`, no repo edits) was exercised with a stdlib `debug/macho` reader substituting `lipo` on this Linux host:

| Case | Result |
|---|---|
| Real `dist/` snapshot (`0.23.0-SNAPSHOT-6259266`), all six archives | exit 0; every PASS line carries the exact `18.1.9+zacp.0.23.0-SNAPSHOT-6259266` stamp |
| Synthetic `1.0.0` archives whose binaries contain only the source default `18.1.9+zacp.0` | exit 1; `binary does not carry the 18.1.9+zacp.1.0.0 version stamp` |
| Synthetic `1.0.0` archives whose binaries contain the exact `18.1.9+zacp.1.0.0` stamp | exit 0; exact-stamp PASS markers |
| `archiveReleaseVersion` against the real snapshot basename for all six labels | returns `0.23.0-SNAPSHOT-6259266` for every label |
| Copied package test suite (12 top-level test functions, all subtests) | all pass |

**Production-path host boundary:** `mise run verify-release dist` on this Linux host verifies the real linux archives (`PASS linux_amd64` and `PASS linux_arm64` with the exact snapshot stamp), then stops at `darwin_amd64` with `run lipo: executable file not found in $PATH`. That is the expected host boundary, not a code regression: `lipo` is macOS-only and is unavailable here. The probe above read the real Darwin Mach-O containers directly to prove the Darwin stamps and architecture sets; the hosted macOS snapshot run below proves the actual `lipo` path. Current-tree cross-build and vet for both Darwin targets pass.

**Residual note (non-blocking):** the check is full-stamp substring containment, matching the accepted review fix. An archive version of exactly `0` would collide with the source default; this project's releases are `v1.0.0`/`v1.0.1` and snapshots `0.x`, so the collision is not reachable by a real release name.

## Goal Achievement

### Observable Truths

| # | Plan | Truth | Status | Evidence |
|---|------|-------|--------|----------|
| 1 | 11-01 | The exact CGO-free darwin/arm64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` exited 0 on the current tree (Go 1.27.3). |
| 2 | 11-01 | The exact CGO-free darwin/amd64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` exited 0 on the current tree. |
| 3 | 11-01 | `defaultStatfs` preserves the int64 `MountOpts.Statfs` contract on Linux and Darwin. | ✓ VERIFIED | Linux `mount.go` normalizes through `statfsType` (int64) and both converter tests pass; Darwin's `mount_darwin.go` no-op keeps `MountOpts.Statfs` at int64 and both Darwin targets compile. The planned direct-cast form is superseded by the later platform split (see Post-phase Evolution). |
| 4 | 11-01 | The native supervisor mount suite still passes under the race detector. | ✓ VERIFIED | `go test -race -count=1 ./internal/supervisor` passed (6.967 s), including `TestMountStop` and both `TestDefaultStatfs*` tests (2.536 s targeted run). |
| 5 | 11-02 | The default Go suite needs no host session-creation utility on macOS. | ✓ VERIFIED | The only `setsid` occurrences are the portability contract's rejection regex and assertion text; `experiments/portability.test.mjs` passes and requires `SysProcAttr{Setsid: true}` instead. |
| 6 | 11-02 | The stubborn mount cleaner is a detached Go test-binary helper with bounded PID cleanup. | ✓ VERIFIED | `TestDetachedMountCleanerHelper` is marker-gated, sleeps a bounded 500 ms, removes only the supplied root; `startDetachedMountCleaner` uses `Setsid: true` and unconditional SIGKILL/reap cleanup; `TestMountStop` passes. |
| 7 | 11-02 | The readiness-teardown leak fixture still holds the wrapper stderr pipe open from a detached session. | ✓ VERIFIED | `TestE2EDetachedLeakLauncherHelper` starts only `TestE2EDetachedLeakHelper` with `Setsid: true`, `cmd.Stderr = os.Stderr`, and a recorded PID; `TestAppImageMountSignal` passed in 34.05 s. |
| 8 | 11-02 | Both fixture behaviors remain proven by their existing Go integration tests under `-race`. | ✓ VERIFIED | Targeted `TestMountStop` and `TestAppImageMountSignal` runs both exited 0 under `-race -count=1` on the current tree. |
| 9 | 11-03 | The documentation conformance gate is a Go command, not a Bash script. | ✓ VERIFIED | `cmd/check-docs/main.go` uses `filepath.WalkDir`/stdlib reads, contains no `exec.Command`; `experiments/check-docs.sh` is absent; `go test ./cmd/check-docs` passes. |
| 10 | 11-03 | The tracked-file secret scanner is a Go command and never prints credential material. | ✓ VERIFIED | `cmd/scan-secrets/main.go` uses `git ls-files -z`, prints `path:line:[REDACTED]` plus `SECRET SHAPE:`, and its unit tests (including binary matches) pass. |
| 11 | 11-03 | The tool versions remain single-sourced in `mise.toml` for Go, golangci-lint, GoReleaser, and Node. | ✓ VERIFIED | `mise.toml` `[tools]` holds exactly `go=1.27`, `golangci-lint=2.15.0`, `goreleaser=2.20.2`, `node=26`; the version gate parses only those four names and the static contract enforces the set. |
| 12 | 11-03 | The shared version gate exits non-zero when any mise-resolved tool differs from its required pin or line. | ✓ VERIFIED | `scripts/check-mise-tool-versions.mjs` sets `process.exitCode = 1` on probe failure, missing version, or mismatch; offline comparator tests cover wrong patch/minor/major and malformed output; the live gate resolved all four pins correctly today. |
| 13 | 11-03 | The Go gates preserve their documented stdout/exit contracts and do not use GNU-only utilities. | ✓ VERIFIED | `CHECK FAIL:`, `PENDING: <path> (n/6 present)`, and `SECRET SHAPE:` remain; `check-docs` has no shell-outs; `scan-secrets` execs only `git`; all gate unit tests pass. |
| 14 | 11-03 | The portable default gate excludes the Linux-only VM script. | ✓ VERIFIED | Neither `mise.toml` nor any workflow references `vm-e2e.sh`; the portability contract explicitly rejects it; `scripts/vm-e2e.sh` exists only as the separately tested Linux-only script. |
| 15 | 11-03 | Native race tests remain CGO-enabled and separate from CGO-free release builds. | ✓ VERIFIED | `tasks.test` is unchanged `go test -race -count=1 ./...` with no CGO override; `CGO_ENABLED=0` appears only in cross-build steps and GoReleaser build envs; static contract rejects native CGO disablement. |
| 16 | 11-04 | The existing Linux required check name remains exactly `build / vet / lint / test / tidy`. | ✓ VERIFIED | `pr-sanity.yml` `sanity.name` is byte-for-byte that string on `ubuntu-latest`; the static workflow contract passes. |
| 17 | 11-04 | Native macOS arm64 and amd64 jobs execute the canonical mise gates with architecture preflights. | ✓ VERIFIED | `macos-arm64` (`macos-latest`) and `macos-amd64` (`macos-15-intel`) assert both `go env GOARCH` and `uname -m`, then run the version gate, `mise run ci`, and `tidy-diff`; hosted run `45867564207` at `df0620d` shows both jobs green, with the arm64 log running the full `go test -race -count=1 ./...` suite. |
| 18 | 11-04 | A separate job runs both literal CGO-free Darwin cross-builds. | ✓ VERIFIED | The `cross-build` job (renamed from `darwin-cross-build`) runs `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64` as literal `CGO_ENABLED=0` steps; hosted run `45867564207` shows both commands executed and green. |
| 19 | 11-04 | CI logs the resolved Go, Node, linter, and release-tool versions from `mise.toml`. | ✓ VERIFIED | Both macOS jobs and `cross-build` run `check-mise-tool-versions.mjs`, which prints all four required/resolved pairs; today's local run printed all four matches. |
| 20 | 11-04 | The CI version gate exits non-zero when any resolved tool differs from its required pin or line. | ✓ VERIFIED | Same gate script and exit wiring as #12; it is a named step before `mise run ci`/cross-builds in every native and cross-build job. |
| 21 | 11-04 | Secret and docs gates run as Go commands through named mise tasks rather than the runner system shell. | ✓ VERIFIED | The `secret-scan` job runs `mise run secret-scan` then `mise run check-docs`; both tasks run `go run ./cmd/...`; no Bash setup or invocation remains in any workflow. |
| 22 | 11-05 | A macOS snapshot builds CGO-free darwin/arm64 and darwin/amd64 binaries. | ✓ VERIFIED | `.goreleaser.yaml` defines both Darwin builds with `env: [CGO_ENABLED=0]`; the real snapshot binaries report Mach-O arm64 and Mach-O x86_64; both current-tree cross-builds exit 0; hosted snapshot run `45867937929` built and verified all six archives. |
| 23 | 11-05 | The snapshot publishes thin arm64, thin amd64, and universal archives. | ✓ VERIFIED | `dist/` contains `darwin_arm64`, `darwin_amd64`, and `darwin_universal` tar.gz archives matching the current archive ids/templates. |
| 24 | 11-05 | SHA-256 checksums cover every published snapshot archive. | ✓ VERIFIED | `sha256sum -c dist/checksums.txt` reported OK for all six archives today; the config pins `algorithm: sha256`. |
| 25 | 11-05 | Independent verification confirms each thin architecture and both universal slices. | ✓ VERIFIED | `file` reports Mach-O x86_64, arm64, and a universal binary with both slices; the independent Mach-O probe verified the universal set `x86_64 arm64`; `cmd/verify-release` enforces exact `lipo -archs` sets and its tests pass. The CR-01 fix additionally requires each archive's exact version stamp (see Review Finding Disposition). |
| 26 | 11-05 | Each configured archive contains exactly one regular file named `zcode-acp`. | ✓ VERIFIED | `tar -tzf` lists exactly one `zcode-acp` member in every tar.gz; the Windows zip contains exactly one `zcode-acp.exe`; the verifier requires the exact member set. |
| 27 | 11-05 | The independent verifier accepts the configured snapshot's exact binary-only member set and rejects traversal, symlinks, and unexpected members. | ✓ VERIFIED | `go test ./cmd/verify-release` passes 12 top-level test functions covering valid archives, traversal, absolute paths, symlinks, extra members, missing binary, malformed checksums, wrong architecture sets, and the CR-01 exact-stamp regressions. The real `dist/` snapshot passes end to end in the independent probe. |
| 28 | 11-05 | The tracer's real snapshot and verifier pass before either workflow expansion task begins. | ✓ VERIFIED | The phase-head snapshot artifacts (`0.23.0-SNAPSHOT-6259266`) exist with valid checksums and exact members, and the current verifier passes them. Historical ordering is not reconstructable from the squashed merge; the gating output it was meant to produce is present and valid (same disposition as the previous report). |
| 29 | 11-05 | Snapshot jobs have read-only token rights; only tag publication has write rights. | ✓ VERIFIED | Top-level `permissions: contents: read`; only the tag-only `release` job sets `contents: write` and receives `GITHUB_TOKEN`; the static contract rejects a token in the snapshot job. |
| 30 | 11-05 | The release tool-version gate exits non-zero unless mise resolves the required Go and GoReleaser versions. | ✓ VERIFIED | Both release jobs run `GOPROXY=off mise exec -- node scripts/check-mise-tool-versions.mjs go goreleaser`; today's live gate resolved go 1.27.3 and goreleaser 2.20.2 against the pins. |
| 31 | 11-05 | Both macOS release jobs hydrate the frozen `go.mod`/`go.sum` module set through a bounded online `go mod download`, then pass offline `go mod verify` and tidy-diff before any `GOPROXY=off` GoReleaser command. | ✓ VERIFIED | Both jobs have the five-minute proxy-bounded download, `git diff --exit-code`, offline verify/tidy, then lipo/config/snapshot/release steps; the static order contract passes and `mise run tidy-diff` is green locally. |
| 32 | 11-05 | Artifact verification never executes an extracted binary or contacts a product service. | ✓ VERIFIED | `cmd/verify-release` executes only `lipo -archs`; no archive binary is run and no network client exists; the static contract rejects executing the release binary. |

**Score:** 32/32 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

The current tree contains intentional later work that superseded specific phase-11 implementation details while preserving every truth above:

| Original phase-11 element | Current shape | Why this is not a gap |
|---|---|---|
| `cmd/verify-darwin-release` | Replaced by `cmd/verify-release` in `df0620d` (multi-platform v1.0.0). | The replacement verifies all six platform archives, including the Darwin thin and universal slices, with the same Go stdlib, checksum, exact-member, safe-extraction, and `lipo` checks, plus adversarial tests. `mise run verify-release` and `release.yml` use it. `78635e5` tightened its version check. |
| `internal/supervisor/statfs_type_darwin.go` / direct `int64(st.Type)` | Darwin uses the no-op `internal/supervisor/mount_darwin.go`; Linux uses `statfs_type_linux.go` (`st.Type` is already int64). The planned exact-cast literal in `mount.go` no longer exists. | Later macOS/Windows platform work removed the Darwin mount lifecycle by design. The phase intent — portable Darwin builds and an int64 `MountOpts.Statfs` type — holds, and both targets compile. |
| `pr-sanity.yml` job `darwin-cross-build` | Renamed `cross-build` and expanded to Linux arm64, both Darwin targets, and Windows amd64. | Both literal Darwin cross-builds still run in one separate job; the static contract was updated accordingly. |
| `.goreleaser.yaml` `files: [zcode-acp]` | `files: [".zcode-acp-no-extra-files-*"]` sentinel. | `files` adds extra filesystem members; the sentinel suppresses default docs so each real archive still contains exactly one member, which the verifier enforces. |
| `mise run verify-darwin-release` | `mise run verify-release`. | Same verification role, broader platform coverage. |
| `versionStampPrefix` bare-prefix check | Exact `18.1.9+zacp.<archive-version>` check (`78635e5`). | Closes CR-01 without changing the archive, checksum, extraction, or architecture contracts. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `internal/supervisor/mount.go` | Portable filesystem-type normalization at the existing `defaultStatfs` seam | ✓ VERIFIED | Linux-tagged mount owner returns int64 via `statfsType`; converter tests pass. Planned `return int64(st.Type), nil` literal is superseded by the platform split. |
| `internal/supervisor/mount_internal_test.go` | Direct production-converter success and wrapped-error tests | ✓ VERIFIED | `TestDefaultStatfsMatchesSyscall` and `TestDefaultStatfsWrapsError` pass under `-race`. |
| `experiments/portability.test.mjs` | Static regression gate for detached fixtures, Go gates, task graph, and CI matrix | ✓ VERIFIED | 14 tests pass, including both fixture, Go-gate, no-Bash, task-order, and workflow contracts. |
| `internal/supervisor/mount_test.go` | Go re-exec mount cleaner using `SysProcAttr.Setsid` | ✓ VERIFIED | Helper, marker, bounded delay, and PID cleanup present; `TestMountStop` passes. |
| `cmd/zcode-acp/main_test.go` | Go re-exec leak launcher and sleeping descendant | ✓ VERIFIED | Launcher/inner helper present with inherited stderr; `TestAppImageMountSignal` passes. |
| `mise.toml` | Four managed tool pins plus named Go docs/secret tasks | ✓ VERIFIED | Exactly four pins; `secret-scan`/`check-docs` run Go commands; canonical `ci` graph intact. |
| `cmd/check-docs/main.go` | Go documentation conformance gate | ✓ VERIFIED | `CHECK FAIL:`/`PENDING:` contracts; no shell-outs; 8 unit tests pass. |
| `cmd/scan-secrets/main.go` | Go tracked-file secret scanner with redacted findings | ✓ VERIFIED | `git ls-files` scope; `[REDACTED]`; 5 unit tests pass. |
| `scripts/check-mise-tool-versions.mjs` | Mise-resolved version probes with exact-pin and required-line comparisons | ✓ VERIFIED | Four tools probed via `spawnSync("mise", ["exec", ...])`, bounded probes, non-zero on drift. Planned literal `mise exec` string is superseded by the `spawnSync` call shape; behavior is equivalent and key-link verification passes. |
| `experiments/tool-versions.test.mjs` | Offline comparator tests | ✓ VERIFIED | Five tests pass for exact pins, lines, wrong patches/minors/majors, malformed output. |
| `.github/workflows/pr-sanity.yml` | Linux, native macOS arm64/amd64, cross-build, and Go gate tasks | ✓ VERIFIED | All jobs present; static contracts pass; hosted run `45867564207` green on all 7 jobs. |
| `.goreleaser.yaml` | Darwin thin/universal builds, binary-only archives, SHA-256 checksums | ✓ VERIFIED | Five thin builds include both Darwin targets; universal binary; six archives. Planned `files: [zcode-acp]` literal is superseded by the sentinel glob. |
| `cmd/verify-darwin-release/main.go` | Go checksum, safe-extraction, exact-architecture verification | ✓ VERIFIED (superseded) | Original path absent after later multi-platform work; `cmd/verify-release/main.go` provides the same and broader verification, now with the exact release-stamp check; tests and hosted release pass. |
| `cmd/verify-release/main.go` | Exact release-version stamp enforcement plus archive/checksum/architecture verification | ✓ VERIFIED | `archiveReleaseVersion` + exact `verifyVersionStamp`; real `dist/` passes with exact stamp; source-default and wrong-release stamps are rejected. |
| `.github/workflows/release.yml` | Read-only macOS snapshot and write-scoped tag publish jobs | ✓ VERIFIED | Read-only default; tag-only write job; bounded module hydration; `verify-release` call. |
| `experiments/release.test.mjs` | Static release contract | ✓ VERIFIED | Four tests pass for config, verifier, snapshot scope, and publish scope. |
| `.gitignore` | Exclusion for generated GoReleaser output | ✓ VERIFIED | `/dist/` present. |

### Key Link Verification

| From | To | Via | Status | Details |
|---|---|---|---|---|
| `internal/supervisor/mount.go` | `internal/supervisor/mount_internal_test.go` | `defaultStatfs` production converter | ✓ WIRED | `DefaultMountOpts` selects it; tests exercise it directly on Linux. |
| `internal/supervisor/mount_test.go` | `TestDetachedMountCleanerHelper` | Anchored selector plus dedicated marker | ✓ WIRED | `-test.run=^TestDetachedMountCleanerHelper$` and `SysProcAttr{Setsid: true}`. |
| `cmd/zcode-acp/main_test.go` | `TestE2EDetachedLeakLauncherHelper` | Fake runtime launches the test binary | ✓ WIRED | `@@TEST_BINARY@@` substitution and launcher/inner helper chain. |
| `mise.toml` | `cmd/check-docs` | `tasks.check-docs` runs the Go command | ✓ WIRED | `run = "go run ./cmd/check-docs"`. |
| `mise.toml` | `cmd/scan-secrets` | `tasks.secret-scan` runs the Go command | ✓ WIRED | `run = "go run ./cmd/scan-secrets"`. |
| `experiments/portability.test.mjs` | `cmd/check-docs` | Static assertions require filesystem traversal | ✓ WIRED | Asserts `filepath.WalkDir` and rejects `exec.Command`. |
| `scripts/check-mise-tool-versions.mjs` | `mise.toml` | Reads `[tools]` and probes via `mise exec` | ✓ WIRED | Four exact pins parsed; `spawnSync("mise", ["exec", "--", tool, ...])`; no bare-PATH fallback. |
| `.github/workflows/pr-sanity.yml` | `mise.toml` | Every build/test job runs named mise tasks | ✓ WIRED | `mise install`, `mise exec -- node scripts/check-mise-tool-versions.mjs`, `mise run ci`, `mise run tidy-diff`. |
| `.github/workflows/pr-sanity.yml` | `internal/supervisor/mount.go` (Darwin target) | `cross-build` executes both literal target builds | ✓ WIRED | `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64` through mise-resolved Go; hosted log confirms both steps. |
| `.goreleaser.yaml` | `cmd/verify-release/main.go` | Snapshot `dist/` archives and `checksums.txt` | ✓ WIRED | Verifier requires exactly six archives and the manifest. |
| `cmd/verify-release/main.go` | `cmd/zcode-acp/main.go` | Archive basename version → embedded `-X main.version` stamp | ✓ WIRED | `archiveReleaseVersion` derives `<version>` from the basename; `verifyVersionStamp` requires `18.1.9+zacp.<version>`; real snapshot matches exactly. |
| `.github/workflows/release.yml` | `.goreleaser.yaml` | Snapshot then `mise run verify-release` | ✓ WIRED | Renamed from `verify-darwin-release`; same role, broader platform coverage. |
| `.github/workflows/release.yml` | `go.mod` / `go.sum` | Bounded `go mod download` then offline verify/tidy | ✓ WIRED | Both jobs, five-minute bound, drift check. |

### Data-Flow Trace (Level 4)

N/A — infrastructure/release phase with no rendered dynamic data. The release-artifact chain (GoReleaser build → archives → `checksums.txt` → `verify-release`) was traced directly against the real `dist/` output and the verifier's tests.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Exact darwin/arm64 cross-build | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` | exit 0 (Go 1.27.3) | ✓ PASS |
| Exact darwin/amd64 cross-build | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` | exit 0 | ✓ PASS |
| Darwin test compilation (arm64) | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go vet ./...` | exit 0 (includes all Darwin-tagged test files) | ✓ PASS |
| Darwin test compilation (amd64) | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go vet ./...` | exit 0 | ✓ PASS |
| Full native race suite | `go test -race -count=1 ./...` | all packages ok; `internal/turn` 9.743 s (no flake) | ✓ PASS |
| Supervisor race suite | `go test -race -count=1 ./internal/supervisor` | ok, 6.967 s | ✓ PASS |
| Named mount behavior | `go test -race -count=1 ./internal/supervisor -run '^(TestMountStop|TestDefaultStatfsMatchesSyscall|TestDefaultStatfsWrapsError)$'` | ok, 2.536 s | ✓ PASS |
| Named readiness-leak behavior | `go test -race -count=1 ./cmd/zcode-acp -run '^TestAppImageMountSignal$'` | ok, 35.091 s (test 34.05 s) | ✓ PASS |
| Gate and verifier unit tests | `go test ./cmd/check-docs ./cmd/scan-secrets ./cmd/verify-release` | all ok; `cmd/verify-release` 0.257 s | ✓ PASS |
| CR-01 regression suite | `go test ./cmd/verify-release` (12 top-level tests incl. source-default and wrong-release rejection) | all pass | ✓ PASS |
| CR-01 independent real-snapshot probe | copied package + `debug/macho` stand-in for `lipo`; `run([]string{realDist}, ...)` | exit 0; all six archives PASS with exact `18.1.9+zacp.0.23.0-SNAPSHOT-6259266` | ✓ PASS |
| CR-01 exploit probe (source default under release name) | synthetic `zcode-acp_1.0.0_*` archives containing only `18.1.9+zacp.0` | exit 1; rejects with the exact `18.1.9+zacp.1.0.0` message | ✓ PASS |
| CR-01 exact-release positive control | synthetic `1.0.0` archives stamped `18.1.9+zacp.1.0.0` | exit 0 with exact-stamp PASS markers | ✓ PASS |
| Production verifier on Linux | `mise run verify-release dist` | `PASS linux_amd64` / `PASS linux_arm64` exact snapshot stamp; then `darwin_amd64` stops on missing `lipo` (host boundary) | ✓ PASS (linux); boundary for Darwin |
| Static portability/release/version contracts | `node --test experiments/portability.test.mjs experiments/release.test.mjs experiments/tool-versions.test.mjs` | 23 pass, 0 fail | ✓ PASS |
| Full experiment suite | `node --test experiments/*.test.mjs` | 47 pass, 1 guarded skip, 0 fail | ✓ PASS |
| Native vet | `go vet ./...` | exit 0 | ✓ PASS |
| Lint | `mise run lint` (golangci-lint 2.15.0) | 0 issues | ✓ PASS |
| Module pin/tidy gate | `mise run tidy-diff` | exit 0 (no go.mod/go.sum drift) | ✓ PASS |
| Four-tool version gate | `mise exec -- node scripts/check-mise-tool-versions.mjs` | go 1.27.3, golangci-lint 2.15.0, goreleaser 2.20.2, node 26.13.1 all match pins | ✓ PASS |
| GoReleaser config | `GOPROXY=off mise exec -- goreleaser check` | 1 configuration file validated (2.20.2) | ✓ PASS |
| Snapshot checksums | `cd dist && sha256sum -c checksums.txt` | all six OK | ✓ PASS |
| Archive member sets | `tar -tzf` / `unzip -Z1` on snapshot archives | exactly one `zcode-acp` (or `zcode-acp.exe`) per archive | ✓ PASS |
| Mach-O architectures | `file` on extracted snapshot binaries | darwin_amd64 x86_64, darwin_arm64 arm64, universal both slices | ✓ PASS |
| Prior hosted phase-11 CI | GitHub run `45797463917` (SHA `6259266`) | all jobs success, including both macOS natures and the Darwin cross-build | ✓ PASS (historical) |
| Prior hosted current-master PR CI | GitHub run `45867564207` (SHA `df0620d`) | all 7 jobs success; macOS arm64 log shows `go test -race -count=1 ./...` all packages ok, including `cmd/verify-release` | ✓ PASS (historical) |
| Prior hosted release workflow | GitHub runs `45867594736` (dispatch) and `45867937929` (v1.0.0) | snapshot success (all six PASS with real `lipo`); dispatch publish skipped; tag publish success | ✓ PASS (historical) |

#### Evidence Boundary — Linux Host, Darwin Runtime via Hosted CI

The current HEAD (`ca3e9f1`) is local and unpushed; `gh run list --commit` returns no runs for `ca3e9f1`, `83022f1`, `78635e5`, or `2e5ad62`. `lipo` is not installed on this Linux host, so the production verifier cannot inspect the Darwin archives locally. The verification therefore rests on:

- current-tree Darwin production **and test** compilation for both architectures (`go build` and `go vet`),
- the independent Mach-O probe of the real `dist/` snapshot (exact stamps, thin arches, universal slice set),
- hosted macOS arm64/amd64 and release runs on the **same workflow definitions** — `git diff df0620d..HEAD` shows no change to `.github/workflows`, `.goreleaser.yaml`, `mise.toml`, `experiments/`, or `scripts/`; only `cmd/verify-release` changed,
- the full Linux race suite, all static contracts, lint, tidy, and the real-snapshot checks passing with the CR-01 fix present.

The hosted logs predate `78635e5`, so they prove the macOS runtime path and `lipo` invocation, while the new exact-stamp behavior is proven locally against the real snapshot and adversarial fixtures. No phase-11 truth is left on presence-only evidence.

### Probe Execution

No phase-declared probes exist (`scripts/**/tests/probe-*.sh` absent; plans/summaries name none). The verifier-side CR-01 probe above is a verification-time behavioral check, not a phase deliverable.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| MBLD-01 | 11-01 | Both literal `CGO_ENABLED=0 GOOS=darwin` cross-builds succeed for arm64 and amd64. | ✓ SATISFIED | Both commands exit 0 today; hosted `cross-build` job encodes and ran both targets. |
| MBLD-02 | 11-02, 11-03 | Standard macOS gates need no `setsid`, GNU-only utilities, or system Bash 3.2; tool versions explicit. | ✓ SATISFIED | No executable `setsid`; Go docs/secret gates; no Bash in workflows/mise; four explicit mise pins; version gate live-verified. |
| MBLD-03 | 11-04, 11-05 | CI builds/tests Linux plus macOS arm64/amd64; release snapshot produces checksummed universal macOS artifacts. | ✓ SATISFIED | Platform jobs defined with architecture preflights; real snapshot has thin arm64/amd64 + universal archives with valid SHA-256 and exact members; exact version stamps now enforced; release workflow encodes the bounded/offline gate order. |
| MTEST-01 | 11-02, 11-04 | Full default suite passes on macOS arm64 without external `setsid`. | ✓ SATISFIED | No `setsid` dependency; Darwin test compilation green for both arches; hosted macOS arm64 `mise run ci` green (`45867564207`); full Linux race suite green on the current tree. |

**Decision coverage:** N/A — the phase directory has no `CONTEXT.md`.

No orphaned requirements: REQUIREMENTS.md maps exactly MBLD-01, MBLD-02, MBLD-03, and MTEST-01 to Phase 11, and every ID appears in at least one plan's `requirements` field.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|---|---|---|---|---|---|---|
| `experiments/portability.test.mjs` | MBLD-02, MTEST-01 | 14 | 0 | No | Static source/workflow value assertions | Pass |
| `experiments/release.test.mjs` | MBLD-03 | 4 | 0 | No | Static config/workflow value assertions | Pass |
| `experiments/tool-versions.test.mjs` | MBLD-02 | 5 | 0 | No | Value-level comparator behavior | Pass |
| `cmd/verify-release/main_test.go` | MBLD-03 | 12 | 0 | No | Behavioral adversarial archive/architecture/stamp checks | Pass |
| `cmd/check-docs/main_test.go` | MBLD-02 | 8 | 0 | No | Behavioral gate-contract checks | Pass |
| `cmd/scan-secrets/main_test.go` | MBLD-02 | 5 | 0 | No | Behavioral detection/redaction checks | Pass |
| `internal/supervisor/mount_internal_test.go` | MBLD-01 | 4 (2 converter) | 0 | No | Production-converter value checks | Pass |
| `internal/supervisor/mount_test.go` | MTEST-01 | `TestMountStop` + helper | 0 | No | Multi-step process-lifecycle behavior | Pass |
| `cmd/zcode-acp/main_test.go` | MTEST-01 | `TestAppImageMountSignal` + helper | 0 on Linux | No | Multi-step signal/pipe behavior | Pass |
| `internal/supervisor/discover_test.go`, `bundle_test.go`, `bundle_unix_test.go`, `discover_mac_test.go` | MTEST-01 (phase-12 shared) | 40 test functions (Linux gate; Darwin-tagged compiled) | 0 | No | Value- and behavior-level discovery/bundle checks | Pass |

Platform guards (`skipUnlessLinux`) deliberately exclude Linux-only AppImage/FUSE tests from the macOS suite; they are not disabled requirement coverage. Manual real-desktop tiers remain explicitly gated behind `ZCODE_ACP_REAL_E2E`/`-tags realdesktop`.

**Disabled tests on requirements:** 0 → no BLOCKER.
**Circular patterns detected:** 0 → no BLOCKER.
**Insufficient assertions:** 0 → no WARNING.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `.github/workflows/pr-sanity.yml` | 16-18, 257-267 | Header/test name claim five CGO-free cross-builds; the job defines four (linux/arm64, darwin/arm64, darwin/amd64, windows/amd64). This is open review finding WR-01, not a phase-11 must-have. | ⚠️ Warning | No phase truth fails: a separate job still runs both literal Darwin cross-builds, and Linux is built/tested natively by the `sanity` job. The wording/test-name drift should be corrected or accepted in the review disposition. |
| `cmd/verify-release/main.go` | 161-166 | Redundant symlink branch after `os.Lstat` (open review finding IN-01). | ℹ️ Info | Behavior is identical without the branch; no security or correctness impact. |

Debt-marker scans (`TBD|FIXME|XXX`, `TODO|HACK|PLACEHOLDER`) over the phase-11 files and the phase-12 shared supervisor/discovery files returned no real hits (only `mktemp` `XXXXXX` templates and prose). No stubs, hardcoded empty render data, or console-log-only implementations were found in the phase artifacts.

### Human Verification

N/A — infrastructure/foundation phase with no user-facing elements. All acceptance criteria are backed by executed commands, unit/integration tests, real release artifacts, and hosted CI runs. The only runtime boundary is the macOS-only `lipo` tool, which is covered by the hosted macOS snapshot run and the independent Mach-O probe (see Evidence Boundary).

### Gaps Summary

No gaps. Every roadmap success criterion and every plan must-have truth is satisfied in the current tree. The CR-01 critical review finding is fixed: the verifier now derives the release version from each archive basename and requires the exact `18.1.9+zacp.<version>` stamp; the real snapshot passes with the exact snapshot stamp, while the source default and a wrong release version are rejected. The unrelated text-task change (`2e5ad62`) and the later verification-doc refreshes do not touch any phase-11 gate file. Open review warnings WR-01 and IN-01 are recorded but do not falsify a phase truth.

---

_Verified: 2026-12-05T08:17:34Z_
_Verifier: Claude (gsd-verifier)_

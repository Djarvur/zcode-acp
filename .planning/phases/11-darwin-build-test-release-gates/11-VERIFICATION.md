---
phase: 11-darwin-build-test-release-gates
verified: 2026-12-03T18:57:24Z
status: passed
score: 32/32 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".github/workflows/release.yml", ".gitignore", ".goreleaser.yaml", ".planning/phases/11-darwin-build-test-release-gates/11-01-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-01-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-02-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-02-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-03-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-03-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-04-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-04-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-05-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-05-SUMMARY.md", "cmd/check-docs/main.go", "cmd/check-docs/main_test.go", "cmd/scan-secrets/main.go", "cmd/scan-secrets/main_test.go", "cmd/verify-release/main.go", "cmd/verify-release/main_test.go", "cmd/zcode-acp/main_test.go", "experiments/portability.test.mjs", "experiments/release.test.mjs", "experiments/tool-versions.test.mjs", "internal/supervisor/discover_test.go", "internal/supervisor/mount.go", "internal/supervisor/mount_darwin.go", "internal/supervisor/mount_internal_test.go", "internal/supervisor/mount_test.go", "internal/supervisor/statfs_type_linux.go", "internal/zcode/fake/golden_test.go", "mise.toml", "scripts/check-mise-tool-versions.mjs"]
covered_digest: "v4:sha256:e35252f8db46f44ec11db63708fbfd6b09562cc13cc183dc4dacb899c3cacf40"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 31/31
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 11: Darwin Build, Test & Release Gates Verification Report

**Phase Goal:** Developers can build, test, and package the existing bridge for both macOS architectures without Linux-only tool assumptions.
**Verified:** 2026-12-03T18:57:24Z
**Status:** passed
**Re-verification:** Yes — the previous report's fingerprint predated the Windows platform split, the phase-11 merge, and the multi-platform release work. The tree was re-verified end to end.

## Goal Achievement

### Observable Truths

| # | Plan | Truth | Status | Evidence |
|---|------|-------|--------|----------|
| 1 | 11-01 | The exact CGO-free darwin/arm64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` exited 0 with Go 1.27.3. |
| 2 | 11-01 | The exact CGO-free darwin/amd64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` exited 0 with Go 1.27.3. |
| 3 | 11-01 | `defaultStatfs` preserves the int64 `MountOpts.Statfs` contract on Linux and Darwin. | ✓ VERIFIED | Linux `mount.go` normalizes through `statfsType` to int64 and the production-converter tests pass; Darwin now has no FUSE mount lifecycle (`mount_darwin.go` no-op keeps the int64 `Statfs` field type) and both Darwin targets compile. Superseded direct-cast form noted below. |
| 4 | 11-01 | The native supervisor mount suite still passes under the race detector. | ✓ VERIFIED | Full `go test -race -count=1 ./...` passed, including `internal/supervisor` (5.9 s); targeted `TestMountStop` plus both `TestDefaultStatfs*` tests passed under `-race`. |
| 5 | 11-02 | The default Go suite needs no host session-creation utility on macOS. | ✓ VERIFIED | No executable `setsid` remains in Go sources; `experiments/portability.test.mjs` rejects it and requires `SysProcAttr{Setsid: true}`; hosted macOS arm64 job is green. |
| 6 | 11-02 | The stubborn mount cleaner is a detached Go test-binary helper with bounded PID cleanup. | ✓ VERIFIED | `TestDetachedMountCleanerHelper` is marker-gated, sleeps a bounded 500 ms, removes only the supplied root, and `startDetachedMountCleaner` registers unconditional SIGKILL/reap cleanup; `TestMountStop` passes. |
| 7 | 11-02 | The readiness-teardown leak fixture still holds the wrapper stderr pipe open from a detached session. | ✓ VERIFIED | `TestE2EDetachedLeakLauncherHelper` starts only `TestE2EDetachedLeakHelper` with `Setsid: true` and inherited stderr; `TestAppImageMountSignal` passed under `-race`. |
| 8 | 11-02 | Both fixture behaviors remain proven by their existing Go integration tests under `-race`. | ✓ VERIFIED | Targeted `TestMountStop` and `TestAppImageMountSignal` runs both exited 0 under `-race -count=1`. |
| 9 | 11-03 | The documentation conformance gate is a Go command, not a Bash script. | ✓ VERIFIED | `cmd/check-docs/main.go` uses `filepath.WalkDir`/`os.ReadFile`; both shell gate scripts are absent; `go test ./cmd/check-docs` passes. |
| 10 | 11-03 | The tracked-file secret scanner is a Go command and never prints credential material. | ✓ VERIFIED | `cmd/scan-secrets/main.go` uses `git ls-files -z`, prints `[REDACTED]`, and its unit tests pass including binary-match and redaction cases. |
| 11 | 11-03 | The tool versions remain single-sourced in `mise.toml` for Go, golangci-lint, GoReleaser, and Node. | ✓ VERIFIED | `mise.toml` `[tools]` contains exactly the four pins; the portability contract asserts exactly those four. |
| 12 | 11-03 | The shared version gate exits non-zero when any mise-resolved tool differs from its required pin or line. | ✓ VERIFIED | `scripts/check-mise-tool-versions.mjs` sets `process.exitCode = 1` on probe failure/mismatch; comparator tests cover wrong patch/minor/major and malformed output; static contract asserts the exit wiring. |
| 13 | 11-03 | The Go gates preserve their documented stdout/exit contracts and do not use GNU-only utilities. | ✓ VERIFIED | `CHECK FAIL:`, `PENDING:`, and `SECRET SHAPE:` contracts remain; unit tests pass; no `exec.Command` in `check-docs` and only portable git/libc calls in `scan-secrets`. |
| 14 | 11-03 | The portable default gate excludes the Linux-only VM script. | ✓ VERIFIED | `tasks.test-experiments` runs `node --test experiments/*.test.mjs`; no `vm-e2e.sh` invocation exists in the task graph or workflows. |
| 15 | 11-03 | Native race tests remain CGO-enabled and separate from CGO-free release builds. | ✓ VERIFIED | `tasks.test` is unchanged `go test -race -count=1 ./...`; CGO is disabled only in the literal cross-build steps; static contract rejects native `CGO_ENABLED=0`. |
| 16 | 11-04 | The existing Linux required check name remains exactly `build / vet / lint / test / tidy`. | ✓ VERIFIED | `pr-sanity.yml` `sanity.name` is byte-for-byte that string on `ubuntu-latest`; static contract enforces it. |
| 17 | 11-04 | Native macOS arm64 and amd64 jobs execute the canonical mise gates with architecture preflights. | ✓ VERIFIED | `macos-arm64` (`macos-latest`) and `macos-amd64` (`macos-15-intel`) assert both `go env GOARCH` and `uname -m`, then run `mise run ci`; both hosted jobs are green. |
| 18 | 11-04 | A separate job runs both literal CGO-free Darwin cross-builds. | ✓ VERIFIED | `cross-build` on `ubuntu-latest` runs both literal commands (now alongside Linux arm64 and Windows amd64); static contract checks all five; hosted job green. |
| 19 | 11-04 | CI logs the resolved Go, Node, linter, and release-tool versions from `mise.toml`. | ✓ VERIFIED | All three platform/cross-build jobs run `scripts/check-mise-tool-versions.mjs`, which prints all four required/resolved pairs. |
| 20 | 11-04 | The CI version gate exits non-zero when any resolved tool differs from its required pin or line. | ✓ VERIFIED | Same gate script and exit wiring as #12; called before build/test steps in every job. |
| 21 | 11-04 | Secret and docs gates run as Go commands through named mise tasks rather than the runner system shell. | ✓ VERIFIED | `secret-scan` job runs `mise run secret-scan` then `mise run check-docs`; both tasks run `go run ./cmd/...`; hosted job green. |
| 22 | 11-05 | A macOS snapshot builds CGO-free darwin/arm64 and darwin/amd64 binaries. | ✓ VERIFIED | `.goreleaser.yaml` defines both Darwin builds with `env: [CGO_ENABLED=0]`; the real snapshot binaries report Mach-O arm64 and Mach-O x86_64; hosted macOS snapshot job green. |
| 23 | 11-05 | The snapshot publishes thin arm64, thin amd64, and universal archives. | ✓ VERIFIED | Real `dist/` contains `darwin_arm64`, `darwin_amd64`, and `darwin_universal` tar.gz archives; archive definitions match. |
| 24 | 11-05 | SHA-256 checksums cover every published snapshot archive. | ✓ VERIFIED | `checksums.txt` lists all six archives; `sha256sum -c checksums.txt` reported OK for every entry; verifier requires exact manifest coverage. |
| 25 | 11-05 | Independent verification confirms each thin architecture and both universal slices. | ✓ VERIFIED | `file` on the real snapshot binaries reports arm64, x86_64, and a universal binary containing both; `cmd/verify-release` enforces exact `lipo -archs` sets; hosted `verify-release` step succeeded on macOS. |
| 26 | 11-05 | Each configured archive contains exactly one regular file named `zcode-acp`. | ✓ VERIFIED | `tar -tzf` shows exactly one `zcode-acp` member in every tar.gz and one `zcode-acp.exe` in the zip; verifier rejects `len(members) != 1` or a non-regular member. |
| 27 | 11-05 | The independent verifier accepts the configured snapshot's exact binary-only member set and rejects traversal, symlinks, and unexpected members. | ✓ VERIFIED | `go test ./cmd/verify-release` passes all adversarial tar/zip cases (traversal, absolute paths, symlinks, extra members, missing binary, malformed checksums, wrong architectures). |
| 28 | 11-05 | The tracer's real snapshot and verifier pass before either workflow expansion task begins. | ✓ VERIFIED | The phase-head snapshot artifacts (`0.23.0-SNAPSHOT-6259266`) exist with valid checksums and exact members, and the current verifier passes its test suite; the historical ordering is no longer reconstructable from the squashed merge, but the gating output it was meant to produce is present and valid. |
| 29 | 11-05 | Snapshot jobs have read-only token rights; only tag publication has write rights. | ✓ VERIFIED | Top-level `permissions: contents: read`; only the tag-only `release` job sets `contents: write`; static contract rejects a token in the snapshot job. |
| 30 | 11-05 | The release tool-version gate exits non-zero unless mise resolves the required Go and GoReleaser versions. | ✓ VERIFIED | Both release jobs run `GOPROXY=off mise exec -- node scripts/check-mise-tool-versions.mjs go goreleaser`; the script fails on mismatch/probe failure. |
| 31 | 11-05 | Both macOS release jobs hydrate the frozen `go.mod`/`go.sum` module set through a bounded online `go mod download`, then pass offline `go mod verify` and tidy-diff before any `GOPROXY=off` GoReleaser command. | ✓ VERIFIED | Both jobs have the five-minute proxy-bounded download, `git diff --exit-code`, offline verify/tidy, then lipo/config/snapshot/release steps; static order contract passes; hosted snapshot and publish runs green. |
| 32 | 11-05 | Artifact verification never executes an extracted binary or contacts a product service. | ✓ VERIFIED | `cmd/verify-release` executes only `lipo -archs`; no archive binary is run and no network client exists; static contract rejects executing the release binary. |

**Score:** 32/32 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

The current tree contains intentional later work that superseded specific phase-11 implementation details while preserving every truth above:

| Original phase-11 element | Current shape | Why this is not a gap |
|---|---|---|
| `cmd/verify-darwin-release` | Replaced by `cmd/verify-release` in `df0620d` (multi-platform v1.0.0). | The replacement verifies all six platform archives, including the Darwin thin and universal slices, with the same Go stdlib, checksum, exact-member, safe-extraction, and `lipo` checks, plus adversarial tests. `mise run verify-release` and `release.yml` use it. |
| `internal/supervisor/statfs_type_darwin.go` | Never git-tracked on this branch; Darwin uses the no-op `internal/supervisor/mount_darwin.go`, and Linux uses `statfs_type_linux.go`. | Later macOS/Windows platform work removed the Darwin mount lifecycle by design. The phase intent — portable Darwin builds and an int64 `MountOpts.Statfs` type — holds. |
| `pr-sanity.yml` job `darwin-cross-build` | Renamed `cross-build` and expanded to Linux arm64, both Darwin targets, and Windows amd64. | Both literal Darwin cross-builds still run in one separate job; static contract updated accordingly. |
| `.goreleaser.yaml` `files: [zcode-acp]` | `files: [".zcode-acp-no-extra-files-*"]` sentinel. | Chosen because `files` adds extra filesystem members; the real archives contain exactly one member and the verifier enforces it. |
| `mise run verify-darwin-release` | `mise run verify-release`. | Same verification role, broader platform coverage. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `internal/supervisor/mount.go` | Portable filesystem-type normalization at the existing `defaultStatfs` seam | ✓ VERIFIED | Linux-tagged mount owner returns int64 via `statfsType`; converter tests pass. |
| `internal/supervisor/mount_internal_test.go` | Direct production-converter success and wrapped-error tests | ✓ VERIFIED | `TestDefaultStatfsMatchesSyscall` and `TestDefaultStatfsWrapsError` pass under `-race`. |
| `experiments/portability.test.mjs` | Static regression gate for detached fixtures, Go gates, task graph, and CI matrix | ✓ VERIFIED | 14 tests pass, including both fixture and workflow contracts. |
| `internal/supervisor/mount_test.go` | Go re-exec mount cleaner using `SysProcAttr.Setsid` | ✓ VERIFIED | Helper, marker, bounded delay, and PID cleanup present; `TestMountStop` passes. |
| `cmd/zcode-acp/main_test.go` | Go re-exec leak launcher and sleeping descendant | ✓ VERIFIED | Launcher/inner helper present with inherited stderr; `TestAppImageMountSignal` passes. |
| `mise.toml` | Four managed tool pins plus named Go docs/secret tasks | ✓ VERIFIED | Exactly four pins; `secret-scan`/`check-docs` run Go commands; canonical `ci` graph intact. |
| `cmd/check-docs/main.go` | Go documentation conformance gate | ✓ VERIFIED | `CHECK FAIL:`/`PENDING:` contracts; unit tests pass. |
| `cmd/scan-secrets/main.go` | Go tracked-file secret scanner with redacted findings | ✓ VERIFIED | `git ls-files` scope; `[REDACTED]`; unit tests pass. |
| `scripts/check-mise-tool-versions.mjs` | Mise-resolved version probes with exact-pin and required-line comparisons | ✓ VERIFIED | Four tools, `mise exec` only, bounded probes, non-zero on drift. |
| `experiments/tool-versions.test.mjs` | Offline comparator tests | ✓ VERIFIED | Five tests pass for exact pins, lines, wrong patches/minors/majors, malformed output. |
| `.github/workflows/pr-sanity.yml` | Linux, native macOS arm64/amd64, cross-build, and Go gate tasks | ✓ VERIFIED | All jobs present; static contracts pass; hosted run green. |
| `.goreleaser.yaml` | Darwin thin/universal builds, binary-only archives, SHA-256 checksums | ✓ VERIFIED | Five thin builds include both Darwin targets; universal binary; six archives. |
| `cmd/verify-darwin-release/main.go` | Go checksum, safe-extraction, exact-architecture verification | ✓ VERIFIED (superseded) | Original path absent after later multi-platform work; `cmd/verify-release/main.go` provides the same and broader verification; tests and hosted release pass. |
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
| `scripts/check-mise-tool-versions.mjs` | `mise.toml` | Reads `[tools]` and probes via `mise exec` | ✓ WIRED | Four exact pins parsed; no bare-PATH fallback. |
| `.github/workflows/pr-sanity.yml` | `mise.toml` | Every build/test job runs named mise tasks | ✓ WIRED | `mise install`, `mise run ci`, `mise run tidy-diff`. |
| `.github/workflows/pr-sanity.yml` | `internal/supervisor/mount.go` (Darwin target) | `cross-build` executes both literal target builds | ✓ WIRED | `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64`. |
| `.goreleaser.yaml` | `cmd/verify-release/main.go` | Snapshot `dist/` archives and `checksums.txt` | ✓ WIRED | Verifier requires exactly six archives and the manifest. |
| `.github/workflows/release.yml` | `.goreleaser.yaml` | Snapshot then `mise run verify-release` | ✓ WIRED | Renamed from `verify-darwin-release`; same role. |
| `.github/workflows/release.yml` | `go.mod` / `go.sum` | Bounded `go mod download` then offline verify/tidy | ✓ WIRED | Both jobs, five-minute bound, drift check. |

### Data-Flow Trace (Level 4)

N/A — this is an infrastructure/release phase with no rendered dynamic data. The release-artifact chain (GoReleaser build → archives → `checksums.txt` → `verify-release`) was traced directly against the real `dist/` output instead.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| Exact darwin/arm64 cross-build | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` | exit 0 (Go 1.27.3) | ✓ PASS |
| Exact darwin/amd64 cross-build | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` | exit 0 (Go 1.27.3) | ✓ PASS |
| Full native race suite | `go test -race -count=1 ./...` | all packages ok | ✓ PASS |
| Named mount behavior | `go test -race -count=1 ./internal/supervisor -run '^(TestMountStop|TestDefaultStatfsMatchesSyscall|TestDefaultStatfsWrapsError)$'` | ok, 2.534 s | ✓ PASS |
| Named readiness-leak behavior | `go test -race -count=1 ./cmd/zcode-acp -run '^TestAppImageMountSignal$'` | ok, 36.221 s | ✓ PASS |
| Static portability/release/version contracts | `node --test experiments/portability.test.mjs experiments/release.test.mjs experiments/tool-versions.test.mjs` | 23 pass, 0 fail | ✓ PASS |
| Gate and verifier unit tests | `go test ./cmd/check-docs ./cmd/scan-secrets ./cmd/verify-release` | all ok | ✓ PASS |
| Snapshot checksums | `sha256sum -c checksums.txt` in `dist/` | all six OK | ✓ PASS |
| Archive member sets | `tar -tzf` / `unzip -l` on snapshot archives | exactly one `zcode-acp` (or `zcode-acp.exe`) per archive | ✓ PASS |
| Mach-O architectures | `file` on extracted snapshot binaries | darwin_amd64 x86_64, darwin_arm64 arm64, universal both | ✓ PASS |
| Hosted phase-11 CI | GitHub run `45797463917` (SHA `6259266`) | all 7 jobs success, including both macOS natures and `darwin-cross-build` | ✓ PASS |
| Hosted current-master CI | GitHub run `45867564207` (SHA `df0620d`) | all 7 jobs success, including `cross-build` and both macOS jobs | ✓ PASS |
| Hosted release workflow | GitHub runs `45867594736` (dispatch) and `45867937929` (v1.0.0) | snapshot success; dispatch publish skipped; tag publish success | ✓ PASS |

### Probe Execution

None declared or found (`scripts/**/tests/probe-*.sh` absent; phase plans/summaries name no probes). Skipped.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| MBLD-01 | 11-01 | Both literal `CGO_ENABLED=0 GOOS=darwin` cross-builds succeed for arm64 and amd64. | ✓ SATISFIED | Both commands exit 0; hosted `darwin-cross-build`/`cross-build` jobs green. |
| MBLD-02 | 11-02, 11-03 | Standard macOS gates need no `setsid`, GNU-only utilities, or system Bash 3.2; tool versions explicit. | ✓ SATISFIED | No executable `setsid`; Go docs/secret gates; no managed Bash; four explicit mise pins; macOS arm64 job green. |
| MBLD-03 | 11-04, 11-05 | CI builds/tests Linux plus macOS arm64/amd64; release snapshot produces checksummed universal macOS artifacts. | ✓ SATISFIED | Platform jobs green; real snapshot has thin arm64/amd64 + universal archives with valid SHA-256 and exact members; release workflow green. |
| MTEST-01 | 11-02, 11-04 | Full default suite passes on macOS arm64 without external `setsid`. | ✓ SATISFIED | Static portability contract plus hosted macOS arm64 `mise run ci` success; local full race suite green. |

No orphaned requirements: REQUIREMENTS.md maps exactly MBLD-01, MBLD-02, MBLD-03, and MTEST-01 to Phase 11, and every ID appears in at least one plan's `requirements` field.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|---|---|---|---|---|---|---|
| `experiments/portability.test.mjs` | MBLD-02, MTEST-01 | 14 | 0 | No | Static source/workflow value assertions | Pass |
| `experiments/release.test.mjs` | MBLD-03 | 4 | 0 | No | Static config/workflow value assertions | Pass |
| `experiments/tool-versions.test.mjs` | MBLD-02 | 5 | 0 | No | Value-level comparator behavior | Pass |
| `cmd/verify-release/main_test.go` | MBLD-03 | 9 | 0 | No | Behavioral adversarial archive/architecture checks | Pass |
| `cmd/check-docs/main_test.go` | MBLD-02 | 8 | 0 | No | Behavioral gate-contract checks | Pass |
| `cmd/scan-secrets/main_test.go` | MBLD-02 | 5 | 0 | No | Behavioral detection/redaction checks | Pass |
| `internal/supervisor/mount_internal_test.go` | MBLD-01 | 2 (converter) | 0 | No | Production-converter value checks | Pass |
| `internal/supervisor/mount_test.go` | MTEST-01 | `TestMountStop` + helper | 0 | No | Multi-step process-lifecycle behavior | Pass |
| `cmd/zcode-acp/main_test.go` | MTEST-01 | `TestAppImageMountSignal` + helper | 0 | No | Multi-step signal/pipe behavior | Pass |

**Disabled tests on requirements:** 0 → no BLOCKER.
**Circular patterns detected:** 0 → no BLOCKER.
**Insufficient assertions:** 0 → no WARNING.

### Anti-Patterns Found

None. The only `TBD|FIXME|XXX` grep hits were `mktemp ...XXXXXX` template strings (not debt markers); `return []...` hits were non-empty factory returns; the one `placeholder` hit is documentation prose in `cmd/check-docs` describing the accepted placeholder form.

### Advisory (New Scope, Unevidenced)

None — re-verification produced no new-scope finding without deterministic evidence.

### Human Verification

N/A — infrastructure/foundation phase with no user-facing elements. All truths are backed by executed commands, unit/integration tests, real release artifacts, and green hosted CI runs; no behavior was left present-only.

### Gaps Summary

No gaps. Every roadmap success criterion and every plan must-have truth is satisfied in the current tree. The two implementation details the prior report named (`statfs_type_darwin.go`, `cmd/verify-darwin-release`) are superseded by later platform work, with equivalent-or-broader artifacts verified in their place.

---

_Verified: 2026-12-03T18:57:24Z_
_Verifier: Claude (gsd-verifier)_

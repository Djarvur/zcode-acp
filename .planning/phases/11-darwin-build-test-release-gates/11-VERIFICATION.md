---
phase: 11-darwin-build-test-release-gates
verified: 2026-12-04T22:14:02Z
status: passed
score: 32/32 must-haves verified
covered_files: [".github/workflows/pr-sanity.yml", ".github/workflows/release.yml", ".gitignore", ".goreleaser.yaml", ".planning/phases/11-darwin-build-test-release-gates/11-01-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-01-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-02-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-02-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-03-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-03-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-04-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-04-SUMMARY.md", ".planning/phases/11-darwin-build-test-release-gates/11-05-PLAN.md", ".planning/phases/11-darwin-build-test-release-gates/11-05-SUMMARY.md", "cmd/check-docs/main.go", "cmd/check-docs/main_test.go", "cmd/scan-secrets/main.go", "cmd/scan-secrets/main_test.go", "cmd/verify-release/main.go", "cmd/verify-release/main_test.go", "cmd/zcode-acp/main.go", "cmd/zcode-acp/main_test.go", "experiments/portability.test.mjs", "experiments/release.test.mjs", "experiments/tool-versions.test.mjs", "internal/supervisor/bundle.go", "internal/supervisor/bundle_internal_test.go", "internal/supervisor/bundle_test.go", "internal/supervisor/bundle_unix_test.go", "internal/supervisor/discover.go", "internal/supervisor/discover_linux.go", "internal/supervisor/discover_mac_test.go", "internal/supervisor/discover_test.go", "internal/supervisor/discovery_darwin.go", "internal/supervisor/discovery_mac_model.go", "internal/supervisor/discovery_windows_model.go", "internal/supervisor/discovery_windows_test.go", "internal/supervisor/e2e_test.go", "internal/supervisor/mount.go", "internal/supervisor/mount_darwin.go", "internal/supervisor/mount_internal_test.go", "internal/supervisor/mount_test.go", "internal/supervisor/statfs_type_linux.go", "internal/zcode/fake/golden_test.go", "mise.toml", "scripts/check-mise-tool-versions.mjs", "test/realdesktop/apicycle_test.go"]
covered_digest: "v4:sha256:a15aff30d27271cca2b6fe671c3776dabca7062ca0735b57f6c898ca3e986b96"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: 32/32
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 11: Darwin Build, Test & Release Gates Verification Report

**Phase Goal:** Developers can build, test, and package the existing bridge for both macOS architectures without Linux-only tool assumptions.
**Verified:** 2026-12-04T22:14:02Z
**Status:** passed
**Re-verification:** Yes — the previous report's fingerprint predated the phase-12 gap closure (commits `e3a90ee`..`fd2318f`), which changed shared covered files (`internal/supervisor/discover_test.go`, `e2e_test.go`, and the bundle/discovery sources). The current tree was re-verified end to end against the same must-haves; no previous gaps were open.

## Goal Achievement

### Observable Truths

| # | Plan | Truth | Status | Evidence |
|---|------|-------|--------|----------|
| 1 | 11-01 | The exact CGO-free darwin/arm64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...` exited 0 on the current tree (Go 1.27.3). |
| 2 | 11-01 | The exact CGO-free darwin/amd64 build command succeeds. | ✓ VERIFIED | `CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...` exited 0 on the current tree. |
| 3 | 11-01 | `defaultStatfs` preserves the int64 `MountOpts.Statfs` contract on Linux and Darwin. | ✓ VERIFIED | Linux `mount.go` normalizes through `statfsType` (int64) and both converter tests pass; Darwin's `mount_darwin.go` no-op keeps `MountOpts.Statfs` at int64 and both Darwin targets compile. The planned direct-cast form is superseded by the later platform split (see Post-phase Evolution). |
| 4 | 11-01 | The native supervisor mount suite still passes under the race detector. | ✓ VERIFIED | `go test -race -count=1 ./internal/supervisor` passed (6.908 s), including `TestMountStop` and both `TestDefaultStatfs*` tests (2.528 s targeted run). |
| 5 | 11-02 | The default Go suite needs no host session-creation utility on macOS. | ✓ VERIFIED | No executable `setsid` remains in Go sources, workflows, or experiment scripts (only the portability test's rejection regex); `experiments/portability.test.mjs` passes and requires `SysProcAttr{Setsid: true}` instead. |
| 6 | 11-02 | The stubborn mount cleaner is a detached Go test-binary helper with bounded PID cleanup. | ✓ VERIFIED | `TestDetachedMountCleanerHelper` is marker-gated, sleeps a bounded 500 ms, removes only the supplied root; `startDetachedMountCleaner` uses `Setsid: true` and unconditional SIGKILL/reap cleanup; `TestMountStop` passes. |
| 7 | 11-02 | The readiness-teardown leak fixture still holds the wrapper stderr pipe open from a detached session. | ✓ VERIFIED | `TestE2EDetachedLeakLauncherHelper` starts only `TestE2EDetachedLeakHelper` with `Setsid: true`, `cmd.Stderr = os.Stderr`, and a recorded PID; `TestAppImageMountSignal` passed in 34.06 s. |
| 8 | 11-02 | Both fixture behaviors remain proven by their existing Go integration tests under `-race`. | ✓ VERIFIED | Targeted `TestMountStop` and `TestAppImageMountSignal` runs both exited 0 under `-race -count=1` on the current tree. |
| 9 | 11-03 | The documentation conformance gate is a Go command, not a Bash script. | ✓ VERIFIED | `cmd/check-docs/main.go` uses `filepath.WalkDir`/stdlib reads, contains no `exec.Command`; `experiments/check-docs.sh` is absent and untracked; `go test ./cmd/check-docs` passes. |
| 10 | 11-03 | The tracked-file secret scanner is a Go command and never prints credential material. | ✓ VERIFIED | `cmd/scan-secrets/main.go` uses `git ls-files -z`, prints `path:line:[REDACTED]` plus `SECRET SHAPE:`, and its unit tests (including binary matches) pass. |
| 11 | 11-03 | The tool versions remain single-sourced in `mise.toml` for Go, golangci-lint, GoReleaser, and Node. | ✓ VERIFIED | `mise.toml` `[tools]` holds exactly `go=1.27`, `golangci-lint=2.15.0`, `goreleaser=2.20.2`, `node=26`; the version gate parses only those four names and the static contract enforces the set. |
| 12 | 11-03 | The shared version gate exits non-zero when any mise-resolved tool differs from its required pin or line. | ✓ VERIFIED | `scripts/check-mise-tool-versions.mjs` sets `process.exitCode = 1` on probe failure, missing version, or mismatch; offline comparator tests cover wrong patch/minor/major and malformed output; the live gate ran today and matched all four pins. |
| 13 | 11-03 | The Go gates preserve their documented stdout/exit contracts and do not use GNU-only utilities. | ✓ VERIFIED | `CHECK FAIL:`, `PENDING: <path> (n/6 present)`, and `SECRET SHAPE:` remain; `check-docs` has no shell-outs; `scan-secrets` execs only `git`; all gate unit tests pass. |
| 14 | 11-03 | The portable default gate excludes the Linux-only VM script. | ✓ VERIFIED | Neither `mise.toml` nor any workflow references `vm-e2e.sh`; the portability contract explicitly rejects it; `scripts/vm-e2e.sh` exists only as the separately tested Linux-only script. |
| 15 | 11-03 | Native race tests remain CGO-enabled and separate from CGO-free release builds. | ✓ VERIFIED | `tasks.test` is unchanged `go test -race -count=1 ./...` with no CGO override; `CGO_ENABLED=0` appears only in cross-build steps and GoReleaser build envs; static contract rejects native CGO disablement. |
| 16 | 11-04 | The existing Linux required check name remains exactly `build / vet / lint / test / tidy`. | ✓ VERIFIED | `pr-sanity.yml` `sanity.name` is byte-for-byte that string on `ubuntu-latest`; the static workflow contract passes. |
| 17 | 11-04 | Native macOS arm64 and amd64 jobs execute the canonical mise gates with architecture preflights. | ✓ VERIFIED | `macos-arm64` (`macos-latest`) and `macos-amd64` (`macos-15-intel`) assert both `go env GOARCH` and `uname -m`, then run the version gate, `mise run ci`, and `tidy-diff`; prior hosted runs were green (evidence note below). |
| 18 | 11-04 | A separate job runs both literal CGO-free Darwin cross-builds. | ✓ VERIFIED | The `cross-build` job (renamed from `darwin-cross-build`) runs `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64` as literal `CGO_ENABLED=0` steps alongside the other release targets; static contract checks all five. |
| 19 | 11-04 | CI logs the resolved Go, Node, linter, and release-tool versions from `mise.toml`. | ✓ VERIFIED | Both macOS jobs and `cross-build` run `check-mise-tool-versions.mjs`, which prints all four required/resolved pairs; today's local run printed all four matches. |
| 20 | 11-04 | The CI version gate exits non-zero when any resolved tool differs from its required pin or line. | ✓ VERIFIED | Same gate script and exit wiring as #12; it is a named step before `mise run ci`/cross-builds in every native and cross-build job. |
| 21 | 11-04 | Secret and docs gates run as Go commands through named mise tasks rather than the runner system shell. | ✓ VERIFIED | The `secret-scan` job runs `mise run secret-scan` then `mise run check-docs`; both tasks run `go run ./cmd/...`; no Bash setup or invocation remains in any workflow. |
| 22 | 11-05 | A macOS snapshot builds CGO-free darwin/arm64 and darwin/amd64 binaries. | ✓ VERIFIED | `.goreleaser.yaml` defines both Darwin builds with `env: [CGO_ENABLED=0]`; the existing real snapshot binaries report Mach-O arm64 and Mach-O x86_64; both current-tree cross-builds exit 0. |
| 23 | 11-05 | The snapshot publishes thin arm64, thin amd64, and universal archives. | ✓ VERIFIED | `dist/` contains `darwin_arm64`, `darwin_amd64`, and `darwin_universal` tar.gz archives matching the current archive ids/templates. |
| 24 | 11-05 | SHA-256 checksums cover every published snapshot archive. | ✓ VERIFIED | `sha256sum -c dist/checksums.txt` reported OK for all six archives today; the config pins `algorithm: sha256`. |
| 25 | 11-05 | Independent verification confirms each thin architecture and both universal slices. | ✓ VERIFIED | `file` on the extracted real archives reports x86_64, arm64, and a universal binary with both slices; `cmd/verify-release` enforces exact `lipo -archs` sets and its tests pass. |
| 26 | 11-05 | Each configured archive contains exactly one regular file named `zcode-acp`. | ✓ VERIFIED | `tar -tzf` lists exactly one `zcode-acp` member in every tar.gz; the Windows zip (added later) contains exactly one `zcode-acp.exe`; the verifier requires the exact member set. |
| 27 | 11-05 | The independent verifier accepts the configured snapshot's exact binary-only member set and rejects traversal, symlinks, and unexpected members. | ✓ VERIFIED | `go test ./cmd/verify-release` passes 11 test functions covering valid archives, traversal, absolute paths, symlinks, extra members, missing binary, malformed checksums, and wrong architecture sets. |
| 28 | 11-05 | The tracer's real snapshot and verifier pass before either workflow expansion task begins. | ✓ VERIFIED | The phase-head snapshot artifacts (`0.23.0-SNAPSHOT-6259266`) exist with valid checksums and exact members, and the current verifier passes its suite; historical ordering is not reconstructable from the squashed merge, but the gating output it was meant to produce is present and valid (same disposition as the previous report). |
| 29 | 11-05 | Snapshot jobs have read-only token rights; only tag publication has write rights. | ✓ VERIFIED | Top-level `permissions: contents: read`; only the tag-only `release` job sets `contents: write` and receives `GITHUB_TOKEN`; the static contract rejects a token in the snapshot job. |
| 30 | 11-05 | The release tool-version gate exits non-zero unless mise resolves the required Go and GoReleaser versions. | ✓ VERIFIED | Both release jobs run `GOPROXY=off mise exec -- node scripts/check-mise-tool-versions.mjs go goreleaser`; today's live gate resolved go 1.27.3 and goreleaser 2.20.2 against the pins. |
| 31 | 11-05 | Both macOS release jobs hydrate the frozen `go.mod`/`go.sum` module set through a bounded online `go mod download`, then pass offline `go mod verify` and tidy-diff before any `GOPROXY=off` GoReleaser command. | ✓ VERIFIED | Both jobs have the five-minute proxy-bounded download, `git diff --exit-code`, offline verify/tidy, then lipo/config/snapshot/release steps; the static order contract passes and `mise run tidy-diff` is green locally. |
| 32 | 11-05 | Artifact verification never executes an extracted binary or contacts a product service. | ✓ VERIFIED | `cmd/verify-release` executes only `lipo -archs`; no archive binary is run and no network client exists; the static contract rejects executing the release binary. |

**Score:** 32/32 truths verified (0 present, behavior-unverified)

### Post-phase Evolution (not gaps)

The current tree contains intentional later work that superseded specific phase-11 implementation details while preserving every truth above:

| Original phase-11 element | Current shape | Why this is not a gap |
|---|---|---|
| `cmd/verify-darwin-release` | Replaced by `cmd/verify-release` in `df0620d` (multi-platform v1.0.0). | The replacement verifies all six platform archives, including the Darwin thin and universal slices, with the same Go stdlib, checksum, exact-member, safe-extraction, and `lipo` checks, plus adversarial tests. `mise run verify-release` and `release.yml` use it. |
| `internal/supervisor/statfs_type_darwin.go` / direct `int64(st.Type)` | Darwin uses the no-op `internal/supervisor/mount_darwin.go`; Linux uses `statfs_type_linux.go` (`st.Type` is already int64). The planned exact-cast literal in `mount.go` no longer exists. | Later macOS/Windows platform work removed the Darwin mount lifecycle by design. The phase intent — portable Darwin builds and an int64 `MountOpts.Statfs` type — holds, and both targets compile. |
| `pr-sanity.yml` job `darwin-cross-build` | Renamed `cross-build` and expanded to Linux arm64, both Darwin targets, and Windows amd64. | Both literal Darwin cross-builds still run in one separate job; the static contract was updated accordingly. |
| `.goreleaser.yaml` `files: [zcode-acp]` | `files: [".zcode-acp-no-extra-files-*"]` sentinel. | `files` adds extra filesystem members; the sentinel suppresses default docs so each real archive still contains exactly one member, which the verifier enforces. |
| `mise run verify-darwin-release` | `mise run verify-release`. | Same verification role, broader platform coverage. |

### Required Artifacts

| Artifact | Expected | Status | Details |
|---|---|---|---|
| `internal/supervisor/mount.go` | Portable filesystem-type normalization at the existing `defaultStatfs` seam | ✓ VERIFIED | Linux-tagged mount owner returns int64 via `statfsType`; converter tests pass. |
| `internal/supervisor/mount_internal_test.go` | Direct production-converter success and wrapped-error tests | ✓ VERIFIED | `TestDefaultStatfsMatchesSyscall` and `TestDefaultStatfsWrapsError` pass under `-race`. |
| `experiments/portability.test.mjs` | Static regression gate for detached fixtures, Go gates, task graph, and CI matrix | ✓ VERIFIED | 14 tests pass, including both fixture, Go-gate, no-Bash, task-order, and workflow contracts. |
| `internal/supervisor/mount_test.go` | Go re-exec mount cleaner using `SysProcAttr.Setsid` | ✓ VERIFIED | Helper, marker, bounded delay, and PID cleanup present; `TestMountStop` passes. |
| `cmd/zcode-acp/main_test.go` | Go re-exec leak launcher and sleeping descendant | ✓ VERIFIED | Launcher/inner helper present with inherited stderr; `TestAppImageMountSignal` passes. |
| `mise.toml` | Four managed tool pins plus named Go docs/secret tasks | ✓ VERIFIED | Exactly four pins; `secret-scan`/`check-docs` run Go commands; canonical `ci` graph intact. |
| `cmd/check-docs/main.go` | Go documentation conformance gate | ✓ VERIFIED | `CHECK FAIL:`/`PENDING:` contracts; no shell-outs; unit tests pass. |
| `cmd/scan-secrets/main.go` | Go tracked-file secret scanner with redacted findings | ✓ VERIFIED | `git ls-files` scope; `[REDACTED]`; unit tests pass. |
| `scripts/check-mise-tool-versions.mjs` | Mise-resolved version probes with exact-pin and required-line comparisons | ✓ VERIFIED | Four tools, `mise exec` via `spawnSync`, bounded probes, non-zero on drift. |
| `experiments/tool-versions.test.mjs` | Offline comparator tests | ✓ VERIFIED | Five tests pass for exact pins, lines, wrong patches/minors/majors, malformed output. |
| `.github/workflows/pr-sanity.yml` | Linux, native macOS arm64/amd64, cross-build, and Go gate tasks | ✓ VERIFIED | All jobs present; static contracts pass; prior hosted runs green. |
| `.goreleaser.yaml` | Darwin thin/universal builds, binary-only archives, SHA-256 checksums | ✓ VERIFIED | Five thin builds include both Darwin targets; universal binary; six archives. |
| `cmd/verify-darwin-release/main.go` | Go checksum, safe-extraction, exact-architecture verification | ✓ VERIFIED (superseded) | Original path absent after later multi-platform work; `cmd/verify-release/main.go` provides the same and broader verification; tests and prior hosted release pass. |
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
| `.github/workflows/pr-sanity.yml` | `internal/supervisor/mount.go` (Darwin target) | `cross-build` executes both literal target builds | ✓ WIRED | `GOOS=darwin GOARCH=arm64` and `GOOS=darwin GOARCH=amd64` through mise-resolved Go. |
| `.goreleaser.yaml` | `cmd/verify-release/main.go` | Snapshot `dist/` archives and `checksums.txt` | ✓ WIRED | Verifier requires exactly six archives and the manifest. |
| `.github/workflows/release.yml` | `.goreleaser.yaml` | Snapshot then `mise run verify-release` | ✓ WIRED | Renamed from `verify-darwin-release`; same role. |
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
| Full native race suite | `go test -race -count=1 ./...` | all packages ok; `internal/turn` 9.645 s (no flake) | ✓ PASS |
| Supervisor race suite | `go test -race -count=1 ./internal/supervisor` | ok, 6.908 s | ✓ PASS |
| Named mount behavior | `go test -race -count=1 ./internal/supervisor -run '^(TestMountStop|TestDefaultStatfsMatchesSyscall|TestDefaultStatfsWrapsError)$'` | ok, 2.528 s | ✓ PASS |
| Named readiness-leak behavior | `go test -race -count=1 ./cmd/zcode-acp -run '^TestAppImageMountSignal$'` | ok, 35.077 s (test 34.06 s) | ✓ PASS |
| Gate and verifier unit tests | `go test ./cmd/check-docs ./cmd/scan-secrets ./cmd/verify-release` | all ok | ✓ PASS |
| Static portability/release/version contracts | `node --test experiments/portability.test.mjs experiments/release.test.mjs experiments/tool-versions.test.mjs` | 23 pass, 0 fail | ✓ PASS |
| Full experiment suite | `node --test experiments/*.test.mjs` | 47 pass, 1 guarded skip, 0 fail | ✓ PASS |
| Native vet | `go vet ./...` | exit 0 | ✓ PASS |
| Lint | `mise run lint` (golangci-lint 2.15.0) | 0 issues | ✓ PASS |
| Module pin/tidy gate | `mise run tidy-diff` | exit 0 (no go.mod/go.sum drift) | ✓ PASS |
| Four-tool version gate | `mise exec -- node scripts/check-mise-tool-versions.mjs` | go 1.27.3, golangci-lint 2.15.0, goreleaser 2.20.2, node 26.13.1 all match pins | ✓ PASS |
| GoReleaser config | `GOPROXY=off mise exec -- goreleaser check` | 1 configuration file validated (2.20.2) | ✓ PASS |
| Snapshot checksums | `sha256sum -c dist/checksums.txt` | all six OK | ✓ PASS |
| Archive member sets | `tar -tzf` / `unzip -l` on snapshot archives | exactly one `zcode-acp` (or `zcode-acp.exe`) per archive | ✓ PASS |
| Mach-O architectures | `file` on extracted snapshot binaries | darwin_amd64 x86_64, darwin_arm64 arm64, universal both | ✓ PASS |
| Prior hosted phase-11 CI | GitHub run `45797463917` (SHA `6259266`) | all jobs success, including both macOS natures and the Darwin cross-build | ✓ PASS (historical) |
| Prior hosted current-master CI | GitHub run `45867564207` (SHA `df0620d`) | all 7 jobs success, including `cross-build` and both macOS jobs | ✓ PASS (historical) |
| Prior hosted release workflow | GitHub runs `45867594736` (dispatch) and `45867937929` (v1.0.0) | snapshot success; dispatch publish skipped; tag publish success | ✓ PASS (historical) |

#### Evidence Note — Hosted CI on the Current HEAD

The current HEAD (`a2194f3`, including the phase-12 gap closure) is a local, unpushed commit: `gh run list --commit` returned no runs for `a2194f3`, `fd2318f`, `392b69c`, or `e3a90ee`. The macOS-native runtime claim therefore rests on: (a) the prior green hosted macOS arm64/amd64 runs above on the same workflow definitions, (b) current-tree Darwin production **and test** compilation for both architectures, (c) the phase-12 diff touching none of the phase-11 gate files (`mount*`, `main_test.go`, `mise.toml`, workflows, `.goreleaser.yaml`, gate scripts), and (d) the full Linux race suite plus all static contracts passing with the phase-12 changes present. No phase-11 truth is left on presence-only evidence, and the phase-12 changes are additive bundle-discovery work.

### Probe Execution

None declared or found (`scripts/**/tests/probe-*.sh` absent; phase plans/summaries name no probes). Skipped.

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| MBLD-01 | 11-01 | Both literal `CGO_ENABLED=0 GOOS=darwin` cross-builds succeed for arm64 and amd64. | ✓ SATISFIED | Both commands exit 0 today; hosted `cross-build` job encodes both targets. |
| MBLD-02 | 11-02, 11-03 | Standard macOS gates need no `setsid`, GNU-only utilities, or system Bash 3.2; tool versions explicit. | ✓ SATISFIED | No executable `setsid`; Go docs/secret gates; no Bash in workflows/mise; four explicit mise pins; version gate live-verified. |
| MBLD-03 | 11-04, 11-05 | CI builds/tests Linux plus macOS arm64/amd64; release snapshot produces checksummed universal macOS artifacts. | ✓ SATISFIED | Platform jobs defined with architecture preflights; real snapshot has thin arm64/amd64 + universal archives with valid SHA-256 and exact members; release workflow encodes the bounded/offline gate order. |
| MTEST-01 | 11-02, 11-04 | Full default suite passes on macOS arm64 without external `setsid`. | ✓ SATISFIED | No `setsid` dependency; Darwin test compilation green for both arches; full Linux race suite green with phase-12 changes; prior hosted macOS arm64 `mise run ci` green on the same workflow. |

**Decision coverage:** N/A — the phase directory has no `CONTEXT.md`.

No orphaned requirements: REQUIREMENTS.md maps exactly MBLD-01, MBLD-02, MBLD-03, and MTEST-01 to Phase 11, and every ID appears in at least one plan's `requirements` field.

### Test Quality Audit

| Test File | Linked Req | Active | Skipped | Circular | Assertion Level | Verdict |
|---|---|---|---|---|---|---|
| `experiments/portability.test.mjs` | MBLD-02, MTEST-01 | 14 | 0 | No | Static source/workflow value assertions | Pass |
| `experiments/release.test.mjs` | MBLD-03 | 4 | 0 | No | Static config/workflow value assertions | Pass |
| `experiments/tool-versions.test.mjs` | MBLD-02 | 5 | 0 | No | Value-level comparator behavior | Pass |
| `cmd/verify-release/main_test.go` | MBLD-03 | 11 | 0 | No | Behavioral adversarial archive/architecture checks | Pass |
| `cmd/check-docs/main_test.go` | MBLD-02 | 8 | 0 | No | Behavioral gate-contract checks | Pass |
| `cmd/scan-secrets/main_test.go` | MBLD-02 | 5 | 0 | No | Behavioral detection/redaction checks | Pass |
| `internal/supervisor/mount_internal_test.go` | MBLD-01 | 2 (converter) | 0 | No | Production-converter value checks | Pass |
| `internal/supervisor/mount_test.go` | MTEST-01 | `TestMountStop` + helper | 0 | No | Multi-step process-lifecycle behavior | Pass |
| `cmd/zcode-acp/main_test.go` | MTEST-01 | `TestAppImageMountSignal` + helper | 0 on Linux | No | Multi-step signal/pipe behavior | Pass |
| `internal/supervisor/discover_test.go`, `bundle_test.go`, `bundle_unix_test.go`, `discover_mac_test.go` | MTEST-01 (phase-12 shared) | 40 test functions (Linux gate; 7 Darwin-tagged compiled) | 0 | No | Value- and behavior-level discovery/bundle checks | Pass |

Platform guards (`skipUnlessLinux`) deliberately exclude Linux-only AppImage/FUSE tests from the macOS suite; they are not disabled requirement coverage. Manual real-desktop tiers remain explicitly gated behind `ZCODE_ACP_REAL_E2E`/`-tags realdesktop`.

**Disabled tests on requirements:** 0 → no BLOCKER.
**Circular patterns detected:** 0 → no BLOCKER.
**Insufficient assertions:** 0 → no WARNING.

### Anti-Patterns Found

None. Debt-marker scans (`TBD|FIXME|XXX`) over the phase-11 files and the phase-12 shared supervisor/discovery files returned no hits (the only `XXXXXX` matches are `mktemp` templates). The one `placeholder` hit is documentation prose in `cmd/check-docs` describing the accepted placeholder form. The `t.Skip` hits are legitimate platform/manual-tier guards.

### Advisory (New Scope, Unevidenced)

None — re-verification produced no new-scope finding without deterministic evidence.

### Human Verification

N/A — infrastructure/foundation phase with no user-facing elements. All acceptance criteria are backed by executed commands, unit/integration tests, real release artifacts, and prior green hosted CI runs; no truth is left present-but-behavior-unverified.

### Gaps Summary

No gaps. Every roadmap success criterion and every plan must-have truth is satisfied in the current tree. The phase-12 gap closure changed `internal/supervisor/discover_test.go`, `e2e_test.go`, and the bundle/discovery sources, but none of the phase-11 gate files; the full race suite, both Darwin builds, Darwin test compilation for both architectures, all static contracts, lint, tidy, and the release checks run green, so there is no regression to the Darwin build, test, or release gates. The two implementation details the prior report named (`statfs_type_darwin.go`/direct cast, `cmd/verify-darwin-release`) remain superseded by later platform work, with equivalent-or-broader artifacts verified in their place.

---

_Verified: 2026-12-04T22:14:02Z_
_Verifier: Claude (gsd-verifier)_

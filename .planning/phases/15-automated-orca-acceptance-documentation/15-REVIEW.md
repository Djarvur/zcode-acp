---
phase: 15-automated-orca-acceptance-documentation
reviewed: 2026-12-03T20:28:29Z
depth: standard
files_reviewed: 4
files_reviewed_list:
  - cmd/zcode-acp/macapp_test.go
  - cmd/zcode-acp/main.go
  - cmd/zcode-acp/text_test.go
  - README.md
findings:
  critical: 1
  warning: 3
  info: 3
  total: 7
  necessity: 0
status: issues_found
---

# Phase 15: Code Review Report

**Reviewed:** 2026-12-03T20:28:29Z
**Depth:** standard
**Files Reviewed:** 4
**Status:** issues_found

## Summary

Scope note: `check evaluation-scope --phase 15` returned `status: degraded`
(`source: phase-range`, `reason: no-task-commit-rows`, base `d4d8dea`). Phase 15
landed inside the single macOS squash commit `6259266` together with phases
11-16, so the resolver's file union spans the whole milestone and cannot isolate
this phase. I used the four plan-declared files above as the authoritative
scope and read cross-module context for the call chains and type contracts:
`internal/texttask/{auth,generate,selection}.go`,
`internal/acpfront/{auth,front,configoptions}.go`,
`internal/supervisor/{spawn,path,bundle,discover}.go`, the fake
scenario/golden fixtures, and `docs/protocol/app-server-dialect.md`.

Verification performed on this host: `go test ./cmd/zcode-acp -run
'TestOmpTextMacAppEndToEnd|TestOmpTextSelectionRebind' -count=1` passes; all
`TestOmpText*` pass; `go test ./internal/texttask ./internal/supervisor` passes;
`go vet ./cmd/zcode-acp ./internal/texttask ./internal/supervisor` is clean;
pinned golangci-lint 2.15.0 reports 0 issues on `./cmd/zcode-acp/...`; and
Windows/Darwin test-binary cross-compiles are clean.

The fake `.app` E2E and the README macOS guide are solid: the Node-default arm
records the exact launcher argv, both arms assert exact stdout/exit and a single
`workspace/generateText` with no ACP frames, and the macOS docs match the
Keychain, discovery, and launcher code. The blocker is in the central
production change: the account-level fallback hardcodes `low` without
consulting the selected model's advertised levels, so the level-strict backend
can refuse it (or receive an option for a model that has no reasoning levels at
all). The new tests cannot catch this because the fake accepts any level. Two
further warnings cover the unexercised explicit Electron override and the
duplicated `account:` prefix constant; three Info items are documentation,
formatting, and fixture-quoting cleanup.

## Critical Issues

### CR-01: Account level fallback fabricates `low` instead of using the model's advertised level

**File:** `cmd/zcode-acp/main.go:699-703` (constant `:100-104`)
**Classification:** BLOCKER

**Issue:** After the coding-plan rebind, `textRequest` fills every level-less
`account:*` selection with the hardcoded `defaultAccountReasoningLevel = "low"`.
The comment claims this is "the lowest advertised level", but the code never
reads the model's advertised levels. The backend validates level membership
strictly in both directions (`reasoning-level-missing` /
`reasoning-level-not-supported`, `docs/protocol/app-server-dialect.md:71`), and
the wrapper already recognizes the
`Reasoning level "..." is not supported by ...` refusal at
`internal/acpfront/front.go:1147-1151`. The repository's own account catalog
fixtures show models that do not advertise `low`:

- `internal/zcode/fake/testdata/scenarios/runtime-headers-pat.json:33` lists
  `account:zai-individual-coding-plan/GLM-5.3` with levels `high` and `medium`
  only, and `:35-36` lists `GLM-5.3-Flash` with no `reasoning` object at all.
- `internal/zcode/fake/testdata/scenarios/coding-plan-auth-cycle.json:27`
  repeats the high/medium-only set.

For a level-less selection of such a model — exactly Orca's default
`omp --print --mode text` shape this phase targets — the wrapper now sends an
unsupported level, and the call is refused instead of succeeding. For a model
with no reasoning levels it sends an option the model does not support at all.
`finishText` deliberately does not retry (`cmd/zcode-acp/main.go:578-588`), so
the text task exits 1. The phase's must-have ("Orca's level-less text
generators no longer fail before the model call") is therefore not reliably
met: the failure moves from "Reasoning level is required" to "not supported".

The rest of the codebase already refuses to fabricate levels:
`resolveTargetReasoningLevel` returns the confirmed current, then the model's
`DefaultLevel`, then the first advertised level, and emits **no** options for a
level-less model (`internal/acpfront/configoptions.go:279-310`);
`probePokeSetModel` applies the same DefaultLevel/first rule
(`internal/acpfront/auth.go:673-700`); and `snapshotDefaultLevel` reads the
backend-confirmed `DefaultLevel` (`internal/acpfront/front.go:1463-1483`). The
new fallback bypasses that invariant.

**Fix:** Remove the global constant from the request assembly. Resolve the
level from the backend-confirmed catalog for the selected provider/model, using
the same `DefaultLevel -> first advertised -> omit` chain. The coding-plan auth
probe already receives the catalog in its `session/create` reply
(`internal/acpfront/auth.go:610-645`), so capture that value (or record the
probe settings on `Front` and expose an accessor) and pass it into the text
request. Sketch:

```go
selection := texttask.ApplyCodingPlanRebind(sel, authMode)
if selection.ReasoningLevel == "" {
    // "" means the model advertises no levels: keep the omit shape.
    selection.ReasoningLevel = confirmedLevelFor(selection.ProviderID, selection.ModelID)
}
```

If the confirmed level cannot be obtained, fail with a coded, actionable error
(or keep the omit shape) rather than guessing a value; do not send `low` to a
model that does not advertise it.

## Warnings

### WR-01: The account fallback is only asserted against its own constant; no fixture validates the level contract

**File:** `cmd/zcode-acp/text_test.go:758-772`, `cmd/zcode-acp/macapp_test.go:166-182`
**Classification:** WARNING

**Issue:** The new subtest compares `req.Selection.ReasoningLevel` to
`defaultAccountReasoningLevel` itself, so changing the constant to any value —
including an unsupported one — still passes. The fake app-server does not
validate `reasoningLevel` (`cmd/zcode-acp/testdata/omp-text-e2e.json` contains
one generic `workspace/generateText` reply), and the `.app` E2E drives the
personal `OpenCodeGo/deepseek-v4.1-flash` selection, which never enters the
account fallback. Consequently no test runs a level-less account selection
through the wire against a level-strict validator: this review's CR-01 and any
future wrong default remain invisible to CI. The phase verification report
credits `TestOmpTextSelectionRebind` with the behavior, but the assertion is
tautological with the implementation.

**Fix:** Teach the fake scenario to reject a reasoning level outside the
selected model's advertised set (or add a focused fake that does so), then run
a level-less `account:...` selection through `omp --print --mode text` and
assert the wire carries the model's confirmed default/first level — or omits
`options` for a level-less model. Do not assert the production constant.

### WR-02: The "explicit Electron fallback" E2E cannot detect a broken disable flag

**File:** `cmd/zcode-acp/macapp_test.go:141-164`
**Classification:** WARNING

**Issue:** The fallback subtest sets `disableNodeLauncher: true` but never
writes the fake `node` fixture (`ompTextNodeFixture` is only called in the
Node-default subtest). With no `node` on the fixture `PATH`,
`SpawnArgvForInstall` chooses the Electron argv even if the
`ZCODE_ACP_DISABLE_NODE_LAUNCHER` check were deleted, so the test passes
regardless of whether the documented explicit override works. The Electron shim
also records only that it ran (it drops the entrypoint without capturing
`"$@"`), so the canonical fallback argv is not asserted in this E2E. The
subtest proves the "Node absent" branch, not the "explicit fallback" branch its
name and the phase's truth claim describe.

**Fix:** Install a fake `node` fixture in the fallback subtest as well, then
assert `node.marker` stays absent while `electron.marker` exists; a broken
disable check would run the node shim and fail the assertion. Record `"$@"` in
the Electron shim and assert the exact
`[<resolved entrypoint>, "app-server", "--stdio"]` argv.

### WR-03: The `account:` family prefix is duplicated across packages

**File:** `cmd/zcode-acp/main.go:100-104` (duplicate: `internal/texttask/auth.go:18-20`)
**Classification:** WARNING

**Issue:** `account:` is a cross-package selection-family literal. `texttask`
uses its own copy to choose the coding-plan auth method
(`internal/texttask/auth.go:33-46`), while `main.go` re-declares it for the
level fallback. If the two spellings drift (or a second account-family prefix
is added), a provider can be classified as account for authentication but skip
the level fallback in `textRequest`, reproducing the "Reasoning level is
required" failure this phase fixes — with no compiler or test failure. The
fallback also makes a decision the `texttask` package already owns without
going through its seam.

**Fix:** Export the predicate/constant from `internal/texttask` (for example
`func IsAccountProvider(providerID string) bool`) and use it in both places, or
move the level-fill decision into a `texttask` helper that `main.go` calls.

## Info

### IN-01: README claims the release workflow is inert and has no `.goreleaser.yaml`

**File:** `README.md:426`
**Classification:** INFO

**Issue:** The CI table says the `release` workflow is "goreleaser build +
publish; inert until the release flow lands (no `.goreleaser.yaml` yet)". The
file exists (added in this commit) and `.github/workflows/release.yml` now runs
a read-only multi-platform snapshot plus a tag-only publish job. The statement
is stale and factually false. It predates the macOS documentation hunk, so this
is an opportunistic correction rather than a regression introduced by the
phase's edits, but it is in the phase's documentation deliverable.

**Fix:** Update the row to name the snapshot and tag-only publish jobs and drop
the "inert"/"no `.goreleaser.yaml` yet" clause.

### IN-02: macOS limitations are buried inside the Version floor paragraph

**File:** `README.md:236-238`
**Classification:** INFO

**Issue:** The macOS limitations sentence follows the Version floor paragraph
without a blank line or lead-in, so it reads as part of the version-floor text
and is easy to miss in the middle of Troubleshooting. The content is accurate
(`FPLAT-02`/`FPLAT-03` are future requirements), but the placement weakens the
explicit-platform-limitations requirement the phase was asked to satisfy.

**Fix:** Move the sentence to its own paragraph — for example a bold
`**macOS limitations (this release)**` block under Platform support, or a
dedicated Troubleshooting item — keeping the three stated limitations.

### IN-03: Fixture shell scripts use Go `%q` as if it were POSIX shell quoting

**File:** `cmd/zcode-acp/macapp_test.go:53`, `:75`, `:91`
**Classification:** INFO

**Issue:** The fixture shim bodies interpolate paths with Go's `%q`, which
produces a Go string literal, not a shell-safe quoted string. `$`, backticks,
and control characters survive `%q` and are expanded/interpreted by `/bin/sh`,
so a temp path containing them can make the shim write or execute the wrong
path (or perform unintended expansions). Normal `t.TempDir()` paths are safe,
but a custom `TMPDIR` or an unusual test name can trip the fixture and produce
a confusing failure.

**Fix:** Pass the paths through environment variables and reference
`"$SCENARIO"`/`"$TRANSCRIPT"`/`"$MARKER"` in the shim, or implement POSIX
single-quote escaping (`'` → `'\''`).

---

_Reviewed: 2026-12-03T20:28:29Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_

---
phase: 261128-cwx
plan: "01"
subsystem: acp-bridge
tags: [acp, orca, session-resume, slash-command-catalog, available-commands-update, golang, tdd]

# Dependency graph
requires:
  - phase: "05 (SESS-01)"
    provides: Front.ResumeSession, which reattaches a backend session, validates id and cwd, and returns the backend-confirmed id that agentAdapter.ResumeSession delegates to
  - phase: "261125-n0j"
    provides: the sessionCapabilities.resume advertisement that makes the client restore a previously started chat through session/resume
  - phase: "v0.21.0 Phase 8 (CAT-01)"
    provides: the slash-command catalog (CatalogProvider, emitCommandCatalog, NoteCatalog) that was emitted after session/new only
provides:
  - 'ONE available_commands_update after each successful session/resume, addressed to the Handlers-returned id, from the same emitCommandCatalog call session/new uses; none after a refused resume'
  - 'TestSessionResumeEmitsCommandCatalog: the resume-arm catalog lock, red on the starting commit, green after the single production change'
  - 'the client reader rule recorded in docs/protocol/acp-client-dialect.md with source provenance at commit aa7e2b6f06b and the installed bundle names'
affects: ['261128-cwy (it edits the neighbours of agentAdapter.ResumeSession: Cancel and Prompt)', 'the Orca composer of a restored chat', 'any future change to emitCommandCatalog, the sink, or the catalog scanners']

actuals:
  tokens: 7319    # chars/4 over the realized diff (2623bf0..5f5ef9d, 29278 chars over eleven files)
  tasks: 3
  commits: 3      # measured: git rev-list --count 2623bf0..HEAD
plan_head_before: 2623bf0d7569d18e42e32dda772d6705d8365246
plan_head_after: 5f5ef9dded98e71d899f7180c0e778633eb6f709

tech-stack:
  added: []
  patterns:
    - 'A session-level frame that the client adopts by session id is emitted on every lifecycle path that opens the session, with the Handlers-returned id, never the request id'
    - 'Reader-modelled wire tests count frames from the raw ACP tee: only after the first request of the path under test, by decoded params.sessionId, never by substring'

key-files:
  created:
    - internal/acpfront/catalog_resume_test.go
  modified:
    - internal/acpport/agent.go
    - internal/acpport/types.go
    - docs/protocol/acp-client-dialect.md
    - README.md

key-decisions:
  - 'The resume emission uses the Handlers-returned id (the id every other frame of the session carries and the one the client matches the frame by), not the request id'
  - 'One production change only: agentAdapter.ResumeSession captures the returned id and calls emitCommandCatalog once after success; no retry, timer, goroutine or new symbol, and NewSession, Cancel, Prompt, wireError and the body of emitCommandCatalog are untouched'
  - 'The regression locks one frame addressed to the resumed id, a scanned skill and the model entry; it does not compare the resume frame with the session/new frame item for item and locks no workspace-level roots'
  - 'The dialect document cites the reader rule as source-read ([V-SRC ...]) with full Orca repository-root-relative paths at commit aa7e2b6f06b and the installed bundle names; the machine-specific timings stay in this SUMMARY'

patterns-established:
  - 'Catalog frame contract: ONE available_commands_update after each successful session/new and each successful session/resume, none after a refused resume'

requirements-completed: []

coverage:
  - id: D1
    description: 'After a successful session/resume the client receives exactly ONE available_commands_update addressed to the resumed id, positioned after the first session/resume request'
    verification:
      - kind: integration
        ref: 'internal/acpfront/catalog_resume_test.go#TestSessionResumeEmitsCommandCatalog'
        status: pass
    human_judgment: false
  - id: D2
    description: 'The resume catalog frame carries the scanned items: at least one skill (a name ending in -tools) and the /model entry whose input hint is the selector'
    verification:
      - kind: integration
        ref: 'internal/acpfront/catalog_resume_test.go#TestSessionResumeEmitsCommandCatalog'
        status: pass
    human_judgment: false
  - id: D3
    description: 'A refused session/resume emits no catalog frame; a second successful resume emits exactly one more; session/new still emits exactly one per call'
    verification:
      - kind: integration
        ref: 'internal/acpfront/catalog_resume_test.go#TestSessionResumeEmitsCommandCatalog'
        status: pass
      - kind: integration
        ref: 'internal/acpfront/catalog_emit_test.go#TestSessionNewEmitsCommandCatalog'
        status: pass
    human_judgment: false
  - id: D4
    description: 'The protocol dialect document and the README state that the catalog is emitted after session/new and after session/resume'
    verification:
      - kind: other
        ref: 'go run ./cmd/check-docs'
        status: pass
      - kind: other
        ref: 'Task 3 content gates, three sed/grep counts (.planning/tdd/261128-cwx-task3-gates.txt block [2])'
        status: pass
    human_judgment: false
  - id: D5
    description: 'In the Orca composer, a chat restored through session/resume lists the slash commands without waiting on a discovery scan'
    verification: []
    human_judgment: true
    rationale: 'Needs the rebuilt bridge installed where Orca launches it from and a look at the live composer; the executor may not replace the installed bridge or restart Orca, and no live check was run'

duration: 30min
completed: 2026-11-28
status: complete
---

# 261128-cwx: Slash-command catalog on the resume path Summary

**The one `available_commands_update` catalog frame is now emitted after `session/resume` as well as after `session/new`, from a single `emitCommandCatalog` call in `agentAdapter.ResumeSession`, locked by a regression test that was red on the starting commit and green after that one change.**

## Performance

- **Duration:** about 30 min
- **Started:** 2026-11-28T12:32:11Z
- **Completed:** 2026-11-28T13:05Z (approximately; the SUMMARY was written after the last gate run at 13:01Z)
- **Tasks:** 3
- **Files modified:** 11 (the five declared files plus six evidence files under `.planning/tdd/261128-cwx-*`)

## Root cause, with evidence labels

The list disappeared for restored chats because the client now restores them through `session/resume`, and the bridge emitted the catalog on `session/new` only.

1. The bridge emitted the catalog in exactly one place: `agentAdapter.NewSession` called `emitCommandCatalog`; `agentAdapter.ResumeSession` delegated to the front, discarded the returned id and returned `{}`. **Verified by the executor at the starting commit 2623bf0**: read in `internal/acpport/agent.go`, and reproduced by the RED run (zero catalog frames after one successful resume, `.planning/tdd/261128-cwx-task1-red.txt`).
2. Since 74016b7 (261125-n0j) `initialize` advertises `sessionCapabilities.resume`, and the client's session setup then selects `session/resume` for any launch that carries a saved session id; before that commit the reopen attempt failed with -32601 and the client fell through to `session/new`, which emitted the catalog. Label: **verified** (claim C1 below). The executor re-read the selection rule at the cited commit and in the installed bundle; it did not re-run the client.
3. A restored chat therefore has no live command list; the client's reader takes a running chat's commands from that chat's own session and adopts only `available_commands_update` frames whose `sessionId` equals the id it resumed. With no live list it falls back to a disposable discovery scan bounded at 9 s. The reader rule is labeled **inferred** (claims C3, C4): it was read in the public source and in the installed bundle, which agree, but no designated second source records it. The scan itself is **verified** (C5).
4. That fallback is marginal on this machine (a local observation, C11): the same disposable round trip measured 5.3-8.5 s on 2026-11-27/28 against 2.0-4.4 s on 2026-11-22/23, against a 9 s budget. Which step is slow and whether any scan actually timed out are **inferred and not observed** (C12, C13).

So a restored chat lost the reliable supplier (its own `session/new` emission, which it no longer gets) and came to depend on a marginal one.

### Verdicts on the three candidates

| Candidate | Verdict | Who checked it |
|-----------|---------|----------------|
| (a) no catalog emission on the resume path | HOLDS; this is the regression, and it is what the change fixes | Executor: source read at 2623bf0 plus the RED run |
| (b) emission outside the client's discovery window | Does not hold as stated (the two announce-timing commits do not move the emission; the window is marginal because `session/new` got slower) | Planner only; not re-checked by the executor |
| (c) empty or rejected catalog | Does not hold | Planner's source read; the executor saw the frame carry the fixture skill and the model entry on the fake wire only |

### Claims table (labels as the plan recorded them, with both sources of each verified claim)

The executor re-checked only the rows marked in the last column. Everything else is inherited from the plan with its label.

| # | Claim | Label | Sources | Executor re-check |
|---|-------|-------|---------|-------------------|
| C1 | A chat reopened with a saved session id goes through `session/resume` when `sessionCapabilities.resume` is non-null and `loadSession` is false; with neither advertised the setup throws -32601 and the handshake falls through to `session/new` | verified | `experiments/captures/EXP-ORCASRC-01.jsonl` line 18 (v1.4.262); `docs/protocol/acp-client-dialect.md`, "Session restoration" and "Load-bearing method set" item 4. Public source at aa7e2b6f06b; installed 1.4.280 chunks `antigravity-chat-route-DP7u0C1q.js` and `structured-agent-session-host-assembly-Cu5vgS2s.js` (function `Cz`) | Re-read: the rule and the -32601 throw at `src/main/acp/protocol/acp-session-setup.ts` L72-L98; in the mounted installed build the rule and the throw sit in `antigravity-chat-route-DP7u0C1q.js`. Capture line 18 read and matches |
| C2 | `launch.resume` is set for any chat whose record carries a provider handle; no capability gate at that point | inferred | Public source at aa7e2b6f06b (`src/main/acp/launch/acp-structured-launch-resolution.ts`) and the installed bundle; one designated leg only (capture line 9 cites the file for the chat argv). Unchecked: an independent second source | None |
| C3 | For a restored chat the client creates the live lane keyed by the resumed id BEFORE sending `session/resume`, and adopts `available_commands_update` only when `notification.sessionId` equals the lane's `translator.providerSessionId` | inferred | Public source at aa7e2b6f06b: `src/main/acp/session/start/acp-structured-handshake.ts`, `src/main/acp/timeline/acp-session-event-routing.ts`; installed bundle functions `Cz` and `Vz`. One designated leg only (capture lines 18 and 34 cite the handshake file for other facts). Supporting, reporter-level: the first comment on Orca #46401. Unchecked: an independent second source | Re-read both files (handshake L126: `input.lanes.create(resume.sessionId, true)` before `connection.start`; routing L17-L30: the `providerSessionId` comparison). Read `Cz` and `Vz` in `structured-agent-session-host-assembly-Cu5vgS2s.js`; both agree. This adds no designated second source, so the label stays inferred |
| C4 | The composer's list is the live session's list when it has one (even an empty one); only when the live list is undefined does it read the at-rest discovery scan | inferred | Public source at aa7e2b6f06b: `src/main/native-chat/agent-session-wire/options/structured-agent-session-command-reads.ts`; installed bundle function `Rl`. One designated leg only. Unchecked: an independent second source, and the live composer | Re-read the file (L7-L19: `readCommands` first, `atRestCommands` only when undefined). Read `Rl` in the same chunk; it agrees. The label stays inferred, and the live composer was not looked at |
| C5 | The at-rest scan runs a disposable process (`--session-dir <folder>`), calls `initialize` then `session/new`, stashes a catalog frame that arrives before the session id is known, and returns its list only after the `session/new` response; budget `scanTimeoutMs: 9e3` | verified | `experiments/captures/EXP-ORCASRC-01.jsonl` line 9 (v1.4.262: the disposable at-rest command-discovery session); `docs/protocol/acp-client-dialect.md`, "The slash-command catalog surface" and "Launch contract". Public source at aa7e2b6f06b: `src/main/acp/discovery/acp-session-discovery.ts`, `src/main/acp/discovery/acp-at-rest-commands.ts`; installed bundle `xh` and `Sh`. Read in source and bundle only: the stash of an early frame | Read `scanTimeoutMs: 9_000` at `acp-at-rest-commands.ts` L56. Read `xh` (the scan, with the early-frame stash and `9e3`) and found `Sh` compiled as a class (`var Sh=class extends Ll`) wired as the launch's `atRestCommands` provider, both in `structured-agent-session-host-assembly-Cu5vgS2s.js`. Capture line 9 read and matches. `acp-session-discovery.ts` was confirmed to exist at the commit and not read |
| C6 | The omp preset still registers that scan (`modelDiscovery.kind: "session"`, `sessionFolderArgs: ["--session-dir", folder]`) | verified | `experiments/captures/EXP-ORCASRC-01.jsonl` line 6 (`src/main/acp/launch/acp-launch-registry.ts` L120-153 at v1.4.262); `docs/protocol/acp-client-dialect.md`, "Launch contract". Public source at aa7e2b6f06b; installed chunk `native-chat-edit-patch-files-kuiHLOu2.js` | Capture line 6 read and matches; the source and the bundle were not re-read |
| C7 | The catalog frame validates against the client's schema and every item is kept | verified | `docs/protocol/acp-client-dialect.md`, "The slash-command catalog surface" (item shape), with the committed capture `experiments/captures/v021-catalog-vm-menu.png`; public source at aa7e2b6f06b; installed bundle chunk `antigravity-chat-route-DP7u0C1q.js` | None beyond the fake-wire frame shape the regression decodes |
| C8 | A running chat's composer shows "No matching commands" when the agent's list never reaches it | verified | Orca issues #46401 (closed 2026-11-27) and #37478 (closed 2026-11-05), read through `gh` by the planner; `docs/protocol/acp-client-dialect.md`, "The slash-command catalog surface" | None |
| C9 | ACP: an agent advertising resume lets clients reconnect without replaying the history, and the agent MUST NOT replay the history through session/update before responding | verified | Spec page https://agentclientprotocol.com/protocol/v1/session-setup ("Resuming sessions", "Resuming a session"); tracker agentclientprotocol/agent-client-protocol#1378 (maintainer comment of 2026-06-08: "Both resume the session, load just also replays the events."); also in the dialect document, "Session restoration" | None; not re-fetched by the executor |
| C10 | One current-commands frame on resume complies with that MUST NOT (it is not history); the spec says nothing about available commands after resume; the client's catch-up ignores a catalog frame that precedes any message root | inferred | The planner's reading of the quoted spec text; `src/main/acp/history/acp-history-replay.ts` read in the public source only, not in the installed bundle | None |
| C11 | The disposable `initialize` to `session/new` round trip costs 5.3-8.5 s now (plateau 7.5-7.8 s, spikes 10-26 s) versus 2.0-4.4 s on 2026-11-22/23 | verified as a local observation | The client's own trace log (`agentModelCatalog.discovery` spans for `omp`, 61 samples 2026-11-22..28), read by the planner. A proxy for the command scan, not a measurement of it | None; not re-measured by the executor |
| C12 | Which step makes `session/new` slow (backend spawn before the ACP loop, or the silent auth chain bounded at 7 s) | inferred | Not measured; only the total is known | None |
| C13 | Individual discovery scans time out on this machine | inferred | Not observed: the scan's failure text goes to the main process stderr, not the trace log | None |
| C14 | The affected chats are restored (resumed) chats; brand-new chats still get the list from their own `session/new` | inferred | Follows from C1-C4 and the unchanged `session/new` path; not observed live | None |

**What remains inferred:** C2, C3, C4, C10, C12, C13, C14. The two that carry the fix's rationale are C3 and C4 (the reader rule). They now rest on three agreeing reads (the plan's, and the executor's re-read of the same public source and the same installed bundle), not on a designated second source or a live observation.

### Discrepancy kept from the plan

The coordinator context calls the local Orca clone "the running build v1.4.280 at commit 16dc39cfb7b". The clone next to this repository is at aa7e2b6f06b and the executor found that commit there; the installed build's version string was not re-read. The two chunk names the plan attributes to 1.4.280 are present in both mounted Orca images on this machine, which is what ties the executor's bundle reads to the build the plan describes.

## Accomplishments

- A chat restored through `session/resume` now receives the catalog on that path: exactly one `available_commands_update` per successful resume, addressed to the resumed id; a refused resume emits none.
- `session/new` is unchanged: still exactly one frame per call; the three v0.21.0 catalog locks and both resume locks stay green under the race detector.
- The regression `TestSessionResumeEmitsCommandCatalog` locks the behavior the way the client's reader sees it.
- The protocol dialect document and the README state the both-paths contract, with the reader rule cited to its source.

## Task Commits

1. **Task 1: Add the failing resume catalog regression (RED)** - `c99d000` (test)
2. **Task 2: Emit the catalog on the resume path (GREEN)** - `cdbad2e` (feat)
3. **Task 3: Document the resume arm and run the full gates** - `5f5ef9d` (docs)

Starting commit `2623bf0` (recorded in `.planning/tdd/261128-cwx-base.txt`); three commits measured.

## Files Created/Modified

- `internal/acpfront/catalog_resume_test.go` (new) - `TestSessionResumeEmitsCommandCatalog` and its helpers.
- `internal/acpport/agent.go` - `agentAdapter.ResumeSession` captures the Handlers-returned id and calls `emitCommandCatalog` once after success; corrected doc comments on `ResumeSession`, `CatalogProvider` and `emitCommandCatalog`.
- `internal/acpport/types.go` - the `NoteCatalog` comment names both lifecycle paths and drops the create-path-only statement.
- `docs/protocol/acp-client-dialect.md` - "Session restoration" gains the catalog paragraph with provenance; "The slash-command catalog surface" covers the resume path.
- `README.md` - section 5: one frame per session open, after every `session/new` and `session/resume`.
- `.planning/tdd/261128-cwx-base.txt`, `-task1-red.txt`, `-task1-red.json`, `-task2-green.txt`, `-task3-gates.txt`, `-changed.txt` - evidence (see below).

## TDD Gate Compliance

| RED | GREEN | REFACTOR | Status |
|-----|-------|----------|--------|
| `c99d000` | `cdbad2e` | none needed (Task 3 is documentation and gates) | Pass |

- The RED commit touches `internal/acpfront/catalog_resume_test.go` (`*_test.go`).
- The GREEN commit descends from the RED commit, and no `feat(261128-cwx)` commit precedes the test.
- The TDD runtime gate was checked before the implementation step: failing-test commit present, RED evidence `RED_EVIDENCE_OK`, semantic assessment passed, no implementation commit yet.

### RED

- **Test written:** `TestSessionResumeEmitsCommandCatalog` (internal/acpfront/catalog_resume_test.go).
- **Why it failed:** `agentAdapter.ResumeSession` emitted no catalog frame, so after `session/new` and one successful `session/resume` the client's reader counted zero frames addressed to the resumed id.
- **Command and result:** `go test -race -count=1 -run '^TestSessionResumeEmitsCommandCatalog$' ./internal/acpfront`, exit 1, `--- FAIL: TestSessionResumeEmitsCommandCatalog` at catalog_resume_test.go:48: "after one resume the client collected 0 catalog frames addressed to sess_fix1, want exactly ONE".
- **Classifier:** `gsd_run check tdd-red-evidence .planning/tdd/261128-cwx-task1-red.json --raw` returned `RED_EVIDENCE_OK` (1 test, 0 pass, 1 fail, target matched, format go-test, no report errors).
- **Semantic assessment:** genuine RED. The package compiled and loaded, the target test ran (0.01 s) and failed on the planned assertion, the zero-frames count after the first successful resume. The front's own log line "session resumed session=sess_fix1" precedes the assertion, so the zero is a missing emission and not a failed resume. No compile, fixture, scenario or unrelated failure. The assertions after the first count were not reached, as the plan expects.
- **Evidence:** `.planning/tdd/261128-cwx-task1-red.txt` (command, exit code, unmodified console output) and `.planning/tdd/261128-cwx-task1-red.json` (the same output byte-for-byte in its `output` field, plus command, exitCode, targetTest, targetFile, expected, actual and semanticAssessment).

### GREEN

- **Implementation:** `agentAdapter.ResumeSession` keeps the id the front returns and calls `emitCommandCatalog(ctx, sessionID)` once, after the success check and before returning the SDK zero response. Nothing else changed in behavior.
- **Result:** the same command with `-v` gives `--- PASS: TestSessionResumeEmitsCommandCatalog (0.02s)`; the front's log shows two "session resumed" lines (two successful resumes) and the refused one never reaches the backend.
- **Evidence:** `.planning/tdd/261128-cwx-task2-green.txt` (the verbose target run, the focused locks, both package race suites, lint).

### REFACTOR

None. Task 3 changed documentation only.

## Commands and Gates

Every command below was run from the repository root, on the working tree that its task then committed without further change.

**Task 1 (RED)**

| Command | Result |
|---------|--------|
| `go test -race -count=1 -run '^TestSessionResumeEmitsCommandCatalog$' ./internal/acpfront` | exit 1, target test failed on the zero-frames count (RED) |
| `gsd_run check tdd-red-evidence .planning/tdd/261128-cwx-task1-red.json --raw` | `RED_EVIDENCE_OK` |
| `ls internal/acpfront/catalog_resume_test.go \| grep -c .` | 1 (want >= 1) |
| `git diff --quiet -- internal/acpport/agent.go internal/acpport/types.go docs/protocol/acp-client-dialect.md README.md` | exit 0 (no production or documentation change) |
| `go test -race -count=1 -run '^(TestSessionNewEmitsCommandCatalog\|TestSessionNewEmitsCommandRoots\|TestSessionNewCatalogNoRoots\|TestResume\|TestOrcaCapabilityGateUsesResume)$' ./internal/acpfront` | ok, 1.289 s |
| `golangci-lint run ./internal/acpport/... ./internal/acpfront/...` (added by the executor, see notes) | 0 issues |

**Task 2 (GREEN)**

| Command | Result |
|---------|--------|
| `go test -race -count=1 -run '^(TestSessionResumeEmitsCommandCatalog\|TestSessionNewEmitsCommandCatalog\|TestSessionNewEmitsCommandRoots\|TestSessionNewCatalogNoRoots\|TestResume\|TestOrcaCapabilityGateUsesResume)$' ./internal/acpport ./internal/acpfront` | ok (acpport: no tests to run), ok 1.446 s |
| `emitCommandCatalog` count in the `ResumeSession` body | 1 (want exactly 1) |
| `emitCommandCatalog` count in the `NewSession` body | 1 (want exactly 1) |
| `session/resume` count in the `NoteCatalog` comment | 1 (want >= 1) |
| Old create-path-only statement in the `NoteCatalog` comment | 0 (want exactly 0) |
| `go test -race -count=1 ./internal/acpport ./internal/acpfront` | ok 5.091 s, ok 125.017 s, no race report |
| `golangci-lint run ./internal/acpport/... ./internal/acpfront/...` | 0 issues |

**Task 3 (documentation and full gates)** - recorded in `.planning/tdd/261128-cwx-task3-gates.txt`

| Command | Result |
|---------|--------|
| `go run ./cmd/check-docs` | exit 0, no output |
| Session restoration section names `available_commands_update` | 1 (want >= 1) |
| Catalog surface section names `session/resume` | 2 (want >= 1) |
| README section 5 names `session/resume` | 1 (want >= 1) |
| `go build ./...` | exit 0 |
| `go vet ./...` | exit 0 (the first whole-tree vet run for this change; the plan had not run it) |
| `golangci-lint run` (whole repository) | 0 issues |
| `go test -race -count=1 ./internal/acpport ./internal/acpfront` | ok 5.095 s, ok 124.899 s, no race report |
| Scope gate (verbatim from the plan) | exit 0; zero paths outside `files_modified` and the two exempted groups |

The scope gate was run once before the Task 3 commit (nine paths, all exempt or declared) and re-run on the committed tree (eleven paths: the five declared files and six evidence files; zero outside the exemptions). `go.mod` and `go.sum` are unchanged.

## Lock scope of the regression

`TestSessionResumeEmitsCommandCatalog` locks exactly this:

- after `session/new` and one successful `session/resume`, exactly ONE `available_commands_update` whose decoded `params.sessionId` is the resumed id, recorded after the first `session/resume` request on the wire;
- that frame is the `available_commands_update` variant, carries at least one skill (a name ending in `-tools`) and the `model` entry whose `input.hint` is `<selector>`;
- a resume the front refuses (a relative cwd) returns an error and adds no frame; a second successful resume adds exactly one.

It does **not** lock, and no other test does:

- item-for-item identity between the resume frame and the `session/new` frame (this follows from the code, since both paths call `emitCommandCatalog`, not from a test);
- workspace-level command and skill roots on either path (no test in `internal/acpfront` mentions `WorkspaceCatalogRoots` or `WorkspaceCommandRoots`);
- that the resume frame arrives inside any client-side time window.

The existing zero-update resume locks (`TestResume`, `TestOrcaCapabilityGateUsesResume`) measure streamed turn content, which the harness keeps apart from the catalog frame by design, so they stay green and still mean "no history replay".

## Decisions Made

- Followed the plan as specified. The one production decision it leaves to the executor, which id to emit for, was made as the plan directs: the Handlers-returned id.

## Deviations from Plan

**No Rule 1-4 deviation.** Nothing was fixed, added or restructured outside the plan: no bug was found, no functionality was missing, nothing blocked a task, and no architectural choice arose.

### Execution notes (choices inside the plan's scope, listed so the coordinator can judge them)

1. **Evidence files beyond the two the plan names.** `.planning/tdd/261128-cwx-task2-green.txt` (the plan lists "GREEN verification results" as a Task 2 artifact without naming a file; the batch's return format asks for GREEN evidence file paths) and `.planning/tdd/261128-cwx-task3-gates.txt` (the Task 3 gate record). `.planning/tdd/261128-cwx-base.txt` was committed with Task 1, which produces it, per the plan's rule that each evidence file is committed with the task that produces it. `.planning/tdd/261128-cwx-changed.txt` is written by the plan's own scope-gate command and was committed with Task 3. All six sit under the evidence prefix the scope gate exempts.
2. **Test structure.** Besides the five helpers the plan names, the test file adds a small decode helper (`catalogFrameSessionID`), a `findCommand` helper and the `availableCommand` decode type, and reuses two existing package helpers: `catalogUpdateLines` (catalog_emit_test.go) to pick the inbound lines that carry the catalog discriminant, and `newLifecycleSession` (lifecycle_test.go) for the `session/new` open. Reason: keep every function under 60 lines and avoid repeating the discriminant literal, since `goconst` is package-wide. The selection of frames is still by decoded `params.sessionId`, as the plan requires.
3. **Lint run during Task 1.** The plan lists lint under Task 2 only; it was also run before the RED commit so a lint trap could not land in it.
4. **Bundle names in the dialect document.** The plan names the two chunks and five functions without saying which chunk holds which. Before writing the paragraph the executor read the mounted installed build (read-only) and wrote what it found: `Cz`, `Vz`, `Rl`, `xh` and `Sh` are in `structured-agent-session-host-assembly-Cu5vgS2s.js`, the selection rule is in `antigravity-chat-route-DP7u0C1q.js`, and `Sh` is a class.
5. **Starting commit.** The plan's objective says "red on HEAD 07d1152"; the item started from 2623bf0, the same tree plus the commits of 261128-cwv, as the plan's base-record instruction anticipates.
6. **The defect ledger was not written.** `.planning/WINDOWS.md` is outside this item's scope-gate exemptions, the executor may not commit planning artifacts, and the rows for 261128-cwv in it are coordinator-worded and were committed by the coordinator in 2623bf0. The proposed row is under "Notes for the Coordinator" below.

## Issues Encountered

None that changed the outcome. Two slips of the executor's own tooling were caught before anything was committed: a read-only extraction script reported empty function bodies because of an argument-handling bug (fixed and re-run), and the first draft of the Task 3 gate record lost a `$p` from one recorded command line (regenerated from the captured runs).

## Known Stubs

None. The stub-pattern scan over the added lines finds only ordinary Go syntax and the word "placeholder" in a comment that describes the real wire hint `<selector>`.

## Threat Flags

None. No file changed here introduces a network endpoint, an auth path, a file access pattern or a schema change beyond what the plan's threat model lists. The register's mitigations hold as planned:

- T-01: the frame carries what `session/new` already sends, and only after the front's validation; the refused-resume arm of the regression pins that a refused resume emits nothing.
- T-02: the frame is emitted with the Handlers-returned id; the regression decodes `params.sessionId`.
- T-03: one catalog scan per successful resume, no retry, timer or goroutine; the regression pins exactly one frame per resume.
- T-04 (accepted): the no-replay locks stayed green.
- T-SC: `go.mod` and `go.sum` are unchanged; nothing was installed.

## User Setup Required

None for configuration. The user's live check is below.

## Human Check (user-run; not performed by the executor)

After the batch lands and the rebuilt `zcode-acp` is installed where Orca launches it from:

1. Reopen an existing chat (one Orca restores through `session/resume`).
2. Type `/` in the composer. Expected: the wrapper's command and skill list appears, without the wait a discovery scan would need and without "No matching commands".
3. Open a brand-new chat and repeat. Expected: the same list.

If the list is missing in step 2 only, the reader rule (claims C3, C4) is the first thing to re-read in the installed client.

## Open observations (not verified by this item)

- **Which step makes `session/new` slow on this machine** (C12): not measured; only the total round trip is known.
- **Whether individual discovery scans time out** (C13): not observed; the scan's failure text goes to the main process stderr, not to the trace log.
- **The live composer look**: the user's step, above.
- **The local timing observation** (C11), kept out of the protocol document as the plan directs: the client's trace log shows the disposable `initialize` to `session/new` round trip for `omp` at 5.3-8.5 s on 2026-11-27/28 (plateau 7.5-7.8 s, spikes 10-26 s) against 2.0-4.4 s on 2026-11-22/23; 61 samples; a proxy for the command scan and not a measurement of it. Read by the planner, not re-measured by the executor.

## Notes for the Coordinator (outside this item)

- **Merge note for 261128-cwy.** This item changed only the body of `agentAdapter.ResumeSession` (capture the returned id, one `emitCommandCatalog` call) and the doc comments of `ResumeSession`, `CatalogProvider` and `emitCommandCatalog` in `internal/acpport/agent.go`, plus the `NoteCatalog` comment in `internal/acpport/types.go`. `NewSession`, `Cancel`, `Prompt`, `wireError` and the body of `emitCommandCatalog` are untouched.
- **Proposed ledger row, not written by the executor** (`gsd_run windows append --kind unrun-verify --phase 261128-cwx --file internal/acpport/agent.go`): "Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a successful session/resume emits exactly one available_commands_update addressed to the resumed id (cdbad2e). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, reopening an existing chat lists the slash commands in the composer without waiting on a discovery scan." No stub, skipped test, unrun plan gate or Rule 1-4 deviation needs a row.
- **Re-running the scope gate modifies a tracked file.** The plan's gate command redirects `git diff --name-only` into `.planning/tdd/261128-cwx-changed.txt`, which is now committed with the nine-path list it produced before the Task 3 commit. A re-run on the committed tree rewrites it with eleven paths (the same nine plus the gate record and the list itself) and shows it as modified; the gate still exits 0 and every path is inside the exemptions.

## Self-Check: PASSED

- Files exist: `internal/acpfront/catalog_resume_test.go` and the six evidence files under `.planning/tdd/261128-cwx-*`.
- Commits are ancestors of HEAD: `c99d000`, `cdbad2e`, `5f5ef9d`.
- The working tree holds no change of this item: only the untracked planning directories remain (this item's, the batch's, and the other items').

---
*Quick item 261128-cwx, batch 261128-cwu*
*Completed: 2026-11-28*

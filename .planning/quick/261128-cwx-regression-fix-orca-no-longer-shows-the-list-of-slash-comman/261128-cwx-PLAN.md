---
phase: 261128-cwx
plan: 01
type: tdd
wave: 1
depends_on: []
files_modified:
  - internal/acpfront/catalog_resume_test.go
  - internal/acpport/agent.go
  - internal/acpport/types.go
  - docs/protocol/acp-client-dialect.md
  - README.md
autonomous: true
must_haves:
  truths:
    - After a successful session/resume the client receives exactly ONE session/update whose update.sessionUpdate is available_commands_update and whose params.sessionId is the resumed session id.
    - The resume catalog frame carries scanned catalog items — at least one skill (a name ending in -tools) and the model entry whose input.hint is the selector placeholder.
    - A refused session/resume emits no catalog frame, and a second successful resume emits exactly one more.
    - session/new still emits exactly one catalog frame per call, and the existing resume, lifecycle and no-replay locks stay green.
    - The protocol dialect document and the README state that the catalog is emitted after session/new and after session/resume.
  artifacts:
    - path: internal/acpfront/catalog_resume_test.go
      provides: TestSessionResumeEmitsCommandCatalog — the resume-arm catalog regression modelled on the client's reader rule as read in its source (claim C3)
    - path: internal/acpport/agent.go
      provides: agentAdapter.ResumeSession emits the command catalog once after a successful reattach; truthful comments on CatalogProvider and emitCommandCatalog
    - path: internal/acpport/types.go
      provides: the NoteCatalog comment names both lifecycle paths
    - path: docs/protocol/acp-client-dialect.md
      provides: the resume-arm emission and the client's reader rule with source provenance
    - path: README.md
      provides: the user-facing statement that the catalog rides every session/new and session/resume
  key_links:
    - from: internal/acpport/agent.go
      to: internal/acpfront/catalog_resume_test.go
      via: agentAdapter.ResumeSession calls emitCommandCatalog with the Handlers-returned id; the test decodes params.sessionId on the composed ACP tee
    - from: internal/acpport/agent.go
      to: internal/acpfront/front.go
      via: Front.CommandCatalog supplies the items for the resumed session's cwd through the same CatalogProvider callback session/new uses
    - from: internal/acpfront/catalog_resume_test.go
      to: internal/acpfront/loop_test.go
      via: reuses mustLoadScenario and teeLineIndex, both defined in loop_test.go; mustLoadScenario loads internal/zcode/fake/testdata/scenarios/session-lifecycle.json, whose session/resume rule answers the requested id sess_fix1
---

<objective>
Make the slash-command and skills catalog reach the composer again for chats that the client restores through `session/resume`: emit the one `available_commands_update` frame on the resume path, exactly as `session/new` already does, and lock it with a regression test that is red on HEAD 07d1152.

Purpose: since 74016b7 advertised `sessionCapabilities.resume`, the client reopens any previously started chat through `session/resume`, and that path emitted no catalog, so a restored chat arrived with no command list of its own.

Output: one production change in `agentAdapter.ResumeSession` (internal/acpport/agent.go), comment corrections, one new regression test file, and two documentation updates. No change to the front, the sink, the catalog scanners, the session/new path, or any dependency.
</objective>

<execution_context>
@$HOME/.zcode/gsd-core/workflows/execute-plan.md
@$HOME/.zcode/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/PROJECT.md
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/acpport/agent.go
@internal/acpport/types.go
@internal/acpfront/catalog_emit_test.go
@internal/acpfront/lifecycle_test.go
@internal/acpfront/loop_test.go
@internal/acpfront/harness_test.go
@internal/acpfront/lifecycle.go
@docs/protocol/acp-client-dialect.md
@README.md
@.planning/quick/261125-n0j-advertise-acp-sessioncapabilities-resume/261125-n0j-PLAN.md

## Root cause at HEAD 07d1152 (identified with evidence)

The list disappeared for restored chats because the client now restores them through `session/resume`, and the bridge emits the catalog on `session/new` only.

1. The bridge emits the catalog in exactly one place: `agentAdapter.NewSession` calls `emitCommandCatalog` (internal/acpport/agent.go). `agentAdapter.ResumeSession` delegates to the front, discards the returned id and returns `{}` — no emission. Verified by reading HEAD.
2. Since 74016b7 (261125-n0j) `initialize` advertises `sessionCapabilities.resume`. The client's session setup then selects `session/resume` for any launch that carries a saved session id; before that commit neither load nor resume was advertised, the reopen attempt failed with -32601, and the client fell through to `session/new`, which emitted the catalog. Verified: two designated sources (the source capture EXP-ORCASRC-01 line 18 and the dialect document's Session restoration section) and the public source at aa7e2b6f06b agree with the installed bundle (claim C1).
3. A restored chat therefore has no live command list, and the client's composer reads a running chat's commands from that chat's own session first. It adopts only `available_commands_update` frames whose `sessionId` equals the id it resumed. With no live list it falls back to a disposable discovery scan bounded at 9 s. The scan is verified by two designated sources (claim C5). The reader rule itself (claims C3, C4) was read in the public source at aa7e2b6f06b and in the installed bundle, which agree, but no designated second source records it, so it is labeled inferred.
4. That fallback is not reliable enough to rescue restored chats: the scan needs the `session/new` RESPONSE inside 9 s, and the same disposable round trip measured 5.3–8.5 s on this machine on 2026-11-27/28, against 2.0–4.4 s on 2026-11-22/23. Local observation from the client's own trace log; whether any individual scan timed out was NOT observed.

So a restored chat lost both the reliable supplier (its own `session/new` emission, which it no longer gets) and came to depend on a marginal one.

### Verdict on the three candidates

| Candidate | Verdict | Evidence |
|-----------|---------|----------|
| (a) resume path without a catalog emission | HOLDS — this is the regression | HEAD code; EXP-ORCASRC-01 line 18 and the dialect document's Session restoration section; client setup and handshake in the public source at aa7e2b6f06b and in the installed 1.4.280 bundle (C1) |
| (b) emission outside the client's discovery window | DOES NOT HOLD as stated; the window is marginal for a different reason | 261125-r6o (91d25cf) and 261125-s7k (dcf69c9) do not touch the emission's position (diff read: they only route both lifecycle paths through `newSessionMachine` and add prompt-time cancel grace and orphan recovery). The window is marginal because `session/new` got slower, see item 4 |
| (c) empty or rejected catalog | DOES NOT HOLD | The item shape the dialect document records (C7) and the frame shape in the public source at aa7e2b6f06b and the installed bundle (`name` string, `description` string, `input` `{hint}` or null); the SDK serializes `description` unconditionally; the `/model` item is always present; the omp dialect withholds nothing |

### Third-party behaviour claims relied on

| # | Claim | Label | Sources |
|---|-------|-------|---------|
| C1 | A chat reopened with a saved session id is sent through `session/resume` when `sessionCapabilities.resume` is non-null and `loadSession` is false; with neither advertised the setup throws -32601 and the handshake falls through to `session/new` | verified | Designated sources: experiments/captures/EXP-ORCASRC-01.jsonl line 18 (v1.4.262: the selection rule and the -32601 throw) and docs/protocol/acp-client-dialect.md, "Session restoration" plus "Load-bearing method set" item 4 (the client checks `loadSession` first, then `sessionCapabilities.resume`). Public source at aa7e2b6f06b, paths relative to the Orca repository root: `src/main/acp/protocol/acp-session-setup.ts`, `src/main/acp/session/start/acp-structured-handshake.ts`, `src/main/acp/session/start/acp-session-reopen-failure.ts`. Installed Orca 1.4.280 bundle chunk `antigravity-chat-route-DP7u0C1q.js` and `structured-agent-session-host-assembly-Cu5vgS2s.js` (function `Cz`). Read in the public source and the bundle only: the fall-through to `session/new` |
| C2 | `launch.resume` is set for any chat whose record carries a provider handle — i.e. any chat started before; no capability gate at that point | inferred | Read in the public source at aa7e2b6f06b (`src/main/acp/launch/acp-structured-launch-resolution.ts`, `resume: head ? {...} : null`) and in the installed 1.4.280 bundle; they agree. One designated leg only: EXP-ORCASRC-01 line 9 cites that file for the chat argv alone, and neither the dialect document nor a tracker item records this rule. Unchecked: an independent second source |
| C3 | For a restored chat the client creates the live lane keyed by the resumed id BEFORE sending `session/resume`, and adopts `available_commands_update` only when `notification.sessionId === lane.translator.providerSessionId` | inferred | Read in the public source at aa7e2b6f06b (`src/main/acp/session/start/acp-structured-handshake.ts`, `input.lanes.create(resume.sessionId, true)` before `connection.start`; `src/main/acp/timeline/acp-session-event-routing.ts`) and in the installed bundle (functions `Cz` and `Vz`); they agree. One designated leg only: EXP-ORCASRC-01 lines 18 and 34 cite the handshake file for other facts, and the dialect document does not record the rule. Supporting, reporter-level: the first comment on Orca #46401 (the list "is received and adopted mid-session"). Unchecked: an independent second source |
| C4 | The composer's list is the live session's list when it has one (even an empty one); only when the live list is undefined does it read the at-rest discovery scan | inferred | Read in the public source at aa7e2b6f06b (`src/main/native-chat/agent-session-wire/options/structured-agent-session-command-reads.ts`) and in the installed bundle (function `Rl`, byte-equivalent logic); they agree. One designated leg only: the dialect document's "The slash-command catalog surface" records the at-rest scan and the "No matching commands" symptom, not the live-list-first rule, and EXP-ORCASRC-01 does not record it. Unchecked: an independent second source, and the live composer |
| C5 | The at-rest scan runs a disposable process (`--session-dir <folder>`), calls `initialize` then `session/new`, stashes a catalog frame that arrives before the session id is known, and returns its list only after the `session/new` response; budget `scanTimeoutMs: 9e3` | verified | Designated sources: experiments/captures/EXP-ORCASRC-01.jsonl line 9 (v1.4.262: the disposable at-rest command-discovery session, `--session-dir` appended, `fullAccess` hardcoded false) and docs/protocol/acp-client-dialect.md, "The slash-command catalog surface" (`initialize` then `session/new`, a wait of at most 9 s (`scanTimeoutMs`) for ONE `available_commands_update`, then teardown) plus "Launch contract" (the disposable discovery launch). Public source at aa7e2b6f06b: `src/main/acp/discovery/acp-session-discovery.ts`, `src/main/acp/discovery/acp-at-rest-commands.ts`; installed bundle functions `xh` and `Sh`. Read in the public source and the bundle only: the stash of a frame that arrives before the session id is known |
| C6 | The omp preset still registers that scan (`modelDiscovery.kind: "session"`, `sessionFolderArgs: ["--session-dir", folder]`) | verified | Designated sources: experiments/captures/EXP-ORCASRC-01.jsonl line 6 (`src/main/acp/launch/acp-launch-registry.ts` lines 120–153 at v1.4.262: `modelDiscovery` kind `session` plus `sessionFolderArgs ['--session-dir', folder]`) and docs/protocol/acp-client-dialect.md, "Launch contract" (the disposable discovery launches). Public source at aa7e2b6f06b: `src/main/acp/launch/acp-launch-registry.ts` (`OMP_LAUNCH_SPEC`); installed bundle chunk `native-chat-edit-patch-files-kuiHLOu2.js` |
| C7 | The catalog frame validates against the client's schema and every item is kept | verified | Designated source: docs/protocol/acp-client-dialect.md, "The slash-command catalog surface" (item shape `{name, description?, input?: {hint?}}`; the omp dialect defines no `skillDescription`, so every omp item renders as a `command`), with the committed capture experiments/captures/v021-catalog-vm-menu.png (the composer's slash menu listing the wrapper's catalog items with their argument hints). Public source at aa7e2b6f06b: `src/main/acp/generated/acp-protocol.generated.ts` lines 1201–1227 and `src/main/acp/options/acp-session-slash-command.ts`; installed bundle chunk `antigravity-chat-route-DP7u0C1q.js` (schemas `Zr`, `Qr`, `$r`, `ei`) |
| C8 | A running chat's composer shows "No matching commands" when the agent's list never reaches it, and lists can arrive late relative to session start | verified | Orca issue tracker #46401 (closed 2026-11-27) and #37478 (closed 2026-11-05), read through `gh` (re-read on 2026-11-28); docs/protocol/acp-client-dialect.md, "The slash-command catalog surface" (the composer shows "No matching commands" when neither commands nor skills are fed) |
| C9 | ACP: an agent advertising resume lets clients reconnect "without replaying the conversation history", and "the Agent MUST NOT replay the conversation history via session/update notifications before responding" | verified | Spec page https://agentclientprotocol.com/protocol/v1/session-setup, sections "Resuming sessions" and "Resuming a session" (both sentences quoted; fetched again on 2026-11-28); tracker agentclientprotocol/agent-client-protocol#1378 "Clarification on sessionCapabilities.resume" (closed 2026-06-08), maintainer comment of 2026-06-08: "Both resume the session, load just also replays the events."; also recorded in docs/protocol/acp-client-dialect.md, "Session restoration" |
| C10 | Emitting one current-commands frame on resume complies with that MUST NOT, because it is not conversation history; the spec has no requirement about available commands after resume | inferred | My reading of the quoted spec text; on the 2026-11-28 fetch the page carries no mention of available commands. The client-side catch-up ignores a catalog frame that precedes any `user_message_chunk` root (`src/main/acp/history/acp-history-replay.ts`, `acpHistoryTurns`) — read in the public source at aa7e2b6f06b only, not in the installed bundle |
| C11 | The disposable `initialize` → `session/new` round trip costs 5.3–8.5 s now (plateau 7.5–7.8 s, spikes 10–26 s) versus 2.0–4.4 s on 2026-11-22/23 | verified as a local observation | The client's own trace log (`agentModelCatalog.discovery` spans for `omp`, 61 samples 2026-11-22..28). A proxy for the command scan, not a measurement of it |
| C12 | Which step makes `session/new` slow (backend spawn before the ACP loop, or the silent auth chain bounded at 7 s in `autoAuthBudget`) | inferred | NOT measured. Only the total is known |
| C13 | Individual discovery scans time out on this machine | inferred | NOT observed: the scan's failure text goes to the main process stderr (a socket), not to the trace log. The trace shows four scans closing on 2026-11-27/28 and cannot distinguish success from timeout |
| C14 | The user's affected chats are restored (resumed) chats; brand-new chats still get the list from their own `session/new` | inferred | Follows from C1–C4 and the unchanged `session/new` path; not observed live |

### Discrepancy to know about

The coordinator context calls the local Orca clone "the running build v1.4.280 at commit 16dc39cfb7b". That is not what is on this machine: neither local clone contains that commit, and the Orca source clone kept next to this repository sits at aa7e2b6f06b. The running build is 1.4.280 (`orca --version`). Every client claim above was therefore read in BOTH the clone and the installed 1.4.280 bundle, and they agree. A claim carries the verified label only where a designated second source (the source capture, the dialect document or the tracker) also records it; C2, C3 and C4 have no such record and are labeled inferred.

### Verified planning facts

- The regression test below was run in a scratch export of HEAD outside the repository: red on unmodified sources (`after one resume the client collected 0 catalog frames ... want exactly ONE`), green with the one production change, both under `-race`.
- With the change and the final regression test, `go test -race -count=1 ./internal/acpport ./internal/acpfront` passes (5.1 s and 124.8 s), `go build ./...` exits 0, `go vet` on the two affected packages exits 0, and the pinned linter (2.15.0) reports 0 issues for both packages. `go vet ./...` on the whole tree was not run at planning time.
- `h.Updates()` excludes the catalog frame by design (`RecordingClient.DrainUpdates` in harness_test.go), so the existing "zero updates after resume" locks in `TestResume` and `TestOrcaCapabilityGateUsesResume` measure replayed turn content and stay green.
- No golden contains a `session/resume` leg, so no golden changes.
- The existing v0.21.0 locks (`TestSessionNewEmitsCommandCatalog`, `TestSessionNewEmitsCommandRoots`, `TestSessionNewCatalogNoRoots` in catalog_emit_test.go) drive `session/new` only and never `session/resume`; that is what they miss.
- Orca paths in the claims table are relative to the root of the public Orca repository (github.com/stablyai/orca) at commit aa7e2b6f06b; each was resolved in that clone on 2026-11-28. The source capture and the dialect document record the selection rule of C1 (EXP-ORCASRC-01 line 18; Session restoration), the disposable scan of C5 (line 9; The slash-command catalog surface) and the omp registration of C6 (line 6; Launch contract). They record nothing about C2, C3 or C4, and a bounded tracker search (gh search issues in stablyai/orca for session/resume and for available_commands_update on 2026-11-28, result titles screened, 8 results each) found no item that does; the bodies of those results were not read.
- The regression locks exactly what the must_haves state: one frame addressed to the resumed id, a scanned skill and the model entry. It does not compare the resume frame with the session/new frame item for item, and no test in internal/acpfront locks workspace-level roots on either path (grep for WorkspaceCatalogRoots and WorkspaceCommandRoots in tests finds none). Item-for-item identity follows from the code, not from a test: both paths call emitCommandCatalog.
- The Task 2 NoteCatalog negative gate keys on the HEAD statement's own wording and was simulated at planning time: it counts 1 on the HEAD file and 0 for a statement that names both paths (the create path and the resume path joined in one count).
- The Task 3 scope gate was simulated at planning time on a compliant diff list (the five declared files, this item's evidence files, its plan and its SUMMARY): 0 paths outside the exemption, and 1 for any stray path. Its earlier wording counted the item's own evidence, which the executor commits with its task: .planning/tdd is not gitignored, holds 66 tracked files, and 07d1152 carries one evidence file.
- `experiments/check-docs.sh` no longer exists (deleted in 6259266); earlier plans in this repository still cite it and that command would fail on a missing file. The docs gate is `go run ./cmd/check-docs`. It exits 0 on unmodified HEAD and with the representative documentation text this plan prescribes.

### Scope discipline

- Planning-time scratch verification lives outside the repository and leaves no artifact. TDD evidence is a tracked workflow artifact: it is committed with the task that produces it (.planning/tdd is not gitignored, and the executor's rule for intentional new files is to commit them). The scope gate exempts exactly two groups by path, this item's own evidence under .planning/tdd/261128-cwx- and this item's own planning directory (this plan and its SUMMARY), and nothing else.
- Do not run `go mod tidy`; do not stage or modify the untracked `.planning/` directories of the other batch items.
- Merge note for 261128-cwy: this plan touches ONLY `agentAdapter.ResumeSession` in internal/acpport/agent.go (body: capture the returned id, one `emitCommandCatalog` call) plus the doc comments of `CatalogProvider` and `emitCommandCatalog`. `NewSession`, `Cancel`, `Prompt`, `wireError` and the body of `emitCommandCatalog` are untouched.
- The executor must not restart, reconfigure or rebuild anything under the running client, desktop app-server or the installed bridge binary. The live composer look is the user's step after the batch lands.
</context>

<source_coverage>
| Source | Item | Plan coverage | Status |
|--------|------|---------------|--------|
| GOAL | Find out, with evidence, why the list is no longer shown at HEAD | Context: root cause, candidate verdicts, claims table | COVERED |
| GOAL | Fix it | Task 2 | COVERED |
| GOAL | Add a regression test that fails on HEAD and passes after | Task 1 (red), Task 2 (green) | COVERED |
| GOAL | Say which existing test pins the v0.21.0 contract and what it misses | Context: verified planning facts; Task 1 | COVERED |
| GOAL | Establish from the client's own source when it reads available_commands_update | Claims C1–C7 | COVERED |
| REQ | No ROADMAP requirement IDs are assigned to this quick task | N/A | COVERED |
| RESEARCH | Candidates (a) (b) (c) each get a verdict | Context: verdict table | COVERED |
| CONTEXT | smallest bridge-side change; name the functions touched in agent.go | Task 2; scope discipline | COVERED |
| CONTEXT | TDD with RED/GREEN/REFACTOR gates; threat model at ASVS L1 | Tasks 1–3; threat_model | COVERED |
</source_coverage>

<dependency_graph>
Task 1 (RED: the resume catalog regression) -> Task 2 (GREEN: the one production change) -> Task 3 (REFACTOR/verify: documentation and full gates). One plan, three sequential tasks, wave 1. No dependency on any sibling item: the change needs nothing from 261128-cwv, 261128-cww or 261128-cwy.
</dependency_graph>

<tasks>

<task type="tdd" tdd="true">
  <name>Task 1: Add the failing resume catalog regression (RED)</name>
  <files>internal/acpfront/catalog_resume_test.go</files>
  <read_first>
    @internal/acpport/agent.go
    @internal/acpfront/catalog_emit_test.go
    @internal/acpfront/lifecycle_test.go
    @internal/acpfront/loop_test.go
    @internal/zcode/fake/testdata/scenarios/session-lifecycle.json
    @internal/acpfront/harness_test.go
  </read_first>
  <behavior>
    - Initialize advertises sessionCapabilities.resume (the client's local gate: only a client that observes the opt-in restores through session/resume).
    - After session/new then one successful session/resume of that id, the client receives exactly ONE available_commands_update frame addressed to the resumed id, positioned after the first session/resume request on the wire.
    - That frame decodes to sessionUpdate available_commands_update with a fixture skill (name ending in -tools) and the model entry whose input.hint is the selector placeholder.
    - A session/resume the front refuses (a relative cwd) emits no catalog frame.
    - A second successful session/resume emits exactly one more frame (two in total).
  </behavior>
  <action>
    Before anything else, record the commit this item starts from: write the output of git rev-parse HEAD to .planning/tdd/261128-cwx-base.txt. Task 3's scope gate compares against it, because the batch branch is shared with the earlier items and this item's own commits would empty a plain working-tree diff. The evidence files written under .planning/tdd/ are tracked in this repository: each is committed with the task that produces it, and Task 3's scope gate exempts this item's own evidence by path.

    Create the new external-package test file (package acpfront_test). Do not edit any existing test or production file in this task.

    Add TestSessionResumeEmitsCommandCatalog, composed of small helpers so the test function and every helper stay under 60 lines each:
    - A front constructor helper that calls ComposeFront over mustLoadScenario with the session-lifecycle corpus scenario (its session/resume rule answers the requested id, sess_fix1) and builds the front with WithVersion and WithCatalogRoots pointing at the testdata/catalog fixture, wrapped through acpport.NewAgent.
    - openResumableCatalogSession(ctx, t, h): initialize through the real SDK client, fail if SessionCapabilities.Resume is nil, open the session with session/new on a temp cwd, return the id.
    - resumeCatalogFrames(ctx, t, h, sessionID): resume once on a temp cwd, fail on error, then return what catalogFramesSinceFirstResume selects.
    - catalogFramesSinceFirstResume(t, lines, sessionID): locate the FIRST outbound session/resume request with teeLineIndex, and collect the inbound tee lines after it that contain the catalog discriminant and whose decoded params.sessionId equals the given id. This models the client's reader: the frame counts only when it is addressed to the id the client resumed, and the session/new emission predates the request so it never counts.
    - assertResumeCatalogItems(t, frame): decode params.update and require sessionUpdate to equal available_commands_update, at least one item whose name ends in -tools, and an item named model whose input.hint equals the selector placeholder.

    The test body: build the front, open the session, resume once and require exactly one frame (fail with a message that names the collected count and says exactly ONE is wanted), assert the items, then resume with a relative cwd and require an error and a frame count that is still exactly one, then resume again and require exactly two frames.

    Put the context parameter before the testing parameter in every helper signature, matching mustInitialize in lifecycle_test.go (revive context-as-argument).

    Strict-lint traps found while drafting this test; follow them exactly:
    - goconst is package-wide: do not write the fixture names gsd-manager or zed-tools, the catalog discriminant or the selector hint as a repeated literal. The three expected values belong in a single const block inside the assertion helper, and the skill is matched by a name suffix.
    - The relative cwd used for the refused resume must be a literal unique to this file; the obvious short relative path literal already occurs twice elsewhere in the package and a third copy makes the linter flag the existing files.
    - Maximum line length is 120.

    Run go test -race -count=1 -run '^TestSessionResumeEmitsCommandCatalog$' ./internal/acpfront. It MUST fail on the first count assertion with zero frames. Persist the real command, exit code and unmodified output as .planning/tdd/261128-cwx-task1-red.txt, and write .planning/tdd/261128-cwx-task1-red.json with the fields command, exitCode, output, targetTest (TestSessionResumeEmitsCommandCatalog), targetFile (internal/acpfront/catalog_resume_test.go), expected, actual. Validate the record with gsd_run check tdd-red-evidence on that file with --raw and require RED_EVIDENCE_OK. A compile error, a missing scenario, zero tests run, or a failure on any other assertion is not valid red. Commit the new test file together with the two evidence files, using the test prefix for this plan.
  </action>
  <verify>
    <automated>gsd_run check tdd-red-evidence .planning/tdd/261128-cwx-task1-red.json --raw</automated>
    <fails_when>The classifier does not return RED_EVIDENCE_OK, the target test did not execute, or the recorded failure is not the zero-frames count assertion after the first resume.</fails_when>
    <automated>ls internal/acpfront/catalog_resume_test.go 2>/dev/null | grep -c . # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The regression test file is missing or empty.</fails_when>
    <automated>git diff --quiet -- internal/acpport/agent.go internal/acpport/types.go docs/protocol/acp-client-dialect.md README.md</automated>
    <fails_when>Any production or documentation file changed during the RED task.</fails_when>
    <automated>go test -race -count=1 -run '^(TestSessionNewEmitsCommandCatalog|TestSessionNewEmitsCommandRoots|TestSessionNewCatalogNoRoots|TestResume|TestOrcaCapabilityGateUsesResume)$' ./internal/acpfront</automated>
    <fails_when>Any existing catalog or resume lock fails to compile or fails.</fails_when>
  </verify>
  <done>The new regression test compiles, and fails specifically because a restored session receives zero catalog frames. RED evidence is saved and machine-validated. No production or documentation file changed; every existing catalog and resume lock is still green.</done>
  <acceptance_criteria>
    - The RED target is TestSessionResumeEmitsCommandCatalog; its failure is the zero-frames count after the first successful session/resume.
    - The test drives session/resume through the real SDK client over the composed loop and reads the raw ACP tee.
    - Frames are selected by decoded params.sessionId equal to the resumed id, after the first session/resume request.
    - RED evidence carries the real command, nonzero exit, unmodified output and semantic assessment, and validates as RED_EVIDENCE_OK.
    - Only the new test file is added to the product and documentation tree; the two TDD evidence files are committed with it.
  </acceptance_criteria>
  <artifacts>
    - New file internal/acpfront/catalog_resume_test.go with TestSessionResumeEmitsCommandCatalog and its helpers.
    - .planning/tdd/261128-cwx-task1-red.txt and .planning/tdd/261128-cwx-task1-red.json (tracked; committed with this task).
    - No production symbol.
  </artifacts>
</task>

<task type="tdd" tdd="true">
  <name>Task 2: Emit the catalog on the resume path (GREEN)</name>
  <files>internal/acpport/agent.go, internal/acpport/types.go</files>
  <read_first>
    @internal/acpport/agent.go
    @internal/acpport/types.go
    @internal/acpfront/catalog_resume_test.go
  </read_first>
  <behavior>
    - After the front's ResumeSession succeeds, the adapter emits exactly one available_commands_update for the Handlers-returned session id, before returning the empty response.
    - When the front refuses the resume, no catalog frame is emitted and the coded error is returned unchanged.
    - The frame comes from the same emitCommandCatalog call session/new uses, for the session's recorded cwd (the resumed cwd), and carries a scanned skill and the model entry.
    - The session/new emission is unchanged.
  </behavior>
  <action>
    Make the single production change in agentAdapter.ResumeSession: capture the id returned by the Handlers ResumeSession call instead of discarding it, keep the wireError mapping for the failure arm, and after success call emitCommandCatalog with that id before returning the SDK zero response. Use the Handlers-returned id rather than the request id: it is the id every other frame of this session carries, and the client matches the frame by session id. Do not change NewSession, emitCommandCatalog's body, the sink, the front, or the catalog scanners, and do not add a retry, a timer, a goroutine or a new symbol.

    Correct the comments that encode the outdated model, comment-only edits:
    - ResumeSession's doc comment: it currently says the adapter discards the returned id. State that the id feeds the catalog emission and that the response stays the SDK zero value.
    - CatalogProvider's doc comment and emitCommandCatalog's doc comment: they currently describe a session/new-only emission and say the client's composer discovery scan is what waits at most 9 s. State the verified model: the client reads a running chat's commands from that chat's own session and adopts the frame by session id; its disposable discovery scan, bounded at 9 s, is the fallback for a chat without a live list. One frame after each successful session/new and each successful session/resume.
    - The NoteCatalog comment in internal/acpport/types.go: its one-frame statement currently names the create path alone (the statement's second line gives the per-path count, the item kinds and the model item). Replace that statement with one that names both lifecycle paths in a single count. A compliant statement has this shape: ONE frame after each successful session/new and each successful session/resume, followed by the item kinds and the model item. Replace the old statement; do not keep it and append the resume path after it, because that still presents the create path as the rule.

    Lock scope of the regression this task turns green: it asserts exactly one frame addressed to the resumed id, a scanned skill and the model entry. It does not compare the resume frame with the session/new frame item for item, and no test locks workspace-level roots on either path. Do not add such a comparison in this task.

    Run the focused contracts, both affected package race suites, and package lint. This is the GREEN for Task 1's RED evidence.
  </action>
  <verify>
    <automated>go test -race -count=1 -run '^(TestSessionResumeEmitsCommandCatalog|TestSessionNewEmitsCommandCatalog|TestSessionNewEmitsCommandRoots|TestSessionNewCatalogNoRoots|TestResume|TestOrcaCapabilityGateUsesResume)$' ./internal/acpport ./internal/acpfront</automated>
    <fails_when>The regression test is not green, or any catalog, resume or no-replay lock fails, hangs or reports a race.</fails_when>
    <automated>test "$(sed -n '/^func (a \*agentAdapter) ResumeSession(/,/^}/p' internal/acpport/agent.go | grep -c 'emitCommandCatalog')" -eq 1 # [HEAD=0 EXPECT==1 @07d1152]</automated>
    <fails_when>The resume adapter body does not contain exactly one catalog emission call.</fails_when>
    <automated>test "$(sed -n '/^func (a \*agentAdapter) NewSession(/,/^}/p' internal/acpport/agent.go | grep -c 'emitCommandCatalog')" -eq 1 # [HEAD=1 EXPECT==1 @07d1152 GUARD MUTATION: moving, removing or duplicating the session/new emission while adding the resume one]</automated>
    <fails_when>The session/new adapter body's single emission changed.</fails_when>
    <automated>test "$(sed -n '/NoteCatalog carries the slash-command catalog/,/NoteCatalog SessionNoteKind = "catalog"/p' internal/acpport/types.go | grep -c 'session/resume')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The NoteCatalog comment does not name the resume path.</fails_when>
    <automated>test "$(sed -n '/NoteCatalog carries the slash-command catalog/,/NoteCatalog SessionNoteKind = "catalog"/p' internal/acpport/types.go | grep -c 'per session/new, skills + the /model item')" -eq 0 # [HEAD=1 EXPECT==0 @07d1152]</automated>
    <fails_when>The NoteCatalog comment still carries, word for word, the HEAD statement that gives the one-frame count for the create path alone.</fails_when>
    <automated>go test -race -count=1 ./internal/acpport ./internal/acpfront</automated>
    <fails_when>Either affected package has a failing test, a build failure, a hang or a race report.</fails_when>
    <automated>golangci-lint run ./internal/acpport/... ./internal/acpfront/...</automated>
    <fails_when>The strict linter exits nonzero or reports any issue in the affected packages.</fails_when>
  </verify>
  <done>A successful session/resume emits exactly one catalog frame for the resumed id and a refused one emits none; session/new still emits exactly one; both affected packages pass under the race detector and lint is clean.</done>
  <acceptance_criteria>
    - agentAdapter.ResumeSession contains exactly one emitCommandCatalog call, placed after the success check.
    - agentAdapter.NewSession is unchanged.
    - The NoteCatalog comment states the one-frame count for both lifecycle paths and no longer carries the create-path-only statement.
    - TestSessionResumeEmitsCommandCatalog, the three v0.21.0 catalog locks and both resume locks pass under -race.
    - No golden changed and no test other than the new file was edited.
    - Strict lint reports zero issues for the affected packages.
  </acceptance_criteria>
  <artifacts>
    - Modified agentAdapter.ResumeSession in internal/acpport/agent.go; no new production symbol.
    - Corrected doc comments on ResumeSession, CatalogProvider and emitCommandCatalog.
    - Corrected NoteCatalog comment in internal/acpport/types.go.
    - GREEN verification results.
  </artifacts>
</task>

<task type="auto">
  <name>Task 3: Document the resume arm and run the full gates (REFACTOR/verify)</name>
  <files>docs/protocol/acp-client-dialect.md, README.md</files>
  <read_first>
    @docs/protocol/acp-client-dialect.md
    @README.md
    @experiments/captures/EXP-ORCASRC-01.jsonl
    @internal/acpport/agent.go
  </read_first>
  <behavior>
    - The dialect document states that session/resume emits one catalog frame of its own, exactly as session/new does, addressed to the resumed id, and records the client's reader rule with provenance.
    - The README's slash-command section says the catalog rides every session/new and session/resume.
    - Build, vet, lint, the affected package race suites and the docs gate pass.
  </behavior>
  <action>
    Update only the two declared documents.

    In docs/protocol/acp-client-dialect.md:
    1. Extend the "Session restoration" section with a short paragraph: a restored chat also receives the slash-command catalog, because the client reads a running chat's commands from that chat's own session — its lane is keyed by the resumed id before the request is sent and it adopts only frames whose sessionId equals that id — and a chat without a live list falls back to a disposable discovery scan bounded at 9 s. Note that until 2026-11-28 only the create path emitted the frame. Cite the client source paths exactly as the claims table gives them for C1, C3, C4 and C5 — relative to the root of the public Orca repository at commit aa7e2b6f06b, never a short form — and name the installed 1.4.280 bundle chunks and functions where the same logic was confirmed. Each of these statements is source-read, so its tag reads as a source-read ([V-SRC ...]); none of them was observed live.
    2. In "The slash-command catalog surface", widen the wrapper-consequence paragraph so the one-frame statement covers both session/new and session/resume, and so every later open on either path emits its own frame.

    In README.md, section "5. The slash-command autocomplete": change the sentence that scopes the one-frame-per-session statement so that it says one frame per session open, after every session/new and session/resume, consumed by the client's running chat and by its own discovery scan. Do not renumber sections.

    Documentation gate rules, read from cmd/check-docs: every provenance tag must be a V-SRC tag with a non-empty argument and no closing bracket inside; do not introduce a V-EXP tag (it must resolve to a committed capture, and there is none for this change); do not write any absolute path under a user home directory. Keep the machine-specific timings out of the protocol document: they are a local observation, not source. Record them in the SUMMARY instead.

    Then run the documentation gate, build, vet, strict lint, and the affected package race suites. Review git status and the names in git diff against the starting commit recorded in .planning/tdd/261128-cwx-base.txt: every touched tracked path must be in this plan's files_modified. Exactly two groups are workflow artifacts, and the scope gate exempts exactly these by path: this item's own TDD evidence under .planning/tdd/261128-cwx- (committed with the task that produced it) and this item's own planning directory (this plan and its SUMMARY). Any other path outside files_modified is a scope breach: revert it rather than widening the exemption. Do not run go mod tidy and do not stage the other items' untracked planning directories. Create the SUMMARY with the RED and GREEN evidence, the changed files, the gate results, the claims table with its labels and with both sources of every verified claim (the capture line and the dialect-document section for C1, C5 and C6; the spec page and #1378 for C9), the lock scope of the regression, and the open observations (which step makes session/new slow; whether discovery scans time out; the live composer look is the user's step).
  </action>
  <verify>
    <automated>go run ./cmd/check-docs</automated>
    <fails_when>The documentation gate exits nonzero or reports a provenance, tag, path or structure violation.</fails_when>
    <automated>test "$(sed -n '/^## Session restoration/,/^## Live config-option/p' docs/protocol/acp-client-dialect.md | grep -v '^#' | grep -c 'available_commands_update')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The session restoration section does not mention the catalog frame.</fails_when>
    <automated>test "$(sed -n '/^## The slash-command catalog surface/,$p' docs/protocol/acp-client-dialect.md | grep -v '^#' | grep -c 'session/resume')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The catalog surface section does not cover the resume path.</fails_when>
    <automated>test "$(sed -n '/^### 5. The slash-command autocomplete/,/^### 6\./p' README.md | grep -v '^#' | grep -c 'session/resume')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The README slash-command section does not name the resume path.</fails_when>
    <automated>go build ./...</automated>
    <fails_when>Any package fails to compile.</fails_when>
    <automated>go vet ./...</automated>
    <fails_when>go vet reports a diagnostic.</fails_when>
    <automated>golangci-lint run</automated>
    <fails_when>The strict linter exits nonzero or reports any issue.</fails_when>
    <automated>go test -race -count=1 ./internal/acpport ./internal/acpfront</automated>
    <fails_when>Either affected package fails, hangs or reports a race.</fails_when>
    <automated>test -s .planning/tdd/261128-cwx-base.txt && git diff --name-only "$(cat .planning/tdd/261128-cwx-base.txt)" > .planning/tdd/261128-cwx-changed.txt && test "$(grep -v -E '^(internal/acpfront/catalog_resume_test\.go|internal/acpport/agent\.go|internal/acpport/types\.go|docs/protocol/acp-client-dialect\.md|README\.md|\.planning/tdd/261128-cwx-[^/]+|\.planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/[^/]+)$' .planning/tdd/261128-cwx-changed.txt | grep -c .)" -eq 0</automated>
    <fails_when>The base record is missing, or any tracked path outside files_modified and the two exempted workflow-artifact groups differs from the recorded starting commit. Conditional on a live observation: the starting commit is only knowable when execution begins, so no planning-time baseline exists for this gate.</fails_when>
  </verify>
  <done>Both documents describe the resume arm consistently with the code; the docs gate, build, vet, lint and the affected package race suites pass; only the declared files and this item's own workflow artifacts changed; the SUMMARY records the evidence and the open observations.</done>
  <acceptance_criteria>
    - The dialect document cites the client source for the reader rule with full Orca repository-root-relative paths at commit aa7e2b6f06b, and names the installed bundle chunks where it was confirmed.
    - The README states one frame per session open on both paths.
    - No V-EXP tag and no user-home path was added to the docs; the docs gate exits zero.
    - Build, vet, strict lint and the affected package race suites exit zero.
    - git diff names only the five declared tracked files plus this item's own TDD evidence and planning directory, the two workflow-artifact groups the scope gate exempts by path.
  </acceptance_criteria>
  <artifacts>
    - Updated docs/protocol/acp-client-dialect.md and README.md.
    - SUMMARY at .planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/261128-cwx-SUMMARY.md.
    - No production symbol.
  </artifacts>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| ACP client -> session/resume | The client supplies a session id and cwd on a path it already reached before this change; nothing new becomes reachable. |
| ACP front -> client update stream | A resumed session now sends one catalog frame: names, descriptions and argument hints of the user's commands and skills, plus the model entry. |
| ACP front -> local filesystem | The catalog scan reads the command and skill roots under the home directory and the resumed cwd; same reads the session/new path already performs. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261128-cwx-01 | Information disclosure | catalog frame emitted on session/resume | medium | mitigate | The frame carries the same data session/new already sends to the same client process, and only after the front's validation (non-empty id, absolute cwd, closing gate, backend-confirmed id) succeeds; TestSessionResumeEmitsCommandCatalog pins that a refused resume emits nothing. |
| T-261128-cwx-02 | Tampering | frame addressing on the resume path | low | mitigate | Emit with the Handlers-returned id, the id every other frame of the session carries; the regression decodes params.sessionId and requires it to equal the resumed id. |
| T-261128-cwx-03 | Denial of service | repeated session/resume requests | low | mitigate | Each successful resume costs one catalog scan, the same cost as one session/new, with no new retry, timer or goroutine; the regression pins exactly one frame per resume. |
| T-261128-cwx-04 | Repudiation | "no history replay" contract on resume | low | accept | The frame is a current-commands list, not conversation history; the client's catch-up skips a catalog frame that precedes any message root. The existing zero-chunk-update resume locks stay green. Residual: the catch-up code was read in the source clone only. |
| T-261128-cwx-SC | Tampering / supply chain | dependency and tool installation surface | high | mitigate | No package install and no dependency change is authorized; go.mod and go.sum must stay unchanged, and any future install requires the package-legitimacy gate plus a blocking human checkpoint. |

ASVS L1 blocking rule: the only high-severity row is the supply-chain row, mitigated by changing no dependency. The medium row's mitigation evidence is the refused-resume arm of the regression plus the preserved validation locks.
</threat_model>

<verification>
- The regression test is red on HEAD 07d1152 (zero catalog frames after one successful resume) and green after the single production change, under the race detector.
- A successful resume emits exactly one frame addressed to the resumed id, carrying a scanned skill and the model entry; a refused resume emits none. Not locked by any test on either path, and recorded as such in the SUMMARY: item-for-item identity between the resume and session/new frames, and workspace-level roots.
- The session/new path is unchanged: one frame per call, the three v0.21.0 locks green, no golden changed.
- The existing resume locks (TestResume, TestOrcaCapabilityGateUsesResume) stay green; their zero-update assertions measure streamed chunks, which the harness deliberately separates from the catalog frame.
- go run ./cmd/check-docs, go build ./..., go vet ./..., golangci-lint run and go test -race -count=1 ./internal/acpport ./internal/acpfront pass.
- Human acceptance, not an executor step: after the batch lands, the user installs the rebuilt bridge and reopens an existing chat; the composer lists the commands without waiting on a discovery scan.
- Not verified by this plan and recorded as open in the SUMMARY: which step makes session/new slow on this machine; whether individual discovery scans time out; the live composer look.
</verification>

<success_criteria>
- A client that restores a chat through session/resume receives the catalog on that path, so the composer no longer depends on the 9 s discovery scan for a restored chat.
- The regression test fails on HEAD before the change and passes after it.
- No behavior changes on session/new, on refused resumes, on the front, or on the wire shape of the frame.
- Both affected packages pass under the race detector; lint and the docs gate are clean; only the declared files and this item's own workflow artifacts changed.
- The SUMMARY states the root cause with its evidence labels and lists what remains inferred.
</success_criteria>

<output>
Create `.planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/261128-cwx-SUMMARY.md` when done
</output>

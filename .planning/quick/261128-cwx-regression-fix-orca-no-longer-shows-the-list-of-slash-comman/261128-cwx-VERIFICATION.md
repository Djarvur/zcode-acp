---
phase: 261128-cwx
verified: 2026-11-28T13:36:40Z
status: human_needed
score: 5/5 must-haves verified
covered_files:
  - .planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/261128-cwx-PLAN.md
  - .planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/261128-cwx-SUMMARY.md
  - .planning/tdd/261128-cwx-base.txt
  - .planning/tdd/261128-cwx-changed.txt
  - .planning/tdd/261128-cwx-task1-red.json
  - .planning/tdd/261128-cwx-task1-red.txt
  - .planning/tdd/261128-cwx-task2-green.txt
  - .planning/tdd/261128-cwx-task3-gates.txt
  - README.md
  - docs/protocol/acp-client-dialect.md
  - internal/acpfront/catalog_resume_test.go
  - internal/acpport/agent.go
  - internal/acpport/types.go
covered_digest: "v4:sha256:7200556515e045712a6efaba951aba6591cdcd76ff558ccf8d9aa105e6dcebde"
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "After the batch lands, rebuild zcode-acp from a commit that includes cdbad2e and install it where Orca launches it from (both installed copies, /home/nil/go/bin/zcode-acp and /home/nil/.local/bin/zcode-acp, were built from 07d1152, before the fix). Reopen an existing chat, one that Orca restores through session/resume, and type / in the composer."
    expected: "The wrapper's command and skill list appears without the wait a discovery scan needs and without No matching commands. On this machine that is the 72 user commands, the skills and /model. Picking an entry runs it."
    why_human: "The outcome lives in the live Orca composer against the real client build. A live run, a bridge replacement and an Orca restart are forbidden to the agents, so it was verified here on the fake wire, in the client's source and in the installed bundle only."
  - test: "On the same build, open a brand-new chat, type / before sending anything, then send one message and type / again."
    expected: "The list is present after the first message at the latest, from the session/new frame this item leaves unchanged. If it is missing only before the first message, that list comes from the client's discovery scan and not from a live frame (inferred from the first comment on stablyai/orca#46401, not verified for the omp card); a miss there points at the scan's 9 s budget (plan claims C11 to C13), which this item does not change."
    why_human: "Same live-session constraint. It is also the only way to tell whether the user's affected chats are all restored chats (plan claim C14, inferred)."
---

# Quick item 261128-cwx: slash-command catalog on the resume path — Verification Report

**Item goal:** Regression fix: Orca no longer shows the list of slash commands (the command and skills catalog) in its composer, although a command typed with its full name still runs. Find out why and fix it with a regression test; candidates to verify, not assume: the session/resume path used since 261125-n0j, and the emission's position after the announce timing changes of 261125-r6o and 261125-s7k.
**Verified:** 2026-11-28T13:36:40Z
**Status:** human_needed
**Re-verification:** No — initial verification (no previous VERIFICATION.md)
**Under verification:** branch `fix/acp-orca-ask-models-commands-resume`, commits `c99d000`, `cdbad2e`, `5f5ef9d` on top of `2623bf0` (`git diff 2623bf0..5f5ef9d`, 11 files)

## Goal Achievement

All five plan must-haves hold in the code. What no agent can check here is the user-visible outcome: whether the Orca composer of a restored chat actually lists the commands once the rebuilt bridge is installed. Both installed bridge binaries predate the fix, so that step belongs to the user. The status is therefore `human_needed`, not `passed`.

### Observable Truths

| # | Truth | Status | Evidence |
| --- | ------- | ---------- | -------------- |
| 1 | After a successful session/resume the client receives exactly ONE session/update whose update.sessionUpdate is available_commands_update and whose params.sessionId is the resumed session id | ✓ VERIFIED | `internal/acpport/agent.go:530-537`: the adapter keeps the id `Handlers.ResumeSession` returns, answers `wireError(err)` on failure, and calls `emitCommandCatalog(ctx, sessionID)` once before the empty response. `TestSessionResumeEmitsCommandCatalog` counts inbound catalog lines after the FIRST outbound `session/resume` request and keeps only those whose decoded `params.sessionId` equals the resumed id; it requires exactly 1. Ran under `-race`: PASS |
| 2 | The resume catalog frame carries scanned catalog items — at least one skill (a name ending in -tools) and the model entry whose input.hint is the selector placeholder | ✓ VERIFIED | `assertResumeCatalogItems` decodes `params.update`: `sessionUpdate == "available_commands_update"`, an item with the `-tools` suffix (fixture `testdata/catalog/zeta-tools`), and `model` with `input.hint == "<selector>"`. Production wiring read: `cmd/zcode-acp/main.go:962-963` sets `DefaultCatalogRoots(home)` and `DefaultCommandRoots(home)`; `resumeSessionLocked` records the resumed cwd (`lifecycle.go:118`) before it returns, so `(*Front).CommandCatalog` (`front.go:891-917`) adds that cwd's workspace roots. PASS |
| 3 | A refused session/resume emits no catalog frame, and a second successful resume emits exactly one more | ✓ VERIFIED | Test lines 54-74: a relative-cwd resume must error and leave the count at 1; a second successful resume must bring it to 2. The refusal returns before the emission (`agent.go:531-533`). PASS |
| 4 | session/new still emits exactly one catalog frame per call, and the existing resume, lifecycle and no-replay locks stay green | ✓ VERIFIED | `NewSession` body identical to base: the `emitCommandCatalog` call is at `agent.go:237` in both `2623bf0` and HEAD, and at base it is the only call site. `TestSessionNewEmitsCommandCatalog` (two calls, two frames), `TestSessionNewEmitsCommandRoots`, `TestSessionNewCatalogNoRoots`, `TestResume`, `TestOrcaCapabilityGateUsesResume`, `TestResumeRecordsCwd`, `TestResumeRecordsConfirmedSettings`, `TestResumeRejectsRelativeCwd`: all PASS under `-race`; both package race suites pass. No lock was weakened: the item's three commits touch no existing test and no harness file (`harness_test.go` last changed by `e18c527`, 2026-11-23; `lifecycle_test.go` by `74016b7`; `catalog_emit_test.go` by `817f83e`; `loop_test.go` by `eb49f84`) |
| 5 | The protocol dialect document and the README state that the catalog is emitted after session/new and after session/resume | ✓ VERIFIED | `docs/protocol/acp-client-dialect.md:614-641` (Session restoration) and `:698-708` (catalog surface); `README.md:378-381` (section 5, the only README hunk, headings unchanged). `go run ./cmd/check-docs` exits 0 |

**Score:** 5/5 truths verified (0 present, behavior-unverified). Truths 1 to 4 are behavior-dependent and each has a passing behavioral test; none rests on symbol presence alone.

### Deferred Items

None. No later item of the batch covers the live composer look; it is a human verification item, not deferred work.

## Root cause, checked independently

| Candidate | Verdict | Independent evidence |
| --- | --- | --- |
| (a) No catalog emission on the resume path | HOLDS; this is what the change fixes | At base `2623bf0` `emitCommandCatalog` has exactly one call site, in `NewSession`. The sole producer of `available_commands_update` is `noteToNotification`'s `NoteCatalog` arm (`internal/acpport/sink.go:50-69`), reached only from `emitCommandCatalog`. The recorded RED run fails at `catalog_resume_test.go:48` with "collected 0 catalog frames" after a resume the front logged as resumed |
| (b) Emission outside the client's discovery window after 261125-r6o / 261125-s7k | DOES NOT HOLD as stated | `91d25cf` (r6o) and `dcf69c9` (s7k) touch no file under `internal/acpport/` and no line naming `emitCommandCatalog`, `NewSession` or `ResumeSession`. The emission still sits where v0.21.0 put it, after the create succeeds and before the response. That the disposable scan is marginal on this machine is a local observation (plan C11) and stays open (C12, C13) |
| (c) Empty or rejected catalog | DOES NOT HOLD as a general cause | The frame's shape is unchanged (`sink.go` not in the diff). The production globs find items on this machine: 72 files under `~/.zcode/commands/*.md`, 8 `SKILL.md` files under the two skill roots (local, supporting only). The test frame carries a skill and the model entry |

The regression test is red without the production change, by reasoning plus the recorded evidence (no scratch checkout was made): with only the `NewSession` call site, the session/new emission precedes the first `session/resume` request in the tee, so the reader-modelled count is 0. The test file is byte-identical between the RED commit `c99d000` and HEAD. The GREEN commit `cdbad2e` changed only `agent.go` (three statements plus comments) and the `types.go` comment.

## Required Artifacts

| Artifact | Expected | Status | Details |
| -------- | ----------- | ------ | ------- |
| `internal/acpfront/catalog_resume_test.go` | TestSessionResumeEmitsCommandCatalog, the resume-arm regression modelled on the client's reader rule | ✓ VERIFIED | 225 lines; exists, substantive (one test, seven helpers and a decode type, no skip, no build tag), wired into `package acpfront_test` and executed in my runs. Reuses `mustLoadScenario`, `teeLineIndex`, `catalogUpdateLines`, `newLifecycleSession`. Every function under 60 lines, longest line 114, `gofmt -l` empty |
| `internal/acpport/agent.go` | ResumeSession emits the catalog once after a successful reattach; truthful comments | ✓ VERIFIED | Exactly one `emitCommandCatalog` in each adapter body (counts 1 and 1). Comments on `ResumeSession`, `CatalogProvider` and `emitCommandCatalog` now describe both paths. No goroutine, timer, retry or new symbol: the non-comment added lines are the id capture, the error check and the emit call |
| `internal/acpport/types.go` | The NoteCatalog comment names both lifecycle paths | ✓ VERIFIED | "ONE available_commands_update after each successful session/new and each successful session/resume"; the old create-path-only statement is gone (counts 1 and 0) |
| `docs/protocol/acp-client-dialect.md` | The resume-arm emission and the client's reader rule with source provenance | ✓ VERIFIED | Paragraph at lines 614-641 with `[V-SRC repo ...]` tags; no `V-EXP`, no user-home path, no machine timing in the added lines; docs gate exits 0 |
| `README.md` | The user-facing statement that the catalog rides every session/new and session/resume | ✓ VERIFIED | Section 5: one `available_commands_update` per session open, after every `session/new` and every `session/resume`. No section renumbered |

## Key Link Verification

| From | To | Via | Status | Details |
| ---- | -- | --- | ------ | ------- |
| `internal/acpport/agent.go` | `internal/acpfront/catalog_resume_test.go` | ResumeSession calls emitCommandCatalog with the Handlers-returned id; the test decodes params.sessionId on the composed ACP tee | WIRED | `agent.go:530-535`; test lines 136-150 select by decoded session id |
| `internal/acpport/agent.go` | `internal/acpfront/front.go` | Front.CommandCatalog supplies the items through the same CatalogProvider callback session/new uses | WIRED | `emitCommandCatalog` type-asserts `CatalogProvider` and calls `provider.CommandCatalog(ctx, sessionID)` (`agent.go:604-614`); `(*Front).CommandCatalog` at `front.go:891`. Production builds the adapter over that front (`cmd/zcode-acp/main.go:1190`) |
| `internal/acpfront/catalog_resume_test.go` | `internal/acpfront/loop_test.go` | Reuses mustLoadScenario and teeLineIndex; the session-lifecycle scenario's resume rule answers sess_fix1 | WIRED | Test lines 84 and 139; `mustLoadScenario` loads `internal/zcode/fake/testdata/scenarios/session-lifecycle.json`, whose `session/resume` rule (line 43) answers `sess_fix1` |

## Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
| -------- | ------------- | ------ | ------------------ | ------ |
| Resume frame `availableCommands` | `SessionNote.Catalog` | `(*Front).CommandCatalog`: `SkillItems` and `CommandItems` glob the catalog and command roots plus the resumed cwd's workspace roots. Test roots: `testdata/catalog`. Production roots: `DefaultCatalogRoots(home)`, `DefaultCommandRoots(home)` | Yes: the test frame carries `zeta-tools`; the production globs match 72 command files and 8 skill files on this machine | ✓ FLOWING |
| Resume frame `model` entry | `CommandItem{Name: "model", Hint: "<selector>"}` | Built in at `front.go:910-914` | Static by design (the wrapper's own command), identical on both paths | ✓ FLOWING |
| Resume frame `params.sessionId` | `sessionID` from `Handlers.ResumeSession` | Backend reply dug out by `createSessionID` (`lifecycle.go:109`, errors on an empty id) | Yes | ✓ FLOWING |

## Behavioral Spot-Checks

| Behavior | Command | Result | Status |
| -------- | ------- | ------ | ------ |
| Resume emits exactly one addressed catalog frame; refused resume none; second resume one more | `go test -race -count=1 -v -run '^TestSessionResumeEmitsCommandCatalog$' ./internal/acpfront` | `--- PASS: TestSessionResumeEmitsCommandCatalog (0.03s)`, exit 0; front log shows two "session resumed" lines | PASS |
| session/new locks, resume locks and no-replay locks | `go test -race -count=1 -v -run '^(TestSessionResumeEmitsCommandCatalog\|TestSessionNewEmitsCommandCatalog\|TestSessionNewEmitsCommandRoots\|TestSessionNewCatalogNoRoots\|TestResume\|TestOrcaCapabilityGateUsesResume\|TestResumeRejectsRelativeCwd\|TestResumeRecordsCwd\|TestResumeRecordsConfirmedSettings)$' ./internal/acpport ./internal/acpfront` | 9 tests PASS in acpfront, exit 0 (acpport: no test matches the pattern) | PASS |
| Both affected packages under the race detector (run once) | `go test -race -count=1 ./internal/acpport ./internal/acpfront` | `ok internal/acpport 5.089s`, `ok internal/acpfront 125.016s`, exit 0, zero "DATA RACE" lines | PASS |
| Tree compiles | `go build ./...` | exit 0 | PASS |
| Tree vets | `go vet ./...` | exit 0 | PASS |
| Documentation gate | `go run ./cmd/check-docs` | exit 0, no output | PASS |
| Strict lint, affected packages | `golangci-lint run ./internal/acpport/... ./internal/acpfront/...` (2.15.0) | 0 issues, exit 0 | PASS |
| Strict lint, whole repository | `golangci-lint run` | 0 issues, exit 0 | PASS |
| Plan Task 2 content gates | the four `sed ... \| grep -c` counts from the plan | 1 (ResumeSession emission), 1 (NewSession emission), 1 (resume named in the NoteCatalog comment), 0 (old statement) | PASS |
| Plan Task 3 content gates | the three `sed ... \| grep -c` counts from the plan | 1, 2, 1 | PASS |
| RED evidence record | `gsd_run check tdd-red-evidence .planning/tdd/261128-cwx-task1-red.json --raw` | `RED_EVIDENCE_OK` (1 test, 0 pass, 1 fail, target matched) | PASS |
| Item commits exist | `gsd_run query verify.commits c99d000 cdbad2e 5f5ef9d` | `all_valid: true` | PASS |
| Scope, reconstructed read-only from the committed `.planning/tdd/261128-cwx-base.txt` | `git diff --name-only <base> HEAD` filtered by the plan's exemption pattern (the plan's gate itself was not re-run; see Notes) | 11 paths in the committed range, 0 outside the five declared files and the two exempted groups; `go.mod` and `go.sum` unchanged | PASS |
| Nothing replayed as conversation history on resume | `TestResume`, `TestOrcaCapabilityGateUsesResume`, plus the new test | Zero chunk updates after resume, backend wire exactly resume then subscribe with no messages fetch, exactly one catalog frame | PASS |

Step 7c (probes): none declared by the plan or summary; no `scripts/*/tests/probe-*.sh` in the repository.

Not run: the whole-workspace `go test -race -count=1 ./...` (not a stated gate; no test outside the two packages drives `session/resume` over ACP except the environment-guarded live test under `test/realdesktop`, which stays disabled); the ACP TCK (not a repository gate); any live Orca or model call.

## Test Quality Audit

| Test File | Linked Truth | Active | Skipped | Circular | Assertion Level | Verdict |
| ----------- | ----------- | -------- | --------- | ---------- | ----------------- | --------- |
| `internal/acpfront/catalog_resume_test.go` | 1, 2, 3 | 1 | 0 | No: expected values are the wire vocabulary and the fixture, not output of the system under test | Behavioral (exact counts across three resumes, decoded session id equality, decoded items) | OK |
| `internal/acpfront/catalog_emit_test.go` (unchanged) | 4 | 3 | 0 | No | Value (exact counts, item substrings) | OK |

Disabled tests on requirements: 0. Circular patterns detected: 0. Insufficient assertions: 0.

Lock scope, confirmed as the SUMMARY states: the regression does not compare the resume frame with the session/new frame item for item, locks no workspace-level roots, and does not bound any client-side time window. One further limit I found: the scenario answers the requested id, so the test cannot tell the Handlers-returned id from the request id; that the code uses the returned id is verified by reading `agent.go:530-535`, not by a test.

## Requirements Coverage

Not applicable. No ROADMAP requirement IDs are assigned to this quick task. Decision coverage: not applicable (quick item, no CONTEXT.md).

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
| ---- | ---- | ------- | -------- | ------ |
| None | - | No TBD, FIXME, XXX, TODO, HACK or PLACEHOLDER marker in any of the five modified files; the only "placeholder" on an added line is a comment naming the real wire hint `<selector>` | - | None |

Info notes, none blocking:

1. The README clause "so a chat the client restores gets its list too" and the dialect paragraph's reader rule are the plan-prescribed wording for claims the plan's table labels `inferred` (C3, C4). The dialect paragraph limits its own strength ("read in the public Orca source ... and confirmed in the installed 1.4.280 bundle ...; none of it was observed live"); the README has no label convention. My own re-reads below corroborate the rule but add no designated second source, so the `inferred` labels stand.
2. The docs say every successful `session/resume` emits the frame. The adapter skips the emission when the handler is not a `CatalogProvider`, the sink is unbound, or the write fails, and still succeeds. In production the front is the provider and the sink is bound, so the statement holds for this wrapper; the same caveat existed for session/new since v0.21.0.

## Third-party evidence, re-read by the verifier

All read-only. Labels are the plan's; nothing here was observed live.

- **Orca public source at `aa7e2b6f06b`** (local clone, HEAD at that commit; neither local clone has `16dc39cfb7b`, as the plan's discrepancy note says). All seven source paths the dialect document cites exist at that commit, and the line anchors hold:
  - `src/main/acp/protocol/acp-session-setup.ts` L65-98: no id → `session/new`; `loadSession` first; `sessionCapabilities.resume != null` → `session/resume`; otherwise `throw ... (-32601, 'ACP agent cannot load or resume this session')` (C1).
  - `src/main/acp/session/start/acp-structured-handshake.ts` L126-129: `input.lanes.create(resume.sessionId, true)` before `connection.start(...)` (C3).
  - `src/main/acp/timeline/acp-session-event-routing.ts` L23-29: an update is adopted only when `notification.sessionId === lane.translator.providerSessionId`; `available_commands_update` → `adoptCommands` (C3).
  - `src/main/acp/session/acp-structured-acquire.ts` L158-173: events are routed as soon as the lane exists, and an `available_commands_update` triggers a publish. `src/main/acp/session/acp-structured-session-adapter.ts` L240-242: `readCommands` is "Not gated on ready: a list reported mid-startup is published only when it arrives". Together these support that the bridge's frame, which precedes the resume response, is adopted.
  - `src/main/native-chat/agent-session-wire/options/structured-agent-session-command-reads.ts` L7-19: the live list first (when defined, even empty), the at-rest scan only otherwise (C4). `src/main/acp/options/acp-structured-options.ts` L113-126: `adoptSession` does not reset the adopted commands.
  - `src/main/acp/history/acp-history-replay.ts` L239-241: a kept frame that precedes any `user_message_chunk` root is skipped (C10). `src/main/acp/launch/acp-launch-registry.ts` L133-160: the omp spec sets `modelDiscovery: { kind: 'session', sessionFolderArgs: ['--session-dir', folder] }` (C6) and no `historyCatchUp`, so for the omp card the frame is not even kept for catch-up.
  - `src/main/acp/discovery/acp-at-rest-commands.ts` L56: `scanTimeoutMs: 9_000` (C5).
- **Installed Orca 1.4.280** (both mounted images; `X-AppImage-Version=1.4.280`; the two cited chunks are byte-identical across them). `structured-agent-session-host-assembly-Cu5vgS2s.js` holds `function Cz`, `Vz`, `Rl`, `xh` and `var Sh=class extends Ll` wired as `atRestCommands`; `Cz` creates the lane with the id and `!0` before `start`; `Vz` carries the session-id comparison; `xh` carries the early-frame stash and `9e3`. `antigravity-chat-route-DP7u0C1q.js` holds the selection and the -32601 throw. The chunk-to-function pairing the executor wrote into the dialect document from a read-only look is accurate. Local evidence, supporting only.
- **Tracker**: `stablyai/orca#46401` (closed 2026-11-27; first comment: in a running chat the commands are "received and adopted mid-session") and `#37478` (closed 2026-11-05), as the plan cites them. `agentclientprotocol/agent-client-protocol#1378` (closed 2026-06-08): "Both resume the session, load just also replays the events."
- **Spec**: https://agentclientprotocol.com/protocol/v1/session-setup, fetched 2026-11-28: "Unlike session/load, the Agent MUST NOT replay the conversation history via session/update notifications before responding." The frame this item adds is a current-commands list, not history; that reading is the plan's C10 and stays `inferred`.
- **Designated sources**: `experiments/captures/EXP-ORCASRC-01.jsonl` lines 6, 9 and 18 say what the plan uses them for; `experiments/captures/v021-catalog-vm-menu.png` is tracked.
- **Claims table labels**: the SUMMARY keeps `inferred` on C2, C3, C4, C10, C12, C13, C14, `verified` only where a designated second source exists (C1, C5, C6, C7, C8, C9), and C11 as a local observation kept out of the protocol document. That matches the batch evidence standard.

## Executor choices, judged

| Choice | Verdict |
| --- | --- |
| Extra evidence files (`.planning/tdd/261128-cwx-task2-green.txt`, `-task3-gates.txt`, `-changed.txt`, `-base.txt`) | Acceptable. `-base.txt` is required by the plan; `-changed.txt` is written by the plan's own scope gate; the two gate records follow the repository's existing `.planning/tdd/` convention and match my re-runs. All sit under the exempted prefix |
| Two extra helpers and a decode type in the test, plus reuse of `catalogUpdateLines` and `newLifecycleSession` | Acceptable. Small pure helpers; frame selection is still by decoded `params.sessionId`; nothing weakened |
| Lint run during Task 1 | Harmless |
| Chunk-to-function pairing in the dialect document | Accurate against the installed build (above) |

## Human Verification Required

### 1. Restored chat lists the commands (the item's outcome)

**Test:** After the batch lands, rebuild zcode-acp from a commit that includes `cdbad2e` and install it where Orca launches it from. Both installed copies, `/home/nil/go/bin/zcode-acp` and `/home/nil/.local/bin/zcode-acp`, were built from `07d1152` (2026-11-27T19:47:12Z), before the fix. Reopen an existing chat, one Orca restores through `session/resume`, and type `/` in the composer.
**Expected:** The wrapper's command and skill list appears without the wait a discovery scan needs and without "No matching commands"; picking an entry runs it.
**Why human:** Needs a rebuilt and reinstalled bridge and a live Orca session, which the batch rules forbid the agents. Until then the running system still shows the regression: the installed bridge has no emission on the resume path.

If the list is still missing after the rebuild, the first things to re-read are the reader rule in the installed client (claims C3, C4) and the client's trace for whether the frame was adopted.

### 2. Brand-new chat still lists the commands

**Test:** On the same build, open a brand-new chat, type `/` before sending anything, then send one message and type `/` again.
**Expected:** The list is present after the first message at the latest. If it is missing only before the first message, that list comes from the client's discovery scan rather than a live frame (inferred from `stablyai/orca#46401`, not verified for the omp card); a miss there points at the scan's 9 s budget (C11 to C13), which this item does not change.
**Why human:** Same constraint; also the only way to settle claim C14 (the affected chats are restored chats).

## Notes for the Coordinator

- **Composition with 261128-cwy.** Nothing in this item conflicts with its planned one-call change in `(*Front).resumeSessionLocked`: this item does not touch `internal/acpfront/lifecycle.go`, and the emission stays in `agentAdapter.ResumeSession` (`internal/acpport/agent.go:530-537`), after the front's resume returns success. Two things for cwy to know: a resume that cwy makes fail emits no frame (correct), and any new cwy test that counts raw inbound ACP lines after a `session/resume` request will now see one extra `available_commands_update` line per successful resume (tests that read `h.Updates()` are unaffected). `TestSessionResumeEmitsCommandCatalog` will go red if cwy's change breaks, doubles or moves the emission.
- **Ledger row not written.** `.planning/WINDOWS.md` is outside the executor's scope gate, so the unrun-verify row for the live Orca check (proposed text under "Notes for the Coordinator" in the SUMMARY) is the coordinator's to add.
- **Scope gate rewrites a tracked file.** The plan's Task 3 gate redirects `git diff --name-only` into `.planning/tdd/261128-cwx-changed.txt`. It is committed with nine paths; a re-run on the committed tree rewrites it with eleven and shows the repository as modified. I reconstructed the check read-only instead (11 paths, 0 outside the exemptions).
- **Plan-design observation.** The plan labels the reader rule `inferred` (C3, C4) and, in the same document, prescribes a `[V-SRC]` source-read tag for it in the dialect document. The executor followed Task 3 and added the strength limiter. The wording tension is in the plan, not in the execution.

## Gaps Summary

No gap. All five truths are verified with behavioral evidence, all artifacts exist and are wired and flowing, all three key links hold, no lock was weakened, no debt marker or stub was introduced, and only the declared files plus the item's own evidence changed. What remains is the user's live check above.

---

_Verified: 2026-11-28T13:36:40Z_
_Verifier: gsd-verifier_

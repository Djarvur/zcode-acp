---
phase: 261128-sux
plan: 01
type: tdd
wave: 1
depends_on: []
files_modified:
  - internal/zcode/fake/scenario.go
  - internal/zcode/fake/fake.go
  - internal/zcode/fake/askautocontinue_test.go
  - internal/zcode/fake/binary_test.go
  - internal/zcode/fake/testdata/scenarios/
  - internal/zcode/fake/testdata/golden/
  - internal/acpfront/harness_test.go
  - internal/acpfront/lateanswer_test.go
  - internal/acpfront/planapproval_wire_test.go
  - internal/acpfront/testdata/steer/cancel-turn-failed.json
  - internal/acpfront/codingplan_cycle_test.go
  - internal/interact/responder.go
  - internal/interact/responder_test.go
  - internal/interact/userinputwait_test.go
  - internal/zcode/conn.go
  - internal/zcode/conn_test.go
  - internal/turn/machine.go
  - internal/turn/humanwait_test.go
  - internal/acpfront/front.go
  - cmd/zcode-acp/main.go
  - docs/protocol/app-server-dialect.md
  - README.md
autonomous: true
must_haves:
  truths:
    - "The bridge's reply to every session/requestRuntimePreferences ask carries askUserQuestionAutoResolutionEnabled false beside the two fields it sends today, on both production sites, and the two sites stay byte-identical. Locked by the byte lock in internal/interact/responder_test.go, the decoded-map lock in internal/zcode/conn_test.go, the 36 expect_answer fixtures in 35 files and the 35 reply lines in 34 golden transcripts."
    - "On the fake wire a question answered after the backend's auto-continue deadline still reaches the backend with the picked option under the question text, and the backend exchange is clean. The deadline is modeled at 300 ms for the real 300 000 ms and the answer is held 900 ms for the field's 977 s. TestLateAnswerToQuestionReachesBackend; red at HEAD 1565968."
    - "Contrast, green before and after the production change because the test scripts the host's reply itself: when a host leaves the preference unset the fake's modeled auto-continue fires at its deadline, records a note and drops the late reply; when the host sets it to false no timer is armed and the late reply is matched. TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset and TestAskAutoContinueModelStaysOffWhenHostDisablesIt."
    - "The fake refuses the auto-continue model on any method other than interaction/requestUserInput, on a non-positive value, and on a user-input ask whose params carry a schema.interaction discriminator, mirroring the backend, which times ordinary questions only. TestAskAutoResolutionMsValidation."
    - "A running turn whose session has a pending user-input ask is not stopped by the no-progress watchdog while the ask is pending, and the quiet-window fallback does not resolve it. When the last pending ask ends the turn gets a fresh progress budget and the veto count restarts. TestStallWatchdogHoldsWhileHumanAskPending and TestQuietWindowHoldsWhileHumanAskPending at the turn tier; TestTurnWaitsForHumanAnswerBeyondStallBudget on the fake wire, red at the head of Task 2."
    - "The hold is keyed by ask: ending one ask while another is pending keeps the hold, an end note for an unknown ask changes nothing, a note naming a session the front holds no machine for is dropped, and a turn that starts after a finished turn starts un-held. TestHumanWaitIsKeyedByAsk and TestHumanWaitIsClearedWhenATurnEnds at the turn tier, and the unknown-session call in the composed test."
    - "The Responder reports a user-input wait once per primary ask, (session, requestId, true) before the asker runs and (session, requestId, false) after it returns, and a joined re-announce reports nothing. TestUserInputWaitObserverSpansThePrimaryAsk."
    - "Plan approval with the reply shapes the installed Orca build sends: a picked Approve reaches the backend as content.answers mapping the question text to approve; a cancelled card reaches it as action cancel; an Approve pressed after the stall budget still arrives. The form offers exactly one choice, const approve and title Approve, with no Other choice and no text companion. TestPlanApprovalReachesBackendWithOrcaReplyShapes."
    - "The production composition passes the observer: wireResponder in cmd/zcode-acp/main.go adds interact.WithUserInputWaitObserver over the front's NoteHumanWait, and the composed tests build the Responder the same way."
    - "Guarantees that must stay green: a silent turn is still stopped by the watchdog with exactly one session/stop, the tool allowance still applies, the cancel grace locks, orphan recovery, the permission bridge, the re-announce dedupe, the stall error mapping, resume without replay and the command catalog frames."
  artifacts:
    - path: internal/interact/responder.go
      provides: answerRuntimePreferences adds askUserQuestionAutoResolutionEnabled false; the UserInputWaitObserver type, WithUserInputWaitObserver, and the two calls around a primary interaction/requestUserInput dispatch in Serve
    - path: internal/zcode/conn.go
      provides: the conn's built-in answerRuntimePreferences with the same three fields, byte-identical to the Responder's
    - path: internal/zcode/fake/scenario.go
      provides: Reverse.AskAutoResolutionMs with its three validation rules
    - path: internal/zcode/fake/fake.go
      provides: the modeled backend auto-continue in awaitReverse, gated on the host's runtime-preferences reply; the ErrAskAutoContinued sentinel and the auto-continued transcript note
    - path: internal/zcode/fake/askautocontinue_test.go
      provides: TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset, TestAskAutoContinueModelStaysOffWhenHostDisablesIt, TestAskAutoResolutionMsValidation
    - path: internal/acpfront/harness_test.go
      provides: the harness keeps the agent-side SDK connection and exposes AgentConn; ElicitationScript, SetElicitationScript and ElicitationAsks; CreateElicitation records the ask and holds or answers per the script
    - path: internal/acpfront/lateanswer_test.go
      provides: askWireScenario and newAskFront; TestRuntimePreferencesAnswerDisablesAskAutoContinue, TestLateAnswerToQuestionReachesBackend, TestTurnWaitsForHumanAnswerBeyondStallBudget
    - path: internal/acpfront/planapproval_wire_test.go
      provides: TestPlanApprovalReachesBackendWithOrcaReplyShapes with its approve, cancel and late-approve arms
    - path: internal/turn/machine.go
      provides: Machine.NoteHumanWait; the hold in stallRemainingLocked and in the quiet branch of onWatcherObservation; the fresh budget and veto restart when the last ask ends; the set cleared in finishTurn
    - path: internal/turn/humanwait_test.go
      provides: TestStallWatchdogHoldsWhileHumanAskPending, TestQuietWindowHoldsWhileHumanAskPending, TestHumanWaitIsKeyedByAsk, TestHumanWaitIsClearedWhenATurnEnds
    - path: internal/interact/userinputwait_test.go
      provides: TestUserInputWaitObserverSpansThePrimaryAsk
    - path: internal/acpfront/front.go
      provides: Front.NoteHumanWait, the registry lookup from a session id to its turn machine
    - path: cmd/zcode-acp/main.go
      provides: wireResponder passes interact.WithUserInputWaitObserver(front.NoteHumanWait)
    - path: internal/zcode/fake/testdata/scenarios/
      provides: 34 of the 46 scenario files, each expect_answer on the runtime-preferences reverse carrying the third field
    - path: internal/zcode/fake/testdata/golden/
      provides: 34 of the 46 golden transcripts, the host reply line carrying the third field
    - path: internal/acpfront/testdata/steer/cancel-turn-failed.json
      provides: the steer fixture's expect_answer carrying the third field
    - path: internal/acpfront/codingplan_cycle_test.go
      provides: the coding-plan cycle's expect_answer carrying the third field
    - path: internal/interact/responder_test.go
      provides: migratedRuntimePrefsJSON with the three sorted fields
    - path: internal/zcode/conn_test.go
      provides: the conn router's expected result map with the third field
    - path: docs/protocol/app-server-dialect.md
      provides: the runtime-preferences row states the three-field answer and the reason, with its source citations
    - path: README.md
      provides: one sentence in the ask-the-user section saying the dialog waits for the answer
  key_links:
    - from: internal/interact/responder.go
      to: internal/zcode/conn.go
      via: answerRuntimePreferences in both packages marshals the same three-key map; responder_test.go locks the bytes and conn_test.go locks the decoded map
    - from: internal/acpfront/lateanswer_test.go
      to: internal/zcode/fake/fake.go
      via: the scenario's user-input reverse arms the modeled auto-continue; the fake reads the bridge's reply to the runtime-preferences reverse and arms the timer only when the reply leaves the preference unset
    - from: internal/interact/responder.go
      to: internal/acpfront/front.go
      via: Serve calls the observer around a primary user-input dispatch; wireResponder passes front.NoteHumanWait
    - from: internal/acpfront/front.go
      to: internal/turn/machine.go
      via: NoteHumanWait resolves the session in the registry and calls Machine.NoteHumanWait with the ask's requestId
    - from: internal/turn/machine.go
      to: internal/turn/machine.go
      via: stallRemainingLocked returns the full budget while asks are pending and the quiet branch of onWatcherObservation returns without resolving
    - from: internal/acpfront/planapproval_wire_test.go
      to: internal/acpport/userinput.go
      via: the test answers elicitation/create with the Orca shape, a single q1 string holding the choice const, and reads the reply the bridge sends to the backend
---

<objective>
Make an answer given in an Orca form reach the agent however late it comes, and prove on the fake wire that plan approval arrives with the reply shape Orca really sends.

Two reports, two different defects, and a third loss point that the first fix brings forward:

1. A late answer to a question is lost in the backend, at its five-minute auto-continue. The backend gives an ordinary AskUserQuestion five minutes and then commits an empty answer so the model continues with best judgment. That window is on by default, and the host switches it off through its reply to session/requestRuntimePreferences. The bridge's reply omits the key, so the window stays on, the form in Orca stays open, and the late answer is relayed faithfully and dropped. The fix is one field on the bridge's reply, at both production sites.
2. Plan approval is a different defect, the one 261127-v5d fixed. Every plan-approval ask in the logs failed before that fix and for a reason that did not depend on delay. No plan-approval ask has been made since, so the fix has never been exercised live. This plan locks it on the fake wire with the reply the installed Orca build sends.
3. Once the backend no longer ends the ask at five minutes, the bridge's own turn bounds are the next place a late answer dies: the no-progress watchdog stops the turn and the quiet-window fallback can end it, and in both the form stays open. A turn that waits on a person must be held by neither.

Purpose: the user answers a form when they can; the answer must count.

Output: one field on the runtime-preferences answer at two sites with its lock updates, the fake's model of the backend auto-continue, a hold on the turn machine for pending human asks with the Responder observer and the front wiring, four new test files, the documentation row and one README sentence. No new dependency. No change to internal/hostsvc, internal/acpfront/auth.go, internal/interact/familysel.go or their tests, which the quick task dispatched after this one owns.

Not claimed: that plan-mode exit was observed failing with a bridge built from 07d1152. It was not observed at all after that commit. The live check in the real Orca window is the user's step; no step of this plan restarts Orca, the desktop app-server or the installed bridge binary.
</objective>

<execution_context>
@$HOME/.zcode/gsd-core/workflows/execute-plan.md
@$HOME/.zcode/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/PROJECT.md
@.planning/STATE.md

Read-only sources outside this checkout, never modified: the ZCode source clone at ../zcode-src (commit a60ba6a7e5a0, cli package version 0.17.1) and the Orca source clone at ../orca (commit aa7e2b6f06b, package version 1.4.214). The installed builds differ from both clones and were checked separately at planning time: the running backend is ZCode 4.0.0 and the running client is Orca 1.4.280. The executor needs none of the installed builds; every test in this plan runs against the fake.

## Verdict: two bugs, and a third loss point

| Report | Where the answer is lost today | One bug or two |
|--------|-------------------------------|----------------|
| A question answered after about sixteen minutes | In the backend, at its five-minute auto-continue, which is on because the bridge's runtime-preferences reply never says otherwise. The bridge relays the late answer correctly; the backend has already forgotten the request and drops it. | Bug 1, in the bridge: `answerRuntimePreferences` in internal/interact/responder.go and its twin in internal/zcode/conn.go |
| Plan approval does not reach ZCode | Before 07d1152, in the bridge's answer mapping: the display label went through verbatim and the backend denied it as plan feedback. Fixed by 261127-v5d. | Bug 2, already fixed; never exercised live since |
| Either form, answered later than the bridge's turn bounds | In the bridge, once bug 1 is fixed: the no-progress watchdog sends session/stop, and the quiet-window fallback can resolve the prompt as end_turn. The form stays open and the answer is dropped. | Not where the two reported answers were lost; it is the next loss point |

## Evidence for report 1, the coordinator's own question on 2026-11-28

Read from three records, read-only: the backend's runtime log, Orca's journal database and Orca's trace. Times are UTC. Only method names, timestamps, id shapes and outcomes were read; no prompt text.

| Time | Record | What it shows |
|------|--------|---------------|
| 17:08:24 | backend log | The main agent's SendMessage call starts a background subagent of type gsd-plan-checker. The tool call itself completes in 161 ms. |
| 17:18:27 | backend log | The subagent's second turn starts in the same backend session. |
| 17:20:04.367 | backend log | The PreToolUse hook allows the AskUserQuestion tool call `call_11eb19da…`. |
| 17:20:04.391 | Orca journal, sequence 618 | Orca observes the bridge's elicitation/create, ACP request id 1588. One question, three options. |
| 17:25:04.409 | backend log | `tool.permission.resolved`, decision modify, no reason, requestId `perm_3f3f0500…`: 300.04 seconds after the hook. The tool call then completes in 29 ms. The broker logs decision modify only for an accepted response, so the backend received an accept carrying no answers. |
| 17:25:27 to 17:26:01 | backend log | The subagent continues: two Bash calls, then the turn completes. The backend did continue; it ignored the person's choice. |
| 17:25:04 to 17:36:21 | Orca journal | No event at all between sequence 618 and 619. Orca neither timed the card out nor withdrew it. |
| 17:36:21.871 | Orca journal, sequence 619 | The person picks option o2. resolvedBy is desktop-renderer, revision 2. |
| 17:36:56.771 | Orca journal, sequence 620 | The person types the same choice into the chat. |

The same ceiling on the whole day: of 85 AskUserQuestion resolutions in the backend log on 2026-11-26 to 2026-11-28, none resolves later than 300.05 seconds after its hook, and six sit at 300.03 to 300.05 seconds. The six span four backend sessions, so the loss is not specific to one chat or to subagents. Under the old bridge build the same shape is visible in Orca's journal for 2026-11-27: a question asked at 19:03:41 and answered at 19:18:25, with the agent's continuation journaled from 19:08:43, five minutes after the ask.

The answer's exact bytes on the back leg are not recorded anywhere: the bridge's stderr is not persisted by Orca and no wire capture exists. That the bridge relayed the answer to the first envelope's wire id is inferred from the code path (claim C10). What is observed is that Orca resolved the card at 17:36:21.871 with option o2 and that the backend had closed the request at 17:25:04.409.

## Evidence for report 2, plan approval

| Time (UTC) | Backend session | Seconds until resolved | Outcome in the backend log |
|------------|-----------------|------------------------|----------------------------|
| 2026-11-26 16:42:02 | sess_68d06d92 | 2620 | deny, reason Approve |
| 2026-11-26 16:42:20 | sess_68d06d92 | 4 | deny, reason Approve |
| 2026-11-26 16:47:23 | sess_68d06d92 | 2 | deny, reason Approve |
| 2026-11-27 10:18:40 | sess_8205aa7e | 5 | deny, reason Approve |
| 2026-11-27 10:19:04 | sess_8205aa7e | 6 | deny, reason Permission request cancelled; Orca's card is in state cancelled |
| 2026-11-27 10:43:02 | sess_8205aa7e | 102 | deny, reason Approve |
| 2026-11-27 10:44:33 | sess_8205aa7e | 8 | deny, reason Approve |
| 2026-11-27 10:47:53 | sess_8205aa7e | 6 | deny, reason Approve |
| 2026-11-27 10:51:44 | sess_8205aa7e | 3 | deny, reason Approve |
| 2026-11-27 10:54:28 | sess_8205aa7e | 5 | deny, reason Approve |

These ten are every ExitPlanMode permission resolution in the backend's runtime logs from 2026-11-21 to 2026-11-28. All ten predate 261127-v5d, whose commits landed at about 19:35 on 2026-11-27; the fixed bridges were put in place at 19:57 and 20:01 that day. Seven of the nine label denials were answered in two to eight seconds, so the pre-fix failure did not depend on delay: it is the label the old bridge passed through, which the backend treats as plan feedback.

After the fixed bridges were installed there is no plan-approval ask in the backend's runtime log and none in Orca's journal; the last card with a single Approve option is the one at 10:54:23. Whether plan-mode exit still fails with a bridge built from 07d1152 therefore cannot be read from any record: it has not been tried. By analysis (claim C11) a prompt Approve works at 07d1152: the installed Orca build answers a picked choice with the choice's const, the bridge maps that const to approve under the question text, and the backend allows it. A one-question Orca card cannot be submitted empty, so no skip-shaped accept exists for plan approval. Plan approval is excluded from the five-minute auto-continue by the backend itself (claim C3).

## The four candidates

| Candidate | Verdict | Evidence |
|-----------|---------|----------|
| The turn stall recovery of 261125-r6o treating a waiting turn as stalled | Not where the reported answers were lost. It is the next loss point for a foreground turn once bug 1 is fixed: 15 minutes with no tool active, 30 minutes with one. | The incident's question came from a background subagent turn, which no prompt machine watches, and the five-minute timer fired first. Budgets in internal/turn/machine.go; claim C8. |
| A timeout or expiry on the pending ask in internal/interact | Ruled out. | The requestUserInput row has Deadline 0. The dedupe entry is refreshed by every joined re-announce, and the backend re-announces at 1 s doubling to a 10 s cap, inside the 20 s entry lifetime. One card in Orca for 977 s. Claim C7. |
| The backend cancelling the ask | Confirmed as the cause of report 1. | Claim C1, C2 and C4; the 300.04 s line above. |
| A client-side deadline in Orca | Ruled out for the installed build. | Orca's request store has no timer; the card stayed pending 977 s. Claim C6. |

A fifth loss point found while verifying the first: the quiet-window fallback in the turn machine resolves a silent turn after 48 vetoed settles, about two minutes (claim C9). A turn waiting on a person is silent. Whether it fired in the field is not established; the code is, so Task 2 holds it too.

## Third-party behaviour claims relied on

| ID | Claim | Label and sources |
|----|-------|-------------------|
| C1 | The ZCode backend gives an ordinary AskUserQuestion a five-minute window and then commits an empty answer, so the model continues with best judgment. | verified. Upstream design document `docs/ask-user-question-auto-resolution.md` in zai-org/ZCode (the goal paragraph and the product timeline). Upstream source `apps/zcode-cli/packages/bootstrap/src/zcode-protocol-v4/interaction-registry.ts` lines 30 to 31 (60 000 and 300 000) and 335 to 343 (the deadline resolves with an accept whose answers are empty). Supporting: the installed 4.0.0 and 3.18.2 bundles carry the same two constants, and the backend's own log never resolves a question later than 300.05 s. |
| C2 | The window is on by default and the host switches it off through its reply to session/requestRuntimePreferences. | verified. Upstream source `packages/shared/src/zcode-protocol/index.ts` lines 2142 to 2156: the strict result schema declares `askUserQuestionAutoResolutionEnabled` with default true. `server-operations.ts` lines 3291 to 3405: the session-start handshake applies the host's value before the runtime can issue a first question. The design document's settings paragraph: default on for upgrade compatibility; once off, questions wait for the answer. Supporting: the same schema and default in the 3.17.1, 3.18.2 and 4.0.0 bundles on this machine, and this repository's own study of the reference adapter, `docs/research/reference-adapters.md` row 7, which records that the reference answers with the key set to false. |
| C3 | Ordinary permission requests and ExitPlanMode plan approval do not take part in the auto-end. | verified. Design document line 7 states it. `interaction-broker.ts` lines 417 to 452 register plan approval with kind other; `interaction-registry.ts` lines 124 to 126 arm the timer for kind askUserQuestion only. |
| C4 | When the window elapses the backend aborts its reverse request internally: every wire id of the request is forgotten, nothing is written to the host, and a later reply for one of those ids is dropped without a message. | verified. Upstream source `bootstrap/src/zcode-protocol/server.ts` lines 1022 to 1162 (requestClient, the abort handler, resolveClientRequest, cleanupClientRequest) and `interaction-response-race.ts` from line 20. Supporting: Orca's card was never withdrawn. |
| C5 | Orca's form elicitation answers a picked choice with an accept whose content maps the property to the choice's const, and a dismissed card with action cancel. A one-question card cannot be submitted empty. | verified for the installed build. Orca source at aa7e2b6f: `src/main/acp/requests/acp-form-elicitation.ts` lines 68 to 92 (the value is the const, the label the title) and 203 to 259 (the reply builder); `src/shared/agent-session/requests/prompts/agent-session-question-answer.ts` lines 168 to 216 (at least one question must be answered). The installed 1.4.280 bundle carries the same code in its unpacked main chunk that holds the form elicitation. Not checked: Orca's issue tracker and release notes. |
| C6 | Orca puts no deadline on an open elicitation or permission request; it is answered, or withdrawn when its context aborts. | verified for the installed build. Orca source at aa7e2b6f: `src/main/acp/requests/acp-structured-prompts.ts` lines 41 to 102. The installed 1.4.280 bundle carries the same class in its host-assembly chunk, with no timer. Supporting: the card stayed pending 977 s. |
| C7 | The backend re-announces a pending reverse request at 1 s, doubling to a 10 s cap. | verified. Upstream source `server.ts` line 60 and lines 1096 to 1118. |
| C8 | A question's tool call is announced as scheduled before the ask, so the bridge's machine sees a tool active and a foreground turn waiting on a question runs on the 30-minute watchdog budget. | verified. The 15 and 30 minute constants in internal/turn/machine.go. Orca's journal holds a tool card for 61 of 64 mapped AskUserQuestion calls, journaled at the same instant as the question; the bridge emits that card from the scheduled event, which is also what sets the tool active. |
| C9 | The quiet-window fallback resolves a silent turn after 48 vetoed settles, about two minutes at the default quiet window. | verified as code: the DefaultMaxQuietVetoes comment in internal/turn/machine.go. Whether it fired during a pending question is inferred and not established: the one recorded foreground turn with a five-minute pending question, on 2026-11-27, stayed open under an older bridge build, and the reason is not recorded. |
| C10 | The bridge relayed the person's 17:36:21 answer to the backend on the first envelope's wire id, and the backend dropped it. | inferred. From the code path of Responder.Serve and the backend's resolveClientRequest. The bytes are not recorded. |
| C11 | With 07d1152 a prompt Approve reaches the backend as approve and is allowed. | inferred. From the installed Orca reply shape (C5) and the mapping 07d1152 ships with its unit tests. No plan-approval ask has been made since the fixed bridges were installed. Task 3 locks it on the fake wire; the live check remains the user's. |
| C12 | A stall stop while a question is pending cancels the backend's ask and leaves Orca's card open, so a later answer is dropped. | inferred from code: the bridge sends no cancellation for an elicitation on stall or cancel. Task 2's red run shows the stop on the fake wire. |
| C13 | ZCode versions older than 3.17.1 declare the same key. | inferred. None is on disk; 3.17.1, 3.17.2, 3.18.2 and 4.0.0 were checked and all declare it in the strict result schema. |

The bridge's reply is checked against a strict schema, so a key the backend does not declare would fail every session create. Every backend version on this machine declares this one.

## What the three landed items do to this behavior

None of 261128-cwv, 261128-cwx and 261128-cwy touches a file this plan changes, and none changes the loss.

- 261128-cwv adds the Other choice and a text companion to the ordinary question form and maps a typed answer back. The backend's five-minute timer is independent of the form's shape, so the incident reproduces identically with cwv. A discriminator-bearing ask, plan approval included, gains no Other choice.
- 261128-cwx emits the command catalog on the resume path. Unrelated.
- 261128-cwy runs the silent authenticate before a backend resume. Unrelated; it owns internal/acpfront/auth.go, which this plan does not touch.

## Verified planning facts

- All baselines below were measured at HEAD 1565968 on 2026-11-28.
- The two production answer sites are `answerRuntimePreferences` in internal/interact/responder.go and the conn method of the same name in internal/zcode/conn.go. They must change together: scenario files such as permission-allow.json are replayed by the fake tier with the conn's router as host and by the composed tier with the Responder as host, so one fixture cannot expect two answers.
- The two-field answer is asserted at 36 places in 35 fixture files, all as the expect_answer of a session/requestRuntimePreferences reverse: 27 single-line spellings in 26 scenario files, 8 pretty-printed spellings in 8 more scenario files, and the steer fixture. The replacement is structural, not a single literal.
- The same answer is recorded in 35 lines of 34 golden transcripts, each a complete reply object ending its line.
- Go-side locks: the `migratedRuntimePrefsJSON` constant in internal/interact/responder_test.go, the expected map behind `assertRuntimePreferencesReply` in internal/zcode/conn_test.go, and the inline expect_answer in internal/acpfront/codingplan_cycle_test.go. The `runtimePrefsAnswer` constant in internal/zcode/fake/binary_test.go is the scripted host's canned reply AND the happy-turn scenario's expect_answer, so it joins the three fields together with every other counterparty expectation (coordinator-approved Rule 3 amendment: the plan originally said it does not change; the plan checker's own fixture updates left this one counterparty behind, and the binary tier cannot stay two-field once the bridge replies three fields). The captures under experiments/ record an experiment host's answer and are never rewritten.
- The fake's golden corpus enumerates every JSON file in internal/zcode/fake/testdata/scenarios and fails on one without a replay driver and a golden. The new scenarios are therefore built in Go inside the test files, as internal/acpfront/stall_test.go does.
- The composed harness discards the agent-side SDK connection that `acpport.NewUserInputAsker` needs; the harness change in Task 1 keeps it.
- Suites at HEAD, without the race detector: internal/zcode/fake 20.8 s, internal/interact 1.4 s, internal/turn 6.6 s.

## Alternatives considered

- Keep the two-field reply and send workspace/updateInteractionPreferences from the bridge instead. Rejected: it adds a new strict host-to-backend request with a workspace reference on every create and resume, and it would still change every transcript and golden.
- Change only the Responder's answer and leave the conn fallback. Rejected: the shared fixtures cannot expect two answers, and two replies in one codebase is a trap.
- Leave the turn bounds alone and report them. Rejected: two of the 74 question cards recorded since 2026-11-26 were answered after more than thirty minutes, 33 and 44 minutes, so after Task 1 alone the same symptom would return for this user.
- Make the preference configurable. Not planned: one constant with its reason is the whole need, and the person can still cancel a turn.

A consequence to record in the SUMMARY: with the auto-continue off, a question nobody answers holds its turn until the person answers or cancels. The backend's own default exists so that a question does not block a task indefinitely, and Orca's card has neither the countdown nor the pause control the desktop has, so through the bridge that default could only discard answers.

## Mutable scope

- The starting commit of this item is only knowable when execution begins; the scope gates read it from the base record.
- The goldens are edited by replacing the reply object, never by re-recording with the update flag, so an unrelated drift cannot hide inside this change. The fake package suite must then pass without the flag.
- If a gate already passes at its baseline when execution begins, the executor records that in the SUMMARY instead of forcing it.

## Scope discipline

- Planning is complete. The executor does not restart, reconfigure or rebuild the running Orca, the desktop app-server or the installed bridge binary, and modifies nothing outside this checkout except reading the two source clones. Whether a real late answer now continues is the user's check after the batch lands.
- Batch commit rules, which this plan states and does not contradict. TDD evidence under `.planning/tdd/` is a tracked workflow artifact and every evidence file this plan names is committed WITH the task that produces it. The planning artifacts of this item, its PLAN.md and SUMMARY.md, are never committed by the executor: the coordinator commits them when the batch completes. A planning file of this item inside the diff is a breach, not an exemption.
- No gate of this plan writes its output into a file. The evidence files are written once by the task that produces them.
- Do not run go mod tidy. Do not stage the other items' untracked planning directories.
- The documentation gate is `go run ./cmd/check-docs`.
- The quick task dispatched after this one owns internal/hostsvc, internal/acpfront/auth.go, internal/interact/familysel.go and their tests. None is touched here.
</context>

<source_coverage>
| Source | Item | Plan coverage | Status |
|--------|------|---------------|--------|
| GOAL | Identify with evidence where each of the two answers is lost and whether it is one bug or two | Context: verdict table, both evidence tables, the candidates table, claims C1 to C13 | COVERED |
| GOAL | For the first-hand incident, establish what the client sent, what the bridge passed to the backend and why the agent received an empty answer | Context: evidence for report 1; claims C1, C2, C4, C5 and C10 | COVERED |
| GOAL | For plan mode, establish whether the failure still occurs with a bridge built from 07d1152, with the asks, timestamps and outcomes | Context: evidence for report 2; claim C11; Task 3 | COVERED |
| GOAL | Reproduce on the fake wire with a delayed answer, simulated without a real sixteen-minute wait | Task 1 (300 ms for 300 000 ms, a 900 ms held answer); Task 2 (150 and 300 ms stall budgets) | COVERED |
| GOAL | The plan-approval case uses the answer shape Orca really sends, read from the Orca source | Task 3; claim C5 | COVERED |
| GOAL | Fix it so both answers reach the backend | Tasks 1 and 2; Task 3 locks report 2 | COVERED |
| GOAL | Add regression tests | Tasks 1 to 3 | COVERED |
| GOAL | Candidates to verify: stall recovery, a pending-ask timeout, the backend cancelling the ask, a client-side deadline | Context: the candidates table | COVERED |
| GOAL | Name the functions touched and say what each landed item does | Context: what the three landed items do; the artifacts list names every function | COVERED |
| GOAL | Keep out of the files of the quick task dispatched after this one | Context: scope discipline; the scope gates of Tasks 1 to 3 | COVERED |
| REQ | No ROADMAP requirement IDs are assigned to this quick task | N/A | COVERED |
| RESEARCH | None; no research phase | N/A | COVERED |
| CONTEXT | Batch commit rules, TDD evidence committed with its task, planning files left to the coordinator, no gate output into a tracked file | Context: scope discipline; every task's commit step and gates | COVERED |
| CONTEXT | Every third-party claim labelled verified or inferred | Context: claims table | COVERED |
| CONTEXT | The live Orca check stays the user's step | Objective; Task 3 acceptance | COVERED |
</source_coverage>

<dependency_graph>
Task 1 is the tracer: the fake models the backend's auto-continue, a composed test answers late, and the fix turns the auto-continue off.
Task 2 depends on Task 1: its composed test needs the ask scenario, the harness elicitation script and a bridge that no longer ends the question at five minutes.
Task 3 depends on Task 2: its late-approve arm is green only once a turn waits for the person.
files_modified has no entry owned by another quick task on this branch; the files 261128-cwy changed are disjoint from this list.
</dependency_graph>

<tasks>

<task type="tracer" tdd="true">
  <name>Task 1: Switch off the backend's five-minute auto-continue, so a late answer reaches the backend</name>
  <files>internal/zcode/fake/scenario.go, internal/zcode/fake/fake.go, internal/zcode/fake/askautocontinue_test.go, internal/acpfront/harness_test.go, internal/acpfront/lateanswer_test.go, internal/interact/responder.go, internal/zcode/conn.go, internal/interact/responder_test.go, internal/zcode/conn_test.go, internal/acpfront/codingplan_cycle_test.go, internal/acpfront/testdata/steer/cancel-turn-failed.json, internal/zcode/fake/testdata/scenarios/, internal/zcode/fake/testdata/golden/, docs/protocol/app-server-dialect.md, README.md</files>
  <behavior>
    - Fake model, host leaves the preference unset: a user-input reverse with ask_auto_resolution_ms armed is forgotten at that deadline, one note carrying the marker auto-continued is recorded, a declared expect_answer fails the run with an error that wraps ErrAskAutoContinued, and the late reply is dropped. TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset; green before and after the production change.
    - Fake model, host sets the preference to false: no timer is armed, the late reply is matched, the run is clean and no auto-continued note exists. TestAskAutoContinueModelStaysOffWhenHostDisablesIt; green before and after.
    - Fake validation: ask_auto_resolution_ms is refused on a reverse whose method is not interaction/requestUserInput, with a value that is not positive, and on a user-input ask whose params carry a schema.interaction discriminator; each rejection names the field. TestAskAutoResolutionMsValidation.
    - The bridge's reply to session/requestRuntimePreferences carries askUserQuestionAutoResolutionEnabled false: the create rule's expect_answer with the three fields is satisfied and the reply on the back leg reads false. TestRuntimePreferencesAnswerDisablesAskAutoContinue; red at HEAD with the mismatch between the three wanted fields and the two sent.
    - A question answered 900 ms after the ask, three times the modeled 300 ms deadline, reaches the backend: no auto-continued note, a clean backend exchange, the prompt answering end_turn, and the reply to the ask's reverse carrying the picked option under the question text. TestLateAnswerToQuestionReachesBackend; red at HEAD with one auto-continued note.
    - The client sees exactly one elicitation/create for the ask, scoped to the backend session.
    - After the change the fake package, the zcode package, the interact package and the acpfront package suites pass without the golden update flag, and the two production answer sites are byte-identical.
  </behavior>
  <action>
    Before anything else, record the commit this item starts from: write the output of git rev-parse HEAD to .planning/tdd/261128-sux-base.txt. The scope gates compare against it, because the branch is shared with other items.

    Commit rule for this item: every file under .planning/tdd/ is a tracked workflow artifact and is committed WITH the task that produces it (.planning/tdd is not gitignored). The planning artifacts of this item, its PLAN.md and SUMMARY.md, are never committed by the executor: the coordinator commits them when the batch completes. This task makes two commits: a test commit with the RED, then a feat commit with the GREEN.

    Step 1, the fake's model of the backend auto-continue (test support, part of the test commit).
    - In internal/zcode/fake/scenario.go add to Reverse the field AskAutoResolutionMs of type int with the json tag ask_auto_resolution_ms and omitempty. Its doc comment states the model: the backend gives an ordinary AskUserQuestion a window and then commits an empty answer; a reverse still unanswered after this many milliseconds is treated as auto-continued by the server, the reverse is forgotten so that a late reply is dropped as the real backend drops it, a note is recorded, and a declared expect_answer fails the run. The timer is armed only when the host's reply to an earlier session/requestRuntimePreferences reverse did not set askUserQuestionAutoResolutionEnabled to false, which is the backend's default-on rule.
    - In the same file declare the unexported constant methodRequestUserInput for the method name, and the exported sentinel ErrAskAutoContinued with the text fake: ask auto-continued before the expected answer arrived, and the exported string constant NoteAskAutoContinued with the text auto-continued.
    - Extend the validation of Reverse so that a non-zero AskAutoResolutionMs is refused when the value is negative or zero, when r.Method is not the user-input method, or when r.Params decodes to a JSON object whose member schema holds a non-empty string member interaction. Each rejection wraps errInvalidScenario and names the field ask_auto_resolution_ms; the three messages begin ask_auto_resolution_ms must be > 0, ask_auto_resolution_ms is only defined for interaction/requestUserInput and ask_auto_resolution_ms is not defined for an ask carrying a schema.interaction discriminator.
    - In internal/zcode/fake/fake.go the server gains two fields guarded by revMu: reverseMethod, a map from id key to method, and askAutoContinueOff, a bool. runReverse and runReannounce record the method under the id key; forgetReverse deletes it too. awaitReverse becomes a thin wrapper over a new awaitReverseMode that takes one more bool, model; runReverse passes true for the first envelope and every other caller passes false. In awaitReverseMode, when model is true, the reverse's AskAutoResolutionMs is positive and askAutoContinueOff is false, a third timer is armed beside the existing two; when it fires the method forgets the id, records a DirNote line built as reverse METHOD ID auto-continued at Nms (the host left askUserQuestionAutoResolutionEnabled unset) with the marker taken from NoteAskAutoContinued, and, when the reverse declares an expect_answer, sets the run error to an error wrapping ErrAskAutoContinued that names the method and the id; then it returns, so the rule's remaining side effects run and the turn goes on, as the real turn does. In resolveReverse, inside the existing revMu section, when the id's method is zcode.MethodRequestRuntimePreferences and the reply's result is a JSON object whose member askUserQuestionAutoResolutionEnabled is the boolean false, set askAutoContinueOff to true. The existing timeout and stream-close arms keep their text and behavior.
    - Add internal/zcode/fake/askautocontinue_test.go in package fake_test. Reuse roundTripPipes, startFake and waitServed from roundtrip_test.go and writeInvalidScenario and assertScenarioRejected from scenario_test.go; do not redefine them. Build the scenarios in Go, never as JSON files in the scenario directory, because the golden corpus enumerates that directory and fails on a file without a driver.
    - askAutoScenario builds one scenario: a session/create rule whose side effect is a reverse session/requestRuntimePreferences for session sess_auto with timeout 3000 ms and no expectation; a session/send rule whose side effect is a reverse interaction/requestUserInput with params carrying requestId perm-auto-1, sessionId sess_auto, turnId turn_auto, toolCallId tc_auto, toolName AskUserQuestion, one question Ship? with the single option Ship it, timeout 3000 ms, AskAutoResolutionMs 80, and the expect_answer of an accept whose content.answers maps Ship? to Ship it; unknown_method answering -32601; eof_drain_ms 50.
    - askAutoHost returns a zcode.Conn OnRequest handler for a scripted host: the runtime-preferences ask is answered with a caller-supplied raw JSON result; the user-input ask sleeps 240 ms and is then answered with the accept above; anything else is not handled.
    - runAskAuto composes the pipes, the fake, a zcode.Conn over the host end with that handler, calls session/create and then session/send through the conn, waits a further 300 milliseconds so the scripted late reply is always sent, closes the conn, and returns the transcript and the fake's error.
    - TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset passes the two-field reply the bridge sends today and requires: the error wraps fake.ErrAskAutoContinued; exactly one DirNote line contains fake.NoteAskAutoContinued. TestAskAutoContinueModelStaysOffWhenHostDisablesIt passes the three-field reply with the third field false and requires: no error; no DirNote line with the marker; one DirIn line carrying the id fake-2 and the text Ship it. TestAskAutoResolutionMsValidation writes three scenario bodies with writeInvalidScenario and requires each rejection through assertScenarioRejected: the field on a reverse for interaction/requestProviderRuntimeHeaders, the value -1 on a user-input reverse, and the value 80 on a user-input reverse whose params carry the discriminator plan_approval.

    Step 2, the composed harness.
    - In internal/acpfront/harness_test.go the FrontHarness gains an unexported field agentConn of type *acp.AgentSideConnection, assigned from the value acpport.NewAgentSideConnection returns in ComposeFront, and the exported method AgentConn returning it. Its doc comment says the user-input asker is built over that connection after composition and before the first frame.
    - Add the exported type ElicitationScript with the fields Response of type acp.CreateElicitationResponse, Delay of type time.Duration and Gate of type a receive-only channel of empty structs. RecordingClient gains elicitScript and elicitAsks, SetElicitationScript installs the script, ElicitationAsks snapshots the asks in arrival order, and CreateElicitation records the ask and then answers per the script exactly as RequestPermission does: a positive Delay arms a timer, a non-nil Gate blocks, the request context ends the hold with its error, and otherwise the scripted Response is returned. A zero script keeps returning a zero response, so no existing test changes meaning. Correct the two doc comments that call the elicitation callbacks a no-op.

    Step 3, the composed tests. Create internal/acpfront/lateanswer_test.go in package acpfront_test. Imports: context, encoding/json, strings, testing, time, the ACP SDK, and the acpfront, acpport, interact, zcode and fake packages. Reuse openPermissionSession's shape for opening a session and corpusModelSelection only if a model is configured; this file configures none, so session/new sends no setModel.
    - File-level constants: askWireSessionID sess_ask1, askWireTurnID turn_ask1, askWireToolCallID tc_ask, askWireRequestID perm-ask-1, askWireQuestion Ship the release?, askWirePicked Ship it, askPrefsReverseID fake-1, askReverseID fake-2, askAutoContinueMs 300, askReverseTimeoutMs 5000, askLateAnswerHold of 900 milliseconds. A file comment states what each modeled number stands for: 300 ms for the backend's 300 000 ms, 900 ms for the 977 seconds of the recorded incident.
    - askWireScenario(t, toolName, reverse, expectPrefs) builds the scenario in Go: a session/create rule answering the session sess_ask1 with the protocol block, whose side effect is a reverse session/requestRuntimePreferences with params sessionId sess_ask1 and scope runtime-materialization, timeout askReverseTimeoutMs, and an expect_answer of the three-field result nativeSearchEnhancementsEnabled false, memoryEnabled false and askUserQuestionAutoResolutionEnabled false when expectPrefs is true and none otherwise; a session/subscribe rule answering an empty event list; a session/stop rule answering an empty object, so a watchdog stop is answered rather than refused; a session/send rule answering the accepted ack, with side effects in this order: the running state patch, a session/event tool.updated whose payload kind is scheduled with the given tool name and askWireToolCallID, the given reverse, and a session/event turn.completed for askWireTurnID; a session/messages rule answering one assistant text ok. unknown_method answers -32601 MethodNotFound and eof_drain_ms is 50.
    - askWireReverse builds the ordinary ask: method interaction/requestUserInput; params carrying requestId, sessionId, turnId, toolCallId and toolName as above, the prompt Pick a release option, one question askWireQuestion with header Release and the two options Ship it and Hold whose value and label are equal, and schema holding toolName AskUserQuestion; timeout askReverseTimeoutMs; AskAutoResolutionMs askAutoContinueMs; reannounce of 20 at 50 ms; the expect_answer of an accept whose content.answers maps askWireQuestion to askWirePicked.
    - orcaPickResponse builds the reply the installed Orca build sends for a picked choice, as read from the Orca source: an accept whose content maps each property name to a string value. Its comment cites ../orca src/main/acp/requests/acp-form-elicitation.ts lines 68 to 92 and 203 to 259: the value is the choice's const and the reply is an accept with a content map. Read those lines before writing it; do not take the shape from this text alone.
    - hostReplyTo(t, tr, id) returns the result object of the first DirIn line whose JSON carries the given id as its id member, decoded into a map, and fails when there is none.
    - transcriptNoteCount(tr, marker) counts DirNote lines containing the marker; transcriptFrameCount(tr, dir, needle) counts lines of the given direction containing the needle. Count directions with if statements, never with a switch on a direction value.
    - newAskFront(t, sc, stallBase, stallTool) composes the full loop the way the binary does: acpfront.New with WithVersion 0.0.0-dev and, when stallBase is positive, WithTurnStallTimeout over the two budgets; inside the ComposeFront constructor callback keep the front in a variable captured by the closure; after ComposeFront returns, and before the first frame, build the Responder with interact.WithPermissionForwarder over interact.NewPermissionBridge of the front's PermissionForward and interact.WithUserInputAsker over acpport.NewUserInputAsker of h.AgentConn().CreateElicitation, and assign it to the conn's OnRequest, exactly as cmd/zcode-acp/main.go does in run, the function that calls wireResponder with the asker built over the agent-side connection. It returns a small struct that embeds the harness and holds the front.
    - lateAnswerPrompt(ctx, t, h, delay) installs an ElicitationScript with orcaPickResponse of q1 equal to askWirePicked and the given Delay, initializes, opens a session, runs the prompt on a goroutine that reports the SDK response and error on a channel, and waits for that result under the exchange context. After the result arrives it waits the full delay again before the transcript is read, because at HEAD the prompt returns early while the scripted answer is still pending; so the late answer is always sent, and at HEAD the transcript shows it arriving after the auto-continued note. It returns the result, the captured elicitation asks and the transcript with its error.
    - TestRuntimePreferencesAnswerDisablesAskAutoContinue uses askWireScenario over the tool name AskUserQuestion, askWireReverse and expectPrefs true, with production stall budgets, and a zero Delay. It requires: the transcript error to be nil, failing with the backend exchange is not clean and the error; and hostReplyTo over askPrefsReverseID to hold askUserQuestionAutoResolutionEnabled equal to the boolean false.
    - TestLateAnswerToQuestionReachesBackend uses the same scenario with expectPrefs false, so that at HEAD the only failure is the loss itself, and the Delay askLateAnswerHold. It requires, in this order: no DirNote line with the marker fake.NoteAskAutoContinued, failing with the backend auto-continued the question before the answer arrived and the count; no DirNote line that carries the text unanswered and askReverseID; a nil transcript error; a nil prompt error with stopReason end_turn; hostReplyTo over askReverseID deep-equal to a map with action accept and a content map whose answers map askWireQuestion to askWirePicked; exactly one captured elicitation ask whose Form is non-nil, whose Form.Session.SessionId is askWireSessionID and whose Form.Message is the prompt.

    Step 4, RED. Run go test -race -count=1 -run '^(TestRuntimePreferencesAnswerDisablesAskAutoContinue|TestLateAnswerToQuestionReachesBackend|TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset|TestAskAutoContinueModelStaysOffWhenHostDisablesIt|TestAskAutoResolutionMsValidation)$' -v ./internal/acpfront ./internal/zcode/fake. Expected on unmodified production sources: TestRuntimePreferencesAnswerDisablesAskAutoContinue fails with the backend exchange is not clean and a reverse answer mismatch naming three wanted fields and two received; TestLateAnswerToQuestionReachesBackend fails with the backend auto-continued the question before the answer arrived and 1; the three fake-package tests pass, because they script the host's reply themselves and are the contrast. Persist the real command, exit code and unmodified output as .planning/tdd/261128-sux-task1-red.txt, and write .planning/tdd/261128-sux-task1-red.json with the keys command, exitCode, output, targetTest (TestLateAnswerToQuestionReachesBackend), targetFile (internal/acpfront/lateanswer_test.go), expected, actual and semanticAssessment, naming TestRuntimePreferencesAnswerDisablesAskAutoContinue as the second failing target and each of the three passing fake-package tests with the reason it passes. Validate the record with gsd_run check tdd-red-evidence on that file with --raw and require RED_EVIDENCE_OK. A compile error, zero tests run, or a failure on another assertion is not valid red: stop and report. Commit the two new test files, the harness, the two fake files, the base record and the two evidence files with the test prefix for this plan. No production file, fixture, golden or document changes in this commit.

    Step 5, GREEN, the two production sites.
    - In internal/interact/responder.go, answerRuntimePreferences adds the member askUserQuestionAutoResolutionEnabled with the value false. Its doc comment gives the reason in three sentences: the backend gives an ordinary question five minutes and then continues with an empty answer; that window is on by default and this reply is where the host switches it off; the client card has no countdown and no pause control, so through the bridge the window can only discard an answer.
    - In internal/zcode/conn.go, the conn's answerRuntimePreferences adds the same member, and its doc comment says the answer is byte-identical to the Responder's.
    - In internal/interact/responder_test.go set migratedRuntimePrefsJSON to the three fields in sorted order, askUserQuestionAutoResolutionEnabled first, and correct the comment beside it.
    - In internal/zcode/conn_test.go add the member to the expected map of the runtime-preferences reply assertion.
    - In internal/acpfront/codingplan_cycle_test.go add the member to the inline expect_answer of the runtime-preferences reverse.
    - In every scenario file under internal/zcode/fake/testdata/scenarios and in internal/acpfront/testdata/steer/cancel-turn-failed.json, the result object of each expect_answer on a session/requestRuntimePreferences reverse gains the member askUserQuestionAutoResolutionEnabled with the value false. There are 36 such objects in 35 files; eight files print the object over several lines and keep their own formatting. The selection is structural: a file that names nativeSearchEnhancementsEnabled and does not yet name the new member still owes one.
    - In every golden transcript under internal/zcode/fake/testdata/golden, the reply object on each line that answers a session/requestRuntimePreferences request gains the member first, because the codec writes map keys sorted: the result becomes an object with askUserQuestionAutoResolutionEnabled false, memoryEnabled false and nativeSearchEnhancementsEnabled false. There are 35 lines in 34 files. Replace the object in place; do not re-record with the update flag.
    - In docs/protocol/app-server-dialect.md, in the row of session/requestRuntimePreferences in the reverse-request table: keep the statement that the minimal two-field result is accepted, and add that the wrapper answers with three fields, naming them, and why: the backend gives an ordinary question that reaches the head of its queue a window of 300 000 ms after a hidden grace of 60 000 ms and then commits an empty answer; the setting is on by default and the session-start handshake applies the host's value; a client card with neither a countdown nor a pause control can only lose the answer; ordinary permission requests and ExitPlanMode plan approval are not timed. Add four source citations in the document's own V-SRC form, each with a non-empty argument and no closing bracket inside: the registry constants and the deadline in interaction-registry.ts lines 30 to 31 and 335 to 343, the schema default in index.ts lines 2142 to 2156, the handshake in server-operations.ts line 3403, and the design document docs/ask-user-question-auto-resolution.md lines 7 and 61. State as fact only what the claims table labels verified. Put no journal finding and no absolute path under a user home in the document.
    - In README.md, in the section headed 6. Ask-the-user dialogs, add one sentence after the sentence that ends with resolves the ask as declined: the dialog waits for you, because the bridge switches off ZCode's five-minute auto-continue for questions, so an answer given later still reaches the agent; nothing continues on your behalf, and the client's Stop still cancels the turn. Do not renumber or retitle anything.

    Step 6, GREEN gates. Run the focused commands, the four affected package suites under the race detector without the golden update flag, the documentation gate, build, vet and strict lint. Persist the output of the focused composed and fake-package commands as .planning/tdd/261128-sux-task1-green.txt. Review git status and the names in git diff against the recorded starting commit. Commit the production change with its locks, fixtures, goldens, the two documents and the green evidence with the feat prefix for this plan; do not stage this item's planning directory.

    Strict-lint traps found while drafting; follow them exactly: lines are limited to 120 characters; break long messages across two source lines as adjacent string literals and keep the wording; the context parameter precedes the testing parameter in every helper; do not switch on a fake direction value; exported identifiers in the fake package carry doc comments that begin with the name; json struct tags are snake_case; hoist a string literal that appears three times into a constant; split any test or helper that grows past the complexity limits into named helpers.
  </action>
  <verify>
    <automated>gsd_run check tdd-red-evidence .planning/tdd/261128-sux-task1-red.json --raw</automated>
    <fails_when>The classifier does not return RED_EVIDENCE_OK, the target test did not execute, or the recorded failures are not the two planned assertions.</fails_when>
    <automated>test "$(for f in $(grep -l 'nativeSearchEnhancementsEnabled' internal/zcode/fake/testdata/scenarios/*.json internal/acpfront/testdata/steer/*.json); do grep -q 'askUserQuestionAutoResolutionEnabled' "$f" || echo "$f"; done | grep -c .)" -eq 0 # [HEAD=35 EXPECT==0 @1565968]</automated>
    <fails_when>Any scenario or steer fixture that names the answer field still lacks the new member: the count of such files is not zero.</fails_when>
    <automated>test "$(for f in $(grep -l 'nativeSearchEnhancementsEnabled' internal/zcode/fake/testdata/golden/*.golden); do grep -q 'askUserQuestionAutoResolutionEnabled' "$f" || echo "$f"; done | grep -c .)" -eq 0 # [HEAD=34 EXPECT==0 @1565968]</automated>
    <fails_when>Any golden transcript that records the reply still lacks the new member.</fails_when>
    <automated>SUX_FIXTURES=$(git diff --name-only "$(cat .planning/tdd/261128-sux-base.txt)" -- internal/zcode/fake/testdata/scenarios internal/acpfront/testdata/steer) && test "$(printf '%s\n' "$SUX_FIXTURES" | wc -l)" -eq 35</automated>
    <fails_when>git could not list the diff, or the fixture update touched a number of scenario and steer files other than the 35 that carry the answer. Whether each changed file carries the member is decided by the two structural gates above. Conditional on a live observation: the starting commit is only knowable when execution begins, so no planning-time baseline exists for this gate.</fails_when>
    <automated>SUX_GOLDENS=$(git diff --name-only "$(cat .planning/tdd/261128-sux-base.txt)" -- internal/zcode/fake/testdata/golden) && test "$(printf '%s\n' "$SUX_GOLDENS" | wc -l)" -eq 34</automated>
    <fails_when>git could not list the diff, or the golden update touched a number of golden files other than the 34 that record the reply. Conditional on a live observation.</fails_when>
    <automated>test "$(grep -c 'askUserQuestionAutoResolutionEnabled' internal/interact/responder.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The Responder's runtime-preferences answer does not carry the new member.</fails_when>
    <automated>test "$(grep -c 'askUserQuestionAutoResolutionEnabled' internal/zcode/conn.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The conn's fallback answer does not carry the new member, so the two production sites differ.</fails_when>
    <automated>test "$(grep -c 'AskAutoResolutionMs' internal/zcode/fake/scenario.go)" -ge 1 && test "$(grep -c 'AskAutoResolutionMs' internal/zcode/fake/fake.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The fake does not model the backend's auto-continue.</fails_when>
    <automated>test "$(grep -F '| `session/requestRuntimePreferences` |' docs/protocol/app-server-dialect.md | grep -v '^#' | grep -c 'askUserQuestionAutoResolutionEnabled')" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The dialect document's row for the request does not state the three-field answer.</fails_when>
    <automated>test "$(sed -n '/^### 6\. Ask-the-user dialogs/,/^### 7\./p' README.md | grep -v '^#' | grep -c 'auto-continue')" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The README's ask-the-user section does not say the dialog waits for the answer.</fails_when>
    <automated>go test -race -count=1 -run '^(TestRuntimePreferencesAnswerDisablesAskAutoContinue|TestLateAnswerToQuestionReachesBackend)$' ./internal/acpfront</automated>
    <fails_when>The composed reproduction of the late answer does not pass.</fails_when>
    <automated>go test -race -count=1 -run '^(TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset|TestAskAutoContinueModelStaysOffWhenHostDisablesIt|TestAskAutoResolutionMsValidation)$' ./internal/zcode/fake</automated>
    <fails_when>The fake's model of the backend auto-continue or its validation does not pass.</fails_when>
    <automated>go test -race -count=1 ./internal/zcode/fake ./internal/zcode ./internal/interact</automated>
    <fails_when>The fake, zcode or interact package fails, hangs or reports a race; in particular a golden edited by hand that does not match.</fails_when>
    <automated>go test -race -count=1 ./internal/acpfront</automated>
    <fails_when>The acpfront package fails, hangs or reports a race, including the steer fixture and the coding-plan cycle that lock the answer.</fails_when>
    <automated>go test -race -count=1 -run '^(TestPermissionBridge|TestStalledTurnSurfacesCodedErrorAndReleasesSlot|TestStallWatchdogTripsOnSilentTurn|TestStallWatchdogActiveToolAllowance|TestOrphanedBackendSendSelfHeals|TestFullCycle|TestConformanceV1Arc|TestResumedSessionStallSeam|TestOrphanRecoveryFrontMapping|TestDedupeJoinRefreshesPendingTTL|TestUserInputAskerPlanApprovalRoundTrip|TestCancelGraceResolvesWithoutSignal|TestSteerAfterCancelOnResumedSession)$' ./internal/acpfront ./internal/turn ./internal/interact ./internal/acpport</automated>
    <fails_when>Any named guarantee lock fails: the permission bridge, the stall watchdog and its tool allowance, the stall error mapping, orphan recovery, the full cycle, conformance, the re-announce dedupe, the plan-approval round-trip of 261127-v5d, the cancel grace or steer after cancel.</fails_when>
    <automated>go run ./cmd/check-docs</automated>
    <fails_when>The documentation gate exits nonzero or reports a provenance, tag, path or structure violation.</fails_when>
    <automated>go build ./...</automated>
    <fails_when>Any package fails to compile.</fails_when>
    <automated>go vet ./...</automated>
    <fails_when>go vet reports a diagnostic.</fails_when>
    <automated>golangci-lint run</automated>
    <fails_when>The strict linter exits nonzero or reports any issue.</fails_when>
    <automated>git ls-files --error-unmatch .planning/tdd/261128-sux-base.txt .planning/tdd/261128-sux-task1-red.txt .planning/tdd/261128-sux-task1-red.json .planning/tdd/261128-sux-task1-green.txt</automated>
    <fails_when>The base record or one of the three evidence files of this task is not committed: the command exits nonzero while any of the four is untracked, and exits 0 once all four are. TDD evidence is committed with its task in this repository.</fails_when>
    <automated>SUX_PLANNING=$(git ls-files -- '.planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/') && test "$(printf '%s' "$SUX_PLANNING" | grep -c .)" -eq 0 # [HEAD=0 EXPECT==0 @1565968 GUARD MUTATION: committing this item's PLAN.md or SUMMARY.md, which the coordinator commits at batch completion]</automated>
    <fails_when>This item's planning artifacts were committed by the executor, or git could not list the index.</fails_when>
  </verify>
  <done>On the fake wire a question answered after the backend's modeled auto-continue deadline reaches the backend with the picked option, and the bridge's reply to the runtime-preferences ask carries askUserQuestionAutoResolutionEnabled false on both production sites; the fake models the backend's auto-continue and its contrast; the 35 fixtures and 34 goldens that lock the answer are updated and their packages pass without the golden update flag; the dialect document and the README state the behavior; RED and GREEN evidence are saved, machine-validated and committed with their commits; this item's planning directory stays untracked.</done>
  <acceptance_criteria>
    - The RED target is TestLateAnswerToQuestionReachesBackend, failing on one auto-continued note; TestRuntimePreferencesAnswerDisablesAskAutoContinue fails on the three-wanted two-received mismatch.
    - `grep -c 'AskAutoResolutionMs' internal/zcode/fake/scenario.go` -ge 1 [HEAD=0 EXPECT>=1 @1565968]; the same for internal/zcode/fake/fake.go.
    - `grep -c 'askUserQuestionAutoResolutionEnabled' internal/interact/responder.go` -ge 1 [HEAD=0 EXPECT>=1 @1565968]; the same for internal/zcode/conn.go, internal/interact/responder_test.go, internal/zcode/conn_test.go and internal/acpfront/codingplan_cycle_test.go.
    - Scenario and steer fixtures that name the answer field without the new member: 35 at HEAD, 0 after [HEAD=35 EXPECT==0 @1565968]; golden transcripts likewise 34 at HEAD, 0 after [HEAD=34 EXPECT==0 @1565968].
    - The three fake-package tests pass before and after the production change, are labelled in their comments as the contrast, and are recorded as such in the SUMMARY.
    - The delayed answer is 900 ms and the modeled deadline 300 ms; no test waits minutes.
    - RED evidence carries the real command, nonzero exit, unmodified output and a semantic assessment, and validates as RED_EVIDENCE_OK.
    - Only the declared files plus this item's own TDD evidence are committed; this item's planning directory is not.
  </acceptance_criteria>
  <artifacts>
    - New internal/zcode/fake/askautocontinue_test.go, internal/acpfront/lateanswer_test.go.
    - Changed internal/zcode/fake/scenario.go, internal/zcode/fake/fake.go, internal/acpfront/harness_test.go, internal/interact/responder.go, internal/zcode/conn.go and the five lock sites.
    - Updated 34 scenario files, the steer fixture, 34 golden transcripts, docs/protocol/app-server-dialect.md and README.md.
    - .planning/tdd/261128-sux-base.txt, .planning/tdd/261128-sux-task1-red.txt, .planning/tdd/261128-sux-task1-red.json and .planning/tdd/261128-sux-task1-green.txt, committed with this task.
  </artifacts>
</task>

<task type="auto" tdd="true">
  <name>Task 2: A turn that waits on a person is neither stalled nor finished</name>
  <files>internal/turn/machine.go, internal/turn/humanwait_test.go, internal/interact/responder.go, internal/interact/userinputwait_test.go, internal/acpfront/front.go, cmd/zcode-acp/main.go, internal/acpfront/lateanswer_test.go</files>
  <behavior>
    - A running turn with a pending human ask outlives a no-progress budget it would otherwise exceed: it is stopped only after the last ask ends and a fresh budget has elapsed, with exactly one session/stop. TestStallWatchdogHoldsWhileHumanAskPending; red at the head of this task.
    - A running turn with a pending human ask is not resolved by a quiet-window settle; when the last ask ends the next settle resolves it as completed. TestQuietWindowHoldsWhileHumanAskPending; red at the head of this task.
    - Ending one ask keeps the hold while another is pending, and an end note for an ask that was never noted changes nothing. TestHumanWaitIsKeyedByAsk; red at the head of this task.
    - A turn that starts after a finished turn is not held by an ask noted earlier: the set is cleared when a turn ends. TestHumanWaitIsClearedWhenATurnEnds; red at the head of this task.
    - The Responder calls the observer with (session, requestId, true) before the primary's asker runs and with (session, requestId, false) after it returns; a joined re-announce adds nothing; the two decline arms of the user-input row span the same pair. TestUserInputWaitObserverSpansThePrimaryAsk; red at the head of this task, when the observer records nothing.
    - On the fake wire, a question answered 900 ms after the ask on a front whose stall budgets are 150 ms and 300 ms still completes the turn with end_turn, with no session/stop on the back leg. TestTurnWaitsForHumanAnswerBeyondStallBudget; red at the head of this task with the coded stall error.
    - A note that names a session the front holds no machine for is dropped without effect.
    - The watchdog still stops a silent turn with no pending ask, with exactly one session/stop and the tool allowance intact.
  </behavior>
  <action>
    Commit rule as in Task 1: evidence under .planning/tdd/ is committed with the task; this item's PLAN.md and SUMMARY.md are never committed by the executor. This task makes two commits, a test commit with the RED and a feat commit with the GREEN.

    Step 1, RED, in two parts so the tests compile against behavior that does not exist yet, the inert-scaffold precedent of 261127-v5d and 261125-r6o.
    - Inert scaffolding in production files, with no behavior: in internal/turn/machine.go declare the exported method NoteHumanWait on Machine with the parameters requestID of type string and waiting of type bool and an empty body, both parameter names replaced by the blank identifier; in internal/interact/responder.go declare the exported type UserInputWaitObserver as a function of sessionID string, requestID string and waiting bool, the unexported field onUserInputWait of that type on Responder, and the exported option WithUserInputWaitObserver that stores its argument in that field. Serve does not call it yet. Each declaration carries its final doc comment.
    - Create internal/turn/humanwait_test.go in package turn_test. Reuse startTurnExchange, startTurnExchangeKnobs, stallScenario, assertResolution, finishWithTranscript, inLineCount, the stall knobs and the resolution spy; do not redefine them. File-level constants: humanWaitBudget of 120 milliseconds, humanWaitSlack of 30 milliseconds, humanWaitWindow of 5 seconds, humanWaitWideQuietMs of 1500.
    - newHumanWaitExchange(t, quietMs, budget) builds the exchange over stallScenario with the given quiet window and the stall knobs and sets both stall budgets to the given budget; it starts no turn. startHumanWaitTurn(ex) runs machine.Run on a goroutine under a context bounded by humanWaitWindow and returns the channel on which the run reports its reason, its error and the instant Run returned. Every test records its notes on the exchange between these two calls, because a note recorded while no turn runs is kept for the next turn.
    - releaseAsk(ex, askID, after) starts a goroutine that waits the given duration, records the instant, calls NoteHumanWait on the machine with waiting false for that ask, and returns the recorded instant on a channel. Call it right after startHumanWaitTurn.
    - TestStallWatchdogHoldsWhileHumanAskPending: build the exchange with the wide quiet window and humanWaitBudget; note ask-1 as waiting; start the turn; release ask-1 after three budgets; and require: a nil run error; the reason StopError; the resolution StopError with SignalStall through assertResolution; the resolution instant at least one budget minus the slack after the release instant, failing with the turn stalled at, the two instants and want at least one budget after the release; exactly one session/stop frame on the transcript.
    - TestQuietWindowHoldsWhileHumanAskPending: build the exchange with a quiet window of 40 and a stall budget of 5 seconds, so that only the quiet fallback can resolve the turn; note ask-1 as waiting; start the turn; release it after 300 milliseconds; and require: a nil error; the reason StopCompleted; the resolution StopCompleted with SignalQuietWindow; the resolution instant not before the release instant, failing with the quiet window finished the turn at and the release instant; zero session/stop frames.
    - TestHumanWaitIsKeyedByAsk: build the exchange with the wide quiet window and humanWaitBudget; note ask-1 and ask-2 as waiting and end an ask that was never noted; start the turn; release ask-1 after one budget and ask-2 after three; require the stall resolution at least one budget minus the slack after the later release, failing with ending one ask released the hold while another was still pending and the two instants.
    - TestHumanWaitIsClearedWhenATurnEnds: build the exchange with the wide quiet window and humanWaitBudget; note ask-3 as waiting; run a first turn on a goroutine under a context bounded by 300 milliseconds and require it to end with an error that wraps context.DeadlineExceeded and to record no resolution, failing with the held turn ended by and the outcome; then run a second turn on a goroutine under a context bounded by humanWaitWindow and require StopError with SignalStall within three budgets of its start, failing with a turn that starts after a finished turn began held by an earlier ask and the elapsed time.
    - Create internal/interact/userinputwait_test.go in package interact_test with TestUserInputWaitObserverSpansThePrimaryAsk. The observer appends each call to a mutex-guarded slice and signals a channel on the first call with waiting true. The asker blocks until the test closes a release channel and then returns an accept with one answer. Build the Responder with WithUserInputAsker over that asker and WithUserInputWaitObserver over the observer. Call Serve for a requestUserInput envelope with requestId req-1 and sessionId sess-1 on a goroutine under a cancellable context and wait for the signal; require exactly one recorded call, sess-1, req-1, waiting true. Call Serve for a second envelope with the same requestId and a new wire id under a context that is then cancelled, and require the recorded calls to be unchanged: a joined re-announce reports nothing. Close the release; require the recorded calls to be the pair, true then false with the same session and request, and the primary's result to be the accept. Finish with a table over the two decline arms, the Responder without an asker and an undecodable params body, each spanning exactly one true and one false.
    - In internal/acpfront/lateanswer_test.go add the constants holdStallBudget of 150 milliseconds and holdStallToolBudget of 300 milliseconds and TestTurnWaitsForHumanAnswerBeyondStallBudget: the ask scenario without the preferences expectation, a front built with the two hold budgets, and the same late-answer flow as TestLateAnswerToQuestionReachesBackend. Require, in this order: a nil prompt error with end_turn, failing with the turn was stopped while the person had not answered and the error; zero host-to-backend frames that carry session/stop, failing with the watchdog stopped the turn while the person had not answered and the count; a nil transcript error; the reply to the ask's reverse carrying the picked option under the question text.
    - Run go test -race -count=1 -run '^(TestStallWatchdogHoldsWhileHumanAskPending|TestQuietWindowHoldsWhileHumanAskPending|TestHumanWaitIsKeyedByAsk|TestHumanWaitIsClearedWhenATurnEnds|TestUserInputWaitObserverSpansThePrimaryAsk|TestTurnWaitsForHumanAnswerBeyondStallBudget)$' -v ./internal/turn ./internal/interact ./internal/acpfront. Expected on the inert scaffolding: all six fail on their planned assertions; the four turn-tier tests because the inert method changes nothing, so the turn stalls or finishes while the ask is pending; the responder test with zero recorded calls; the composed test with the coded stall error naming turn stalled. Persist the command, exit code and unmodified output as .planning/tdd/261128-sux-task2-red.txt and write .planning/tdd/261128-sux-task2-red.json with the same keys as Task 1, targetTest TestTurnWaitsForHumanAnswerBeyondStallBudget, targetFile internal/acpfront/lateanswer_test.go, naming the other five targets in the assessment. Validate with gsd_run check tdd-red-evidence and --raw and require RED_EVIDENCE_OK. A compile error, zero tests run or a failure on another assertion is not valid red. Commit the scaffolding, the two new test files, the changed test file and the two evidence files with the test prefix.

    Step 2, GREEN.
    - In internal/turn/machine.go add to Machine the unexported field humanAsks, a set of request ids guarded by the machine mutex. NoteHumanWait, with waiting true, adds the id and with waiting false deletes it; when a deletion empties the set it also sets lastProgress to the current instant, resets quietVetoes to zero and pokes the stall loop, so the backend gets a fresh budget after the person has answered. A note recorded while no turn runs is kept for the next turn, which is what the turn-tier tests rely on.
    - In stallRemainingLocked return the full budget while the set is non-empty. In the Quiet branch of onWatcherObservation return without resolving and without spending a veto while the set is non-empty, placed after the cancelling arm, so a cancelling turn keeps its contract. In finishTurn clear the set, so a turn that starts later is never held by an ask noted earlier. The doc comment of NoteHumanWait states all three effects and the reason: a turn blocked on a person is neither a silent provider nor a finished turn.
    - In internal/interact/responder.go, in Serve, after the dedupe claim has made this envelope the primary and before dispatch: when the method is the user-input method and the observer is set, call it with the request's session id and requestId and waiting true, and defer the same call with waiting false, so the second call runs when dispatch returns, whether the asker answered, declined or failed. A joined re-announce never reaches this point.
    - In internal/acpfront/front.go add the exported method NoteHumanWait on Front with the parameters sessionID, requestID and waiting. It looks the session up in the registry and, when the registry returns a session with a machine, calls the machine's NoteHumanWait with the request id and the flag; a session the front holds no machine for is dropped without effect. Its doc comment says it is the observer wireResponder installs.
    - In cmd/zcode-acp/main.go add interact.WithUserInputWaitObserver(front.NoteHumanWait) to the options of the one NewResponder call inside wireResponder. The text-mode arm passes a nil asker and declines at once; the pair of calls it then produces is harmless.
    - In internal/acpfront/lateanswer_test.go, newAskFront adds the same option to the Responder it builds, so the composed loop is composed the way the binary composes it; and TestTurnWaitsForHumanAnswerBeyondStallBudget first calls NoteHumanWait on the front with a session id the front holds no machine for and waiting true, to lock that the call is dropped without effect.
    - Run the focused commands of Step 1, the turn, interact and acpfront package suites under the race detector, build, vet and strict lint. Persist the focused output as .planning/tdd/261128-sux-task2-green.txt. Commit the production change, the test composition and the green evidence with the feat prefix.

    Lint traps as in Task 1. Two more that apply here: the lock order in NoteHumanWait is the machine mutex only, never taken while another lock is held; and keep the defer inside the branch that made the envelope a primary, so a joined re-announce cannot schedule a second call.
  </action>
  <verify>
    <automated>gsd_run check tdd-red-evidence .planning/tdd/261128-sux-task2-red.json --raw</automated>
    <fails_when>The classifier does not return RED_EVIDENCE_OK, the target test did not execute, or the recorded failures are not the planned assertions.</fails_when>
    <automated>test "$(grep -c 'NoteHumanWait' internal/turn/machine.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The turn machine has no human-wait note.</fails_when>
    <automated>test "$(grep -c 'NoteHumanWait' internal/acpfront/front.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The front does not forward the note to the session's machine.</fails_when>
    <automated>test "$(grep -c 'WithUserInputWaitObserver' internal/interact/responder.go)" -ge 1 && test "$(grep -c 'WithUserInputWaitObserver' cmd/zcode-acp/main.go)" -ge 1 && test "$(grep -c 'WithUserInputWaitObserver' internal/acpfront/lateanswer_test.go)" -ge 1 # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The observer option is missing from the Responder, from the production wiring, or from the composed tests, which must compose the Responder the way the binary does.</fails_when>
    <automated>go test -race -count=1 -run '^(TestStallWatchdogHoldsWhileHumanAskPending|TestQuietWindowHoldsWhileHumanAskPending|TestHumanWaitIsKeyedByAsk|TestHumanWaitIsClearedWhenATurnEnds|TestUserInputWaitObserverSpansThePrimaryAsk|TestTurnWaitsForHumanAnswerBeyondStallBudget)$' ./internal/turn ./internal/interact ./internal/acpfront</automated>
    <fails_when>Any human-wait lock fails: the stall hold, the quiet-window hold, the keying by ask, the clearing at turn end, the observer pair, or the composed late answer beyond the stall budget.</fails_when>
    <automated>go test -race -count=1 ./internal/turn ./internal/interact</automated>
    <fails_when>The turn or interact package fails, hangs or reports a race.</fails_when>
    <automated>go test -race -count=1 -run '^(TestStallWatchdogTripsOnSilentTurn|TestStallWatchdogProgressResetsOnDelta|TestStallWatchdogActiveToolAllowance|TestStallWatchdogToolCompletionRestoresBaseBudget|TestStallWatchdogDoesNotFireWhileCancelling|TestStalledTurnSurfacesCodedErrorAndReleasesSlot|TestResumedSessionStallSeam|TestOrphanedBackendSendSelfHeals|TestCancelGraceResolvesWithoutSignal|TestCancelGraceDoesNotResolveIdleTurn|TestCancelGraceNeverDoubleResolves|TestSteerAfterCancelStartsNewTurn|TestSteerAfterCancelOnResumedSession|TestLateAnswerToQuestionReachesBackend|TestRuntimePreferencesAnswerDisablesAskAutoContinue|TestPermissionBridge)$' ./internal/turn ./internal/acpfront</automated>
    <fails_when>Any guarantee lock fails: the watchdog still stops a silent turn with exactly one stop, progress still resets the clock, the tool allowance still applies, a cancelling turn is still outside the watchdog, the cancel grace and steer after cancel still hold, and the Task 1 reproduction still passes with the observer composed.</fails_when>
    <automated>go build ./...</automated>
    <fails_when>Any package fails to compile, including the binary with the new option.</fails_when>
    <automated>go vet ./...</automated>
    <fails_when>go vet reports a diagnostic.</fails_when>
    <automated>golangci-lint run</automated>
    <fails_when>The strict linter exits nonzero or reports any issue.</fails_when>
    <automated>git ls-files --error-unmatch internal/turn/humanwait_test.go internal/interact/userinputwait_test.go .planning/tdd/261128-sux-task2-red.txt .planning/tdd/261128-sux-task2-red.json .planning/tdd/261128-sux-task2-green.txt</automated>
    <fails_when>A new test file or one of the three evidence files of this task is not committed.</fails_when>
    <automated>SUX_PLANNING=$(git ls-files -- '.planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/') && test "$(printf '%s' "$SUX_PLANNING" | grep -c .)" -eq 0 # [HEAD=0 EXPECT==0 @1565968 GUARD MUTATION: committing this item's PLAN.md or SUMMARY.md, which the coordinator commits at batch completion]</automated>
    <fails_when>This item's planning artifacts were committed by the executor, or git could not list the index.</fails_when>
  </verify>
  <done>A running turn is held by neither the no-progress watchdog nor the quiet-window fallback while one of its session's user-input asks waits for the person; when the last ask ends the turn gets a fresh budget; the set is cleared when a turn ends; the Responder reports each primary ask's wait and the binary wires the report to the front; on the fake wire a question answered after the stall budget still completes its turn with no stop on the back leg; the watchdog, the tool allowance, the cancel grace and the Task 1 locks stay green; RED and GREEN evidence are committed with their commits.</done>
  <acceptance_criteria>
    - The RED target is TestTurnWaitsForHumanAnswerBeyondStallBudget, failing on the coded stall error; the four turn-tier tests fail on the stalled or finished turn; the responder test fails on zero recorded calls.
    - The hold budgets in the composed test are 150 ms and 300 ms and the held answer 900 ms; at the turn tier the budget is 120 ms and the holds one and three budgets; no test waits minutes.
    - `grep -c 'NoteHumanWait' internal/turn/machine.go` -ge 1 [HEAD=0 EXPECT>=1 @1565968]; the same for internal/acpfront/front.go, and WithUserInputWaitObserver in internal/interact/responder.go, cmd/zcode-acp/main.go and internal/acpfront/lateanswer_test.go.
    - No change to the cancel path's contract: the cancelling-turn locks of the watchdog and the cancel-grace locks pass unchanged.
    - Only the declared files plus this item's own TDD evidence are committed; this item's planning directory is not.
  </acceptance_criteria>
  <artifacts>
    - New internal/turn/humanwait_test.go and internal/interact/userinputwait_test.go.
    - Changed internal/turn/machine.go, internal/interact/responder.go, internal/acpfront/front.go, cmd/zcode-acp/main.go and internal/acpfront/lateanswer_test.go.
    - .planning/tdd/261128-sux-task2-red.txt, .planning/tdd/261128-sux-task2-red.json and .planning/tdd/261128-sux-task2-green.txt, committed with this task.
  </artifacts>
</task>

<task type="auto">
  <name>Task 3: Lock plan approval with the reply shapes Orca really sends, and run the final gates</name>
  <files>internal/acpfront/planapproval_wire_test.go, internal/acpfront/lateanswer_test.go</files>
  <behavior>
    - A plan-approval ask answered by a picked Approve reaches the backend as an accept whose content.answers maps the question text Review this implementation plan. to approve, and the turn completes with end_turn. The arm approve_pressed_promptly.
    - The same ask answered after the stall budget still arrives and the turn completes with end_turn. The arm approve_pressed_after_the_stall_budget.
    - A plan-approval card dismissed reaches the backend as action cancel, and the turn completes. The arm card_cancelled.
    - The form the client receives offers exactly one choice, const approve and title Approve, with no Other choice and no text companion, and is scoped to the backend session.
    - The plan-approval reverse carries no auto-continue model, and the fake refuses one: plan approval is not timed by the backend.
    - This task adds no production code. Its three arms are green when the task starts, because Tasks 1 and 2 have landed; they are a lock, not a RED.
  </behavior>
  <action>
    Create internal/acpfront/planapproval_wire_test.go in package acpfront_test. It reuses from lateanswer_test.go the scenario builder, newAskFront, hostReplyTo, transcriptFrameCount, the identifiers of the ask scenario and the two hold budgets; do not redefine them. File-level constants: planRequestID perm-plan-1, planQuestion Review this implementation plan., planApproveValue approve, planApproveLabel Approve, planToolName ExitPlanMode.

    planApprovalReverse builds the ask the backend's broker sends for ExitPlanMode, as read in the ZCode source at ../zcode-src, apps/zcode-cli/packages/bootstrap/src/zcode-protocol/interaction-broker.ts lines 417 to 487: method interaction/requestUserInput; params carrying requestId planRequestID, sessionId askWireSessionID, turnId askWireTurnID, toolCallId askWireToolCallID, toolName planToolName, the prompt Exit plan mode?, one question planQuestion with header Plan and the single option whose value is planApproveValue and whose label is planApproveLabel, and schema holding interaction plan_approval and toolName planToolName; timeout askReverseTimeoutMs; reannounce of 20 at 50 ms; no AskAutoResolutionMs, because the backend does not time plan approval. Read those lines before writing it.

    The two client replies are the shapes read from the Orca source at ../orca, src/main/acp/requests/acp-form-elicitation.ts lines 203 to 259: a picked choice is an accept whose content maps the property q1 to the choice's const, here approve; a dismissed card is the response with only the cancel arm set. Read those lines before writing them.

    TestPlanApprovalReachesBackendWithOrcaReplyShapes has three subtests, each on a front of its own built with the two hold budgets so that a stall would be visible:
    - approve_pressed_promptly: the reverse with the expect_answer of an accept whose content.answers maps planQuestion to approve; a zero Delay and the picked-choice reply; require a nil transcript error, a nil prompt error with end_turn, and hostReplyTo over askReverseID deep-equal to that expected object.
    - approve_pressed_after_the_stall_budget: the same reverse and reply with the Delay askLateAnswerHold; the same three requirements, plus zero host-to-backend frames that carry session/stop.
    - card_cancelled: the reverse with the expect_answer of an object whose action is cancel; the cancel reply with a zero Delay; require a nil transcript error, a nil prompt error with end_turn, and hostReplyTo equal to that expected object.

    Each subtest also reads the one captured elicitation ask: its Form is non-nil; Form.Session.SessionId is askWireSessionID; Form.Message is the prompt; Form.RequestedSchema.Properties has exactly one key, q1; the String arm of q1 is non-nil and its OneOf has exactly one choice whose Const is planApproveValue and whose Title is planApproveLabel. And on the ACP tee the first frame the bridge wrote that carries the method elicitation/create comes before the first frame it wrote that carries a stopReason.

    Open the test file with a comment that states what these arms are: a lock of the bridge against the reply shapes read from the Orca source and carried by the installed 1.4.280 build, green by design when the task starts because Tasks 1 and 2 landed, and not a record of anything the live client did. There is no RED evidence for this task and none is fabricated.

    Then run the documentation gate, build, vet, strict lint and the five affected package suites under the race detector. Review git status and the names in git diff against the starting commit recorded in .planning/tdd/261128-sux-base.txt. Two groups of paths may differ from that commit: the files named in this plan's files_modified, and this item's own TDD evidence under .planning/tdd/261128-sux-, committed with the task that produced it. Anything else is a scope breach: revert it rather than widening the exemption. In particular internal/hostsvc, internal/acpfront/auth.go and internal/interact/familysel.go must not appear. If this item's PLAN.md or SUMMARY.md appears in that diff, stop and report it. Commit the new test file with the test prefix; do not stage this item's planning directory.

    Create the SUMMARY with: the RED and GREEN evidence of Tasks 1 and 2; the three confirm-green arms of Task 3 with what each does and does not prove; the changed files; the gate results; the claims table with its labels; the verdict of the four candidates; and three observations recorded as open, none fixed here. First, after a cancel with a form still open the card stays until it is answered, and that answer reaches a request the backend no longer holds. Second, a permission card left open is still denied by the Responder's 300 s permission deadline, by design. Third, the continuation of a background subagent that asked the question is not shown on the chat's turn, by design, so after a late answer the person sees nothing until the subagent reports back.
  </action>
  <verify>
    <automated>go test -race -count=1 -run '^TestPlanApprovalReachesBackendWithOrcaReplyShapes$' ./internal/acpfront</automated>
    <fails_when>Any arm of the plan-approval lock fails: the prompt approve, the late approve, the dismissed card, or the form shape.</fails_when>
    <automated>ls internal/acpfront/planapproval_wire_test.go 2>/dev/null | grep -c . # [HEAD=0 EXPECT>=1 @1565968]</automated>
    <fails_when>The plan-approval lock file is missing or empty.</fails_when>
    <automated>go test -race -count=1 ./internal/zcode/fake ./internal/zcode ./internal/interact ./internal/turn ./internal/acpfront ./internal/acpport ./cmd/zcode-acp</automated>
    <fails_when>Any affected package fails, hangs or reports a race, including the binary's own tests with the new option.</fails_when>
    <automated>go run ./cmd/check-docs</automated>
    <fails_when>The documentation gate exits nonzero or reports a provenance, tag, path or structure violation.</fails_when>
    <automated>go build ./...</automated>
    <fails_when>Any package fails to compile.</fails_when>
    <automated>go vet ./...</automated>
    <fails_when>go vet reports a diagnostic.</fails_when>
    <automated>golangci-lint run</automated>
    <fails_when>The strict linter exits nonzero or reports any issue.</fails_when>
    <automated>test -s .planning/tdd/261128-sux-base.txt && SUX_CHANGED=$(git diff --name-only "$(cat .planning/tdd/261128-sux-base.txt)") && test "$(printf '%s\n' "$SUX_CHANGED" | grep -v -E '^(internal/zcode/fake/(scenario\.go|fake\.go|askautocontinue_test\.go)|internal/zcode/fake/testdata/scenarios/[^/]+\.json|internal/zcode/fake/testdata/golden/[^/]+\.golden|internal/acpfront/(harness_test\.go|lateanswer_test\.go|planapproval_wire_test\.go|codingplan_cycle_test\.go|front\.go|testdata/steer/cancel-turn-failed\.json)|internal/interact/(responder\.go|responder_test\.go|userinputwait_test\.go)|internal/zcode/(conn\.go|conn_test\.go)|internal/turn/(machine\.go|humanwait_test\.go)|cmd/zcode-acp/main\.go|docs/protocol/app-server-dialect\.md|README\.md|\.planning/tdd/261128-sux-[^/]+)$' | grep -c .)" -eq 0</automated>
    <fails_when>The base record is missing, or any tracked path outside the two permitted groups differs from the recorded starting commit: not a file this plan declares, and not this item's own TDD evidence under .planning/tdd/261128-sux-. A planning artifact of this item in that diff is a breach and fails this gate. Conditional on a live observation: the starting commit is only knowable when execution begins, so no planning-time baseline exists for this gate.</fails_when>
    <automated>git ls-files --error-unmatch internal/acpfront/lateanswer_test.go internal/acpfront/planapproval_wire_test.go internal/zcode/fake/askautocontinue_test.go internal/turn/humanwait_test.go internal/interact/userinputwait_test.go</automated>
    <fails_when>One of the five new source files is not committed.</fails_when>
    <automated>SUX_STATUS=$(git status --porcelain) && test "$(printf '%s\n' "$SUX_STATUS" | grep '^??' | grep -v '^?? \.planning/' | grep -c .)" -eq 0 # [HEAD=0 EXPECT==0 @1565968 GUARD MUTATION: leaving a new source file untracked]</automated>
    <fails_when>An untracked file exists outside the planning directory: a new file was left uncommitted, or git could not list the tree.</fails_when>
    <automated>SUX_PLANNING=$(git ls-files -- '.planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/') && test "$(printf '%s' "$SUX_PLANNING" | grep -c .)" -eq 0 # [HEAD=0 EXPECT==0 @1565968 GUARD MUTATION: committing this item's PLAN.md or SUMMARY.md, which the coordinator commits at batch completion]</automated>
    <fails_when>This item's planning artifacts were committed by the executor, or git could not list the index.</fails_when>
  </verify>
  <done>Plan approval is locked on the fake wire with the reply shapes read from the Orca source, for a prompt approve, a late approve and a dismissed card; the form offers the single approve choice; the documentation gate, build, vet, strict lint and the affected package suites pass; only the declared files and this item's own TDD evidence differ from the recorded starting commit; the files of the quick task dispatched after this one are untouched; this item's planning directory is still untracked; the SUMMARY records the evidence, the confirm-green arms and the three open observations.</done>
  <acceptance_criteria>
    - TestPlanApprovalReachesBackendWithOrcaReplyShapes passes its three arms, is labelled in its comment as confirm-green by design, and is recorded in the SUMMARY with what it does not prove: it is not a record of the live client.
    - The backend reply read in the prompt-approve arm equals an accept whose content.answers maps Review this implementation plan. to approve; in the dismissed arm it equals an object whose action is cancel.
    - The plan-approval reverse scripts no auto-continue model.
    - Build, vet, strict lint, the documentation gate and the seven package suites exit zero.
    - git diff names only the declared tracked files and this item's own TDD evidence under .planning/tdd/261128-sux-; internal/hostsvc, internal/acpfront/auth.go and internal/interact/familysel.go are absent from it; this item's PLAN.md and SUMMARY.md are not in it.
    - No untracked file remains outside the planning directory.
    - The SUMMARY names the three open observations.
    - The user's live check is not an executor step: nothing in this task restarts Orca, the desktop app-server or the installed bridge binary, and none replaces the installed binary.
  </acceptance_criteria>
  <artifacts>
    - New internal/acpfront/planapproval_wire_test.go.
    - SUMMARY at .planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/261128-sux-SUMMARY.md.
    - No production symbol.
  </artifacts>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| ACP client to bridge | The elicitation reply is client-controlled. A plan approval counts only when the reply's q1 is the choice const or its title; every other string passes through so the backend's approve-only check denies it. |
| bridge to backend | The runtime-preferences reply is a host statement about the bridge's own client. It must stay inside the backend's strict schema, or every session create fails. |
| backend to bridge | Reverse requests name a session. The human-wait note reaches only the turn machine registered for that session. |
| test double to tests | The fake's auto-continue model is test infrastructure; it never runs in the binary. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261128-sux-01 | Tampering | answerRuntimePreferences in internal/interact/responder.go and internal/zcode/conn.go | medium | mitigate | The reply adds exactly one member that every backend version on this machine declares in its strict result schema; the 35 fixtures and 34 goldens lock the bytes; both sites stay byte-identical, locked by responder_test.go and conn_test.go. |
| T-261128-sux-02 | Denial of service | Machine.NoteHumanWait and the two holds in internal/turn/machine.go | low | accept | A question nobody answers now holds its turn until the person answers or cancels. This is the intended trade: the alternative discarded the answer. The cancel path is outside both holds and its locks stay green; a note is keyed by ask and cleared when a turn ends, so a stale form cannot hold a later turn. |
| T-261128-sux-03 | Spoofing | Responder.Serve observer calls | low | mitigate | The observer is called only for a primary interaction/requestUserInput envelope, with the session id and requestId dug from params; a joined re-announce never calls it, locked by TestUserInputWaitObserverSpansThePrimaryAsk. |
| T-261128-sux-04 | Tampering | Front.NoteHumanWait in internal/acpfront/front.go | low | mitigate | The note reaches a machine only through the session registry; a session the front holds no machine for is dropped, locked by the composed test. |
| T-261128-sux-05 | Spoofing | Plan approval answer mapping in internal/acpport/userinput.go | medium | mitigate | Unchanged. The lock of Task 3 drives the mapping with the reply the installed Orca build sends and reads the bytes that reach the backend; an answer that is neither the const nor the title still passes through to the backend's deny. |
| T-261128-sux-SC | Tampering | Dependency installs | low | accept | No dependency or toolchain change in this plan; go.mod and go.sum are untouched, and go mod tidy is not run. |
</threat_model>

<verification>
- `go test -race -count=1 ./internal/zcode/fake ./internal/zcode ./internal/interact ./internal/turn ./internal/acpfront ./internal/acpport ./cmd/zcode-acp` is green without the golden update flag.
- `go run ./cmd/check-docs`, `go build ./...`, `go vet ./...` and `golangci-lint run` exit zero.
- RED evidence of Tasks 1 and 2 validates as RED_EVIDENCE_OK; GREEN evidence is persisted; all evidence files are committed with their tasks.
- `git diff` against the recorded starting commit names only the declared files and this item's own TDD evidence.
- The documentation states as fact only what the claims table labels verified. The evidence tables of this plan, including the journal and log findings, stay out of the committed documents and go to the SUMMARY.
- User's live check, not an executor step: after the batch lands and the user rebuilds and installs the bridge in their own time, answer a question in Orca more than five minutes after it was asked and confirm the agent acts on the choice; press Approve on a plan-approval card and confirm the agent leaves plan mode. If either fails, the SUMMARY's claims table says which claim is inferred and where to look first: C11 for plan approval, C1 and C2 for the question.
</verification>

<success_criteria>
- A question answered after the backend's five-minute auto-continue deadline reaches the backend with the person's answer on the fake wire, and the bridge's runtime-preferences reply switches that auto-continue off at both production sites.
- A foreground turn waiting on a person is stopped by neither the watchdog nor the quiet-window fallback, and gets a fresh budget once the person has answered.
- Plan approval is locked with the reply shapes read from the Orca source: a picked Approve, a late Approve and a dismissed card each reach the backend with the expected bytes.
- The verdict is on record with its evidence: report 1 is the backend's default-on auto-continue, which the bridge never switched off; report 2 is the label defect 261127-v5d fixed, never exercised live since; the turn bounds are the next loss point and are closed here.
- The files of the quick task dispatched after this one are untouched, and this item's planning artifacts are left for the coordinator to commit.
</success_criteria>

<output>
Create `.planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/261128-sux-SUMMARY.md` when done. The SUMMARY is written by the executor and committed by the coordinator at completion, never by the executor.
</output>

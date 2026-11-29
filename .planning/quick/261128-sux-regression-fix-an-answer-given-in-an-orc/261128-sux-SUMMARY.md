---
phase: 261128-sux
plan: 01
subsystem: bridge
tags: [acp, elicitation, turn-machine, fake-wire, tdd]
status: complete
requires: []
provides:
  - askUserQuestionAutoResolutionEnabled false on both runtime-preferences answer sites (internal/interact/responder.go, internal/zcode/conn.go), byte-identical
  - the fake's model of the backend's 300 000 ms ask auto-continue (Reverse.AskAutoResolutionMs, ErrAskAutoContinued, NoteAskAutoContinued)
  - Machine.NoteHumanWait and the human-ask hold in the stall watchdog and the quiet-window fallback
  - the Responder's UserInputWaitObserver seam and its production wiring (front.NoteHumanWait over wireResponder)
  - the plan-approval wire lock TestPlanApprovalReachesBackendWithOrcaReplyShapes
affects: [internal/turn, internal/interact, internal/acpfront, internal/zcode, internal/zcode/fake, cmd/zcode-acp]
tech-stack:
  added: []
  patterns: [inert-scaffold RED, scripted fake scenarios in Go, human-wait hold keyed by ask]
key-files:
  created:
    - internal/zcode/fake/askautocontinue_test.go
    - internal/acpfront/lateanswer_test.go
    - internal/turn/humanwait_test.go
    - internal/interact/userinputwait_test.go
    - internal/acpfront/planapproval_wire_test.go
  modified:
    - internal/zcode/fake/scenario.go
    - internal/zcode/fake/fake.go
    - internal/zcode/fake/binary_test.go (see Deviations 1)
    - internal/acpfront/harness_test.go
    - internal/acpfront/front.go
    - internal/acpfront/codingplan_cycle_test.go
    - internal/acpfront/testdata/steer/cancel-turn-failed.json
    - internal/interact/responder.go
    - internal/interact/responder_test.go
    - internal/zcode/conn.go
    - internal/zcode/conn_test.go
    - internal/turn/machine.go
    - cmd/zcode-acp/main.go
    - docs/protocol/app-server-dialect.md
    - README.md
    - 35 scenario/steer fixtures and 34 golden transcripts
decisions:
  - The one-field answer (askUserQuestionAutoResolutionEnabled false) over a new workspace/updateInteractionPreferences request; both production sites byte-identical.
  - The human-ask hold is keyed by ask on the turn machine, set on primary dispatch only, cleared at turn end, outside the cancel contract.
  - The composed hold scenario arms the scripted ask from the first messages poll at 350/700 ms budgets (see Deviations 2).
metrics:
  duration: Task 1 by the stopped prior instance (duration unknown); resume session about 40 minutes for Tasks 2 and the Task 3 work
  completed: 2026-11-29
actuals:
  tokens: 66000
  tasks: 3
  commits: 5
---

# Phase 261128-sux Plan 01: Lost Form Answers Fix Summary

One field on the bridge's runtime-preferences reply switches off the backend's five-minute ask
auto-continue so a late answer reaches the backend; a turn waiting on a person is held out of the
no-progress watchdog and the quiet-window fallback and gets a fresh budget when the last ask ends;
plan approval is locked on the fake wire with the reply shapes read from the Orca source.

## Task Status

| Task | Status | Commits |
|------|--------|---------|
| 1. Switch off the backend's five-minute ask auto-continue | COMPLETE | `466f231` (test RED), `f082036` (feat GREEN) — by the stopped prior instance |
| 2. A turn that waits on a person is neither stalled nor finished | COMPLETE | `b65750f` (test RED), `a505d59` (feat GREEN) |
| 3. Lock plan approval with the Orca reply shapes | COMPLETE | `7b1e675` (test — confirm-green lock by design, no RED) |

## Evidence

| File | What it records |
|------|-----------------|
| .planning/tdd/261128-sux-base.txt | starting commit 8314f65 |
| .planning/tdd/261128-sux-task1-red.txt / -red.json | RED of TestLateAnswerToQuestionReachesBackend (auto-continued note) and TestRuntimePreferencesAnswerDisablesAskAutoContinue (three-wanted two-received); gate RED_EVIDENCE_OK |
| .planning/tdd/261128-sux-task1-green.txt | GREEN of the two composed tests and the three fake-package tests |
| .planning/tdd/261128-sux-task2-red.txt / -red.json | RED of all six Task 2 targets on the inert scaffolding (stall/quiet fire while the ask is pending; observer records nothing; composed coded stall error "turn stalled: no tool progress ... budget 300ms"); gate RED_EVIDENCE_OK |
| .planning/tdd/261128-sux-task2-green.txt | GREEN of the six focused commands (plus the decline-arms table subtests) |

## Gates (final measurement, after Task 3's commit 7b1e675 and the coordinator's plan amendment)

- go test -race -count=1 (focused Task 2 and Task 3 commands): PASS
- go test -race -count=1 ./internal/zcode/fake ./internal/zcode ./internal/interact ./internal/turn ./internal/acpfront ./internal/acpport ./cmd/zcode-acp: PASS (all seven)
- go build ./... , go vet ./... : PASS
- golangci-lint run: PASS (0 issues)
- go run ./cmd/check-docs: PASS
- SCOPE DIFF GATE vs base 8314f65 (committed state, base..HEAD, binary_test.go exempted as amended): PASS (0 paths outside the declared files)
- Working-tree diff vs base: differs ONLY by the coordinator's own uncommitted PLAN.md amendment — declared in the continuation decision; no executor commit touches the planning directory
- Untracked files outside .planning/: 0
- Five new source files tracked (lateanswer_test.go, planapproval_wire_test.go, askautocontinue_test.go, humanwait_test.go, userinputwait_test.go): PASS
- SUX_PLANNING ls-files probe: measures 1 (261128-sux-PLAN.md) — acknowledged as expected by the coordinator (see Notes for the Coordinator); PLAN.md does NOT appear in the committed diff vs base (0)
- Forbidden paths (internal/hostsvc, internal/acpfront/auth.go, internal/interact/familysel.go): absent from the diff

## What the tests lock

- TestLateAnswerToQuestionReachesBackend: a question answered 900 ms after the ask — three times the
  modeled 300 ms window — reaches the backend with the picked option under the question text; the
  900 ms models the 977 seconds the recorded incident card stayed open.
- TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset / ...StaysOffWhenHostDisablesIt /
  TestAskAutoResolutionMsValidation: the fake's model of the backend auto-continue and the contrast
  (they script the host's reply themselves, so they pass before and after the production change).
- TestStallWatchdogHoldsWhileHumanAskPending, TestQuietWindowHoldsWhileHumanAskPending,
  TestHumanWaitIsKeyedByAsk, TestHumanWaitIsClearedWhenATurnEnds (120 ms budget, 1x/3x holds at the
  turn tier), TestUserInputWaitObserverSpansThePrimaryAsk + the decline-arms table, and
  TestTurnWaitsForHumanAnswerBeyondStallBudget (composed, 350/700 ms budgets — Deviation 2).
- TestPlanApprovalReachesBackendWithOrcaReplyShapes, three arms, each on its own front at the hold
  budgets: approve_pressed_promptly, approve_pressed_after_the_stall_budget (900 ms, zero
  session/stop), card_cancelled. Each arm locks the single-approve form shape (one property q1, one
  oneOf choice, const approve / title Approve, no Other choice, no text companion), the exact reply
  bytes the bridge sends to the reverse, and the elicitation/create frame preceding any stopReason
  frame the bridge wrote. WHAT THEY PROVE: the bridge maps the Orca reply shapes to the backend bytes
  and a late approve survives the turn bounds. WHAT THEY DO NOT PROVE: anything the live client did —
  no live plan-approval ask exists in any record since the 261127-v5d fix; the live check stays the
  user's step (claims C11, C5).

## Deviations from Plan

### 1. [Task 1 — Rule 3 blocking fix, made by the stopped prior instance, committed in f082036] binary_test.go carries the third field — ACCEPTED by the coordinator
- **Found during:** Task 3's scope review (introduced in Task 1's GREEN commit f082036).
- **Issue:** The plan stated "The `runtimePrefsAnswer` constant in internal/zcode/fake/binary_test.go
  is a scripted host's canned reply and does not change." In fact the binary tests' happy-turn
  scenario declares that same constant as the runtime-preferences reverse's expect_answer, so once
  the real bridge replies three fields the two-field expectation fails every binary run.
- **Fix (prior instance):** runtimePrefsAnswer gained `"askUserQuestionAutoResolutionEnabled":false`
  (host reply and expectation together).
- **Disposition:** ACCEPTED as a Rule 3 fix by the coordinator (2026-11-29 batch decision): "the
  first executor's change was functionally required, correctly documented in the commit message, and
  reverting it would break the fake-package suite." The plan's files_modified now names
  internal/zcode/fake/binary_test.go and the "does not change" sentence is replaced by the explicit
  counterparty-expectation note (coordinator-approved amendment in the PLAN working tree); that
  message is the authority for this deviation. With the amendment, the scope gate passes over the
  committed state (see Gates).

### 2. [Task 2 — Rule 1, test mechanism] the composed hold schedule was reworked
- **Found during:** Task 2 RED — the drafted composition (ask reverse as a send-rule side effect,
  budgets 150/300 ms) PASSED at RED.
- **Issue:** A reverse side effect blocks its fake rule's reply (fake.go runSideEffects precedes
  writeReply), so a send-rule reverse lands the send ACK past the whole ask window; the scripted
  terminal then resolves the turn before the watchdog ever arms. The only post-ack fake-side arming
  trigger is the first session/messages poll, whose tick sits at the watcher's production 500 ms
  cadence — so no budget at or under 500 ms can expire before the ask arms. The drafted 150/300 ms
  pair is unreachable by construction.
- **Fix:** askHoldScenario arms the scripted ask (and, after it resolves, the turn.completed
  terminal) from the FIRST messages poll's side effects; budgets are 350 ms base / 700 ms tool (the
  arming at ~ack+500 ms keeps 200 ms of margin before the first expiry). Semantics are unchanged:
  the answer is still held 900 ms after it reaches the client, RED is the coded stall error, GREEN
  is end_turn with zero session/stop frames.
- **Files modified:** internal/acpfront/lateanswer_test.go only.

### 3. [Task 2 — evidence bookkeeping] the committed RED evidence matches the RED-stage schedule
- The RED evidence committed at b65750f was recorded against the two-poll schedule that file carried
  at the RED commit (it fails on the planned assertion: coded stall error, budget 300 ms). The
  final one-poll schedule (Deviations 2) cannot compile on the inert scaffolding because the GREEN
  stage adds the `front.NoteHumanWait` unknown-session call the plan itself sequences into GREEN.
  The final schedule's RED behavior is established by mechanism (stall at ~ack+700 ms while the ask
  has been pending since ~ack+500 ms and is answered only at ~+1400 ms), not by a re-recorded run.

### 4. [Task 3 — probe direction] the ACP tee records the bridge's writes as dir "in"
- The harness tee wraps the CLIENT side of the pipe (NewTee(agentToClientR, clientToAgentW)), so
  "the first frame the bridge wrote" is TeeLine.Dir "in" — consistent with auth_test/codingplan_cycle_test.

## Notes for the Coordinator

1. **RESOLVED — the Task 3 scope-gate stop.** The executor stopped at the end of the first resume
   session because the scope gate named internal/zcode/fake/binary_test.go (Deviations 1). The
   coordinator ACCEPTED the deviation as a Rule 3 fix and amended the plan (files_modified names
   the path; the "does not change" sentence replaced by the counterparty-expectation note; the
   coordinator's message is the recorded authority). Task 3 was then committed as `7b1e675` and the
   scope gate passes over the committed state. Nothing is left uncommitted outside .planning/.
2. **SUX_PLANNING probe measures 1, not 0.** The gate's annotation ([HEAD=0 EXPECT==0 @1565968])
   predates this item's own planning commit: 8314f65 — this item's recorded base — is the commit
   that TRACKED 261128-sux-PLAN.md. PLAN.md does not appear in the committed diff vs base (count
   0), and no executor commit touched the planning directory; SUMMARY.md and the coordinator's
   PLAN.md amendment are untracked/uncommitted working-tree planning state. The coordinator
   acknowledged this as expected; reported here for the record, not adjusted.
3. **Open observations, recorded as open, none fixed here:** (a) after a cancel with a form still
   open the card stays until it is answered, and that answer reaches a request the backend no longer
   holds; (b) a permission card left open is still denied by the Responder's 300 s permission
   deadline, by design; (c) the continuation of a background subagent that asked the question is not
   shown on the chat's turn, by design, so after a late answer the person sees nothing until the
   subagent reports back.
4. **Consequence of switching the auto-continue off:** a question nobody answers now holds its turn
   until the person answers or cancels the turn. The backend's own default exists so a question does
   not block a task indefinitely; through the bridge that default could only discard answers, and
   Orca's card has neither a countdown nor a pause control.
5. **Live check stays the user's step.** Nothing in this plan restarts Orca, the desktop app-server
   or the installed bridge binary. After the batch lands and the user rebuilds/installs: answer a
   question more than five minutes late and confirm the agent acts on the choice; press Approve on a
   plan-approval card and confirm the agent leaves plan mode. If plan approval still fails live,
   look at claim C11 first (inferred); for the question, C1/C2 (verified).

## Claims relied on (labels from the plan's table)

| ID | Label |
|----|-------|
| C1, C2, C3, C4, C7 | verified (zai-org/ZCode design doc + source, multi-version bundles, backend log) |
| C5, C6 | verified for the installed Orca 1.4.280 build (Orca source at aa7e2b6f); issue tracker/release notes not checked |
| C8 | verified (15/30-minute constants; Orca journal tool cards) |
| C9 | verified as code (DefaultMaxQuietVetoes); field firing inferred, not established |
| C10, C11, C12, C13 | inferred (no wire capture of the incident back leg; no live plan-approval ask since the fix; no cancellation emission on stall; no pre-3.17.1 bundle on disk) |

## Four candidates (verdict)

| Candidate | Verdict |
|-----------|---------|
| Turn stall recovery (261125-r6o) treating a waiting turn as stalled | Not where the reported answers were lost; the NEXT loss point, closed by Task 2 |
| A pending-ask timeout in internal/interact | Ruled out (requestUserInput Deadline 0; dedupe refreshed by re-announces) |
| The backend cancelling the ask | CONFIRMED cause of report 1 (five-minute auto-continue, on by default) — fixed by Task 1 |
| A client-side deadline in Orca | Ruled out (no timer; the card stayed open 977 s) |

## TDD Gate Compliance

- Task 1: test(261128-sux) `466f231` precedes feat(261128-sux) `f082036` — PASS.
- Task 2: test(261128-sux) `b65750f` precedes feat(261128-sux) `a505d59` — PASS.
- Task 3 is a confirm-green lock by design; no RED evidence exists and none was fabricated (per plan).

## Self-Check: PASSED (for what is committed)

- Commits 466f231, f082036, b65750f, a505d59 are ancestors of HEAD — verified via git log.
- Evidence files 261128-sux-base.txt, task1-red.txt/.json, task1-green.txt, task2-red.txt/.json,
  task2-green.txt are tracked — verified via git ls-files --error-unmatch.
- internal/turn/humanwait_test.go, internal/interact/userinputwait_test.go and the other declared
  new files are tracked, planapproval_wire_test.go included (committed at 7b1e675).

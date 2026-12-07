---
phase: 261128-sux
verified: 2026-11-29T12:40:00Z
status: human_needed
score: 10/10 must-haves verified
behavior_unverified: 0
overrides_applied: 0
covered_files: [".planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/261128-sux-PLAN.md", ".planning/quick/261128-sux-regression-fix-an-answer-given-in-an-orc/261128-sux-SUMMARY.md", "README.md", "cmd/zcode-acp/main.go", "docs/protocol/app-server-dialect.md", "internal/acpfront/codingplan_cycle_test.go", "internal/acpfront/front.go", "internal/acpfront/harness_test.go", "internal/acpfront/lateanswer_test.go", "internal/acpfront/planapproval_wire_test.go", "internal/acpfront/testdata/steer/cancel-turn-failed.json", "internal/interact/responder.go", "internal/interact/responder_test.go", "internal/interact/userinputwait_test.go", "internal/turn/humanwait_test.go", "internal/turn/machine.go", "internal/zcode/conn.go", "internal/zcode/conn_test.go", "internal/zcode/fake/askautocontinue_test.go", "internal/zcode/fake/binary_test.go", "internal/zcode/fake/fake.go", "internal/zcode/fake/scenario.go", "internal/zcode/fake/testdata/golden/auth-apikey.golden", "internal/zcode/fake/testdata/golden/cancel-mid-turn.golden", "internal/zcode/fake/testdata/golden/catalog-merge.golden", "internal/zcode/fake/testdata/golden/coding-plan-auth-cycle.golden", "internal/zcode/fake/testdata/golden/complete-then-cancel.golden", "internal/zcode/fake/testdata/golden/completion-quiet-window.golden", "internal/zcode/fake/testdata/golden/desktop-delta-messages.golden", "internal/zcode/fake/testdata/golden/desktop-delta-streaming.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-breach.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-latedelta.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-lateprojection.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-messages.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-noassistant.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-pollerror.golden", "internal/zcode/fake/testdata/golden/desktop-nodelta-slowpoll.golden", "internal/zcode/fake/testdata/golden/desktop-terminal-signal.golden", "internal/zcode/fake/testdata/golden/desktop-twoturn-lateprojection.golden", "internal/zcode/fake/testdata/golden/full-cycle.golden", "internal/zcode/fake/testdata/golden/happy-turn.golden", "internal/zcode/fake/testdata/golden/lingering-latch-32010.golden", "internal/zcode/fake/testdata/golden/newsession-orphan-close.golden", "internal/zcode/fake/testdata/golden/no-reasoning.golden", "internal/zcode/fake/testdata/golden/part-delta-streaming.golden", "internal/zcode/fake/testdata/golden/permission-allow.golden", "internal/zcode/fake/testdata/golden/permission-cancel.golden", "internal/zcode/fake/testdata/golden/reannounce-dedupe.golden", "internal/zcode/fake/testdata/golden/runtime-headers-answer.golden", "internal/zcode/fake/testdata/golden/runtime-headers-pat.golden", "internal/zcode/fake/testdata/golden/runtime-preferences.golden", "internal/zcode/fake/testdata/golden/send-refused-32010.golden", "internal/zcode/fake/testdata/golden/session-lifecycle.golden", "internal/zcode/fake/testdata/golden/setmodel-followup.golden", "internal/zcode/fake/testdata/golden/tool-lifecycle.golden", "internal/zcode/fake/testdata/golden/user-input-decline.golden", "internal/zcode/fake/testdata/scenarios/auth-apikey.json", "internal/zcode/fake/testdata/scenarios/cancel-mid-turn.json", "internal/zcode/fake/testdata/scenarios/catalog-merge.json", "internal/zcode/fake/testdata/scenarios/coding-plan-auth-cycle.json", "internal/zcode/fake/testdata/scenarios/complete-then-cancel.json", "internal/zcode/fake/testdata/scenarios/completion-quiet-window.json", "internal/zcode/fake/testdata/scenarios/desktop-delta-messages.json", "internal/zcode/fake/testdata/scenarios/desktop-delta-streaming.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-breach.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-latedelta.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-lateprojection.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-messages.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-noassistant.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-pollerror.json", "internal/zcode/fake/testdata/scenarios/desktop-nodelta-slowpoll.json", "internal/zcode/fake/testdata/scenarios/desktop-terminal-signal.json", "internal/zcode/fake/testdata/scenarios/desktop-twoturn-lateprojection.json", "internal/zcode/fake/testdata/scenarios/full-cycle.json", "internal/zcode/fake/testdata/scenarios/happy-turn.json", "internal/zcode/fake/testdata/scenarios/lingering-latch-32010.json", "internal/zcode/fake/testdata/scenarios/newsession-orphan-close.json", "internal/zcode/fake/testdata/scenarios/no-reasoning.json", "internal/zcode/fake/testdata/scenarios/part-delta-streaming.json", "internal/zcode/fake/testdata/scenarios/permission-allow.json", "internal/zcode/fake/testdata/scenarios/permission-cancel.json", "internal/zcode/fake/testdata/scenarios/reannounce-dedupe.json", "internal/zcode/fake/testdata/scenarios/runtime-headers-answer.json", "internal/zcode/fake/testdata/scenarios/runtime-headers-pat.json", "internal/zcode/fake/testdata/scenarios/runtime-preferences.json", "internal/zcode/fake/testdata/scenarios/send-refused-32010.json", "internal/zcode/fake/testdata/scenarios/session-lifecycle.json", "internal/zcode/fake/testdata/scenarios/setmodel-followup.json", "internal/zcode/fake/testdata/scenarios/tool-lifecycle.json", "internal/zcode/fake/testdata/scenarios/user-input-decline.json"]
covered_digest: "v4:sha256:1568253b48ceb50dc0d74a8bb8ba82d12ab89d8fa6425d0c68650edec785d607"
human_verification:
  - test: "After the batch lands and the bridge binary is rebuilt and installed (the user's own step), ask a question via AskUserQuestion in the real Orca window and answer it more than five minutes late. Confirm the agent acts on the picked option instead of continuing on an empty answer."
    expected: "The late answer reaches the backend and the agent work continues on the choice; no 'best judgment' empty-answer continuation."
    why_human: "Requires the installed Orca 1.4.280 build and the live backend session; the hard safety rules forbid restarting Orca or replacing the installed bridge binary from this task, and no wire capture of a live late answer exists (claims C10 is inferred). The fake wire cannot exercise the real client."
  - test: "Press Approve on a real plan-approval card (schema.interaction = plan_approval) in the real Orca window and confirm the agent leaves plan mode. This is the first live exercise of the 261127-v5d fix (commit 07d1152); no plan-approval ask exists in any record since the fixed bridges were installed."
    expected: "The approval reaches ZCode as approve under the question text and the agent exits plan mode."
    why_human: "Claim C11 is inferred (reply shape verified from the Orca source, mapping locked by unit and wire tests, but never observed live). Only the user's live window can close it."
  - test: "Acknowledge the recorded trade-off: with the auto-continue switched off, a question nobody answers now holds its turn until the person answers or cancels the turn, and the continuation of a background subagent that asked is not shown on the chat's turn (SUMMARY open observation c)."
    expected: "The user accepts the hold behavior as the intended trade (README ask-the-user section and threat register T-261128-sux-02 record it); if not, a timeout policy is a product decision for a follow-up task."
    why_human: "A product-behavior acceptance, not a code property; the code is verified, the preference is the user's."
---

# Quick Task 261128-sux: Lost Form Answers Fix — Verification Report

**Task Goal:** Regression fix — an answer given in an Orca form does not reach the agent. (1) A late AskUserQuestion answer is accepted but the turn never continues (the backend's five-minute auto-continue committed an empty answer). (2) Plan-mode Approve does not reach ZCode (261127-v5d fixed the mapping, never exercised live). Establish from logs, reproduce on the fake wire with a delayed answer and the real Orca answer shapes, fix so both answers reach the backend, add regression tests.
**Verified:** 2026-11-29T12:40:00Z
**Status:** human_needed
**Re-verification:** No — initial verification
**Branch / commits under verification:** `fix/acp-orca-ask-models-commands-resume`, HEAD `7b1e675`, diff `8314f65..7b1e675` (5 task commits: 466f231, f082036, b65750f, a505d59, 7b1e675).

## Goal Achievement

### Observable Truths

All ten must-have truths from the PLAN frontmatter, verified against the codebase and by running the tests myself (summary claims were not trusted; every command was re-run in this session).

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | The reply to every session/requestRuntimePreferences ask carries `askUserQuestionAutoResolutionEnabled false` beside the two existing fields, on both production sites, byte-identical | ✓ VERIFIED | Both map literals read and compared programmatically — identical three-key maps (Go marshals maps with sorted keys, so identical content is byte-identical on the wire). Locks present and green: `migratedRuntimePrefsJSON` (internal/interact/responder_test.go:55), the decoded-map assertion (internal/zcode/conn_test.go:789-793), 36 expect_answer objects in 35 scenario/steer fixtures, 35 reply lines in 34 goldens — counts exactly as the plan declares, 0 files missing the member. Doc comments on both sites state the reason. |
| 2 | On the fake wire a question answered after the auto-continue deadline still reaches the backend with the picked option under the question text (TestLateAnswerToQuestionReachesBackend; red at HEAD 1565968) | ✓ VERIFIED | Test PASSES (10.99 s focused run; 300 ms modeled deadline, 900 ms held answer). RED evidence record validates RED_EVIDENCE_OK: at base, the test failed on exactly "the backend auto-continued the question before the answer arrived: 1 note lines". |
| 3 | Contrast: host leaves the preference unset → modeled auto-continue fires and drops the late reply; host sets false → no timer, late reply matched (both green before and after the production change) | ✓ VERIFIED | TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset and TestAskAutoContinueModelStaysOffWhenHostDisablesIt PASS; task1-red.json records exactly these three fake-package tests passing at RED (6 pass / 2 fail, the two composed targets failing) — the contrast held before the production change as planned. |
| 4 | The fake refuses ask_auto_resolution_ms on a non-user-input method, a non-positive value, and a discriminator-bearing ask | ✓ VERIFIED | TestAskAutoResolutionMsValidation PASSES; validateAutoResolution (internal/zcode/fake/scenario.go:366-382) implements the three rejections, each wrapping errInvalidScenario and naming the field. |
| 5 | A running turn with a pending user-input ask is not stopped by the no-progress watchdog and not resolved by the quiet-window fallback; when the last ask ends the turn gets a fresh budget and the veto count restarts | ✓ VERIFIED | Behavior-dependent; behavioral tests pass: TestStallWatchdogHoldsWhileHumanAskPending, TestQuietWindowHoldsWhileHumanAskPending (turn tier), TestTurnWaitsForHumanAnswerBeyondStallBudget (composed: 350/700 ms budgets, 900 ms answer, end_turn, zero session/stop). Code verified: stallRemainingLocked returns the full budget while humanAsks is non-empty; the quiet branch of onWatcherObservation returns without resolving or spending a veto; NoteHumanWait sets lastProgress/quietVetoes=0 and pokes the stall loop when the set empties. |
| 6 | The hold is keyed by ask; an unknown-ask end note changes nothing; a note for a session with no machine is dropped; the set is cleared at turn end | ✓ VERIFIED | TestHumanWaitIsKeyedByAsk and TestHumanWaitIsClearedWhenATurnEnds PASS; the composed test's `front.NoteHumanWait("sess_nobody", ...)` call (unknown session, dropped in Front.NoteHumanWait via the registry lookup); `m.humanAsks = nil` inside finishTurn (internal/turn/machine.go:952). |
| 7 | The Responder reports a user-input wait once per primary ask — (session, requestId, true) before the asker runs, (session, requestId, false) after; a joined re-announce reports nothing | ✓ VERIFIED | TestUserInputWaitObserverSpansThePrimaryAsk plus the decline-arms table PASS. Code verified: the observer pair and its defer live inside the primary-only branch after the dedupe claim (internal/interact/responder.go:310-313), so a re-announce that returns in the dedupe block never reaches it. |
| 8 | Plan approval with the reply shapes the installed Orca build sends: picked Approve → content.answers mapping the question text to approve; cancelled card → action cancel; a late Approve still arrives; exactly one choice (const approve, title Approve), no Other, no text companion | ✓ VERIFIED | TestPlanApprovalReachesBackendWithOrcaReplyShapes PASSES with all three arms (approve_pressed_promptly, approve_pressed_after_the_stall_budget with zero session/stop, card_cancelled), each asserting the form shape (assertPlanApprovalFormShape: exactly one q1 property, one oneOf choice, const approve / title Approve) and the exact back-leg bytes. The reply shape the test scripts (`q1 → approve`) is the shape the plan labels verified for Orca — independently re-read from the Orca clone at ../orca src/main/acp/requests/acp-form-elicitation.ts: value = choice.const (lines 68-92), content[key] = values[0] and `{ action: 'cancel' }` (lines 203-259). |
| 9 | The production composition passes the observer: wireResponder adds WithUserInputWaitObserver over front.NoteHumanWait, and the composed tests build the Responder the same way | ✓ VERIFIED | cmd/zcode-acp/main.go:1012 wires `interact.WithUserInputWaitObserver(front.NoteHumanWait)`; internal/acpfront/lateanswer_test.go newAskFront composes the identical option over `h.AgentConn().CreateElicitation`, exactly as run does. The wiring is behaviorally exercised: TestTurnWaitsForHumanAnswerBeyondStallBudget passes with the observer composed — without it the watchdog would stop the turn at ~700 ms while the answer lands at ~1400 ms. |
| 10 | Guarantees that must stay green (watchdog single stop, tool allowance, cancel grace, orphan recovery, permission bridge, re-announce dedupe, stall error mapping, resume, command catalog, plan-approval round-trip of v5d) | ✓ VERIFIED | Full seven-package suite under the race detector PASSES: ./internal/zcode/fake ./internal/zcode ./internal/interact ./internal/turn ./internal/acpfront ./internal/acpport ./cmd/zcode-acp — a superset of every named guarantee lock (all confirmed present: TestStallWatchdogTripsOnSilentTurn, TestCancelGraceResolvesWithoutSignal, TestPermissionBridge, TestUserInputAskerPlanApprovalRoundTrip, TestDedupeJoinRefreshesPendingTTL, and the rest live in the same packages). |

**Score:** 10/10 truths verified (0 present, behavior-unverified — every behavior-dependent truth carries a passing behavioral test on the fake wire)

### Executor Deviations — Judged

| # | Deviation | Verdict |
|---|-----------|---------|
| 1 | binary_test.go carries the third field | Coordinator-accepted before this verification; the amended PLAN declares it (files_modified + the counterparty-expectation note). The scope gate re-run here passes with that single exemption. In order. |
| 2 | Composed hold schedule reworked to 350/700 ms budgets armed from the first messages poll | Justified mechanically and independently confirmed: the watcher's production poll cadence is DefaultPollIntervalMs = 500 (internal/turn/watcher.go:29), so no budget ≤ 500 ms can expire before a send-rule-free arming; 700 ms leaves 200 ms margin. Semantics unchanged (900 ms hold, coded stall at RED, end_turn at GREEN — all verified passing). In order. |
| 3 | Committed Task 2 RED evidence matches the RED-stage (two-poll, 300 ms budget) schedule | Honest accounting, verified: the committed record validates RED_EVIDENCE_OK and fails on the planned coded-stall assertion ("budget 300ms" — the RED-stage tool budget). The final one-poll schedule cannot compile on inert scaffolding (GREEN adds front.NoteHumanWait). The final schedule's RED is mechanically certain: stall at ~ack+700 ms < answer at ~+1400 ms — the same failure mode the recorded RED shows. Accepted as recorded, with the mechanism documented in the SUMMARY. |
| 4 | ACP tee records bridge-written frames as dir "in" | Verified accurate: the harness tee wraps the client side (NewTee(agentToClientR, clientToAgentW); "in" = what the client receives = what the bridge wrote), consistent with the assertion's own comment. In order. |

The second executor's reporting of the found Task 1 binary_test.go change is confirmed by the artifacts (commit f082036, SUMMARY Deviation 1, coordinator acceptance, amended plan) — honestly surfaced, not hidden.

### Summary Open Observations — Honesty Check

All three observations in the SUMMARY (Notes for the Coordinator, point 3) are recorded as open with their reasons, none silently dropped, and none is a regression this task introduced: (a) a cancel with a form still open leaves the card until answered, and that answer reaches a request the backend no longer holds — a pre-existing loss path now reachable, recorded open; (b) a permission card left open is still denied by the Responder's 300 s permission deadline, by design; (c) a background subagent's continuation is not shown on the chat's turn, by design. Honest.

### Required Artifacts

All 21 plan artifacts verified present, substantive, and wired:

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| internal/interact/responder.go | third field + reason comment; UserInputWaitObserver, WithUserInputWaitObserver, two calls in Serve | ✓ VERIFIED | Lines 587-593 (map), 96-104 (type), 139-145 (option), 310-313 (calls) |
| internal/zcode/conn.go | conn's answer with the same three fields, byte-identical | ✓ VERIFIED | Lines 392-415; byte-identity proven programmatically |
| internal/zcode/fake/scenario.go | Reverse.AskAutoResolutionMs + three validation rules | ✓ VERIFIED | Field line 120; validateAutoResolution 366-382 |
| internal/zcode/fake/fake.go | modeled auto-continue in awaitReverse, ErrAskAutoContinued, askAutoContinueOff latch, note | ✓ VERIFIED | reverseMethod/askAutoContinueOff fields (75-86), auto-continue arm (356-364), resolveReverse latch (451-458), replyDisablesAskAutoContinue (476-485) |
| internal/zcode/fake/askautocontinue_test.go | the three fake-package tests | ✓ VERIFIED | All present, all pass |
| internal/acpfront/harness_test.go | agentConn/AgentConn, ElicitationScript, SetElicitationScript, ElicitationAsks, scripted CreateElicitation | ✓ VERIFIED | All present (lines 150-272, 438-450) |
| internal/acpfront/lateanswer_test.go | askWireScenario, newAskFront, the three composed tests, timing constants | ✓ VERIFIED | Constants 41-63 (300 ms / 900 ms with the incident model comment), hold budgets 611-613, tests pass |
| internal/acpfront/planapproval_wire_test.go | the three-arm wire lock | ✓ VERIFIED | Three arms pass; form-shape and tee-order assertions in place |
| internal/turn/machine.go | NoteHumanWait, the two holds, fresh budget, finishTurn clear | ✓ VERIFIED | Lines 330-336, 664-685, 946-952, 988-990, 1229-1242 |
| internal/turn/humanwait_test.go | the four turn-tier tests | ✓ VERIFIED | All present, all pass |
| internal/interact/userinputwait_test.go | TestUserInputWaitObserverSpansThePrimaryAsk + decline arms | ✓ VERIFIED | Present, passes |
| internal/acpfront/front.go | Front.NoteHumanWait with registry lookup | ✓ VERIFIED | Lines 689-703 |
| cmd/zcode-acp/main.go | wireResponder observer option | ✓ VERIFIED | Line 1012 |
| 35 scenario/steer fixtures | expect_answer carries the third field | ✓ VERIFIED | 35 files carry it; 0 carry the answer without it; 36 objects |
| 34 golden transcripts | reply line carries the third field | ✓ VERIFIED | 34 files carry it; 35 reply lines; edited in place (suites pass without the update flag) |
| internal/acpfront/codingplan_cycle_test.go | inline expect_answer with the member | ✓ VERIFIED | Line 275 |
| internal/interact/responder_test.go | migratedRuntimePrefsJSON, three sorted fields | ✓ VERIFIED | Line 55 |
| internal/zcode/conn_test.go | expected map with the third field | ✓ VERIFIED | Lines 789-793 |
| internal/zcode/fake/binary_test.go | runtimePrefsAnswer with the member (amended plan) | ✓ VERIFIED | Line 49, with the counterparty-expectation comment |
| docs/protocol/app-server-dialect.md | the row states the three-field answer, the reason, four V-SRC citations | ✓ VERIFIED | Line 81; keeps the two-field acceptance; no journal findings, no user-home paths |
| README.md | one sentence in section 6 recording the trade-off | ✓ VERIFIED | "The dialog waits for you... nothing continues on your behalf, and the client's Stop still cancels the turn." after "resolves the ask as declined" |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|----|--------|---------|
| internal/interact/responder.go | internal/zcode/conn.go | identical three-key map; bytes locked by responder_test.go and conn_test.go | ✓ WIRED | Both locks green; independent byte comparison identical |
| internal/acpfront/lateanswer_test.go | internal/zcode/fake/fake.go | the ask reverse arms the modeled timer; the runtime-preferences reply gates it | ✓ WIRED | resolveReverse latches askAutoContinueOff on the boolean-false member; contrast tests prove both paths |
| internal/interact/responder.go | internal/acpfront/front.go | Serve calls the observer around the primary dispatch; wireResponder passes front.NoteHumanWait | ✓ WIRED | Both sites verified; behaviorally exercised by the composed hold test |
| internal/acpfront/front.go | internal/turn/machine.go | registry lookup → Machine.NoteHumanWait(requestId, waiting) | ✓ WIRED | front.go:696-703; unknown session dropped |
| internal/turn/machine.go | internal/turn/machine.go | stallRemainingLocked full budget; quiet branch returns without resolving | ✓ WIRED | Lines 988-990, 1240-1242; turn-tier tests pass |
| internal/acpfront/planapproval_wire_test.go | internal/acpport/userinput.go | elicitation/create answered with the Orca shape; back-leg bytes asserted | ✓ WIRED | q1 → approve (the verified Orca shape); three arms deep-equal the expected backend bytes |

### Data-Flow Trace (Level 4)

| Artifact | Data Variable | Source | Produces Real Data | Status |
|----------|--------------|--------|--------------------|--------|
| answerRuntimePreferences (both sites) | the three-field result | deliberate constant by design — this IS the fix (the host's stated preference) | n/a (a constant with a documented reason, not a placeholder; it gates the fake's modeled timer and the real backend's handshake) | ✓ FLOWING |
| Machine.humanAsks | the pending-ask set | Responder.Serve observer → Front.NoteHumanWait → registry → machine | Yes — set on real primary dispatch, exercised end-to-end on the fake wire | ✓ FLOWING |
| fake.askAutoContinueOff | the host-reply latch | resolveReverse decoding the bridge's actual reply bytes on the wire | Yes | ✓ FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Late answer reaches backend | `go test -race -count=1 -run '^(TestRuntimePreferencesAnswerDisablesAskAutoContinue\|TestLateAnswerToQuestionReachesBackend)$' ./internal/acpfront` | ok 10.994s | ✓ PASS |
| Fake auto-continue model + validation | `go test -race -count=1 -run '^(TestAskAutoContinueModelArmsWhenHostLeavesPreferenceUnset\|TestAskAutoContinueModelStaysOffWhenHostDisablesIt\|TestAskAutoResolutionMsValidation)$' ./internal/zcode/fake` | ok 2.060s | ✓ PASS |
| Turn-tier holds + observer span | `go test -race -count=1 -run '^(TestStallWatchdogHoldsWhileHumanAskPending\|TestQuietWindowHoldsWhileHumanAskPending\|TestHumanWaitIsKeyedByAsk\|TestHumanWaitIsClearedWhenATurnEnds\|TestUserInputWaitObserverSpansThePrimaryAsk\|TestUserInputWaitObserverSpansTheDeclineArms)$' ./internal/turn ./internal/interact` | ok both | ✓ PASS |
| Composed hold + plan-approval lock | `go test -race -count=1 -run '^(TestTurnWaitsForHumanAnswerBeyondStallBudget\|TestPlanApprovalReachesBackendWithOrcaReplyShapes)$' -v ./internal/acpfront` | PASS, all 3 arms | ✓ PASS |
| RED evidence Task 1 | `gsd_run check tdd-red-evidence .planning/tdd/261128-sux-task1-red.json --raw` | RED_EVIDENCE_OK, exit 0 | ✓ PASS |
| RED evidence Task 2 | `gsd_run check tdd-red-evidence .planning/tdd/261128-sux-task2-red.json --raw` | RED_EVIDENCE_OK, exit 0 | ✓ PASS |

### Full Gates

| Gate | Command | Result | Status |
|------|---------|--------|--------|
| Seven affected packages | `go test -race -count=1 ./internal/zcode/fake ./internal/zcode ./internal/interact ./internal/turn ./internal/acpfront ./internal/acpport ./cmd/zcode-acp` | all ok | ✓ PASS |
| Build | `go build ./...` | OK | ✓ PASS |
| Vet | `go vet ./...` | OK | ✓ PASS |
| Docs gate | `go run ./cmd/check-docs` | OK | ✓ PASS |
| Strict lint | `golangci-lint run` | 0 issues | ✓ PASS |
| Fixture gate | structural grep over scenarios + steer | 0 files naming the answer field without the member; 35 files carry it (36 objects) | ✓ PASS |
| Golden gate | structural grep over goldens | 0 goldens without the member; 34 files carry it (35 reply lines) | ✓ PASS |
| Scope gate | `git diff --name-only 8314f65..7b1e675` filtered | 95 paths: declared files + binary_test.go (coordinator-accepted, plan amended) + own TDD evidence only; 0 planning artifacts of this item in the diff; 0 forbidden paths (hostsvc, auth.go, familysel); 0 untracked files outside .planning | ✓ PASS |
| Evidence committed | `git ls-files --error-unmatch` over all five new test files + seven evidence files | all tracked | ✓ PASS |

### Probe Execution

No probe scripts are declared by this task's plan (`scripts/*/tests/probe-*` does not exist; the plan's probes are the Go tests above). SKIPPED — not applicable.

### Requirements Coverage

No ROADMAP requirement IDs are assigned to this quick task (the plan's source_coverage states this). N/A.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| (none) | — | Debt markers (TBD/FIXME/XXX/TODO/HACK/PLACEHOLDER), empty implementations, inert scaffolding leftovers: none in any changed production or test file; the Task 2 inert NoteHumanWait scaffold was replaced by the real implementation (blank identifiers gone) | — | — |

### Third-Party Claims Spot-Checked (read-only, per the batch evidence standard)

| Claim | Source re-read | Result |
|-------|----------------|--------|
| C5 (Orca reply shape, verified) | ../orca src/main/acp/requests/acp-form-elicitation.ts lines 68-92 and 203-259 | value = choice.const; accept content maps property key → const; cancel arm `{ action: 'cancel' }` — matches the tests' scripted shapes exactly |
| C3/C11 basis (plan approval registration) | ../zcode-src .../interaction-broker.ts lines 417-487 | `schema: { interaction: "plan_approval", toolName }`, registered with kind "other" — matches the test's reverse shape and the no-auto-continue rule |
| Deviation 2 basis | internal/turn/watcher.go DefaultPollIntervalMs = 500 | the 350/700 rework is mechanically justified |

## Human Verification Required

The fake-wire goal is fully achieved and every truth carries passing behavioral evidence. What cannot be exercised here — by the task's own hard safety rules and the plan's explicit scoping — is the live end-to-end behavior on the installed Orca 1.4.280 / ZCode 4.0.0 builds. Three items for the user (also in frontmatter):

1. **Live late-answer check** — after rebuilding and installing the bridge: answer an Orca question more than five minutes late; the agent must act on the picked option (no empty-answer "best judgment" continuation).
2. **Live plan-approval check** — press Approve on a real plan-approval card; the agent must leave plan mode. This is the first live exercise of 261127-v5d and closes inferred claim C11. If it still fails live, the SUMMARY points at C11 first.
3. **Trade-off acceptance** — an unanswered question now holds its turn until answered or cancelled (README section 6 and threat register T-261128-sux-02 record it), and a background subagent's continuation is invisible on the chat's turn until it reports back (open observation c). Accepting this trade is a product decision.

## Gaps Summary

No gaps. All ten must-have truths are verified with codebase evidence and passing behavioral tests on the fake wire; both RED evidence records validate; all structural, scope, documentation, build, vet and lint gates pass when re-run in this session. The status is human_needed solely because the regression's real-world closure (a live answer given in the real Orca window reaching the live backend) is reserved to the user by the plan and the batch safety rules, and it is the only evidence that can close the inferred claims C10 and C11.

_Verified: 2026-11-29T12:40:00Z_
_Verifier: Claude (gsd-verifier)_

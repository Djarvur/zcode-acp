---
phase: 261128-cwv
verified: 2026-11-28T12:19:27Z
status: human_needed
score: 7/7 must-haves verified
covered_files:
  - .planning/quick/261128-cwv-verify-with-evidence-whether-orca-s-ask-user-form-the-form-e/261128-cwv-PLAN.md
  - .planning/quick/261128-cwv-verify-with-evidence-whether-orca-s-ask-user-form-the-form-e/261128-cwv-SUMMARY.md
  - .planning/tdd/261128-cwv-task1-red.json
  - .planning/tdd/261128-cwv-task2-red-verbose.txt
  - .planning/tdd/261128-cwv-task2-red.json
  - README.md
  - internal/acpport/userinput.go
  - internal/acpport/userinput_internal_test.go
covered_digest: "v4:sha256:fa692718b069ddea1309f6879f0428aa9c1b977bcefbd8e3f55ff42c2583fc57"
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "Rebuild zcode-acp from 49e68cc or later, install it where Orca launches it from (the running bridge /home/nil/go/bin/zcode-acp was built from 07d1152, before the fix), start a new Orca chat and trigger a question with AskUserQuestion"
    expected: "Each question shows the agent's options plus an Other entry with a Type your answer box, and Skip still works. Typing an answer and submitting makes the agent act on the typed text. A listed option answers as before. Plan approval still shows only Approve. The dialog matches README section 6."
    why_human: "Needs a rebuilt and reinstalled bridge binary, a live Orca session and a live model call, all of which the batch rules forbid the agents from doing"
  - test: "On the same build, answer a multiSelect question with one or two listed options plus text typed for Other, then answer another question with typed text only"
    expected: "The agent receives the picked labels followed by the typed text, joined with commas, and receives the typed text alone for the question answered with text only"
    why_human: "Real-time behaviour of the Orca window in a live session; source-read and replayed outside Orca, never run live"
---

# Quick item 261128-cwv: Other choice in the ask-the-user form — Verification Report

**Item goal:** Verify with evidence whether Orca's ask-user form shows the automatic Other option; if missing from what zcode-acp emits for an ordinary AskUserQuestion, add it so Orca renders it, with regression tests, and deliver a written evidence-backed answer.
**Verified:** 2026-11-28T12:19:27Z
**Status:** human_needed
**Re-verification:** No — initial verification
**Under verification:** branch `fix/acp-orca-ask-models-commands-resume`, HEAD `49e68cc` (base `07d1152`)

## Answer to the item question

- **Before this item: missing, and it had never been present.** `internal/acpport/userinput.go` at `07d1152` emits only the `q1..qn` choice properties; the file has two earlier commits (`050cfcd`, `07d1152`) and no case-insensitive "other" string at base. The three named fixes did not remove it: `81527f0` (261124-tj2) touches only `internal/interact/dedupe.go` and its test, `5dc1621` (261125-0vv) only three files under `internal/acpfront/`, and `07d1152` (261127-v5d) changed only plan-approval option identity.
- **Why it was missing:** the bridge emitted no text companion, and Orca 1.4.280 offers its typed Other answer only for a question that carries `freeTextQuestionId` (a field with no choices, a text companion, or a write-in dialect) and refuses typed replies otherwise.
- **In the code under verification (`49e68cc`): present.** Every ordinary ask ends each choice list with the `other` choice beside a `qN_other` text companion, nothing is required, and a typed answer maps back under the question text.
- **In the running system: still missing for the user.** The running bridge (`/home/nil/go/bin/zcode-acp`, pid 1180857) was built from `vcs.revision=07d1152`, as was `/home/nil/.local/bin/zcode-acp`. Orca will not show the Other entry until the binary is rebuilt and reinstalled, which the batch rules leave to the user.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | Ordinary ask: each choice list (`qN.oneOf`, `qN.items.anyOf`) ends with const `other` / title `Other`; one `qN_other` string companion per question with no enum, oneOf or format | VERIFIED | Marshalled JSON dumped in memory: `ordinary-single` has `q1.oneOf` = Verify 1, Exit manager, other and `q1_other` `{type:string,title:Other answer}`; `ordinary-multi` ends `q1.items.anyOf` the same way; `ordinary-two` has q1, q1_other, q2, q2_other. `TestBuildElicitationRequestOtherChoice` passes |
| 2 | `requestedSchema` has no `required` key, so every question stays skippable in the client | VERIFIED | No `required` key in any dumped schema. Orca's presentation run on base and HEAD wire: `skippable=True` for every ordinary question in both |
| 3 | `qN="other"` plus `qN_other` gives the typed text (single) and the picked labels plus the typed text joined with ", " (multi) | VERIFIED | Rows 01 and 23 of the mapping matrix; `TestMapElicitationOutcomeOtherAnswer`, `TestMapElicitationOutcomeOtherAnswerMultiSelect` |
| 4 | Listed option maps back verbatim; the marker is never an answer; marker with blank or missing text leaves no entry; no blank answer is ever sent | VERIFIED (scope: typed text and the marker, as the plan defines it) | Rows 02, 03, 04, 27; every blank-typed-text row yields no entry. See Finding N1 for the one residual outside that scope |
| 5 | Typed text without the marker counts only when nothing outranks it; absent `qN` answered for ordinary asks only; plan approval and MCP still skip an absent `qN` | VERIFIED | Rows 05, 06, 07, 26; non-ordinary kinds identical to base across 35 rows; guard `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks` is the only test that fails when the loop-head guard is removed |
| 6 | Plan approval, MCP elicitation and the free-text arm are unchanged (no Other choice, no companion) | VERIFIED | Base-vs-HEAD differential: wire JSON identical and 35 of 35 mapping rows identical for each of `plan-approval`, `plan-approval-mul`, `mcp-single`, `mcp-multi`, `freetext`; Orca's presentation of those kinds is also identical at base and HEAD |
| 7 | `internal/interact` untouched and green; `acceptAnswer` nests under `content.answers`; the ZCode broker reads it and accepts any non-blank string | VERIFIED | `git diff 07d1152..49e68cc -- internal/interact` empty; suite `ok`; `responder.go:607,622-632`; broker source at v3.17.1 (`interaction-broker.ts:597-650,766-780`) and upstream main, and the same function bodies in the shipped 3.17.1 and 3.17.2 bundles |

**Score:** 7/7 truths verified (0 present, behavior-unverified)

### Required Artifacts

| Artifact | Provides | Status | Details |
|----------|----------|--------|---------|
| `internal/acpport/userinput.go` | Other choice, companion and typed-answer mapping | VERIFIED | Exists, substantive, wired: `BuildElicitationRequest` is called from `NewUserInputAsker`, composed at `cmd/zcode-acp/main.go:1194` into `interact.WithUserInputAsker` (`main.go:1004`) |
| `internal/acpport/userinput_internal_test.go` | Wire-shape locks, mapping tables, scope guards, composed round trip | VERIFIED | Exists, substantive, wired: 7 `BuildElicitationRequest`, 11 `MapElicitationOutcome`, 3 `NewUserInputAsker`, 8 `DecodeUserInputAsk` call sites; no skipped tests |
| `README.md` | Section 6 listing the Other choice, that paragraph only | VERIFIED | One hunk (`@@ -386,4 +386,6 @@`) inside section 6; client-neutral, no mention of Orca; 2 mentions of Other |

Artifacts: 3/3 verified (`gsd_run query verify.artifacts`: `all_passed: true`, exit 0).

### Key Link Verification

`gsd_run query verify.key-links` returned exit 1, `verified: 0, total: 2`, each with `detail: "Target not referenced in source"`. That verb only looks for the target path as text inside the source file. Both links run the other way or stay inside one package, so I verified them by hand.

| From | To | Status | Details |
|------|----|--------|---------|
| `internal/acpport/userinput.go` | `internal/interact/responder.go` | WIRED | `responder.go:574` calls `acpport.DecodeUserInputAsk`, `:586` calls the asker, `:607` passes `outcome.Answers` to `acceptAnswer`, which nests it under `content.answers` (`:622-632`). `TestHandleUserInputBridge` drives this path and passes |
| `internal/acpport/userinput_internal_test.go` | `internal/acpport/userinput.go` | VERIFIED | Same-package test file; coupling proven by mutation: 13 behaviour-changing mutants each made at least one committed test fail |

Wiring: 2/2 connections verified by hand (verb: 0/2, see note N6).

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Status |
|----------|------|--------|--------|
| Typed answer | `qN_other` in the client's accept content | Orca reply: `content[otherKey] = answer.other` | FLOWING |
| Resolved answer | `answers[q.Question]` | `typedAnswerFor` (trimmed) through `resolveTypedSelection` | FLOWING |
| Backend reply | `content.answers` | `acceptAnswer` copies the map unchanged | FLOWING |
| Model input | `answers[questionText]` | broker `normalizeAskUserQuestionAnswers`, by question text | FLOWING |

No static or hardcoded value on the path. Logs on the path carry id keys only; typed text is never logged.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Task 1 `<automated>` | as written in the plan | focused `ok`; `./internal/acpport` and `./internal/interact` `ok` under `-race`; golangci-lint 2.15.0 `0 issues.` | PASS (exit 0) |
| Task 2 `<automated>` | as written in the plan | focused `ok`; suites `ok`; `0 issues.`; `go build ./...`; section 6 Other mentions = 2; README hunks = 1 | PASS (exit 0) |
| Repo-wide gates | `gofmt -l`, `go vet ./...`, `golangci-lint run ./...`, `go test -race -count=1 ./...` | gofmt clean; vet exit 0; `0 issues.`; every package `ok` (live tests under `test/realdesktop` stay behind their build tag) | PASS |
| Emitted wire | in-memory overlay: marshal `BuildElicitationRequest` for 8 ask kinds | shapes as in truth 1 and 6; no `required` key anywhere | PASS |
| Base vs HEAD | same overlay with `userinput.go` at `07d1152` | 280 mapping rows: 226 identical, 54 changed, every change inside an ordinary kind | PASS |
| TDD RED states | overlay of the exact files at `961d215` and `cadec7a` | Task 1: 4 tests fail on the planned assertions; Task 2: exactly 2 fail, the guard and 3 anticipated tests pass | PASS |
| Tests prove the behaviour | 13 in-memory mutants of `userinput.go` | 13 of 13 killed; one further mutant survived but changes nothing observable | PASS |
| Bridge to Orca and back | bridge wire fed to Orca's `acpFormElicitationPresentation`, its replies fed to `MapElicitationOutcome` | see next section | PASS |
| Responder accept path | `TestHandleUserInputBridge` | `content.answers` carries the question-keyed answer | PASS |

Nothing was written for these checks: scratch sources and mutated sources lived in memory through `go test -overlay`, and the tracked tree is unchanged apart from the executor's `.planning/WINDOWS.md` edit. `go build ./...` left the repo-root binary untouched (mtime 1795497791 before and after).

### Cross-System Replay

Orca's module was executed from the local clone with node 26. Of the 8 Orca source files it loaded, 7 are blob-identical to the release commit; `acp-dialect.ts` differs and contributes only an unused resolution constant. The error class module (`acp-errors.ts`) was replaced by an equivalent stub because node 26 strips types only. Card answers were hand-built; the renderer card was read from source, not executed.

| Wire | Orca presentation | Typed reply | Mapped by the bridge |
|------|-------------------|-------------|----------------------|
| base `07d1152`, ordinary asks | `freeTextQuestionId` none, skippable | refused, `-32602 Question answer does not match the offered questions` | not applicable |
| HEAD `49e68cc`, `ordinary-single` | `freeTextQuestionId=q1`, skippable, options Verify 1 and Exit manager (listed `other` hidden) | `{q1:"other", q1_other:"Typed answer for q1"}` | `{"Which phase?":"Typed answer for q1"}` |
| HEAD, `ordinary-multi` | `freeTextQuestionId=q1`, skippable | `{q1:["lint","docs","other"], q1_other:...}` | `lint, docs, Typed answer for q1` |
| HEAD, `ordinary-two` | both questions gated, both skippable | q1 skipped, q2 typed: `{q2:["other"], q2_other:...}` | q1 no entry, q2 typed text |
| HEAD, plan approval and MCP | identical to base | typed refused `-32602`; a pick replies as before | `approve`, `blue` |

This shows the "missing before, present after" verdict on the Orca side with Orca's own code. It does not show what the Orca window draws; that is the human check.

### Probe Execution

None declared in the plan or summary; no `scripts/*/tests/probe-*.sh` exists. Skipped.

### Requirements Coverage

None declared (quick task, no requirement IDs). Not applicable.

### Decision Coverage

Not applicable: the item directory has no CONTEXT.md.

### Test Quality Audit

| Test File | Active | Skipped | Circular | Assertion Level | Mutation |
|-----------|--------|---------|----------|-----------------|----------|
| `internal/acpport/userinput_internal_test.go` | all | 0 | no | value and behavioral | 13 of 13 mutants killed |
| `internal/interact/userinputbridge_internal_test.go` (unchanged) | all | 0 | no | value | not mutated |

Expected values come from an external oracle (Orca's own test `acp-form-elicitation.test.ts:52-71` and its reply code), not from the bridge. The omitted-guard mutant is caught by exactly one test, `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks`, which confirms the coordinator was right to request it.

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| `README.md` | 419 | "Placeholder skeleton" | Info | Pre-existing at `07d1152`, outside this item's single hunk |

No debt markers (TBD, FIXME, XXX) in any file this item touched. No stubs. Blockers: 0, warnings in code: 0.

### Executor Deviations — Judgement

| Deviation | Judgement |
|-----------|-----------|
| Guard test `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks` | Justified. It locks the last clause of truth 5 and is the only test that fails when the loop-head guard is removed |
| Two more rows in that guard (MCP pick beside typed text) | Justified. They cover the non-ordinary multi-select path, which task 2 edits |
| Companion-is-a-string assertions | Justified. Strengthen the companion locks; no behaviour change |
| Two extracted helpers in `BuildElicitationRequest` | Justified. Needed for the strict lint gate; repo-wide lint reports 0 issues |
| Extra evidence file `261128-cwv-task2-red-verbose.txt` | Acceptable. Its content matches the claims: the guard passes at RED with all four subtests |

No production file outside `internal/acpport/userinput.go` changed. `.planning/WINDOWS.md` entries 30 (open) and 31 (fixed) are present and uncommitted.

### Third-Party Evidence

**Orca**

- verified — Tag `v1.4.280` points at `16dc39cfb7ba5b16c88eef510a6141e223ece0be` (tagged 2026-11-27T11:00:04Z). GitHub API.
- verified — Companion pairing, the `freeTextQuestionId` gate, hiding of the listed `other`, the reply shape and the refusal of typed text without the gate: `src/main/acp/requests/acp-form-elicitation.ts` (lines 14-16, 80, 114-147, 172-174, 211-241) and `src/shared/agent-session/requests/prompts/agent-session-question-answer.ts:180-216` at the release commit; read there and executed in the replay.
- verified — Orca's own test expects `question_2: ['option_1', 'other']` with `question_2_other: 'Teal'`: `acp-form-elicitation.test.ts:10-72` at the release commit.
- verified — Only the Devin dialect asks for write-ins: `devin-dialect.ts:25`; `omp-dialect.ts:156-183` has no request hook; the generic path `acp-timeline-requests.ts:108-115` passes none.
- verified — The renderer draws the Other entry only when `allowOther` is set, which follows `freeTextQuestionId`: `NativeChatQuestionCard.tsx:90,101-114,154-161,353` and `structured-agent-question-card.ts:37` at the release commit. Source-read; not executed.
- verified — PR #46963 "fix(droid): show AskUser questions in chat and fit each question on one card" merged 2026-11-22T14:51:22Z. Release v1.4.280 was published 2026-11-27T11:33:37Z and its notes do not mention it. GitHub API.
- verified, local and supporting only — The running Orca is 1.4.280 (`"version": "1.4.280"` in the mounted `app.asar`; main process started 2026-11-28 09:04:55). Its main chunk contains the suffix table, the gate and a single `writeIns` call site beside the Devin literal.
- Official documentation — The docs index at orca.dev lists 13 pages and none covers ACP elicitation; the Supported agents and Troubleshooting pages carry no mention. The web search tool returned empty result sets for five queries. No documentation describes this gate, and no source disagrees with the code.
- inferred — That the live Orca window draws the Other entry and passes a typed answer to the agent in a real session. Unchecked: any live run.

**ZCode**

- verified — The AskUserQuestion contract promises the automatic Other choice, refuses an agent-listed "other" (trimmed, case-insensitive), allows at most 4 questions and refuses a blank answer: `ask-user-question.ts` in the v3.17.1 clone (`a60ba6a7`, lines 57-63, 82-88, 118-122, 163-172) and on upstream main (lines 60-62, 88, 123-124, 170). Each shipped runtime bundle (3.17.1, 3.17.2) carries the literals once.
- verified — The broker reads `content.answers` by question text with no option-membership check, trims each answer, drops blanks and treats an empty answers object as the explicit success: `interaction-broker.ts:597-650,766-780` in the v3.17.1 clone and lines 625-649, 769-780 on upstream main. Both shipped bundles contain the same function bodies (`normalizeAskUserQuestionAnswers` at line 602310 of the 3.17.2 bundle, `normalizeAnswerValue` right after). The plan and summary had this half as inferred; it is now verified in the shipped build.
- No official documentation of these internal behaviours was located.

**ACP specification**

- verified — The elicitation spec defines no built-in Other or free-text choice: https://agentclientprotocol.com/protocol/v1/elicitation.md, fetched 2026-11-28 (7997 bytes). The only case-insensitive "other" is the word "another" on line 114.

**Capture**

- `experiments/captures/EXP-ORCASRC-01.jsonl` (2026-11-19) mentions form-mode elicitation and nothing about a text companion. It predates PR #46963; older, not in disagreement.

### Human Verification Required

### 1. The Other entry in a live Orca session

**Test:** Rebuild zcode-acp from `49e68cc` or later, install it where Orca launches it from, start a new Orca chat and trigger a question with AskUserQuestion. The running bridge was built from `07d1152`, so nothing changes until then.
**Expected:** Each question shows the agent's options plus an Other entry with a "Type your answer" box, and Skip still works. A typed answer makes the agent act on the typed text. A listed option answers as before. Plan approval shows only Approve. The dialog matches README section 6.
**Why human:** Needs a reinstalled binary, a live Orca session and a live model call, which the batch rules forbid the agents.

This is the `<human-check>` the plan attached to task 2, harvested as the workflow requires. It closes ledger entry 30.

### 2. Multi-select and typed-only answers in the live session

**Test:** On the same build, answer a multiSelect question with one or two listed options plus text typed for Other, then answer another question with typed text only.
**Expected:** The agent receives the picked labels followed by the typed text, joined with commas, and the typed text alone for the other question.
**Why human:** Real-time client behaviour; replayed against Orca's presentation code, never run live.

### Non-Blocking Findings

| # | Finding | Severity | Suggested owner |
|---|---------|----------|-----------------|
| N1 | "No blank answer is ever sent" holds for every typed-text path. A client sending an empty-string pick (`qN:""` or `[""]`) still gets an empty-string entry, exactly as at `07d1152`. Orca's presentation refuses blank typed text and only emits listed consts, so it cannot send one for a choice question. The ZCode broker drops it at source and in the shipped bundles. The executor disclosed this; it is outside the Other feature | Warning, not a gap | Coordinator: accept as out of scope, or schedule a follow-up |
| N2 | By the plan's own rule, malformed client input on an ordinary ask now differs from base: an array sent for a single-select question yields its first element only, and an empty array yields no entry instead of a blank. Orca sends a string for a `type: string` field, so this is not reachable from Orca | Info | None |
| N3 | Typed text made only of a zero-width space passes as non-blank. This matches the JS `trim` the native form uses | Info | None |
| N4 | The free-text arm passes a whitespace-only answer through (`{"answer":"   "}`), unchanged from base; the broker trims and drops it | Info | None |
| N5 | The summary's "Notes for the Coordinator" carry two unlabelled third-party side claims ("Orca never sends one"; MCP free-text fields as a sentinel option). Its broker blank-drop item is labelled inferred but is verified in the shipped bundle | Info | Coordinator, if the summary is edited |
| N6 | The `verify.key-links` verb reports both plan links as unverified because it only matches the target path as text. Manual checks show both wired | Info | None |
| N7 | The marker const `other` cannot collide with an agent option only because ZCode refuses an agent-listed "other" label. The plan declares this precondition and I verified it at source and in the bundle; the bridge has no defence of its own | Info | Optional hardening |

### Gaps Summary

**No gaps found.** All seven truths, three artifacts and two links are verified. The item goal is achieved in the codebase: the Other option is emitted for every ordinary ask, its typed answer maps back, plan approval, MCP elicitation and the free-text arm are unchanged, and the written answer holds under re-check.

The status is `human_needed` and not `passed` because the outcome the goal names, Orca rendering the entry, has not been observed live. The evidence for it is source, Orca's own test, the installed build and an execution of Orca's presentation code outside Orca. The running bridge binary predates the fix.

### Verification Metadata

**Verification approach:** Goal-backward from the item goal and the plan's `must_haves`
**Must-haves source:** PLAN frontmatter (7 truths, 3 artifacts, 2 key links; no prohibitions)
**Automated checks:** all passed; no failed check
**Human checks required:** 2
**Verifier writes:** this file only

---
_Verified: 2026-11-28T12:19:27Z_
_Verifier: Claude (gsd-verifier)_

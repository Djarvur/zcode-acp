---
phase: 261128-cwv
plan: "01"
subsystem: acp-bridge
tags: [acp, elicitation, ask-user-question, other-choice, typed-answer, golang]

# Dependency graph
requires:
  - phase: 05
    provides: the ask-the-user bridge (DecodeUserInputAsk / BuildElicitationRequest / MapElicitationOutcome) and its interact responder carry
  - phase: 261127-v5d
    provides: the params schema.interaction discriminator that separates ordinary asks from plan approval
provides:
  - the automatic Other choice (const "other", title "Other") after the agent's options on every question of an ordinary ask
  - the qN_other plain-string text companion per question, never required
  - typed-answer resolution for single- and multi-select questions, including typed text that arrives without the marker
  - regression locks for the non-ordinary-ask scope (plan approval, MCP elicitation) in both directions
affects: [interact responder, Orca ask-the-user dialog, any future elicitation wire-shape change]

actuals:
  tokens: 12680    # chars/4 over the realized diff (07d1152..49e68cc, 50719 chars over six files)
  tasks: 2
  commits: 5       # measured: git rev-list --count 07d1152..HEAD
plan_head_before: 07d11528a8d351ac7d3a68ace68f64161038c070
plan_head_after: 49e68cccd67ccb587832e0cebc72b29d0f0fb56b

tech-stack:
  added: []
  patterns:
    - 'Ordinary asks alone carry the automatic free-text choice: offersOtherChoice (empty params schema.interaction) gates both the emitted form and the typed-answer resolution'
    - 'Wire-shape locks ride the marshalled JSON (formSchemaJSON), not the Go structs, because the client parses the bytes'

key-files:
  created: []
  modified:
    - internal/acpport/userinput.go
    - internal/acpport/userinput_internal_test.go
    - README.md

key-decisions:
  - 'The Other choice is scoped by the absence of the params schema.interaction discriminator, never by the tool name, so plan approval stays allow-only-approve and MCP elicitation answers stay inside the declared enum'
  - 'The marker string is never an answer and blank typed text never becomes one; the typed text is trimmed and placed as plain data'
  - 'Typed text without the marker counts only when nothing was picked; a picked single-select option outranks leftover text, the rule the client card applies'
  - 'A question whose qN key is absent is answered from its typed text for ordinary asks only; every other ask never reads the companion'
  - 'No internal/interact change: acceptAnswer already nests the answer map under content.answers and the responder logs id keys only'

patterns-established:
  - 'Ordinary ask wire shape: choice list ends with the Other choice and each question has a qN_other plain-string companion, nothing required'
  - 'Answer rule: typed text replaces the marker, multi-select joins with ", ", an empty resolution leaves the question without an entry'

requirements-completed: []

coverage:
  - id: D1
    description: 'Ordinary ask: the emitted form JSON ends each question choice list with the Other choice and carries a qN_other plain-string companion; no required key'
    verification:
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestBuildElicitationRequestOtherChoice'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestBuildElicitationRequest'
        status: pass
    human_judgment: false
  - id: D2
    description: 'Single-select: a typed answer maps back under the question text, a listed option maps back verbatim, the marker alone or with blank text leaves no entry'
    verification:
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcomeOtherAnswer'
        status: pass
    human_judgment: false
  - id: D3
    description: 'Multi-select typed answers and typed text without the marker, including a question whose qN key is absent'
    verification:
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcomeOtherAnswerMultiSelect'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcomeTypedTextWithoutMarker'
        status: pass
    human_judgment: false
  - id: D4
    description: 'Plan approval, MCP elicitation, the free-text arm, decline and cancel are unchanged in both directions'
    verification:
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestBuildElicitationRequestPlanApproval'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcomePlanApproval'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestBuildElicitationRequestFreeText'
        status: pass
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestMapElicitationOutcome'
        status: pass
    human_judgment: false
  - id: D5
    description: 'Composed decode, build, client accept and map path carries a typed answer end to end'
    verification:
      - kind: unit
        ref: 'internal/acpport/userinput_internal_test.go#TestUserInputAskerTypedAnswerRoundTrip'
        status: pass
    human_judgment: false
  - id: D6
    description: 'README section 6 lists the automatic Other choice with its free-text answer, and that paragraph is the only README change'
    verification:
      - kind: other
        ref: "sed -n '/^### 6\\. Ask-the-user dialogs/,/^### 7\\./p' README.md | grep -v '^#' | grep -c 'Other' (2) and git diff 07d1152 -- README.md hunk count (1)"
        status: pass
    human_judgment: false
  - id: D7
    description: 'The live Orca window draws the Other entry and a typed answer reaches the agent in a real session'
    verification: []
    human_judgment: true
    rationale: 'By the batch rules the executor may not restart or reinstall Orca, replace the installed bridge binary, or make live model calls. Every link is read from source at Orca v1.4.280 and the bridge side is unit-locked, but the live rendering and the round trip through a real session were never run.'

# Metrics
duration: 38min
completed: 2026-11-28
status: complete
---

# Quick Task 261128-cwv: Add the automatic Other choice to the ask-the-user form

**The automatic Other choice was missing from the form zcode-acp builds for an ordinary AskUserQuestion and had never been there since the bridge landed; it is now emitted on every ordinary ask (a trailing `other` choice beside a `qN_other` text companion) and the typed answer maps back to the agent, with plan approval and MCP elicitation unchanged.**

## Answer

### In plain words

**The Other option was missing.** Before this item the form zcode-acp built for an ordinary AskUserQuestion carried only the agent's own options, so the dialog showed the agent's options and Skip and nothing else, and a user of the ACP client had no way to answer with free text.

It had never been present. The bridge file has exactly two commits before this item (`050cfcd`, the bridge landing; `07d1152`, the plan-approval carry) and neither contains an Other choice or a text companion. The three fixes the task names did not remove it: two of them touch no file under `internal/acpport/`, and the third changed only the plan-approval option identity.

**Two reasons it was missing:**

1. **The bridge emitted no companion.** `BuildElicitationRequest` emitted only the `q1..qn` choice properties and nothing beside them.
2. **Orca shows its typed Other answer only for a question that carries `freeTextQuestionId`.** Its ACP form presentation sets that flag only for a field with no choices, a field with a text companion property (`<key>_other`), or a dialect that asked for write-ins. The omp card zcode-acp runs as never asks for write-ins, so Orca rendered the agent's options alone. Orca also refuses a typed answer for a question without that flag, so before this item a user could not answer with free text at all.

**Why both halves had to change.** `MapElicitationOutcome` read only `q1..qn`. Typed text arriving in a `qN_other` key would have produced an accept with an empty answer map, which the ZCode broker treats as the explicit auto-continue: the user's words would have vanished silently.

**What makes it present now:**

- **Emit side.** For an ordinary ask (no params `schema.interaction`) each question's choice list ends with the enum option const `other` under the title `Other`, and each question gains a sibling property `qN_other`: a plain string with no enum, oneOf or format. Nothing is listed in `required`, so every question stays skippable. Orca then hides the listed `other` choice, shows its own typed-answer box, and replies `qN = "other"` (the picked values plus `"other"` for a multi-select question) together with `qN_other = <typed text>`. A client without that convention still renders a labelled Other option beside a labelled text field.
- **Map side.** The typed text, trimmed, replaces the marker; a multi-select answer joins the picked labels and the typed text with `", "`; the marker alone or with blank text leaves the question with no entry; typed text that arrives without the marker counts only when nothing was picked. Plan approval, MCP elicitation and the no-questions free-text arm are unchanged.

**What is still not proven: the live Orca window.** Every link between the bridge and the agent is read from source at Orca v1.4.280 and locked by tests on the bridge side, but no live run was made, by the batch rules. The user-run check below closes it (`.planning/WINDOWS.md` entry 30).

### Evidence

Every third-party claim below is labelled. `verified` means the executor confirmed it on 2026-11-28 from the cited source. `inferred` states what remains unchecked.

**The bridge (first party)**

- verified — At `07d1152` the bridge emitted no Other choice and no companion: `internal/acpport/userinput.go` read in full at that commit, and the Task 1 RED run failed on `q1 oneOf = 2 entries` (`.planning/tdd/261128-cwv-task1-red.json`).
- verified — It was never present before this item: `git log -S'_other'` and `git log -S'otherChoiceConst'` name only `7171364` for that file, and neither earlier revision (`050cfcd`, `07d1152`) contains the string "other" in any case.
- verified — The three named fixes did not remove it: `81527f0` (261124-tj2) touches only `internal/interact/dedupe.go` and its internal test, `5dc1621` (261125-0vv) touches only three files under `internal/acpfront/`, and `07d1152` (261127-v5d) changed plan-approval option identity (`git show --stat`).
- verified — What is emitted now: the marshalled JSON of the built request dumped for each ask kind. The ordinary single-select form ends `q1.oneOf` with `{"const":"other","description":"Type your own answer","title":"Other"}` and carries `q1_other` as `{"type":"string","title":"Other answer",...}` with no `required` key; the multi-select form ends `q1.items.anyOf` the same way; plan approval, MCP elicitation and the free-text arm are unchanged in shape.
- verified — The typed text is never logged: `handleUserInput` logs method, request id and id key only, and `acceptAnswer` nests the answer map under `content.answers` unchanged (`internal/interact/responder.go`).

**Orca (third party).** The local `main` clone sits on another commit, so each file was compared by blob against the release commit through the GitHub API; identical blobs were read locally, the rest at the release commit.

- verified — Tag `v1.4.280` points at commit `16dc39cfb7b` "release: v1.4.280" (committer date 2026-11-27T11:00:04Z). GitHub API.
- verified — The question card offers a typed Other answer only when the question carries `freeTextQuestionId`: `src/shared/native-chat/input/questions/structured-agent-question-card.ts:37` (`allowOther` follows `freeTextQuestionId`). Blob identical to the release commit.
- verified — For an ACP form elicitation Orca sets `freeTextQuestionId` only for a field with no choices, a text companion, or a dialect that asked for write-ins: `src/main/acp/requests/acp-form-elicitation.ts:172`. A text companion is a string property with no enum, oneOf or format that is not required (`:114-123`), and a choice field listing the const `other` pairs with `<key>_other` (`:126-135`); the listed `other` choice is hidden from the options (`:80`). Blob identical to the release commit.
- verified — Orca's reply carries `other` plus the typed text: `acp-form-elicitation.ts:225-241`, and Orca's own test `acp-form-elicitation.test.ts:10-72` ("Droid 1.17.2 AskUser: every question is required, lists an "other" choice and has a text companion") expects `question_2: ['option_1', 'other']` with `question_2_other: 'Teal'` and `question_3: 'other'` with `question_3_other: 'Navy'`. Blobs identical to the release commit. These reply shapes are the rows of the mapping tables.
- verified — Orca rejects typed text for a question without `freeTextQuestionId`: `src/shared/agent-session/requests/prompts/agent-session-question-answer.ts:201-205`, answered as -32602 "Question answer does not match the offered questions" at `acp-form-elicitation.ts:211-213`. Blob identical to the release commit.
- verified — Only the Devin dialect asks for write-ins: `src/main/acp/acp-dialects/devin-dialect.ts:25` is the only `writeIns` call site under `src/main/acp` at the release commit (every non-test file searched). The omp card declares only the form capability (`omp-dialect.ts:161`) and never calls the presentation, so its form elicitations take the generic path at `src/main/acp/requests/acp-timeline-requests.ts:114`. Read at the release commit.
- verified — The card sends typed text only when the typed answer is the chosen selection, and picking an option deselects typed text: `src/renderer/src/components/native-chat/prompts/NativeChatQuestionCard.tsx:101-105,160` at the release commit. The installed renderer bundle was not read.
- verified — The companion logic came with PR #46963 "fix(droid): show AskUser questions in chat and fit each question on one card", merged 2026-11-22T14:51:22Z, before the release commit. GitHub pull-request record. The v1.4.280 release notes (published 2026-11-27T11:33:37Z) do not mention that PR by number or title.
- verified, local evidence only — The running Orca build still carries the gate. `/home/nil/Applications/Orca.AppImage`, mounted at `/tmp/.mount_Orca.ALDIHHm`, holds `"version":"1.4.280"` in `app.asar`; its main chunk `native-chat-edit-patch-files-kuiHLOu2.js` contains the suffix table `` `__other`,`_custom`,`_other` ``, the gate `!c||a||d?{freeTextQuestionId:f}:{}` and the refusal text. This proves the gate exists in the installed build; it can never prove absence.
- verified, supporting only — The repository capture `experiments/captures/v022-ask-dialog.png` (commit `b0d03fe`, a VM GUI pass of the v0.22.0 bridge) shows the dialog with the two agent options and Skip and no Other entry. It is an older build, so it only agrees with the source.
- verified — No Orca documentation describes this gate: a repository code search for "elicitation" finds no documentation of it (the one documentation hit is a bug-reproduction README about another agent's forms). The claims above therefore rest on the official source at the release tag, the pull-request record and the installed build; the sources do not disagree.
- inferred — That the live Orca window draws the Other entry and passes a typed answer through to the agent in a real session. Unchecked: any live run (batch rules). Closes with the user-run check below.
- inferred — That the Orca build in use when the fix lands still carries the companion logic. True for 1.4.280, which is running now; later builds were not inspected.

**ZCode (third party).** Read in the local `zcode-src` clone at `a60ba6a7` (v3.17.1) and by read-only literal counts in the shipped runtime bundles.

- verified — The AskUserQuestion contract promises an automatic Other choice and refuses an agent-listed one: `apps/zcode-cli/packages/contracts/src/tools/ask-user-question.ts:62` ("There should be no 'Other' option, that will be provided automatically.") and `:82-86` (a label equal to "other", trimmed and case-insensitive, is refused with "Do not include an Other option; clients provide it automatically"), and `core/src/tool/handlers/ask-user-question.ts:25`. Each shipped runtime bundle (3.17.1 and 3.17.2 `agent/zcode.cjs`) carries both literals. On an ordinary ask the const is the label, so the marker const `other` can never collide with an agent option.
- verified — The native ZCode form sends the typed text in place of the "Other" label and joins with `", "`: `apps/zcode-cli/packages/tui/src/app-question-state.ts:324-354`. Not looked up inside the shipped bundle; it is the rule `resolveTypedSelection` mirrors.
- verified — The broker accepts any non-blank string as a question answer with no option-membership check, and keeps an empty answers object as the explicit auto-continue success: `bootstrap/src/zcode-protocol/interaction-broker.ts:597-651`. The shipped bundles contain `normalizeAskUserQuestionResponseContent`.
- verified at source, inferred in the bundle — The broker also drops a blank answer on the way in: `normalizeAnswerValue` trims a string and yields nothing for a blank (`interaction-broker.ts:766-780`). The plan had this half inferred; the source lines were read today, the shipped-bundle search was not repeated. Nothing in the fix leans on it.
- verified — The AskUserQuestion input schema refuses a blank answer before the tool runs: `ask-user-question.ts:163-172`; "Blank answer is not allowed for question" appears once in each shipped runtime bundle.
- verified — MCP elicitation shares the channel with `schema.interaction = "mcp_elicitation"` and tool name `McpElicitation`, builds enum options with label `enumNames[index] ?? value`, and copies the answer string into the result without enum validation: `bootstrap/src/zcode-protocol-v4/mcp-elicitation.ts:10-11,67-103,121-151`; "mcp_elicitation" appears four times in each shipped bundle. This is why MCP asks gain no Other choice.

**The ACP specification**

- verified — The ACP elicitation specification defines no built-in Other or free-text choice: https://agentclientprotocol.com/protocol/v1/elicitation.md, fetched 2026-11-28 (7997 bytes). The only case-insensitive "other" match is the word "another" on line 114; line 101 reads "Form schemas are flat objects whose properties use the supported primitive and enum schemas."

**What the executor observed**

- verified — The genuine RED of Task 1 is `TestBuildElicitationRequestOtherChoice` (target) with `TestMapElicitationOutcomeOtherAnswer` and the four count assertions moved to the new wire.
- verified — The genuine RED of Task 2 is `TestMapElicitationOutcomeOtherAnswerMultiSelect` (target, six rows) and `TestMapElicitationOutcomeTypedTextWithoutMarker` (its missing-`q1` row only). `TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks`, `TestUserInputAskerTypedAnswerRoundTrip` and `TestBuildElicitationRequestFreeText` passed at RED as the plan anticipated; no RED evidence is claimed for them. `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks`, the guard the coordinator added, passed at RED and after GREEN.

## Performance

- **Duration:** 38 min
- **Started:** 2026-11-28T11:04:28Z
- **Completed:** 2026-11-28T11:42:07Z (verification and evidence)
- **Tasks:** 2
- **Files modified:** 3 (plus three TDD evidence files)

## Accomplishments

- An ordinary AskUserQuestion now renders with the automatic Other choice: the emitted form ends every question's choice list with the `other` choice and carries a `qN_other` plain-string companion, with nothing required.
- A typed answer returns to the agent under the question text for both select kinds; a listed option is unchanged; the marker alone or with blank text leaves the question unanswered.
- Typed text without the marker is handled, including a question whose `qN` key is absent; a picked single-select option outranks leftover text.
- Plan approval, MCP elicitation, the free-text arm, decline and cancel behave exactly as before and are each locked by a test in both directions.
- README section 6 lists the Other choice and its free-text answer; that paragraph is the only README change.

## Task Commits

Each task was committed atomically, in TDD order (RED, GREEN, RED, GREEN, docs):

1. **Task 1 RED: failing tests for the ask-form Other choice** — `961d215` (test; with `.planning/tdd/261128-cwv-task1-red.json`)
2. **Task 1 GREEN: add the Other choice to the ask form elicitation** — `7171364` (feat)
3. **Task 2 RED: failing tests for multi-select typed answers and the Other scope guards** — `cadec7a` (test; with `.planning/tdd/261128-cwv-task2-red.json` and `261128-cwv-task2-red-verbose.txt`)
4. **Task 2 GREEN: carry multi-select typed answers through the ask bridge** — `fd7bb62` (feat)
5. **Task 2 docs: describe the ask dialog's Other choice** — `49e68cc` (docs)

_Branch `fix/acp-orca-ask-models-commands-resume`, cut from `07d1152`. PLAN.md, this SUMMARY.md and the modified `.planning/WINDOWS.md` are left uncommitted for the coordinator._

## Files Created/Modified

- `internal/acpport/userinput.go` — constants `otherChoiceConst`, `otherChoiceTitle`, `otherCompanionSuffix`; `offersOtherChoice`, `questionOptions`, `otherCompanionProperty` (emit side); `typedAnswerFor`, `resolveTypedSelection`, `setResolvedAnswer`, `setStringAnswer` (map side); the loop head and multi-select arm of `MapElicitationOutcome`; refreshed header and function comments.
- `internal/acpport/userinput_internal_test.go` — JSON wire-shape helpers (`formSchemaJSON` and friends), the mapping tables, the scope guards, the composed round trip, and the count assertions moved to the new wire.
- `README.md` — section 6 (Ask-the-user dialogs), one paragraph.
- `.planning/tdd/261128-cwv-task1-red.json`, `261128-cwv-task2-red.json`, `261128-cwv-task2-red-verbose.txt` — RED evidence.

## TDD Gate Compliance

| Task | Gate | Commit | Evidence |
|------|------|--------|----------|
| 1 | RED | `961d215` (`test(261128-cwv): ...`) | `.planning/tdd/261128-cwv-task1-red.json` — `RED_EVIDENCE_OK`, reason `target_test_failed`, target `TestBuildElicitationRequestOtherChoice` |
| 1 | GREEN | `7171364` (`feat(261128-cwv): ...`) | focused command, both packages under `-race` and lint green |
| 1 | REFACTOR | — | none |
| 2 | RED | `cadec7a` (`test(261128-cwv): ...`) | `.planning/tdd/261128-cwv-task2-red.json` — `RED_EVIDENCE_OK`, reason `target_test_failed`, target `TestMapElicitationOutcomeOtherAnswerMultiSelect` |
| 2 | GREEN | `fd7bb62` (`feat(261128-cwv): ...`) | focused command, both packages under `-race`, lint, `go build ./...` and both README gates green |
| 2 | REFACTOR | — | none |

**Task 1 RED semantic assessment.** The package compiled and loaded; the target failed on the planned wire-shape assertion (`q1 oneOf = 2 entries`, no Other choice). `TestMapElicitationOutcomeOtherAnswer` answered `"other"` for the marker with typed text and for the marker with blank or missing text (the marker leaked through). `TestBuildElicitationRequest` saw 2 properties instead of 4 and `TestUserInputAskerPlanApprovalRoundTrip` failed only on its ordinary subtest, both on the two-entry list — the plan moves these two count assertions to the new wire. The plan-approval, free-text, decline/cancel and decode assertions stayed green. No build, fixture, syntax or unrelated failure.

**Task 2 RED semantic assessment.** The captured output holds exactly two failing tests. The target failed on all six rows (the marker or the picked labels leaking through, or no entry where typed text was expected). `TestMapElicitationOutcomeTypedTextWithoutMarker` failed only on its missing-`q1` row. The three planned passing tests passed at RED, as did the coordinator-added guard (verbose run). No RED evidence is claimed for the passing tests.

## Commands and Gates

All commands were run on the committed tree (`49e68cc`).

- Task 1 `<automated>`: `go test -race -count=1 -run '^(TestBuildElicitationRequestOtherChoice|TestMapElicitationOutcomeOtherAnswer|TestBuildElicitationRequest|TestBuildElicitationRequestFreeText|TestBuildElicitationRequestPlanApproval|TestMapElicitationOutcome|TestMapElicitationOutcomePlanApproval|TestDecodeUserInputAsk|TestUserInputAskerPlanApprovalRoundTrip)$' ./internal/acpport && go test -race -count=1 ./internal/acpport ./internal/interact && golangci-lint run ./internal/acpport/...` — exit 0; `ok` twice, `0 issues.` Run end to end twice: before its GREEN commit (which served as the tracer feedback gate's re-run) and on the final committed tree.
- Task 2 `<automated>`: `go test -race -count=1 -run '^(TestMapElicitationOutcomeOtherAnswerMultiSelect|TestMapElicitationOutcomeTypedTextWithoutMarker|TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks|TestUserInputAskerTypedAnswerRoundTrip|TestBuildElicitationRequestFreeText)$' ./internal/acpport && go test -race -count=1 ./internal/acpport ./internal/interact && golangci-lint run ./internal/acpport/... && go build ./... && test "$(sed -n '/^### 6\. Ask-the-user dialogs/,/^### 7\./p' README.md | grep -v '^#' | grep -c 'Other')" -ge 1 && D=$(git diff 07d1152 -- README.md) && test "$(printf '%s\n' "$D" | grep -c '^@@')" -eq 1` — exit 0. Docs gates: section 6 mentions of Other = 2 (expected at least 1); README hunks against `07d1152` = 1 (expected exactly 1).
- `go test -race -count=1 -run '^TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks$' -v ./internal/acpport` — all four subtests pass before the GREEN edit (`261128-cwv-task2-red-verbose.txt`) and after it.
- `gsd-tools check tdd-red-evidence .planning/tdd/261128-cwv-task1-red.json --raw` and `... 261128-cwv-task2-red.json --raw` — both `RED_EVIDENCE_OK`, `report_errors: []`.
- Beyond the plan: `go vet ./...` — exit 0. `go test -race -count=1 ./internal/acpfront ./internal/zcode/fake ./internal/interact ./cmd/zcode-acp` — all four `ok` (the packages on the composed ask path; the end-to-end test counts the elicitation and asserts the decline path).
- `git diff --stat 07d1152 HEAD` — among production and test files only `internal/acpport/userinput.go` and `internal/acpport/userinput_internal_test.go`, plus `README.md` and the three evidence files.
- **Guard mutation check** (temporary, restored, never committed): with the `offersOtherChoice` check omitted from the loop head, `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks` fails exactly as the plan-checker warning predicted — plan approval answered `approve`, the MCP enum answered `red` — and it is the only test in the package that catches the mutant.
- **Length gate, measured** (temporary, restored): `BuildElicitationRequest` with the Other wiring written inline fails `funlen` (70 > 60) and `lll`, so its helper extraction is required. `MapElicitationOutcome` with the two Task 2 edits written inline trips only `lll`, so no extraction was needed there and the existing non-ordinary statements stay in place.

## Decisions Made

- The single-select arm resolves through `setStringAnswer` and the two Task 2 sites are written inline in `MapElicitationOutcome`. The plan allows each; the split follows the measured lint gate above.
- A non-string companion is read as blank, so a marker beside a malformed companion leaves the question unanswered.
- The bridge does not log, parse or interpret the typed text; it is trimmed and placed as one string value under the question text.

## Deviations from Plan

### Documented by the coordinator

**1. [Rule 2 - Missing critical test] Lock for the non-ordinary-ask skip guard**
- **Found during:** Task 2 (plan-checker warning `must_haves_derivation`: the guard had no planned test).
- **Issue:** Task 2 Step 2 (a) keeps the rule that a question whose `qN` key is absent is skipped for every non-ordinary ask, but no planned test locked it. Omitted or inverted, a plan-approval ask carrying only `q1_other: "approve"` would be answered `"approve"`, and an MCP enum field could be answered with text outside its enum, with every planned test still green.
- **Fix:** `TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks` in `internal/acpport/userinput_internal_test.go`, reusing the plan's fixtures (`planApprovalAsk`, the new `elicitMcpParams`). It passed at RED and after GREEN; the mutation check shows it is the only test that catches an omitted guard. The production change is exactly as the plan prescribes.
- **Committed in:** `cadec7a`.

### Added by the executor

**2. [Rule 2 - Missing critical test] Two further rows in that guard and two companion checks**
- **Issue:** The multi-select arm is edited in Task 2, but no test exercised its non-ordinary path, and the multi-select companion was locked only by a property count.
- **Fix:** The guard also holds "a pick beside typed text" rows for MCP elicitation (single-select and multi-select: the pick alone is the answer), and `assertSingleSelect` / `assertMultiSelect` also check the `qN_other` property is the string variant.
- **Committed in:** `cadec7a` (rows), `961d215` (companion checks).

**3. [Rule 3 - Blocking evidence] A verbose RED run for the passing tests**
- **Issue:** The plan's focused command prints nothing for passing tests, so "passed at RED" — required for the guard and stated by the plan for two tests — had no evidence.
- **Fix:** `.planning/tdd/261128-cwv-task2-red-verbose.txt`: the focused command with `-v`, plus the guard test. The plan's RED record is unchanged.
- **Committed in:** `cadec7a`.

---

**Total deviations:** 3 (1 documented by the coordinator, 2 added by the executor). No production change deviates from the plan.

## Issues Encountered

- The first Task 1 RED record was taken before one line was wrapped for `lll`; the run was repeated against the final RED file and re-recorded so the line numbers match the commit.
- An early assumption that the two Task 2 edits would need helper extraction was wrong: measured, the inline form fits the complexity and length gates. The code follows the measurement.

## Known Stubs

None.

## Threat Flags

None. No file adds network, auth, file-access or schema surface beyond the plan's threat model. The two `mitigate` dispositions hold: the typed text is trimmed data that is never logged and never lets the marker or a blank through, and `offersOtherChoice` keeps plan approval and MCP elicitation on their exact enum, now locked on the map side as well.

## User Setup Required

None — no external service configuration required.

## Human Check (user-run; not performed by the executor)

With a rebuilt `zcode-acp` installed where Orca launches it from, start a new Orca chat and trigger a question with AskUserQuestion. Expected on Orca 1.4.280: each question shows the agent's options plus an extra Other entry with a "Type your answer" box; typing an answer and submitting makes the agent act on the typed text. This is the one link no test can close (`.planning/WINDOWS.md` entry 30, open).

## Notes for the Coordinator (outside this item)

- `.planning/WINDOWS.md` was modified through `gsd-tools windows append` and left uncommitted: entry 30 (`unrun-verify`, open — the live check above) and entry 31 (`deviation`, fixed by `cadec7a`).
- Plan ledger path: the Orca file cited as `src/main/acp/acp-timeline-requests.ts` is `src/main/acp/requests/acp-timeline-requests.ts`.
- MCP enum with `enumNames` (verified at source on both sides, never reproduced on the wire): the bridge gives MCP elicitation the label identity, and ZCode builds the label as `enumNames[index] ?? value` and copies the raw answer into the result, so the MCP server would receive the label rather than the value.
- MCP free-text fields still render as a single sentinel option through this bridge (`__zcode_free_text__`, "Type your answer").
- Scope of "no blank answer": it covers typed text and the marker. A client sending an empty-string pick still gets an empty-string entry, exactly as at `07d1152`; Orca never sends one. Left unchanged as pre-existing and outside the plan.

## Self-Check: PASSED

- Files verified: `internal/acpport/userinput.go`, `internal/acpport/userinput_internal_test.go`, `README.md`, `.planning/tdd/261128-cwv-task1-red.json`, `.planning/tdd/261128-cwv-task2-red.json`, `.planning/tdd/261128-cwv-task2-red-verbose.txt`, `261128-cwv-SUMMARY.md`
- Commits verified: `961d215`, `7171364`, `cadec7a`, `fd7bb62`, `49e68cc`

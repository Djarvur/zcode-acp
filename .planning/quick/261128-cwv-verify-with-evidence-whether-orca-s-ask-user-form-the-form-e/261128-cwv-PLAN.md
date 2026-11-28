---
phase: 261128-cwv
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - internal/acpport/userinput.go
  - internal/acpport/userinput_internal_test.go
  - README.md
autonomous: true
must_haves:
  truths:
    - "For an ordinary ask (no params schema.interaction) the JSON of the emitted form elicitation ends each question's choice list — qN.oneOf for single-select, qN.items.anyOf for multi-select — with the enum option const \"other\" / title \"Other\" after the agent's own options, and carries one text companion property qN_other per question whose type is \"string\" and which has no enum, oneOf or format key."
    - "The emitted requestedSchema has no required key, so every question stays skippable in the client exactly as before."
    - "An accept whose content holds qN = \"other\" and qN_other = <typed text> produces Answers[<question text>] = the typed text for a single-select question, and the picked labels followed by the typed text joined with \", \" for a multi-select question."
    - "An accept holding a listed option still maps back under the question text verbatim; the marker string never becomes an answer; a marker with blank or missing typed text leaves that question with no answer entry, and no blank answer is ever sent."
    - "Typed text that arrives without the marker counts only when nothing outranks it: for an ordinary ask a question whose qN key is absent is answered with its non-blank typed text for either select kind and left without an entry when that text is blank; a picked single-select option outranks leftover typed text; on a multi-select question the typed text follows the picked labels. Plan approval and MCP elicitation still skip a question whose qN key is absent."
    - "Plan approval (schema.interaction = plan_approval), MCP elicitation (schema.interaction = mcp_elicitation) and the no-questions free-text arm are unchanged: no Other choice and no companion property."
    - "internal/interact is untouched and its suite stays green: acceptAnswer already nests the answer map under content.answers, which the ZCode broker reads, and the broker accepts any non-blank string as a question answer."
  artifacts:
    - path: internal/acpport/userinput.go
      provides: The Other enum option and qN_other companion in BuildElicitationRequest for ordinary asks, and the typed-answer resolution in MapElicitationOutcome for both select kinds.
    - path: internal/acpport/userinput_internal_test.go
      provides: JSON-level wire-shape locks, the typed-answer mapping tables for single- and multi-select, the guards for non-ordinary asks, and the composed asker round trip.
    - path: README.md
      provides: Section 6 (Ask-the-user dialogs) listing the automatic Other choice with its free-text answer — that one paragraph only.
  key_links:
    - from: internal/acpport/userinput.go
      to: internal/interact/responder.go
      via: "BuildElicitationRequest emits the JSON properties the Orca client's form presentation keys on for its typed answer (a listed other const beside a qN_other text companion); the typed text returns as content qN = other plus qN_other, MapElicitationOutcome resolves it into Answers, and handleUserInput -> acceptAnswer nests that map under content.answers unchanged."
    - from: internal/acpport/userinput_internal_test.go
      to: internal/acpport/userinput.go
      via: "The tests marshal the built request to JSON and assert on the shape Orca parses, and a fake ElicitationSender drives the composed NewUserInputAsker so the emitted form and the mapped answer are asserted on one path."
---

<objective>
Add the automatic Other choice (a free-text answer) to the ask-user form that
zcode-acp builds for an ordinary AskUserQuestion, and make the typed answer
survive the way back to the backend, with regression tests.

**Verdict at planning time (2026-11-28): the Other option is MISSING.** It is
not already present, so this plan changes behaviour; the tasks below are the
change, not only a proof. Observed state: repo HEAD 07d1152 on branch
fix/acp-orca-ask-models-commands-resume; running Orca 1.4.280.

- It was never present. internal/acpport/userinput.go has two commits in its
  whole history (050cfcd, the bridge landing; 07d1152, the plan-approval carry)
  and no companion property or other choice has ever been in it.
- The three fixes the task names did not remove it. 261127-v5d (07d1152)
  changed plan-approval option identity in this file. The commits recorded for
  261124-tj2 (81527f0) and 261125-0vv (5dc1621) touch no file under
  internal/acpport/.
- Why it is missing, emit side: BuildElicitationRequest emits only the
  q1..qn choice properties. Orca shows its typed Other answer for a form
  question only when that question carries freeTextQuestionId, and its ACP
  form presentation sets that only for a field with no choices, a field with a
  text companion property, or a dialect that asked for write-ins. The omp card
  zcode-acp runs as asked for none, so Orca renders the agent's options alone
  (experiments/captures/v022-ask-dialog.png shows exactly two options and Skip).
- Why it must be fixed on both sides: MapElicitationOutcome reads only
  q1..qn. If a client sent typed text in qN_other today, the outcome would be
  an accept with an empty answer map, which the ZCode broker treats as the
  explicit auto-continue success — the user's words would vanish silently.
- What already works: the broker accepts any non-blank string as a question's
  answer and never checks option membership; the native ZCode form itself sends
  the typed text in place of the "Other" label. So no responder or backend
  change is needed, only the elicitation wire shape and its inverse mapping.

Purpose: give the user of an ACP client the same free-text escape the native
ZCode question form has, without the agent having to list an Other option.

Output: the Other wiring in internal/acpport/userinput.go, its regression
tests in internal/acpport/userinput_internal_test.go, the matching
description of the dialog in README.md section 6, and a written
evidence-backed answer in the SUMMARY.
</objective>

<context>
Design decisions:

- Wire shape = the shape Orca's own test names as the typed-answer contract
  (its comment attributes it to Droid's AskUser). Each question's choice list
  gains a trailing enum option const "other" / title "Other", and each
  question gets a sibling text property named qN_other: type "string" with no
  enum, oneOf or format. Neither is listed in required. Orca then hides the
  listed "other" choice, shows its own typed-answer box, and replies qN =
  "other" (single-select) or the picked values plus "other" (multi-select),
  together with qN_other = the typed text. A client without that convention
  still renders a labelled "Other" option beside a labelled text field.
- Scope: the Other choice is added only when params carry no
  schema.interaction discriminator — exactly the ordinary AskUserQuestion. The
  broker sends that request with schema { toolName } only. Every
  discriminator-bearing ask keeps its exact enum: plan approval must stay
  allow-only-"approve", and MCP elicitation must not gain an Other choice
  because the broker forwards MCP answers without enum validation (a typed
  answer would reach the MCP server as an out-of-enum value).
- Answer rule, mirroring the native ZCode form (typed text replaces the
  "Other" label; multi-select joins with ", "): start from the strings the
  client put under qN, in order; each element equal to "other" becomes the
  typed text when that text is non-blank and disappears otherwise; when the
  typed text is non-blank and no marker was present it is appended for a
  multi-select question, while for a single-select question it is used only
  when nothing was picked (a picked option outranks leftover typed text, the
  same rule the Orca card applies when the user picks an option after typing).
  Nothing picked includes an absent qN key: for an ordinary ask,
  MapElicitationOutcome stops skipping a question whose qN key is absent once
  its companion text is non-blank, and resolves that question with an empty
  picked list (Task 2's loop-head edit). The skip stays for blank text and for
  every non-ordinary ask. Single-select answers take the first resolved
  element; multi-select answers join the resolved elements with ", "; an empty
  resolved list leaves the question with no entry.
- Blank and missing typed text mean the question is unanswered. The marker
  string is never an answer and a blank answer is never sent. (The backend
  refuses a blank at the handler schema and drops blanks in the broker — two
  ledger entries below. The bridge leans on neither: it simply never writes a
  blank entry.)
- Both halves land together. A companion without the inverse mapping turns a
  typed answer into an empty accept.
- No change in internal/interact: handleUserInput -> acceptAnswer already
  nests the answer map under content.answers.
- The wire-shape decision is reversible: it is additive, no migration, no
  published contract breaks, and reverting restores the previous shape.

Evidence ledger (every third-party behaviour this plan relies on):

- verified — Orca's question card offers a typed Other answer for a question
  only when the question carries freeTextQuestionId. Source:
  stablyai/orca src/shared/native-chat/input/questions/structured-agent-question-card.ts:37,
  read at commit 16dc39cfb7b (release v1.4.280, 2026-11-27) through the GitHub
  API and identical in the local clone.
- verified — For an ACP form elicitation Orca sets freeTextQuestionId only
  when the field has no choices, has a text companion, or the dialect asked
  for write-ins. Source: src/main/acp/requests/acp-form-elicitation.ts:172 at
  the same commit (file identical in the local clone). The running build
  carries the same gate: main chunk
  resources/app.asar.unpacked/out/main/chunks/native-chat-edit-patch-files-kuiHLOu2.js
  inside the mounted Orca 1.4.280 AppImage contains the suffix table
  __other, _custom, _other and the gate on choices / other key / write-in.
- verified — The text companion is a string property named key_other,
  key__other or key_custom with no enum, oneOf or format, not listed in
  required; a choice field that lists the const "other" pairs with key_other
  even when required. Source: same file, lines 14-16 and 114-147.
- verified — Only the Devin dialect asks for write-ins; the omp card does not,
  and uses the generic form presentation without write-ins. Source:
  src/main/acp/acp-dialects/devin-dialect.ts:25,
  src/main/acp/acp-dialects/omp-dialect.ts:161 (form capability only),
  src/main/acp/requests/acp-timeline-requests.ts:114, all at 16dc39cfb7b; a
  code search at that commit lists no omp caller of the form presentation. In
  the running build the single writeIns call site sits beside the Devin
  literal.
- verified — Orca's reply for a typed answer carries key = "other" (or the
  picked values plus "other") and key_other = the typed text. Source:
  acp-form-elicitation.ts:214-242 and Orca's own test
  src/main/acp/requests/acp-form-elicitation.test.ts:10-72 ("Droid 1.17.2
  AskUser: ... lists an 'other' choice and has a text companion").
- verified — Orca rejects an answer that carries typed text for a question
  without freeTextQuestionId (-32602, "Question answer does not match the
  offered questions"), so today a user cannot answer with free text at all.
  Source: src/shared/agent-session/requests/prompts/agent-session-question-answer.ts:200-212
  at 16dc39cfb7b (identical in the local clone).
- verified — The Orca card sends typed text only when the typed answer is the
  chosen selection, and picking an option deselects typed text. Source:
  src/renderer/src/components/native-chat/prompts/NativeChatQuestionCard.tsx:95,101-105,160
  at 16dc39cfb7b (the installed renderer bundle itself was not read).
- verified — The companion logic was introduced by upstream PR #46963
  "fix(droid): show AskUser questions in chat and fit each question on one
  card", merged 2026-11-22T14:51:22Z; the installed build (2026-11-27)
  postdates it. Source: GitHub pull-request record and the local clone
  history. The repo capture EXP-ORCASRC-01 (2026-11-19) predates it and says
  nothing about it — not a disagreement, only older.
- verified — The ZCode AskUserQuestion contract promises an automatic Other
  choice and refuses an agent-listed one. Source: zai-org/ZCode
  apps/zcode-cli/packages/contracts/src/tools/ask-user-question.ts (line 62
  "no 'Other' option, that will be provided automatically"; the refusal message
  "Do not include an Other option; clients provide it automatically" at line 82
  in the v3.17.1 clone and line 88 on current upstream main), and
  apps/zcode-cli/packages/core/src/tool/handlers/ask-user-question.ts:25.
  The shipped backend bundle resources/glm/zcode.cjs (2026-11-22 build)
  contains both literals.
- verified — The native ZCode form sends the typed text in place of the
  "Other" label, multi-select joined with ", ". Source:
  apps/zcode-cli/packages/tui/src/app-question-state.ts:310-355 (v3.17.1
  clone). Not looked up inside the shipped bundle.
- verified — The broker accepts any non-blank string as a question answer with
  no option-membership check, and keeps an empty answers object as the
  explicit auto-continue success. Source:
  apps/zcode-cli/packages/bootstrap/src/zcode-protocol/interaction-broker.ts:597-651,766-780,
  byte-identical in the v3.17.1 and 3.17.2 trees; the shipped bundle contains
  normalizeAskUserQuestionResponseContent.
- verified — The AskUserQuestion input schema refuses a blank answer before
  the tool runs ("Blank answer is not allowed for question: ..."). Sources:
  zcode-src apps/zcode-cli/packages/contracts/src/tools/ask-user-question.ts:163-172,
  read in the local v3.17.1 clone (a60ba6a7); and the shipped runtime bundles
  $HOME/.zcode/runtime/releases/3.17.1/agent/zcode.cjs and
  $HOME/.zcode/runtime/releases/3.17.2/agent/zcode.cjs, which each carry that
  literal once (read-only count, 2026-11-28).
- inferred — That the broker also drops a blank answer on the way in:
  normalizeAnswerValue trims each string, yields nothing for a blank, and
  drops blank array elements. Source: interaction-broker.ts:766-781, called
  at line 638 inside normalizeAskUserQuestionAnswers, read in the same clone.
  Unchecked: a code-shape search for that function in the two shipped runtime
  bundles found no match, so this half rests on the source tree alone.
  Nothing in the plan leans on it — the bridge never writes a blank entry,
  and the handler refusal above already covers a blank.
- verified — MCP elicitation shares interaction/requestUserInput with
  schema.interaction = "mcp_elicitation", turns enum fields into single-select
  questions whose options carry value = the enum value and label =
  enumNames[index] when the server declared names, else the value itself, and
  forwards answers without enum validation. Source:
  interaction-broker.ts:250-339 and
  apps/zcode-cli/packages/bootstrap/src/zcode-protocol-v4/mcp-elicitation.ts:11,67-103,121-151
  (the label default at line 93), all read in the local v3.17.1 clone; the
  shipped runtime bundles 3.17.1 and 3.17.2 each contain mcp_elicitation (4
  occurrences) and the sentinel label "Type your answer" (2 occurrences). The
  Task 2 guard fixture uses value = label, so it does not depend on the
  enumNames case.
- inferred — Side observation for the coordinator, outside this item: an MCP
  enum declared with enumNames looks like it would be answered with its label
  rather than its value. The bridge gives mcp_elicitation the label identity
  (internal/acpport/userinput.go:278-284 and 292-295 — first-party, read in
  full) and ZCode copies the answer string into the elicitation result
  unchanged (mcp-elicitation.ts:121-151, the default branch at line 143).
  Unchecked: never reproduced on the wire or against the shipped bundle.
- verified — The ACP elicitation specification defines no built-in Other or
  free-text choice. Source: https://agentclientprotocol.com/protocol/v1/elicitation.md,
  raw text fetched 2026-11-28: the only case-insensitive "other" match is an
  unrelated sentence on line 114; line 101 reads "Form schemas are flat objects
  whose properties use the supported primitive and enum schemas."
- verified — Orca's real form presentation turns the planned JSON into a
  typed-answer question and returns the typed text. While planning, a scratch
  script outside both repositories imported acpFormElicitationPresentation from
  the local clone (the file verified identical to the installed commit) and
  called it with hand-built params. Today's shape gives freeTextQuestionId null
  and rejects a typed answer with "Question answer does not match the offered
  questions". The planned single-select shape gives freeTextQuestionId "q1",
  shows only the agent's two options, stays skippable, and replies
  {q1: "other", q1_other: "Use Redis instead"} to a typed answer and
  {q1: "Exit manager"} to a pick. The planned multi-select shape replies
  {q1: ["docs", "other"], q1_other: ...} to a pick plus typed text and
  {q1: ["other"], q1_other: ...} to typed text alone. The plan-approval shape
  gives freeTextQuestionId null. Every reply shape equals the mapping tables in
  the tasks.
- inferred — That the live Orca window draws the Other entry and passes a typed
  answer through to the agent. The renderer wiring is source-verified
  (allowOther follows freeTextQuestionId; the card sends other only for the
  chosen typed answer) but no live run was made, by the batch rules. The human
  check at the end closes it.
- inferred — That the Orca build in use when the fix lands still carries the
  companion logic. True for 1.4.280; an update was pending on 2026-11-28 and
  was not inspected.

Constraints: no new dependencies; SDK types stay inside internal/acpport;
keep the free-text (no-questions) arm, decline and cancel exactly as they
are; the strict golangci-lint gate (default: all, 0 issues at 07d1152) must
pass — hoist repeated test literals into the shared const block (goconst),
split growing test functions into helpers (gocyclo), keep blank lines before
returns (nlreturn), keep lines under 120 columns, and extract small helpers
if BuildElicitationRequest or MapElicitationOutcome reach a length or
complexity limit.
</context>

<source_coverage>
- GOAL (item description): "verify with evidence whether the Other option is
  now shown" — answered MISSING with the evidence ledger in context;
  "if still missing, add it so Orca renders it" — Task 1 (wire shape);
  "with regression tests" — Tasks 1 and 2; "deliver a written evidence-backed
  answer" — the ledger in context and the SUMMARY requirement under output.
- REQ: none (quick task; no ROADMAP requirement IDs).
- RESEARCH (pre-established, not re-run): the coordinator pointers hold — the
  bridge is internal/acpport/userinput.go with its tests in
  userinput_internal_test.go; internal/interact/responder.go and dedupe.go
  need no change; the cmd/zcode-acp end-to-end tests count elicitation
  requests and assert the decline path, so they are unaffected.
- CONTEXT (batch rules): no Orca, app-server or zcode-acp process is touched;
  no live model call; planning wrote only this file.
- EXCLUDED: a sync of docs/protocol/app-server-dialect.md (its SHIPPED bridge
  note) and docs/protocol/acp-client-dialect.md — a separate doc change, as
  261127-v5d did, because a new Orca behaviour claim there needs its own
  capture; any change to plan approval or to MCP elicitation (outside the
  item's "ordinary AskUserQuestion" scope — noted for the coordinator: MCP
  free-text fields still render as a single sentinel option through this
  bridge, and an enum declared with enumNames looks like it is answered with
  its label, see the inferred ledger entry); changes in internal/interact or
  cmd; a live Orca run by the executor.
- NOT excluded — README.md section 6 (Ask-the-user dialogs): the dialog it
  describes changes, so Task 2 updates that one paragraph, in client-neutral
  words that describe the emitted form. Every other README paragraph stays
  untouched (the sibling items 261128-cww, 261128-cwx and 261128-cwy edit the
  troubleshooting entry, section 5 and the Session restoration paragraph after
  this item).
</source_coverage>

<tasks>

<task type="tracer" tdd="true">
  <name>Task 1: Add the Other choice to the ask form for one ordinary single-select question, both directions</name>
  <precondition>The bridge still matches the state this plan was written against: `git diff --quiet 07d1152 -- internal/acpport/userinput.go internal/acpport/userinput_internal_test.go` exits 0 (nothing under those two files changed since planning). If it does not, stop — the verdict above is stale and the item needs re-planning, not a second implementation.</precondition>
  <reversibility rating="reversible">Additive wire shape on the elicitation the bridge itself emits and reads back; reverting the commit restores the previous shape with no migration.</reversibility>
  <files>internal/acpport/userinput.go, internal/acpport/userinput_internal_test.go</files>
  <behavior>
    - Build, ordinary single-select ask (decoded from elicitOrdinaryParams): the JSON under form.requestedSchema has properties.q1.oneOf with three entries — const "Verify 1", const "Exit manager", then const "other" with title "Other" — and a properties.q1_other whose type is "string" and which has no enum, oneOf or format key; the schema has no key required.
    - Map, typed answer: accept content q1 "other" and q1_other "Use Redis instead" gives Action accept and Answers["Which phase?"] == "Use Redis instead".
    - Map, listed option: accept content q1 "Exit manager" alone gives Answers["Which phase?"] == "Exit manager", as before.
    - Map, no usable text: q1 "other" with q1_other blank, and q1 "other" alone, each give Action accept and no entry for "Which phase?".
    - Because opts is shared, the multi-select build also gains the trailing Other entry and its companion in this task; its mapping is Task 2.
    - resolveTypedSelection is written with the whole answer rule from context, but in this task its nothing-picked single-select case cannot be reached: MapElicitationOutcome still skips a question whose qN key is absent, so the single-select arm always receives exactly one picked string. Task 2's loop-head edit opens that case and TestMapElicitationOutcomeTypedTextWithoutMarker locks it; no test in this task claims it.
    - Plan approval, the no-questions free-text arm, and decline/cancel keep every existing assertion unchanged.
  </behavior>
  <action>
    Step 1 (RED) — in internal/acpport/userinput_internal_test.go. Add to the
    shared const block: elicitOtherConst ("other"), elicitOtherTitle
    ("Other"), elicitOtherSuffix ("_other"), elicitTypedAnswer ("Use Redis
    instead"). Add a helper formSchemaJSON that takes t and an
    acp.CreateElicitationRequest, marshals it with encoding/json,
    unmarshals into map[string]any and returns the form.requestedSchema map,
    failing the test when the form or the schema is absent: the assertions
    ride the JSON Orca parses, not the Go structs. Add
    TestBuildElicitationRequestOtherChoice: decode elicitOrdinaryParams,
    build, and assert on that JSON — properties.q1.oneOf has three entries
    whose const values are "Verify 1", "Exit manager" and then
    elicitOtherConst with title elicitOtherTitle; properties.q1_other exists
    with type "string" and carries none of the keys enum, oneOf, format; the
    schema map has no key required. Add TestMapElicitationOutcomeOtherAnswer,
    a table over the same decoded ask; each row builds an
    acp.CreateElicitationResponse with Accept{Action: elicitAccept, Content}
    and asserts Action plus the answer under elicitPhaseQ: q1 "other" with
    q1_other elicitTypedAnswer gives elicitTypedAnswer; q1 "Exit manager"
    alone gives "Exit manager"; q1 "other" with q1_other "  " gives no entry
    for the question; q1 "other" alone gives no entry. Update the four
    existing count assertions to the new wire: assertSingleSelect wants three
    oneOf entries whose third const and title are both the Other choice;
    assertMultiSelect wants three anyOf entries with the same trailing entry;
    TestBuildElicitationRequest wants four properties (two questions and two
    companions); assertOrdinaryRoundTrip wants three oneOf entries. Leave
    every plan-approval, free-text and decline/cancel assertion untouched.
    Run the focused command: it must compile and fail on the planned
    assertions, with TestBuildElicitationRequestOtherChoice as the named
    target. Record the run exactly as the TDD gate requires under
    .planning/tdd/261128-cwv-task1-red.json, require RED_EVIDENCE_OK, and
    confirm the failing lines are the planned ones (a two-entry oneOf, the
    missing companion, the marker leaking through or the answer missing).
    Commit the test file as test(261128-cwv): add failing tests for the
    ask-form Other choice.
    Step 2 (GREEN) — in internal/acpport/userinput.go. Add unexported
    constants otherChoiceConst ("other"), otherChoiceTitle ("Other") and
    otherCompanionSuffix ("_other"), each with a doc comment naming it the ACP
    form convention the Orca question card keys on for its typed answer. Add
    offersOtherChoice(interaction string) bool, true only when interaction is
    empty, documented as: the automatic free-text choice belongs to the
    ordinary AskUserQuestion contract (the ZCode tool tells the agent not to
    list an Other option because clients provide it); every
    discriminator-bearing ask keeps its exact enum, because plan approval must
    stay allow-only-approve and MCP elicitation answers must stay inside the
    server's declared values (the broker forwards them without validation). In
    BuildElicitationRequest, when offersOtherChoice(ask.Interaction) holds:
    append to opts, after the agent's options, an acp.EnumOption with Const
    otherChoiceConst, Title otherChoiceTitle and the description "Type your own
    answer" — opts is shared by the single-select OneOf arm and the
    multi-select anyOf arm, so one append covers both; and after the question's
    property is assigned add props[key+otherCompanionSuffix] as the String
    variant carrying only Title "Other answer" and Description "Type your own
    answer here if you choose Other." (no OneOf, Enum or Format). Emit no
    required array. Add typedAnswerFor(content map[string]acp.ElicitationContentValue,
    key string) string: the trimmed String variant of
    content[key+otherCompanionSuffix], else empty. Add the pure helper
    resolveTypedSelection(q UserInputQuestion, picked []string, typed string)
    []string implementing the answer rule from context: walk picked in order
    and append each element to the result, except that an element equal to
    otherChoiceConst contributes the typed text when that text is non-empty
    and contributes nothing otherwise; then, when the typed text is non-empty
    and picked held no marker, append it for a multi-select question, and for
    a single-select question append it only when the result is still empty
    (that nothing-picked case cannot be reached in this task — the behavior
    block says why — and Task 2's loop-head edit opens it). In
    MapElicitationOutcome touch only the single-select arm (v.String): for
    ordinary asks, pass that one string as picked together with
    typedAnswerFor(resp.Accept.Content, elicitKey(i)), write
    answers[q.Question] from the first resolved element and leave no entry
    when the list is empty; for every other ask keep answerSelection exactly
    as it is. Leave the multi-select arm, the free-text arm, decline and
    cancel untouched in this task. Refresh the file header comment to state
    the Other wiring and its scope. Format, run the focused command, both
    packages under -race, and golangci-lint on the package. Commit as
    feat(261128-cwv): add the Other choice to the ask form elicitation.
  </action>
  <verify>
    <automated>go test -race -count=1 -run '^(TestBuildElicitationRequestOtherChoice|TestMapElicitationOutcomeOtherAnswer|TestBuildElicitationRequest|TestBuildElicitationRequestFreeText|TestBuildElicitationRequestPlanApproval|TestMapElicitationOutcome|TestMapElicitationOutcomePlanApproval|TestDecodeUserInputAsk|TestUserInputAskerPlanApprovalRoundTrip)$' ./internal/acpport && go test -race -count=1 ./internal/acpport ./internal/interact && golangci-lint run ./internal/acpport/...</automated>
  </verify>
  <done>For an ordinary single-select ask the emitted JSON carries the trailing Other choice in q1.oneOf and the q1_other text companion with no required key; a typed answer comes back under the question text, a listed option is unchanged, and the marker alone or with blank text leaves the question unanswered. Plan approval, the free-text arm and decline/cancel are untouched, and both packages pass under -race with a clean lint.</done>
</task>

<task type="auto" tdd="true">
  <name>Task 2: Carry multi-select typed answers and typed text without a marker, lock the scope guards and the composed round trip, describe the dialog, write the answer</name>
  <files>internal/acpport/userinput.go, internal/acpport/userinput_internal_test.go, README.md</files>
  <behavior>
    - Map, multi-select (one ordinary question "Which extras?" with options lint and docs): q1 ["lint","docs","other"] with q1_other "tests too" gives "lint, docs, tests too"; q1 ["other"] with q1_other "tests too" gives "tests too"; q1 ["lint"] with q1_other "tests too" gives "lint, tests too"; q1 ["lint","other"] with q1_other "" gives "lint"; q1 ["other"] with q1_other " " gives no entry; no q1 key with q1_other "tests too" gives "tests too". All six rows fail before this task's GREEN edits.
    - Map, typed text with no marker, single-select: no q1 key with q1_other "Use Redis instead" gives "Use Redis instead" (fails before this task's loop-head edit); no q1 key with q1_other "  " gives no entry (true already); q1 "Exit manager" together with q1_other "leftover text" gives "Exit manager" (true already after Task 1).
    - Guards: the plan-approval form has exactly the one property q1 whose oneOf holds exactly the one option const "approve"; an ask with schema.interaction "mcp_elicitation" and two enum options whose value equals its label has exactly the one property q1 whose oneOf consts are exactly blue and green; the no-questions free-text arm still has exactly the one property answer. All true already.
    - Composed path: decoding elicitOrdinaryParams and driving NewUserInputAsker with a sender that accepts q1 "other" plus q1_other "Use Redis instead" records a request whose JSON carries the trailing Other choice and the companion, and returns Action accept with Answers["Which phase?"] == "Use Redis instead". True already after Task 1.
    - README section 6 (Ask-the-user dialogs) lists the automatic Other choice with its free-text answer, and no other README paragraph changes.
  </behavior>
  <action>
    Step 1 (RED) — in internal/acpport/userinput_internal_test.go. Add
    constants for the new literals (elicitExtraLint "lint", elicitExtraDocs
    "docs", elicitTypedExtra "tests too") and the fixture elicitMcpParams: a
    params body with requestId "req-mcp", sessionId elicitSession, toolName
    "McpElicitation", schema {"interaction": "mcp_elicitation", "toolName":
    "McpElicitation"}, and one question "Favourite colour?" with the options
    {"value":"blue","label":"blue"} and {"value":"green","label":"green"} —
    value = label on purpose, the shape an MCP enum declared without
    enumNames arrives in (the label defaults to the value). The bridge gives
    every interaction except plan approval the label identity (optionIdentity,
    internal/acpport/userinput.go:278-284), so a value/label split would emit
    the consts "Blue" and "Green" and an assertion of blue and green could
    never pass; with value = label the guard says nothing about the identity
    rule. Add TestMapElicitationOutcomeOtherAnswerMultiSelect: a table over a
    literal ordinary ask whose one question is elicitExtrasQ with MultiSelect
    true and the options lint and docs (property q1); each row is a subtest
    that accepts with Action elicitAccept and asserts the answer under
    elicitExtrasQ exactly as the behavior block lists — the "other" plus blank
    row asserts that no entry exists, and the last row sends no q1 key at all.
    This table is the genuine RED of the task: after Task 1 the multi-select
    arm still passes its elements through unchanged, and a missing q1 is still
    skipped. Add
    TestMapElicitationOutcomeTypedTextWithoutMarker over the ordinary ask
    decoded from elicitOrdinaryParams with the three single-select rows from
    the behavior block as subtests. It is genuine RED as well: its first row
    fails because MapElicitationOutcome still skips a question whose qN key is
    absent — the presence check at the top of the loop continues before either
    arm can read the companion (internal/acpport/userinput.go:236-239 at
    07d1152), so typed text alone never reaches resolveTypedSelection — while
    its other two rows pass already. Add
    TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks with two subtests
    reading the JSON through formSchemaJSON: plan approval (planApprovalAsk)
    has exactly the one property q1 whose oneOf holds exactly the one option
    with const elicitApproveValue; the ask decoded from elicitMcpParams has
    exactly the one property q1 whose oneOf consts are exactly blue and green.
    Both are regression guards and pass already: neither form carries an Other
    choice or a companion at 07d1152, and this plan changes neither build. Add
    TestUserInputAskerTypedAnswerRoundTrip: decode elicitOrdinaryParams, drive
    NewUserInputAsker with a sender that records the request and accepts with
    q1 "other" and q1_other elicitTypedAnswer (add a small sender helper taking
    the content map, or extend captureAcceptor without changing its existing
    callers), then assert on the recorded request's JSON the trailing Other
    choice in q1.oneOf and the q1_other companion, and on the outcome Action
    accept with Answers[elicitPhaseQ] equal to elicitTypedAnswer; it passes
    already, because Task 1 delivered both the shape and the single-select
    mapping. Use t.Helper for any assertion helper. Run the focused command;
    record the run under .planning/tdd/261128-cwv-task2-red.json with
    targetTest TestMapElicitationOutcomeOtherAnswerMultiSelect and require
    RED_EVIDENCE_OK. Confirm the captured output holds exactly two failing
    tests — that one and TestMapElicitationOutcomeTypedTextWithoutMarker, on
    its missing-q1 row — each on a planned assertion (the marker or the picked
    labels leaking through, or no entry where typed text is expected), and no
    failure for the two passing tests. Commit as test(261128-cwv): add failing
    tests for multi-select typed answers and the Other scope guards.
    Step 2 (GREEN) — in internal/acpport/userinput.go, two edits, both inside
    MapElicitationOutcome. (a) The loop head: today a question whose qN key is
    absent is skipped before either arm runs. For ordinary asks only, stop
    skipping it once typedAnswerFor(resp.Accept.Content, elicitKey(i)) is
    non-blank, and resolve it with an empty picked list — the question is then
    answered with the typed text for either select kind, because nothing picked
    outranks it — writing the entry the way the arms do (first resolved element
    for a single-select question, the joined elements for a multi-select one)
    and leaving no entry when the resolved list is empty. Keep the skip when
    the typed text is blank, and keep it for every non-ordinary ask, whose
    companion is never read. A question whose qN key is present keeps the
    existing variant routing (array arm, then string arm) exactly as it is.
    (b) The multi-select arm (v.StringArray): for ordinary asks build picked
    from the array's elements, run the same resolveTypedSelection with
    typedAnswerFor, and write answers[q.Question] as the resolved elements
    joined with ", ", leaving no entry when the list is empty; for every other
    ask keep the existing per-element answerSelection normalization and the
    join exactly as they are. These two edits are the only production edits
    of this task: leave BuildElicitationRequest, offersOtherChoice,
    optionIdentity, answerSelection, the single-select arm, the free-text arm,
    decline and cancel as they are.
    Step 3 — in README.md, section "6. Ask-the-user dialogs", edit that one
    paragraph and nothing else in the file: in the sentence listing what the
    dialog shows, add "an automatic Other choice with a free-text field"
    between the labeled options and Skip, and in the next sentence say that
    the answer is a picked option or the text typed for Other. Describe the
    form the bridge emits, in client-neutral words: no claim about how Orca
    draws the entry, which stays in the SUMMARY's labelled ledger until the
    user-run check closes it. Leave the troubleshooting entry, section 5 and
    the Session restoration paragraph alone — the sibling items 261128-cww,
    261128-cwx and 261128-cwy edit those after this one. Then format; run the
    focused command, both packages under -race, golangci-lint on the package
    and go build ./...; commit the Go change as feat(261128-cwv): carry
    multi-select typed answers through the ask bridge and the README paragraph
    as docs(261128-cwv): describe the ask dialog's Other choice. Then write
    the SUMMARY with the written answer described under output, stating that
    TestMapElicitationOutcomeOtherAnswerMultiSelect and
    TestMapElicitationOutcomeTypedTextWithoutMarker were the genuine RED of
    this task and that TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks
    and TestUserInputAskerTypedAnswerRoundTrip passed at RED as this plan
    anticipated — no RED evidence is claimed for those two.
  </action>
  <verify>
    <automated>go test -race -count=1 -run '^(TestMapElicitationOutcomeOtherAnswerMultiSelect|TestMapElicitationOutcomeTypedTextWithoutMarker|TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks|TestUserInputAskerTypedAnswerRoundTrip|TestBuildElicitationRequestFreeText)$' ./internal/acpport && go test -race -count=1 ./internal/acpport ./internal/interact && golangci-lint run ./internal/acpport/... && go build ./... && test "$(sed -n '/^### 6\. Ask-the-user dialogs/,/^### 7\./p' README.md | grep -v '^#' | grep -c 'Other')" -ge 1 && D=$(git diff 07d1152 -- README.md) && test "$(printf '%s\n' "$D" | grep -c '^@@')" -eq 1  # README gates, both measured at 07d1152 while planning: section 6 mentions of Other [HEAD=0 EXPECT>=1]; README.md hunks vs 07d1152 [HEAD=0 EXPECT==1]
    </automated>
    <human-check>User-run only; the executor must not perform it and it does not block this task. With a rebuilt zcode-acp installed where Orca launches it from, start a new Orca chat and trigger a question with AskUserQuestion. Expected on Orca 1.4.280: each question shows the agent's options plus an extra Other entry with a "Type your answer" box; typing an answer and submitting makes the agent act on the typed text. The executor must not restart, reconfigure or upgrade Orca and must not spend z.ai quota on live model calls.</human-check>
  </verify>
  <done>A typed answer on a multi-select question comes back as the picked labels followed by the typed text; typed text with no marker is handled, including a question whose qN key is absent (non-blank typed text answers it, blank leaves it with no entry); plan approval, MCP elicitation and the free-text arm are locked unchanged; the composed asker path carries a typed answer end to end; README section 6 lists the Other choice and its paragraph is the only README change; both packages pass under -race, lint is clean, the tree builds, and the SUMMARY opens with the evidence-backed answer and names the two genuine RED tests.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| ACP client → bridge | The elicitation accept content is client-controlled and now carries free text the user typed. |
| bridge → backend | The answer map is relayed into content.answers and merged into the AskUserQuestion tool input the model reads. |
| MCP server request → bridge → MCP server | MCP elicitation asks share the same channel; their enum answers must stay inside the server's declared values. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-261128-cwv-01 | Tampering | MapElicitationOutcome typed-answer resolution | medium | mitigate | Treat the typed text strictly as data: trim it and place it as one string value under the question text; never parse it, never log it (handleUserInput already logs id keys only). The marker string never becomes an answer and blank text never becomes an answer. A missing qN key is not an answer by itself: the question is resolved only when the companion text is non-blank, and only for ordinary asks. Locked by TestMapElicitationOutcomeOtherAnswer, TestMapElicitationOutcomeOtherAnswerMultiSelect and TestMapElicitationOutcomeTypedTextWithoutMarker. |
| T-261128-cwv-02 | Elevation of privilege | BuildElicitationRequest scope of the Other choice | medium | mitigate | Add the Other choice and its companion only when params carry no schema.interaction discriminator (offersOtherChoice), so plan approval stays allow-only-"approve" and MCP elicitation answers cannot carry out-of-enum text. Locked by TestBuildElicitationRequestNoOtherOutsideOrdinaryAsks and the unchanged TestBuildElicitationRequestPlanApproval. |
| T-261128-cwv-03 | Spoofing | Typed text reaching the model | low | accept | The typed text is first-party user input delivered through the user's own desktop client, with the same trust as a user prompt. |
| T-261128-cwv-SC | Tampering | Dependency installs | low | accept | No dependency or toolchain change in this plan; go.mod and the SDK pin are untouched. |
</threat_model>

<verification>
- Baseline at 07d1152, run while planning: the seven existing elicitation tests in internal/acpport pass, `go test -race -count=1 ./internal/acpport ./internal/interact` is green, and `golangci-lint run ./internal/acpport/...` reports 0 issues.
- After both tasks the two `<automated>` commands are green.
- `git diff --stat 07d1152` shows only internal/acpport/userinput.go and internal/acpport/userinput_internal_test.go among production and test files, plus README.md; `git diff 07d1152 -- README.md` is one hunk and it sits inside the section 6 paragraph (0 hunks at 07d1152).
- Read the two changed production functions once: the Other choice and companion are emitted only for asks without a discriminator; the marker is never an answer; a blank answer is never written; plan approval and MCP elicitation keep their exact enum.
- The SUMMARY opens with the written answer and labels every third-party claim it relies on as verified or inferred.
</verification>

<success_criteria>
- For an ordinary AskUserQuestion the form elicitation zcode-acp emits carries, per question, the trailing Other choice and the qN_other text companion in its JSON, which is what Orca's form presentation needs to show its typed Other answer.
- A typed answer returns to the backend as the answer under the question text for both single- and multi-select questions, and a listed option is unchanged. Typed text that arrives without the marker is used only when nothing was picked, and a blank never becomes an answer.
- README section 6 lists the automatic Other choice with its free-text answer, and no other README paragraph changed.
- Plan approval, MCP elicitation, the free-text arm, decline and cancel behave exactly as before, and each is locked by a test.
- No production file outside internal/acpport/userinput.go changes; both packages pass under -race and lint is clean.
- The written answer states that the Other option was missing before this plan, why, and what makes it present after, with every third-party claim labelled.
</success_criteria>

<output>
Create `.planning/quick/261128-cwv-verify-with-evidence-whether-orca-s-ask-user-form-the-form-e/261128-cwv-SUMMARY.md` when done.

Its first section must be titled `## Answer` and must state in plain words: the Other option was missing before this plan and had never been present since the bridge landed; what makes it present after (the emitted shape and its inverse mapping); and the two reasons it was missing (the bridge emitted no companion, and Orca shows its typed answer only for a field with a text companion or without choices). It then lists every third-party behaviour the fix relies on, each labelled `verified` with its source, or `inferred` with what remains unchecked — starting from the evidence ledger in this plan's context and adding anything the executor observed, including which RED tests were genuine and which passed at RED as anticipated.
</output>

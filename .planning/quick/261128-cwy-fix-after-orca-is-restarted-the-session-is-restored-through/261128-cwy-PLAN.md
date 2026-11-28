---
phase: 261128-cwy
plan: 01
type: tdd
wave: 2
depends_on: []
files_modified:
  - internal/acpfront/resumeauth_test.go
  - internal/acpfront/lifecycle.go
  - internal/acpfront/auth.go
  - internal/acpfront/authbudget_unix.go
  - internal/acpfront/authbudget_windows.go
  - docs/protocol/acp-client-dialect.md
  - README.md
autonomous: true
must_haves:
  truths:
    - A session restored in a fresh wrapper process runs the silent authenticate chain BEFORE the backend session/resume, exactly as session/new runs it before session/create; the back leg shows one provider/updateAccountConfig frame and one provider/refreshRegistry frame, both preceding the single session/resume frame.
    - After that resume the process reads the coding-plan auth mode, and a turn on the resumed session answers the backend's runtime-headers ask with headersApplied true and the cached PAT, with no mint beyond the chain's eager one.
    - "Parity invariant, green before and after the production call: on a scripted resume reply that lists the account catalog, the chat's model command is accepted with end_turn and exactly one session/setModel frame naming the resumed session and its model reaches the backend. It pins that the fix leaves the accepted model-command arm intact; that arm cannot fail when the fix is absent, because the fake's reply does not depend on authentication. The same test's last clause, that the next turn's credentials ask is served, is the fix-dependent half: without the fix the test fails there with the api-key-not-configured message."
    - "Contrast, green before and after the production call: it reproduces the logged shape. On a resume reply that binds no model, the chat's model command is refused with -32603 and data.details `No model selected.`; on a reply that binds a model but does not list the chat's own, it is refused with `Unknown ACP model: <provider>/<model>`; in both arms no session/setModel or session/send frame for the resumed session reaches the backend. The cure of the logged shape is inferred (C8, C9) and is the user's live check."
    - A silent chain that cannot start never fails the resume; the session still reattaches, reads no auth mode, and puts no authenticate traffic on the back leg.
    - "Every refusal arm of the resume still starts no chain: on a coding-plan front the empty-id, relative-cwd and closing rejections all leave the keyring-probe call count unchanged, and only the valid resume reaches the backend. Green before the production call; with it, a call placed before any gate fails this lock."
    - session/new is unchanged, and a front without auth machinery still resumes with exactly two backend requests, session/resume then session/subscribe, and zero replay.
    - The session_busy -32003 refusal, the bounded cancel grace, steer-after-cancel, stall recovery and orphan recovery locks stay green.
    - "Nothing in internal/acpport/agent.go or internal/turn/machine.go changes, and on an authenticated front the resumed session still receives exactly one catalog frame (261128-cwx): the chain's registry patch neither duplicates nor swallows it. Decided by a test on an auth-wired front; it needs 261128-cwx's emission, which has already landed on this branch, so this plan carries no batch dependency. Before that emission existed the test read zero frames."
  artifacts:
    - path: internal/acpfront/resumeauth_test.go
      provides: TestResumeRunsSilentAuthBeforeBackendResume, TestResumedCodingPlanSessionServesModelCommandAndCredentials, TestResumeSurvivesFailedSilentAuth, TestResumeRefusalsStartNoSilentAuth, TestResumedUnauthenticatedSnapshotRefusesModelCommand and TestResumedCodingPlanSessionEmitsOneCatalogFrame over the composed fake back leg with the production credentials responder
    - path: internal/acpfront/lifecycle.go
      provides: resumeSessionLocked calls ensureSilentAuth after the closing gate and before the backend session/resume; ResumeSession's doc comment names the silent authenticate
    - path: internal/acpfront/auth.go
      provides: ensureSilentAuth's doc comment names the resume path and the reason the client never authenticates a restored chat
    - path: internal/acpfront/authbudget_unix.go
      provides: the autoAuthBudget comment names both lifecycle paths
    - path: internal/acpfront/authbudget_windows.go
      provides: the same comment correction for the Windows budget
    - path: docs/protocol/acp-client-dialect.md
      provides: the restoration paragraph on the fresh process, the client's reactive authenticate, and the silent chain before the backend resume
    - path: README.md
      provides: one sentence in the Session restoration paragraph saying a restored chat silently authenticates before the backend resume
  key_links:
    - from: internal/acpfront/lifecycle.go
      to: internal/acpfront/auth.go
      via: resumeSessionLocked calls ensureSilentAuth before f.conn.Call with zcode.MethodSessionResume
    - from: internal/acpfront/resumeauth_test.go
      to: internal/acpfront/lifecycle.go
      via: newCodingPlanProbeFront composes the front over the scripted rules and the SDK client resumes sess_cpc1; the tests read the back-leg order, the auth mode, the decoded credentials answer, the keyring-probe call count and the refusal carriage
    - from: internal/acpfront/resumeauth_test.go
      to: internal/acpport/agent.go
      via: the same constructor already routes the front through acpport.NewAgent, so TestResumedCodingPlanSessionEmitsOneCatalogFrame reads the one catalog frame agentAdapter.ResumeSession emits (261128-cwx) after the chain-backed resume
    - from: internal/acpfront/lifecycle.go
      to: internal/acpport/agent.go
      via: agentAdapter.ResumeSession awaits the front's ResumeSession, then emits the command catalog once (261128-cwx)
    - from: docs/protocol/acp-client-dialect.md
      to: internal/acpfront/lifecycle.go
      via: the documented restoration behaviour is the call resumeSessionLocked makes
---

<objective>
Make a chat that Orca restores through `session/resume` able to continue: run the same silent authenticate chain before the backend resume that `session/new` already runs before `session/create`, so a restored chat is authenticated, its model command is accepted and its follow-up turn can present credentials.

Purpose: both triggers the user reported, an Orca restart and a cancelled prompt, end in the same state. The next prompt reaches a fresh wrapper process through `session/resume`, and at HEAD 07d1152 that path never authenticates.

Output: one production call in `resumeSessionLocked` (internal/acpfront/lifecycle.go), comment corrections in four files, one new regression test file with six tests, and two documentation updates. No change to internal/acpport/agent.go, internal/turn/machine.go, the cancel path, the turn machine, the adapter, or any dependency.

Not claimed: the cure for the one logged rejection on a personal api-key provider (journal row 9fb0489d, claim C10). The plan names it as an open gap in the acceptance step and in the SUMMARY instead of widening the production change.
</objective>

<coordinator_note date="2026-11-28">
The planner declared `depends_on: ["261128-cwx"]` for ordering only: the composition test (truth 9) needs that item's catalog emission. 261128-cwx has since executed — its commits c99d000, cdbad2e and 5f5ef9d are in HEAD — and its batch status is `human_needed` pending the user's live Orca check, which the batch's eligibility rule treats as not complete. The dependency's purpose is satisfied, so the batch manifest and this frontmatter now record `depends_on: []`, and this item is dispatched next. Nothing else in the plan changes.
</coordinator_note>

<execution_context>
@$HOME/.zcode/gsd-core/workflows/execute-plan.md
@$HOME/.zcode/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/PROJECT.md
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/acpfront/lifecycle.go
@internal/acpfront/auth.go
@internal/acpfront/silentauth_test.go
@internal/acpfront/codingplan_probe_test.go
@internal/acpfront/codingplan_cycle_test.go
@internal/acpfront/codingplan_catalogbinding_test.go
@docs/protocol/acp-client-dialect.md
@README.md
@.planning/quick/261128-cwx-regression-fix-orca-no-longer-shows-the-list-of-slash-comman/261128-cwx-PLAN.md

Read internal/acpfront/front.go only at three ranges: lines 352 to 450 (`NewSession`, where the silent chain already precedes the create), lines 962 to 1095 (`promptModelSlash` and `validateModelSlashSelector`, the model command and its two refusal arms) and lines 715 to 723 (the two pinned refusal strings). Read internal/acpfront/configoptions.go only at lines 334 to 371 (`buildModelOption`, which omits the model option when the snapshot binds no model or lists none).

## Verdict: one bug, two triggers

Both triggers put the next prompt on the same path, and the path is missing one step. `session/new` runs the silent authenticate chain before it asks the backend for a snapshot; `session/resume` asks without it.

| Trigger | What Orca does | What the next prompt meets |
|---|---|---|
| Orca restarted | Orca evicts the old provider process | a new wrapper process, `session/resume` |
| Current prompt cancelled (Stop) | Orca cancels, then ENDS the provider process | a new wrapper process, `session/resume` |

At HEAD 07d1152, in a fresh process:

1. `agentAdapter.ResumeSession` delegates to `Front.ResumeSession`. Validation passes, the backend `session/resume` succeeds, and `{}` is answered. Nothing is wrong with the handshake.
2. `resumeSessionLocked` records the reply's settings snapshot as the session's validation source. That reply comes from an app-server that has not been authenticated.
3. `ensureSilentAuth` has exactly one caller, `NewSession` (internal/acpfront/auth.go:727, called from front.go:375). Orca never calls `authenticate` here, because it only does so after a request fails with the auth-required error, and this wrapper never answers that error.
4. The process stays in `AuthModeNone`. Two things follow.
   - Orca sends the chat's model first as a hidden `/model <selector>` prompt. `promptModelSlash` validates it against the recorded snapshot and refuses it with -32603 and `data.details` of either `No model selected.` or `Unknown ACP model: <model>`. Orca then rejects the user's message and never sends it. This is the logged shape. Its wrapper half is reproduced on the fake wire by the contrast test `TestResumedUnauthenticatedSnapshotRefusesModelCommand`: a resume reply that cannot list the chat's model draws exactly these two texts. That a real unauthenticated app-server answers with such a reply is inferred (C8).
   - A turn on an account model gets its `interaction/requestProviderRuntimeHeaders` ask answered with a coded -32603, because the mode-aware source falls back to an unconfigured api-key source. This is the "does not run or stalls" shape; it is reproduced on the fake wire by the RED test below and was not logged.

The cancel path is not where the prompt gets stuck. `agentAdapter.Cancel` and `agentAdapter.Prompt` are pure delegations and hold no state; `Machine.Cancel`, the cancel grace and the stall watchdog are per-turn and `finishTurn` resets them. In every logged case the rejected prompt was answered 3.65 to 7.97 seconds after submission, by `promptModelSlash`, before any turn started; and Orca's trace records the provider exit right after each Stop, which Orca does only once the cancelled prompt has settled.

## Evidence from the user's sessions (2026-11-27 and 2026-11-28), read-only

Sources: Orca's trace log `~/.config/orca/logs/main.trace.ndjson` and `.1`, and Orca's journal `~/.config/orca/agent-session-domain.db`, table `journal_submission_attempts`, opened immutable and read-only. Only structural columns were read; no prompt text and no credential was printed.

- Thirteen chats started in that window had their first prompt accepted.
- Four prompts were rejected on the first send after the wrapper process was replaced, each with the same model as the last accepted prompt of the same chat:

| Submitted | Chat | Model | Last accepted | After | What the wrapper answered |
|---|---|---|---|---|---|
| 11-28 08:59:23 | 204ea6ed | account:zai-individual-coding-plan/GLM-5.4 | 02:11:28 | Stop, exit 02:12:01 | `No model selected.` |
| 11-28 09:05:12 | 9a32aff7 | account:zai-individual-coding-plan/GLM-5.4 | 09:01:49 | Orca restart | `No model selected.` |
| 11-28 09:06:39 | 9fb0489d | OpenCodeGo/deepseek-v4.1-flash | 11-27 22:58:47 | Orca restart | unknown-model refusal |
| 11-28 09:12:04 | aa01b568 | account:zai-individual-coding-plan/GLM-5.4 | 09:09:54 | Stop, exit 09:10:02 | `No model selected.` |

- Orca recorded the first three as `providerRejected` with reason `OMP didn't accept this message: No model selected.`, and the fourth as `modelUnavailable` with reason `OMP couldn't use OpenCodeGo/deepseek-v4.1-flash. Pick another model and send again.` `No model selected.` is the wrapper's own constant `noModelSelectedDetail` (front.go:722); the second is Orca's wording for the wrapper's `Unknown ACP model:` refusal.
- Coverage of the four rows. The three account-model rows (204ea6ed, 9a32aff7, aa01b568) are the shape this fix targets; their cure is inferred (C9). The personal-provider row (9fb0489d, `OpenCodeGo/deepseek-v4.1-flash`) is NOT established as covered (C10). The plan names that chat as an open gap in the acceptance step and in the SUMMARY, and the production change is not widened for it.
- A fifth rejection (11-27 22:21:46) followed a Stop but also switched to `OpenCodeGo/hungerg-free`, a model refused the same day in a brand-new chat; it is not counted.
- A sixth rejection (11-27 13:54:02) was the first prompt of a new chat on `OpenCodeGo/hungerg-free`; unrelated to both triggers.
- Every `agentSession.startup` in the window reached `ready`, resume handshakes included.
- Five `agentSession.provider-exit` rows carry `closeCause=user-stop` and `reason=closed by Orca`, each followed by a new startup.

## Third-party behaviour claims relied on

| # | Claim | Label | Sources |
|---|-------|-------|---------|
| C1 | A user Stop ends the agent process; the chat's next prompt runs in a new provider process | verified | Orca source clone at aa7e2b6f06b: `src/main/native-chat/agent-session-wire/operations/structured-agent-session-chat-stop.ts` (`endsSession: true`, `context.stopAgent(sessionId, { recorded: 'user-stop' })`, the log text `ending the agent process on Stop failed`); installed 1.4.280 chunk `structured-agent-session-host-assembly-Cu5vgS2s.js` carries that text; the user's trace shows the five exits |
| C2 | Orca calls `authenticate` only after a request fails with the auth-required error, never on its own | verified | ACP v1 specification, protocol/v1/authentication: "When an Agent requires authentication and the selected method uses the protocol-driven flow, the Client calls authenticate" and, after success, sessions are created "without receiving an auth_required error for authentication-gated requests"; Orca source clone `src/main/acp/protocol/acp-session-setup.ts` lines 100 to 126 (the call sits in the catch arm alone); installed 1.4.280 chunk `antigravity-chat-route-DP7u0C1q.js`, function `No`, same catch arm |
| C3 | Orca passes no request timeout for session setup | verified in the source clone only | clone `src/main/acp/protocol/acp-session-runtime.ts` (`this.call(method, params, schema, accepted)`, no timeout argument) and `acp-session-call.ts` (`timeoutMs: number | null = null`). Not read in the installed bundle |
| C4 | Orca applies the chat's model through a hidden `/model` prompt before the person's message, and a refused command rejects that message | verified | clone `src/main/acp/turns/acp-model-command.ts` (`applyAcpModelCommand` sends `command.text(value)` as a prompt; `AcpModelCommandRefusedError`), `acp-prompt-failure.ts` (`acpPromptRejection`), `acp-structured-turns.ts` (`agentFailed`); installed 1.4.280 chunk `agent-session-failure-words-B3JzmX85.js` carries both reason templates; the user's journal shows the rejections |
| C5 | At HEAD the resume path performs no authentication | verified | HEAD code: `ensureSilentAuth` at auth.go:727, one call site at front.go:375 (measured count 1 at 07d1152) |
| C6 | With no recorded mode the backend's credentials ask is answered with a coded -32603 under the coding-plan wiring | verified | HEAD code: `internal/hostsvc/headers_pat.go:87-95`, `internal/hostsvc/snapshot.go:497-508`, `cmd/zcode-acp/main.go:1005-1008`; reproduced on the fake wire (Task 1 RED output) |
| C7 | The backend builds the resume reply's `settings.model.available` from the process's provider list and `current` from the session's own selection; the resume params schema is strict and has no model field | verified in the ZCode source clone only | clone at a60ba6a7e5a0: `apps/zcode-cli/packages/bootstrap/src/zcode-protocol/session-mapper.ts` (`mapSessionSettings`), `server-operations.ts` (`resumeSession`, `activateSessionRuntime` with `model: undefined`), `packages/shared/src/zcode-protocol/index.ts` (`zcodeSessionResumeParamsSchema`). Not checked against the installed ZCode 4.0.0 bundle |
| C8 | The logged refusals come from the resumed session's snapshot, which an unauthenticated app-server filled | inferred; its wrapper half is verified by test | Wrapper half, verified: `promptModelSlash` validates only the recorded snapshot (front.go `latestSettings`), and `TestResumedUnauthenticatedSnapshotRefusesModelCommand` reproduces both logged texts on the fake wire. Reply half, inferred: rests on C4, C5, C7 and C13; the real `session/resume` reply was never captured (the dialect document records resume as not exercised live) |
| C9 | Running the chain before the resume puts the chat's model back into the snapshot for the account family | inferred | By the code's own contracts (auth.go:717-726 and auth.go:239-245: the chain materializes the account provider, so the next snapshot carries the account catalog), by parity with `session/new`, and by the backend-side reason in C13. Not observed live |
| C10 | The same holds for personal api-key providers such as the `OpenCodeGo` chats | inferred, and the source read leans against it | Not established. The chain pushes the account overlay only (snapshot.go:1-8), which replaces the fail-closed ACCOUNT layer (C13); personal providers sit in the personal config layer (C14), which that overlay does not touch. Unchecked: whether the chain's registry refresh changes what a resumed personal-provider session lists, and what that chat's real reply carried. Open gap |
| C11 | The wrapper's own stderr is not persisted on this machine | verified as a local observation | Zero `acpfront`, `acpport` or `turn:` lines in the trace files and the daemon log; the live bridge's stderr is a socket to Orca |
| C12 | Every first prompt after a process replacement was rejected and every first prompt of a new chat was accepted | verified as a local observation | Orca journal, 64 submissions since 2026-11-27: 4 unambiguous and 1 ambiguous of 5; 13 of 13 |
| C13 | In a fresh process the account layer starts fail-closed: every builtin provider whose access type is zhipu-account is published as not entitled until the first account facts arrive | verified in the ZCode source clone only | Clone at a60ba6a7e5a0: `packages/provider/src/sources.ts` (`createFailClosedAccountProviderConfigSnapshot`) and `packages/provider-node/src/provider-registry-runtime.ts` (the constructor defaults to the mutable account source; `start()` installs the `initial-fail-closed` overlay). Not checked against the installed ZCode 4.0.0 bundle, and not traced to the app-server's own startup. Not read: how the registry view renders a not-entitled provider, which is the unchecked link to "the reply binds no model" |
| C14 | Personal api-key providers come from the personal config layer, read when the registry starts, not from the account layer | verified in the ZCode source clone only | Clone at a60ba6a7e5a0: `packages/provider-node/src/provider-config-runtime.ts` (`ProviderConfigService` takes the builtin source and the personal repository built on `personalFilePath`; `start()` calls `configService.read()` before anything else), `packages/provider/src/sources.ts` (`ProviderConfigSnapshot.personalProviders`). Not checked against the installed bundle. This reading does not explain why the `OpenCodeGo` chat's reply did not list its own model |

## Verified planning facts

- All six tests were run in a scratch export of HEAD 07d1152 outside the repository, which was deleted afterwards. On unmodified sources the two target tests fail with exactly these messages:
  - `the silent authenticate chain did not run before the resume: 0 provider/updateAccountConfig frame(s) on the back leg (want exactly 1, preceding session/resume)`
  - `the turn's runtime-headers ask was answered with a coded error (-32603 "interaction/requestProviderRuntimeHeaders: api key not configured (set ZCODE_ACP_API_KEY or pass the api key at authenticate)") — the process never authenticated, so no PAT could be served`
- On those unmodified sources `TestResumeSurvivesFailedSilentAuth`, `TestResumeRefusalsStartNoSilentAuth` and both arms of `TestResumedUnauthenticatedSnapshotRefusesModelCommand` pass: they are parity invariants and stay green after the change. The contrast reproduces the logged texts byte for byte: `No model selected.` for the reply that binds no model, and `Unknown ACP model: OpenCodeGo/deepseek-v4.1-flash` for the reply that lists a sibling model only.
- `TestResumedCodingPlanSessionEmitsOneCatalogFrame` reads zero frames at 07d1152, because the resume catalog emission does not exist there. It passes with that emission present: the scratch runs below simulate it by capturing the id in `agentAdapter.ResumeSession` and calling `emitCommandCatalog` once, the change 261128-cwx prescribes. A duplicated emission makes the test fail with `the client collected 2 available_commands_update frame(s) for the resumed session, want exactly ONE`.
- With the one production call all six pass. `TestResumeRefusalsStartNoSilentAuth` fails under two wrong placements of that call: placed before every gate it reads `an empty-id or relative-cwd refusal started the silent authenticate chain: 2 keyring probe call(s), want 0`; placed before the closing gate alone it reads `a resume refused while closing started the silent authenticate chain: 2 keyring probe call(s) after the refusals, want 1`.
- With the change and the simulated emission: `go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront` passes (5.1 s, 7.9 s, 126.2 s); `go vet` on internal/acpfront and internal/acpport exits 0; the pinned linter 2.15.0 reports 0 issues for `./internal/acpfront/...` and `./internal/acpport/...`. `go vet ./...` on the whole tree and whole-tree lint were not run at planning time.
- `TestResumeRefusalsStartNoSilentAuth` holds the closing window open with a backend close reply delayed by 600 ms and resumes 100 ms into it, the pattern `TestResumeRejectedWhileClosing` already uses with the same 100 ms. It passed in every scratch run under the race detector.
- The Task 2 source gates pass on the final file set with the prescribed comment wording, which names the step in words and repeats no call expression. At 07d1152 the package's production files hold one call of the silent chain; with the change they hold two.
- Twenty-one named locks pass with the change: the six new tests plus `TestOrcaCapabilityGateUsesResume`, `TestResume`, `TestResumeRecordsCwd`, `TestResumeRecordsConfirmedSettings`, `TestResumeRejectsRelativeCwd`, `TestResumeRejectedWhileClosing`, `TestSteerAfterCancelStartsNewTurn`, `TestSteerAfterCancelOnResumedSession`, `TestSecondPromptRejected`, `TestPromptModelSlashBusyScope`, `TestSilentAuthFillsCatalogOnNewSession`, `TestSilentAuthKeyringFailureStillOpens`, `TestCatalogResumeSerializesPublication`, `TestResumedSessionStallSeam` and `TestResumedSessionOrphanRecovery`.
- The fake's rule budget `Times` is a cap, not a requirement: rules a run never consumes do not fail the run. On HEAD the auth rules simply stay unused.
- An expected-answer mismatch surfaces as the generic text `reverse answer undecodable` when the wrapper answered with an error envelope, so the test decodes the answer frame itself for a readable failure.
- The linter counts characters per line against 120; four failure messages in the prescribed test break across two source lines. The exhaustive linter rejects a switch on a fake direction value that omits a direction, so the test counts directions with if statements.
- The scope gate of Task 3 was simulated at planning time on path lists, not on a live diff: the seven declared files plus this item's own evidence files give zero paths outside the exemption; every stray path gives one, among them another item's evidence, this item's own committed PLAN.md or SUMMARY.md, go.mod and the batch manifest.

## Composition with 261128-cwx

cwx edits `agentAdapter.ResumeSession` in internal/acpport/agent.go: capture the returned id and call `emitCommandCatalog` once after success. This plan touches no function in that file. The new call lives in the front's `resumeSessionLocked`, which the adapter awaits before cwx's emission runs, so the catalog frame is still emitted exactly once with the same id, later in wall-clock time by at most the chain's budget, once per process. The registry patch the chain raises requests a live catalog refresh, but that worker exits at once while no session with recorded settings is registered (`hasActiveCatalogSession`, catalogrefresh.go:111-130 and 139-144), so no catalog traffic interleaves with the resume or with cwx's frame. cwx also adds a paragraph to the same section of the dialect document and edits README section 5; Task 3 appends after cwx's paragraph and leaves both alone.

The composition is exercised, not only read: `TestResumedCodingPlanSessionEmitsOneCatalogFrame` resumes on an authenticated front and requires exactly one catalog frame for the resumed session. `newCodingPlanProbeFront` already routes the front through `acpport.NewAgent`, so the test needs no new constructor. It is green only once cwx's emission exists, and the two items also share the dialect document and the README; this plan therefore declares `depends_on: ["261128-cwx"]`. The production change itself needs nothing from cwx.

## Alternatives considered

- Answer `session/resume` with the auth-required error and let Orca authenticate. Rejected: Orca's catch arm picks the method from its launch options and otherwise rethrows, so a restored chat would fail outright. The silent chain is the wrapper's established design since v0.22.0.
- Pass the chat's model on resume. Not possible: the backend's resume params schema is strict and has no model field (C7).
- Re-issue `session/setModel` on resume. Rejected: 261125-n0j locks the resume as "no model rebind", and the binding is the session's own persisted selection.

## Mutable scope

- Every gate baseline below was measured at HEAD 07d1152 on 2026-11-28, before cwx landed. cwx's prescribed text does not contain the strings the documentation gates count, so those baselines should hold when this item starts; if a gate already passes at its baseline when execution begins, the executor records that in the SUMMARY instead of forcing it.
- The documentation edit's exact anchor depends on cwx's paragraph, which does not exist yet; Task 3 therefore prescribes placement relative to existing headings, not line numbers.
- The starting commit of this item is only knowable when execution begins; the scope gate reads it from the recorded base file.
- The scratch runs simulated cwx's emission with the one change its plan prescribes. If cwx lands with a different shape, `TestResumedCodingPlanSessionEmitsOneCatalogFrame` is the first gate to say so.

## Scope discipline

- Planning is complete; no further scratch verification is needed. The executor does not restart, reconfigure or rebuild the running Orca, the desktop app-server or the installed bridge binary. Whether a real restored chat now continues is the user's check after the batch lands.
- Batch commit rules, which this plan states and does not contradict. TDD evidence under `.planning/tdd/` is a tracked workflow artifact: `.planning/tdd` is not gitignored, and every evidence file this plan names is committed WITH the task that produces it. The planning artifacts of this item, its PLAN.md and SUMMARY.md, are never committed by the executor: the coordinator commits them when the batch completes. A compliant execution therefore never has this item's planning files in its diff, and Task 3's scope gate treats one as a breach, not as an exemption.
- Do not run `go mod tidy`. Do not stage the other items' untracked planning directories.
- `experiments/check-docs.sh` no longer exists (deleted in 6259266). The documentation gate is `go run ./cmd/check-docs`.
</context>

<source_coverage>
| Source | Item | Plan coverage | Status |
|--------|------|---------------|--------|
| GOAL | Reproduce on the fake wire | Context: verified planning facts (the two RED messages of the frame-order and credentials shape; the contrast test that reproduces both logged refusal texts); Task 1 | COVERED |
| GOAL | Identify with evidence what happens today in each trigger at HEAD 07d1152 and where the prompt gets stuck | Context: verdict table and steps 1 to 4 (error code, data.details, state flag AuthModeNone, missing step); evidence table | COVERED |
| GOAL | Say whether the triggers share one root cause | Context: one bug, two triggers | COVERED |
| GOAL | Look for log evidence from the real sessions | Context: evidence section, including the coverage of the four rows (three targeted, one named open gap); claims C11 to C14 | COVERED |
| GOAL | Fix it | Task 2 | COVERED |
| GOAL | Add regression tests | Tasks 1 and 2 | COVERED |
| GOAL | Code to verify: agent.go and machine.go | Context: verdict (neither is where it sticks; neither changes); Task 3 scope gate | COVERED |
| GOAL | Earlier fixes 261125-s7k, 261125-r6o, 261125-n0j | Task 2 and Task 3 lock lists | COVERED |
| REQ | No ROADMAP requirement IDs are assigned to this quick task | N/A | COVERED |
| CONTEXT | Compose with 261128-cwx and name the coexistence | Context: composition section; Task 1 composition test; Task 3 scope gate; depends_on | COVERED |
| CONTEXT | Keep the session_busy, cancel-grace, stall-recovery and resume-without-replay guarantees and prove it | Task 2 and Task 3 verify | COVERED |
| CONTEXT | TDD with RED/GREEN/REFACTOR gates; threat model at ASVS L1 | Tasks 1 to 3; threat_model | COVERED |
| CONTEXT | Batch commit rules: TDD evidence committed with its task, planning artifacts left to the coordinator | Context: scope discipline; Task 1 commit step; Task 3 scope gate | COVERED |
</source_coverage>

<dependency_graph>
Task 1 (RED: the resume authentication regressions) -> Task 2 (GREEN: the one production call and comment corrections) -> Task 3 (REFACTOR and verify: documentation and full gates). One plan, three sequential tasks, wave 2. One declared dependency, `depends_on: ["261128-cwx"]`: the composition test in Task 1 and the two documents Task 3 edits need cwx's emission and paragraph to exist. The production change itself needs nothing from 261128-cwv, 261128-cww or 261128-cwx.
</dependency_graph>

<tasks>

<task type="tdd" tdd="true">
  <name>Task 1: Add the failing resume authentication regressions (RED)</name>
  <files>internal/acpfront/resumeauth_test.go</files>
  <read_first>
    @internal/acpfront/silentauth_test.go
    @internal/acpfront/codingplan_probe_test.go
    @internal/acpfront/codingplan_cycle_test.go
    @internal/acpfront/codingplan_catalogbinding_test.go
    @internal/acpfront/lifecycle.go
    @internal/acpfront/auth.go
  </read_first>
  <behavior>
    - After initialize and one session/resume on a fresh coding-plan front, the back leg shows exactly one provider/updateAccountConfig frame and one provider/refreshRegistry frame, both before the single session/resume frame.
    - After that resume front.AuthMode reads the coding-plan mode and the PAT double minted exactly once.
    - On the resumed session the prompt `/model account:zai-individual-coding-plan/GLM-5.3-Flash` answers end_turn and puts exactly one session/setModel frame naming the resumed session and that model on the back leg; the next prompt answers end_turn while the turn's runtime-headers ask is answered headersApplied true with the fixture PAT.
    - Exactly two runtime-headers asks reach the backend, the probe's and the turn's, none is left unanswered, and the mint count stays one.
    - When the keyring probe fails, the resume still succeeds, no authenticate traffic reaches the back leg, and the mode stays none.
    - Parity invariant, green before and after the production call: on a coding-plan front whose chain cannot start, the empty-id, relative-cwd and closing refusals of session/resume leave the keyring-probe call count unchanged, and only the valid resume reaches the backend.
    - Parity invariant, green before and after the production call (the contrast): a resume reply that binds no model makes the chat's model command refuse with -32603 and data.details `No model selected.`; a reply that lists a sibling model only makes it refuse with `Unknown ACP model: <provider>/<model>`; nothing reaches the backend for the resumed session in either arm.
    - With the resume catalog emission of 261128-cwx present, an authenticated resumed session receives exactly one available_commands_update frame.
  </behavior>
  <action>
    Before anything else, record the commit this item starts from: write the output of git rev-parse HEAD to .planning/tdd/261128-cwy-base.txt. Task 3's scope gate compares against it, because the batch branch is shared with the earlier items.

    Commit rule for this item: every file under .planning/tdd/ is a tracked workflow artifact and is committed WITH the task that produces it (.planning/tdd is not gitignored). The planning artifacts of this item, its PLAN.md and SUMMARY.md, are never committed by the executor: the coordinator commits them when the batch completes.

    Create the new external-package test file (package acpfront_test). Do not edit any existing test or production file in this task. Open it with a comment stating the contract: a restored chat reaches a fresh wrapper process, the client authenticates only after an auth-required error, and the resume must run the silent chain before the backend call. Imports: context, encoding/json, errors, strings, testing, time, the ACP SDK, and the acpfront, acpport, interact, zcode and fake packages. Reuse the helpers and constants the package already defines instead of redefining them: slashPrompt, wantNoModelSelected, wantUnknownACPModel, teePromptError, assertRefusalCarriage, assertCodedInvalidParams, assertCodedInvalidRequest, transcriptMethodIndexes, catalogUpdateLines, codingPlanConfig, codingPlanFixtureInstall, authReadbackDeadline, recordingProbe with its count method, cpAckRule, cpRefreshRule, cpProbeCreateRule, cpProbeSetModelRule, cpProbeCloseRule, cpChatSetModelRule, cpCycleSendRule, cpAccountEntry, cpCycleSessionID, cpCycleWorkspace, cpCycleModelFlash, cpFixAccountProvider, cpFixAccountModelA, cpFixAccountModelB and cpFixPatToken.

    Build the file from these unexported helpers, each under 60 lines and with the context parameter before the testing parameter:
    - cpModelRef(providerID, modelID): one top-level reference object with the keys providerId and modelId. The current and lastUsed keys must be top-level: ParseSettings digs providerId and modelId from the object itself.
    - cpResumeResult(modelBlock): the backend session/resume reply result, a session object carrying sess_cpc1 plus the given settings.model block.
    - cpResumeSnapshotRule: the backend session/resume rule whose reply carries current and lastUsed, both the account GLM-5.3-Flash reference built from cpFixAccountProvider and cpFixAccountModelB, and an available list of cpAccountEntry of GLM-5.3 then of GLM-5.3-Flash.
    - cpResumeRules(resumeRule): the rule list in this order: cpAckRule(), cpRefreshRule(0, 0, false), cpProbeCreateRule(true), cpProbeSetModelRule(), cpProbeCloseRule(), the given resume rule, then one session/subscribe rule answering a result with sessionId sess_cpc1, eventSeq 0 and an empty events array. The resume rule is a parameter so the contrast test can substitute its own replies.
    - mustResumeCycleSession(ctx, t, h): call ResumeSession on h.client with SessionId cpCycleSessionID and Cwd cpCycleWorkspace; fail on an error.
    - mustEndTurnPrompt(ctx, t, h, text): send slashPrompt(cpCycleSessionID, text); fail on an error or on a stopReason other than end_turn.
    - mustCleanTranscript(t, h) returning fake.Transcript: call h.Transcript and fail with the text `the resumed session's backend exchange is not clean: %v` on a verdict error.
    - assertAuthChainPrecedesResume(t, tr): require exactly one index from transcriptMethodIndexes for zcode.MethodSessionResume; then for the pair zcode.MethodProviderUpdateAccountConfig with the label provider/updateAccountConfig and the pair zcode.MethodProviderRefreshRegistry with the label provider/refreshRegistry, require exactly one frame each with an index below the resume index, failing with `the silent authenticate chain did not run before the resume: %d %s frame(s) on the back leg (want exactly 1, preceding session/resume)`.
    - A cpAnswerEnvelope struct decoding one host-to-backend answer frame: a string id, a result map[string]any, and an error pointer to a struct with an int code and a string message. Use single-word json tags only; the camelCase result keys stay in the map. Decode through cpDecodeEnvelope(t, line), which fails on undecodable bytes.
    - turnCredentialsAnswer(t, tr) returning cpAnswerEnvelope: find the single backend-to-host frame (dir fake.DirOut) whose JSON carries interact.MethodRequestProviderRuntimeHeaders and cpCycleSessionID, which is the turn's ask, because the probe's ask names its own probe session; decode its id; then return the first host-to-backend frame (dir fake.DirIn) whose JSON carries that id as `"id":"<id>"`. Fail when either frame is missing.
    - assertTurnCredentialsAnsweredWithPAT(t, answer): when the error arm is set, fail with `the turn's runtime-headers ask was answered with a coded error (%d %q) — the process never authenticated, so no PAT could be served`; otherwise require the result's headersApplied to be true and the result's requestAuth apiKey to equal cpFixPatToken.
    - cpSessionFrames(tr, method) returning a slice of strings: every host-to-backend frame (dir fake.DirIn) naming the method and cpCycleSessionID, in wire order. The session filter matters once the fix lands: the chain's probe issues a session/setModel for its own probe session.
    - assertResumedModelCommandReachedBackend(t, tr): require exactly one frame from cpSessionFrames for zcode.MethodSessionSetModel, failing with `back leg recorded %d session/setModel frame(s) for the resumed session, want exactly 1 (the accepted model command)`, and require that frame to carry the modelId cpFixAccountModelB.
    - assertCredentialsAskServed(t, h, pat): read h.Transcript WITHOUT failing on its error first, run assertTurnCredentialsAnsweredWithPAT, then fail on that error; require exactly two backend-to-host frames naming the runtime-headers method and zero note frames naming it, counting the directions with if statements rather than a switch on the direction; require pat.count() equal to 1; finish with assertResumedModelCommandReachedBackend.
    - cpDelayedCloseRule(delayMs): a session/close rule whose DelayMs is set and whose reply is `{"closed":true}`.
    - cpUnboundResumeRule: a session/resume rule whose reply is cpResumeResult over a model block with no current and no lastUsed, whose available list holds the single builtin reference zai-api/GLM-5.3-Flash.
    - cpOtherPersonalResumeRule: a session/resume rule whose reply binds current and lastUsed to the reference OpenCodeGo over a synthetic sibling model and lists that sibling alone. The provider name, the chat's model name and the sibling live in three file-level constants.
    - assertResumedModelCommandRefused(t, resumeRule, selector, wantDetails): build the front over cpResumeRules(resumeRule), initialize, resume, send the prompt `/model ` joined to the selector and require an error that errors.As decodes to an acp.RequestError with Code acpport.CodeInternal; then, on a clean transcript, require assertRefusalCarriage over teePromptError(h.ACPLines()) to hold for wantDetails, and zero cpSessionFrames for zcode.MethodSessionSetModel and for zcode.MethodSessionSend, failing with `a refused model command reached the backend: %d %s frame(s) for the resumed session, want none`.

    Add six tests:
    - TestResumeRunsSilentAuthBeforeBackendResume: build the front with newCodingPlanProbeFront over cpResumeRules(cpResumeSnapshotRule()), initialize, resume, run assertAuthChainPrecedesResume over mustCleanTranscript, then require front.AuthMode() equal to acpfront.AuthModeCodingPlan and pat.count() equal to 1.
    - TestResumedCodingPlanSessionServesModelCommandAndCredentials: build the front over cpResumeRules(cpResumeSnapshotRule()) followed by cpChatSetModelRule() and cpCycleSendRule(), initialize, resume, then mustEndTurnPrompt with the text `/model ` joined to cpCycleModelFlash, then mustEndTurnPrompt with a short plain text, then assertCredentialsAskServed.
    - TestResumeSurvivesFailedSilentAuth: build the config with codingPlanConfig(t), set its Probe to the probeKeyring method of a recordingProbe whose err is context.DeadlineExceeded, and pass the config through acpfront.WithAuth as an option of newCodingPlanProbeFront over cpResumeRules(cpResumeSnapshotRule()) (the option overrides the helper's own config). Initialize, resume, require zero provider/refreshRegistry frames on a clean transcript with the message `back leg recorded %d provider/refreshRegistry frame(s), want none (the chain never started)`, and require front.AuthMode() equal to acpfront.AuthModeNone. Its comment states that it is CONFIRM-GREEN by design and guards the best-effort contract.
    - TestResumeRefusalsStartNoSilentAuth: build the config with codingPlanConfig(t) and keep its recording probe; set the probe's err to context.DeadlineExceeded, so the chain fails at its first step, leaves no traffic, records no mode, and would start again on every later lifecycle call, which makes the probe's call count the witness that a chain started; set the config's Install with codingPlanFixtureInstall(t) and its ReadbackDeadline to authReadbackDeadline. Build the front over cpDelayedCloseRule(600) followed by the rules of cpResumeRules(cpResumeSnapshotRule()), with that config through acpfront.WithAuth: the delayed close rule stands first so the resumed session's own close consumes it. Initialize. Resume with an empty session id and then with a relative cwd, requiring assertCodedInvalidParams for both, then require zero probe calls, failing with `an empty-id or relative-cwd refusal started the silent authenticate chain: %d keyring probe call(s), want 0`. Resume validly and read the probe count. Start CloseSession on the resumed session in a goroutine that reports its result on a channel, sleep 100 milliseconds (the delayed close reply keeps the session marked closing), resume the same session and require assertCodedInvalidRequest, then wait for the close result. Require the probe count to equal the count read before the refused resume, failing with `a resume refused while closing started the silent authenticate chain: %d keyring probe call(s) after the refusals, want %d`, and the clean transcript to show exactly one session/resume frame. Its comment states that it is CONFIRM-GREEN by design and that its power arrives with the production call.
    - TestResumedUnauthenticatedSnapshotRefusesModelCommand: two subtests, each on its own front. `an account chat whose reply binds no model` calls assertResumedModelCommandRefused with cpUnboundResumeRule, cpCycleModelFlash and wantNoModelSelected. `a personal-provider chat whose reply does not list the chat's model` calls it with cpOtherPersonalResumeRule and with OpenCodeGo/deepseek-v4.1-flash both as the selector and, appended to wantUnknownACPModel, as the wanted details. Its comment states that it is CONFIRM-GREEN by design (the contrast), that each reply is the scripted PREMISE of one logged refusal and never a captured reply, and that the production call changes what a real authenticated app-server answers, not this validation.
    - TestResumedCodingPlanSessionEmitsOneCatalogFrame: build the front over cpResumeRules(cpResumeSnapshotRule()), initialize, resume, then require catalogUpdateLines(h.ACPLines(), cpCycleSessionID) to hold exactly one frame, failing with `the client collected %d available_commands_update frame(s) for the resumed session, want exactly ONE`. Its comment states that it composes this item's chain with the catalog frame 261128-cwx emits after a successful resume, and that newCodingPlanProbeFront already routes the front through the adapter.

    Strict-lint traps found while drafting this file; follow them exactly:
    - Lines are limited to 120 characters, tabs included. The chain-order message and the credentials message exceed that on one line, and so do the asks-and-notes message and the catalog-frame message: break each across two source lines at a word boundary, as Go adjacent string literals. Keep the wording of every quoted message.
    - Reuse the fixture constants and helpers named here. Do not add struct tags for camelCase wire keys and do not build JSON with quoted format verbs.
    - The context parameter precedes the testing parameter in every helper.
    - Do not switch on a fake direction value: the exhaustive linter rejects a switch that omits a direction. Count directions with if statements.

    Run go test -race -count=1 -run '^(TestResumeRunsSilentAuthBeforeBackendResume|TestResumedCodingPlanSessionServesModelCommandAndCredentials|TestResumeSurvivesFailedSilentAuth|TestResumeRefusalsStartNoSilentAuth|TestResumedUnauthenticatedSnapshotRefusesModelCommand|TestResumedCodingPlanSessionEmitsOneCatalogFrame)$' -v ./internal/acpfront. Expected on unmodified production sources: the first two tests MUST fail with the two messages recorded under Verified planning facts; TestResumeSurvivesFailedSilentAuth, TestResumeRefusalsStartNoSilentAuth and TestResumedUnauthenticatedSnapshotRefusesModelCommand MUST pass, because they are parity invariants; TestResumedCodingPlanSessionEmitsOneCatalogFrame MUST pass as well, because the resume catalog emission of 261128-cwx landed before this item. If that last test fails with zero catalog frames, stop and report that the declared dependency's artifact is absent; do not change the test. Persist the real command, exit code and unmodified output as .planning/tdd/261128-cwy-task1-red.txt, and write .planning/tdd/261128-cwy-task1-red.json with the keys command, exitCode, output, targetTest (TestResumeRunsSilentAuthBeforeBackendResume), targetFile (internal/acpfront/resumeauth_test.go), expected, actual and semanticAssessment, naming TestResumedCodingPlanSessionServesModelCommandAndCredentials as the second failing target in the assessment and each of the four passing tests with the reason it passes (three parity invariants, and the composition test that needs the sibling emission). Validate the record with gsd_run check tdd-red-evidence on that file with --raw and require RED_EVIDENCE_OK. A compile error, zero tests run, or a failure on another assertion is not valid red. Commit the new test file together with the base record and the two RED evidence files, using the test prefix for this plan; do not stage this item's planning directory.
  </action>
  <verify>
    <automated>gsd_run check tdd-red-evidence .planning/tdd/261128-cwy-task1-red.json --raw</automated>
    <fails_when>The classifier does not return RED_EVIDENCE_OK, the target test did not execute, or the recorded failures are not the two planned assertions.</fails_when>
    <automated>ls internal/acpfront/resumeauth_test.go 2>/dev/null | grep -c . # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The regression test file is missing or empty.</fails_when>
    <automated>git diff --quiet -- internal/acpfront/lifecycle.go internal/acpfront/auth.go internal/acpfront/authbudget_unix.go internal/acpfront/authbudget_windows.go docs/protocol/acp-client-dialect.md README.md</automated>
    <fails_when>Any production or documentation file changed during the RED task.</fails_when>
    <automated>go test -race -count=1 -run '^(TestOrcaCapabilityGateUsesResume|TestResume|TestSilentAuthFillsCatalogOnNewSession|TestSilentAuthKeyringFailureStillOpens|TestSteerAfterCancelOnResumedSession|TestModelSlashNoModelRefusal|TestModelSlashUnknownRefusalByteLocked)$' ./internal/acpfront</automated>
    <fails_when>Any existing resume, silent-auth or refusal-text lock fails to compile or fails.</fails_when>
    <automated>git ls-files --error-unmatch internal/acpfront/resumeauth_test.go .planning/tdd/261128-cwy-base.txt .planning/tdd/261128-cwy-task1-red.txt .planning/tdd/261128-cwy-task1-red.json</automated>
    <fails_when>The test file or one of the three evidence files of this task is not committed: the command exits nonzero while any of the four is untracked, and exits 0 once all four are. TDD evidence is committed with its task in this repository.</fails_when>
    <automated>CWY_TRACKED=$(git ls-files -- '.planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/') && test -z "$CWY_TRACKED" # [HEAD=absent EXPECT==absent @07d1152 GUARD MUTATION: committing this item's PLAN.md or SUMMARY.md, which the coordinator commits at batch completion]</automated>
    <fails_when>This item's planning artifacts were committed by the executor, or git could not list the index.</fails_when>
  </verify>
  <done>The new regression file compiles with six tests; two tests fail because a fresh process resumes without authenticating, with the two planned messages; the three parity invariants and the composition test pass. RED evidence is saved and machine-validated. The test file and its evidence are committed together; no production or documentation file changed; this item's planning directory stays untracked; the existing resume, silent-auth and refusal-text locks are green.</done>
  <acceptance_criteria>
    - The RED target is TestResumeRunsSilentAuthBeforeBackendResume, failing on the zero authenticate frames before session/resume; TestResumedCodingPlanSessionServesModelCommandAndCredentials fails on the coded -32603 credentials answer.
    - The tests drive session/resume through the real SDK client over the composed loop and read the raw back-leg transcript.
    - TestResumeSurvivesFailedSilentAuth, TestResumeRefusalsStartNoSilentAuth and TestResumedUnauthenticatedSnapshotRefusesModelCommand pass before the change, are labelled CONFIRM-GREEN in their comments, and are recorded as parity invariants in the SUMMARY. The contrast reproduces both logged refusal texts byte for byte.
    - TestResumedCodingPlanSessionEmitsOneCatalogFrame passes in the RED run because 261128-cwx landed first.
    - RED evidence carries the real command, nonzero exit, unmodified output and a semantic assessment, and validates as RED_EVIDENCE_OK.
    - Only the new test file plus this item's own TDD evidence are committed; this item's planning directory is not.
  </acceptance_criteria>
  <artifacts>
    - New file internal/acpfront/resumeauth_test.go with the six tests and their helpers.
    - .planning/tdd/261128-cwy-base.txt, .planning/tdd/261128-cwy-task1-red.txt and .planning/tdd/261128-cwy-task1-red.json (tracked; committed with this task).
    - No production symbol.
  </artifacts>
</task>

<task type="tdd" tdd="true">
  <name>Task 2: Run the silent authenticate before the backend resume (GREEN)</name>
  <files>internal/acpfront/lifecycle.go, internal/acpfront/auth.go, internal/acpfront/authbudget_unix.go, internal/acpfront/authbudget_windows.go</files>
  <read_first>
    @internal/acpfront/lifecycle.go
    @internal/acpfront/auth.go
    @internal/acpfront/authbudget_unix.go
    @internal/acpfront/authbudget_windows.go
    @internal/acpfront/resumeauth_test.go
  </read_first>
  <behavior>
    - On a fresh process the resume runs the silent authenticate chain before the backend session/resume; on a process that already holds an auth mode, or on a front without auth machinery, the call is a no-op and the wire is unchanged.
    - The three refusals of the resume (empty id, relative cwd, closing) still answer before any chain starts: on a coding-plan front whose chain cannot start, each refusal leaves the keyring-probe call count unchanged.
    - A failed chain logs and leaves the resume to proceed unauthenticated.
    - session/new is unchanged.
    - The production call sites of the silent chain number exactly two across the package, one on each lifecycle path.
  </behavior>
  <action>
    Make the single production change in resumeSessionLocked (internal/acpfront/lifecycle.go): directly after the closing gate that returns the coded closing rejection, and directly before the f.conn.Call that sends zcode.MethodSessionResume, call f.ensureSilentAuth(ctx). Precede the call with a comment of four lines: a restored chat reaches a fresh wrapper process because an Orca Stop ends the agent process and an Orca restart evicts it; the client authenticates only after an auth-required error; so, like session/new before its create, the resume runs the silent chain before the backend call whose reply is the session's recorded snapshot. The call sits after all three gates on purpose: a refused resume must keep touching nothing. Do not move it into Front.ResumeSession before the session stripe is taken, do not add a retry, timer, goroutine, new option or new symbol, and do not touch NewSession.

    How the verify gates read text, so the comment cannot disturb them. Four gates read the text of resumeSessionLocked, comment lines included, and a fifth counts the call expression over every production file of the package. Write the comment in words, as the preceding paragraph does: it uses the words the silent chain, the closing gate and the backend resume call, and it repeats none of the code's call expressions. A comment carrying the call expression of the silent chain doubles the first count; one carrying the closing-gate expression or the cwd-gate expression doubles those two counts; one carrying the backend resume constant makes the ordering gate read the call as placed after the backend call. The same holds for every doc comment you touch in this task: name the function ensureSilentAuth in prose when needed, but never write its call expression with the receiver prefix, because the call-site gate below counts that expression over every production file of the package.

    The lock for the refusals is already in place from Task 1: TestResumeRefusalsStartNoSilentAuth on a coding-plan front. It is the wire-level witness that the three refusals precede the chain; the ordering gate and the two gate-count gates stay as well.

    Correct the comments that now describe an outdated model, comment-only edits:
    - ResumeSession's doc comment in lifecycle.go: add that the silent authenticate chain runs before the backend resume for the same reason session/new runs it before the create.
    - ensureSilentAuth's doc comment in auth.go: it names only the client's catalog probes as the fresh processes that never receive an explicit authenticate. Add the restored chat: the client restores a chat in a fresh process after a Stop or a restart and authenticates only after an auth-required error, which this wrapper never answers, so session/resume runs the chain before the backend call.
    - The autoAuthBudget comments in authbudget_unix.go and authbudget_windows.go: both scope the budget to the create path alone. Name both paths it bounds, session/new and session/resume, and keep the rest of each comment (the Linux scan window, the Windows cold start) as it is.

    Run the focused contracts, the three affected package race suites and package lint. This is the GREEN for Task 1's RED evidence; persist the output of the focused run as .planning/tdd/261128-cwy-task2-green.txt and commit it together with the production change, because TDD evidence is committed with its task in this repository. Use the feat prefix for this plan. Do not stage this item's planning directory.
  </action>
  <verify>
    <automated>go test -race -count=1 -run '^(TestResumeRunsSilentAuthBeforeBackendResume|TestResumedCodingPlanSessionServesModelCommandAndCredentials|TestResumeSurvivesFailedSilentAuth|TestResumeRefusalsStartNoSilentAuth|TestResumedUnauthenticatedSnapshotRefusesModelCommand|TestResumedCodingPlanSessionEmitsOneCatalogFrame)$' ./internal/acpfront</automated>
    <fails_when>Any of the six resume tests is not green or reports a race: the two former RED targets, the best-effort test, the refusal lock, the contrast, or the composition with the resume catalog emission.</fails_when>
    <automated>test "$(sed -n '/^func (f \*Front) resumeSessionLocked(/,/^}/p' internal/acpfront/lifecycle.go | grep -c 'ensureSilentAuth')" -eq 1 # [HEAD=0 EXPECT==1 @07d1152]</automated>
    <fails_when>The resume function does not contain exactly one silent-auth call.</fails_when>
    <automated>test "$(awk '/^func \(f \*Front\) resumeSessionLocked\(/{f=1} f&&/^}/{exit} f{n++; if(/f\.ensureSilentAuth\(ctx\)/)a=n; if(/f\.isClosing\(sessionID\)/)c=n; if(/zcode\.MethodSessionResume/&&!r)r=n} END{print (a>c && a<r) ? 1 : 0}' internal/acpfront/lifecycle.go)" -eq 1 # [HEAD=0 EXPECT==1 @07d1152]</automated>
    <fails_when>The call is not placed after the closing gate and before the backend resume call.</fails_when>
    <automated>test "$(sed -n '/^func (f \*Front) resumeSessionLocked(/,/^}/p' internal/acpfront/lifecycle.go | grep -c 'filepath.IsAbs(cwd)')" -eq 1 # [HEAD=1 EXPECT==1 @07d1152 GUARD MUTATION: removing the cwd gate so a refused resume reaches the new call]</automated>
    <fails_when>The relative-cwd refusal no longer precedes the new call.</fails_when>
    <automated>test "$(sed -n '/^func (f \*Front) resumeSessionLocked(/,/^}/p' internal/acpfront/lifecycle.go | grep -c 'f.isClosing(sessionID)')" -eq 1 # [HEAD=1 EXPECT==1 @07d1152 GUARD MUTATION: removing the closing gate so a closing session reaches the new call]</automated>
    <fails_when>The closing refusal no longer precedes the new call.</fails_when>
    <automated>test "$(sed -n '/^func (f \*Front) NewSession(/,/^}/p' internal/acpfront/front.go | grep -c 'ensureSilentAuth')" -eq 1 # [HEAD=1 EXPECT==1 @07d1152 GUARD MUTATION: removing or moving the session/new silent-auth call while adding the resume one]</automated>
    <fails_when>The session/new silent-auth call changed.</fails_when>
    <automated>test "$(grep -l 'f\.ensureSilentAuth(' internal/acpfront/*.go | grep -v _test.go | grep -v -c -E '^internal/acpfront/(front|lifecycle)\.go$')" -eq 0 # [HEAD=0 EXPECT==0 @07d1152 GUARD MUTATION: adding a third production call site in another file of the package]</automated>
    <fails_when>The silent chain is called from any production file other than the session/new and resume paths.</fails_when>
    <automated>test "$(grep -o 'f\.ensureSilentAuth(' internal/acpfront/*.go | grep -v '_test\.go:' | wc -l)" -eq 2 # [HEAD=1 EXPECT==2 @07d1152]</automated>
    <fails_when>The production files of the package do not hold exactly two calls of the silent chain. This gate counts occurrences over every production file, so a third call inside front.go or lifecycle.go fails it where the file-list gate above would not, and so does a comment that repeats the call expression.</fails_when>
    <automated>test "$(grep -c 'session/resume' internal/acpfront/authbudget_unix.go)" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The Linux budget comment does not name the resume path.</fails_when>
    <automated>test "$(grep -c 'session/resume' internal/acpfront/authbudget_windows.go)" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The Windows budget comment does not name the resume path.</fails_when>
    <automated>go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront</automated>
    <fails_when>Any affected package has a failing test, a build failure, a hang or a race report.</fails_when>
    <automated>golangci-lint run ./internal/acpfront/... ./internal/acpport/... ./internal/turn/...</automated>
    <fails_when>The strict linter exits nonzero or reports any issue in the affected packages.</fails_when>
    <automated>git ls-files --error-unmatch .planning/tdd/261128-cwy-task2-green.txt</automated>
    <fails_when>The GREEN evidence file of this task is not committed with the production change: the command exits nonzero while the file is untracked, and exits 0 once it is tracked.</fails_when>
  </verify>
  <done>A fresh process authenticates before the backend resume; the auth mode, the model command and the turn's credentials answer are right on a resumed session; a failed chain still resumes; every refusal still starts no chain; session/new is unchanged; the production files hold exactly two calls of the silent chain; the three affected packages pass under the race detector, lint is clean, and the GREEN evidence is committed with the change.</done>
  <acceptance_criteria>
    - resumeSessionLocked contains exactly one ensureSilentAuth call, placed after the closing gate and before the backend resume call.
    - The empty-id, relative-cwd and closing refusals remain before it, locked on the wire by TestResumeRefusalsStartNoSilentAuth and by the three text gates; NewSession keeps its single call.
    - The production call sites of the silent chain number exactly two, counted over every production file of the package.
    - No comment in the package repeats a call expression that a text gate counts.
    - The six new tests, the resume locks, the silent-auth locks, the busy, cancel, steer, stall and orphan locks pass under -race in the three affected packages.
    - No golden changed and no test other than the new file was edited.
    - Strict lint reports zero issues for the affected packages.
    - .planning/tdd/261128-cwy-task2-green.txt is committed with the production change; this item's planning directory is not committed.
  </acceptance_criteria>
  <artifacts>
    - Modified resumeSessionLocked in internal/acpfront/lifecycle.go; no new production symbol.
    - Corrected doc comments on ResumeSession, ensureSilentAuth and both autoAuthBudget constants.
    - GREEN verification output at .planning/tdd/261128-cwy-task2-green.txt.
  </artifacts>
</task>

<task type="auto">
  <name>Task 3: Document the restoration path and run the full gates (REFACTOR/verify)</name>
  <files>docs/protocol/acp-client-dialect.md, README.md</files>
  <read_first>
    @docs/protocol/acp-client-dialect.md
    @README.md
    @internal/acpfront/lifecycle.go
  </read_first>
  <behavior>
    - The dialect document's Session restoration section states that a restored chat runs in a fresh process, that the client authenticates only after an auth-required error, and that the wrapper runs the silent authenticate chain before the backend resume.
    - The paragraph states as fact only behaviour the claims table labels verified; what a real app-server answered to a resume, and whether a restored chat's model command was rejected on the user's machine, stay out of it.
    - The README's Session restoration paragraph says the same in one sentence.
    - The documentation gate, build, vet, lint and the affected package race suites pass, and only the declared files plus this item's own TDD evidence differ from the recorded starting commit.
  </behavior>
  <action>
    Update only the two declared documents, and only by adding text.

    In docs/protocol/acp-client-dialect.md, in the section whose heading begins `## Session restoration`: append one paragraph after the last paragraph of that section, leaving every existing paragraph and the paragraph 261128-cwx added exactly as it is. The paragraph states, in this order:
    1. A restored chat always runs in a fresh wrapper process: Orca ends the agent process when the person presses Stop, recording the cause as user-stop and the provider exit as closed by Orca, and an Orca restart evicts the process. The chat's next prompt therefore reaches a new process through session/resume.
    2. Orca calls authenticate only after a request fails with the auth-required error. Name the client source paths src/main/acp/protocol/acp-session-setup.ts (the call sits in the catch arm), src/main/acp/protocol/acp-session-runtime.ts and acp-session-call.ts (session setup carries no request timeout), and src/main/native-chat/agent-session-wire/operations/structured-agent-session-chat-stop.ts. State that the installed 1.4.280 bundle chunks antigravity-chat-route-DP7u0C1q.js (the catch arm) and structured-agent-session-host-assembly-Cu5vgS2s.js (the Stop handling) carry the same logic, and that the absence of a request timeout was read in the source only.
    3. This wrapper never answers auth-required, so until 2026-11-28 its resume path ran no authentication at all, and the settings snapshot it records for a restored chat came straight from the resume reply. The client applies the chat's model as a hidden prompt before the person's message (src/main/acp/turns/acp-model-command.ts) and rejects that message when the command is refused; the wrapper validates that command against the recorded snapshot alone, so the command's outcome follows what the reply lists.
    4. The wrapper now runs the same silent authenticate chain before the backend session/resume that it runs before session/create, under the same budget; a failed chain still resumes the session unauthenticated.
    Link the specification statement to https://agentclientprotocol.com/protocol/v1/authentication in the same link style the section already uses. Do not link a commit URL: the local source clone has no tag for the installed build and the commit is not verified to be published.

    Evidence rule for that paragraph: state as fact only what the claims table labels verified. Point 3 carries four verified statements and nothing more. The paragraph does not say what a real app-server answered to a resume of the user's chats, and it does not say that the model command of a restored chat was rejected on the user's machine. Both are inferred (C8), and a protocol document is a designated second source in this project, so an inference written there would later be cited as verified. They belong in the SUMMARY.

    In README.md, in the paragraph that begins with the bold words Session restoration: add one sentence after the sentence ending with re-subscribes, saying that a restored chat runs in a fresh wrapper process, because Orca ends the agent process on Stop and evicts it on restart, so the wrapper silently authenticates before the backend resume exactly as it does before a new session. Do not renumber or retitle anything.

    Documentation gate rules, read from cmd/check-docs: every provenance tag must be a V-SRC tag with a non-empty argument and no closing bracket inside; do not introduce a V-EXP tag (it must resolve to a committed capture, and there is none for this change); do not write any absolute path under a user home directory. Keep the journal findings out of the documents: they are a local observation. Record them in the SUMMARY.

    Then run the documentation gate, build, vet, strict lint, and the three affected package race suites. Review git status and the names in git diff against the starting commit recorded in .planning/tdd/261128-cwy-base.txt. Exactly two groups of paths may differ from that commit: the seven files in this plan's files_modified, and this item's own TDD evidence under .planning/tdd/261128-cwy- (the base record, the RED and GREEN evidence, and the scope gate's own output file), which is committed with the task that produced it. Anything else is a scope breach: revert it rather than widening the exemption. In particular internal/acpport/agent.go and internal/turn/machine.go must not appear. This item's PLAN.md and SUMMARY.md are never committed by the executor: if either appears in that diff, stop and report it, because the dispatch rules forbid that commit and the gate must fail on it. The coordinator commits the planning artifacts when the batch completes. Do not run go mod tidy and do not stage the other items' untracked planning directories. Create the SUMMARY with the RED and GREEN evidence, the changed files, the gate results, the claims table with its labels, the four tests that pass before and after the production call with what each one does and does not prove (three parity invariants of this item and the composition test that needs 261128-cwx), and the open observations listed under verification, naming the personal-provider chat as the open gap.
  </action>
  <verify>
    <automated>go run ./cmd/check-docs</automated>
    <fails_when>The documentation gate exits nonzero or reports a provenance, tag, path or structure violation.</fails_when>
    <automated>test "$(sed -n '/^## Session restoration/,/^## Live config-option/p' docs/protocol/acp-client-dialect.md | grep -v '^#' | grep -c 'silent authenticate')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The session restoration section does not state the silent authenticate on the resume path.</fails_when>
    <automated>test "$(sed -n '/^## Session restoration/,/^## Live config-option/p' docs/protocol/acp-client-dialect.md | grep -v '^#' | grep -c 'auth-required')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The section does not record why the client never authenticates a restored chat.</fails_when>
    <automated>test "$(sed -n '/^\*\*Session restoration\.\*\*/,/^### 1\./p' README.md | grep -v '^#' | grep -c 'silent')" -ge 1 # [HEAD=0 EXPECT>=1 @07d1152]</automated>
    <fails_when>The README restoration paragraph does not mention the silent authenticate.</fails_when>
    <automated>go build ./...</automated>
    <fails_when>Any package fails to compile.</fails_when>
    <automated>go vet ./...</automated>
    <fails_when>go vet reports a diagnostic.</fails_when>
    <automated>golangci-lint run</automated>
    <fails_when>The strict linter exits nonzero or reports any issue.</fails_when>
    <automated>go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront</automated>
    <fails_when>Any affected package fails, hangs or reports a race.</fails_when>
    <automated>go test -race -count=1 -run '^(TestSecondPromptRejected|TestConcurrentRequestDispatch|TestPromptModelSlashBusyScope|TestSteerAfterCancelStartsNewTurn|TestSteerAfterCancelOnResumedSession|TestCancelGraceResolvesWithoutSignal|TestCancelGraceDoesNotResolveIdleTurn|TestCancelGraceNeverDoubleResolves|TestCancelResolvesCancelledOnFailedTerminal|TestCancelRacingCompletedStaysCompleted|TestStallWatchdogTripsOnSilentTurn|TestOrphanedBackendSendSelfHeals|TestResumedSessionStallSeam|TestResumedSessionOrphanRecovery|TestOrcaCapabilityGateUsesResume|TestSessionResumeEmitsCommandCatalog|TestResumeRefusalsStartNoSilentAuth|TestResumedUnauthenticatedSnapshotRefusesModelCommand|TestResumedCodingPlanSessionEmitsOneCatalogFrame)$' ./internal/acpfront ./internal/turn</automated>
    <fails_when>Any named guarantee lock fails: the session_busy refusal, the cancel grace, steer-after-cancel, stall recovery, orphan recovery, the resume without replay, the catalog frame 261128-cwx emits once after a successful resume, the refusals that start no chain, the contrast, or the composition of the chain with that catalog frame.</fails_when>
    <automated>test -s .planning/tdd/261128-cwy-base.txt && git diff --name-only "$(cat .planning/tdd/261128-cwy-base.txt)" > .planning/tdd/261128-cwy-changed.txt && test "$(grep -v -E '^(internal/acpfront/resumeauth_test\.go|internal/acpfront/lifecycle\.go|internal/acpfront/auth\.go|internal/acpfront/authbudget_unix\.go|internal/acpfront/authbudget_windows\.go|docs/protocol/acp-client-dialect\.md|README\.md|\.planning/tdd/261128-cwy-[^/]+)$' .planning/tdd/261128-cwy-changed.txt | grep -c .)" -eq 0</automated>
    <fails_when>The base record is missing, or any tracked path outside the two permitted groups differs from the recorded starting commit: not one of the seven declared files, and not this item's own TDD evidence under .planning/tdd/261128-cwy-. A planning artifact of this item in that diff is a breach and fails this gate; it is not exempted, because the executor never commits its PLAN.md or SUMMARY.md. Conditional on a live observation: the starting commit is only knowable when execution begins, so no planning-time baseline exists for this gate. Simulated at planning time on path lists: zero paths outside the exemption for a compliant diff, one for every stray path tested.</fails_when>
    <automated>CWY_TRACKED=$(git ls-files -- '.planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/') && test -z "$CWY_TRACKED" # [HEAD=absent EXPECT==absent @07d1152 GUARD MUTATION: committing this item's PLAN.md or SUMMARY.md, which the coordinator commits at batch completion]</automated>
    <fails_when>This item's planning artifacts, PLAN.md or SUMMARY.md, were committed by the executor, or git could not list the index.</fails_when>
  </verify>
  <done>Both documents describe the resume path consistently with the code and state as fact only verified behaviour; the docs gate, build, vet, lint, the affected package race suites and the named guarantee locks pass; only the declared files and this item's own TDD evidence differ from the recorded starting commit, and this item's planning directory is still untracked; the SUMMARY records the evidence, the parity invariants and the open observations.</done>
  <acceptance_criteria>
    - The dialect document names the client source paths and the installed bundle chunks for the fresh-process restore and the reactive authenticate, and links the specification.
    - The restoration paragraph states as fact only behaviour the claims table labels verified: the resume path ran no authentication until 2026-11-28, the client sends the chat's model as a hidden prompt and rejects the message when the command is refused, and the wrapper validates that command against the recorded snapshot. It says neither what a real app-server answered to a resume nor whether a restored chat's model command was rejected on the user's machine.
    - The README states the silent authenticate before the backend resume in one added sentence.
    - No V-EXP tag and no user-home path was added to the documents; the docs gate exits zero.
    - Build, vet, strict lint and the three affected package race suites exit zero.
    - git diff names only the seven declared tracked files and this item's own TDD evidence under .planning/tdd/261128-cwy-; internal/acpport/agent.go and internal/turn/machine.go are absent from it; this item's PLAN.md and SUMMARY.md are not in it, because the executor never commits them and the coordinator commits them at batch completion.
    - The SUMMARY names the personal-provider chat 9fb0489d as an open gap and lists the four tests that pass before and after the production call with what each one does not prove.
  </acceptance_criteria>
  <artifacts>
    - Updated docs/protocol/acp-client-dialect.md and README.md.
    - SUMMARY at .planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/261128-cwy-SUMMARY.md.
    - No production symbol.
  </artifacts>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| ACP client -> session/resume | The client supplies a session id and cwd on a path it already reached before this change. The request now reaches the silent authenticate chain after the same three gates as before. |
| Wrapper -> OS keyring and z.ai | The silent chain reads the desktop login through the keyring, mints a PAT and pushes an account overlay to the app-server. It was reachable from session/new only; it is now reachable from session/resume too. On the coding-plan wiring it runs at most once per process; on the api-key wiring a silent success records no mode, so the chain re-runs on every session/new and now on every session/resume, as it already did on session/new. |
| Backend -> wrapper credentials ask | The backend's interaction/requestProviderRuntimeHeaders ask is answered with the PAT only while the process reads the coding-plan mode. The PAT never rides the ACP wire. |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|---------------|
| T-261128-cwy-01 | Information disclosure | silent chain reachable through session/resume | medium | mitigate | The chain runs only after the non-empty-id, absolute-cwd and closing gates pass, and only while no auth mode is recorded, so on the coding-plan wiring it runs at most once per process (on the api-key wiring a silent success records no mode and the chain re-runs per session, as it already did on session/new); it is bounded by autoAuthBudget; the minted PAT is served only to the backend's credentials ask. TestResumeRunsSilentAuthBeforeBackendResume pins exactly one push, one refresh and one mint; TestResumeRefusalsStartNoSilentAuth pins all three refusals before the chain starts; three text gates pin the gates before the call. |
| T-261128-cwy-02 | Denial of service | repeated session/resume requests | low | mitigate | On the coding-plan wiring the mode gate makes the call a no-op after the first successful chain, so repeated resumes cost no keyring read and no mint; a failed chain retries on the next resume under the same budget. On the api-key wiring a silent success records no mode, so the chain re-runs on every resume under that budget, as it already did on every session/new. |
| T-261128-cwy-03 | Denial of service | resume latency | low | accept | The first resume in a process may take up to autoAuthBudget longer (7 s on Linux, 30 s on Windows), the same budget session/new already lives with; the client passes no request timeout for session setup in the source read. |
| T-261128-cwy-04 | Spoofing | client-chosen session id triggers the chain | low | accept | Any client that can send session/resume can already send session/new and reach the same chain; the client is the local user's own agent host. No new trust is granted to the session id. |
| T-261128-cwy-05 | Repudiation | a failed chain reported as authenticated | low | mitigate | ensureSilentAuth records a mode only on a chain that proved its registry read-back and logs failures structurally; TestResumeSurvivesFailedSilentAuth pins the none mode and zero authenticate traffic. |
| T-261128-cwy-SC | Tampering / supply chain | dependency and tool installation surface | high | mitigate | No package install and no dependency change is authorized; go.mod and go.sum must stay unchanged, and any future install requires the package-legitimacy gate plus a blocking human checkpoint. |

ASVS L1 blocking rule: the only high-severity row is the supply-chain row, mitigated by changing no dependency. The medium row's mitigation evidence is the single-chain lock, the wire-level refusal lock and the three refusal-guard gates.
</threat_model>

<verification>
- The two target tests are red on HEAD 07d1152 with the recorded messages and green after the single production call, under the race detector.
- Four tests pass before and after the production call, and the SUMMARY says what each one does not prove: three parity invariants of this item (the best-effort test; the refusal lock, which gains its power with the production call and fails under a wrong placement; the contrast, which reproduces both logged refusal texts but nothing about their cure) and the composition test, which needs the resume catalog emission of 261128-cwx.
- A fresh process authenticates before the backend resume; the auth mode reads coding-plan; the model command is accepted and exactly one session/setModel frame for the resumed session reaches the backend; the turn's credentials ask carries the cached PAT with no extra mint. The accepted model command is a parity invariant: the fake's reply lists the account catalog whatever the authentication state, so that check cannot fail when the fix is absent. The cure of the logged refusal shape is inferred (C8, C9).
- The logged shape itself is reproduced on the fake wire as the contrast: a resume reply that binds no model draws `No model selected.`, a reply that lists a sibling model only draws `Unknown ACP model: OpenCodeGo/deepseek-v4.1-flash`, and nothing reaches the backend in either arm.
- The resume refusals still start no chain (TestResumeRefusalsStartNoSilentAuth on a coding-plan front); session/new keeps its single silent-auth call; the production call sites number exactly two over every production file.
- session_busy -32003 (commit 7ebeffa): TestSecondPromptRejected, TestConcurrentRequestDispatch and TestPromptModelSlashBusyScope stay green.
- Bounded cancel grace and steer-after-cancel (261125-s7k): TestSteerAfterCancelStartsNewTurn, TestSteerAfterCancelOnResumedSession and the five turn-package cancel locks stay green.
- Turn stall recovery (261125-r6o): TestStallWatchdogTripsOnSilentTurn, TestOrphanedBackendSendSelfHeals, TestResumedSessionStallSeam and TestResumedSessionOrphanRecovery stay green.
- Resume capability without history replay (261125-n0j): TestOrcaCapabilityGateUsesResume still sees exactly two backend requests, session/resume then session/subscribe, and zero replay; the front in that test wires no auth machinery, so the new call is a no-op there.
- go run ./cmd/check-docs, go build ./..., go vet ./..., golangci-lint run and go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront pass.
- Human acceptance, not an executor step: after the batch lands, the user installs the rebuilt bridge, presses Stop in a chat on an account model (or restarts Orca) and sends a follow-up prompt; it should run. This is the inferred cure (C9), so it is the live check. One logged instance is an open gap this fix does not claim: the personal-provider chat 9fb0489d (2026-11-28 09:06:39, model OpenCodeGo/deepseek-v4.1-flash, refused with the unknown-model text; claim C10). If a follow-up in that chat is still refused after the batch lands, that is a separate defect; the next step is capturing that chat's real session/resume reply.
- Composition with 261128-cwx: on an authenticated front the resumed session receives exactly one catalog frame (TestResumedCodingPlanSessionEmitsOneCatalogFrame); a duplicated emission fails it.
- Not verified by this plan and recorded as open in the SUMMARY: whether the fix also cures a personal api-key provider's chat, for which the source read shows no path (the chain's overlay replaces the account layer only) and which is named above as the open gap (claim C10); the exact shape of the real session/resume reply, which was never captured (claim C8); the live behaviour on the user's machine (claim C9).
</verification>

<success_criteria>
- A chat that Orca restores through session/resume is authenticated before the backend resume. That this makes its model command accepted is inferred (C9) and is the user's live check; the follow-up turn's credentials path is locked by test.
- The two target regression tests fail on HEAD before the change and pass after it; the contrast reproduces both logged refusal texts.
- No behaviour changes on session/new, on the resume refusals, on the cancel path, on the turn machine, on the adapter, on the wire shape of any frame, or on the dependency set.
- The three affected packages pass under the race detector; lint and the docs gate are clean; only the declared files and this item's own TDD evidence differ from the starting commit, and the planning artifacts are left to the coordinator.
- The SUMMARY states the root cause with its evidence labels, separates the logged shape from the reproduced shape, labels the parity invariants, names the personal-provider chat as an open gap, and lists what remains inferred.
- The protocol document states as fact only behaviour the claims table labels verified.
</success_criteria>

<output>
Create `.planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/261128-cwy-SUMMARY.md` when done
</output>

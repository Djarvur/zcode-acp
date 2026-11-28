---
phase: 261128-cwy
plan: "01"
subsystem: acp-bridge
tags: [acp, orca, session-resume, silent-auth, coding-plan, golang, tdd]

# Dependency graph
requires:
  - phase: "05 (SESS-01)"
    provides: Front.ResumeSession and resumeSessionLocked, the reattach path whose three gates precede the new call
  - phase: "v0.22.0 (the silent authenticate)"
    provides: Front.ensureSilentAuth, best-effort and bounded by autoAuthBudget, called from session/new only until this item
  - phase: "261125-n0j"
    provides: the sessionCapabilities.resume advertisement that makes the client restore a chat through session/resume
  - phase: "261128-cwx"
    provides: the one available_commands_update that agentAdapter.ResumeSession emits after a successful resume, which the composition test counts
provides:
  - 'resumeSessionLocked calls the silent authenticate chain after its three gates and before the backend session/resume: one production call, every other production edit is a comment'
  - 'TestResumeRunsSilentAuthBeforeBackendResume and TestResumedCodingPlanSessionServesModelCommandAndCredentials, red on the starting commit aeec960 and green after the call'
  - 'Three parity invariants and one composition test beside them, in internal/acpfront/resumeauth_test.go'
  - 'One restoration paragraph in docs/protocol/acp-client-dialect.md and one sentence in the README, stating only source-read client rules'
affects: ['a chat the client restores through session/resume: its first resume in a process may take up to autoAuthBudget longer (7 s on Linux, 30 s on Windows)', 'the OS keyring and the z.ai PAT mint, now reachable from session/resume as well as from session/new', '261128-cww (shares README.md and internal/acpfront/auth.go; not executed yet)']

actuals:
  tokens: 15179    # chars/4 over the realized diff (aeec960..f42c343, 60714 chars over fourteen files)
  tasks: 3
  commits: 3       # measured: git rev-list --count aeec960..HEAD
plan_head_before: aeec9609014d25972796ec5eeeb0189727bcf404
plan_head_after: f42c3438a507c0e0d36190769df854217f499d2c

tech-stack:
  added: []
  patterns:
    - 'A lifecycle path that can be the first call of a fresh wrapper process runs the silent authenticate chain after its refusal gates and before the backend call whose reply becomes the recorded snapshot'
    - 'Parity invariants are labelled CONFIRM-GREEN in their comments, and a lock that gains its power only with the production change is proven by moving the change to a wrong placement'

key-files:
  created:
    - internal/acpfront/resumeauth_test.go
  modified:
    - internal/acpfront/lifecycle.go
    - internal/acpfront/auth.go
    - internal/acpfront/authbudget_unix.go
    - internal/acpfront/authbudget_windows.go
    - docs/protocol/acp-client-dialect.md
    - README.md

key-decisions:
  - 'One production call only: f.ensureSilentAuth(ctx) in resumeSessionLocked, directly after the closing gate; no retry, timer, goroutine, option or new symbol, and NewSession, the adapter and the turn machine are untouched'
  - 'The call sits after all three gates: a refused resume keeps touching nothing, locked on the wire by TestResumeRefusalsStartNoSilentAuth and by three text gates'
  - 'The dialect paragraph scopes the client rule to its session setup and names the client one other authenticate call (its grok text-task flow), because the executor found that call in the source'
  - 'The personal-provider chat 9fb0489d is named as an open gap; the production change is not widened for it'

patterns-established:
  - 'Resume authentication contract: the silent authenticate chain runs before the backend session/resume exactly as before session/create, best-effort, at most once per process on the coding-plan wiring (on the api-key wiring a silent success records no mode, so the chain re-runs per session, as it already did on session/new)'

requirements-completed: []

coverage:
  - id: D1
    description: 'A fresh wrapper process runs the silent authenticate chain before the backend session/resume: one push frame and one refresh frame, both before the single resume frame, then the coding-plan mode with exactly one PAT mint'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumeRunsSilentAuthBeforeBackendResume'
        status: pass
    human_judgment: false
  - id: D2
    description: 'On a resumed coding-plan session the model command is accepted and maps to exactly one session/setModel frame, and the follow-up turn runtime-headers ask is served the cached PAT: two asks, none unanswered, one mint'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumedCodingPlanSessionServesModelCommandAndCredentials'
        status: pass
    human_judgment: false
  - id: D3
    description: 'A silent chain that cannot start never fails the resume: the session reattaches, no authenticate traffic reaches the backend, no mode is recorded'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumeSurvivesFailedSilentAuth'
        status: pass
    human_judgment: false
  - id: D4
    description: 'The empty-id, relative-cwd and closing refusals of session/resume start no chain; only the valid resume reaches the backend'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumeRefusalsStartNoSilentAuth'
        status: pass
      - kind: other
        ref: 'Task 2 text gates G1 to G4 on the resume function body (values under Commands and Gates)'
        status: pass
      - kind: other
        ref: '.planning/tdd/261128-cwy-task2-mutations.txt (two wrong placements each fail the lock)'
        status: pass
    human_judgment: false
  - id: D5
    description: 'The logged refusal shape is reproduced on scripted resume replies: No model selected. and Unknown ACP model: OpenCodeGo/deepseek-v4.1-flash, with nothing reaching the backend'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumedUnauthenticatedSnapshotRefusesModelCommand'
        status: pass
    human_judgment: false
  - id: D6
    description: 'On an authenticated front the resumed session receives exactly one available_commands_update (composition with 261128-cwx)'
    verification:
      - kind: integration
        ref: 'internal/acpfront/resumeauth_test.go#TestResumedCodingPlanSessionEmitsOneCatalogFrame'
        status: pass
    human_judgment: false
  - id: D7
    description: 'session/new is unchanged, the production call sites number exactly two, and the session_busy, cancel-grace, steer-after-cancel, stall-recovery, orphan-recovery and resume-without-replay locks stay green'
    verification:
      - kind: other
        ref: 'Task 2 text gates G5 to G7 over the production files (values under Commands and Gates)'
        status: pass
      - kind: other
        ref: 'The named guarantee locks in .planning/tdd/261128-cwy-task3-gates.txt block [7]'
        status: pass
      - kind: other
        ref: 'go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront'
        status: pass
    human_judgment: false
  - id: D8
    description: 'The dialect document and the README state the resume path and only source-read client rules; the docs gate passes'
    verification:
      - kind: other
        ref: 'go run ./cmd/check-docs'
        status: pass
      - kind: other
        ref: 'Task 3 content gates, three sed/grep counts (.planning/tdd/261128-cwy-task3-gates.txt block [2])'
        status: pass
    human_judgment: false
  - id: D9
    description: 'On the user machine, a follow-up prompt in a chat on an account model runs after a Stop or an Orca restart'
    verification: []
    human_judgment: true
    rationale: 'Needs the rebuilt bridge installed where Orca launches it from and a real restored chat; the executor may not replace the installed bridge or restart Orca, and the cure is inferred (claims C8, C9)'

duration: 45min
completed: 2026-11-28
status: complete
---

# 261128-cwy: Silent authenticate before the backend resume Summary

**A chat that the client restores through `session/resume` now gets the silent authenticate chain before the backend resume, from one call in `resumeSessionLocked` placed after its three refusal gates; two regression tests were red on the starting commit `aeec960` and green after that call. Whether this cures the user's restored chats is inferred and stays the user's live check; one logged case is an open gap this item does not claim.**

## Performance

- **Duration:** about 45 min
- **Started:** 2026-11-28T13:47:24Z
- **Completed:** 2026-11-28T14:32Z (approximately; the last gate on the committed tree ran at 14:24Z)
- **Tasks:** 3
- **Files modified:** 14 (the seven declared files plus seven evidence files under `.planning/tdd/261128-cwy-*`)

## Root cause, with evidence labels

Both reported triggers, an Orca restart and a cancelled prompt, end in the same state: the next prompt reaches a fresh wrapper process through `session/resume`, and that path never authenticated.

1. The client ends the agent process when the person presses Stop, and stops every provider child again when the app quits or restarts. **Verified**: public Orca source at `aa7e2b6f06b` (`structured-agent-session-chat-stop.ts` L107-L114 and L190; `desktop-core-shutdown.ts` L93-L95), and the installed 1.4.280 chunk `structured-agent-session-host-assembly-Cu5vgS2s.js` for the Stop handling. The executor re-read both; see the claims table.
2. The client's session setup authenticates only from its catch arm, after a request fails with the auth-required error. **Verified**: the ACP specification's authentication page, the source at `acp-session-setup.ts` L100-L126, and the installed chunk `antigravity-chat-route-DP7u0C1q.js`. This wrapper never answers auth-required (the executor grepped the production Go code: no such answer exists).
3. So a restored chat reached the backend `session/resume` unauthenticated, and the reply's settings snapshot was recorded as the chat's catalog. **Verified** by the executor: at `aeec960` the package's production files hold one call of the silent chain, in `NewSession` (text gate count 1), and the RED run shows zero push frames before the resume.
4. What follows from that on the user's machine is **inferred**. The wrapper half is reproduced on the fake wire: a reply that cannot list the chat's model makes the chat's model command refuse with `No model selected.` or `Unknown ACP model: <provider>/<model>`, and an unauthenticated turn's credentials ask is answered with a coded -32603. That a real unauthenticated app-server answers a resume with such a reply is inferred (C8); that running the chain first puts the chat's model back for account chats is inferred (C9); for a personal api-key provider the source read leans against it and it is the open gap (C10).
5. The cancel path is not where the prompt gets stuck. `agentAdapter.Cancel` is a pure delegation (re-read by the executor); `internal/acpport/agent.go` and `internal/turn/machine.go` are unchanged from the starting commit; the session_busy, cancel-grace, steer-after-cancel, stall-recovery and orphan-recovery locks are green.

### Journal findings (the planner's local observation; kept out of the documents)

The executor did not read the user's Orca logs or journal. The plan recorded, from Orca's trace log and journal for 2026-11-27 and 2026-11-28: thirteen chats had their first prompt accepted; four prompts were rejected on the first send after the wrapper process was replaced.

| Submitted | Chat | Model | Last accepted | After | What the wrapper answered |
|---|---|---|---|---|---|
| 11-28 08:59:23 | 204ea6ed | account:zai-individual-coding-plan/GLM-5.4 | 02:11:28 | Stop, exit 02:12:01 | `No model selected.` |
| 11-28 09:05:12 | 9a32aff7 | account:zai-individual-coding-plan/GLM-5.4 | 09:01:49 | Orca restart | `No model selected.` |
| 11-28 09:06:39 | 9fb0489d | OpenCodeGo/deepseek-v4.1-flash | 11-27 22:58:47 | Orca restart | unknown-model refusal |
| 11-28 09:12:04 | aa01b568 | account:zai-individual-coding-plan/GLM-5.4 | 09:09:54 | Stop, exit 09:10:02 | `No model selected.` |

The three account-model rows are the shape this fix targets (cure inferred, C9). The personal-provider row is the open gap (C10). Every rejected prompt was answered 3.65 to 7.97 seconds after submission, before any turn started; every `agentSession.startup` in the window reached `ready`.

### Claims table (labels as the plan recorded them)

The executor re-checked only the rows marked in the last column. Everything else is inherited from the plan with its label.

| # | Claim | Label | Sources | Executor re-check |
|---|-------|-------|---------|-------------------|
| C1 | A user Stop ends the agent process, so the chat's next prompt runs in a new provider process | verified | Public Orca source at `aa7e2b6f06b` (`structured-agent-session-chat-stop.ts`: `endsSession: true`, `stopAgent(sessionId, { recorded: 'user-stop' })`, the log text `ending the agent process on Stop failed`); installed 1.4.280 chunk `structured-agent-session-host-assembly-Cu5vgS2s.js`; the user's trace | Source re-read: L77-L83, L107-L114, L190, the call chain through `structured-agent-session-host-lifetime.ts` L63 and L121, and the exit record `closed by Orca` at `structured-agent-session-child-close.ts` L45-L50. In both mounted Orca images (byte-identical chunks) the chunk carries the log text and the `stopAgent(d,{recorded:'user-stop',...})` call. The installed archive's version is 1.4.280. The trace was not re-read. The restart half rests on `desktop-core-shutdown.ts` L93-L95 and `structured-agent-session-runtime.ts` L70-L86, read in the source only |
| C2 | Orca calls `authenticate` only after a request fails with the auth-required error | verified | ACP v1 specification, protocol/v1/authentication; Orca source `acp-session-setup.ts` L100-L126; installed chunk `antigravity-chat-route-DP7u0C1q.js`, function `No` | Spec page fetched on 2026-11-28: both quoted sentences are present. Source L100-L126 re-read: the call sits in the catch arm alone. Function `No` read in both mounted images: same catch arm. One precision found: the client has one other ACP `authenticate` call, `acp-text-task.ts` L217, reached only from its grok headless text-task path; the dialect paragraph scopes the rule accordingly |
| C3 | Orca passes no request timeout for session setup | verified in the source clone only | Clone `acp-session-runtime.ts` and `acp-session-call.ts` | Source re-read: `acp-session-call.ts` L17 and L22, `acp-session-runtime.ts` L130 and L160. Not read in the installed bundle |
| C4 | Orca applies the chat's model through a hidden `/model` prompt before the person's message, and a refused command rejects that message | verified | Clone `acp-model-command.ts`, `acp-prompt-failure.ts`, `acp-structured-turns.ts`; installed chunk `agent-session-failure-words-B3JzmX85.js`; the user's journal | Source re-read: `acp-model-command.ts` L35-L75 (the prompt at L54, the refusal error at L23-L28 and L67); `acp-structured-session-adapter.ts` L124-L150 (the model options are applied before the person's prompt is dispatched); `acp-structured-turns.ts` L275-L287. The installed chunk exists in both mounted images and carries both reason templates. The journal was not re-read |
| C5 | At the starting commit the resume path performs no authentication | verified | Code: one call site of the silent chain, in `NewSession` | Confirmed: text gate count 1 at `aeec960`; the RED run shows 0 push frames before the resume |
| C6 | With no recorded mode the backend's credentials ask is answered with a coded -32603 under the coding-plan wiring | verified | Code and the fake wire | Observed in the RED output: -32603 `interaction/requestProviderRuntimeHeaders: api key not configured (set ZCODE_ACP_API_KEY or pass the api key at authenticate)` |
| C7 | The backend builds the resume reply's model list from the process's provider list and the session's own selection; the resume params carry no model field | verified in the ZCode source clone only | ZCode clone at `a60ba6a7e5a0` | None |
| C8 | The logged refusals come from the resumed session's snapshot, which an unauthenticated app-server filled | inferred; its wrapper half is verified by test | Wrapper half: `promptModelSlash` and the contrast test. Reply half: C4, C5, C7, C13 | The wrapper half only: both arms of the contrast passed before and after the production call. The reply half stays inferred; the real resume reply was never captured |
| C9 | Running the chain before the resume puts the chat's model back into the snapshot for the account family | inferred | The code's own contracts and parity with `session/new` | None; not observed live |
| C10 | The same holds for personal api-key providers such as the `OpenCodeGo` chats | inferred, and the source read leans against it | The chain's overlay replaces the account layer only (C13); personal providers sit in the personal config layer (C14) | None. Open gap |
| C11 | The wrapper's own stderr is not persisted on this machine | verified as a local observation | The trace files and the daemon log | None; no log was read |
| C12 | Every first prompt after a process replacement was rejected and every first prompt of a new chat was accepted | verified as a local observation | Orca journal | None |
| C13 | In a fresh process the account layer starts fail-closed until the first account facts arrive | verified in the ZCode source clone only | ZCode clone: `sources.ts`, `provider-registry-runtime.ts` | None |
| C14 | Personal api-key providers come from the personal config layer, not the account layer | verified in the ZCode source clone only | ZCode clone: `provider-config-runtime.ts`, `sources.ts` | None |

**What remains inferred:** C8, C9 and C10. **Verified in a source clone only and not re-read:** C3, C7, C13, C14. The fix's rationale rests on C8 and C9, which only the user's live check can settle.

## Accomplishments

- A chat restored in a fresh wrapper process is authenticated before the backend resume: one push frame and one refresh frame precede the single `session/resume` frame, and the process then reads the coding-plan mode with one PAT mint.
- On a resumed session the model command is accepted and the follow-up turn's credentials ask is served the cached PAT.
- A chain that cannot start never fails the resume, and every refusal of the resume still starts no chain.
- `session/new`, the adapter and the turn machine are unchanged; the three affected packages pass under the race detector and the strict linter reports zero issues.
- The protocol dialect document and the README state the resume path, citing only source-read client rules.

## Task Commits

1. **Task 1: Add the failing resume authentication regressions (RED)** - `f2422a4` (test)
2. **Task 2: Run the silent authenticate before the backend resume (GREEN)** - `6aeda3f` (feat)
3. **Task 3: Document the restoration path and run the full gates** - `f42c343` (docs)

Starting commit `aeec960` (recorded in `.planning/tdd/261128-cwy-base.txt`); three commits measured.

## Files Created/Modified

- `internal/acpfront/resumeauth_test.go` (new) - six tests and their helpers.
- `internal/acpfront/lifecycle.go` - `resumeSessionLocked` calls the silent chain after the closing gate and before the backend resume, under a four-line comment; `ResumeSession`'s doc comment names the chain.
- `internal/acpfront/auth.go` - `ensureSilentAuth`'s doc comment names the restored chat and the reason the client never authenticates it. Comment only.
- `internal/acpfront/authbudget_unix.go`, `internal/acpfront/authbudget_windows.go` - the `autoAuthBudget` comments name both lifecycle paths; their text is otherwise unchanged, re-wrapped only.
- `docs/protocol/acp-client-dialect.md` - one paragraph appended to "Session restoration".
- `README.md` - one sentence added to the "Session restoration" paragraph.
- `.planning/tdd/261128-cwy-base.txt`, `-task1-red.txt`, `-task1-red.json`, `-task2-green.txt`, `-task2-mutations.txt`, `-task3-gates.txt`, `-changed.txt` - evidence.

## TDD Gate Compliance

| RED | GREEN | REFACTOR | Status |
|-----|-------|----------|--------|
| `f2422a4` | `6aeda3f` | none needed (Task 3 is documentation and gates) | Pass |

- The RED commit touches `internal/acpfront/resumeauth_test.go` (`*_test.go`).
- The GREEN commit descends from the RED commit, and no `feat(261128-cwy)` commit precedes the test.
- The TDD runtime gate was checked before the implementation step: failing-test commit present, RED evidence `RED_EVIDENCE_OK`, semantic assessment passed, no implementation commit yet.

### RED

- **Test written:** six tests in `internal/acpfront/resumeauth_test.go`; the targets are `TestResumeRunsSilentAuthBeforeBackendResume` and `TestResumedCodingPlanSessionServesModelCommandAndCredentials`.
- **Why they failed:** a fresh process resumed without authenticating, so the back leg carried no push frame before `session/resume`, and the turn's runtime-headers ask was answered with a coded error.
- **Command and result:** `go test -race -count=1 -run '^(TestResumeRunsSilentAuthBeforeBackendResume|TestResumedCodingPlanSessionServesModelCommandAndCredentials|TestResumeSurvivesFailedSilentAuth|TestResumeRefusalsStartNoSilentAuth|TestResumedUnauthenticatedSnapshotRefusesModelCommand|TestResumedCodingPlanSessionEmitsOneCatalogFrame)$' -v ./internal/acpfront`, exit 1.
  - `--- FAIL: TestResumeRunsSilentAuthBeforeBackendResume (0.11s)` at resumeauth_test.go:440: "the silent authenticate chain did not run before the resume: 0 provider/updateAccountConfig frame(s) on the back leg (want exactly 1, preceding session/resume)".
  - `--- FAIL: TestResumedCodingPlanSessionServesModelCommandAndCredentials (0.15s)` at resumeauth_test.go:470: "the turn's runtime-headers ask was answered with a coded error (-32603 "interaction/requestProviderRuntimeHeaders: api key not configured (set ZCODE_ACP_API_KEY or pass the api key at authenticate)") — the process never authenticated, so no PAT could be served".
  - Both messages are the ones the plan recorded, character for character.
- **Classifier:** `gsd_run check tdd-red-evidence .planning/tdd/261128-cwy-task1-red.json --raw` returned `RED_EVIDENCE_OK` (8 test results: 6 pass, 2 fail; target matched; format go-test; no report errors).
- **Semantic assessment:** genuine RED. The package compiled and loaded; the target ran and failed on the planned frame-order assertion, and the front's log line "session resumed session=sess_cpc1" precedes the failure, so the resume itself succeeded. The second target failed on the planned credentials assertion. The four passing tests passed for their planned reasons (see the next section). No compile, fixture or unrelated failure, and no race report.
- **Evidence:** `.planning/tdd/261128-cwy-task1-red.txt` (command, exit code, unmodified console output) and `.planning/tdd/261128-cwy-task1-red.json` (the same output byte for byte in its `output` field; the executor compared the two with `cmp`).

### GREEN

- **Implementation:** one call, `f.ensureSilentAuth(ctx)`, in `resumeSessionLocked` directly after the closing gate and directly before the backend resume call. Every other production edit is a comment.
- **Result:** the same six tests pass under the race detector; the verbose run shows `--- PASS` for each, and the front's log now shows the chain starting on the resume ("silent coding-plan authenticate failed (proceeding unauthenticated)" in the two tests whose probe is scripted to fail, once per valid resume).
- **Evidence:** `.planning/tdd/261128-cwy-task2-green.txt` (the verbose six, the gate command verbatim, the three package race suites, lint of the three packages).

### REFACTOR

None. Task 3 changed documentation only.

## Commands and Gates

Every command ran from the repository root on the working tree that its task then committed. All gate values the plan annotates with a HEAD baseline were measured at `aeec960` before any edit and matched the plan's notations.

**Task 1 (RED)**

| Command | Result |
|---------|--------|
| The RED command above | exit 1, the two planned failures |
| `gsd_run check tdd-red-evidence .planning/tdd/261128-cwy-task1-red.json --raw` | `RED_EVIDENCE_OK` |
| `ls internal/acpfront/resumeauth_test.go \| grep -c .` | 1 (want >= 1) |
| `git diff --quiet -- <the six production and documentation files>` | exit 0 (no production or documentation change) |
| `go test -race -count=1 -run '^(TestOrcaCapabilityGateUsesResume\|TestResume\|TestSilentAuthFillsCatalogOnNewSession\|TestSilentAuthKeyringFailureStillOpens\|TestSteerAfterCancelOnResumedSession\|TestModelSlashNoModelRefusal\|TestModelSlashUnknownRefusalByteLocked)$' ./internal/acpfront` | ok 6.225 s |
| `git ls-files --error-unmatch <the test file and three evidence files>` | exit 0 after the commit |
| Planning-directory gate (`git ls-files` on this item's planning directory) | exit 0; nothing tracked |
| `golangci-lint run ./internal/acpfront/...` (added by the executor) | 0 issues |

**Task 2 (GREEN)** - recorded in `.planning/tdd/261128-cwy-task2-green.txt`

| Command | Result |
|---------|--------|
| The six new tests, verbose | all `--- PASS`, ok 2.483 s |
| The focused gate command verbatim | ok 2.472 s |
| `ensureSilentAuth` count in the `resumeSessionLocked` body | 1 (want exactly 1) |
| Ordering gate (call after the closing gate, before the backend resume call) | 1 (want 1) |
| `filepath.IsAbs(cwd)` count in the body | 1 (want exactly 1) |
| `f.isClosing(sessionID)` count in the body | 1 (want exactly 1) |
| `ensureSilentAuth` count in the `NewSession` body | 1 (want exactly 1) |
| Production files other than `front.go` and `lifecycle.go` holding the call | 0 (want 0) |
| Call count over every production file of the package | 2 (want exactly 2) |
| `session/resume` in `authbudget_unix.go`, in `authbudget_windows.go` | 1, 1 (want >= 1) |
| `go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront` | ok 5.091 s, 7.906 s, 126.153 s, no race report |
| `golangci-lint run ./internal/acpfront/... ./internal/acpport/... ./internal/turn/...` | 0 issues |
| `git ls-files --error-unmatch .planning/tdd/261128-cwy-task2-green.txt` | exit 0 after the commit |

**Task 3 (documentation and full gates)** - recorded in `.planning/tdd/261128-cwy-task3-gates.txt`

| Command | Result |
|---------|--------|
| `go run ./cmd/check-docs` | exit 0 |
| `silent authenticate` count in the Session restoration section | 1 (want >= 1) |
| `auth-required` count in the same section | 2 (want >= 1) |
| `silent` count in the README restoration paragraph | 1 (want >= 1) |
| `go build ./...` | exit 0 (the repository-root binary from 2026-11-24 was not rewritten) |
| `go vet ./...` | exit 0 |
| `golangci-lint run` (whole repository) | 0 issues |
| `go run ./cmd/scan-secrets` (the CI secret-scan job; added by the executor) | exit 0, on the working tree and again on the committed tree |
| The named guarantee locks (the plan's 19-test command) | ok 6.953 s, 1.686 s; each of the 19 names was confirmed to exist in the sources |
| `go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront` | ok 5.114 s, 7.918 s, 126.257 s, no race report |
| Scope gate, verbatim, before the Task 3 commit | exit 0; 13 tracked paths, all declared files or this item's evidence |
| Scope gate, verbatim, on the committed tree | exit 0; 14 paths (the same plus the list file itself), none outside the exemptions |
| Planning-directory gate | exit 0; this item's PLAN.md and SUMMARY.md are not tracked |

`go.mod`, `go.sum`, `internal/acpport/agent.go` and `internal/turn/machine.go` are unchanged from the starting commit.

### Mutation checks of the refusal lock (added by the executor)

Recorded in `.planning/tdd/261128-cwy-task2-mutations.txt`. The executor moved the single call to each wrong placement, ran the refusal lock, captured the output, and restored the file (its SHA-256 after restoration equals the one before the first mutation).

| Placement | `TestResumeRefusalsStartNoSilentAuth` |
|-----------|---------------------------------------|
| Before every gate | fails: "an empty-id or relative-cwd refusal started the silent authenticate chain: 2 keyring probe call(s), want 0" |
| Before the closing gate alone | fails: "a resume refused while closing started the silent authenticate chain: 2 keyring probe call(s) after the refusals, want 1" |

Both messages are the ones the plan recorded from its scratch runs.

## The four tests that pass before and after the production call

| Test | What it proves | What it does not prove |
|------|----------------|------------------------|
| `TestResumeSurvivesFailedSilentAuth` (a parity invariant, CONFIRM-GREEN by design) | When the keyring probe fails, the resume succeeds, no authenticate traffic reaches the backend and no mode is recorded | That the resume calls the chain at all: before the production call it passes because nothing is called. Nothing about a real keyring on any platform |
| `TestResumeRefusalsStartNoSilentAuth` (a parity invariant, CONFIRM-GREEN by design) | The empty-id, relative-cwd and closing refusals leave the keyring-probe count unchanged and only the valid resume reaches the backend | Before the production call it is vacuous: its power arrived with the call, which the two mutation checks above show. It is timing-based by design (a resume 100 ms into a 600 ms closing window, the pattern `TestResumeRejectedWhileClosing` already uses). It does not cover an empty cwd (the existing `TestResumeRejectsRelativeCwd` does) |
| `TestResumedUnauthenticatedSnapshotRefusesModelCommand` (the contrast, a parity invariant, CONFIRM-GREEN by design) | On a scripted reply that binds no model the model command refuses with `No model selected.`; on one that lists a sibling only it refuses with `Unknown ACP model: OpenCodeGo/deepseek-v4.1-flash`; nothing reaches the backend in either arm | That a real app-server answers a resume with such a reply (C8), and anything about the cure (C9). Each reply is a scripted premise, never a captured reply |
| `TestResumedCodingPlanSessionEmitsOneCatalogFrame` (the composition test) | On an authenticated front the resumed session receives exactly one `available_commands_update`; the chain's registry patch neither duplicates nor swallows it | It needs the resume catalog emission of 261128-cwx (`cdbad2e`, on this branch) and says nothing without it. That a duplicated emission fails it is the planner's scratch observation; the executor did not mutate `internal/acpport/agent.go` to repeat it. It does not prove the frame arrives inside any client time window |

The accepted model command inside the second RED target is itself a parity invariant: the fake's reply lists the account catalog whatever the authentication state, so that check cannot fail when the fix is absent.

## Lock scope of the regressions

The two RED-to-GREEN tests lock: the frame order on the back leg (one push and one refresh, both before the single resume frame), the coding-plan mode after the resume, exactly one PAT mint, exactly one `session/setModel` frame for the resumed session, the turn's credentials answer (`headersApplied` true with the fixture PAT), exactly two runtime-headers asks with none left unanswered.

They do **not** lock, and no test does:

- what a real backend replies to a resume of the user's chats, or that the chat's model is listed there after the chain (inferred, C8 and C9);
- the latency of a real first resume (it may take up to `autoAuthBudget` longer: 7 s on Linux, 30 s on Windows; threat-model row T-03, accepted);
- a second resume after a successful chain: by code the mode gate makes the call a no-op, but no test counts the keyring reads across two successful resumes.

## Decisions Made

- Followed the plan as specified. The production change is the one call the plan prescribes, at the place it prescribes.
- The dialect paragraph scopes the client rule to its session setup and names the client's one other `authenticate` call, because the executor found that call in the source; see execution note 6.

## Deviations from Plan

**No Rule 1-4 deviation.** Nothing was fixed, added or restructured outside the plan: no bug was found, no functionality was missing, nothing blocked a task, and no architectural choice arose.

### Execution notes (choices inside the plan's scope, listed so the coordinator can judge them)

1. **One helper beyond the plan's list.** `resumeWhileClosing` (the close goroutine, the 100 ms wait, the refused resume and the wait for the close result) was extracted so `TestResumeRefusalsStartNoSilentAuth` stays under the linter's 60-line function limit without a suppression directive. Its content is the sequence the plan describes.
2. **One literal changed for the linter.** The relative cwd in the refusal lock is `relative/restored-cwd`, not `relative/path`: with `relative/path` the package-wide `goconst` linter reported three occurrences and flagged two neighbouring test files. The value is arbitrary to the assertion.
3. **Evidence files beyond those the plan names.** `.planning/tdd/261128-cwy-task2-mutations.txt` (the two wrong-placement checks), `.planning/tdd/261128-cwy-task3-gates.txt` (the Task 3 gate record) and `.planning/tdd/261128-cwy-changed.txt` (written by the plan's own scope-gate command). All sit under the evidence prefix the scope gate exempts and were committed with the task that produced them.
4. **Lint and the secret scan ran outside the plan's placement.** Lint ran during Task 1 as well as Task 2, and `go run ./cmd/scan-secrets` (a CI job, not a plan gate) ran in Task 3.
5. **The four-line comment wraps at 106 to 109 columns**, wider than the file's usual 80, to hold all four of the plan's statements in the four lines the plan asks for; the limit is 120.
6. **The dialect paragraph is narrower than the plan's sentence.** The plan's point 2 reads "Orca calls authenticate only after a request fails with the auth-required error". The source at `aa7e2b6f06b` holds one other ACP `authenticate` call, in the client's grok text-task flow (`acp-text-task.ts` L213-L218), which never applies to this card. The paragraph therefore says "Orca's session setup calls `authenticate` only after ...", names that other call, and cites the source lines for the restart half of point 1 (`desktop-core-shutdown.ts` L93-L95) and for "before the person's message" (`acp-structured-session-adapter.ts` L124-L150), which the executor read. Every provenance tag sits whole on one line, so the docs gate's grammar check validates it.
7. **Starting commit.** The plan was written against `07d1152`; this item started from `aeec960`, the same tree plus the commits of 261128-cwv and 261128-cwx, as the plan's base-record instruction anticipates. Every HEAD-annotated gate matched its baseline there.
8. **The defect ledger was not written.** `.planning/WINDOWS.md` is outside this item's scope-gate exemptions. The proposed row is under "Notes for the Coordinator".

## Issues Encountered

None that changed the outcome. Two slips were caught before anything was committed: the first lint run reported the `goconst` occurrence (fixed before the RED evidence was recorded), and the first draft of the dialect paragraph split "silent authenticate" across two lines, so the plan's line-based content gate read 0; the paragraph was re-wrapped.

## Known Stubs

None. A scan of the added lines finds no TODO, FIXME, placeholder, skipped test or suppression directive.

## Threat Flags

None. No file changed here introduces a network endpoint, an auth path, a file access pattern or a schema change beyond what the plan's threat model lists. The register's mitigations hold:

- T-01: the chain runs only after the three gates, bounded by `autoAuthBudget`, at most once per process on the coding-plan wiring (on the api-key wiring a silent success records no mode, so the chain re-runs per session, as it already did on session/new); one push, one refresh and one mint are pinned.
- T-02: a failed chain retries on the next resume under the same budget; after a successful one the mode gate makes the call a no-op on the coding-plan wiring (by code), while the api-key wiring re-runs its chain per session.
- T-03, T-04: accepted as planned.
- T-05: a mode is recorded only on a proven read-back; the failed-chain test pins the none mode and zero authenticate traffic.
- T-SC: `go.mod` and `go.sum` are unchanged; nothing was installed.

## User Setup Required

None for configuration. The user's live check is below.

## Human Check (user-run; not performed by the executor)

After the batch lands and the rebuilt `zcode-acp` is installed where Orca launches it from:

1. In a chat on an account model, press Stop while a prompt runs, then send a follow-up prompt. Expected: it runs.
2. Restart Orca, reopen an existing chat on an account model and send a follow-up prompt. Expected: it runs. The first resume in the new process may take a few seconds longer.

This is the inferred cure (C9), so it is the live check.

## Open observations (not verified by this item)

- **Open gap: the personal-provider chat `9fb0489d`** (2026-11-28 09:06:39, model `OpenCodeGo/deepseek-v4.1-flash`, refused with the unknown-model text; claim C10). The chain pushes the account overlay only, and personal api-key providers sit in the personal config layer, which that overlay does not touch (C13, C14, read in the ZCode source clone only). Unchecked: whether the chain's registry refresh changes what a resumed personal-provider session lists, and what that chat's real reply carried. If a follow-up in that chat is still refused after the batch lands, that is a separate defect; the next step is capturing that chat's real `session/resume` reply.
- **The exact shape of the real `session/resume` reply**, which was never captured (C8).
- **The live behaviour on the user's machine** (C9): the user's step, above.
- **The three tests the plan could not run live** are covered by the fake wire only: the wrapper half of the logged refusals, the credentials answer on a resumed turn, and the single catalog frame after an authenticated resume.

## Notes for the Coordinator (outside this item)

- **Proposed ledger row, not written by the executor** (`gsd_run windows append --kind unrun-verify --phase 261128-cwy --file internal/acpfront/lifecycle.go`): "Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a fresh wrapper process runs the silent authenticate chain before the backend session/resume (6aeda3f). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, a follow-up prompt in a chat on an account model runs after a Stop or an Orca restart (inferred, claims C8 and C9). Open gap, not claimed by this item: the personal-provider chat 9fb0489d (OpenCodeGo/deepseek-v4.1-flash), claim C10." No stub, skipped test or Rule 1-4 deviation needs a row.
- **Merge note for 261128-cww.** This item changed the `ensureSilentAuth` doc comment in `internal/acpfront/auth.go` (not the function cww plans to comment, `wantModelsFromSnapshot`), and added three lines to the README's "Session restoration" paragraph (cww plans a Troubleshooting entry). Both documents also carry the 261128-cwx text, which this item left intact.
- **Re-running the scope gate modifies a tracked file.** The plan's gate command redirects `git diff --name-only` into `.planning/tdd/261128-cwy-changed.txt`, which is committed with the 13-path list it produced before the Task 3 commit. A re-run on the committed tree rewrites it with 14 paths (the same plus the list file itself) and shows it as modified; the gate still exits 0 and every path is inside the exemptions. The executor ran that re-run and restored the committed list.
- **The 261128-cwx duplicated-emission claim was not repeated.** `TestResumedCodingPlanSessionEmitsOneCatalogFrame` is green on this branch, and the executor's mutation checks stayed inside `internal/acpfront/lifecycle.go`.
- **Local time note.** The wall clock on this machine runs three hours ahead of UTC; the evidence files carry local timestamps and this SUMMARY carries UTC.
- **Coordinator corrections after verification (wording only, no code).** At the verifier's request: must-have truth 3 no longer calls the credentials-ask clause green before the fix (without the fix that test fails on exactly that clause), and "once per process" is now scoped to the coding-plan wiring in the plan's trust boundary and threat rows T-01/T-02 and here. On the api-key wiring a silent success records no mode, so the chain re-runs on every session/new and now on every session/resume; that re-run path has no dedicated test and is an observation, not a claimed guarantee.

## Self-Check: PASSED

- Files exist: `internal/acpfront/resumeauth_test.go`, the six other declared files, and the seven evidence files under `.planning/tdd/261128-cwy-*`.
- Commits are ancestors of HEAD: `f2422a4`, `6aeda3f`, `f42c343`.
- The working tree holds no change of this item: only the untracked planning directories remain (this item's, the batch's, and the other items').

---
*Quick item 261128-cwy, batch 261128-cwu*
*Completed: 2026-11-28*

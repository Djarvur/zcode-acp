---
phase: 261128-cwy
verified: 2026-11-28T14:49:15Z
status: human_needed
score: 9/9 must-haves verified
covered_files: [".planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/261128-cwy-PLAN.md", ".planning/quick/261128-cwy-fix-after-orca-is-restarted-the-session-is-restored-through/261128-cwy-SUMMARY.md", ".planning/tdd/261128-cwy-base.txt", ".planning/tdd/261128-cwy-changed.txt", ".planning/tdd/261128-cwy-task1-red.json", ".planning/tdd/261128-cwy-task1-red.txt", ".planning/tdd/261128-cwy-task2-green.txt", ".planning/tdd/261128-cwy-task2-mutations.txt", ".planning/tdd/261128-cwy-task3-gates.txt", "README.md", "docs/protocol/acp-client-dialect.md", "internal/acpfront/auth.go", "internal/acpfront/authbudget_unix.go", "internal/acpfront/authbudget_windows.go", "internal/acpfront/lifecycle.go", "internal/acpfront/resumeauth_test.go"]
covered_digest: "v4:sha256:bbd2dbfa28d652943a76464bdf175c5ccb96b25bc22bffdfae5d0bfc64919522"
behavior_unverified: 1
overrides_applied: 0
behavior_unverified_items:
  - truth: "Item-goal outcome (not one of the plan's nine must-haves): in a chat on an account model, a follow-up prompt runs after a Stop and after an Orca restart, through the real client and the real app-server"
    test: "With the rebuilt zcode-acp installed where Orca launches it from: press Stop on a running prompt in an account-model chat and send a follow-up; then restart Orca, reopen an existing account-model chat and send a follow-up"
    expected: "Both follow-ups run: the client's hidden model command is accepted and the turn's credentials ask is served; the first resume in a new process may take up to autoAuthBudget longer (7 s on Linux, 30 s on Windows)"
    why_human: "The code is present and wired and the wrapper half is locked on the fake wire, but what the real app-server answers to session/resume after the chain was never captured (plan claims C8 and C9 are inferred); a live run is forbidden for this batch and the installed bridge may not be replaced by an agent"
human_verification:
  - test: "Install the rebuilt zcode-acp where Orca launches it from. In a chat on an account model, press Stop while a prompt runs, then send a follow-up prompt."
    expected: "The follow-up runs (model command accepted, turn served). The first resume in the new process may take a few seconds longer."
    why_human: "Needs the installed bridge, the real Orca and the real app-server; the cure is inferred (C8, C9) and no test can show the real session/resume reply."
  - test: "Restart Orca, reopen an existing chat on an account model, send a follow-up prompt."
    expected: "It runs."
    why_human: "Same as above; this is the restart trigger of the item goal."
  - test: "DECISION plus live check for the open gap: after a restart, send a follow-up in a chat on a personal api-key provider (journal row 9fb0489d, OpenCodeGo/deepseek-v4.1-flash)."
    expected: "DECISION NEEDED: confirm the descope is acceptable and track it. If the follow-up is still refused, treat it as a separate defect and capture that chat's real session/resume reply. The root cause of that row is not established and may not be authentication-related at all."
    why_human: "The plan's own source read leans against the fix covering it (claim C10): the chain pushes the account overlay only, and personal providers sit in the personal config layer. Only the real reply settles it."
  - test: "In a restored chat, notice the delay before the first prompt starts and whether the slash-command list still appears in Orca's composer."
    expected: "A few seconds at most; the command list appears."
    why_human: "Timing in the real client. The catalog frame of 261128-cwx now follows the chain, and the composition test proves one frame, not that it arrives inside the client's discovery window."
---

# Quick item 261128-cwy: Silent authenticate before the backend resume — Verification Report

**Item goal:** Fix: after Orca is restarted (the session is restored through session/resume) or after the current prompt is cancelled (session/cancel), the agent cannot continue its work: a follow-up prompt does not run or stalls. Reproduce on the fake wire, find the root cause in the resume and cancel paths, fix it, and add regression tests.
**Verified:** 2026-11-28T14:49:15Z
**Status:** human_needed
**Re-verification:** No — initial verification (no previous VERIFICATION.md)
**Under verification:** branch `fix/acp-orca-ask-models-commands-resume`, commits `f2422a4`, `6aeda3f`, `f42c343` on top of `aeec960` (HEAD `f42c343`, working tree clean).

## Goal Achievement

### Plan must-haves (`must_haves.truths`, the contract)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | A restored session in a fresh process runs the silent chain before the backend resume; one `provider/updateAccountConfig` and one `provider/refreshRegistry` frame, both before the single `session/resume` frame | ✓ VERIFIED | `TestResumeRunsSilentAuthBeforeBackendResume` PASS (my `-race` run). Call at `lifecycle.go:110`, backend call at `:112`; text gates G1, G2, G7 at expected values |
| 2 | After the resume the process reads the coding-plan mode; a turn's runtime-headers ask is answered `headersApplied` true with the cached PAT, no mint beyond the eager one | ✓ VERIFIED | `TestResumedCodingPlanSessionServesModelCommandAndCredentials` PASS; `assertTurnCredentialsAnsweredWithPAT`, `pat.count() == 1`; harness uses the production `hostsvc.PatHeadersSource` responder |
| 3 | Parity invariant on a catalog-listing scripted reply: model command accepted with `end_turn`, exactly one `session/setModel` frame, the turn's credentials ask served | ✓ VERIFIED (wording caveat, see W1) | PASS after the call. RED output shows the model command resolved `end_turn` before the call, but the credentials clause was NOT green before it (RED at `resumeauth_test.go:470`) |
| 4 | Contrast: unbound reply refused with -32603 `No model selected.`; sibling-only reply refused with `Unknown ACP model: <provider>/<model>`; nothing reaches the backend in either arm | ✓ VERIFIED | Both subtests PASS; `assertRefusalCarriage` requires `data.details` byte-exact. Constants match `front.go:721-722` and the client's own matchers (`omp-dialect.ts` L154-156 at `aa7e2b6f06b`) |
| 5 | A chain that cannot start never fails the resume; the session reattaches, reads no mode, puts no authenticate traffic on the back leg | ✓ VERIFIED | `TestResumeSurvivesFailedSilentAuth` PASS. `ensureSilentAuth` has no return value and derives only a child context (`auth.go:731-756`) |
| 6 | Every refusal arm (empty id, relative cwd, closing) starts no chain; only the valid resume reaches the backend | ✓ VERIFIED | `TestResumeRefusalsStartNoSilentAuth` PASS. Its sensitivity to a wrong placement follows from its own assertions and is recorded in `261128-cwy-task2-mutations.txt`, whose restored-file hash equals the committed `lifecycle.go` |
| 7 | `session/new` unchanged; a front without auth machinery resumes with exactly two backend requests, resume then subscribe, zero replay | ✓ VERIFIED | `front.go` untouched by the item. `TestOrcaCapabilityGateUsesResume` PASS; it builds `acpfront.New(conn)` with no options and asserts exactly two requests in order |
| 8 | The session_busy -32003, bounded cancel grace, steer-after-cancel, stall recovery and orphan recovery locks stay green | ✓ VERIFIED | The plan's 19-lock command PASS (12 acpfront, 7 turn); every name exists; no lock test file modified by the item |
| 9 | Nothing in `internal/acpport/agent.go` or `internal/turn/machine.go` changes; an authenticated front's resumed session receives exactly one catalog frame | ✓ VERIFIED | Both files byte-identical to `aeec960`. `TestResumedCodingPlanSessionEmitsOneCatalogFrame` PASS through `acpport.NewAgent(front)` |

**Score:** 9/9 plan must-haves verified. Every one has a passing behavioural test from my own run; none is present-but-behavior-unverified.

### Item-goal outcome (derived from the goal text; not plan must-haves)

| # | Outcome | Status | Evidence |
|---|---------|--------|----------|
| G1 | A follow-up prompt in a restored chat on an account model runs after a Stop and after an Orca restart | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | Fix present and wired; wrapper half locked on the fake wire. The real app-server's `session/resume` reply after the chain was never captured (C8, C9 inferred). Cannot be exercised in this batch |
| G2 | The same for a chat on a personal api-key provider after a restart (journal row 9fb0489d) | ? UNCERTAIN | The plan names it an open gap (C10) and does not claim it. Root cause for that row is not established |

**Goal-level score:** 0/2 (1 behavior-unverified, 1 uncertain). These drive the `human_needed` status.

### What I confirmed about the production change

- **Exactly one behavioural line.** Across every production `.go` file in the diff, the only changed non-comment line is `+	f.ensureSilentAuth(ctx)`. Everything else in the four production files is comment text.
- **Placement.** Inside `resumeSessionLocked`: empty-id gate L85, relative-cwd gate L93, closing gate L102, the call L110, the backend `conn.Call(ctx, zcode.MethodSessionResume, …)` L112.
- **No half-resumed session.** Nothing is recorded for the resumed session before the backend reply; `recordCwd`, `recordSettingsUnchecked` and the machine registration all follow it, each with its pre-existing drop path on failure. The item changed none of that.
- **A failed chain cannot fail the resume.** `ensureSilentAuth` returns nothing, logs failures, and cancels only its own child context.
- **The chain takes no session stripe.** It runs while the caller holds the resumed session's stripe (`ResumeSession` L73), but its probe uses raw `f.conn.Call`; nothing in the chain can collide with that stripe.
- **The registry patch cannot duplicate the command catalog.** `runCatalogRefresh` exits at once through `hasActiveCatalogSession` while no session has recorded settings, and a live refresh publishes config-option notes only (`catalogrefresh.go:146, 638-639`); the sole production emitter of a catalog note is `agent.go:614`.
- **Untouched:** `internal/acpport/agent.go`, `internal/turn/machine.go`, `go.mod`, `go.sum` (identical to `aeec960`).

### Root-cause evidence, independently re-read (read-only, structural columns only)

The diagnosis for the cancel trigger rests on the planner's reading of the user's Orca logs. I re-checked its shape without printing any prompt text or credential:

- **Orca trace** (`main.trace.ndjson`, `.1`), window 2026-11-27..28 UTC: 19 `agentSession.provider-exit` rows, 4 with `user-stop`, all 19 `closed by Orca`; 20 `agentSession.startup` rows, 20 reaching `ready`. Each `user-stop` exit is followed by a new startup (for example 23:12:01 → 05:59:26 UTC and 06:10:02 → 06:12:12 UTC; the plan's table is UTC+3). So a follow-up after Stop does reach a fresh process; the cancel-path code of the old process cannot be where it stalls.
- **Orca journal** (`journal_submission_attempts`, opened immutable; enum and timestamp columns only): since 2026-11-27 local, 65 submissions = 59 accepted + 6 rejected; no dispatch state other than accepted/rejected exists, so nothing is recorded as stalled. The six rejected rows match the plan's table by time and session prefix, including the four counted rows at 08:59:23, 09:05:12, 09:06:39 and 09:12:04 on 11-28.
- **Client source** (`/home/nil/DiskD/W/Djarvur/orca` at `aa7e2b6f06b`, read only): all eight ranges cited in the committed paragraph hold. `authenticate` sits in the catch arm alone (`acp-session-setup.ts` L100-126) and is rethrown when the launch method is not advertised; its runtime wrapper has exactly two callers (session setup, grok text-task at `acp-text-task.ts` L213-218); Stop calls `stopAgent(sessionId, { recorded: 'user-stop' })` with `endsSession: true`; the model is applied as a prompt before dispatch; session setup passes no timeout; `reason: 'closed by Orca'` at `child-close.ts` L45-50.
- **ACP specification** (https://agentclientprotocol.com/protocol/v1/authentication, fetched 2026-11-28): both quoted sentences are present verbatim.

### RED, established without editing files

The coordinator asked that RED be reasoned from the evidence and the assertions rather than by re-running a mutation. Binding the evidence to git:

- Commit `f2422a4` adds the test and the RED evidence, and the four production files there are byte-identical to base `aeec960`; `resumeSessionLocked` holds 0 chain calls, the package's production files hold 1 (in `NewSession`).
- The test file is byte-identical from `f2422a4` through `f42c343`, so the assertions that pass now are the ones that failed then.
- Failure lines 440 and 470 are the `assertAuthChainPrecedesResume` and `assertCredentialsAskServed` call sites; the messages match the assertion text exactly.
- Deduction from the tree: the only production emitter of `provider/updateAccountConfig` is `hostsvc.PushEnvelope`, called only from the two chain arms (its third wrapper `PushSnapshot` has no caller). The test calls neither `NewSession` nor `Authenticate`, so zero push frames — and the recorded message — are forced. With mode `None`, `PatHeadersSource` delegates to the empty-key fallback, whose message `api key not configured (set ZCODE_ACP_API_KEY or pass the api key at authenticate)` exists at `hostsvc/snapshot.go:486`.
- `gsd_run check tdd-red-evidence .planning/tdd/261128-cwy-task1-red.json --raw` → `RED_EVIDENCE_OK` (my run).

The two wrong-placement mutation runs were likewise not re-executed; their recorded counts (2 vs 0; 2 vs 1) are what the test's assertions produce under those placements.

### Executor-reported choices, judged on merits

| Choice | Verdict | Basis |
|--------|---------|-------|
| Extra helper `resumeWhileClosing` | Accepted | Contains exactly the sequence the plan describes; keeps the test under the 60-line lint limit without a suppression |
| Literal `relative/restored-cwd` instead of `relative/path` | Accepted | The base already holds two `"relative/path"` occurrences; the plan's literal would be the third and cross `goconst`. Value is arbitrary to the assertion |
| Three evidence files beyond those named | Accepted | All under the exempt prefix, all substantive. Two are beyond the plan's named list; the scope gate's list file is named in the plan's exemption text |
| Comment wraps at 106–109 columns | Accepted | Limit is 120; cosmetic only |
| Dialect paragraph narrower than the plan's sentence | Accepted — it is a correction | The plan's sentence ("Orca calls authenticate only after…") would be false: the source has one other call. The paragraph's scoping is accurate |
| Lint and secret scan outside the plan's placement | Accepted | Extra gates only; I re-ran both clean |

### Required Artifacts

`gsd_run query verify.artifacts` → `all_passed: true`, 7/7.

| Artifact | Status | Details |
|----------|--------|---------|
| `internal/acpfront/resumeauth_test.go` | ✓ VERIFIED | 602 lines, six tests, substantive, wired through the adapter |
| `internal/acpfront/lifecycle.go` | ✓ VERIFIED | One call plus doc comment |
| `internal/acpfront/auth.go` | ✓ VERIFIED | Comment only |
| `internal/acpfront/authbudget_unix.go` | ✓ VERIFIED | Comment only |
| `internal/acpfront/authbudget_windows.go` | ✓ VERIFIED | Comment only |
| `docs/protocol/acp-client-dialect.md` | ✓ VERIFIED | One paragraph added; docs gate exits 0 |
| `README.md` | ✓ VERIFIED | One sentence added |

### Key Link Verification

`gsd_run query verify.key-links` reports 0/5, each "Target not referenced in source". That heuristic looks for literal path references, which a Go same-package method call, an SDK-mediated test call and a prose document never contain. I verified each link manually instead; see W4.

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| `lifecycle.go` | `auth.go` | call before `conn.Call` with `zcode.MethodSessionResume` | ✓ WIRED (manual) | `lifecycle.go:110` → definition `auth.go:731`, same package; resume call at `:112` |
| `resumeauth_test.go` | `lifecycle.go` | harness resumes through the SDK client and reads the back leg | ✓ WIRED (manual) | Test file unchanged between the RED commit (2 FAIL) and the GREEN commit (all PASS); only `lifecycle.go` differs |
| `resumeauth_test.go` | `acpport/agent.go` | constructor routes the front through the adapter | ✓ WIRED (manual) | `acpport.NewAgent(front)` at `codingplan_probe_test.go:249`; sole catalog emitter `agent.go:614` |
| `lifecycle.go` | `acpport/agent.go` | adapter awaits the front's resume, then emits once | ✓ WIRED (manual) | `agent.go:530-535` |
| `docs/protocol/acp-client-dialect.md` | `lifecycle.go` | documented behaviour is the call made | ✓ WIRED (manual) | Document line 670 ↔ `lifecycle.go:110` |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|----------|------|--------|-----------|--------|
| `lifecycle.go` resume | recorded settings snapshot | backend `session/resume` reply (`res`) passed to `recordSettingsUnchecked` | Yes, a real backend call | ✓ FLOWING |
| `resumeauth_test.go` | turn's credentials answer | PAT cache armed by the chain's eager mint, served through the production `PatHeadersSource` with `Mode: front.AuthMode` | Test double for the minter; the production minter has its own tests | ✓ FLOWING in test |
| Docs | none | n/a | n/a | n/a |

### Behavioral Spot-Checks

| Behaviour | Command | Result | Status |
|-----------|---------|--------|--------|
| The six new tests | `go test -race -count=1 -run '^(…six names…)$' -v ./internal/acpfront` | 6 PASS, `ok 2.486s`, exit 0 | ✓ PASS |
| Named guarantee locks | `go test -race -count=1 -run '^(…19 names…)$' -v ./internal/acpfront ./internal/turn` | all PASS, `ok 6.935s` / `ok 1.687s`, exit 0 | ✓ PASS |
| Remaining resume and silent-auth locks (12 names) | same form, `./internal/acpfront` | all PASS, `ok 7.300s`, exit 0 | ✓ PASS |
| Three affected packages | `go test -race -count=1 ./internal/acpport ./internal/turn ./internal/acpfront` (run once) | `ok 5.100s` / `ok 7.949s` / `ok 125.926s`, exit 0, 0 race reports | ✓ PASS |
| Static analysis | `go vet ./...` | exit 0 | ✓ PASS |
| Build | `go build ./...` | exit 0; root binary mtime unchanged (2026-11-24) | ✓ PASS |
| Strict lint, whole repository | `golangci-lint run` (v2.15.0) | `0 issues.`, exit 0 | ✓ PASS |
| Documentation gate | `go run ./cmd/check-docs` | exit 0 | ✓ PASS |
| Secret scan (summary-stated; source read first: read-only) | `go run ./cmd/scan-secrets` | exit 0 | ✓ PASS |
| Text gates G1–G9 (Task 2) | sed/awk/grep, read-only | 1, 1, 1, 1, 1, 0, 2, 1, 1 — all at expected values | ✓ PASS |
| Content gates T3a–c (Task 3) | sed/grep, read-only | 1, 2, 1 | ✓ PASS |
| Scope gate, reconstructed read-only | `git diff --name-only aeec960 f42c343` against the exemption regex | 14 paths, 0 outside | ✓ PASS |
| Planning-directory gate | `git ls-files -- '<item dir>'` | empty | ✓ PASS |
| Dependency release | `git merge-base --is-ancestor` for c99d000, cdbad2e, 5f5ef9d | all three ancestors of base `aeec960`; cwx emission present in base; manifest `depends_on: []` | ✓ PASS |
| RED classifier | `gsd_run check tdd-red-evidence … --raw` | `RED_EVIDENCE_OK` | ✓ PASS |

The Task 3 scope gate was not re-run verbatim, as instructed: it redirects into the tracked list file. The committed list (13 paths) differs from my reconstruction (14) only by that list file itself, as the summary states.

### Probe Execution

Not applicable. No probe script is declared by the plan or the summary, and the repository has none under `scripts/*/tests/probe-*.sh`.

### Requirements Coverage

Not applicable. A quick-batch item: no ROADMAP requirement IDs, no `requirements:` block in the plan, no CONTEXT.md (so the decision-coverage gate has nothing to evaluate).

### Test Quality Audit

| Test File | Active | Skipped | Circular | Assertion Level | Verdict |
|-----------|--------|---------|----------|-----------------|---------|
| `internal/acpfront/resumeauth_test.go` | 6 top-level (8 with subtests) | 0 | No (writes no fixtures) | Behavioral (init → resume → prompt → wire order → decoded answers) | OK |
| Linked lock files (13) | all | 0 | n/a | pre-existing | OK |

**Expected-value provenance:** the two pinned refusal strings come from the client's matchers (`omp-dialect.ts` L154-156), an external oracle, not from the system under test. VALID.
**Disabled tests on requirements:** 0. **Circular patterns:** 0. **Insufficient assertions:** 0 blocking (W3 and W5 below are coverage notes).

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| none | — | No debt markers, placeholders, skipped tests or suppression directives on any added line | — | — |

Longest added line: 109 columns (`lll` limit 120).

### Findings

**Warnings (non-blocking; none reverses a must-have)**

- **W1 — PLAN.md must-have truth 3 is misworded.** It labels "the next turn's credentials ask is served" as green before and after the production call and says "it cannot fail when the fix is absent". The item's own RED evidence shows that test failing without the fix, on exactly that clause. The plan body, the plan's `<verification>` and the SUMMARY scope the parity claim correctly to the accepted model command. A wording defect in the must-have, not in the code.
- **W2 — "once per process" holds for the coding-plan wiring only.** `recordAuthMode` is called only by the explicit `Authenticate`, and only `authenticateCodingPlan` arms a mode. On the api-key wiring a silent success leaves mode `None`, so the gate stays open and the chain re-runs on every `session/new` (pre-existing) and now on every `session/resume` (new reach). Functionally harmless (headers are served through the fallback; bounded by the budget) but untested, and the claim in PLAN.md threat rows T-01/T-02 and the SUMMARY pattern is inaccurate for that wiring. It did not leak into committed material.
- **W3 — Probe-session close is best-effort under the same bounded context.** A budget expiry between the probe's `session/create` and its `session/close` leaves one orphan probe session on the backend until the wrapper process exits. Pre-existing chain behaviour, identical at `session/new`; `TestResumeSurvivesFailedSilentAuth` covers only a failure before any traffic.
- **W4 — Mechanical key-link query is a false negative here.** 0/5 by the tool; all five wired manually (table above).
- **W5 — Untested paths on the resume side.** A chain failing at a later step (push refused, read-back timeout), cancellation mid-chain, a second resume after a successful chain (the SUMMARY acknowledges this one), and any resume on an api-key-wired front. All hold by code reading; none by test.
- **W6 — Third-party evidence standard.** The Stop half and the `authenticate` rule each rest on two sources I checked myself (Orca source and the ACP specification). The restart half of the "fresh process" claim (`desktop-core-shutdown.ts` L93-95) rests on the Orca source alone, and the installed 1.4.280 bundle chunks were not re-read by me. The committed paragraph states both limits itself.

**Info**

- I1 — No single-flight around `ensureSilentAuth` (check-then-act on an atomic). Two concurrent first calls in one process would run two chains. Pre-existing; Orca runs one process per chat.
- I2 — On a restored chat the command-catalog frame now follows the chain, so 261128-cwx's live check should be run on a restored chat too.
- I3 — `resumeWhileClosing` resumes 100 ms into a 600 ms closing window (the pattern of the pre-existing `TestResumeRejectedWhileClosing`). A lost scheduler race there produces a visible failure, never a false pass.
- I4 — The planner's note calls the excluded 13:54:02 row "the first prompt of a new chat"; the journal shows two earlier accepted submissions under the same session id. Excluded row, possibly an epoch distinction; no effect on the count.
- I5 — For journal row 9fb0489d an alternative explanation is open: the provider may simply not list that model in a fresh process, which would make the refusal unrelated to authentication and unaffected by this fix. Unchecked.

### Coincidental Reliance

None recorded. The two timing sensitivities (I3; the catalog-refresh worker's early exit) can only turn a pass into a visible failure, and the production claim of truth 9 does not depend on the worker's timing.

### Deferred Items

None. No later batch item addresses the personal-provider gap or the api-key-wired resume; they remain open, not deferred.

### Human Verification Required

**For the user** (after the rebuilt `zcode-acp` is installed where Orca launches it from):

### 1. Follow-up after Stop

**Test:** In a chat on an account model, press Stop while a prompt runs, then send a follow-up prompt.
**Expected:** It runs. The first resume in the new process may take a few seconds longer.
**Why human:** Needs the installed bridge and the real app-server; the cure is inferred (C8, C9).

### 2. Follow-up after an Orca restart

**Test:** Restart Orca, reopen an existing chat on an account model, send a follow-up prompt.
**Expected:** It runs.
**Why human:** Same; this is the restart trigger of the goal.

### 3. Decision and live check for the personal-provider gap

**Test:** After a restart, send a follow-up in a chat on a personal api-key provider (row 9fb0489d, `OpenCodeGo/deepseek-v4.1-flash`).
**Expected:** Decision needed — confirm the descope is acceptable and track it. If still refused, treat it as a separate defect and capture that chat's real `session/resume` reply.
**Why human:** The plan's source read leans against the fix covering it (C10); the row's root cause is not established.

### 4. Feel of a restored chat

**Test:** In a restored chat, notice the delay before the first prompt starts and whether the slash-command list still appears.
**Expected:** A few seconds at most; the list appears.
**Why human:** Timing in the real client; the composition test proves one frame, not its arrival inside the client's window.

**For the coordinator:**

1. Correct the wording of PLAN.md must-have truth 3 before committing the planning artifacts, or accept it knowingly (W1). Suggested: state the parity invariant for the accepted model command and the `session/setModel` frame only, and name the credentials ask as the RED-to-GREEN clause.
2. Correct "once per process" in PLAN.md threat rows T-01/T-02 and in the SUMMARY `patterns-established` to "coding-plan wiring", and decide whether a follow-up test for a resume on an api-key-wired front is wanted (W2).
3. Decide on the open gap: confirm the descope of the personal-provider chat and open a follow-up item if the user's live check (item 3) still fails.
4. Append the ledger row the executor proposed under "Notes for the Coordinator" (`.planning/WINDOWS.md` was out of the item's scope).
5. Run 261128-cwx's live check on a restored chat, since its catalog frame now follows the chain (I2).
6. Do not re-run the Task 3 scope gate verbatim on the committed tree; it rewrites the tracked list file. I reconstructed it read-only.

### Not independently reproduced

- The RED run and the two wrong-placement mutations were not re-executed (per the coordinator's instruction; a scratch export would create files outside the repository). They are established from the committed evidence bound to git trees plus deduction from the assertions.
- The installed Orca 1.4.280 bundle chunks were not re-read.
- The user's Orca trace and journal were read structurally only: fixed literal matches, counts, enum columns and timestamps. No prompt text and no credential was printed.
- Nothing live was run; the installed bridge was not rebuilt or replaced; the tree has no modification from this verification.

---

_Verified: 2026-11-28T14:49:15Z_
_Verifier: gsd-verifier_

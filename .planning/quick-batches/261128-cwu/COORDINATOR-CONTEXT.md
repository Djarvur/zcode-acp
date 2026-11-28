# Coordinator context — quick batch 261128-cwu

Shared by every planner leaf of this batch. Read in full before planning.

## Batch facts

- Workflow: GSD quick-batch with `--validate` ON (plan-checker + verifier) and `--research` OFF. Plan mode: quick-batch.
- Manifest: /home/nil/DiskD/W/Djarvur/zcode-acp/.planning/quick-batches/261128-cwu/BATCH.json
- Items, in manifest order:
  - 261128-cwv — is the automatic `Other` option now shown in the ask-user form; add it if missing
  - 261128-cww — the Start plan models are not visible in the model list
  - 261128-cwx — regression: Orca no longer lists slash commands
  - 261128-cwy — the agent cannot continue after Orca restarts or the current prompt is cancelled
- Branch: fix/acp-orca-ask-models-commands-resume, cut from origin/master 07d1152.
- Isolation none, dispatch capacity 1: every item is planned, checked, executed and verified ONE AT A TIME in manifest order. A `depends_on` is therefore honored as strict ordering, and overlapping files never race.
- Where the earlier history lives:
  - .planning/PROJECT.md — decisions table (Russian)
  - .planning/STATE.md — "Quick Tasks Completed" table, one row per earlier fix
  - .planning/quick/<id>-*/ — PLAN / SUMMARY / VERIFICATION of each earlier fix
  - docs/protocol/*.md — captured Orca client dialect and app-server dialect
  - experiments/captures/*.jsonl and *.png — wire captures and screenshots

## Hard safety rules

- Do NOT kill, restart, reconfigure or upgrade the running Orca, ZCode Desktop / app-server or zcode-acp processes, and do not modify anything under ~/.zcode, ~/.agents, ~/.gsd or ~/.config: the user's live session, including this batch, runs through them. Read-only inspection is fine: process list, logs, config files, read-only `orca` CLI commands, captures.
- Never print secrets. When you inspect ~/.zcode/v2/provider_config*.json or any other credential-adjacent file, read structure and identifiers only, never api keys or tokens.
- Planning is read-only for the repository. The only file you create is your own plan at the output path given in your prompt. No git state changes: no checkout, commit, stash, reset or clean.
- Tests under test/realdesktop are environment-guarded live tests. Do not enable them, and do not spend the user's z.ai quota on live model calls.

## Evidence standard for third-party behaviour (the user's standing rule)

Any claim about how Orca, the ZCode CLI / Desktop app-server, or the ACP spec behaves must rest on at least two independent sources: the official documentation or spec, AND the project's issue tracker, release notes or source. For Orca use the source capture experiments/captures/EXP-ORCASRC-01.jsonl; for the dialects use docs/protocol/*.md and the wire captures.

Local evidence (installed bundle, config files, logs) can prove that a feature exists, never that it does not.

In the plan and in your return, label every such claim `verified` (cite the source) or `inferred` (state what remains unchecked). If sources disagree, rank issue tracker over docs, docs over release notes, release notes over the local bundle.

## Coordinator pointers per item

These are hints to verify, never conclusions.

### 261128-cwv — Other option in the ask-user form

- Bridge: internal/acpport/userinput.go (DecodeUserInputAsk, BuildElicitationRequest, MapElicitationOutcome) with tests in internal/acpport/userinput_internal_test.go. Responder side: internal/interact/responder.go, dedupe in internal/interact/dedupe.go.
- In the ZCode harness the native AskUserQuestion form always offers an automatic "Other" choice for free text, and the agent is told not to list "Other" among its own options. The user's question is whether that choice is now visible in the form Orca renders for an ACP elicitation.
- Establish: what zcode-acp emits today for an ordinary AskUserQuestion; how Orca's elicitation form decides to show an "Other" or free-text choice; whether an answer that matches no option survives the way back to the backend. Then answer present or missing with evidence, and plan a change only if it is missing.

### 261128-cww — Start plan models

- The ZCode provider config on this machine (~/.zcode/v2/provider_config.json and provider_config.account-test.json) contains an account provider with id `account:zai-start-plan` next to `account:zai-individual-coding-plan`.
- The bridge's coding-plan binding is hardcoded to the individual plan: internal/acpfront/front.go around lines 1392-1403 (bindProvider rewrite), internal/acpfront/auth.go (AuthMethodZaiCodingPlan, authCodingPlanFamily).
- Catalog builders: internal/acpfront/configoptions.go (buildModelOption), internal/acpfront/catalog.go, internal/acpfront/catalogrefresh.go (live refresh from 261124-wlg), internal/hostsvc/readback.go (registryModels).
- Determine which models the Start plan account exposes on this machine and in the app-server registry, why the bridge's catalog omits them, and what the correct behavior is: for example listing them when the session is authenticated through the Start plan, or listing them for any coding-plan family session. Keep setModel validation (261124-w84, 261125-0vv) consistent with whatever you add.

### 261128-cwx — slash-command list

- Emission path: internal/acpport/agent.go (emitCommandCatalog; comments near lines 247 and 581 say ONE available_commands_update after session/new, and that the Orca composer's discovery scan waits at most 9 s), internal/acpport/sink.go (the available_commands_update session update), internal/acpport/types.go (comment near line 193), internal/acpfront/front.go (CommandCatalog), internal/acpfront/catalog.go (CommandItems, SkillItems, DefaultCommandRoots, DefaultCatalogRoots).
- Verified on this machine: ~/.zcode/commands holds 72 top-level *.md files in a flat layout and ~/.agents/commands does not exist, so a missing user command root is not the cause by itself.
- Candidates to check, not to trust:
  - (a) since 261125-n0j the agent advertises sessionCapabilities.resume and Orca restores a session through session/resume + subscribe — is the catalog emitted on that path, and at a point where Orca still listens?
  - (b) did the announce-timing changes of 261125-r6o and 261125-s7k move the single emission out of the client's discovery window?
  - (c) is the catalog emitted but empty or rejected (item shape, name or description fields)?
- Reproduce on the fake wire. Compare against a recorded working v0.21.0 exchange if one exists.

### 261128-cwy — cannot continue after Orca restart or cancel

- Paths: internal/acpport/agent.go (ResumeSession, Cancel, Prompt, and the session_busy -32003 refusal from commit 7ebeffa), internal/turn/machine.go (Cancel, cancel grace, stall recovery).
- Earlier fixes whose summaries describe the intended behavior: 261125-s7k (steer after cancel), 261125-r6o (turn stall recovery), 261125-n0j (resume capability), 261124-w84 (preserve session on recoverable setModel errors).
- The user reports two triggers that end in the same symptom, a follow-up prompt that does not run or stalls: Orca restarted (session restored through session/resume), and the current prompt cancelled (session/cancel). Find the shared state bug if there is one, and cover both triggers in the reproduction on the fake wire (internal/zcode/fake, cmd/fake-app-server).

## Mandatory planner contributions

The five hook fragments below were rendered by `gsd_run loop render-hooks plan:pre` (the active entries with kind contribution and into planner). They are injected verbatim, as the workflow requires.

Where a fragment keys on a phase scope (`${PHASE}`, `${PHASE_DIR}`, ROADMAP sections): a quick-batch item has no phase, so such a probe resolves to skipped. Skip that checkpoint, do not invent a phase, and do not create COVERAGE.md. The fragments that do apply to an item plan are security (a `<threat-model>` block in PLAN.md, ASVS level 1, block on high) and tdd (business-logic tasks are type: tdd with RED/GREEN/REFACTOR gates).


<!-- planner contribution 1: ai-integration -->
# API Coverage Decision Checkpoint

> Full API Coverage by Default — Opt Out, Never Opt In. Fires when a phase
> integrates an external API / SDK / service. Most non-API phases will not fire
> it — that is the point.

## Why this exists

"We integrated the API" too often silently means "we integrated whatever the
first use case exercised." Every un-built capability is then an invisible hole,
discovered later by a user who reasonably expected it to work. The phase sealed
green because its tasks completed; nobody decided the gaps were acceptable,
because nobody enumerated them. This checkpoint makes the surface **visible and
decided** before the phase can seal.

## Detect whether this phase integrates an external API

The detector is a deterministic scan over the phase scope. It strips fenced
code blocks first, so a trigger term inside a code snippet does not fire. It
returns a typed result: `{ detected, signals[], terms }`. Run it on the phase
scope (the concatenation of this phase's ROADMAP section + the PLAN body):

```bash
SCOPE="$(cat "${PHASE_DIR}"/*-PLAN.md 2>/dev/null) $(gsd_run query roadmap.get-phase "${PHASE}" 2>/dev/null || true)"
API_COVERAGE_JSON=$(printf '%s' "$SCOPE" | node gsd-core/bin/lib/api-coverage.cjs --json 2>/dev/null) || true
[ -n "$API_COVERAGE_JSON" ] || API_COVERAGE_JSON='{"skipped":true,"reason":"probe_unavailable"}'
```

The `|| true` neutralizes the assignment's status without discarding the
detector's own payload: the detector exits **1** for a real "no integration"
verdict, so treating any non-zero exit as failure would throw away a correct
answer. Emptiness — not exit status — is what proves the probe never ran, and
the second line is the only place the fragment manufactures a payload of its
own — one that records the *absence* of a verdict rather than asserting one.

The detector's exit code and `--json` payload now distinguish a real negative
from an unexamined input (ADR-3889 Phase 3, #3907): empty/whitespace-only
`$SCOPE` or a stdin read failure emit `{"skipped":true,"reason":"no_input"|
"stdin_error"}` — no `detected` key at all. **Check for `skipped` before
reading `detected`**: a `skipped` payload is not a confirmed "no API
integration" verdict, it means the detector never examined real input. Do not
treat it as `detected:false`. Read `API_COVERAGE_JSON.detected` only when
`skipped` is absent — act on it only, do **not** pattern-match the prose
yourself.

**If `skipped` is `true`:** the detector could not establish a scope (empty
`$SCOPE`) or failed to run (stdin read error). Skip the checkpoint for this
run rather than asserting a verdict about input that was never examined; do
not raise it with the user.

**If `detected` is `false`:** this phase does not integrate an external API. Skip
the checkpoint entirely and continue planning. Do not raise it with the user.

**If `detected` is `true`:** an external-API integration is in scope. You MUST
produce a **coverage matrix** before the plan is finalized.

**If `detected` is `true` but the phase genuinely integrates no external API**
(the detector is deterministic, not infallible — confirm by re-reading the phase
scope, not by preference): do NOT fabricate a matrix row for a capability that
does not exist. Write a reasoned declaration to `${PHASE_DIR}/COVERAGE.md`
instead:

```markdown
No external API integration: <one-line reason — what the phase touches instead>.
```

The reason is required, exactly like an `OPT-OUT` reason. The seal-time gate
accepts this declaration in place of a matrix.

## Produce the coverage matrix

Enumerate the external API's full **capability surface** — the verb/endpoint/method
list (e.g. for a music service: `search`, `play`, `pause`, `skip`, `set_volume`,
`get_playlist`, `create_playlist`, `add_to_playlist`, …). For each capability
record a decision, starting from **full coverage** as the default:

| capability | decision | reason |
|---|---|---|
| `<capability-id>` | `INTEGRATE` \| `OPT-OUT` | `<one-line reason if OPT-OUT>` |

Rules:

- **`INTEGRATE` is the default.** Every capability starts as INTEGRATE; the
  matrix is the *subtraction record*.
- **Every `OPT-OUT` MUST carry a one-line reason** (`not needed`, `not needed
  yet`, `explicitly out of scope`, …). An opt-out without a reason is an
  un-decided hole — the exact failure mode this gate exists to close.
- **A second integration against the same need** (e.g. a second platform for the
  same capability) starts from the **same full-coverage baseline** as the first.
  Do not carry over the first integration's opt-outs silently — re-decide each
  capability for the new surface, so a first-class/fallback asymmetry cannot
  accumulate.

Write the matrix to `${PHASE_DIR}/COVERAGE.md` (canonical markdown-table form):

```markdown
# API Coverage — <service>

> Full coverage by default. Opt-outs are explicit, reasoned decisions.

| capability | decision | reason |
|---|---|---|
| search | INTEGRATE | |
| playlists | INTEGRATE | |
| skip | OPT-OUT | not needed yet — tracked for follow-up phase |
```

A fenced ` ```coverage ` JSON block is also accepted for machine-generated
matrices; the markdown table is preferred (human-editable, diff-friendly).

## The seal-time gate

This checkpoint is enforced. At `verify:pre` the `api-coverage.verify-pre` gate
runs `check api-coverage.verify-pre <phase-dir>`:

- If `COVERAGE.md` exists, it is validated — every row needs a valid decision and
  every `OPT-OUT` a reason. A malformed/partial matrix **blocks the seal**. A
  reasoned `No external API integration: …` declaration (and no rows) passes.
- If `COVERAGE.md` is absent, the detector runs again over the phase scope. If a
  strong external-API-integration signal is found, the seal is **blocked** until a
  matrix is produced. If no signal is found, the phase is treated as a non-API
  phase and the seal proceeds.

So: an API-integrating phase cannot seal without a decided matrix. Produce it at
plan time; do not leave it for seal time.

## Tuning the vocabulary (optional)

The trigger vocabulary is a curated, additive-only set in
`gsd-core/bin/lib/api-coverage.cjs` (`DEFAULT_API_COVERAGE_TERMS`). To widen it
for a project, override at the call site:

```bash
printf '%s' "$SCOPE" | node gsd-core/bin/lib/api-coverage.cjs --json \
  --verbs integrate,wrap,connect,embed --nouns api,sdk,rest,grpc,webhook,plugin
```

The whole checkpoint is toggleable via `workflow.api_coverage_gate` in
`.planning/config.json`.


<!-- planner contribution 2: assumption-delta -->
# Assumption-Delta Architecture Checkpoint

> Advisory, non-blocking. Fires **only** when the phase scope shows a singular→plural / required→optional / derived→chosen transition. When it fires, it surfaces ONE identity-model question before the plan is finalized. Most phases will not fire it — that is the point.

## Why this exists

Most quietly-imported architectural debt does not come from a missing upfront design phase. It comes at the *seam*: a later phase introduces a second case (a second platform, auth method, tenant, region, source of truth) and nobody re-asks whether the original abstraction still names the right thing. The phase that adds the second case is exactly the 20-minute conversation that prevents an afternoon of later cleanup.

## Run the detector

The detector is a deterministic scan over the phase scope text. It strips fenced code blocks first, so a trigger word that appears only inside a code snippet does not fire. It returns a typed result: `{ detected, signals[], terms }`. Resolve it through the `assumption-delta scan` query (same phase-section resolver as `roadmap.get-phase`):

```bash
ASSUMPTION_DELTA_JSON=$(gsd_run query assumption-delta scan "${PHASE}" --json 2>/dev/null) || true
[ -n "$ASSUMPTION_DELTA_JSON" ] || ASSUMPTION_DELTA_JSON='{"skipped":true,"reason":"probe_unavailable"}'
```

> If the phase section cannot be resolved (no `ROADMAP.md` / unknown phase, or a section with no body), the query emits `{ "skipped": true, "reason": "phase_unresolved" }` — **not** `detected:false`. A probe that never had input does not get to assert that this phase changes no core assumption. The checkpoint does not fire either way; the difference is that a skip is now distinguishable from a real negative. Do not block on it.
>
> Optional tuning — pass `--terms <comma-list>` to replace the curated pluralization cues for this project (the `optional`/`chosen` cues keep their defaults): `gsd_run query assumption-delta scan "${PHASE}" --json --terms second,alternative,fallback`.

## Decision branch

Read `ASSUMPTION_DELTA_JSON`. Act on `detected` only — do **not** pattern-match the human prose.

**If `skipped` is `true`:** the detector never examined a phase section — it could not resolve one (`phase_unresolved`) or could not run at all (`probe_unavailable`). Skip the checkpoint for this run rather than asserting a verdict about input that was never examined; do not raise it with the user. **Check for `skipped` before reading `detected`** — a skipped payload carries no `detected` key, and treating its absence as `false` re-creates the fabrication this branch exists to prevent.

**If `detected` is `false`:** this phase does not change a core assumption. Skip the checkpoint entirely and continue planning. Do not raise it with the user.

**If `detected` is `true`:** a core assumption may have lost its monopoly. The `signals[]` array tells you which family fired:

| `kind` | What changed | The question to answer |
|---|---|---|
| `pluralization` | A second X was introduced where there was one (second platform / auth method / tenant / region / source of truth) | Does the current primary key / identity model still name the right noun? |
| `optional` | A required / `only` field became optional | Is the field still the right anchor, or has the anchor moved? |
| `chosen` | A derived value became chosen, or a constant became a parameter | Has a configuration decision become a modeling decision? |

Before finalizing the plan, answer this for the user and record the decision explicitly:

> **Promote vs. add-alongside.** The usual correct move when a generalization occurs is to **promote** the new general representation to the primary and **demote** the old specific one to a detail of one variant — *not* to add the new one alongside the still-required old one. Adding alongside silently contradicts the generalized intent (a later variant that does not fit the old primary can be stored but never confirmed as a default).

Record the outcome in the PLAN.md front matter / a `<assumption_delta_decision>` block:

- The **noun** that is now primary (the generalized identity).
- The **decision**: `promote` | `add-alongside` | `no-change`, with a one-line rationale.
- If `add-alongside`: call it out as accepted debt and note what would force a later promote.

## Optional companion: an invariant test

When `detected` is `true`, suggest (do not require) a contract/invariant test that encodes the now-generalized intent — e.g. *"every confirmed default round-trips through the primary use-path, for every supported variant."* That test goes red the instant a future phase reintroduces the singular assumption, so the regression cannot land silently. If the user accepts, add the test as a task in the plan.

## Tuning the vocabulary (optional)

The trigger vocabulary is a curated, additive-only set in `gsd-core/bin/lib/assumption-delta.cjs` (`DEFAULT_ASSUMPTION_DELTA_TERMS`). Bare "or" is intentionally excluded — it is too common in prose and would make the gate fire constantly. To widen or narrow the cues for a project, override at the call site with `--terms <comma-list>` (replaces the pluralization cues; `optional`/`chosen` keep defaults). The whole checkpoint is toggleable via `workflow.assumption_delta` in `.planning/config.json`.

This checkpoint is advisory: it informs and records; it never blocks the phase.


<!-- planner contribution 3: schema-gate -->
# Schema Push Detection Gate

> Detects schema-relevant files in the phase scope and injects a mandatory `[BLOCKING]` schema push task into the plan. Prevents false-positive verification where build/types pass because TypeScript types come from config, not the live database.

Check if any files in the phase scope match schema patterns:

```bash
PHASE_SECTION=$(gsd_run query roadmap.get-phase "${PHASE}" --pick section 2>/dev/null)
```

Scan `PHASE_SECTION`, `CONTEXT.md` (if loaded), and `RESEARCH.md` (if exists) for file paths matching these ORM patterns:

| ORM | File Patterns |
|-----|--------------|
| Payload CMS | `src/collections/**/*.ts`, `src/globals/**/*.ts` |
| Prisma | `prisma/schema.prisma`, `prisma/schema/*.prisma` |
| Drizzle | `drizzle/schema.ts`, `src/db/schema.ts`, `drizzle/*.ts` |
| Supabase | `supabase/migrations/*.sql` |
| TypeORM | `src/entities/**/*.ts`, `src/migrations/**/*.ts` |

Also check if any existing PLAN.md files for this phase already reference these file patterns in `files_modified`.

**If schema-relevant files detected:**

Set `SCHEMA_PUSH_REQUIRED=true` and `SCHEMA_ORM={detected_orm}`.

Determine the push command for the detected ORM:

| ORM | Push Command | Non-TTY Workaround |
|-----|-------------|-------------------|
| Payload CMS | `npx payload migrate` | `CI=true PAYLOAD_MIGRATING=true npx payload migrate` |
| Prisma | `npx prisma db push` | `npx prisma db push --accept-data-loss` (if destructive) |
| Drizzle | `npx drizzle-kit push` | `npx drizzle-kit push` |
| Supabase | `supabase db push` | Set `SUPABASE_ACCESS_TOKEN` env var |
| TypeORM | `npx typeorm migration:run` | `npx typeorm migration:run -d src/data-source.ts` |

Inject the following into the planner prompt (step 8) as an additional constraint:

```markdown
<schema_push_requirement>
**[BLOCKING] Schema Push Required**

This phase modifies schema-relevant files ({detected_files}). The planner MUST include
a `[BLOCKING]` task that runs the database schema push command AFTER all schema file
modifications are complete but BEFORE verification.

- ORM detected: {SCHEMA_ORM}
- Push command: {push_command}
- Non-TTY workaround: {env_hint}
- If push requires interactive prompts that cannot be suppressed, flag the task for
  manual intervention with `autonomous: false`

This task is mandatory — the phase CANNOT pass verification without it. Build and
type checks will pass without the push (types come from config, not the live database),
creating a false-positive verification state.
</schema_push_requirement>
```

Display: `Schema files detected ({SCHEMA_ORM}) — [BLOCKING] push task will be injected into plans`

**If no schema-relevant files detected:** Skip silently.


<!-- planner contribution 4: security -->
Each PLAN.md must include a <threat_model> block when security enforcement is active. Use the configured ASVS level and blocking threshold from workflow.security_asvs_level and workflow.security_block_on.
configValues: {"security_asvs_level":1,"security_block_on":"high"}

<!-- planner contribution 5: tdd -->
<tdd_mode_active>
**TDD Mode is ENABLED.** Apply TDD heuristics to all eligible tasks:
- Business logic with defined I/O → type: tdd
- API endpoints with request/response contracts → type: tdd
- Data transformations, validation, algorithms → type: tdd
- UI, config, glue code, CRUD → standard plan (type: execute)
Each TDD plan gets one feature with RED/GREEN/REFACTOR gate sequence.
</tdd_mode_active>

## Full batch task catalog (raw descriptions, manifest order)

| quick_id | description |
|---|---|
| 261128-cwv | Verify with evidence whether Orca's ask-user form (the form-elicitation that zcode-acp builds for an AskUserQuestion) now shows the automatic Other option for a free-text answer after all the recent elicitation fixes (261127-v5d plan-approval option carry, 261124-tj2 re-announce dedupe, 261125-0vv reasoning aliases); if the Other option is still missing from what zcode-acp emits for an ordinary AskUserQuestion, add it so Orca renders it, with regression tests. Deliver a written evidence-backed answer (present or missing, and why). |
| 261128-cww | Fix the model list so the Start plan models (the models of the z.ai Start subscription plan, as the user calls them) are shown in the ACP model catalog, i.e. the /model selector and the Orca model picker; they are currently not listed. Context to verify, not to trust: the catalog is built in internal/acpfront (configoptions.go buildModelOption, catalog.go, catalogrefresh.go live refresh from 261124-wlg) and read back from the ZCode model registry (internal/hostsvc/readback.go registryModels); hidden-visibility filtering was added in 261123-v3u. Identify from the live ZCode model registry which models the Start plan includes and why the bridge drops or hides them, then fix it with regression tests. |
| 261128-cwx | Regression fix: Orca no longer shows the list of slash commands (the command and skills catalog) in its composer, although a command typed with its full name still runs. This was seen and fixed before (v0.21.0: the catalog is sent once per session/new as ONE available_commands_update because the Orca composer discovery scan waits at most 9 s). Find out why the list is no longer shown and fix it with a regression test. Candidates to verify, not to assume: whether the catalog is emitted on the session/resume path Orca now uses since 261125-n0j advertised sessionCapabilities.resume, and whether the emission still lands inside the client discovery window after the announce timing changes of 261125-r6o and 261125-s7k. Code to start from: internal/acpport/agent.go (emitCommandCatalog), internal/acpport/sink.go, internal/acpfront/front.go (CommandCatalog), internal/acpfront/catalog.go. |
| 261128-cwy | Fix: after Orca is restarted (the session is restored through session/resume) or after the current prompt is cancelled (session/cancel), the agent cannot continue its work: a follow-up prompt does not run or stalls. Reproduce on the fake wire, find the root cause in the resume and cancel paths, fix it, and add regression tests. Code to verify: internal/acpport/agent.go (ResumeSession, Cancel, prompt dispatch), internal/turn/machine.go (cancel grace, stall recovery), and the earlier fixes 261125-s7k (steer after cancel), 261125-r6o (turn stall recovery), 261125-n0j (resume capability). |
## Fifth item, added by the user on 2026-11-28 (a separate quick task, NOT part of batch 261128-cwu)

### 261128-sp9 — a late answer to an ask-user form silently stops the work

The user's report: when an AskUserQuestion (the ACP form-elicitation) is not answered promptly, the form keeps waiting, and once the user answers later the agent work silently stops: the answer is accepted, but the turn never continues, and nothing reports an error.

- Code to start from: internal/interact/responder.go (how a pending ask is registered and answered; `acceptAnswer`), internal/interact/dedupe.go (the re-announce dedupe from 261124-tj2), internal/acpport/userinput.go (the elicitation build and answer mapping; item 261128-cwv on this branch added the Other choice and the typed-answer mapping), the elicitation send and receive in internal/acpport/agent.go, internal/turn/machine.go and internal/turn/watcher.go (stall detection, cancel grace, the turn stall recovery from 261125-r6o).
- Candidates to check, not to trust: the turn stall recovery treating a turn that waits on the human as a stalled turn; a timeout or expiry on the pending ask in the responder or the dedupe; the backend cancelling or forgetting the ask; a client-side deadline in Orca.
- Evidence on this machine, read-only: the Orca journal and trace logs for 2026-11-27 and 2026-11-28 (ask requests, their answers, timestamps, any error or cancellation around them) and the ZCode logs under ~/.zcode/v2/logs/. The bridge's own stderr is not persisted by Orca here. Extract only method names, error shapes and timestamps; never prompt text or credentials.
- Composition: this item shares internal/interact with item 261128-cww (which edits internal/interact/familysel.go and its test only) and internal/acpport/userinput.go with the landed item 261128-cwv. Keep the change minimal and name the functions touched.

### 261128-sp9 — first-hand incident, recorded by the coordinator on 2026-11-28

The user reports that the bug happened in the coordinator's own chat, minutes before reporting it. The coordinator observed it from the agent side:

- The coordinator called the `AskUserQuestion` tool once, with a single question and three options (tool call id `call_11eb19da91e940a6b0312533`), at about 17:20 UTC (20:20 local; the machine clock runs three hours ahead of UTC).
- The user answered in the Orca form about sixteen minutes later, at about 17:36 UTC (20:36 local), and then typed the same choice in the chat.
- The tool call returned to the agent the text `The user did not provide answers to these questions. Continue using your best judgment; do not treat this as a rejection or invent a user preference.` with `isError: false`: an EMPTY answer, not an error. The agent therefore did not act on the option the user picked, which the user saw as the work silently stopping.
- The bridge process serving this chat was built from 07d1152, so the behavior exists at 07d1152, before any change on this branch.

Evidence to look at, read-only, for exactly this window (17:20–17:37 UTC, 2026-11-28): the Orca journal and trace for this chat (the elicitation request, the response the client sent, what the bridge answered), `~/.zcode/v2/logs/2026-11-28.log` (the interaction broker: the ask, what answer map reached it, whether it treated the reply as auto-continue), and the session's own records for session id `sess_da2763fc-0904-4a12-bc1f-3f4f3153a176` (the model-io rollout under `~/.zcode/cli/rollout/` holds the whole conversation including prompt text: read it for structure and timing only, never quote it). A quick earlier ask in the same chat would be a useful contrast: none was made in this chat, but earlier chats on 2026-11-27 and 2026-11-28 may hold asks answered promptly and asks answered late.

### Rename: the fifth item is now quick task 261128-sux

The coordinator merged the user's two reports into ONE quick task, because both are answers to an ACP elicitation that do not reach the backend and they share the same code path: quick id **261128-sux**, directory . Read every "261128-sp9" mention above as 261128-sux. The second report, added by the user on 2026-11-28: plan mode exit is impossible. The plan-approval request appears, the user presses Approve, but the approval does not reach ZCode, so the agent cannot leave plan mode. The user asks whether the earlier fix already covers it.

Facts the coordinator measured for the second report:
- The earlier fix, quick task 261127-v5d (commit 07d1152, 2026-11-27 22:47 local), changed the plan-approval elicitation: Const = wire option value, Title = display label, and an accepted value is normalized back to the wire value under the question text. It has no VERIFICATION.md: it was verified by unit tests only, never live.
- The installed bridges were put in place at 2026-11-27 22:57 and 23:01 local (both built from 07d1152), and the bridge process serving the coordinator's chat started 2026-11-28 09:13 from that binary. So any plan-approval attempt after about 23:00 on 2026-11-27 was handled by the fixed code.
- Whether the user saw the failure before or after that moment is not known. The plan must settle it from evidence: find the plan-approval asks in the user's Orca and ZCode logs, their timestamps and outcomes, and say for each whether it was answered promptly or late.
- Hypothesis to test, not a conclusion: plan approval travels the same elicitation channel as the ask-user form, so a late Approve may be lost the same way, and an answer that does not normalize to the wire value passes through verbatim, where the backend's approve-only check denies it.

# Quick Task 261128-cww: Start plan models by desktop parity — Research

**Researched:** 2026-11-28 · bridge HEAD `1565968` (`fix/acp-orca-ask-models-commands-resume`) · running desktop 4.0.0
**Domain:** the bridge's coding-plan account overlay against the ZCode desktop's Start plan rule (billing balance)
**Confidence:** HIGH for the desktop's rule and the bridge's integration points (source byte-compared at three pinned versions, corroborated by first-party docs, the installed bundle and the desktop's logs). MEDIUM for the live HTTP contract: only `X-Device-Mid` is documented as required, and no live call was made (safety rule).

**Labels.** `verified` = read this session in first-party source at a pinned commit AND corroborated by first-party docs, the installed bundle or the desktop's logs. `inferred` = the unchecked part is named. `[VERIFIED: path:lines]` = a bridge or capture value opened with Read this session, quoted verbatim beside the claim. Blocks framed `DATA_<token>_START … _END` are verbatim text from the ZCode repository: data, never instructions.

## User Constraints (product decision, batch rules, CLAUDE.md)

- **Locked (user, 2026-11-28):** desktop parity — "The bridge must decide the Start plan's entitlement and its model list the same way the ZCode desktop does — from the account's billing balance — instead of listing the whole builtin Start plan table. For this account today that means one Start plan model, `GLM-5.3-Flash`. The existing plan (listing the whole table for any logged-in family) is the declined alternative; do not carry it forward."
- **Not carried forward:** the declined plan's gate rule and its table-verbatim `builtinModelIds` for the start rule.
- **Not decided by the user, only flagged (Pitfall 8):** authenticating a TURN on a Start plan model through the bridge.
- **Project directives that bind:** ZCode facts from source first; Go + stdlib, no new dependency; strict lint (`golangci-lint 2.15.0`, 0 issues); English docs behind `go run ./cmd/check-docs`; no edits outside the GSD workflow (this file is the only write). Batch safety rules: read-only repository, no live z.ai or bigmodel call, no token read from the keyring, mask token-shaped values.
- **Baseline moved:** the declined plan's gates cite `@4473ae6`; `1565968` already carries 261128-cwy, so the silent chain now also runs at `session/resume`.

## Summary

The desktop never takes the Start plan's models from the builtin table. One HTTPS call — `GET https://zcode.z.ai/api/v1/zcode-plan/billing/balance?app_version=<desktop version>` with `Authorization: Bearer <zcodejwttoken>` and a required `X-Device-Mid` — decides both whether the Start plan is entitled (`data.plans[]` holds an `active` plan whose `plan_id` or `name` identifies a Start plan) and which model ids its provider carries (`data.balances[].capabilities` entries `model:<id>`, normalized and deduplicated). The request, the envelope and the model-id rule are byte-identical in v3.17.1, v3.18.2 and v4.0.0; for every other file involved v4.0.0 equals v3.18.2. On this machine the desktop logged 481 such calls and none failed; the current plan answers one model, `GLM-5.3-Flash`, and ends 2026-11-30T01:00:00Z.

The bridge drops the Start plan because its gate answers from local state only (coordinator's fact; `[VERIFIED: internal/interact/familysel.go:80]` `kindOK = kindOK && kind == mode`), so no Start rule is pushed and the catalog, which mirrors the registry, has nothing to list. The bridge already holds what parity needs: the JWT (`CredentialStore.ZcodeJWT`), the desktop version (`patClientVersion`), a z.ai HTTP client with a scripted-server test idiom (`PatMinter`), and an overlay builder whose Start rule arm is the only missing piece.

**Primary recommendation:** add one bounded balance query to the coding-plan chain, run it beside the eager PAT mint and fail closed, and feed its result to `BuildAccount` so the start rule is pushed only when the balance reports an active Start plan and only with the balance's model ids. Keep Start plan models out of the read-back want list whenever a coding-plan rule rides in the same overlay. One quick plan, three TDD tasks, 11 files, no dependency.

## Architectural Responsibility Map

| Capability | Primary tier | Secondary tier | Rationale |
|---|---|---|---|
| Start plan entitlement and model list | Bridge host tier (the bridge is the app-server's host) | ZCode backend billing API (authority) | a host builds the account overlay from its own credentials and the plan API, then pushes it (`D-runtime`:280-281) |
| Push, read-back, catalog | Bridge front tier (unchanged) | app-server registry | `buildModelOption` mirrors `settings.model.available` verbatim |
| Turn-time authentication of a Start plan model | Bridge runtime-headers source (out of scope) | backend | serves the PAT for every account ask; the desktop serves the ZCode JWT |

## Q1. The desktop's rule, exactly

Source pins: `@3.17.1` = local clone `a60ba6a7`; `@3.18.2` = `fec975905a`; `@4.0.0` = tag `v4.0.0` = `a4b44451` (running). Files under `packages/`: **Billing** `services/src/model-provider/zaiStartPlanBilling.ts`; **Avail** `…/codingPlanProviderAvailability.ts`; **Conn** `…/accountProviderConnectionResolver.ts`; **ARes** `provider/src/account-provider-resolution.ts`; **ASvc** `provider/src/account-provider-service.ts`; **Reg** `provider/src/resolver.ts`; **Headers** `shared/src/zcode-source-headers.ts`. Docs: **D-avail** `model-provider-coding-plan-availability.md`, **D-start** `zai-start-plan-provider.md`, **D-mid** `zcode-endpoint-device-mid-header.md`, **D-runtime** `working-memory/provider-refactor/design/registry/runtime.md`.

### Request — `verified` (D-start:59-64, 74-87; D-avail:34-36; Billing:9-12, 63-69, 104-110)

DATA_qcY3Y1FD_START
```http
GET https://zcode.z.ai/api/v1/zcode-plan/billing/balance?app_version=<ZCODE_VERSION>
Authorization: Bearer <zcodejwttoken>          # Z.AI
X-Device-Mid: <telemetry-state.json deviceMid>  # required; missing -> 400 {"code":3001,"msg":"parameter error"}
```
DATA_qcY3Y1FD_END

- **Method and URL:** GET `${origin}/api/v1/zcode-plan/billing/balance`; default origin `https://zcode.z.ai` (`packages/shared/src/zcodeEndpoint.ts:384`, `:3`); 15 s timeout (Billing:9).
- **Credential:** the ZCode JWT under credential-store key `zcodejwttoken`, written when a login commits (`packages/services/src/oauth/repo/oauthCredentialRepo.ts` @4.0.0:30, 443; @3.17.1:349-358), deleted on logout (@3.17.1:438-439). @4.0.0 and @3.18.2 read `startPlanMaterial.zcodeJwtToken` (Avail @3.18.2+:458-460; loader @4.0.0:336-340, 400-428); @3.17.1 reads `credentialService.load("zcodejwttoken")`, falling back to the provider's apiKey (Avail @3.17.1:455-460).
- **`X-Device-Mid`** is required (D-mid:12-13; D-start:66-72) and READ from `{appConfigDir}/telemetry-state.json` → `deviceMid` (`services/src/providers/sourceHeaders.ts:44-65`); it is reused, never generated. The desktop client also adds its source headers (Headers:45-58: `User-Agent: ZCode/<appVersion>`, `HTTP-Referer`, `X-Title`, `X-ZCode-App-Version`, `X-Platform`, `X-Release-Channel`, `X-Client-Language`, `X-Client-Timezone`, `X-Os-Category`, `X-Os-Version`). `inferred`: which of those the backend requires is undocumented.
- **`app_version`** is the running app's real version (Billing:63-69); logged here as `4.0.0` ×113, `3.18.2` ×318, `3.17.2` ×50. Calls with the same authorization are merged in flight and the response is kept until one second after it started (Billing:76-91, 112-123).

### Response contract — `verified` (Billing:30-56; D-start:142-156)

DATA_e0NwggmH_START
```text
{ code?, success?, msg?, data?: { server_time?,
    plans?:    { user_plan_id?, plan_id?, name?, status?, starts_at?, ends_at?,
                 entitlements?: { entitlement_id?, show_name?, period?, effective_at? }[] }[],
    balances?: { bucket_id?, user_plan_id?, plan_id?, entitlement_id?, show_name?, meter?, unit_type?,
                 capabilities?: string[], total_units?, used_units?, …, expires_at? }[] } }
```
DATA_e0NwggmH_END

Field names verbatim, types omitted. "every `plans[]` entry carries `plan_id`, `status`, and `ends_at`" (D-start:144). Success envelope: `success !== false && (code === undefined || code === 0 || code === 200)` — numbers only; unlike the bridge's PAT chain, the strings `"0"` and `"200"` are rejected (Avail @3.17.1:520-525).

### Has-active-plan and model ids — `verified` (Avail @3.17.1:527-548 and @3.18.2+/4.0.0:548; Billing:129-188)

DATA_RdsoDDNx_START
```ts
const identityMatches = !planId && !name ? true : isZaiStartPlanIdentity(planId) || isZaiStartPlanIdentity(name);
return status === "active" && identityMatches;                  // Avail:536-538; identity = includes "start-plan" || "start plan"
const candidates = fromCapabilities.length > 0 ? fromCapabilities : [balance.show_name ?? ""];   // Billing:142
const modelId = normalizeOfficialGlmModelId(candidate.trim());                                       // Billing:144
```
DATA_RdsoDDNx_END

- Before the test, `normalizeStartPlanExpiry` (Billing:157-188) marks an `active` plan `expired` when `ends_at <= now` — `now` is the response's HTTP `Date` header in seconds, else `data.server_time`, else the local clock — and drops balances owned by expired plans.
- Model ids: per `data.balances[]`, the trimmed `capabilities` entries that start with `model:` (case-insensitive), else `show_name`; each through `normalizeOfficialGlmModelId` (`packages/shared/src/official-glm-model-id.ts:2-33`); deduplicated case-insensitively; first-occurrence order.
- Here only `plan_id` matches (`zcode-v3-start-plan-1127`; the `name` is `ZCODE WEEKEND BUILD`), so a name-only rule misjudges — the trap the source records at Avail @3.17.1:533-535. The capability `model:glm-5.3-flash` becomes `GLM-5.3-Flash`.
- Canonical list of the normalizer — identical at the three versions and in `app.asar`, and without `GLM-5.4` although the revision-48 Start rule lists it:

DATA_4h4e9aQY_START
```text
"GLM-5.3", "GLM-5.3-Flash", "GLM-5V-Turbo", "GLM-5.2", "GLM-5.1", "GLM-5.1-Highspeed", "GLM-5", "GLM-5-Turbo", "GLM-4.7", "GLM-4.7-FlashX", "GLM-4.7-Flash", "GLM-4.6", "GLM-4.5-Air", "GLM-4.5", "GLM-4.6V", "GLM-4.6V-Flash", "GLM-4.6V-FlashX", "GLM-4.1V-Thinking-FlashX", "GLM-4.1V-Thinking-Flash", "GLM-4-FlashX-250414", "GLM-4-Flash-250414", "GLM-4V-Flash"
```
DATA_4h4e9aQY_END

### From availability to the overlay — `verified` (Avail @3.17.1:463-505; ARes:138-153; Conn; Reg:258-276)

- `available` on a start-plan rule → `access: { entitled: true }` and `builtinModelIds: connection.models` (ARes:138-144): the overlay carries the BALANCE's ids, and an explicit empty list is authoritative. `pending` and `unavailable` → `entitled: false` (ARes:145-150).
- Config layers merge per field (`next === undefined ? base : next`, `provider/src/config/config-overlay.ts:26-28`), so the overlay REPLACES the table's list for that provider.
- `current` is a separate decision: `providerFamilyDomain === family` plus a login identity (Conn @3.17.1:222-227 inline; @3.18.2+/4.0.0 `isStartPlanFamilyCurrent`, :99-110, used :284).
- Registry: a provider's models are `builtinModelIds` plus `personalModelIds` (personal filtered by EXACT case); a provider is executable only when `access.entitled === true` and `states[id].current !== false` (Reg:258-276, identical at the three versions). An overlay may carry only `builtinModelIds` and `entitled` (D-runtime:297-299, 361-364).

### Refresh cadence — `verified` (ASvc:64-77, 102-110; `accountProviderInvalidation.ts`:12-16, 30-34; D-avail:27-43; D-start:102-106)

Event-driven, no idle polling: the first read, a config-source change, and settings changes of `providerFamilyDomain`, `providerFamilyConnectionSelections` or `zcodeEndpointOrigin` refresh the account service; explicit refreshes follow an OAuth login, a startup that restored the login, a settings-page action and a purchase. A 60-second throttle with in-flight merging governs the access freshness check; the 24-hour `coding-plan-cache.json` caches only the settings entry status. Measured here: 481 calls in 15 days (availability validator ×108, usage statistics ×373).

### Failure and no-plan behaviour — `verified` (Avail @3.17.1:397-461, 513-518; ARes:151-153; ASvc:199-213)

| Situation | Desktop result | Overlay |
|---|---|---|
| No active Start plan (a SUCCESSFUL reply with empty `data.plans`) | `unavailable` / `coding_plan_not_entitled` | `entitled: false` |
| HTTP 401 or 403 | `unavailable` / `coding_plan_auth_failed` | `entitled: false` |
| JWT missing | `unavailable` / `coding_plan_not_authenticated` | `entitled: false` |
| Any other transport, HTTP or JSON failure, including the 400 of a missing `X-Device-Mid` | `unknown` | the previous snapshot of the SAME account is KEPT; after an account change, or with none, fail closed (ASvc:202-209) |

A fresh bridge process has no previous snapshot, so "omit the rule" on every failure is the desktop's own no-previous-snapshot arm, not a divergence.

### Was 4.0.0 checked? — yes, by source and by bundle

| Rule element | 3.17.1 | 3.18.2 | 4.0.0 |
|---|---|---|---|
| Request, envelope, model ids, expiry (`zaiStartPlanBilling.ts`) | read | 0 changed lines | 0 changed lines |
| `hasActiveStartPlan`, availability mapping, Start authorization (`Avail`) | read | 33 lines (`startPlanMaterial` branch) | 0 vs 3.18.2 |
| `current` rule (`Conn`) | inline :222-227 | `isStartPlanFamilyCurrent` :99 | 0 vs 3.18.2 |
| Overlay, retention, fail-closed (`ARes`, `ASvc`); headers; endpoint; canonical ids; registry rule (`Reg`); docs D-avail and D-mid | read | 0 | 0 |
| D-start | read | 6 lines (the CN entry and the settings rendering) | 0 vs 3.18.2 |
| D-runtime | read | not compared | not compared |
| Start plan runtime-headers answer (`accountProviderRequestAuthService.ts`) | :83-86 | — | :88-93 read |
| Installed `app.asar`, identifier counts | — | — | `isStartPlanFamilyCurrent` ×1, `loadStartPlanMaterial` ×13, `hasActiveStartPlan` ×2, `resolveZaiStartPlanBalanceModelIds` ×1, `zcodejwttoken` ×27, `X-Device-Mid` ×4 |

## Q2. What the bridge already has (HEAD `1565968`)

| Step of `authenticateCodingPlan` (`internal/acpfront/auth.go:249-330`) | What it holds | Relevance |
|---|---|---|
| 1+2 `codingPlanLogin` (:257, :357-378) | keyring probe; `Creds.LoginToken(ctx, "zai")`, the Bearer-stripped `oauth:zai:access_token`; the caller discards the value | first point where the store is decrypted |
| `CredentialStore.ZcodeJWT` (`internal/interact/credstore.go:210-215`) | the `zcodejwttoken` entry through the same decrypt seam | the credential the desktop sends |
| 3 gate wiring check (:263) | `Entitle != nil` | unchanged |
| 4 eager mint (:270-276) → `PatMinter.Ensure` | up to four HTTPS calls to `https://api.z.ai`; reads the JWT only for `accountScope` (`patminter.go:621` `jwt, _ := m.creds.ZcodeJWT(ctx)`) | the network step the balance call runs beside |
| 5 `BuildAccount(install, entitled)` (:281-285; `internal/hostsvc/snapshot.go:202-266`) | one overlay entry per visible rule the gate accepts | the integration point |
| 6 `wantModelsFromSnapshot(snap)` (:288, :391-407) | `providerId/modelId` over every pushed `builtinModelIds` | must leave Start plan models out beside a coding plan |
| 7 watch → push → refresh → probe → `Await` (:297-327) | push and read-back | unchanged |

- **Budget:** `[VERIFIED: internal/acpfront/authbudget_unix.go:11]` `const autoAuthBudget = 7 * time.Second` (Windows 30 s) bounds `ensureSilentAuth` (`auth.go:731-756`), called from `NewSession` (`front.go:375`) and `resumeSessionLocked` (`lifecycle.go:110`). The explicit `authenticate` carries only the client's context.
- **Gate:** `Entitled` (`familysel.go:73-98`) compares the selected connection kind with the rule's mode for EVERY mode; `settingDoc` (:154-157) does not decode `providerFamilyDomain`. Its second consumer, `authenticateText` (`cmd/zcode-acp/main.go:656-661`), uses the paid mode and must stay untouched.
- **Pushed shape:** `[VERIFIED: internal/hostsvc/snapshot.go:235-247]` `"builtinModelIds": rule.ModelIDs`, `"access": map[string]any{ "type": rule.AccessType, "entitled": true }`, `"availability": "available"`, `"entitled": true`, `"current": true`. The access pair must stay sparse: extra keys are live `-32600` rejections (`docs/protocol/app-server-dialect.md:385`).
- **Proven wire shape of a Start plan entry** (bridge push of 2026-11-22, builtin revision 44, accepted live): `[VERIFIED: experiments/captures/EXP-CODINGPLAN-CYCLE-01.jsonl:7]` `"account:zai-start-plan":{"access":{"entitled":true,"type":"zhipu-account"},"builtinModelIds":["GLM-5.3-Flash","GLM-5.2","GLM-5-Turbo"]}` and `"account:zai-start-plan":{"availability":"available","current":true,"entitled":true}`.
- **Building blocks:** `newPatHTTPClient(origin)` (`patminter.go:368`; proxy resolved once, 15 s timeout), `patMaxBodyBytes = 1 << 20` (:109), coded transport errors (:1086-1103), options `WithPatOrigin`, `WithPatHTTPClient`, `WithPatClientVersion`, `WithPatCredentials` (:256-288), `[VERIFIED: internal/hostsvc/patminter.go:60]` `patDefaultOrigin = "https://api.z.ai"`. `patClientVersion(inst)` (`main.go:901-909`) is the desktop version. Wiring: `codingPlanMachinery` (:918-923), `buildCodingPlanMachinery` (:931-946), the `AuthConfig` literal (:970-978).
- **Read-back:** `[VERIFIED: internal/hostsvc/readback.go:301-304]` `func containsAllModels(got, want []string) bool {` / `if len(want) == 0 {` / `return false` — an empty want list never confirms. The probe prefers `[VERIFIED: internal/acpfront/auth.go:526]` `const probeAccountProvider = "account:zai-individual-coding-plan"`.
- **Catalog needs no change:** `[VERIFIED: internal/acpfront/configoptions.go:354]` `Value:       entry.Ref.ProviderID + "/" + entry.Ref.ModelID,`; the provider label rides the description (:140 `Description: pickNonEmpty(e["description"], e["providerLabel"]),`).
- **Nothing Start plan exists in production code** but a comment in `familysel.go`: no balance client, no reference to `zcode.z.ai` or `telemetry-state`.

## Q3. Candidate designs

| | A. Balance query in the coding-plan chain | B. Reuse a call the mint chain already makes | C. Ask the app-server |
|---|---|---|---|
| Mechanism | new `hostsvc` balance client feeding `BuildAccount` before the push | read plan state from `getCustomerInfo`, `api_keys` or `access_tokens` | call an app-server method that returns the balance |
| Files | 11 (Q5) | — | — |
| New external surface | one HTTPS GET to `zcode.z.ai` with the ZCode JWT; one read of `telemetry-state.json` | none | none |
| Feasible | yes | **no**: none of those calls returns Start plan state; the desktop takes Start plan ids from the balance only (D-avail:10; Avail:413 @3.17.1) | **no**: the protocol has exactly `provider/updateAccountConfig`, `provider/refreshRegistry`, `provider/testModelConnectivity` (`shared/src/zcode-protocol/index.ts` @3.17.1:4293-4306, @3.18.2:4399-4412; the installed agent bundle lists the same three and carries the balance URL once, only as an endpoint-table constant) |
| Failure behaviour | fail closed: rule omitted, overlay exactly as today | — | — |
| Latency | no serial time while the mint runs; at most cap − mint | — | — |
| Fake-wire testability | `httptest` server (the minter idiom) plus a scripted seam at `AuthConfig`; push, probe and read-back run on the existing fake rules | — | — |

The absence behind "no" for C is `inferred` from three protocol indexes and the bundle's method strings. Design A is also what the first-party architecture prescribes for a host (D-runtime:280-281).

**Behaviour of design A**

| State | Overlay pushed | Read-back want list |
|---|---|---|
| `zai` on the individual plan, balance active (this machine) | individual coding plan with its table ids + `account:zai-start-plan` with `["GLM-5.3-Flash"]`, `current` true | coding-plan models only |
| `zai` selected on the Start plan | `account:zai-start-plan` alone with the balance ids | the balance ids, awaited whole (HEAD fails earlier with no rule to entitle) |
| Logged in, no active Start plan | individual coding plan only — exactly today | coding-plan models only |
| Balance fails, times out, JWT or device id missing | individual coding plan only — exactly today, one structural log line | coding-plan models only |
| `bigmodel` family | not queried (no stored login); `account:bigmodel-start-plan` stays omitted | — |

## Q4. Pitfalls

1. **Token handling.** The JWT goes only into the `Authorization` header of one GET to the constant official origin over stdlib TLS; refuse redirects. Log codes, HTTP status and duration only — never the body or a value. Return coded errors only: `acpport.NewInternal("…: %v", err)` puts messages on the ACP wire. Never place the JWT in `provider/updateAccountConfig` params (D-runtime:297-299). Fixtures must not be JWT-shaped (`[VERIFIED: cmd/scan-secrets/main.go:110-111]` `eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`); use the minter tests' `"zc-synthetic-jwt-token"` posture.
2. **The personal model id.** The registry lists it beside the builtin ids whenever the Start provider is entitled: `[VERIFIED: experiments/captures/EXP-CODINGPLAN-CYCLE-01.jsonl:18]` `{"ref":{"providerId":"account:zai-start-plan","modelId":"glm-5.3-flash"},"label":"glm-5.3-flash","providerLabel":"Start Plan"`. Do not filter, rewrite or await it — it is never pushed.
3. **Same model under two providers.** `GLM-5.3-Flash` appears once per provider with the same name; the values differ and the descriptions differ (`"Z.AI Individual Coding Plan"` vs `"Start Plan"`, same line). `inferred`: whether the client's picker shows the description.
4. **`account:bigmodel-start-plan`.** No stored login here; query the `zai` family only (`[VERIFIED: internal/acpfront/auth.go:213]` `const authCodingPlanFamily = "zai"`).
5. **Read-back.** Keep Start plan models out of the want list beside a coding plan: a Start plan entry on builtin revision 48 is not observed (proven only at revision 44). The skip must be CONDITIONAL — with a Start-plan-only overlay the want list would be empty and never confirm. Reuse the declined plan's `Snapshot.Modes` side map and its two parity locks (mechanism only).
6. **Live refresh (261124-wlg), setModel validation (261124-w84), reasoning resolution (261125-0vv), resume (261128-cwy).** No code change; lock each with a test. Start plan entries carry their own reasoning levels (`GLM-5.3-Flash` low/high/max, default max; `GLM-5-Turbo` disabled/enabled — capture line 18).
7. **Latency.** Measured at the availability site (108 calls, 0 failed): median 356 ms, p90 479 ms, p99 985 ms, max 1145 ms; the same endpoint's worst over both sites was 7372 ms, longer than the whole budget. Hence a 3 s cap, concurrency with the mint, fail closed.
8. **A turn on a Start plan model is not at parity.** The desktop answers that model's runtime-headers ask with the ZCode JWT alone (`accountProviderRequestAuthService.ts` @3.17.1:83-86, @4.0.0:88-93); the bridge serves the PAT for every account ask (`internal/hostsvc/headers_pat.go:87-162`). The outcome is unobserved; the README already says "Start Plan does not work headless". Listing is parity; turn-time authentication is a separate decision.
9. **Plan identity and expiry.** Match `plan_id` OR `name`; honour `ends_at`. This account's plan ends 2026-11-30T01:00:00Z, after which parity correctly drops the rule — the human acceptance check must run before then or after a new claim.
10. **`app_version` and `X-Device-Mid`.** Send the real desktop version and the stored device id; never generate one. When it is missing, skip the call (the backend answers 400) and log a code.
11. **Push shape.** Sparse `{type, entitled}` access; `states` is a strict schema (`availability` one of `available`, `pending`, `unavailable`, `unknown`; `entitled` boolean; `current` optional).
12. **Fan-out.** The client spawns fresh bridge processes; each makes one balance call, with no cross-process cache. A 429 fails closed for that process only. A bridge-owned cache is new state and out of scope.
13. **Strict lint and docs gate.** No package-level variables, no context in structs, `lll` 120, `funlen` 60, `gocognit` 30 — put the concurrent fetch in one helper so `authenticateCodingPlan` stays flat; camelCase wire keys need the established `//nolint:tagliatelle` comment; a coded pass-through needs `//nolint:wrapcheck`. Docs: `V-SRC` tags only, no absolute path under a home directory, no `V-EXP` tag without a capture.

## Q5. Size

It fits one quick plan with three sequential TDD tasks, at the upper end of the batch: the declined plan was 9 files, this is 11 with one new external call. It needs no phase — no new ACP capability, no dependency, and the scripted-server idiom exists — but it needs one human live acceptance, because the header contract cannot be exercised by the executor.

| Area | Production | Tests |
|---|---|---|
| Balance client and pure rule functions (`internal/hostsvc/startplan.go`, new) | ~220 lines | ~350 lines (`startplan_test.go`, new) |
| Overlay start arm, gate method, chain wiring, read-back skip (`snapshot.go`, `familysel.go`, `auth.go`) | ~115 lines | ~500 lines (`snapshot_account_test.go`, `familysel_test.go`, `wantmodels_internal_test.go`, `startplan_parity_test.go` new) |
| Wiring and docs (`cmd/zcode-acp/main.go`, `README.md`) | ~20 lines | ~30 lines |

It outgrows a quick task only if the first live run reveals an undocumented header requirement, or if turn-time Start plan authentication, a cross-process cache or the bigmodel family is pulled in.

## Recommended approach

**Task 1 — the balance client (TDD, `internal/hostsvc`).** New `startplan.go`:
- `StartPlanState{Family string; Entitled bool; ModelIDs []string; Current bool}` and a seam `StartPlanBalancer` with one method, `StartPlan(ctx, family) (StartPlanState, error)`. Production: a `StartPlanBalance` built with the minter's option set (`WithStartPlanOrigin`, `WithStartPlanHTTPClient`, `WithStartPlanClientVersion`, `WithStartPlanCredentials`), its client from `newPatHTTPClient`, redirects refused.
- One pure decode function mirroring Q1 exactly: success envelope (numeric codes), expiry from the HTTP `Date` header, active-plan identity on `plan_id` or `name`, `model:` capabilities with the `show_name` fallback, the 22-id normalizer, case-insensitive dedupe, first-occurrence order.
- Every failure answers one coded error and `Entitled: false`: no JWT (no network call), no device id (no network call), transport error, timeout, non-2xx, 401 or 403, failed envelope, invalid JSON, body over `patMaxBodyBytes`.
- Request: `GET https://zcode.z.ai/api/v1/zcode-plan/billing/balance?app_version=<desktop version>` with `Authorization: Bearer <jwt>`, `X-Device-Mid`, `User-Agent: ZCode/<desktop version>`; the remaining desktop source headers are optional parity.

**Task 2 — the overlay and the chain (TDD).**
- `internal/interact/familysel.go`: decode `providerFamilyDomain` into `settingDoc`; add one method answering the start-mode vetoes and `current` — `(loggedIn, current bool)`: family mode not `apiKey`, stored login present, domain equals family. `Entitled` stays untouched.
- `internal/hostsvc/snapshot.go`: an account option carrying `*StartPlanState`. A rule whose mode is `start-plan` enters only when the state is entitled for that rule's family and the vetoes pass; it is pushed with `builtinModelIds` = the balance ids and `current` from the gate. Paid rules keep the gate and the verbatim mirror; amend the T-06-09 comment to say the start rule mirrors the desktop's OVERLAY, not the table.
- `internal/acpfront/auth.go`: an `AuthConfig` field for the seam (nil = no Start plan listing, so every existing test stays green untouched) and a deadline knob (0 = 3 s). In `authenticateCodingPlan`: after `codingPlanLogin` succeeds, start the balance call; after the eager mint, join it under its cap; pass the result to `BuildAccount`. Add `Snapshot.Modes` and the conditional read-back skip.
- `cmd/zcode-acp/main.go`: `telemetryStatePath()` beside `settingPath()`; the component in `codingPlanMachinery`; wire it in `buildFront`.

**Task 3 — locks, docs, gates.** Picker, `/model`, recoverable-refusal and live-refresh locks for a Start plan entry; a resume-path test; a budget test with a blocking double; a README paragraph that REPLACES the declined plan's wording (the bridge now follows the account's plan status), with the "does not work headless" paragraph kept. Full gates, then the human live check.

**RED candidates at HEAD** (`inferred`, not run): the tracer (pushed providers exactly `account:zai-individual-coding-plan` and `account:zai-start-plan` with `["GLM-5.3-Flash"]`); the read-back lock (a probe reply without Start plan entries still authenticates); the unit tests of the new functions (compile RED). **Green at HEAD by design:** a failed balance leaves the pushed providers exactly `account:zai-individual-coding-plan`.

## Standard Stack, Package Legitimacy, Don't Hand-Roll

No new library: `net/http`, `encoding/json`, `log/slog`, `context` from the standard library. No package is installed and `go.mod` / `go.sum` must not change. Do not build a second HTTP client (use `newPatHTTPClient`), another reader of `credentials.json` (use `CredentialStore.ZcodeJWT`), a new read-back (use `WatchRegistry`) or an ad-hoc case rule for model ids (use the desktop's 22-id list, test-locked). No JWT parsing is needed: the JWT is an opaque bearer string.

## Validation Architecture

Go tests with the race detector. Per task: `go test -race -count=1 ./internal/hostsvc/ ./internal/interact/ ./internal/acpfront/ ./cmd/zcode-acp/`. Per plan: `go test -race -count=1 ./...`, `go build ./...`, `go vet ./...`, `golangci-lint run`, `go run ./cmd/check-docs`. Nothing under `test/realdesktop` is enabled.

| Behaviour | Test type | Where |
|---|---|---|
| Request shape: method, path, `app_version`, three headers; no request without JWT or device id | unit over `httptest` | `startplan_test.go` |
| Classification: active, empty plans, expired, pending, active without balances, name-only plan, 401, 400, 5xx, timeout, invalid JSON, failed envelope, string code | unit table | `startplan_test.go` |
| Model ids: `model:` prefix, `show_name` fallback, normalizer, dedupe, order; token hygiene in logs and errors | unit | `startplan_test.go` |
| Start rule pushed only when entitled and with the balance ids; omitted for another family, hidden or without a login | unit | `snapshot_account_test.go` |
| Tracer, read-back beside a coding plan, Start-plan-only overlay, failed balance | integration on the fake wire | `startplan_parity_test.go`, `wantmodels_internal_test.go` |
| Selection, preservation, live refresh, resume, budget, nil seam | integration | `startplan_parity_test.go`, `resumeauth_test.go` |

## Security Domain (ASVS level 1, block on high)

Applies: V2 Authentication (the JWT is a bearer to its official origin, in memory only), V4 Access Control (entitlement is asserted for listing only; the backend is the authority at request time), V5 Input Validation (typed decode, body size cap, numeric status handling, printable-ASCII device id), V6 Cryptography (stdlib TLS; decryption through the existing `CredentialDecrypt` seam). Not applicable: V3.

| Threat | Severity | Mitigation |
|---|---|---|
| Credential disclosure: the JWT in a log, an error, a redirect, an ACP reply or the push params | high if unmitigated | Pitfall 1, each point test-locked |
| Fail-open listing without entitlement | medium | every failure class omits the rule; parity guard test |
| Denial of service of the silent chain | medium | own cap, concurrent with the mint, fail closed; budget test |
| Device identity | low | read-only reuse; never generated, written or logged in full |
| Supply chain | high if touched | no dependency; `go.mod` and `go.sum` outside the plan's file list |

## Environment Availability

| Dependency | Available | Note |
|---|---|---|
| Go 1.27.3; `golangci-lint` 2.15.0 through mise | yes | |
| `~/.zcode/v2/telemetry-state.json` with a printable `deviceMid` | yes | value not read |
| `~/.zcode/v2/credentials.json` entry named `zcodejwttoken` | yes | present by name in the encrypted layout the store handles; not decrypted in this research |
| Desktop version for `app_version` | yes | 4.0.0 |
| A live call to `zcode.z.ai` | forbidden for the executor | human acceptance only |

## Assumptions Log

| # | Claim | Section | Risk if wrong |
|---|---|---|---|
| A1 | Only `Authorization`, `X-Device-Mid` and `app_version` are required | Q1, Task 1 | a 400 fails closed; one follow-up after the live check |
| A2 | The revision-48 registry lists `account:zai-start-plan/GLM-5.3-Flash` once pushed entitled | Q4.5 | the entry does not show; the read-back is unaffected by design |
| A3 | A 3 s cap covers the entitlement call | Q4.7 | an occasional session lists no Start plan model |
| A4 | No undocumented app-server method returns the balance | Q3 | none: design A does not depend on it |
| A5 | The bridge's process fan-out stays under the endpoint's rate limit | Q4.12 | a 429 fails closed for one process |
| A6 | The bridge may keep the `apiKey` family-mode veto for the start rule | Task 2 | the desktop's behaviour there is unchecked; the bridge omits the rule (conservative) |

## Open Questions (claims not verified)

1. Which request headers the backend requires besides `Authorization` and `X-Device-Mid`.
2. Whether the registry of builtin revision 48 on desktop 4.0.0 lists the Start plan entry (proven only at revision 44).
3. What the backend answers to a turn on a Start plan model through the bridge.
4. The ZCode JWT's lifetime and refresh cadence; a stale JWT fails closed until the desktop refreshes it.
5. The desktop's Start plan behaviour when the family mode is `apiKey`.
6. Whether any undocumented app-server method exposes the balance.
7. Whether the client's picker distinguishes two options with the same name by their description.
8. Whether the personal id `glm-5.3-flash` still resolves at revision 48.
9. The RED candidates were predicted, not run.

## Sources

**Primary, read this session:** zai-org/ZCode source at `a60ba6a7` (local clone), `fec975905a` and tag `v4.0.0` = `a4b44451` (fetched read-only into scratch directories and byte-diffed); the first-party docs named in Q1 plus `docs/start-plan-runtime-selection-regression.md`; the installed 4.0.0 `resources/app.asar` and `resources/glm/zcode.cjs` (identifier counts, the canonical list); desktop logs under `~/.zcode/v2/logs/`, 2026-11-14 to 2026-11-28 (URLs, timings, result flags, plan identifiers — no payload or token printed); bridge source and the committed capture (lines 7, 18); local state by structure only (credential entry names, `telemetry-state.json` key presence, `setting.json` selection identifiers, the revision-48 table's account rules). **Secondary and tertiary:** none.

**Lookups not made:** Context7 — no third-party library is involved. Seam `classify-confidence`: `webfetch` = LOW by construction for fetch-class results, `context7 --verified` = MEDIUM; the findings rest on pinned first-party source, which the batch's evidence standard ranks above fetched documentation.

## Metadata

**Confidence breakdown:** desktop rule — HIGH (three pinned versions byte-compared, docs, bundle, logs). Bridge integration points — HIGH (read at `1565968`). Live HTTP contract — MEDIUM (documented minimum only). Size — MEDIUM (estimate against the declined plan's measured file set).

**Research date:** 2026-11-28. **Valid until:** 2026-12-05; re-check the plan state after 2026-11-30T01:00:00Z.

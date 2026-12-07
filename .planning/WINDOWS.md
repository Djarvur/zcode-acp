---
schema_version: 1
open_count: 24
waived_count: 0
fixed_count: 9
total_count: 33
last_updated: 2026-11-28T14:52:42.853Z
---

# Broken Windows Ledger

> Cross-phase defect register. With `workflow.windows_enforce` enabled, `/gsd-ship` blocks while `open_count > 0`.
> Waive with `gsd-tools windows waive <id> "<reason>"` (reason required).
> Mark fixed with `gsd-tools windows fixed <id>`.

| id | phase | kind | file | line | description | status | reason | recorded_at | resolved_at |
|----|-------|------|------|------|-------------|--------|--------|-------------|-------------|
| 1 | 01 | deviation | experiments/captures/EXP-TURN-01.jsonl | 1 | E2 turn-completion terminal signals are V-SRC-only (D-05 degradation): no completion envelope observed live; plan 01-03 must label affected claims V-SRC-only/V-RPT | open |  | 2026-11-19T06:32:58.823Z |  |
| 2 | 01 | deviation | experiments/README.md |  | Quota: 3 tiny sends issued vs 1 planned (two harness quiet-window mis-arms, fixed in-plan); 0 turns completed | open |  | 2026-11-19T06:32:59.065Z |  |
| 3 | 02 | stub | cmd/zcode-acp/main.go | 14 | var version = "0.0.0-dev" dev-fallback — stamping-contract placeholder until Phase 7 release flow stamps a real value (intentional, plan-documented) | open |  | 2026-11-19T13:47:11.362Z |  |
| 4 | 02 | stub | cmd/zcode-acp/main.go | 19 | main() implements only --version — real CLI/agent arrive with Phases 3-4 per D-06 (intentional skeleton, plan-documented) | open |  | 2026-11-19T13:47:11.524Z |  |
| 5 | 03 | stub | internal/supervisor/discover.go | 769 | defaultOverride production seam is a no-op until plan 03-07 wires the wrapper's explicit root / ZCODE_BUILTIN_PROVIDER_CONFIG_FILE config surface (seam implemented and test-injectable) | open |  | 2026-11-19T17:58:49.323Z |  |
| 6 | 03 | unrun-verify | internal/supervisor/realdesktop_test.go | 81 | Real-desktop positive path TestRealDesktop is manual-only (build tag + env guard) — scheduled END-OF-PHASE human verification, never run by CI or this plan | open |  | 2026-11-19T20:32:33.515Z |  |
| 7 | 03 | deviation | internal/supervisor/e2e_test.go |  | plan-text adaptation: the cancel turn is replayed as a SECOND supervised cycle serving the cancel-mid-turn corpus row, not a second machine on the happy child's Conn — the fake's Times=0 rules are unlimited, so the happy-turn send rule re-fires turn.completed on a second send and a same-Conn cancel would race a completed resolution; both cycles end in the zero-survivors staged shutdown | open |  | 2026-11-19T21:18:34.164Z |  |
| 8 | 04 | stub | internal/acpport/doc.go | 12 | acpport seam package pre-placed as skeleton (doc.go + pin_test.go) — adapter surface (types/agent/sink) lands with plan 04-02 | fixed |  | 2026-11-19T23:46:45.534Z | 2026-11-20T00:22:27.097Z |
| 9 | 05 | deviation | cmd/scan-secrets/main.go |  | [Rule 3] scan-secrets allowlist extended with the 05-06 self-declaring synthetic fixture marker (latent PR-gate failure) | open |  | 2026-11-20T15:16:11.286Z |  |
| 10 | 05 | deviation | cmd/scan-secrets/main.go |  | [Rule 3] scan-secrets allowlist extended with the 05-06 self-declaring synthetic fixture marker (latent PR-gate failure) | open |  | 2026-11-20T15:16:17.803Z |  |
| 11 | 05 | unrun-verify | test/realdesktop/apicycle_test.go |  | END-OF-PHASE REAL RUN: TestAPIKeyFullCycle against the live z.ai api-key account (guarded tier, orchestrator-run, quota-ledgered per experiments/README.md Phase-5 row + 05-USER-SETUP.md) — the D-06 live-keyring decrypt and the registry read-back verdict are proven only by this run | open |  | 2026-11-20T15:56:11.062Z |  |
| 12 | 05 | unrun-verify | internal/acpfront/auth.go | 155 | branch-(c) corrected chain real-half pending: authenticate probe-create verdict proven at the fake tier only; the REAL RUN re-run is 05-12's human checkpoint (UAT item 1) | open |  | 2026-11-21T08:45:52.672Z |  |
| 13 | 05 | unrun-verify | internal/acpfront/auth.go | 155 | branch-(c) corrected chain real-half pending: authenticate probe-create verdict proven at the fake tier only; the REAL RUN re-run is 05-12's human checkpoint (UAT item 1) | open |  | 2026-11-21T08:45:58.318Z |  |
| 14 | 05 | unmet-truth | test/realdesktop/apicycle_test.go | 208 | REAL RUN attempt 2 (EXP-APIKEY-CYCLE-02): file-read tool turn refused by the desktop turn latch ('another prompt is already running') — the real-tier full cycle remains unproven; auth read-back leg field-proven; next gap plan must add a turn-latch drain between sends | open |  | 2026-11-21T10:08:55.578Z |  |
| 15 | 6 | unrun-verify | test/realdesktop/codingplan_test.go |  | TestCodingPlanFullCycle real-account run is the human-gated end-of-phase UAT (D-12/D-13): executor prepared harness+runbook+ledger row PENDING; the run executes under human control at phase verification, never autonomously, never CI | open |  | 2026-11-22T04:52:07.817Z |  |
| 16 | 7 | deviation | .planning/tdd/07-01-task1-red.json |  | Task-1 RED landed as the plan-sanctioned CONFIRM-UNREPRODUCED branch: both WR-05 tests pass pre-fix (window cannot land), classifier verdict INVALID_RED unexpected_green persisted in the record; tasks 2-3 produced genuine RED_EVIDENCE_OK REDs | open |  | 2026-11-22T11:36:17.784Z |  |
| 17 | 7 | unrun-verify | .planning/phases/07-hardening-vm-manual-e2e-documentation/07-UAT.md |  | QA-02 VM field run of scripts/vm-e2e.sh is the human-gated end-of-phase UAT (D-05): executor staged the copy-pasteable runbook + PENDING ledger row; the one documented VM execution happens under user control at phase verification, never autonomously | open |  | 2026-11-22T14:45:18.280Z |  |
| 18 | 7 | unrun-verify | .planning/phases/07-hardening-vm-manual-e2e-documentation/07-UAT.md |  | QA-03 Orca card E2E through BOTH auth paths is THE phase user gate (D-06): executor staged per-path checklists + observation items + PENDING ledger row; the real-account run happens under user control at phase verification, never autonomously | open |  | 2026-11-22T14:45:18.399Z |  |
| 19 | 10 | unrun-verify | internal/supervisor/appimage_realdesktop_test.go |  | Manual-Only VER-02 real run not executed by the executor: ZCODE_ACP_REAL_E2E=1 go test -tags realdesktop -count=1 -run TestRealAppImageMount ./internal/supervisor/ must run once on a FUSE-capable host before ship | open |  | 2026-11-24T00:18:44.913Z |  |
| 20 | 261124-wlg | deviation | internal/acpfront/turnctx.go | 433 | Rule 2: explicit NoteConfigOptions accounting added outside plan allowlist to satisfy exhaustive lint; catalog updates bypass turn pump. | fixed |  | 2026-11-24T21:12:50.615Z | 2026-11-24T23:00:49.898Z |
| 21 | 261124-wlg | deviation | internal/acpfront/catalogrefresh.go |  | Rule 1: failed fan-out now fails the refresh pass so identical later signals remain retryable. | fixed |  | 2026-11-24T21:12:51.361Z | 2026-11-24T23:00:50.034Z |
| 22 | 11 | unrun-verify | cmd/check-docs/main.go |  | Documentation gate: originally blocked by mise trust, then executed; the shell implementation was later replaced by the Go cmd/check-docs gate. | fixed |  | 2026-11-25T13:32:19.775Z | 2026-11-25T17:58:07.921Z |
| 23 | 11 | unrun-verify | scripts/check-mise-tool-versions.mjs |  | Tool-version gate: originally blocked by mise trust, then executed successfully for Go, golangci-lint, GoReleaser, and Node; Bash was later removed from the managed toolchain. | fixed |  | 2026-11-25T13:32:19.948Z | 2026-11-25T17:58:08.102Z |
| 24 | 11 | unrun-verify | mise.toml |  | Named mise tasks now run the Go docs and secret commands; no Bash task or PATH requirement remains. | fixed |  | 2026-11-25T13:32:20.120Z | 2026-11-25T17:58:08.285Z |
| 25 | 11 | unrun-verify | .github/workflows/pr-sanity.yml |  | Hosted pr-sanity matrix has not been observed on GitHub; Linux, macOS arm64/amd64, Darwin cross-build, govulncheck, and secret-scan still require a green run with recorded head SHA, architectures, and resolved versions. | open |  | 2026-11-25T13:43:17.611Z |  |
| 26 | 11 | unrun-verify | scripts/check-mise-tool-versions.mjs |  | The mise-resolved four-tool runtime gate and mise task graph were executed successfully after explicit trust; Bash is no longer part of the managed toolchain. | fixed |  | 2026-11-25T13:43:17.794Z | 2026-11-25T18:29:45.586Z |
| 27 | 11 | deviation | .goreleaser.yaml | 35 | Rule 1: GoReleaser 2.20.2 archives.files adds extra filesystem members rather than selecting binaries; a non-matching sentinel glob suppresses default docs while archive ids select only zcode-acp. | fixed |  | 2026-11-25T14:07:16.281Z | 2026-11-25T14:07:16.593Z |
| 28 | 11 | unrun-verify | .github/workflows/release.yml | 34 | Release-specific mise exec commands were not run locally because mise.toml is untrusted; exact absolute GoReleaser 2.20.2 snapshot, verifier fixtures, version comparisons, and frozen-module gates passed. | open |  | 2026-11-25T14:07:16.778Z |  |
| 29 | 11 | unrun-verify | .github/workflows/release.yml | 16 | Hosted workflow_dispatch snapshot observation remains pending a branch push: confirm read-only rights, bounded module hydration, offline checksum/tidy, three archives plus checksums, verifier success, and publish-job skip; no tag was pushed. | open |  | 2026-11-25T14:07:16.961Z |  |
| 30 | 261128-cwv | unrun-verify | internal/acpport/userinput.go |  | Live Orca check not run by the executor (batch rule: no live model calls, no Orca restart or reinstall). Verified by source and tests only: Orca v1.4.280 pairs a listed other choice with a qN_other text companion and the bridge emits that shape (49e68cc). Unchecked: with a rebuilt zcode-acp installed where Orca launches it from, an AskUserQuestion shows the Other entry with a Type your answer box and a typed answer reaches the agent. | open |  | 2026-11-28T11:39:31.264Z |  |
| 31 | 261128-cwv | deviation | internal/acpport/userinput_internal_test.go |  | Plan-checker warning must_haves_derivation: the non-ordinary-ask skip guard (a missing qN stays unanswered for plan approval and MCP elicitation) had no planned test. Coordinator-documented deviation: TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks added in cadec7a, passing at RED and after GREEN (261128-cwv-task2-red-verbose.txt); an omitted guard is caught by that test alone (mutation check). The executor also added two rows to it (a pick beside typed text for MCP elicitation, single and multi-select) and companion-property checks in assertSingleSelect and assertMultiSelect. | fixed |  | 2026-11-28T11:39:46.370Z | 2026-11-28T11:39:46.731Z |
| 32 | 261128-cwx | unrun-verify | internal/acpport/agent.go |  | Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a successful session/resume emits exactly one available_commands_update addressed to the resumed id (cdbad2e). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, reopening an existing chat lists the slash commands in the composer without waiting on a discovery scan. | open |  | 2026-11-28T13:43:34.549Z |  |
| 33 | 261128-cwy | unrun-verify | internal/acpfront/lifecycle.go |  | Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a fresh wrapper process runs the silent authenticate chain before the backend session/resume (6aeda3f). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, a follow-up prompt in a chat on an account model runs after a Stop or an Orca restart (inferred, claims C8 and C9). Open gap, not claimed by this item: the personal-provider chat 9fb0489d (OpenCodeGo/deepseek-v4.1-flash), claim C10. | open |  | 2026-11-28T14:52:42.853Z |  |

````json
[
  {
    "id": 1,
    "kind": "deviation",
    "phase": "01",
    "file": "experiments/captures/EXP-TURN-01.jsonl",
    "line": 1,
    "description": "E2 turn-completion terminal signals are V-SRC-only (D-05 degradation): no completion envelope observed live; plan 01-03 must label affected claims V-SRC-only/V-RPT",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T06:32:58.823Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 2,
    "kind": "deviation",
    "phase": "01",
    "file": "experiments/README.md",
    "line": null,
    "description": "Quota: 3 tiny sends issued vs 1 planned (two harness quiet-window mis-arms, fixed in-plan); 0 turns completed",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T06:32:59.065Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 3,
    "kind": "stub",
    "phase": "02",
    "file": "cmd/zcode-acp/main.go",
    "line": 14,
    "description": "var version = \"0.0.0-dev\" dev-fallback — stamping-contract placeholder until Phase 7 release flow stamps a real value (intentional, plan-documented)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T13:47:11.362Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 4,
    "kind": "stub",
    "phase": "02",
    "file": "cmd/zcode-acp/main.go",
    "line": 19,
    "description": "main() implements only --version — real CLI/agent arrive with Phases 3-4 per D-06 (intentional skeleton, plan-documented)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T13:47:11.524Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 5,
    "kind": "stub",
    "phase": "03",
    "file": "internal/supervisor/discover.go",
    "line": 769,
    "description": "defaultOverride production seam is a no-op until plan 03-07 wires the wrapper's explicit root / ZCODE_BUILTIN_PROVIDER_CONFIG_FILE config surface (seam implemented and test-injectable)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T17:58:49.323Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 6,
    "kind": "unrun-verify",
    "phase": "03",
    "file": "internal/supervisor/realdesktop_test.go",
    "line": 81,
    "description": "Real-desktop positive path TestRealDesktop is manual-only (build tag + env guard) — scheduled END-OF-PHASE human verification, never run by CI or this plan",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T20:32:33.515Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 7,
    "kind": "deviation",
    "phase": "03",
    "file": "internal/supervisor/e2e_test.go",
    "line": null,
    "description": "plan-text adaptation: the cancel turn is replayed as a SECOND supervised cycle serving the cancel-mid-turn corpus row, not a second machine on the happy child's Conn — the fake's Times=0 rules are unlimited, so the happy-turn send rule re-fires turn.completed on a second send and a same-Conn cancel would race a completed resolution; both cycles end in the zero-survivors staged shutdown",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-19T21:18:34.164Z",
    "resolved_at": null,
    "milestone": null
  },
  {
    "id": 8,
    "kind": "stub",
    "phase": "04",
    "file": "internal/acpport/doc.go",
    "line": 12,
    "description": "acpport seam package pre-placed as skeleton (doc.go + pin_test.go) — adapter surface (types/agent/sink) lands with plan 04-02",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-19T23:46:45.534Z",
    "resolved_at": "2026-11-20T00:22:27.097Z",
    "milestone": "v0.20.0"
  },
  {
    "id": 9,
    "kind": "deviation",
    "phase": "05",
    "file": "cmd/scan-secrets/main.go",
    "line": null,
    "description": "[Rule 3] scan-secrets allowlist extended with the 05-06 self-declaring synthetic fixture marker (latent PR-gate failure)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-20T15:16:11.286Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 10,
    "kind": "deviation",
    "phase": "05",
    "file": "cmd/scan-secrets/main.go",
    "line": null,
    "description": "[Rule 3] scan-secrets allowlist extended with the 05-06 self-declaring synthetic fixture marker (latent PR-gate failure)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-20T15:16:17.803Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 11,
    "kind": "unrun-verify",
    "phase": "05",
    "file": "test/realdesktop/apicycle_test.go",
    "line": null,
    "description": "END-OF-PHASE REAL RUN: TestAPIKeyFullCycle against the live z.ai api-key account (guarded tier, orchestrator-run, quota-ledgered per experiments/README.md Phase-5 row + 05-USER-SETUP.md) — the D-06 live-keyring decrypt and the registry read-back verdict are proven only by this run",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-20T15:56:11.062Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 12,
    "kind": "unrun-verify",
    "phase": "05",
    "file": "internal/acpfront/auth.go",
    "line": 155,
    "description": "branch-(c) corrected chain real-half pending: authenticate probe-create verdict proven at the fake tier only; the REAL RUN re-run is 05-12's human checkpoint (UAT item 1)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-21T08:45:52.672Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 13,
    "kind": "unrun-verify",
    "phase": "05",
    "file": "internal/acpfront/auth.go",
    "line": 155,
    "description": "branch-(c) corrected chain real-half pending: authenticate probe-create verdict proven at the fake tier only; the REAL RUN re-run is 05-12's human checkpoint (UAT item 1)",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-21T08:45:58.318Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 14,
    "kind": "unmet-truth",
    "phase": "05",
    "file": "test/realdesktop/apicycle_test.go",
    "line": 208,
    "description": "REAL RUN attempt 2 (EXP-APIKEY-CYCLE-02): file-read tool turn refused by the desktop turn latch ('another prompt is already running') — the real-tier full cycle remains unproven; auth read-back leg field-proven; next gap plan must add a turn-latch drain between sends",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-21T10:08:55.578Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 15,
    "kind": "unrun-verify",
    "phase": "6",
    "file": "test/realdesktop/codingplan_test.go",
    "line": null,
    "description": "TestCodingPlanFullCycle real-account run is the human-gated end-of-phase UAT (D-12/D-13): executor prepared harness+runbook+ledger row PENDING; the run executes under human control at phase verification, never autonomously, never CI",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-22T04:52:07.817Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 16,
    "kind": "deviation",
    "phase": "7",
    "file": ".planning/tdd/07-01-task1-red.json",
    "line": null,
    "description": "Task-1 RED landed as the plan-sanctioned CONFIRM-UNREPRODUCED branch: both WR-05 tests pass pre-fix (window cannot land), classifier verdict INVALID_RED unexpected_green persisted in the record; tasks 2-3 produced genuine RED_EVIDENCE_OK REDs",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-22T11:36:17.784Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 17,
    "kind": "unrun-verify",
    "phase": "7",
    "file": ".planning/phases/07-hardening-vm-manual-e2e-documentation/07-UAT.md",
    "line": null,
    "description": "QA-02 VM field run of scripts/vm-e2e.sh is the human-gated end-of-phase UAT (D-05): executor staged the copy-pasteable runbook + PENDING ledger row; the one documented VM execution happens under user control at phase verification, never autonomously",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-22T14:45:18.280Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 18,
    "kind": "unrun-verify",
    "phase": "7",
    "file": ".planning/phases/07-hardening-vm-manual-e2e-documentation/07-UAT.md",
    "line": null,
    "description": "QA-03 Orca card E2E through BOTH auth paths is THE phase user gate (D-06): executor staged per-path checklists + observation items + PENDING ledger row; the real-account run happens under user control at phase verification, never autonomously",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-22T14:45:18.399Z",
    "resolved_at": null,
    "milestone": "v0.20.0"
  },
  {
    "id": 19,
    "kind": "unrun-verify",
    "phase": "10",
    "file": "internal/supervisor/appimage_realdesktop_test.go",
    "line": null,
    "description": "Manual-Only VER-02 real run not executed by the executor: ZCODE_ACP_REAL_E2E=1 go test -tags realdesktop -count=1 -run TestRealAppImageMount ./internal/supervisor/ must run once on a FUSE-capable host before ship",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-24T00:18:44.913Z",
    "resolved_at": null,
    "milestone": "v0.23.0"
  },
  {
    "id": 20,
    "kind": "deviation",
    "phase": "261124-wlg",
    "file": "internal/acpfront/turnctx.go",
    "line": 433,
    "description": "Rule 2: explicit NoteConfigOptions accounting added outside plan allowlist to satisfy exhaustive lint; catalog updates bypass turn pump.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-24T21:12:50.615Z",
    "resolved_at": "2026-11-24T23:00:49.898Z",
    "milestone": "v0.23.0"
  },
  {
    "id": 21,
    "kind": "deviation",
    "phase": "261124-wlg",
    "file": "internal/acpfront/catalogrefresh.go",
    "line": null,
    "description": "Rule 1: failed fan-out now fails the refresh pass so identical later signals remain retryable.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-24T21:12:51.361Z",
    "resolved_at": "2026-11-24T23:00:50.034Z",
    "milestone": "v0.23.0"
  },
  {
    "id": 22,
    "kind": "unrun-verify",
    "phase": "11",
    "file": "cmd/check-docs/main.go",
    "line": null,
    "description": "Documentation gate: originally blocked by mise trust, then executed; the shell implementation was later replaced by the Go cmd/check-docs gate.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-25T13:32:19.775Z",
    "resolved_at": "2026-11-25T17:58:07.921Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 23,
    "kind": "unrun-verify",
    "phase": "11",
    "file": "scripts/check-mise-tool-versions.mjs",
    "line": null,
    "description": "Tool-version gate: originally blocked by mise trust, then executed successfully for Go, golangci-lint, GoReleaser, and Node; Bash was later removed from the managed toolchain.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-25T13:32:19.948Z",
    "resolved_at": "2026-11-25T17:58:08.102Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 24,
    "kind": "unrun-verify",
    "phase": "11",
    "file": "mise.toml",
    "line": null,
    "description": "Named mise tasks now run the Go docs and secret commands; no Bash task or PATH requirement remains.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-25T13:32:20.120Z",
    "resolved_at": "2026-11-25T17:58:08.285Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 25,
    "kind": "unrun-verify",
    "phase": "11",
    "file": ".github/workflows/pr-sanity.yml",
    "line": null,
    "description": "Hosted pr-sanity matrix has not been observed on GitHub; Linux, macOS arm64/amd64, Darwin cross-build, govulncheck, and secret-scan still require a green run with recorded head SHA, architectures, and resolved versions.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-25T13:43:17.611Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  },
  {
    "id": 26,
    "kind": "unrun-verify",
    "phase": "11",
    "file": "scripts/check-mise-tool-versions.mjs",
    "line": null,
    "description": "The mise-resolved four-tool runtime gate and mise task graph were executed successfully after explicit trust; Bash is no longer part of the managed toolchain.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-25T13:43:17.794Z",
    "resolved_at": "2026-11-25T18:29:45.586Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 27,
    "kind": "deviation",
    "phase": "11",
    "file": ".goreleaser.yaml",
    "line": 35,
    "description": "Rule 1: GoReleaser 2.20.2 archives.files adds extra filesystem members rather than selecting binaries; a non-matching sentinel glob suppresses default docs while archive ids select only zcode-acp.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-25T14:07:16.281Z",
    "resolved_at": "2026-11-25T14:07:16.593Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 28,
    "kind": "unrun-verify",
    "phase": "11",
    "file": ".github/workflows/release.yml",
    "line": 34,
    "description": "Release-specific mise exec commands were not run locally because mise.toml is untrusted; exact absolute GoReleaser 2.20.2 snapshot, verifier fixtures, version comparisons, and frozen-module gates passed.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-25T14:07:16.778Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  },
  {
    "id": 29,
    "kind": "unrun-verify",
    "phase": "11",
    "file": ".github/workflows/release.yml",
    "line": 16,
    "description": "Hosted workflow_dispatch snapshot observation remains pending a branch push: confirm read-only rights, bounded module hydration, offline checksum/tidy, three archives plus checksums, verifier success, and publish-job skip; no tag was pushed.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-25T14:07:16.961Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  },
  {
    "id": 30,
    "kind": "unrun-verify",
    "phase": "261128-cwv",
    "file": "internal/acpport/userinput.go",
    "line": null,
    "description": "Live Orca check not run by the executor (batch rule: no live model calls, no Orca restart or reinstall). Verified by source and tests only: Orca v1.4.280 pairs a listed other choice with a qN_other text companion and the bridge emits that shape (49e68cc). Unchecked: with a rebuilt zcode-acp installed where Orca launches it from, an AskUserQuestion shows the Other entry with a Type your answer box and a typed answer reaches the agent.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-28T11:39:31.264Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  },
  {
    "id": 31,
    "kind": "deviation",
    "phase": "261128-cwv",
    "file": "internal/acpport/userinput_internal_test.go",
    "line": null,
    "description": "Plan-checker warning must_haves_derivation: the non-ordinary-ask skip guard (a missing qN stays unanswered for plan approval and MCP elicitation) had no planned test. Coordinator-documented deviation: TestMapElicitationOutcomeTypedTextIgnoredOutsideOrdinaryAsks added in cadec7a, passing at RED and after GREEN (261128-cwv-task2-red-verbose.txt); an omitted guard is caught by that test alone (mutation check). The executor also added two rows to it (a pick beside typed text for MCP elicitation, single and multi-select) and companion-property checks in assertSingleSelect and assertMultiSelect.",
    "status": "fixed",
    "reason": "",
    "recorded_at": "2026-11-28T11:39:46.370Z",
    "resolved_at": "2026-11-28T11:39:46.731Z",
    "milestone": "v0.24.0"
  },
  {
    "id": 32,
    "kind": "unrun-verify",
    "phase": "261128-cwx",
    "file": "internal/acpport/agent.go",
    "line": null,
    "description": "Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a successful session/resume emits exactly one available_commands_update addressed to the resumed id (cdbad2e). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, reopening an existing chat lists the slash commands in the composer without waiting on a discovery scan.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-28T13:43:34.549Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  },
  {
    "id": 33,
    "kind": "unrun-verify",
    "phase": "261128-cwy",
    "file": "internal/acpfront/lifecycle.go",
    "line": null,
    "description": "Live Orca check not run by the executor (batch rule: no Orca restart, no bridge replacement). Verified on the fake wire, in the client's source and in the installed bundle only: a fresh wrapper process runs the silent authenticate chain before the backend session/resume (6aeda3f). Unchecked: with the rebuilt zcode-acp installed where Orca launches it from, a follow-up prompt in a chat on an account model runs after a Stop or an Orca restart (inferred, claims C8 and C9). Open gap, not claimed by this item: the personal-provider chat 9fb0489d (OpenCodeGo/deepseek-v4.1-flash), claim C10.",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-11-28T14:52:42.853Z",
    "resolved_at": null,
    "milestone": "v0.24.0"
  }
]
````

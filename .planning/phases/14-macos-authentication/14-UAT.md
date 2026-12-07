---
status: complete
phase: 14-macos-authentication
source: [14-VERIFICATION.md]
started: 2026-12-03T20:11:18Z
updated: 2026-12-07T10:31:43.004Z
---

## Current Test

[testing complete]

## Tests

### 1. Live macOS Keychain coding-plan authentication
expected: On the current Mac with ZCode Desktop logged in to the intended coding-plan account, run `zcode-acp omp --print --mode text <file>` (or an Orca card) so `authenticate zai-individual-coding-plan` runs end to end while capturing scrubbed bridge logs. The Keychain item is found under service 'ZCode Credential Encryption' / account sha256(realpath(~/.zcode/v2/credentials.json)), the enc:v2:os credential decrypts, authenticate records success (read-back proven), and bridge logs/stdout contain no key material or plaintext.
result: pass

### 2. Real locked/missing Keychain errors
expected: On the same Mac, retry coding-plan authentication with (a) the login Keychain locked or unpromptable, and (b) the Keychain item missing. (a) an actionable locked error ('unlock the login keychain and retry'); (b) an actionable missing error ('log in to the ZCode desktop and retry'); neither echoes raw `security` stderr or key material.
result: pass
source: automated
evidence: internal/interact TestKeychainProbeRealMissingItem + TestKeychainProbeRealLocked over real /usr/bin/security against an isolated temp keychain — CI run 47799939996, macos-arm64 and macos-amd64 both green (internal/interact 8.4s confirms the locked arm executed). The locked arm accepts the locked marker (unpromptable) or the bounded actionable timeout (GUI prompt blocks the lookup); both carry the unlock hint and never echo raw stderr.

## Summary

total: 2
passed: 2
issues: 0
pending: 0
skipped: 0
blocked: 0

## Gaps

# REVIEW — accept `gates/posture` (`H-L57-1`'s `/v1/posture`), mutant pass

## 0. Orientation

`git log --oneline -3` at start: newest `a0c062528` (PROVER PASS 218, filed `24ROSTER-P2` MED and
`24META-P3` OPERATOR-lane). `gates/posture` was gated at r295 (RED by construction — no handler
existed) and built by the following builder round (`REPORT-H-L57-1-posture.md`): all four gates
(`G-POST-auth/-cold/-sealed/-dark-readback`) green, `gates/posture/mutants/` empty. Per `PROMPT-REVIEW.md`
§2 phase A, this is ACCEPTANCE — the highest-priority work this round (`ops/conductor/ADDENDUM.md`
"KEEP THE BUILDER FED": acceptance of greened work comes before any new gate).

Confirmed green myself before writing anything (not trusting the REPORT's own word):

```
CGO_ENABLED=1 go test -tags gate -count=1 -v -run TestGPOST ./gates/posture/...
--- PASS: TestGPOSTAuth (1.92s)
--- PASS: TestGPOSTCold (1.62s)
--- PASS: TestGPOSTSealed (3.80s)
--- PASS: TestGPOSTDarkReadback (1.98s)
PASS
```

## 1. Mutants written — one per gate, each the real defect shape, not an adjacent change

| mutant | targets | defect reproduced |
|---|---|---|
| `g-post-auth-drop-token-gate` | `G-POST-auth` | drops the `s.product` (per-run-token) wrapper from the `/v1/posture` registration — fail-open, exactly the "forgot to gate a new read behind the token" shape `docs/07` §2 warns against |
| `g-post-cold-fabricate-pbkdf2` | `G-POST-cold` (control) | the cold/unsealed boot branch reports `custody=="pbkdf2"` instead of `"unsealed"` — a box that never provisioned a mission would display a false, stronger claim about what protects data at rest (`docs/04` #2/#6 fabrication shape) |
| `g-post-sealed-always-se` | `G-POST-sealed` | collapses the sealed branch's `effectiveSECustody` if/else to unconditionally report `"se"` — a box explicitly forced into PBKDF2 would display Secure-Enclave custody |
| `g-post-dark-readback-not-persisted` | `G-POST-dark-readback` | deletes `s.darkAcknowledged.Store(true)` from `handleProvisionDark` — the dark POST still answers `{"acknowledged":true}` (CONTRACT.md's own named failure mode: "returns 'dark' directly in the response body... but stores nothing"), so every later, separate `GET /v1/posture` keeps reading `"unknown"` forever |

Each mutant verifies against CODE (grep before and after the `perl` substitution, not the mutant's own
exit code) and is anchored on a unique string confirmed not to collide with any other assignment in the
same file (`custody = "unsealed"` at `main.go:860` is the only bare occurrence; the sealed branch's
`if effectiveSECustody { custody = "se" } else { custody = "pbkdf2" }` block is contiguous and unique).

## 2. `--apply-all` result, verbatim

```
sh scripts/mutants.sh --apply-all gates/posture
mutant applied: /v1/posture is wired WITHOUT s.product — any request, tokened or not, now reaches handlePosture
  g-post-auth-drop-token-gate.sh: RED  (gate TestGPOSTAuth caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the cold/unsealed boot branch now reports custody=="pbkdf2" instead of "unsealed"
  g-post-cold-fabricate-pbkdf2.sh: RED  (gate TestGPOSTCold caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: handleProvisionDark no longer persists the dark acknowledgment; /v1/posture's network stays "unknown" forever
  g-post-dark-readback-not-persisted.sh: RED  (gate TestGPOSTDarkReadback caught it, -tags 'gate'; GREEN before the mutation)
mutant applied: the sealed branch now unconditionally reports custody=="se", regardless of effectiveSECustody
  g-post-sealed-always-se.sh: RED  (gate TestGPOSTSealed caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Ran in the FOREGROUND to completion, one sweep, per `PROMPT-REVIEW.md` §3. `git status --short
gates/posture/` after the sweep showed only the new `mutants/` directory — no stranded `temp-mutant`
commit, no leftover diff to `cmd/scd/main.go` or `cmd/scd/provision_refresh_dark.go`.

## 3. The builder's HOLES — resolved or deferred, each with a reason

From `REPORT-H-L57-1-posture.md`:

- **`custody=="se"` stays ungated end-to-end.** DEFERRED, same reasoning the CONTRACT already recorded
  and `gates/se-custody-default` already established as precedent: this sandbox cannot force a live,
  signed+entitled Secure-Enclave boot. Not a gap this unit's mutant pass can close — a LIVE confirmation
  on real signed hardware is the operator-run acceptance step the CONTRACT already names.
- **`"online"` is structurally unreachable.** RESOLVED by design — correct, not a gap. No mutant is
  owed for a value no code path may ever honestly produce; gating its *absence* would be gating against
  a hypothetical the codebase has no mechanism to even attempt.
- **Not built: posture immediately after `/v1/provision/refresh` or a zeroize.** DEFERRED — `docs/02`
  D-15 reads as "re-presents, decides nothing," and no row specifies a refresh/zeroize-readback property
  for this route. Left as a fresh, narrower question for whichever future finding, if any, names it —
  not invented here.
- **The `missionID` cold-branch naming note** (never explicitly assigned `""`, left at its zero value).
  RESOLVED — behaviourally identical to an explicit assignment; `G-POST-cold` exercises exactly this
  value and passed before and after the mutant pass. No action needed.

## 4. What the builder was right about

The builder's HOLES section repeated the CONTRACT's own recorded limits rather than silently working
around them or declaring them closed — in particular, flagging the `missionID` zero-value-vs-explicit-
assignment distinction as "not a disagreement" when it plainly could have gone unmentioned. That is
exactly the self-auditing discipline `PROMPT-REVIEW.md` §0 asks every role to hold itself to; worth
naming so the channel stays honoured.

## 5. My own errors, named

None found in this pass's own work. One near-miss while drafting `g-post-sealed-always-se.sh`: an early
draft left a dead no-op `if grep ... | grep -v ...; then :; fi` block (a leftover fragment from an
earlier, abandoned verification approach) that would have been inert but confusing to a future reader —
caught and removed before running the sweep, not after.

## 6. Next

`gates/posture` is DONE. With this acceptance, zero builder-actionable RED units remain
(`gates/grounding-absence-scope`/`gates/grounding-absence-cap` stay `D-40`-application-blocked — `docs/07`
§4 confirmed still carrying the original 3-member `downgrade_reason` set at HEAD). Per
`ops/conductor/ADDENDUM.md` "KEEP THE BUILDER FED," this round continues to gate the next unblocked item
in the pin: `24PERF-P1`.

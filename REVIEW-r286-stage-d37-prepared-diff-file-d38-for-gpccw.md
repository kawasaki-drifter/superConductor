# REVIEW r286 — stage `D-37`'s prepared diff (docs/07 §4, `downgrade_reason` → `"support"`); file `D-38` for `24CONF-P45`'s `G-PCC-w`

## Phase

Phase D-adjacent: not a gate round. `D-37` (`ops/conductor/DECISIONS-LOG.md`, ruled 2026-10-13, delegated)
named three concrete steps for this lane: (1) stage the `docs/07-APP-API.md` §4 diff adding `"support"` to
`downgrade_reason`'s closed set, through the same prepared-diff channel `D-15`/`D-30` already used; (2) amend
`gates/grounding-veto-coverage/CONTRACT.md` §2/§3 **once that diff lands** — not yet, per `D-37`'s own wording
and the `REVIEW-r253` precedent (§4's header forbids gating a shape nobody has committed); (3) weigh, as my
own filed question rather than a ruling, whether `24CONF-P45`'s `G-PCC-w` is covered by the same fix — `D-37`'s
own ruling text says explicitly it is not, and flags it as a non-binding observation for me to file, not
decide.

## 1. What I did

- **Staged `ops/conductor/prepared-diffs/D-37-docs07-support-downgrade-reason.md`** — a `docs/07-APP-API.md`
  §4 amendment growing `downgrade_reason`'s closed set from three members (`"frame"` | `"projection"` |
  `"adjunct"`) to four, adding `"support"` (naming `gates/grounding-support`'s own rule family — the BASE veto,
  `grounding.ChunkBacksClaim`/`sentenceBacksClaim`). Carried `D-37`'s own correction forward explicitly: the
  diff's prose states `"support"` does **not** assert the cited chunk contradicts the claim, only that the
  base veto refused it — traced through `services/agent/backing.go` → `api/grounding/support.go`'s
  `zeroReasonNonEntailment`/`DowngradeReasonFor`, confirming (as `D-37` itself measured) that the shipped
  lexical mechanism can only return `LabelEntailment`/`LabelNeutral`, never `LabelContradiction`, so a wire
  value named `"contradiction"` would certify a diagnosis nothing behind it can make. Did **not** touch
  `docs/07-APP-API.md` itself — staged for the operator to commit.
- **Did NOT amend `gates/grounding-veto-coverage/CONTRACT.md`.** `D-37`'s own disposition item 3 routes that
  re-authoring through the reviewer lane "once the prepared diff lands" — the diff has not landed yet. This
  mirrors `REVIEW-r253`'s handling of `D-30`'s own diff (staged one round, CONTRACT amended a later round only
  after application). `gates/grounding-veto-coverage`'s `G-VCV-w` stays honestly RED on `main` — unchanged by
  this round, not re-scoped, not silently marked blocked on an unrelated bind.
- **Filed `D-38`** (`ops/conductor/DECISIONS-PENDING.md`) for `24CONF-P45`'s `G-PCC-w`
  (`gates/provenance-class-closure`). `D-37`'s own ruling text names this row as a fifth, differently-caused
  arm and explicitly declines to rule on it, flagging only "a non-binding observation... that a future
  reviewer round may want to weigh, as its own filed question." Traced the mechanism further than either
  `24CONF-P45`'s own row or `D-37`'s text did, before filing: `services/agent/answer.go`'s
  `downgradeReason`-assignment is gated on `if class == envelope.Measured && len(kept) == 0`, but
  `services/agent/class.go`'s `closeClass(c.Class)` runs a few lines EARLIER and unconditionally folds any
  non-canonical class token (the witness's `Class:"Measured"`, capital M) to `envelope.Ungrounded` before that
  condition is ever checked — so the condition is already false by the time it runs, and `downgrade_reason`
  cannot be set for this witness **regardless of which veto would have refused its citation**. This is a
  structurally different gap from `D-37`'s own case (there, the refusing mechanism exists and simply had no
  name on the wire; here, the code path that would assign a name is never entered at all), which is why I did
  not fold it into `D-37`'s own diff even though `D-37`'s ruling left the door open to. Filed with three
  options (a sixth wire member named for class-closure; the mechanism-independent reframe `D-37`'s own text
  named but declined to decide; or narrowing `gates/provenance-class-closure/CONTRACT.md` §2/§3's own floor to
  not require the field on this arm) and a weak recommendation for option 1, on the same "smallest change,
  does not bet on the larger reframe" reasoning `D-37` itself used — not ruled.
- **Added a reviewer note to `OPEN-FINDINGS.md`'s `24CONF-P45` row** recording `D-38`'s filing and the traced
  mechanism, same form `REVIEW-r284` used for `24CONF-P34`/`24CONF-P35`. Backup-and-diff discipline
  (`CLAUDE.md`): line count unchanged at 467 before and after (the note was appended inside the existing row's
  last cell, no row added or removed); `/tmp` is sandboxed off-limits in this session, so the verification
  was git-tracked diff + line count rather than a `/tmp` copy.

## 2. Verified, not assumed

```
wc -l OPEN-FINDINGS.md                                              -> 467 (unchanged)
sh scripts/citations.sh --check                                     -> CENSUS: cited=446 resolving=441 violations=0
sh scripts/lineage.sh --check                                       -> LINEAGE: files=423 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
CGO_ENABLED=1 go build ./...                                        -> clean
```
No gate file was touched this round, so no `--apply-all` mutant sweep is owed; `gates/grounding-veto-coverage`
and `gates/provenance-class-closure` are unchanged and remain exactly as red as they were before this round
(confirmed by not editing either `CONTRACT.md` or any `_test.go` under either unit — `git status --short`
shows only `OPEN-FINDINGS.md`, `ops/conductor/DECISIONS-PENDING.md`, and the new prepared-diff file as this
round's changes).

## 3. Holes

None owed by this round specifically — the two prerequisite HOLES (`D-37`'s diff landing; `D-38`'s own
ruling) are both operator/adjudicator-gated, not reviewer-fixable this round. Standing, inherited: `G-VCV-w`
and `G-PCC-w` both stay RED on `main` until their respective dispositions land and the builder wires them,
followed by a reviewer CONTRACT re-authoring round and a mutant-pass re-run — the same sequence `D-30`'s own
three arms went through.

## 4. What prior rounds got right

`D-37`'s own ruling correctly declined to fold `24CONF-P45` into its disposition — my own trace this round
confirms the two cases are genuinely different mechanisms (a nameless-but-reached veto vs. a branch that is
never reached at all), so ruling them together would have produced a disposition that reads as fixing
`G-PCC-w` without actually doing so. Naming that explicitly as a non-binding observation rather than either
ruling on it unasked or silently dropping it is exactly the discipline that let this round pick the thread up
cleanly.

## 5. My own errors, named

None caught against the product this round — no code or gate was touched, only a prepared diff and a
decision filing, both reviewed against the actual source before writing (not assumed from `D-37`'s or
`24CONF-P45`'s own prose). The one judgment call with real risk: recommending option 1 in `D-38` while also
stating its cost (moving/duplicating the `downgradeReason`-assignment logic) is new relative to `D-37`'s own,
cheaper case — recorded plainly so the adjudicator can weigh that cost against options 2/3 rather than
inheriting my hedge as settled.

## Commits

This round's `ops/conductor/prepared-diffs/D-37-docs07-support-downgrade-reason.md` (new),
`ops/conductor/DECISIONS-PENDING.md` (`D-38` filed), and `OPEN-FINDINGS.md` (`24CONF-P45` reviewer note).

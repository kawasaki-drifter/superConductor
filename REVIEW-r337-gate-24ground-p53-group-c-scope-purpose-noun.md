# REVIEW r337 — gate `24GROUND-P53` group C (adjunct guard, scope) — `gates/grounding-scope-purpose-noun`

## Phase

Arc slot 2 (`ops/conductor/ADDENDUM.md`'s "Arc slot 2" section): read state fresh. `gates/
grounding-fronted-lead` (r336, this same HIGH finding's group D) is RED, authored, builder-owed — that is
exactly ONE unit waiting. Per this slot's own rule ("if there are fewer than two, author the next one"),
this round authors a second. No acceptance debt existed first (checked): every `gates/*/mutants/` directory
with recorded `.gate` files is non-empty except `grounding-fronted-lead`'s own (correctly empty — its gate
is RED against code that doesn't exist yet, same as this round's). Full gate-suite scan
(`CGO_ENABLED=1 go test -tags gate -count=1 ./gates/...`) turned up nothing else RED beyond the known,
pre-existing sandbox limitation (`gates/verbs`, `verbs-substance`, `wire`, `worthalook`,
`worthalook-resolve` all fail identically with `scd never wrote .run/address` — launching a live `scd`
process does not work in this sandbox; not a pending unit).

## Which finding, and why continuing it rather than switching

`ADDENDUM.md` §4's severity rule (HIGH before MED before LOW, among actionable OPEN findings) and arc
slot 2's own "gate the mechanism... rather than one word or one row per round" guidance both point the
same way: `24GROUND-P53` (HIGH for dogfood) is still live, r336 gated only its group D (2 of 10 rows); its
group C ("adjunct guard, scope", 11 rows) is untouched. `24CONF-P48` (also HIGH, filed same prover pass as
the incident r336 closed) was considered and set aside again this round: its remaining items (a)
`conduct.sh` HEAD-subject refusal and (b) a trap-based reset in `scripts/mutants.sh` are rails/tooling
work, not a `docs/02` product unit, and continuing the SAME HIGH finding `grounding-fronted-lead` already
has a gate open against (rather than starting a third, unrelated HIGH surface) keeps the builder's queue
coherent — r336's own "Next" section named `24GROUND-P53`'s remaining groups as the obvious continuation.

## What I measured before writing a single fixture row

Group C names 11 rows (`ops/24GROUND-P41-LIVE-evidence/P53-candidate-rows.md`). Measured each (disposable
in-package probe, `api/grounding/zz_p53_groupc_probe_test.go`, package `grounding`, written, run, and
**deleted before anything was staged** — `git diff`/`git status --short` on `api/grounding/` are empty;
`support.go` was temporarily patched twice during measurement — once to force `dropsScopeAdjunct` to
`return false` unconditionally, once to add a real candidate carve-out for `"self-defence"` — and both
edits were reverted by hand before this round's commit; `git diff api/grounding/support.go` is empty now):

- **`admit-01`/`admit-13`/`admit-15`** (one passage — the L22A2 table row, `ops/24GROUND-P41-LIVE-evidence/
  p43-candidate-rows.json` row 0, the SAME premise `gates/grounding-premise-construction`'s `foot` and
  `gates/grounding-fronted-redundancy`'s own `chunk` already use) isolate cleanly: refused via
  `reason="adjunct-guard"` at HEAD, flip to ADMITTED under a candidate `dropsScopeAdjunct` carve-out for
  the purpose noun `"self-defence"` (the same shape `G-PCX-head` already uses for `"use"`), and do NOT
  flip when only the guard-disable probe runs against a shortened one-sentence premise — the full,
  realistic table-row premise is what the gate's own fixture uses (§0 of the CONTRACT explains why).
- **`admit-44`** is refused via `reason="frame-guard"` at current HEAD, not `adjunct-guard` — the evidence
  file's own recorded mechanism (from an earlier commit) no longer matches; a different, unmeasured gap,
  not gated here.
- **`admit-51`/`admit-66`** and their natural controls `c10-on-51`/`c07-on-66` isolate to
  `dropsScopeAdjunct` exactly like the three gated rows, but need the real on-box entailer to actually
  flip ADMITTED — this sandbox's lexical fallback can't bridge either paraphrase (same shape
  `gates/grounding-fronted-lead/CONTRACT.md` §5 already names for `admit-37`/`admit-57`). Named residuals,
  not gated.
- **`admit-08`/`admit-55`/`admit-61`** — same "needs the real entailer" shape. **`admit-22`** is vacuous
  ("M82A1 is mentioned"). **`admit-25`** is a hard-wrapped mid-sentence line artefact the evidence file's
  own "also seen" section already flags as a likely separate cause. None gated.

**The regression I found and did not paper over.** The obvious candidate fix for `admit-01`/`13`/`15` — add
`"self-defence"` to `dropsScopeAdjunct`'s existing `"for" + "use"` carve-out, unconditionally — ALSO flips
`gates/grounding-fronted-redundancy`'s own already-ACCEPTED `ctl_dropped` control (claim: `"L22A2 is used
primarily by dog handlers."`, same premise) from REFUSED to ADMITTED. I ran the REAL sibling gate suite
with the candidate patch applied, not just my own probe:

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-fronted-redundancy/...
--- FAIL: TestGroundingFrontedRedundancy
    G-FRA-lex FAILED on 1/5 row(s):
      ctl_dropped: got ADMITTED, want REFUSED
```

`G-FRA/CONTRACT.md`'s own text already flagged `ctl_dropped`'s refusal as resting entirely on
`dropsScopeAdjunct`'s upstream firing (an "over-determined control," by that unit's own words) — this
measurement is the first time anyone has actually run a candidate fix against it. `G-PCX`'s own analogous
control (`ctl_moved_primarily`, same shape, `foot`'s premise) does NOT flip under the same patch — it's
independently caught via `non-entailment`. So the two "over-determined" controls named across the two
sibling units do not fail identically; I measured both rather than assuming they would behave the same way
once one did.

I reverted both temporary `support.go` edits by hand (`Edit`, not `git checkout`, since this sandbox's
approval gate blocks `git checkout`/`git stash` on a session-dirtied file) and re-verified `git diff
api/grounding/support.go` is empty before writing the CONTRACT.

## What I gated, and why only this much

New unit: `gates/grounding-scope-purpose-noun` (`G-SPN`). Three admit rows (`admit-01`/`13`/`15`, verbatim
from `p53-candidate-rows.json`), one reviewer-authored control (`ctl-exclusively`, measured refused
independent of the guard before being frozen), and — **not duplicated into this unit's own fixture, named
instead as an acceptance-time requirement (CONTRACT §6)** — a mandatory re-run of
`gates/grounding-fronted-redundancy`'s own `ctl_dropped` row, unmutated, from its own test file. Copying
that row into this unit's fixture would let it drift from the original the next time either premise
changes; re-running the real thing does not.

`CONTRACT.md` §0 records the full isolation measurement, including the regression, before a single row was
frozen; §1's `SPN-2` corollary states the property the naive fix lacks; §6 makes the cross-unit regression
check a required part of this unit's own acceptance, the same discipline `G-PCX/CONTRACT.md` §3 already
establishes for its own sibling re-runs.

**MEASURED AT AUTHORING, RED for the right reason:**
```
$ CGO_ENABLED=1 go test -tags gate -run TestGroundingScopePurposeNoun -v ./gates/grounding-scope-purpose-noun/
=== RUN   TestGroundingScopePurposeNoun
=== RUN   TestGroundingScopePurposeNoun/admit
    G-SPN admit: 3/3 rows wrong:
      admit-01: want ADMITTED, got REFUSED
      admit-13: want ADMITTED, got REFUSED
      admit-15: want ADMITTED, got REFUSED
=== RUN   TestGroundingScopePurposeNoun/control
--- FAIL: TestGroundingScopePurposeNoun (0.00s)
    --- FAIL: TestGroundingScopePurposeNoun/admit (0.00s)
    --- PASS: TestGroundingScopePurposeNoun/control (0.00s)
FAIL
```
All three admit rows fail for the named reason (wrongly refused); the control already passes (correctly
refused) — the "both halves" shape this unit's own CONTRACT §3 requires rather than merely asserts.

No mutant authored yet — the gate is RED against code that does not exist, so a mutant belongs to
acceptance (§6 records its shape, including the mandatory sibling-suite regression re-run, for whoever
greens this). `gates/grounding-scope-purpose-noun/mutants/` created empty.

Commands run after writing the gate, all clean:
```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0
sh scripts/lineage.sh --check                                         violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                         TRIPWIRE: deterministic subset GREEN
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-premise-construction/...   ok (unaffected, unmutated)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-fronted-redundancy/...      ok (unaffected, unmutated)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-scope-baseline/...          ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-scope-baseline-fronted/...  ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-headop-scope/...            ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-frame-precision/...         ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-coordinated-disjunct/...    ok
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-acronym-lead-scope/...      ok
```

## Where the prover/session hand and a prior reviewer round were right

`P53-candidate-rows.md`'s own mechanism grouping, again, is what made this gateable in one session instead
of re-deriving the over-refusal surface from scratch. And `gates/grounding-premise-construction/
CONTRACT.md`'s own correction round (which flagged `ctl_moved_primarily` as "over-determined... not
evidence that `admitsBlockRelocation` draws the right line") is exactly the discipline that let me think
to go check whether the SAME over-determination problem existed on `G-FRA`'s sibling control before
freezing a fix shape — that prior round's honesty about its own control's weakness is what pointed at the
regression this round actually measured.

## My own error, named

My first isolation attempt used a shortened, hand-trimmed one-sentence premise (just the L22A2 sentence,
without the surrounding table row, footnotes, and other sentences) rather than the full ingester-shaped
chunk. Against that shortened premise, the candidate fix did NOT reproduce the `G-FRA` regression — only
re-running against the byte-identical full premise `G-FRA`'s own gate uses surfaced it. This is
`24COND-GATELIVE-1`'s "never a hand-built, shortened premise" discipline failing exactly the way it warns
it will when skipped, measured against my own work rather than someone else's.

## Not this round's job / Next

- `24CONF-P48`'s rails-hardening items (a)/(b) — still ordinary, unblocked work (r336's own correction
  stands), not picked up this round; continuing the same HIGH finding `grounding-fronted-lead` already
  opened took priority per the above.
- `24GROUND-P53`'s remaining groups (A, B, E) and group C's eight ungated rows (§5's residuals) — not
  started.
- `24GROUND-P65` (MED–HIGH, filed prover pass 225) — not started; `24GROUND-P53` was already in progress
  and is the higher-severity row.
- Once the builder greens `gates/grounding-fronted-lead` AND `gates/grounding-scope-purpose-noun`, both
  owe a mutant pass before being called done — `grounding-scope-purpose-noun`'s own acceptance additionally
  requires the `gates/grounding-fronted-redundancy` regression re-run named in CONTRACT §6, not merely the
  unit's own mutant.

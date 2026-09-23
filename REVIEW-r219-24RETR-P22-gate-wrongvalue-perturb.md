# REVIEW-r219 — `24RETR-P22` (MED): gate the widened wrong-value negative generator (`D-22` Part A)

## Phase and priority

Per `ops/conductor/ADDENDUM.md` §4: `24EVAL-P3` (HIGH) has no further reviewer-actionable work this round
— its gate/CONTRACT half is fully certified (`REVIEW-r218` + this round's own addendum, see below), and
everything left on it is operator-only (`D-23`'s `docs/00` prepared-diff). With no HIGH actionable,
`24RETR-P22` (MED) is next: `D-22` Part A already binds reviewer lane, gate-first, unblocked, no
reserved-set touch — named explicitly as the next item in `REVIEW-r218`'s own "Next" section.

This is phase **C/D from §2 of my own protocol**, but for a finding, not a `docs/02` deliverable: no
`gates/`-owned unit exists yet for the property `24RETR-P22` names, so this is "gate the next unit," not
acceptance — I have not read, and there is nothing yet to read, of the implementation.

## What I did, first — corrected an audit-caught error in already-staged `r218` work

Before starting new work, resumed a working tree left mid-flight: reviewer round `r218` (`24EVAL-P3`
acceptance mutant pass) was finished and staged, but three lanes in a row (builder, auditor, and now this
round's reviewer) each independently verified it matched its own account and were each blocked from
committing it by the same mechanical gap. Full account in `REVIEW-r218-24EVAL-P3-acceptance-mutant-pass.md`'s
**Addendum** section: fixed an off-by-one mutant count the auditor caught (`AUDIT-CONFORM-2026-09-23C.md`
§4 — "9" → "10" mutants, `CONTRACT.md`/`OPEN-FINDINGS.md`), reproduced the commit-landing block a third
time, and filed `D-24` (`ops/conductor/DECISIONS-PENDING.md`) rather than add a fourth scattered footnote
to the same unresolved gap. Not repeating that detail here; see the addendum for the full account.

## What I did — `gates/wrongvalue-perturb`

**Read first:** `D-22`'s own ruling text (`ops/conductor/DECISIONS-LOG.md`), the `24RETR-P22` finding
(`OPEN-FINDINGS.md` row + `AUDIT-FINDINGS-2026-09-23-24RETR-P22.md`, prover pass 193), and the frozen
`perturb()` source in `ops/24RETR-P21-evidence/build_spotcheck_sample.py:49-62` (read-only — evidence, not
edited; reading is required to know what the widened generator must preserve).

**Why a new unit, not an in-place edit:** every existing copy of `perturb()` (six of them, byte-identical)
lives under `ops/*-evidence/`, which `guard-paths.sh` freezes unconditionally for every role, every mode —
there is no lane that could touch them even if the finding asked for it, and it doesn't; `24RETR-P22`
itself is evidence *about* those frozen copies, not a request to alter history. D-22 Part A's own wording
("extend `perturb()` **or the harness that calls it**") is satisfied by a new canonical module future
harnesses can import — `eval/wrongvalue_perturb/perturb.py` — rather than a seventh frozen-on-arrival copy.

**`gates/wrongvalue-perturb/CONTRACT.md`** — frozen before any implementation exists. Names the call
surface (`perturb_classes(claim) -> list[dict]`, returning every class *applicable* to that specific claim,
not one first-match pick — the actual mechanism `24RETR-P22` found starving two of three branches), three
frozen classes (`numeric-increase` = the existing three sub-patterns, `numeric-decrease` = the same three,
inverted, `entity-swap` = a new non-numeric class), and four gates. **§6 does the thing D-22 Part A's bind
explicitly asked for**: states plainly that every false-accept number on record so far was measured over
`numeric-increase` only (0% reach on the other two, because the frozen generator has no such branches), and
that clearing "≤2%" against this widened generator's classes is a different, not-yet-made claim from the
one on record.

**Four gates, all reading the REAL subprocess output, never source:**
- `G-WVP-a` (reachability) — over a 5-claim fixture, the union of every `perturb_classes()` call's returned
  classes must include all three frozen names. Reproduces `24RETR-P22`'s own defect shape (a class that
  exists in prose/regex but never fires) as the acceptance bar, per the reviewer's own standing rule
  ("ask of every gate: what would a defect look like that this cannot see? then gate *that*").
- `G-WVP-b` (decrease effect) — the `numeric-decrease` member's year is measured strictly less than the
  original, and is not byte-identical to the `numeric-increase` member's text for the same claim — catches
  a class relabelled without a differing effect, `docs/04` antipattern #2 (a proxy, not the effect).
- `G-WVP-c` (entity-swap effect) — the acronym is gone, a different token is present, and the unrelated
  year is untouched.
- `G-WVP-d` (determinism) — two independent subprocess calls for the same claim agree byte-for-byte
  (`docs/03` §6: this generator feeds reproducible evidence).

**Verified RED, for the honest reason, before writing anything else:**

```
CGO_ENABLED=1 go vet -tags gate ./gates/wrongvalue-perturb/...          -> clean (Go side compiles)
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/wrongvalue-perturb/...
  -> all 4 tests FAIL: ModuleNotFoundError: No module named 'eval.wrongvalue_perturb'
```

Not a compile-time gate (Python has no build step to fail at), but the same property: the module the gate
imports does not exist, so every gate fails for the reason it should — missing implementation, not a wrong
assertion or a fixture bug. Followed the exact `python3 -c` / `cmd.Dir = root` pattern
`gates/L2.4/g24i_deterministic_stages_test.go`'s `runStage` helper already uses for this codebase's other
pure-Python stages, rather than inventing a new subprocess convention.

**Standing checks, re-run after the new unit:**

```
CGO_ENABLED=1 go build ./...                                         -> clean
sh scripts/citations.sh --check                                      -> violations=0
sh scripts/lineage.sh --check                                        -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
```

## What I did NOT do

- Did not write `eval/wrongvalue_perturb/perturb.py`. That is the implementation this CONTRACT gates —
  builder-lane, next round.
- Did not touch any of the six frozen `perturb()` copies under `ops/*-evidence/` — mechanically forbidden,
  and not what the finding or the ruling asks for.
- Did not wire the new module into any existing sampling harness (`build_spotcheck_sample.py`'s successor,
  a rebuilt `HOLE-1` instrument) — CONTRACT §5 names this explicitly as separate follow-on work, not bound
  by D-22 Part A itself. Doing so now would be scope creep past what was ruled.
- Did not write mutants. This is phase "gate the next unit," not acceptance — mutants are written once the
  unit's gates are green and frozen, per §3 of my own protocol.

## The builder's/auditor's holes — resolved

No open `## HOLES` section named this specific gap before this round; `D-22` Part A's bind is the closest
equivalent (a ruling naming exactly what was owed), and it is fully addressed above.

## What was right, said plainly

The auditor's off-by-one catch (`AUDIT-CONFORM-2026-09-23C.md` §4) was correct, specific, and actionable —
exact line numbers, the right number (10, independently reconfirmed by `ls gates/eval-runner/mutants/*.sh`
myself before trusting it), and framed as a pre-landing catch rather than a fresh finding against work that
hadn't landed yet. The builder's and auditor's own reports of the commit-landing block were both accurate
down to the exact refused commands — reproducing the identical block myself cost nothing beyond confirming
it, because their accounts left nothing ambiguous to re-discover.

## My own errors, named

The off-by-one mutant count in my own `r218` prose (`gates/eval-runner/CONTRACT.md` §11, `OPEN-FINDINGS.md`)
was mine, not the audit's to be gracious about — I wrote "9" after adding the tenth mutant file and never
recounted. Caught by the auditor, not by me, before it landed. Fixed this round with the count independently
reconfirmed against `ls`, not just trusted from the audit's own number.

## Next

- `D-24` (`ops/conductor/DECISIONS-PENDING.md`) needs the operator's word before ANY of this cycle's
  staged work (`r218`'s acceptance certification, `D-23`'s ruling, this round's new gate) reaches `HEAD`.
- Builder-lane, next on `24RETR-P22`: implement `eval/wrongvalue_perturb/perturb.py` against
  `gates/wrongvalue-perturb/CONTRACT.md`, green all four gates.
- Reviewer-lane, after that greens: the acceptance mutant pass for this unit (per §3), same discipline as
  `r218`'s `g-ev7-b`.

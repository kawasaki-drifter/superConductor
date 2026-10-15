# AUDIT-FINDINGS — 2026-10-15 — PROVER PASS 226 (out-of-loop falsifier)

HEAD at orientation: `fb35fc547` (previous pass: 225 at `ba31c1dcd`). Working tree additionally carries an
in-progress, uncommitted builder unit (`gates/report-scoped-retrieval`, `24REPORT-P1`: `services/knowledge/
dense.go`, `services/knowledge/store.go`, `ops/conductor/DIGEST-20261015.md`, `TODO-report-scoped-retrieval-
builder.md`) — not yet accepted (no gate run claimed, no REVIEW/REPORT note), so not in scope for
falsification this pass; left untouched throughout.

## §0 Units/commits since pass 225 (`ba31c1dcd..fb35fc547`, 19 commits)

- `3b2a1f7b2` — REVIEWER r338: **accept** `gates/grounding-fronted-lead` (FRL-1 concessive carve-out,
  `24GROUND-P53` group D rows 34/62). Mutant written and run, unit DONE.
- `21e4e5841` — REVIEWER r341: **accept** `gates/grounding-frame-clause-boundary` FCB-11/FCB-12 (the "so"
  coordinate-clause carve-out, closing CONTRACT §5 residual 8's "so" half) and `gates/grounding-scope-
  purpose-noun` SPN-1/SPN-2 (the "for self-defence" purpose-noun carve-out). Both mutant passes written and
  run, both units DONE.
- `dd244dfbd` → `1e4abeafa` → `ffa0394f7` — REVIEWER r342: `24GROUND-P65` amendment #4 — `G-ABSCAP-k`/
  `G-ABSSCO-k` gated and accepted (builder fix `activeTransitiveSubject`), re-authoring two rotted sibling
  mutants. (`24META-OBS-3`, filed by the auditor against this amendment's own commit-split gap, stays OPEN —
  not re-adjudicated by this pass, outside prover lane.)
- `9501547e9` — REVIEWER r344: `24GROUND-P65` amendment #5 — `G-ABSCAP-l`/`-m`, `G-ABSSCO-l`/`-m` gated and
  accepted, **CLOSING `24GROUND-P65` in full** per both CONTRACTs' own §6 change-log and the `OPEN-FINDINGS`
  row (re-pointed, not re-authored, mutant; both full sweeps 11/11 RED, run foreground).
- `f32dfca42` — REVIEWER r343: `gates/report-scoped-retrieval` (`24REPORT-P1`) gated, CONTRACT-first — RED,
  not yet built. The builder's own in-progress, uncommitted work (above) is this unit's live attempt; not
  falsifiable yet (§4, below, records why).
- `16487c8d0` — AUDITOR twenty-third pass: one finding (`24META-OBS-3`), already on `OPEN-FINDINGS`, not
  re-litigated here (auditor lane, not prover).
- `d8d56ce67`, `2195f0858` — OPERATOR replay addenda (record-set re-measurements after the fronted-lead and
  "so"/purpose-noun carve-outs landed): original set 13/13 held, record moved 10→12→19 of 46, candidate set
  narrowed 38→14→11, controls held 0/14 throughout. Read, not independently re-run this pass (replay evidence
  is the operator's own measurement instrument, not a gate; re-running it is outside this pass's falsifiable
  surface and would duplicate, not falsify, a live-corpus replay already executed once).

**Three newly-accepted units this window: `gates/grounding-fronted-lead`, `gates/grounding-frame-clause-
boundary` (amendment FCB-11/12), `gates/grounding-scope-purpose-noun`. One arc fully closed: `24GROUND-P65`
(amendments #4 and #5, both sibling units). This pass falsifies the closed arc first (freshest, highest
amendment count, same family as pass 225's own finding), then spot-checks the three newly-accepted units'
own claimed cross-unit regression guarantees.**

## §1 Finding — `24GROUND-P66` (MED, over-refusal): the impersonal branch's claim-wide self-reference check
has no referent-awareness, and no control row in either absence-cap/-scope CONTRACT has ever exercised it

**Read first, not guessed at.** `cmd/scd/attribute.go:353-375` (`assertsAbsence`) and its own doc comments at
lines 322-351, read in full alongside both CONTRACTs' §3 tables (every row, both units) before forming this
hypothesis — specifically the comment block at `attribute.go:322-342` explaining WHY the active-transitive
branch is clause-scoped (`activeTransitiveSubject`, amendment #4/#5's own fix) while the impersonal branch is
claim-wide (`claimHasSelfReference`, computed once via OR across every clause, amendments #2/#3's own fix for
`G-ABSCAP-g/h/i`).

**The code's own justification for the asymmetry, quoted exactly** (`attribute.go:330-336`):

> "Every other absence-shape — the remaining, passive/impersonal absenceMarkers entries ("was not
> mentioned", "no direct comparison", …) and the three regex shapes below — names no subject at all; a
> corpus-silence claim phrased that way can split its OWN self-reference into a different clause by routine
> paraphrase ... without that split meaning anything about what the absence is predicated of. For these,
> axis 2 may be satisfied by a self-reference ANYWHERE in the claim — there is no competing named subject in
> the governing clause for the split self-reference to be 'not about'."

**This is true for a CORPUS-silence claim phrased impersonally (that is exactly what `G-ABSCAP-a/-b/-c` and
their under-cap mirrors `-g/-h/-i` measure) but false for a SUB-ARTIFACT-silence claim phrased
impersonally — a case the comment's own "names no subject at all" framing overlooks.** An impersonal passive
has no grammatical SUBJECT, but it routinely does name a referent via its own prepositional object — "No X
is mentioned IN THE WARRANTY CARD" governs "the warranty card" exactly the way "the warranty card does not
mention X" governs it with a subject. The code never checks for that prepositional referent on the impersonal
side; `clauseHasSelfReference` on that branch only ever asks "is there a self-reference token ANYWHERE in the
whole claim," which was tuned solely to defeat the g/h/i under-cap shape (a corpus-silence claim's OWN
self-reference, split into a different clause) — it has no mechanism to distinguish that from an unrelated
self-reference phrase describing provenance of a genuinely-backed, named sub-artifact fact.

**Why no existing control row could have caught this.** Both CONTRACTs' non-vacuity control (d) and every
combined/mirror control built on it (f, j, k, l, m — the entire five-amendment arc) use exactly one verb,
"does not mention," which `clauseAbsenceShape` classifies `absenceShapeActiveTransitive` (checked FIRST,
`attribute.go:419-423`, before the impersonal markers are even consulted — "does not mention" appears in BOTH
lists but the active-transitive check wins). Every control in the sub-artifact direction is therefore
clause-scoped by construction; the claim-wide impersonal branch has never once been exercised with a named
sub-artifact referent. The gap is structural, not a missed phrasing: the arc's own authoring convention (vary
delimiter/clause-order/coordinator on the SAME verb) cannot surface it, because the verb choice itself is
the uncontrolled variable that determines which of the two differently-scoped branches runs.

### Measurement 1 — `cmd/scd` package, `assertsAbsence` direct (disposable, deleted)

Written as `cmd/scd/zzprover226_probe_test.go` (package `main`), run, then deleted. `git status --short`
confirmed clean before writing and after deleting (modulo the pre-existing, unrelated `services/knowledge/*`
+ `ops/conductor/DIGEST-20261015.md` + `TODO-report-scoped-retrieval-builder.md` builder-in-progress state).

```
$ CGO_ENABLED=1 go test ./cmd/scd/ -run TestZZProver226 -v
=== RUN   TestZZProver226AbsenceImpersonalCrossClauseSelfRef
    assertsAbsence("The appliance's installation guide does not mention a warranty period, among the documents provided.") = false   <- known-good active-transitive control (G-ABSCAP-j's own shape), correctly NOT capped
    assertsAbsence("No warranty period is mentioned in the installation guide, which is one of the documents provided.") = true        <- WRONGLY CAPPED
    assertsAbsence("No service hotline is mentioned in the warranty card, according to the documents provided.") = true                 <- WRONGLY CAPPED
    assertsAbsence("A service hotline is not mentioned in the warranty card, which is among the documents provided.") = true            <- WRONGLY CAPPED
    assertsAbsence("There is no mention of a service hotline in the warranty card, which is one of the documents provided.") = true     <- WRONGLY CAPPED
--- PASS: TestZZProver226AbsenceImpersonalCrossClauseSelfRef (0.00s)

=== RUN   TestZZProver226AbsenceImpersonalStructuralRegexCrossClause
    assertsAbsence("No service hotline is mentioned in the warranty card, looking at these documents.") = true                          <- WRONGLY CAPPED (G-ABSSCO's own structural-regex axis)
    assertsAbsence("A service hotline is not mentioned in the warranty card, which is among these documents.") = true                   <- WRONGLY CAPPED
--- PASS: TestZZProver226AbsenceImpersonalStructuralRegexCrossClause (0.00s)
PASS
ok  	superconductor/cmd/scd	0.494s
```

Three distinct impersonal verb shapes (passive "no X is mentioned", bare "is not mentioned", existential "no
mention of"), each crossed with an unrelated self-reference phrase in a trailing relative clause — all wrongly
capped. Confirmed on BOTH axis-2 implementations: `gates/grounding-absence-cap`'s literal marker list
("documents provided") and `gates/grounding-absence-scope`'s structural regex ("these documents"), proving
the gap sits in `assertsAbsence`/`clauseHasSelfReference`'s shared impersonal-branch logic, not in either
sibling CONTRACT's own axis-2 widening mechanism specifically.

### Measurement 2 — `api/grounding` package, verbatim-quote score (disposable, deleted)

Written as `api/grounding/zzprover226_probe_test.go` (package `grounding`), run, then deleted. Confirms the
candidate claims are the mechanism's own highest-confidence input — exactly the discipline every amendment in
this arc uses (CONTRACT §1's backend-independence argument: a verbatim quote scores identically under either
backend, so this transfers to the real entailer without needing on-box access).

```
$ CGO_ENABLED=1 go test ./api/grounding/ -run TestZZProver226 -v
    ChunkEntailmentScore("No warranty period is mentioned in the installation guide, which is one of the documents provided.") = 1
    ChunkEntailmentScore("No service hotline is mentioned in the warranty card, according to the documents provided.") = 1
--- PASS
ok  	superconductor/api/grounding	0.278s
```

Both score exactly `1.0` once appended verbatim to a fixture chunk and quoted back — fully backed, same as
every row in both sibling CONTRACTs' own §2 fixtures.

### Why this is a fresh finding, not `24GROUND-P65` reopened

`24GROUND-P65` (CLOSED this window, amendment #5) was entirely about the ACTIVE-TRANSITIVE branch's clause
cut point — delimiter type, delimiter absence, coordinator word, sentence-period join — all on "does not
mention." `activeTransitiveSubject`'s fix (amendments #4/#5) closes all of that, confirmed holding: the known-
good control above (`G-ABSCAP-j`'s own sentence) correctly returns `false`. This finding is the OTHER branch
entirely — the impersonal shapes' deliberately claim-wide scoping, which amendments #2/#3 introduced
specifically to fix an under-cap gap on corpus-silence claims (`G-ABSCAP-g/h/i`), and which no amendment since
has re-examined for the over-cap mirror on sub-artifact claims. The two branches are independently
maintained, independently fixed five times over on one side and zero times on the other, and share no code
path — `assertsAbsence`'s own `switch` (`attribute.go:362-372`) dispatches to one or the other per clause,
never both.

### Reachability

At least as natural as the arrangements `-l`/`-m` just closed. "According to the documents provided" /
"which is one of the documents provided" are routine attribution hedges a generator could append to any
claim — and arguably MORE likely to attach to a passive ("No X is mentioned in Y") than to the active phrasing
every existing control in this arc happens to use, since passive constructions are the more common register
for hedged/attributed assertions in exactly the kind of generated prose this project's own `L3.8` explainer
produces.

### Fix shape (property, not code; no mechanism prescribed, per this arc's own §4 discipline)

The impersonal branch needs the same referent-awareness the active-transitive branch already has: if the
clause names its own sub-artifact referent (the object of a preposition the absence verb itself governs — "in
the warranty card", "for the installation guide"), an unrelated self-reference phrase elsewhere in the claim
should not satisfy axis 2 on that clause's behalf. This mirrors `activeTransitiveSubject`'s own "scope to what
the verb actually governs" fix on the branch that already has it, rather than adding a sixth punctuation- or
word-anchored patch to the branch that does not.

## §2 Spot-check of the three newly-accepted units' own claimed cross-unit regression guarantees

`gates/grounding-scope-purpose-noun`'s CONTRACT §6 claims its own fix must not reopen `gates/grounding-
fronted-redundancy`'s `ctl_dropped` control or `gates/grounding-premise-construction`'s `ctl_moved_primarily`,
and that this was measured, not assumed, at authoring. Re-ran all seven affected gate suites together, live,
rather than trusting the acceptance commits' own claimed counts:

```
$ CGO_ENABLED=1 go test -tags gate -count=1 ./gates/grounding-scope-purpose-noun/... \
    ./gates/grounding-fronted-redundancy/... ./gates/grounding-premise-construction/... \
    ./gates/grounding-fronted-lead/... ./gates/grounding-frame-clause-boundary/... \
    ./gates/grounding-absence-cap/... ./gates/grounding-absence-scope/...
ok  	superconductor/gates/grounding-scope-purpose-noun	0.357s
ok  	superconductor/gates/grounding-fronted-redundancy	0.586s
ok  	superconductor/gates/grounding-premise-construction	0.825s
ok  	superconductor/gates/grounding-fronted-lead	1.275s
ok  	superconductor/gates/grounding-frame-clause-boundary	1.877s
ok  	superconductor/gates/grounding-absence-cap	23.204s
ok  	superconductor/gates/grounding-absence-scope	23.041s
```

All seven GREEN together. The cross-unit regression claims in `gates/grounding-scope-purpose-noun/
CONTRACT.md` §0/§6 hold live, not only on paper.

`gates/grounding-fronted-lead` and `gates/grounding-frame-clause-boundary` FCB-11/12 were read in full (CONTRACT
§0-§6 both files) looking for an unnamed gap the same way `24GROUND-P66` was found in the absence arc. Both
CONTRACTs are unusually self-documenting about their own residuals (fronted-lead: `admit-37`/`-57` bare
"However," lead, the factive-reporting-clause shape, the citation-lead class; frame-clause-boundary: the "and"
half of the coordinate-clause residual, the coordinator-word axis at N=3, a colon/dash-joined clause) — every
gap this pass could construct by hand inside the time available was already named as an open residual in the
CONTRACT's own §5, not a fresh find. No NEW finding filed against either unit this pass; this is recorded as
"checked, nothing fresh found" per this role's own §2 discipline, not as "the unit is sound" — the named
residuals themselves stay open and are not re-litigated here (reviewer-lane, not prover-lane, to act on).

## §3 Tripwires

Deterministic `just tripwire` subset: **GREEN** — every line printed its own observed count, exit 0.
LIVE/unbuilt tripwires (`TestG12a`/`TestG13e` network/tier-laundering; the `operator-runtime`/`provision` LIVE
block; the `L2.3` SE-resident twin arm) **UNREACHABLE-PER-ROUND**, unchanged from every recent pass — no
on-box live hardware access in this sandbox.

Mandatory per-commit checks, run both BEFORE and AFTER the `OPEN-FINDINGS.md` append:

- `sh scripts/citations.sh --check` → `violations=0` (both times; `cited=475 resolving=469 declared=11`)
- `sh scripts/lineage.sh --check` → `violations=0` (`files=428 json-bindings=12`)
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go build ./...` → clean

`OPEN-FINDINGS.md` line count: 497 → 498, exactly one row added (the `24GROUND-P66` append), confirmed by
`wc -l` before and after per `CLAUDE.md`'s own post-edit discipline.

## §4 What this pass could NOT do

- Execute through the real on-box NLI entailer — no on-box model access in this sandbox. Backend-independence
  for `24GROUND-P66`'s own verbatim-quote construction is cited from both sibling CONTRACTs' own §1
  argument, not independently re-derived (the same posture pass 225 and every amendment in this arc already
  take).
- A real `/tmp` tree copy — refused outright by this sandbox's tool-approval gate (`/tmp` is outside the
  allowed working directories this session). Substituted the in-package disposable-probe convention this
  family's own prior amendments and passes already use (write, run, delete, confirm `git status --short`
  clean).
- Falsify `gates/report-scoped-retrieval` (`24REPORT-P1`) — gated (`f32dfca42`) but not yet accepted; the
  builder's own uncommitted, in-progress attempt is sitting in the working tree with no claimed-green test run
  and no REPORT note. Nothing to falsify yet; named, not silently skipped. Whoever runs the next prover pass
  after this unit is accepted should treat the scoped-retrieval SQL `IN (...)` construction (both the FTS and
  dense-vector call sites per the builder's own `TODO-report-scoped-retrieval-builder.md` plan) as a fresh
  seam worth an injection/escaping probe, given it is new SQL-building code on a user-influenced `doc_id`
  list — not measured this pass because the code does not exist yet at a stable, accepted commit.
- Re-run the operator's own replay-addendum record-set measurements (`d8d56ce67`, `2195f0858`) — these are a
  live-corpus replay instrument the operator's own session hand runs, not a gate; independently re-running it
  would duplicate rather than falsify a measurement already executed once this window.

## §5 Cleared this pass

`24GROUND-P65` (both amendments #4 and #5, both sibling units, all four new gate rows `G-ABSCAP-k/l/m` and
`G-ABSSCO-k/l/m`) — re-run live against the real, unmodified `activeTransitiveSubject`: the zero-delimiter,
conjunction-join, and period-joined arrangements all correctly stay `measured`/uncapped. `gates/grounding-
fronted-lead` and `gates/grounding-frame-clause-boundary` FCB-11/12 — read in full, no fresh gap found beyond
each CONTRACT's own already-named residuals (§2, above). The seven-gate cross-unit regression set `gates/
grounding-scope-purpose-noun`'s own CONTRACT claims — confirmed green together, live, not from the acceptance
commit's claimed count alone.

## Probe classes run this pass

1. Orientation diff against pass 225's recorded HEAD (19 commits), separating three newly-accepted units and
   one newly-closed finding-arc from one gated-but-unbuilt unit (not yet falsifiable) and two read-only
   operator replay commits (not a gate, not re-run).
2. Mechanism re-derivation from the property, not the fixture: read `assertsAbsence`'s own two-branch design
   and its own code-comment justification for the branch split, rather than re-running the existing fixture
   rows, to find the one case the justification's own language ("names no subject at all") does not actually
   cover.
3. Disposable white-box execution probes, both sides of the asymmetry this unit's CONTRACTs track (literal
   marker list AND structural regex), with a known-good control measured alongside every run to confirm
   isolation.
4. Verbatim-quote backend-independence re-confirmation (`ChunkEntailmentScore` against the real, unmodified
   `NewLexicalVeto`), the same discipline this arc's own amendments use, rather than assuming score=1.0 for a
   quote never actually scored.
5. Live cross-unit regression re-run (seven gate suites together) rather than trusting an acceptance commit's
   claimed count, targeting the one newly-accepted unit (`grounding-scope-purpose-noun`) whose own CONTRACT
   explicitly measured a regression risk against two sibling units' controls.
6. Full-CONTRACT read of the other two newly-accepted units (`grounding-fronted-lead`, `grounding-frame-
   clause-boundary` FCB-11/12) looking for an un-named gap; found none beyond what each unit's own §5 already
   surfaces — logged as "checked, nothing fresh" rather than silently skipped.
7. Mandatory §3 tripwire re-execution (deterministic subset) plus the four per-commit integrity checks, before
   and after the `OPEN-FINDINGS.md` append.

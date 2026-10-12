# AUDIT FINDINGS — `24GROUND-P42` — PROVER PASS 205, 2026-10-12

## Where

`api/grounding/support.go:1269-1316` (uncommitted working-tree diff at time of probing — the
`24GROUND-P41` fix draft `REVIEW-r255` verified-but-did-not-accept, builder-authored,
`REPORT-24GROUND-P41-builder.md`): `temporalRestrictionOperators` (the excluded map, line 1290) and
`frameGuard` (line 1308), the backend-independent guard `24GROUND-P41`'s own fix hoists into
`Veto.sentenceBacks`/`sentenceScore` (call sites: line ~450 `sentenceScore`, and the mirror in
`sentenceBacks`).

## The property claimed

`gates/grounding-backend-parity/CONTRACT.md` §1, `BKP-1`: *"A verdict `ChunkBacksClaim` gives under the
lexical fallback must be the SAME verdict it gives under the real entailment specialist, for every
(chunk, claim) pair already frozen by an accepted grounding unit."* The draft fix's own doc comment
(line 1296) extends this informally to the FRAME class generally: *"frameGuard... HOISTED to a
deterministic, backend-independent guard... so a backend swap cannot bypass it."*

The draft fix's own comment (lines 1269-1288) narrows this claim by construction: `frameGuard` excludes
the TEMPORAL RESTRICTION operator class (`when`, `whenever`, `while`, `whilst`, `until`, `till`, `after`,
`before`, `during`, `temporarily`, `initially`, `eventually` — the full `frameOperators` TEMPORAL
RESTRICTION section, lines 1290-1294) from the backend-independent guard, on the stated grounds that
these words are genuinely ambiguous between a restrictive reading (frame-setting, which `frameOperators`
models) and a narrative-sequencing reading (both clauses independently asserted) — and that including the
full class would red the already-accepted `gates/grounding-veto-denial-wrapper` (`G-DNW`)
`ctl-unrelated-marker` row (`"...was reset before the reactor exceeded its thermal limit."` ⊢ `"The
reactor exceeded its thermal limit."`).

## The effect measured

**The carve-out is necessary for `G-DNW` (confirmed) but reopens `24GROUND-P41`'s own defect for the
excluded class, under the real backend, on genuinely RESTRICTIVE uses of the same words — MEASURED
directly, not argued.**

Probe: a disposable, torn-down scratch package (`tmp-prover-probe-24GROUND-P41/probe_test.go`, created
under the repo root because this session's sandbox again refuses `/tmp` — same standing restriction
named passes 187-204 — run via `CGO_ENABLED=1 go test -tags gate`, then `rm -rf`'d; `git status --short`
confirmed clean before and after, showing only the pre-existing `api/grounding/support.go` /
`ops/conductor/DIGEST-20261011.md` dirt already on the tree at this pass's start). Four freshly
constructed (chunk, claim) pairs, each a RESTRICTIVE (not narrative-sequencing) use of an excluded
temporal operator, put to the same exported `grounding.ChunkBacksClaim` `gates/grounding-backend-parity`
itself uses, under both backends (lexical default, then `services/entail.Activate` with the same `D-29`
pins `gates/L3.8`'s harness and `G-BKP-real` use):

```
row                  chunk                                                              claim                          LEXICAL  REAL
when_restrictive     "The pump activates when pressure exceeds the rated threshold."     "The pump activates."         false    true
while_restrictive    "The valve stays open while the differential remains above         "The valve stays open."       false    true
                      setpoint."
until_restrictive    "The alarm stays silent until the sensor confirms a second          "The alarm stays silent."     false    true
                      reading."
during_restrictive   "The bypass loop carries flow during scheduled maintenance."        "The bypass loop carries      false    false
                                                                                           flow."
```

3 of 4 rows: lexical backend REFUSES (`backs=false`, `sentenceBacksClaim`'s own un-hoisted copy of
condition (4) still reads the FULL `frameOperators` map, temporal class included — confirmed from source,
the draft fix does not touch `sentenceBacksClaim` itself, only adds the new call sites), real backend
ADMITS (`backs=true`) — the SAME one-directional, backend-dependent split `24GROUND-P41` itself measured
for the un-hoisted condition, now reproduced for the one class the hoist deliberately left out. (The
fourth row, `during_restrictive`, happens to also refuse under the real backend — not because `frameGuard`
catches it, but incidentally, most likely because `numericGuard`/content-floor or the entailer's own
judgment refuses it on unrelated grounds; it does not contradict the other three.)

## Why the gate and its mutant both missed it

`gates/grounding-backend-parity`'s fixture (`CONTRACT.md` §4) is reused VERBATIM from
`gates/grounding-frame-class`'s and `gates/grounding-projection`'s own frozen rows — by design
(`CONTRACT.md` §4: *"this unit invents no new (chunk, claim) pair"*). None of those eleven refuse-rows
(`a1`-`a3`, `b1`-`b3`, `c1`-`c4`) or the projection witness use a TEMPORAL RESTRICTION operator — they are
CONDITION, multi-word CONDITION, and IRREALIS class words (`pending`, `barring`, `where`, `subject to`,
`as long as`, `in theory`, `planned`, `proposed`, `target`, `projected`, `once provisioned`). The CONTRACT
itself says so (the draft fix's own code comment, line 1286: *"24GROUND-P41's own measured breakdown...
never exercises this class... so excluding it here costs the finding nothing measured"*) — true of the
FIXTURE, not true of the PROPERTY. `G-BKP-real` will read 26/26 green once this fix lands and is gated,
and that green is a **proxy**: it certifies BKP-1 holds over the eleven rows two OTHER units happened to
author for OTHER reasons, not over the TEMPORAL RESTRICTION class the fix itself carves out by name. A
reviewer authoring the owed mutant (`CONTRACT.md` §6, `gbkp-real-ignore-the-real-backend`) would write a
mutant that reintroduces backend-sniffing — it would not, and structurally could not from the fixture
alone, write one that probes the one class the real fix already excludes, because no row in the fixture
is sensitive to that exclusion either way.

This is also not named anywhere load-bearing: the exclusion is documented in the code comment (lines
1269-1288) as "a residual... named as a residual rather than silently patched over," but it is **not** in
`gates/grounding-backend-parity/CONTRACT.md` §5 (written before the fix existed, so it could not be), not
in `REPORT-24GROUND-P41-builder.md`'s own HOLES section (which names only the served-wire half and
conditions (1)-(3) isolation — two residuals, not three), and not in `OPEN-FINDINGS.md`'s `24GROUND-P41`
row. The only place this gap is visible is a doc comment inside the uncommitted diff itself.

## Reachability / blast radius

- **Reachable today, on the installed real-entailer path** (`cmd/scd/main.go`'s `activateEntail()`, the
  appliance's documented NORMAL boot configuration — not hypothetical, per `24GROUND-P41`'s own row: an
  operator session-hand already ran a real `/v1/ask` round trip with the real entailer active). Any corpus
  chunk that states a fact restricted by `when`/`while`/`until`/`before`/`after`/`during`/etc., where a
  drafted claim drops the restriction, is a live `docs/00:47` IMMUTABLE-violation candidate under the real
  backend, UNCHANGED by this fix — exactly the shape the fix exists to close, for the twelve words it
  excludes.
- **Narrower than `24GROUND-P41` itself**: this fix closes the defect for five of the six conditions and
  five of six frameOperators classes (CONDITION, multi-word CONDITION/HEDGING, IRREALIS,
  ATTRIBUTION/EVIDENTIALITY, DEONTIC — all still fully hoisted) and for conditions (5)/(6)
  (fronted/scope-adjunct) entirely. Only the TEMPORAL RESTRICTION sub-class of condition (4) stays
  backend-dependent.
- **Not a regression the fix introduces where none existed** — before this fix, ALL of condition (4) was
  backend-dependent (the whole of `24GROUND-P41`). This finding is that the fix's own necessary exclusion
  (confirmed necessary for `G-DNW`, see Cleared below) leaves a residual slice of the ORIGINAL defect live,
  undisclosed outside a code comment, and invisible to the gate that is about to certify the fix as
  closing it.

## Cleared

- **`G-DNW`'s `ctl-unrelated-marker` row genuinely requires the carve-out.** Read
  `gates/grounding-veto-denial-wrapper/g_dnw_the_denial_wrapper_must_not_govern_the_veto_test.go:88-90`:
  chunk `"The technician's false alarm on the coolant gauge was reset before the reactor exceeded its
  thermal limit."`, claim `"The reactor exceeded its thermal limit."`, run under an `alwaysEntailer` test
  double (so this is a DETERMINISTIC-GUARD question, not a real-backend judgment question) — the claim
  does not carry `before`, so an un-excluded `frameGuard` reading the full `frameOperators` map would
  refuse this row and red the already-accepted, mutant-certified `G-DNW`. Confirmed by direct reading of
  the test and the accepted `CONTRACT.md` change log (#2, `REVIEW-r147`), not re-run (no reason to doubt an
  accepted, mutant-certified unit's own fixture). The builder's reasoning for the exclusion is sound; the
  finding here is about what the exclusion leaves open, not that the exclusion was wrong to make.
- Did not find any other `frameOperators` class with the same ambiguity (CONDITION, ATTRIBUTION,
  EVIDENTIALITY, HEDGING, IRREALIS words do not have an ordinary narrative-sequencing reading per the
  fix's own doc comment, which this pass did not re-litigate token by token beyond spot-checking a handful
  against the HEDGING/IRREALIS lists already read for `24GROUND-P41`).

## Fix shape (a property, not code)

Not "include the temporal class" — that regresses `G-DNW`, measured above. The property a gate should
observe: **a RESTRICTIVE use of a temporal-restriction operator loses its restriction under the real
backend at the same rate a non-temporal frame operator does; a NARRATIVE-SEQUENCING use is admitted at the
same rate `G-DNW`'s `ctl-unrelated-marker` already requires.** Whatever distinguishes the two readings
syntactically (clause-initial vs. clause-medial position is one candidate — every excluded-class row in
this probe is clause-medial restrictive, and `G-DNW`'s own row is also clause-medial but narrative — so
position alone will not separate them; this pass did not find the discriminator and is not claiming one
exists cheaply) is for the reviewer to gate, not for this pass to prescribe. At minimum: `CONTRACT.md` §5
should name this exclusion as a residual (it does not, because it predates the fix), and
`REPORT-24GROUND-P41-builder.md`'s HOLES section should carry it as a third item, not leave it recoverable
only from a code comment inside an uncommitted diff.

## Probe classes run this pass

(1) orientation against `AUDIT-LOG.md`'s last recorded pass/HEAD (204 at `06c99ea84`) and the six commits
since. (2) direct execution of the uncommitted working-tree diff's claims (not reading alone) via a
disposable in-repo scratch test package (sandbox blocks `/tmp` this session, same as every pass since
187), torn down after. (3) construction of FOUR new (chunk, claim) pairs from the PROPERTY (`BKP-1`,
backend-independence of the frame class) rather than from the existing fixture, specifically targeting the
one class the draft fix's own comment names as excluded — the seam between "what the reused fixture
measures" and "what the property claims," the same shape `24CONF-P35`/`24CONF-P33` already found one
level up in a different unit this same window. (4) cross-check against `G-DNW`'s accepted fixture to
confirm the exclusion's own justification, by reading rather than re-running (accepted, mutant-certified,
no reason to doubt it). (5) standing-tripwire re-execution (`just tripwire`, deterministic subset).
(6) integrity scripts (`citations.sh --check`, `lineage.sh --check`, `TestG09`).

## Tripwires

Deterministic subset GREEN, identical standing exceptions to every prior pass since 187:
`seal-fails-closed EPHEMERAL twins` UNREACHABLE-THIS-ROUND (screen locked, no SE key issuance this
session); the eight LIVE-hardware tripwires (`sandbox-denies-network`, `provenance-never-launders(tier)`,
`zeroize-RUNTIME-trigger`, `provision-ingest-wiring`, `provision-refresh-atomicity`,
`provision-dark-acknowledges`, `opaccess-engage-trigger`, `opaccess-cross-gate-refused`)
UNREACHABLE-PER-ROUND, same named condition every prior pass. No regression found.
`sh scripts/citations.sh --check`: `violations=0` (cited=407 resolving=402). `sh scripts/lineage.sh
--check`: `violations=0` (files=409). `TestG09`: pass.

## §4b intent check

Not run this pass (ran at pass 204, no whole-tier landing since). No correction to record against the
last-recorded summary.

## Not run / gap named

Did not probe conditions (1)-(3) (coverage/polarity/order) for the same backend-split question —
`REPORT-24GROUND-P41-builder.md`'s own HOLE 2 already names this as unmeasured, and this pass's probe
budget went to the TEMPORAL RESTRICTION class instead, which the fix's own comment flagged as a live
exclusion rather than an unexamined one. Did not probe whether a NARRATIVE-SEQUENCING reading of a
non-temporal frame word exists anywhere in the other four classes (CONDITION/ATTRIBUTION/EVIDENTIALITY/
HEDGING/IRREALIS) that would create a symmetric gap — spot-checked by reading only, not measured.

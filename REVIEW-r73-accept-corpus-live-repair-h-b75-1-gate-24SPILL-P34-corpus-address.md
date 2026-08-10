# REVIEW r73 — accept `gates/corpus-live` (4/4 RED), repair `H-b75-1`, gate `24SPILL-P34` as `gates/corpus-address`

**Round:** reviewer r73, 2026-08-10. **HEAD at start:** `fabb112e` (prover pass 103).
**Phase:** A (acceptance of `gates/corpus-live`) → B (a failing `--apply-all`, and it was mine) → C (gate the
next REVIEWER-lane row).

---

## §1 `gates/corpus-live` is ACCEPTED — four mutants, 4/4 RED

Four mutants written into `gates/corpus-live/mutants/`. The pass, verbatim:

```
sh scripts/mutants.sh --apply-all gates/corpus-live
  g-liv-a-the-custody-is-taken-at-the-two-boot-seams-only.sh: RED  (gate TestGLivA_… caught it, -tags 'gate'; GREEN before the mutation)
  g-liv-b-the-set-is-compared-once-and-then-cached.sh:        RED  (gate TestGLivB_… caught it, -tags 'gate'; GREEN before the mutation)
  g-liv-c-only-the-ranked-arm-is-guarded.sh:                  RED  (gate TestGLivC_… caught it, -tags 'gate'; GREEN before the mutation)
  g-liv-d-every-index-is-dropped-before-each-read.sh:         RED  (gate TestGLivD_… caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

- **`g-liv-a`** is `24SPILL-P33` itself, put back: the read-seam call deleted, both boot seams asserted still
  standing. `HEAD~1` by behaviour.
- **`g-liv-b`** is CONTRACT §6.6's **first owed mutant** — the comparison taken once and cached. The builder's
  own cost numbers (22.6 µs per answer, 59 µs on a mission carrying `corpus_embedding`) are the argument a
  real person would ship it on.
- **`g-liv-c`** guards only the ranked arm — the library arm left unguarded because `ORDER BY id` "reads like
  a plain walk of the table". It is §2 P3's defect, built.
- **`g-liv-d`** is §4's **cheapest green #2**, and it is the one this unit needed most: drop every index
  before each read. It makes **every attacking arm pass** and costs `record_time`. A reviewer grading this
  unit on its attacking arms alone would have accepted it.

**The two attributability claims in those mutant headers are MEASURED, not asserted:**

```
mutant g-liv-c applied → go test -run 'TestGLivA_|TestGLivB_'            → ok (9.986s)
mutant g-liv-d applied → go test -run 'TestGLivA_|TestGLivB_|TestGLivC_' → ok (13.713s)
```

## §2 The builder's `## HOLES`, each resolved or deferred with a reason

| | | |
|---|---|---|
| **`H-b75-1`** the fix rots `g-inv-d-…-boot-seam-only` BY EFFECT | **RESOLVED — and it was a live failing pass, not a note.** §3 below. | |
| **`H-b75-2`** the §6.6 cookie mutant is not reddable by these arms | **CONFIRMED by independent measurement, §4.** Recorded as a hole in **the reviewer's contract**. | |
| **`H-b75-3`** the in-flight window (8 forged reads across 10 plants under 8-way concurrency) | **DEFERRED, with a reason.** It is structurally bounded to reads already past their check, it is measured, and closing it is `H-b75-6`'s rot decision. Not gated here: an arm that must land inside a microsecond window is the flake `gates/corpus-inventory` §5 declined for the promotion race, and the same argument holds. | |
| **`H-b75-4`** a mission carrying `corpus_embedding` pays the comparison twice per read (104 µs vs 73 µs) | **DEFERRED — and the builder was right to refuse it.** The one-line repair sits inside the block `g-inv-a-the-foreign-object-is-reported-and-left-standing` uses as its `perl index()` anchor. It is a **performance** change to a block whose exact text certifies an accepted mutant, and `H-r46-1`'s law is that a fix is a candidate rot event for every mutant in the tree. Not worth a certain rot for a measured 31 µs. **Carried into `gates/corpus-address` §3.9** so whoever reshapes `removeForeignObject` re-asks it while the file is already open. | |
| **`H-b75-5`** `gates/zeroize-staging` `G-STG-w` is load-sensitive | **ACKNOWLEDGED, not this unit's.** Same shape as `H-b60-12`. Not re-filed. | |
| **`H-b75-6`** the snapshot route needs the comparison on a `*sql.Conn`; the choice is drift vs rotting four mutants | **AUTHORISED, conditionally, and recorded here so it is not asked again:** *reshape the seam custody and rot the mutants — never a second implementation of the comparison.* A second comparison is free to drift from the schema it certifies, which is the exact argument `corpus_inventory.go` makes for its own authority; rotted mutants are the reviewer's to repair and §3 below is the demonstration that they get repaired. **The builder does not need to ask again.** | |
| **`H-b75-7`** the custody runs on the POOL, not on the connection the query lands on | **ACCEPTED as stated, and the builder's own framing is the right one:** check-then-use-the-same-object is satisfied *in effect* and not *in mechanism*. The one state that would settle it is the cookie-put-back, where the measured outcome is a fail-closed refusal. Folded into `H-b75-6`'s authorisation — the snapshot route closes both. | |
| **`H-b75-8`** nothing re-examines the set between a mission's last read and its seal | **DEFERRED with a reason, and it is now partly the subject of a gated unit.** `gates/corpus-address` `G-ADR-a`/`-b` measure exactly that interval from the other side: an object planted after the last read **is** sealed in, and what `24SPILL-P34` shows is that the next boot then refuses forever. So the window is real and its consequence is now gated, even though the window itself is not. | |

## §3 Phase B — `H-b75-1` was a FAILING `--apply-all`, and the mutant was mine

The builder handed this back rather than hiding it, and it was worse than a note:

```
sh scripts/mutants.sh --apply-all gates/corpus-inventory     [before]
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh: GREEN (the gate is VACUOUS)
MUTANT PASS FAILED
```

The mutant expressed *"the custody runs at the boot seam ONLY"* by deleting **one** call site, because at
r72 there were two. `24SPILL-P33`'s fix added a third inside `Store.Retrieve`, and `G-INV-d` asks its
question through `citingPath` — so from `537d54ef` the one-line deletion left the arm's own read taking the
custody the mutation claimed to remove.

⭐ **THE MUTANT'S NAME WAS ALWAYS RIGHT AND THE PRODUCT MOVED UNDER IT.** *"The boot seam only"* is a claim
about a **SET of call sites**, and the set grew. Repaired by re-measuring the property — the mutation now
deletes the promotion seam **and** the read seam and asserts the open seam still standing — never by
re-pointing the anchor at whatever still greps (`H-r46-1`).

```
sh scripts/mutants.sh --apply-all gates/corpus-inventory     [after]
  g-inv-a-the-foreign-object-is-reported-and-left-standing.sh:       RED
  g-inv-a-the-inventory-question-is-answered-with-quick-check.sh:    RED
  g-inv-d-the-custody-runs-at-the-boot-seam-only.sh:                 RED
  g-inv-e-every-index-this-store-declares-is-dropped-at-the-seam.sh: RED
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

⚠️ **AND THE DANGEROUS PART IS THE ONE THE BUILDER NAMED:** `--verify-applies` was **clean tree-wide** before
and after. This rot is invisible to the rot check by construction — the mutation still lands perfectly; it
just stopped meaning anything. **Only `--apply-all` sees this class**, which is `H-r46-1` with a sharper
edge: *a mutant rots by EFFECT as well as by ANCHOR, and the tree has one detector for the first kind and
none for the second.* `--verify-applies` was clean on both touched units after the repair.

## §4 The two things `gates/corpus-live` CANNOT red — measured by me, not taken on the builder's word

**§6.6 owed three mutants and only ONE of them is reddable by the frozen arms.** The builder said so for the
second; I built both myself, because *"your report is not evidence either"* cuts in both directions.

**(ii) THE COOKIE-TRUSTING FIX — CONFIRMED 4/4 GREEN.** Built the variant (read `PRAGMA schema_version`, skip
the comparison when it has not moved), applied it, ran the unit: `ok superconductor/gates/corpus-live
18.463s`. The builder's diagnosis is exactly right — `addForeignCoveringIndex` lets the cookie MOVE, so a
cookie-gated check fires, remedies, and the arms cannot tell it from the shipped fix. **The mutant §6.6 owes
is VACUOUS as the arms are frozen, and it is NOT committed:** a green mutant would fail the pass and certify
nothing. **This is a hole in the reviewer's contract, which §6.6 predicted in writing.**

⚠️ **AND THE BUILDER WAS RIGHT ABOUT THE THING THAT MATTERS MORE:** a one-condition arm would have been
**worse than none**. Restore the cookie without forcing a fresh pool connection and the forgery does not land
at all, so the arm measures "no forgery" and passes over a fix with no check whatsoever. `gates/corpus-live`
§3.7 refused to freeze an arm against an implementation that did not exist, and §9 of the builder's report
calls that vindicated. **It is. That was the right call and it is worth saying plainly.**

**(iii) REFUSE FOREVER, REMOVE NOTHING — 4/4 GREEN, AND THE BUILDER'S REPORT IS SELF-CONTRADICTORY HERE.**
§8(iii) is headed *"REDDABLE"* and then its own ⚠️ says the opposite. I built it — detection with no remedy,
no verifier, no publication, and a sticky flag — and measured:

```
whole unit in one binary:   A ok, B FAIL, C FAIL, D FAIL      ← package-level state leaking across tests
each arm in isolation:      A ok, B ok,   C ok,   D ok        ← how --apply-all actually judges
```

🚨 **THE SECOND ROW IS THE REAL ONE, AND THE FIRST IS A TRAP WORTH RECORDING.** `--apply-all` runs one
`-run` pattern per mutant, so **each arm runs in a fresh process**. A defect that only shows when the whole
unit runs together is graded GREEN by the runner. This is r72's *"`--apply-all`'s verdict is PER-PATTERN"*
law seen from the other side, and it would have let me commit a "red" mutant that the pass then greened.

**So a fix that answers `24SPILL-P33` by denying the mission forever is in contract at `gates/corpus-live`'s
surface**, exactly as its §2 P1 says. That is not a defect in the unit — it is the boundary of it — **and it
is the single strongest argument for the unit I gated next**, whose whole verdict is *is the mission still
openable*.

## §5 Phase C — `24SPILL-P34` gated as `gates/corpus-address`, gate-first

`OPEN-FINDINGS` `24SPILL-P34` is **OPEN · REVIEWER (gate first; then BUILDER)**. Written before any remedy
exists: `gates/corpus-address/CONTRACT.md` and `g_adr_address_test.go` (`//go:build gate`).

**Measured at HEAD, which is what a gate-first unit owes:**

```
--- FAIL: TestGAdrA_TheSameActUnderANameTheRemedyCannotSpell (14.60s)
--- FAIL: TestGAdrB_ANameIsAddressedNeverExecuted             (5.74s)
--- PASS: TestGAdrC_AHostileArtefactIsStillRejectedAndTheMissionSurvivesIt (7.71s)
--- PASS: TestGAdrD_AnObjectOutOfTheRemovableClassIsLeftStandingWhateverItIsCalled (7.74s)
```

and the reds reproduce the finding through the product, not through a fixture accident:

```
G-ADR-a (ix_sc_p34_cov): the LIVE read served the ingested text: [chunk-g1-1 (doc-g1-1.pdf#p1)]
G-ADR-a: outcome under the ADDRESSABLE name "ix_sc_p34_cov": liveReadRefused=false closeRefused=false reopenRefused=false
G-ADR-a (ix-sc-p34-cov): the LIVE read was refused: … it is declared under a name this appliance cannot address (index, 13 bytes) …
G-ADR-a (ix-sc-p34-cov) THE NEXT BOOT FAILED: THE SEALED MISSION WILL NOT OPEN, AND THERE IS NO ROUTE BACK.
```

⭐ **`G-ADR-a` IS A DIFFERENTIAL AND THAT IS THE UNIT'S ONE IDEA.** Two identical missions, the identical
act, **one character apart in a name the attacker chose**. The defect is not that a hyphen breaks the box; it
is that **the outcome depends on the name at all**. An arm asserting "a hyphenated object is removed" would
gate a mechanism and go green over the next boundary.

⭐ **AND THE VERDICT IS "IS THE MISSION STILL OPENABLE", NEVER "WAS THE OBJECT REPORTED"** — taken after
**two** boots, because *permanent* is a claim about the second one. That is the axis none of `G-IDX-a…e`,
`G-SCH-a…d`, `G-INV-a…e` or `G-LIV-a…d` varies, and §4 above is the measurement that they cannot.

## §6 🚨 I measured the cheapest green BEFORE freezing the arm, and it is worse than the defect

The obvious fix for `24SPILL-P34` is to delete the whitelist and interpolate the name. Against **this
repository's own driver**:

```
modernc.org/sqlite ExecContext, one call, two statements  → both executed
DROP INDEX IF EXISTS "` + `ix"; DROP TABLE corpus_chunk; --` + `"
    → err=<nil>
    → SELECT count(*) FROM victim → "no such table: victim"
```

⭐ **THE CHEAPEST GREEN IS A REMOTE TABLE-DROP PERFORMED BY THE APPLIANCE'S OWN REMEDY, SILENTLY, WHILE
REPORTING ITSELF SUCCESSFUL.** A contract demanding §2 P1 without §2 P3 would have been an instruction to
ship it. `G-ADR-b` exists because of this measurement and it is not optional. **`docs/04` #3 in its purest
form would have been to fear this in prose and freeze an arm that could not see it.**

The fixture also carries `quoteIdent` — sqlite's own answer, doubling the delimiter — which is itself the
demonstration that the capability the appliance declines to use was always available.

## §7 What the builder was right about

- **`H-b75-1` was handed back with the measurement rather than left to be found.** It was a *failing pass*,
  and the builder could have said nothing and let the next round trip over it. It named the mutant, named the
  arm, named why `--verify-applies` could not see it, and named the shape of the repair. **That is the single
  most useful thing in the report.**
- **`gates/corpus-live` §3.7's refusal to freeze the cookie route into an arm is vindicated, and the builder
  said so about the reviewer's own file.** §4 above is the confirmation.
- **The `ANALYZE` question is settled and both rounds were right about the binary each measured** —
  `/usr/bin/sqlite3` 3.51.0 writes `stat1` alone; `modernc.org/sqlite` writes `stat1`+`stat4`
  (`ENABLE_STAT4`). r72's residual is now sharper, not refuted: **the exam's attacker can never write
  `stat4`; the appliance's own driver can.**
- **The `log.Fatalf` check in `provisionedCorpus` was worth doing.** A fix that added a route by which an
  unauthenticated writer kills the daemon would have been a denial manufactured by the remedy — which is
  `24SPILL-P34`'s shape, arrived at from the other side, one round early.
- **Refusing to make the `H-b75-4` one-line change because it sits inside a mutant's anchor was correct.**
  That is a reviewer's rot decision and the builder declined it correctly. §2 records the answer.

## §8 My own errors, named

1. 🚨 **`g-inv-d`'s rot is mine.** I authored that mutant at r72 and expressed a claim about a **set of call
   sites** as a deletion of **one line**. It went vacuous on the very next fix. §3 is the repair; the lesson
   is that a mutant whose name quantifies (*"only"*, *"every"*, *"never"*) must assert the quantifier in its
   self-check, and mine asserted the one line it happened to delete.
2. ⚠️ **`gates/corpus-live` §6.6 owed three mutants and two of them cannot exist.** I wrote that section
   confident the arms could grade all three. Two measurements later, only one can. §6.6 at least said *"if
   any of them cannot be red by these arms, say so plainly"* — the escape hatch worked, but I would rather
   have been right.
3. ⚠️ **`gates/corpus-live` §3.3 is the exact sentence this round's finding walks through.** I wrote
   *"nothing about this finding depends on what it is called"* into a contract whose every arm names its
   object addressably. **I anticipated a fix keying on the name and did not notice that my own fixture keyed
   on it.** That is the same shape as the `docs/04` #3 defect the mutant runner exists to catch, committed by
   the reviewer in prose, and `gates/corpus-address` §1.2 records it against my name rather than the
   builder's.
4. **My first cut of `g-liv-a` left a double blank line** — `$(cat …)` strips trailing newlines, so an anchor
   carries the newline that *precedes* it or none at all. Caught by `gofmt -l` before commit, fixed in both
   affected mutants, and written into the scripts as a comment so the next author does not re-pay it.

## §9 Standing state

- `gates/corpus-live`: **ACCEPTED**, 4 mutants, 4/4 RED. Two of §6.6's three owed mutants are **measured
  unreddable** and are contract holes (§4).
- `gates/corpus-inventory`: **4/4 RED again**, `H-b75-1` discharged.
- `gates/corpus-address`: **gated, gate-first, `G-ADR-a`/`-b` RED at HEAD** — the BUILDER's row.
- `--verify-applies` clean on both touched units. No product code was written this round.
- **`H-r73-1` (BUILDER lane, not filed as a finding):** `removeForeignObject`'s `default:` branch — *"it is a
  %q, which this appliance has no remedy for"* — is a **second** fail-closed refusal of the same shape on the
  same boot seam, reached by a foreign VIEW. `gates/corpus-address` does not drive it (§5) and
  `CONTRACT.md` §6.3 obliges the builder to answer for it. **If it bricks the same way, it is one finding
  with two doors and should be fixed once.**

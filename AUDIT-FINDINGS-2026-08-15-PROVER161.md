# AUDIT — out-of-loop prover pass 161

**HEAD `ecf4b1b03`** (`REVIEW-r132`: `24GROUND-P18` accepted, `G0.15` certified 102/102 by run).
**Delta audited:** `d8f083a02..HEAD` — three recorded mutants for `G0.15`, a disposition banner on
`gates/grounding-support-per-clause/CONTRACT.md`, a completeness banner on `gates/D0/GATES.md`. **No product
code moved.**

**One OPEN finding: `24GATE-P5` (MED).** Cleared: C1–C5 below. Tripwires §3. Intent §4b.

---

## 1. `24GATE-P5` — THE CENSUS READS ONE SURFACE FORM OF A WARRANT, AND IT IS THE POSSESSIVE

### Where

- `gates/D0/g15_certification_warrant_test.go:324-351` (`g15Extract` — the whole resolution rule)
- `:330-334` (the forward-only window) · `:339` (the negator span) · `:92` (`g15Window = 60`)
- `:291-303` (`g15CheckExtractor`'s control table — the axes it varies, and the two it does not)
- `:98-99` (`g15MinClaims = 20` / `g15MinUnitsNamed = 8` — the anti-vacuity floors)
- `gates/grounding-frame-class/CONTRACT.md:95` (the live sentence the negator silences)
- `api/grounding/support.go:198-200`, `:556-559` (the two live product warrant sites)

### The property claimed

`G0.15`'s header (`:30-33`): *"For every certification claim about a unit in the STANDING corpus: the named
unit must EXIST, and it must have at least one RECORDED MUTANT."* The file records three limits with care —
it cannot catch *"certified by less than it claims"*, it cannot see *"accepted, and RED at HEAD"*, and
(`:91`) *"THIS GATE CANNOT SEE A WARRANT THAT IS NOT ADJACENT TO ITS SUBJECT."*

**All three recorded limits are about how MUCH the gate checks. None is about WHICH SENTENCES it can read.**
The gate resolves a warrant by scanning forward from a unit token for an epithet within 60 bytes, with no
negator in between. That recognises exactly one English construction: the possessive/appositive
``` `gates/x`'s accepted, mutant-certified `ARM` ```. Every other ordinary way of writing the same warrant is
invisible, and that is not written down anywhere.

### The effect measured

All runs in a disposable copy at `ecf4b1b03`; live tree touched only by this file. Probe = the gate's own
extractor re-implemented byte-faithfully, then one assumption removed at a time.

**Baseline reproduced.** 88 claims over 38 distinct units, 0 false warrants — gate `ok`. My replication
matches `REVIEW-r132`'s census exactly.

**(a) DIRECTION — the epithet before its subject. GATE GREEN WITH A FALSE WARRANT STANDING.**

| # | mutation to `api/grounding/support.go` | `G0.15` |
|---|---|---|
| M1 | forward swap, the shipped mutant's shape: `` `gates/grounding-frame-class`'s accepted, mutant-certified `G-FRC-e` `` → `` `gates/grounding-support-per-clause`'s … `` | **RED** ✓ |
| M2a | same false claim, epithet moved before the name: `` the accepted, mutant-certified `G-FRC-e` (`e2`) of `gates/grounding-support-per-clause` `` | **RED — FOR THE WRONG REASON** |
| M2b | same, at `:556`, reflowed so no other epithet falls in the window | **GREEN** |
| M2c | same, at `:198`, **all three recorded mutants' anchors byte-untouched** | **GREEN — whole `gates/D0` package `ok`, 361.686s** |

M2a is worth its own line: the gate reddened, but its own quote shows it resolved the epithet belonging to the
*next* unit in the list — `` …`gates/grounding-support-per-clause`, `gates/grounding-frame-position`'s
accepted… ``. **A red that lands on the right unit for the wrong text is not a detection**; it is bleed. Live
today: **9 of the 88 standing claims (10.2%) have another `gates/` token between the subject and the epithet
they are resolved against.**

M2c is the decisive one. The sentence now reads *"the CONTENT FLOOR of three accepted, mutant-certified
controls: `gates/grounding-frame-class` (…), `gates/grounding-frame-position` (…) and
`gates/grounding-support-per-clause` (…)"* — the retired, zero-mutant, RED-at-HEAD unit credited as an
accepted control, **in the same file and the same shape as `24GROUND-P18`'s original defect**, with the entire
D0 exam green. Certification is provably undisturbed: the shipped mutant's anchor line is byte-identical, and
applying `g15-the-warrant-is-copied-onto-an-uncertified-unit` on top of M2c still **FAILs** the gate. **The
unit stays certified 102/102 while the defect it exists to catch stands in the product.**

Census under M2c: **88 → 85 claims**, 38 units unchanged. The anti-vacuity floors are 20 and 8. **Three
warrants left the census and the floor had 65 claims of headroom** — the floor cannot observe this erosion at
any realistic scale.

**(b) THE NEGATOR IS UNBOUND — it need not negate the epithet. MEASURED LIVE.**

`:339` skips a claim if any of {`not`,`never`,`no`,`nor`,`neither`,`without`,…} appears between the name and
the epithet, whatever that word actually negates. Ten spans are suppressed at HEAD. One is not a denial:

> `gates/grounding-frame-class/CONTRACT.md:95` — **"Frozen: `gates/grounding-support` and
> `gates/grounding-projection` are NOT edited.** Both are accepted and mutant-certified."

The `NOT` negates *edited*. *"Both are accepted and mutant-certified"* is a full-strength warrant on two
units, and the census reads **zero** claims from it: `grounding-projection` is suppressed by the stray
negator, `grounding-support` is 68 bytes away and over the 60-byte budget.

Both units are certified today (`grounding-support` 2 recorded mutants, `grounding-projection` 5), so the
sentence is TRUE and there is no live false warrant. **But the tree's own recorded mutant makes it false.**
`g15-the-cited-unit-loses-its-recorded-mutants` strips every `.gate` from `gates/grounding-support`; run on the
box, `G0.15` reds naming **eleven** claims — and `:95` is **not among them**, though it is now false. Both
`grounding-frame-class/CONTRACT.md` hits in that list quote `` …`gates/grounding-support`'s accepted… ``: the
possessive form, again. The mutant passes on the eleven sentences written one way and is structurally blind to
the twelfth written another.

### Why the gate AND its mutants both missed it (`docs/06` §0)

**The mutants are written in the surface form the extractor already reads, because they were written by
someone reading the extractor.** Two of the three literally reuse an existing
`` `<unit>`'s accepted, mutant-certified `` string — one copies it onto the wrong unit, one appends a new one
— and the third depends on eleven standing claims that are all that same possessive. **No mutant varies the
GRAMMAR of a warrant, so no mutant can discover that grammar is the census's real filter.**

And the extractor's own control table (`:291-303`) shows the empty cell. It varies **distance** (adjacent vs
*"too far to attribute"*) and **polarity** (warrant vs three denials). It never varies **direction**, and never
varies **connective** (possessive / appositive / list-distributive). That is pass 156's law landing on the
apparatus that recorded it: *the author who varies one axis deliberately is the least likely to notice the
other.* The recorded limit at `:91` names DISTANCE and reads like it covers this — it does not. In a list,
every member is adjacent to its subject in the only sense a reader has.

### Reachability / blast radius

**No live false warrant at HEAD — 88 claims resolve, 0 bad.** This is a blindness finding, not a breach.

What makes it MED rather than LOW:

1. **The gate's own remedy invites the evasion.** Its failure text says *"THE REMEDY IS TO MAKE THE SENTENCE
   TRUE"* and warns against deleting the unit's name. It does not warn against **rephrasing**, which is
   cheaper than either fix, reads as an improvement, and silently exits the census. `:556`'s live
   *"the CONTENT FLOOR of three accepted units:"* is already the front-loaded form — those three warrants are
   caught only because each ALSO carries a redundant trailing possessive. Deleting the redundancy is a pure
   copy-edit that blinds all three.
2. **Blast radius is the whole class `G0.15` is the sole control for** — 88 claims across 38 units, including
   the live product veto comments in `api/grounding` and the frozen contract rows where the copy chain began.
3. **Latency.** `24GROUND-P18` needed three rounds and five landings to be seen, and that was with the
   sentences *inside* the census. A warrant that never enters it gets zero rounds.
4. It is `24GROUND-P20`'s neighbour, not its duplicate. P20: the census keys on praise, the damage needs no
   praise. **P5: even when the praise is there, the census reads only one word order.**

### The shape of the fix — a property, for the reviewer to gate, not code

**The subject of a certification epithet is the sentence it sits in, not the 60 bytes before it.** Every
`gates/` unit token in the same sentence/clause as an `accepted|certified` epithet is a candidate subject, in
either direction, and must resolve.

Three sub-properties, each independently gateable:

- **Direction.** A warrant whose epithet precedes its subject must resolve identically to one whose epithet
  follows it. The extractor's control table must carry the empty cells of its own 2×2 — direction × polarity —
  plus one list-distributive case (*"three accepted units: A, B and C"*), which is the form the corpus already
  writes.
- **The denial must govern the epithet.** A negator suppresses only if it negates *accepted/certified* —
  `grounding-frame-class/CONTRACT.md:95` is the standing counter-example and should be a fixture.
- **The anti-vacuity floor must observe RESOLUTION, not volume.** A floor of 20 against a corpus of 88 cannot
  see three warrants leave. The observable that moves is the count of unit tokens that have an epithet *in
  their sentence* and were successfully resolved — a warrant dropping out of the census should red, not go
  quiet.

**Cheaper sufficient alternative, if widening the grammar is judged too costly:** keep the extractor, and red
on any epithet that resolves to **no** unit token in its sentence. That is the *"three accepted units:"* shape
exactly, it needs no new grammar, and it cannot be greened by rephrasing — because the trigger is the praise
word the author wanted to keep.

---

## 2. Cleared this pass — what I could NOT break

- **C1 — the three recorded mutants are honest.** Each applies, each reds, each re-measures its own
  precondition at run time (refuses if the credited unit acquired a mutant, or stopped being a unit). All
  three anchors verified byte-present at HEAD. `g15-the-cited-unit-loses-its-recorded-mutants` correctly
  leaves the `.sh` scripts and the gate file in place — it models *lost certification*, not *deleted unit*.
- **C2 — the scope halves are genuinely both covered.** I expected the mutants to plant only under `gates/`
  and probed for it; they do not. One plants in `api/grounding/support.go`, one in `gates/superd/CONTRACT.md`,
  one withdraws certification in `gates/grounding-support`. Removing `api` from `g15Claims`'s roots would red
  a mutant. **Not covered by any mutant:** `services`, `cmd`, `scripts`, `docs`, `justfile` — dropping any of
  those five from the roots list leaves all three mutants RED. Recorded, not filed: no warrant lives in them
  today (measured).
- **C3 — the judgement control discriminates.** `g15RecordedMutants` distinguishes certified / bare /
  script-with-no-`.gate`, built in a temp dir, and the halfway state is also driven in the LIVE tree by the
  decertify mutant. The pass-154 defect (a control that can only certify the half that reads it) is closed
  here.
- **C4 — the 8 claims skipped as unrecognised paths are all benign.** Inspected every one: seven name a FILE
  or an umbrella directory (`gates/L2.2/mutants/`, `gates/L0`, `gates/README.md`), one is a `scripts/` string
  literal. None is a unit-level warrant in disguise. The recorded limit at `:137-141` holds.
- **C5 — the reverse-direction sweep found no live false warrant.** 42 reverse-order candidates across 25
  units; the single hit that resolved to a zero-mutant unit
  (`gfrc-e-declare-every-unlisted-token-frame-bearing.sh:13`) is a **false positive of my probe** — the
  epithet belongs to `gates/grounding-support` (true, 2 mutants), and r131 already annotated the neighbouring
  mention *"that unit is not authority"*. Recorded so the next prover does not re-run it blind.
- **NOT re-measured this pass:** tree-wide `just mutants` and `just gates`. The 0-ROTTED figure is **CARRIED**
  from pass 159 / r131. `24GATE-P1` and `24GATE-P2` remain the open rows about why nobody reads that signal.

---

## 3. Tripwires

`just tripwire` **EXECUTED** in the copy, deterministic subset **GREEN, EXIT 0**; clone clean afterwards.

- **The record is append-only** — PROVEN (surface + effect).
- **No unauthenticated file read on the loopback API** — PROVEN.
- **Provenance never launders** — PROVEN on the deterministic half; the **tier** half
  (`L1.3/TestG13e_MlxLabelledSwapStillRefused`) is LIVE-only, **unreachable-by-prover**.
- **The seal fails closed** — PROVEN on the persistent family's refusal direction; the POSITIVE round-trip and
  the MINT branch are SE-entitlement-blocked, **unreachable-per-round** (revival: `gates/L2.3/CONTRACT.md`,
  `24SIGN-P1`/`24BUNDLE-P1`).
- 🚨 **The sandbox denies network** — `L1.2/TestG12a_NetworkDeniedByEnforcement`, **UNREACHABLE-BY-PROVER for a
  NINTH consecutive pass.** This is a `docs/00` §2 COMPUTE property that **no automated pass has ever proven**
  — only its profile text has been read. Nine passes is past the point where another log line is the right
  response. **It needs a hardware hour in front of Dave.**

---

## 4b. Intent — self-check run, no new row

Re-read `docs/00-PRODUCT.md` from the file before judging anything, as §4b requires. The intent is three verbs
— ANSWER, REPORT, COMPUTE — and *"everything else exists to make those three trustworthy."*

**Self-check:** my working summary going into this pass was already the certification apparatus, and I record
that first because §4b says the prover noticing its own compression is the most valuable thing this section
produces. It is now **four consecutive passes** (158, 159, 160, 161) whose findings are entirely about the
exam, and **this pass's delta contains no product code at all** — three mutants and two prose banners.

**`24INTENT-Q7` already asks the units' question and is NOT re-filed.** Its evidence strengthens by one:
`docs/00:116`'s meaning-aware redirect now has a sixth consecutive lexical round against it, `G-SWS` is still
BLOCKED, and there is still no NLI/entailment work in tree or queue. I record only that the pattern continues;
the call is Dave's.

---

## Probe classes run this pass

1. **Grammar-of-the-warrant variation** — hold the claim's content fixed and vary its word order, connective
   and list position [NEW; this is the class that produced the finding].
2. **One-axis constructive falsification** — M1/M2a/M2b/M2c, each a single change from the shipped mutant,
   run to a measured verdict rather than reasoned to.
3. **Red-for-the-wrong-reason check** — never accept a RED without reading the quote it reddened on [caught
   M2a; would have produced a false clear].
4. **Empty-cell-of-the-control-table** — enumerate the axes an author varied deliberately, then probe the one
   they did not (pass 156's law, applied to the apparatus that recorded it).
5. **Negator-scope probe** — ask what each suppressing word actually negates [NEW; found `:95`].
6. **Mutant-blindness-by-construction** — ask what surface form every recorded mutant shares.
7. **Certification-survives-the-hole** — confirm the recorded mutants still RED with the evasion standing, so
   "certified" and "blind" are shown to coexist rather than argued to.
8. **Anti-vacuity headroom measurement** — census delta vs floor distance, not floor satisfaction.
9. **Tripwire execution.**

**Not run:** tree-wide `just mutants` / `just gates` (carried); any LIVE-hardware probe.

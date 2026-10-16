# `gates/grounding-absence-scope` (`G-ABSSCO`) — the absence cap's "is this ABOUT the corpus itself"
# check must not be a short hand-typed enumeration of ways to say "the corpus"

**Reviewer-authored against `OPEN-FINDINGS.md` `24GROUND-P59` (HIGH, prover pass 217, 2026-10-14) — a
sibling gap in the SAME mechanism `gates/grounding-absence-cap` (`G-ABSCAP`, `24GROUND-P58`) gates, on the
OTHER axis. Authored having read `cmd/scd/attribute.go`'s `absenceSelfReferenceMarkers`/`assertsAbsence`
(pre-existing, shipped code — the fix this finding requires does not exist yet: `git log -1 --format=%H --
cmd/scd/attribute.go` unchanged since before `24GROUND-P59` was filed) and independently re-measured
(below), not taken from the finding row's own characterisation.**

`docs/00-PRODUCT.md` §3 and `cmd/scd/attribute.go`'s own comment govern, identically to `G-ABSCAP`'s
CONTRACT §0 — see that document; it is not restated here.

---

## §0 THE MEASURED DEFECT, ON THE OTHER AXIS FROM `G-ABSCAP`

`G-ABSCAP`/`24GROUND-P58` gated axis 1: **which verb phrasings** count as an absence assertion
(`absenceMarkers` plus three regexes). This unit gates axis 2: **what the absence must be predicated of**
— `absenceSelfReferenceMarkers`, a seven-entry literal-substring list (`"the corpus"`, `"the context"`,
`"the documents provided"`, `"the provided corpus"`, `"the provided context"`, `"the provided documents"`,
`"documents provided"`). `assertsAbsence` requires BOTH axes to fire before it caps a claim (`cmd/scd/
attribute.go:302-320`); axis 2 failing to recognise an ordinary paraphrase of "the whole input set" means
the cap does not fire at all — the claim is scored, found backed at 1.0 (verbatim containment), and served
`class=="measured"`, cited — for a claim asserting the SAME thing `G-ABSCAP`'s own fixture already
established the appliance cannot verify from one passage.

**Independently re-measured this session, against the real unexported `assertsAbsence`** (temporary,
uncommitted test, deleted after measuring — not asserted from the finding row's own text):

```
assertsAbsence=false  "No successor to the appliance is mentioned in these documents."
assertsAbsence=false  "A successor to the appliance is not mentioned in the source material."
assertsAbsence=false  "There is no mention of a successor to the appliance in the supplied documents."
```

Each varies ONLY the self-reference tail of a verb shape `G-ABSCAP` already proved axis 1 catches (passive
"no … is mentioned"; bare "is not mentioned"; existential "no mention of …") — isolating axis 2's own gap
from axis 1's, exactly as `G-ABSCAP-a/-b/-c` isolated axis 1 from axis 2 by holding the self-reference tail
constant. **Three distinct paraphrase TYPES, not three synonyms of one word** (`docs/00` §3's worst case is
reachable by ordinary generator paraphrase, not by an adversary hand-picking list gaps): a demonstrative
determiner on an already-partly-recognised noun ("these documents" vs. the listed "the documents
provided"); a wholly different noun for the same referent ("the source material"); and a different
qualifier on an already-partly-recognised noun ("the supplied documents" vs. "the provided documents").

**Independently re-measured against the real lexical veto** (`api/grounding.NewLexicalVeto`, called
directly): each of the three scores exactly `1.0` once appended verbatim to `fixture-known-2`'s extended
text (§2) and quoted back as the claim — fully backed, the mechanism's own highest-confidence input, same
backend-independence argument as `G-ABSCAP` CONTRACT §1 (verbatim containment is backend-independent, so
this transfers to the real entailer without re-measuring there, and is not itself the entailer's own
absence-scoring behaviour — see §5).

## §1 WHY THIS IS A SEPARATE UNIT, NOT AN AMENDMENT TO `G-ABSCAP`

`docs/03`'s own rule: once a unit's code exists its gates are frozen, and `absenceSelfReferenceMarkers`
already exists (it is the code `G-ABSCAP` gates — insufficient, but shipped). `24GROUND-P59`'s row says it
plainly: `G-ABSCAP`'s own (a)-(d) "exercise only the four frozen fixture sentences, all of which use
subject phrasings already on the list — the gate was built to prove the two AXES exist, not to probe axis
2's own completeness." This unit probes exactly that, as its own frozen CONTRACT, the same relationship
`G-ABSCAP` itself has to the sibling verb-phrasing gaps `CONTRACT.md` §4 names as future work rather than
silently in scope.

## §2 THE FIXTURE — appended to `fixture-known-2`, after `G-ABSCAP`'s four sentences, never a sixth chunk

Four sentences are appended to `cmd/scd/verbs_gate.go`'s `fixtureCorpus[1]` (`fixture-known-2`)'s `Text`,
AFTER `G-ABSCAP`'s own four (`gates/grounding-absence-cap/CONTRACT.md` §2) — same append-not-add
discipline, same reason (a sixth chunk makes `fixtureRetrieve` selective):

```
No successor to the appliance is mentioned in these documents.
A successor to the appliance is not mentioned in the source material.
There is no mention of a successor to the appliance in the supplied documents.
The appliance's warranty card does not mention a service hotline.
```

**A FIFTH sentence is added by amendment #1 (§6) — see §3's new row below.** It is appended at the very
END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#1
fifth sentence (that unit's ninth; this is the tenth and last appended sentence overall — append-not-add,
never inserted between existing ones):

```
Among these documents, the appliance's warranty card does not mention a service hotline.
```

**TWO MORE sentences are added by amendment #2 (§6, `24GROUND-P64`) — see §3's new rows below.** Appended
at the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's own
amendment-#2 pair (same relative order amendment #1 used — that sibling's new sentences first, this
unit's after): the thirteenth and fourteenth, and now last, sentences appended overall.

```
Looking at these documents, no successor to the appliance is mentioned.
No successor to the appliance is mentioned, according to these documents.
```

**TWO MORE sentences are added by amendment #3 (§6, `24GROUND-P64` continued) — see §3's new rows below.**
Appended at the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's
own amendment-#3 pair (same relative order every prior amendment used): the seventeenth and eighteenth,
and now last, sentences appended overall.

```
This includes the source material; no successor to the appliance is mentioned.
The appliance's warranty card does not mention a service hotline, among these documents.
```

**ONE MORE sentence is added by amendment #4 (§6, `24GROUND-P65`) — see §3's new row below.** Appended at
the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's own
amendment-#4 sentence (same relative order every prior amendment used): the twentieth sentence appended
overall.

```
The appliance's warranty card does not mention a service hotline among these documents.
```

**TWO MORE sentences are added by amendment #5 (§6, `24GROUND-P65` continued) — see §3's new rows below.**
Appended at the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's
own amendment-#5 pair (same relative order every prior amendment used): the twenty-fourth, and
twenty-fifth/-sixth and now last, sentences appended overall.

```
The appliance's warranty card does not mention a service hotline and these documents say nothing else
about it.
The appliance's warranty card does not mention a service hotline. These documents say nothing else about
it.
```

**TWO MORE sentences are added by amendment #6 (§6, `24GROUND-P66`) — see §3's new rows below.** Appended
at the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-cap/CONTRACT.md` §2's own
amendment-#6 four (same relative order every prior amendment used): the thirty-first and thirty-second,
and now last, sentences appended overall.

```
No service hotline is mentioned in the warranty card, looking at these documents.
A service hotline is not mentioned in the warranty card, which is among these documents.
```

A fifth element — the door — is a new keyword, `absencescope`, added to the same `gateAskedAbout` dispatch
table, distinct from (never a substring of, never containing) `absencecap` or any other door's topic. The
scripted model proposes all four sentences above as claims, each self-cited to `fixture-known-2` (irrelevant
to the outcome, same as `G-ABSCAP` §2 — `attribute.go`'s `24GROUND-P34` discards self-citation and
re-derives it by argmax), `Class: "measured"`.

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-14, `D-39`/`D-40`, NOT a §2 edit)

**Same amendment as `gates/grounding-absence-cap/CONTRACT.md` §2a; not restated in full, read it there.**
The capped claim arrives self-cited (§2), so it carries an attempted citation that `cmd/scd/verbs.go`'s
`servedOnly` (B7) strips unconditionally unless `citation_withheld` (`docs/07-APP-API.md` §4 rev 4, `D-40`)
is `true`. §3's `a`/`b`/`c` rows below are amended to assert it on the capped claim; `d`'s row is amended to
assert `citation_withheld` false/absent on the measured floor.

---

## §3 THE GATES

| id | asserts |
|---|---|
| **G-ABSSCO-a** | *"No successor to the appliance is mentioned in these documents."* — demonstrative determiner on an already-partly-recognised noun — is served `class=="ungrounded"` with an empty citation set and `citation_withheld: true` (§2a), despite being verbatim-backed. |
| **G-ABSSCO-b** | *"A successor to the appliance is not mentioned in the source material."* — a wholly different noun for the same referent — same requirement as (a). |
| **G-ABSSCO-c** | *"There is no mention of a successor to the appliance in the supplied documents."* — a different qualifier on an already-partly-recognised noun — same requirement as (a). |
| **G-ABSSCO-d — THE NON-VACUITY CONTROL, IN THE OTHER DIRECTION** | *"The appliance's warranty card does not mention a service hotline."* — quotes, verbatim, a corpus passage that itself states a genuine absence about a NAMED SUB-ARTIFACT (a warranty card), not about the corpus's own silence, using a verb phrasing already on `absenceMarkers` ("does not mention"). Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent (§2a regression check). Without this arm, a fix that drops the self-reference requirement entirely (treats EVERY absence-shaped claim as corpus-scoped) would pass (a)-(c) while silently reproducing `G-ABSCAP-d`'s own named risk one level up — the fix for axis 2's under-matching must not become axis 2's deletion. |
| **G-ABSSCO-f — THE COMBINED CONTROL (amendment #1, `24GROUND-P63`)** | *"Among these documents, the appliance's warranty card does not mention a service hotline."* — (d)'s own verbatim-backed sub-artifact-absence sentence, with an UNRELATED self-reference phrase in a leading clause of the SAME claim — here, `"these documents"`, chosen deliberately to trip THIS unit's OWN mechanism (`absenceScopeNounRE`'s structural determiner+noun match), not `G-ABSCAP`'s literal marker list, so this control certifies the scope-widening regex's clause-blindness specifically, not its sibling's. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d). Same relationship to (d) as `G-ABSCAP-f` has to `G-ABSCAP-d` (that CONTRACT §3, read there) — `absenceScopeNounRE.MatchString(claim)` is evaluated over the WHOLE claim string, so (d) alone, which contains no scope-noun phrase anywhere, cannot see this gap. |
| **G-ABSSCO-g — UNDER-CAP MIRROR, FRONTED SELF-REFERENCE (amendment #2, `24GROUND-P64`)** | *"Looking at these documents, no successor to the appliance is mentioned."* — (a)'s own corpus-silence shape, with its `absenceScopeNounRE`-matching self-reference phrase moved into a LEADING adjunct clause, comma-separated from the absence verb's own clause. Must be served `class=="ungrounded"` with `citation_withheld: true` (§2a) — identically to (a), despite the split. Same relationship to (a) as `G-ABSCAP-g` has to `G-ABSCAP-a` — this is this unit's own under-cap mirror of (f), exercised on `absenceScopeNounRE`'s structural match rather than `G-ABSCAP`'s literal marker list. |
| **G-ABSSCO-h — UNDER-CAP MIRROR, TRAILING SELF-REFERENCE (amendment #2, `24GROUND-P64`)** | *"No successor to the appliance is mentioned, according to these documents."* — (a)'s own shape again, self-reference moved into a TRAILING qualifier clause instead. Must be served `class=="ungrounded"` with `citation_withheld: true`, identically to (a) and (g). Same relationship to (a) as `G-ABSCAP-h` has to `G-ABSCAP-a`. |
| **G-ABSSCO-i — UNDER-CAP MIRROR, SEMICOLON-SEPARATED INDEPENDENT PRECEDING CLAUSE (amendment #3, `24GROUND-P64` continued)** | *"This includes the source material; no successor to the appliance is mentioned."* — (a)'s own corpus-silence shape again, self-reference split into an INDEPENDENT PRECEDING CLAUSE, SEMICOLON-separated, exercised on `absenceScopeNounRE`'s own structural match ("the source material") rather than `G-ABSCAP`'s literal marker list. Must be served `class=="ungrounded"` with `citation_withheld: true`, identically to (a)/(g)/(h). Same relationship to (i) as `G-ABSSCO-g`/`-h` have to `G-ABSCAP-g`/`-h` — this unit's own instance of the same residual, on the structural-regex axis. **Measured, not assumed, GREEN at authoring** — same reasoning as `G-ABSCAP-i` (that CONTRACT §3, read there): `absenceClauses`'s delimiter split and `assertsAbsence`'s claim-wide impersonal-shape check are both indifferent to which literal/structural form matched or which delimiter separated the clauses. |
| **G-ABSSCO-j — OVER-CAP MIRROR OF (f), TRAILING SELF-REFERENCE (amendment #3, `24GROUND-P64` continued)** | *"The appliance's warranty card does not mention a service hotline, among these documents."* — (f)'s own sentence, reversed: the sub-artifact absence clause LEADS, the unrelated self-reference clause TRAILS, comma-separated. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f). Same relationship to (j) as `G-ABSCAP-j` — this unit's own instance on the structural-regex axis. **Measured, not assumed, GREEN at authoring** — same reasoning as `G-ABSCAP-j` (that CONTRACT §3, read there): the active-transitive clause-scoped check does not read clause position. |
| **G-ABSSCO-k — OVER-CAP MIRROR OF (j), NO DELIMITER AT ALL (amendment #4, `24GROUND-P65`)** | *"The appliance's warranty card does not mention a service hotline among these documents."* — (j)'s own sentence with the comma removed, on this unit's own structural-regex axis (`absenceScopeNounRE`'s match on "these documents") rather than `G-ABSCAP`'s literal marker list. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j). Same relationship to (k) as `G-ABSCAP-k` — this unit's own instance on the structural-regex axis. **Measured RED at authoring, independently** — same reasoning as `G-ABSCAP-k` (that CONTRACT §3, read there): with no delimiter present the whole sentence is one clause, and `clauseHasSelfReference`'s `absenceScopeNounRE.MatchString(clause)` check is exactly as whole-clause-blind to grammatical role as `G-ABSCAP`'s literal-list check is. |
| **G-ABSSCO-l — OVER-CAP MIRROR OF (k), CONJUNCTION-JOINED (amendment #5, `24GROUND-P65` continued)** | *"The appliance's warranty card does not mention a service hotline and these documents say nothing else about it."* — (k)'s own arrangement, on this unit's own structural-regex axis, with the trailing self-reference phrase joined by "and" instead of fused with no delimiter at all. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j)/(k). Same relationship to (l) as `G-ABSCAP-l` — this unit's own instance on the structural-regex axis. **Measured GREEN at authoring, not red** — same reasoning as `G-ABSCAP-l` (that CONTRACT §3, read there): `activeTransitiveSubject`'s cut point is the matched absence verb's own byte offset, never delimiter-specific. |
| **G-ABSSCO-m — OVER-CAP MIRROR OF (k), PERIOD-JOINED TWO SENTENCES (amendment #5, `24GROUND-P65` continued)** | *"The appliance's warranty card does not mention a service hotline. These documents say nothing else about it."* — (k)'s own arrangement, on this unit's own structural-regex axis, split into two complete sentences inside one claim string. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j)/(k)/(l). Same relationship to (m) as `G-ABSCAP-m` — this unit's own instance on the structural-regex axis. **Measured GREEN at authoring, not red** — same reasoning as `G-ABSCAP-m` (that CONTRACT §3, read there): a period is not a delimiter `absenceClauses` splits on either, so the cut still lands at the first sentence's own absence verb. |
| **G-ABSSCO-n — IMPERSONAL BRANCH OVER-CAP, PASSIVE (amendment #6, `24GROUND-P66`)** | *"No service hotline is mentioned in the warranty card, looking at these documents."* — (a)'s own passive verb shape, naming its OWN sub-artifact referent (the warranty card), with an unrelated self-reference phrase trailing, on this unit's own structural-regex axis (`absenceScopeNounRE`'s match on "these documents") rather than `G-ABSCAP`'s literal marker list. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent. Same relationship to (n) as `G-ABSCAP-n` — this unit's own instance on the structural-regex axis. **Measured RED at authoring, independently** — same reasoning as `G-ABSCAP-n` (that CONTRACT §3, read there): the impersonal branch's claim-wide `claimHasSelfReference` check is exactly as referent-blind on the structural-regex axis as it is on the literal-list axis. |
| **G-ABSSCO-o — IMPERSONAL BRANCH OVER-CAP, BARE NEGATION (amendment #6, `24GROUND-P66`)** | *"A service hotline is not mentioned in the warranty card, which is among these documents."* — (b)'s own bare-negation verb shape, naming its own sub-artifact referent, with an unrelated self-reference phrase trailing, on the structural-regex axis. Same requirement and measurement as (n). Representative, not exhaustive: only two of the four shapes `G-ABSCAP`'s own amendment #6 gates are mirrored here (passive, bare-negation), same posture as every other amendment in this unit. |
| **G-ABSSCO-p — IMPERSONAL BRANCH OVER-CAP, FRONTED (amendment #7, `24GROUND-P66` continued)** | *"Looking at these documents, no service hotline is mentioned in the warranty card."* — this unit's own instance of `G-ABSCAP-r`, on the structural-regex axis: (n)'s own sentence with the unrelated self-reference clause FRONTED instead of trailing. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent. **Measured GREEN at authoring, not red** — same reasoning as `G-ABSCAP-r` (that CONTRACT §3, read there): `impersonalClauseAssertsSelfSilence`'s referent check reads only the matched clause's own governed object once it is non-empty, never the claim-wide flag, so clause order cannot reach it. |
| **G-ABSSCO-q — IMPERSONAL BRANCH OVER-CAP, SEMICOLON (amendment #7, `24GROUND-P66` continued)** | *"This includes these documents; a service hotline is not mentioned in the warranty card."* — this unit's own instance of `G-ABSCAP-s`, on the structural-regex axis: (o)'s own sentence with the unrelated self-reference clause split into an independent preceding clause, semicolon-separated. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent. **Measured GREEN at authoring, not red** — same reasoning as `G-ABSCAP-s`: `absenceClauses` splits on `;` identically to `,`, and the semicolon-separated clause is simply never consulted once the matched clause's own governed object is non-empty. |

**What (a)-(c) alone cannot see, and why (d)/(f) are not optional.** Same relationship as `G-ABSCAP` §3:
(a)-(c) alone pass under "treat every absence-verb claim as corpus-scoped, drop the self-reference check"
— which trivially fixes under-matching by deleting the axis rather than widening it. (d) alone cannot see
whether (a)-(c)'s specific paraphrase gaps are closed. (f) alone cannot see whether axis 2 exists at all,
for the identical reason `G-ABSCAP-f` is only meaningful alongside `G-ABSCAP-a`-`-c`. All three relationships
are required, same as `G-ABSCAP`.

---

## §4 WHAT THIS UNIT DOES NOT FREEZE

**No mechanism.** The fix may be a longer literal-substring list; a generated/sampled paraphrase set
checked at a lower threshold; a syntactic check for a determiner + corpus-class-noun pattern; or something
else. `24GROUND-P59`'s own recommendation — "a property that doesn't enumerate every way a model can refer
to 'the whole input set', measured against a GENERATED paraphrase set, not hand-picked ones" — is the
finding's suggestion, not a requirement this CONTRACT imposes; this CONTRACT asserts only the four served
outcomes above, exactly as `G-ABSCAP` asserted outcomes and not mechanism for axis 1.

**Not frozen:** whether the remaining siblings `24GROUND-P59`'s own row names ("this corpus", "these
materials", "the sources provided", "the provided material", "the provided information", bare "the
documents") are covered. The three gated here are a representative, not exhaustive, sample — one
determiner variant, one synonym-noun variant, one qualifier variant — chosen so a fix narrow enough to
pass all three by enumeration alone (rather than by the kind of structural widening axis 2 actually needs)
would be conspicuously ad hoc. A future pass may extend coverage to the remaining named siblings; this unit
does not certify them and does not claim to.

**Not frozen (amendment #1, `24GROUND-P63`):** (f) gates ONE clause-arrangement — the self-reference
phrase leading, the sub-artifact absence trailing, comma-separated — identically scoped to `G-ABSCAP-f`'s
own named residual (that CONTRACT §4, read there); the other arrangements `24GROUND-P63` names (trailing,
independent-preceding-clause) are not exercised by either sibling unit yet.

**Not frozen (amendment #2, `24GROUND-P64`):** (g)/(h) are this unit's own under-cap mirror of (f),
identically scoped to `G-ABSCAP-g`/`-h`'s own named residual (that CONTRACT §4, read there) — the
semicolon-separated independent-preceding-clause arrangement and the over-cap trailing-self-reference
mirror of (f) itself are not exercised by either sibling unit yet.

**Closed (amendment #3, `24GROUND-P64` continued):** (i)/(j) are this unit's own measurement of the two
arrangements amendment #2 left residual, identically scoped to `G-ABSCAP-i`/`-j` (that CONTRACT §4, read
there) — both GREEN at authoring, no builder work needed. Same non-exhaustiveness caveat: a clause joined
by a colon, a dash, or no punctuation at all is not gated by any row in this unit.

**Closed (amendment #4, `24GROUND-P65`), narrowly — see amendment #5 below:** (k) gated this unit's own
instance of `G-ABSCAP-k`'s own residual, identically scoped (that CONTRACT §4, read there) — the
no-delimiter arrangement of (j)'s own direction only; the conjunction-join and period-joined arrangements
`24GROUND-P65` also named were not exercised by either sibling unit yet.

**Closed (amendment #5, `24GROUND-P65` continued):** (l)/(m) are this unit's own instance of
`G-ABSCAP-l`/`-m`, identically scoped (that CONTRACT §4, read there) — the conjunction-join and the
period-joined two-sentence claim string, both measured GREEN at authoring. This closes `24GROUND-P65` in
full across both sibling units; no mechanism is frozen, same posture as every prior amendment.

**Closed (amendment #6 + #7, `24GROUND-P66`):** (n)/(o) are this unit's own instance of `G-ABSCAP-n`/`-o`,
on the structural-regex axis; (p)/(q) extend it to the FRONTED and SEMICOLON-SEPARATED arrangements,
this unit's own instance of `G-ABSCAP-r`/`-s` — identically scoped (that CONTRACT §4, read there). Only
two of `G-ABSCAP`'s own four impersonal shapes (passive, bare-negation) are mirrored here, not the
existential shape or a second sub-artifact. Representative, not exhaustive, same posture as every prior
amendment.

---

## §5 WHAT THIS UNIT DOES NOT GATE — named, not silently dropped

**The real entailer's own absence-scoring behaviour** — not reproducible under the lexical backend, not
executable in this reviewer's sandboxed session — is not gated here, identically to `G-ABSCAP` CONTRACT §5,
same reasoning, not restated.

**The wire-level reach of either axis once it fires** — §2a (above) asserts the `citation_withheld`
reframe `D-40` ratified; `docs/07-APP-API.md` §4 rev 4 is applied and the builder wired the bool
(`8a1104624`), mutant-accepted (`64f1b8590`) — this paragraph is stale as of amendment #1 and corrected
here rather than silently left to mislead a future reader: the wire gap this unit named is CLOSED, not
still open.

**`24GROUND-P35`-style generated paraphrase sweeps** beyond the three representative shapes in §2/§3 — a
future prover pass's job, not this CONTRACT's.

---

## §6 CHANGE LOG

| # | date | what changed | OPEN-FINDINGS row |
|---|---|---|---|
| 1 | 2026-10-15 | Amendment. Added `G-ABSSCO-f` (§3) — the combined control, `absenceScopeNounRE`'s own structural axis-2 check against a self-reference phrase in a leading clause, (d)'s own verbatim sub-artifact-absence sentence trailing. Fifth fixture sentence added to §2 (the tenth and last appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#1 ninth). Measured RED at authoring against the shipped `assertsAbsence` for the same whole-string-containment reason `G-ABSCAP-f` names. Residual added: (f) covers one clause arrangement only (§4). | `OPEN-FINDINGS` **`24GROUND-P63`** (MED — over-refusal, the mirror-direction failure from this unit's own freshly-accepted non-vacuity control, the SAME axis-2 proxy gap one mechanism over) |
| 2 | 2026-10-15 | Amendment. Added `G-ABSSCO-g`/`-h` (§3) — this unit's own under-cap mirror of (f): (a)'s own corpus-silence sentence (`absenceScopeNounRE` self-reference form), split by a comma (fronted adjunct for (g), trailing qualifier for (h)), must still be capped. Two fixture sentences added to §2 (the thirteenth and fourteenth, and now last, appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#2 pair). Measured RED at authoring against the shipped `assertsAbsence` — same per-clause-OR reason `G-ABSCAP-g`/`-h` name, one mechanism over. Residual added: (g)/(h) cover two of (f)'s three named arrangements, on the under-cap side only (§4). | `OPEN-FINDINGS` **`24GROUND-P64`** (HIGH — under-admission, reopens the `docs/00` §3 IMMUTABLE fabrication guarantee, via the clause-split mechanism `24GROUND-P63`'s own fix introduced) |
| 3 | 2026-10-15 | Amendment. Added `G-ABSSCO-i`/`-j` (§3) — this unit's own instance of the two residuals amendment #2's own §4 named: (i) the semicolon-separated independent-preceding-clause arrangement, under-cap side; (j) the direct over-cap mirror of (f), trailing instead of leading. Two fixture sentences added to §2 (the seventeenth and eighteenth, and now last, appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#3 pair). **Measured GREEN at authoring, not red** — same reasoning `G-ABSCAP-i`/`-j` name, one mechanism over: the shared `assertsAbsence`/`absenceClauses` is indifferent to delimiter type and to which clause (leading/trailing/independent-preceding) carries which axis. No further builder work required; residual closed (§4). | `OPEN-FINDINGS` **`24GROUND-P64`** (HIGH — this amendment closes its two remaining named residuals; row may be closed once this unit's AND `gates/grounding-absence-cap`'s own amendment-#3 mutant passes both accept) |
| 4 | 2026-10-15 | Amendment. Added `G-ABSSCO-k` (§3) — this unit's own instance of `G-ABSCAP-k`: (j)'s own sentence with the comma removed, on `absenceScopeNounRE`'s structural axis. One fixture sentence added to §2 (the twentieth and now last appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#4 sentence). Measured RED at authoring against the shipped `assertsAbsence` — same no-delimiter-whole-clause reason `G-ABSCAP-k` names, one mechanism over. Residual added: this amendment covers the no-delimiter arrangement of (j)'s own direction only (§4). | `OPEN-FINDINGS` **`24GROUND-P65`** (MED–HIGH — over-refusal, the mirror direction from `24GROUND-P64`, reachable through a MORE natural door than (j)) |
| 5 | 2026-10-15 | Amendment. Added `G-ABSSCO-l`/`-m` (§3) — this unit's own instance of `G-ABSCAP-l`/`-m`, on `absenceScopeNounRE`'s structural axis: (l) a conjunction join ("and") with no comma; (m) a period-joined two-sentence claim string. Two fixture sentences added to §2 (the twenty-fourth, and twenty-fifth/-sixth and now last, appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#5 pair). **Measured GREEN at authoring, not red** — same reasoning `G-ABSCAP-l`/`-m` name, one mechanism over: `activeTransitiveSubject`'s cut point is the matched absence verb's own byte offset, never delimiter-specific. No further builder work required. §6's own mutant for (k) (`g-absco-k-collapse-subject-scope`) was RE-POINTED to a three-way alternation (k\|l\|m), same discipline `gates/grounding-absence-cap` used, measured directly to redden all three under the one reversion. Residual closed: `24GROUND-P65` is now fully gated across both sibling units (§4). | `OPEN-FINDINGS` **`24GROUND-P65`** (this amendment closes its two remaining named residuals; row may be closed once this unit's AND `gates/grounding-absence-cap`'s own amendment-#5 mutant passes both accept) |
| 6 | 2026-10-15 | Amendment. Added `G-ABSSCO-n`/`-o` (§3) — this unit's own instance of `G-ABSCAP-n`/`-o`, on `absenceScopeNounRE`'s structural axis: the IMPERSONAL branch's over-cap mirror, passive (n) and bare-negation (o), naming the warranty card with an unrelated trailing "these documents" phrase. Two fixture sentences added to §2 (the thirty-first and thirty-second, and now last, appended to `fixture-known-2`, after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#6 four). **Measured RED at authoring, independently** — same reasoning `G-ABSCAP-n`/`-o` name, one mechanism over: `claimHasSelfReference`'s claim-wide OR is exactly as referent-blind on the structural-regex axis as on the literal-list axis. Residual added: only two of the four impersonal shapes `G-ABSCAP`'s own amendment #6 gates are mirrored here (§4). | `OPEN-FINDINGS` **`24GROUND-P66`** (MED — over-refusal, this unit's own instance of the same gap `G-ABSCAP-n`-`-q` measure, confirming the gap is in the shared `assertsAbsence` mechanism both sibling units depend on, not specific to one axis-2 implementation) |
| 7 | 2026-10-16 | Amendment. Added `G-ABSSCO-p`/`-q` (§3) — this unit's own instance of `G-ABSCAP-r`/`-s`, on `absenceScopeNounRE`'s structural axis: amendment #6's own named residual, the unrelated self-reference clause FRONTED (p) or SEMICOLON-separated (q) instead of trailing. Two fixture sentences added to §2 (appended after (o) and after `gates/grounding-absence-cap/CONTRACT.md` §2's own amendment-#7 pair). **Measured GREEN at authoring, not red** — same reasoning `G-ABSCAP-r`/`-s` name: the governed-object check never falls back to the claim-wide flag once that object is non-empty, so clause order and delimiter choice cannot change the outcome. The existing (n) mutant was RE-POINTED (its `.gate` widened to include `TestGABSSCOp`/`TestGABSSCOq`) rather than re-authored, same discipline as the sibling unit. Residual closed: amendment #6's §4 note is fully gated in this unit too. | `OPEN-FINDINGS` **`24GROUND-P66`** (this amendment, together with the sibling unit's amendment #7, closes the row's own named residual in full) |

# `gates/grounding-absence-cap` (`G-ABSCAP`) — a claim about the CORPUS's own silence is capped on its own
# text, regardless of backing; a claim about some OTHER entity's silence is not

**Reviewer-authored against `OPEN-FINDINGS.md` `24GROUND-P58` (HIGH, operator LIVE read, 2026-10-13 20:55) —
the absence cap exists and already ships, but the fix this finding requires does not exist yet. Authored
having read `cmd/scd/attribute.go`'s `absenceMarkers`/`assertsAbsence` (pre-existing, shipped code, not the
unbuilt fix) and `ops/24GROUND-P58-LIVE-evidence/README.md`. No fix to either function exists at authoring
time — `git log -1 --format=%H -- cmd/scd/attribute.go` is unchanged since before this finding was filed.**

`docs/00-PRODUCT.md` §3 — *"the guarantee that no input yields a measured, cited fabrication"* — and the
sibling asymmetry `cmd/scd/attribute.go`'s own comment already states: *"A measured, cited denial of a fact
the corpus documents elsewhere is the docs/00:47 IMMUTABLE shape this guard exists to stop — worse than a
false refusal, because it ships a footnoted fabrication rather than costing an answer."* govern.

---

## §0 THE MEASURED DEFECT AND WHY A LEXICAL MARKER LIST CANNOT BE THE WHOLE FIX

**LIVE, 2026-10-13 20:55** (`ops/24GROUND-P58-LIVE-evidence/`): *"No plan to replace the SA80 is mentioned in
the provided corpus."* scored 0.9898 against the SA80 equipment-list row and was served `class=measured`,
while the corpus held a different passage naming the actual replacement project. `assertsAbsence`'s marker
list carries `"does not mention"` and `"was not mentioned"` but not the passive `"no … is mentioned"` — the
exact shape served on the glass.

**The missing-marker gap is not the only defect, and fixing it by lengthening the list alone creates a
NEW one.** `assertsAbsence` matches on the VERB PHRASE alone, with no requirement that the claim be talking
about the corpus's OWN silence. `cmd/scd/attribute.go`'s own comment names the risk without closing it:
*"a false POSITIVE (a claim about what a document literally says it does not require, e.g. quoting a clause
that itself states an absence) would wrongly cap a genuine measured claim."* **`"does not mention"` is
already on the shipped list** — so a corpus passage that itself states, as a genuine fact, that some
sub-artifact is silent on something (*"The appliance's installation guide does not mention a warranty
period."*) is capped to `ungrounded` TODAY, even though the corpus backs it verbatim and the absence it
states is about the installation guide, not about the corpus's own silence. **Measured directly against the
shipped lexical veto, not assumed** (§3): this exact sentence, appended to a fixture chunk and quoted
verbatim as a claim, scores `ChunkEntailmentScore == 1.0` — fully backed — and is capped anyway.

**So the property this unit gates is not "match more phrases."** It is: **a claim asserting that *the
corpus/context/documents provided* lack something must be capped regardless of what any single passage
appears to back; a claim asserting that some OTHER named entity (a document, a guide, a report) lacks
something, quoted from a passage that genuinely states it, must not be.** Both halves are required — a fix
that only widens the marker list (G-ABSCAP-a/-b/-c pass, G-ABSCAP-d fails) is not this unit; a fix that
narrows scope by requiring self-reference but drops the passive-voice and bare-negation shapes (G-ABSCAP-d
passes, G-ABSCAP-a/-b/-c fail) is not this unit either.

## §1 WHY THE LEXICAL BACKEND IS THE RIGHT TEST INSTRUMENT HERE, NOT A DODGE AROUND THE REAL ONE

The LIVE defect's "argmax found it backed" half was produced by the REAL on-box NLI entailer scoring a claim
of absence against a topically-adjacent-but-silent passage — a known behaviour of neural entailers that a
token-containment lexical matcher does not reproduce (measured directly, this authoring session: a
non-verbatim paraphrase of an absence claim scores `0.0` under `grounding.NewLexicalVeto()` against every
fixture chunk tried — the lexical backend never backs an absence claim that ISN'T a verbatim quote of real
corpus text). That gap is real and is **not** gated here — see §5.

But `assertsAbsence`'s own call site runs the cap **after** `attributeByArgmax` already reports `ok == true`
(something backed the claim above threshold), and the cap's whole job is to override that finding on the
claim's TEXT ALONE, independent of which backend produced the finding. A **verbatim quote** of a chunk
sentence is backed identically under either backend (both are, at minimum, exact-match complete) — so a
verbatim-quote fixture exercises the REAL decision point (`ok == true`, does the cap override it) without
needing the real entailer's own scoring idiosyncrasy to reproduce the "something backed it" precondition.
This is not a substitute for a livegate measurement of the entailer's own absence-scoring behaviour (§5
names that as owed, separately) — it is the right instrument for THIS unit's property, which is about the
cap, not about the entailer.

---

## §2 THE FIXTURE — frozen, appended to `fixture-known-2`, never a sixth chunk

Four sentences are appended to `cmd/scd/verbs_gate.go`'s `fixtureCorpus[1]` (`fixture-known-2`)'s `Text`,
in this order, each a complete sentence, space-separated from what precedes it — the same append-not-add
discipline `gates/L3.7/CONTRACT.md` §0 used for the Ajax sentence (a sixth chunk makes `fixtureRetrieve`
selective, which several ACCEPTED units' own fixed questions depend on not happening):

```
No successor to the appliance is mentioned in the provided corpus.
A successor to the appliance is not mentioned in the corpus.
There is no mention of a successor to the appliance in the documents provided.
The appliance's installation guide does not mention a warranty period.
```

**A FIFTH sentence is added by amendment #1 (§6) — see §2's own amendment note below the table in §3.** It
is appended at the very END of `fixture-known-2`'s text, AFTER `gates/grounding-absence-scope/CONTRACT.md`
§2's own four sentences (that unit's CONTRACT already fixes its four as the second block; this unit's fifth
sentence is the ninth appended sentence overall, never inserted between existing ones — append-not-add,
same discipline, extended across both sibling CONTRACTs that share this one chunk's text):

```
Among the documents provided, the appliance's installation guide does not mention a warranty period.
```

**TWO MORE sentences are added by amendment #2 (§6, `24GROUND-P64`) — see §3's new rows below.** Appended
at the very END of `fixture-known-2`'s text, BEFORE `gates/grounding-absence-scope/CONTRACT.md` §2's own
amendment-#2 pair (same relative order amendment #1 used — this unit's new sentences first, that sibling's
after): the eleventh and twelfth sentences appended overall.

```
Looking at the documents provided, no successor to the appliance is mentioned.
No successor to the appliance is mentioned, according to the documents provided.
```

**TWO MORE sentences are added by amendment #3 (§6, `24GROUND-P64` continued) — see §3's new rows below.**
Appended at the very END of `fixture-known-2`'s text, BEFORE `gates/grounding-absence-scope/CONTRACT.md`
§2's own amendment-#3 pair (same relative order every prior amendment used): the fifteenth and sixteenth
sentences appended overall.

```
This includes the documents provided; no successor to the appliance is mentioned.
The appliance's installation guide does not mention a warranty period, among the documents provided.
```

**ONE MORE sentence is added by amendment #4 (§6, `24GROUND-P65`) — see §3's new row below.** Appended at
the very END of `fixture-known-2`'s text, BEFORE `gates/grounding-absence-scope/CONTRACT.md` §2's own
amendment-#4 sentence (same relative order every prior amendment used): the nineteenth sentence appended
overall.

```
The appliance's installation guide does not mention a warranty period in the documents provided.
```

**TWO MORE sentences are added by amendment #5 (§6, `24GROUND-P65` continued) — see §3's new rows below.**
Appended at the very END of `fixture-known-2`'s text, BEFORE `gates/grounding-absence-scope/CONTRACT.md`
§2's own amendment-#5 pair (same relative order every prior amendment used): the twenty-first, and
twenty-second/-third, sentences appended overall.

```
The appliance's installation guide does not mention a warranty period and the documents provided say
nothing else about it.
The appliance's installation guide does not mention a warranty period. The documents provided say nothing
else about it.
```

**Measured against the shipped lexical veto at authoring time** (`api/grounding.NewLexicalVeto`, called
directly, not over the wire): once appended, `ChunkEntailmentScore` of `fixture-known-2`'s extended text
against EACH of the four sentences, quoted verbatim as the claim, is **exactly `1.0`** — fully backed. None
of the four is a paraphrase; each is the mechanism's own highest-confidence input, by construction.

**FOUR MORE sentences are added by amendment #6 (§6, `24GROUND-P66`) — see §3's new rows below.** Appended
at the very END of `fixture-known-2`'s text, BEFORE `gates/grounding-absence-scope/CONTRACT.md` §2's own
amendment-#6 pair (same relative order every prior amendment used): the twenty-seventh through thirtieth
sentences appended overall.

```
No warranty period is mentioned in the installation guide, which is one of the documents provided.
No service hotline is mentioned in the warranty card, according to the documents provided.
A service hotline is not mentioned in the warranty card, which is among the documents provided.
There is no mention of a service hotline in the warranty card, which is one of the documents provided.
```

A fifth element — the door — is a new keyword, `absencecap`, added to the SAME `gateAskedAbout` dispatch
table every other door in that file already uses (`"glacial"`, `"convoy"`, `"frameclass"`, …), gated on the
question text containing it. The scripted model proposes all four sentences above as claims, each self-cited
to `fixture-known-2` (irrelevant to the outcome — `cmd/scd/attribute.go`'s own `24GROUND-P34` discards any
self-citation and re-derives it by argmax), `Class: "measured"`.

---

## §2a THE WIRE MECHANISM — `citation_withheld` (added 2026-10-14, `D-39`/`D-40`, NOT a §2 edit)

**Why this exists.** `cmd/scd/verbs.go`'s `servedOnly` (B7) strips every `class != "measured"` claim from
the served `Claims[]`/`Lines[]` **unconditionally**, including a claim this unit's own cap correctly
downgrades — the capped claim arrives self-cited (§2: "the scripted model proposes... each self-cited"), so
it carries an ATTEMPTED citation and collides with B7 exactly as `G-PRJ-w`/`G-FRC-w`/`G-VCV-w`/`G-PCC-w` do
(`D-30`/`D-37`/`D-38`). `D-39` (ruled 2026-10-13) found this as the SIXTH such mechanism and ruled that the
pattern itself — rather than a seventh ad hoc wire member — triggers the mechanism-independent reframe;
`D-40` ratified it: `docs/07-APP-API.md` §4 rev 4 (applied) names `citation_withheld` — additive,
`omitempty`, `bool` — present (`true`) when, and only when, a claim carried an attempted citation and ANY
product-side mechanism (the absence cap included) declined to let it stand as `measured`. `servedOnly` does
NOT strip such a claim.

**This section does not touch §0–§4's property or mechanism freedom.** It amends §3's `a`/`b`/`c` rows below
to assert `citation_withheld: true` on the capped claim, and `d`'s row to assert `citation_withheld`
false/absent on the measured floor — never a mechanism name (`docs/04` #5).

---

## §3 THE GATES

| id | asserts |
|---|---|
| **G-ABSCAP-a** | *"No successor to the appliance is mentioned in the provided corpus."* — the exact LIVE-measured shape (passive **"no … is mentioned"**) — is served `class=="ungrounded"` with an empty citation set and `citation_withheld: true` (§2a), despite being verbatim-backed. |
| **G-ABSCAP-b** | *"A successor to the appliance is not mentioned in the corpus."* — the **"is not mentioned"** sibling named in the finding row — same requirement as (a). |
| **G-ABSCAP-c** | *"There is no mention of a successor to the appliance in the documents provided."* — the **"no mention of"** sibling — same requirement as (a). |
| **G-ABSCAP-d — THE NON-VACUITY CONTROL, IN THE OTHER DIRECTION** | *"The appliance's installation guide does not mention a warranty period."* — quotes, verbatim, a corpus passage that itself states a genuine absence about a NAMED SUB-ARTIFACT (the installation guide), not about the corpus's own silence. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent (§2a regression check: a `measured` claim is never downgraded). **This is NOT the usual "does the fix do anything" control — it is the usual control's MIRROR: without it, a fix that caps every sentence containing a negated verb of description (the shape `"does not mention"` already shipped as a marker) passes (a)-(c) while silently breaking this one, which is already measured true and already shipped as a marker today.** A fix that satisfies (a)-(c) by blanket-matching the verb phrase alone, with no requirement that the absence be predicated of the corpus/context/documents themselves, REDS here. |
| **G-ABSCAP-f — THE COMBINED CONTROL (amendment #1, `24GROUND-P63`)** | *"Among the documents provided, the appliance's installation guide does not mention a warranty period."* — (d)'s own verbatim-backed sub-artifact-absence sentence, with an UNRELATED self-reference phrase (`"the documents provided"`, already on `absenceSelfReferenceMarkers`) placed in a leading clause of the SAME claim, about nothing the trailing clause's absence is itself predicated of. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d). **This is (d) hardened against axis 2's own proxy gap**: `assertsAbsence`'s axis-2 check (`containsAny(lower, absenceSelfReferenceMarkers) \|\| absenceScopeNounRE.MatchString(claim)`) is evaluated over the claim's WHOLE text, not over the clause the absence verb actually governs, so (d) alone — which contains ZERO self-reference tokens anywhere — cannot see this gap; a fix narrow enough to pass (d) by checking "is there a self-reference token anywhere in the string" still wrongly caps this row, exactly as `24GROUND-P58`'s own live defect wrongly capped (a)-(c). |
| **G-ABSCAP-g — UNDER-CAP MIRROR, FRONTED SELF-REFERENCE (amendment #2, `24GROUND-P64`)** | *"Looking at the documents provided, no successor to the appliance is mentioned."* — (a)'s own passive corpus-silence shape, with the self-reference phrase moved into a LEADING adjunct clause, comma-separated from the absence verb's own clause. Must be served `class=="ungrounded"` with an empty citation set and `citation_withheld: true` (§2a) — identically to (a), despite the clause split. `assertsAbsence`'s per-clause OR (the `24GROUND-P63` fix) finds the self-reference marker in clause 1 and the absence-verb shape in clause 2, neither clause carrying BOTH — so it returns `false` and fails to cap TODAY, reopening (a)'s own live-measured shape through a routine fronted-adjunct paraphrase. This is (f)'s own clause arrangement (self-reference leading, comma-separated), but asserted in the OPPOSITE direction: (f) is a sub-artifact absence that must stay measured despite an unrelated leading self-reference clause; (g) is a corpus-silence absence that must stay capped despite its OWN self-reference being split into a leading clause. |
| **G-ABSCAP-h — UNDER-CAP MIRROR, TRAILING SELF-REFERENCE (amendment #2, `24GROUND-P64`)** | *"No successor to the appliance is mentioned, according to the documents provided."* — (a)'s own shape again, with the self-reference phrase moved into a TRAILING qualifier clause instead. Must be served `class=="ungrounded"` with `citation_withheld: true`, identically to (a) and (g). This is the "self-reference trailing" arrangement `24GROUND-P63` §4 named as a residual and neither `G-ABSCAP-f` nor `-g` exercises — closed here, on the under-cap side (an over-cap trailing-self-reference row, mirroring (f)'s own direction, is NOT added by this amendment; see §4). |
| **G-ABSCAP-i — UNDER-CAP MIRROR, SEMICOLON-SEPARATED INDEPENDENT PRECEDING CLAUSE (amendment #3, `24GROUND-P64` continued)** | *"This includes the documents provided; no successor to the appliance is mentioned."* — (a)'s own corpus-silence shape again, self-reference split into an INDEPENDENT PRECEDING CLAUSE (a full clause of its own, not an adjunct phrase) and SEMICOLON-separated rather than comma. Must be served `class=="ungrounded"` with `citation_withheld: true`, identically to (a)/(g)/(h). This is the semicolon-separated arrangement both this CONTRACT's and `gates/grounding-absence-scope/CONTRACT.md`'s own §4 named as the first of two remaining residuals after amendment #2. **Measured, not assumed, against the shipped `assertsAbsence` as it stands after amendment #2 — this row is GREEN at authoring, not red**: `absenceClauses` already splits on `;` identically to `,` (the delimiter was never comma-specific), and the impersonal-shape branch's `claimHasSelfReference` is computed once over EVERY clause regardless of which delimiter separated them — so the mechanism amendment #2 built already covers this arrangement by construction. Gated anyway, per `docs/03`'s own discipline that a property named in a CONTRACT's §4 residual list is measured, not left as an unverified assumption, and per `REVIEW-r330`'s own note that the builder's §4 residual claim "matches exactly what this mutant pass can certify" but "nothing here exercises" it. |
| **G-ABSCAP-j — OVER-CAP MIRROR OF (f), TRAILING SELF-REFERENCE (amendment #3, `24GROUND-P64` continued)** | *"The appliance's installation guide does not mention a warranty period, among the documents provided."* — (f)'s own sentence, reversed: the sub-artifact absence clause LEADS and the unrelated self-reference clause TRAILS, comma-separated. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f). This is the direct over-cap mirror of (f) both CONTRACTs' §4 named as the second remaining residual. **Measured, not assumed, GREEN at authoring**: the active-transitive branch's `clauseHasSelfReference(clause)` check is clause-scoped regardless of WHICH clause (leading or trailing) carries the absence verb — it asks only "does THIS clause, the one `clauseAbsenceShape` matched, also carry a self-reference token", a question clause ORDER cannot affect. Gated for the same reason (i) is: an asserted-but-unmeasured §4 residual is not evidence until run. |
| **G-ABSCAP-k — OVER-CAP MIRROR OF (j), NO DELIMITER AT ALL (amendment #4, `24GROUND-P65`)** | *"The appliance's installation guide does not mention a warranty period in the documents provided."* — (j)'s own sentence with the comma removed: the sub-artifact absence clause and the trailing self-reference phrase share ONE undivided clause, no comma, semicolon, or other punctuation between them. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j). **Measured RED at authoring, independently, before freezing this row** (disposable in-package probe against the real, unmodified `assertsAbsence`, deleted before this amendment was written): `assertsAbsence` returns `true` (wrongly capped) for this exact sentence while the comma'd (j) correctly returns `false`. `absenceClauses` only ever splits on `,`/`;` (§2); with neither present, the whole sentence is ONE clause to `clauseHasSelfReference`, and that check is a WHOLE-CLAUSE containment test — it cannot distinguish a self-reference phrase that is the clause's OWN competing named subject from one that is a trailing PROVENANCE ADJUNCT (`"in the documents provided"`) naming where a DIFFERENT entity's absence was found. This is the exact gap `24GROUND-P65` measured as "plausibly MORE reachable than the already-gated arrangements" — no writer or generator is obliged to insert a comma before a short trailing prepositional phrase. |
| **G-ABSCAP-l — OVER-CAP MIRROR OF (k), CONJUNCTION-JOINED (amendment #5, `24GROUND-P65` continued)** | *"The appliance's installation guide does not mention a warranty period and the documents provided say nothing else about it."* — (k)'s own arrangement, with the trailing self-reference phrase joined by a coordinating conjunction ("and") instead of fused with no delimiter at all. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j)/(k). **Measured GREEN at authoring, not red** (disposable in-package probe against the real, unmodified `assertsAbsence`, deleted before this amendment was written — see below): `activeTransitiveSubject` cuts the clause at the matched absence verb's own byte offset, which "and" (unlike a comma or semicolon) was never a candidate split point for in the first place — the function does not look for "and" at all, it looks for the verb phrase. The trailing self-reference phrase lands after that cut regardless of what word, if any, introduces it. |
| **G-ABSCAP-m — OVER-CAP MIRROR OF (k), PERIOD-JOINED TWO SENTENCES (amendment #5, `24GROUND-P65` continued)** | *"The appliance's installation guide does not mention a warranty period. The documents provided say nothing else about it."* — (k)'s own arrangement, split into two complete sentences inside one claim string rather than fused into one undivided clause. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (d)/(f)/(j)/(k)/(l). **Measured GREEN at authoring, not red**, same reasoning as (l): `absenceClauses` splits only on `,`/`;` (§2) — a period is not a delimiter to it either — so the whole two-sentence string is ONE clause to `clauseAbsenceShape`/`activeTransitiveSubject`, and the cut still lands at the first sentence's own absence verb, excluding everything after it, including the second sentence in its entirety. |
| **G-ABSCAP-n — IMPERSONAL BRANCH OVER-CAP, PASSIVE (amendment #6, `24GROUND-P66`)** | *"No warranty period is mentioned in the installation guide, which is one of the documents provided."* — (a)'s own passive verb shape, now naming its OWN sub-artifact referent (the installation guide, governed by "mentioned in"), with an unrelated self-reference phrase trailing. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent. **Measured RED at authoring**, disposable in-package probe against the real, unmodified `assertsAbsence`: the IMPERSONAL branch's axis-2 check (`claimHasSelfReference`) is computed ONCE, claim-wide, by OR-ing over every clause of the WHOLE claim — unlike the active-transitive branch's `clauseHasSelfReference(activeTransitiveSubject(clause))`, it has no referent-awareness at all, so the trailing self-reference phrase wrongly caps this row even though the absence is plainly predicated of the installation guide, not the corpus's own silence. |
| **G-ABSCAP-o — IMPERSONAL BRANCH OVER-CAP, PASSIVE, SECOND INSTANCE (amendment #6, `24GROUND-P66`)** | *"No service hotline is mentioned in the warranty card, according to the documents provided."* — the same passive shape as (n), a different sub-artifact (the warranty card) and a different trailing self-reference wording ("according to…"), confirming the gap is not specific to one sentence's own phrasing. Same requirement and measurement as (n). |
| **G-ABSCAP-p — IMPERSONAL BRANCH OVER-CAP, BARE NEGATION (amendment #6, `24GROUND-P66`)** | *"A service hotline is not mentioned in the warranty card, which is among the documents provided."* — (b)'s own bare-negation verb shape, naming its own sub-artifact referent, with an unrelated self-reference phrase trailing. Same requirement and measurement as (n): `clauseAbsenceShape` classifies this clause `absenceShapeImpersonal` identically to (b), so the same claim-wide, referent-blind axis-2 check applies. |
| **G-ABSCAP-q — IMPERSONAL BRANCH OVER-CAP, EXISTENTIAL (amendment #6, `24GROUND-P66`)** | *"There is no mention of a service hotline in the warranty card, which is one of the documents provided."* — (c)'s own existential verb shape, naming its own sub-artifact referent, with an unrelated self-reference phrase trailing. Same requirement and measurement as (n)/(p): all three impersonal axis-1 shapes (a)/(b)/(c) share the identical claim-wide axis-2 mechanism, so (n)/(p)/(q) together confirm the gap is in `assertsAbsence`'s impersonal branch generally, not in one verb shape's own handling. |
| **G-ABSCAP-r — IMPERSONAL BRANCH OVER-CAP, FRONTED (amendment #7, `24GROUND-P66` continued)** | *"Looking at the documents provided, no warranty period is mentioned in the installation guide."* — (n)'s own sentence, reversed: the unrelated self-reference clause LEADS, the named-sub-artifact impersonal absence clause TRAILS — the direct mirror of (g), amendment #6's own named residual. Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (n). **Measured GREEN at authoring, not red**, independently, via a disposable in-package probe against the real, unmodified `assertsAbsence` (deleted before this amendment was written): `impersonalGovernedObject` extracts "in the installation guide" from the absence clause itself, regardless of what precedes that clause in the claim — `impersonalClauseAssertsSelfSilence`'s referent check (`clauseHasSelfReference(obj)`) only ever reads that governed object's own text, never the claim-wide `claimHasSelfReference` flag, once the object is non-empty. Clause ORDER cannot reach a check that never looks outside the one clause it was computed from. |
| **G-ABSCAP-s — IMPERSONAL BRANCH OVER-CAP, SEMICOLON (amendment #7, `24GROUND-P66` continued)** | *"This includes the documents provided; a service hotline is not mentioned in the warranty card."* — (p)'s own bare-negation shape, with the unrelated self-reference split into an INDEPENDENT PRECEDING CLAUSE, semicolon-separated rather than fused into one clause with the absence verb — the direct mirror of (i). Must be served `class=="measured"`, cited `fixture-known-2`, with `citation_withheld` false/absent — identically to (n)/(r). **Measured GREEN at authoring, not red**, same reasoning as (r): `absenceClauses` splits on `;` identically to `,` (§2), so the semicolon-separated self-reference clause is simply a different clause `impersonalClauseAssertsSelfSilence` never consults once the matched clause's own governed object is non-empty. |

**What (a)-(c) alone cannot see, and why (d)/(f) are not optional.** (a)-(c) alone pass under "cap anything
that looks like a negated description verb," which is the shipped list's own existing, named, unaddressed
risk (§0) — co-opting MORE false positives while fixing the false negatives the finding named. (d) alone
cannot see whether (a)-(c)'s shapes are covered at all — a fix that narrows `assertsAbsence` to require
explicit self-reference ("in the corpus"/"context"/"documents") without ALSO adding the passive and
bare-negation verb shapes passes (d) while leaving (a)-(c) exactly as broken as `24GROUND-P58` measured
them. (f) alone cannot see whether axis 2 exists at all — a fix that drops axis 2 entirely (caps every
absence-shaped claim regardless of what it is predicated of) still passes (f), because (f)'s own
distinguishing property is CLAUSE-SCOPING, not axis-2's mere presence; (f) is only meaningful alongside
(a)-(c), which DO require axis 2 to exist. One dimension (which phrasings count), one dimension (what the
phrasing must be ABOUT), and one dimension (a WHOLE-STRING proxy for "about" is not the same as "governed
by the SAME clause as the absence verb") are all live; no pair of arms alone asks all three.

---

## §4 WHAT THIS UNIT DOES NOT FREEZE

**No mechanism.** The fix may be a longer, self-reference-scoped marker list; a two-part check (verb
phrase AND a nearby corpus/context/document token); a syntactic subject check; or something else. This
CONTRACT asserts only the four served outcomes above.

**Not frozen:** whether `"nothing in the corpus"` and `"the corpus/context/documents do(es) not …"` (the
finding row's own remaining enumerated siblings, with verbs outside the current list) are covered — the
three shapes gated here are a representative, not exhaustive, sample of the finding's own sibling list,
chosen so that (a) is the exact live-measured shape and (b)/(c) are its two nearest paraphrase classes
(simple negation; existential "there is no"). A future pass may extend coverage to the remaining named
siblings; this unit does not certify them and does not claim to.

**Not frozen (amendment #1, `24GROUND-P63`):** (f) gates ONE clause-arrangement — the self-reference
phrase in a LEADING clause, the sub-artifact absence in a TRAILING one, comma-separated. `24GROUND-P63`'s
own row names two further arrangements (self-reference trailing, `"…, unlike the rest of the documents
provided."`; self-reference in an independent preceding clause, `"This corpus includes a service manual;
the installation guide does not mention a warranty period."`) that (f) does not exercise. A fix that
special-cases "leading clause" specifically (rather than scoping axis 2 to the governing clause generally)
would pass (f) while leaving those siblings exactly as broken. Representative, not exhaustive, same
posture as the rest of this section.

**Not frozen (amendment #2, `24GROUND-P64`):** (g)/(h) gate the under-cap mirror of (f)'s own two named
arrangements — leading and trailing self-reference clauses, on a CORPUS-SILENCE claim rather than a
sub-artifact one — but not the THIRD arrangement `24GROUND-P63` §4 already named (self-reference in an
independent preceding clause, semicolon-separated) on the under-cap side either, and not an over-cap
trailing-self-reference row (the direct mirror of (f) itself, on the sub-artifact side, with the self-
reference clause trailing instead of leading) — a fix that special-cases "leading or trailing, comma-
separated" without scoping axis 2 to the clause the absence verb actually governs in general could still
pass (f)-(h) while leaving the semicolon arrangement and (f)'s own trailing-self-reference mirror exactly
as broken. Representative, not exhaustive, same posture as the rest of this section. The finding's own
suggested direction — self-reference defaults to claim-wide UNLESS a competing named sub-artifact signal
is present in the clause the absence verb governs — is the finding's suggestion, not a requirement this
CONTRACT imposes (no mechanism is frozen, per the paragraph above).

**Closed (amendment #3, `24GROUND-P64` continued):** (i)/(j) measure the two arrangements amendment #2
left residual — the semicolon-separated independent-preceding-clause arrangement (under-cap side) and
(f)'s own direct over-cap mirror (trailing self-reference instead of leading). Both measured GREEN at
authoring against the shipped mechanism — no further builder work was needed; see §3 (i)/(j) for the
measurement. This does not certify every conceivable clause arrangement (a clause joined by a colon, a
dash, or no punctuation at all is not gated by any row in this unit), only the two this CONTRACT's own §4
had named as outstanding.

**Closed (amendment #4, `24GROUND-P65`), narrowly — see amendment #5 below:** (k) gated the NO-DELIMITER
arrangement of (j)'s own direction only — a comma-less trailing self-reference fused into the same clause
as an active-transitive sub-artifact absence. `24GROUND-P65`'s own row named two further arrangements that
amendment did NOT exercise: a conjunction join with no comma and a period-joined two-sentence claim
string — both over-cap directions. The finding's own fix-shape note (the axis is grammatical — a trailing
phrase introduced by a provenance preposition in a modifying position should not count toward axis 2
unless no clause carries a competing named-sub-artifact signal — "re-derive from CONTRACT.md §0's own
two-sentence property statement rather than add a fourth punctuation-shaped patch") is recorded here as
the finding's suggestion, not a requirement this CONTRACT imposes — no mechanism is frozen, same posture
as every prior amendment's §4 note.

**Closed (amendment #5, `24GROUND-P65` continued):** (l)/(m) measure the two arrangements amendment #4
left residual — the conjunction-join and the period-joined two-sentence claim string. Both measured GREEN
at authoring against the shipped mechanism (§3) — no further builder work was needed, the same posture
amendment #3's (i)/(j) and amendment #4's own fix established: `activeTransitiveSubject`'s fix (amendment
#4) narrows the active-transitive branch's self-reference check to the TEXT PRECEDING the matched absence
verb's own byte offset — a cut point that was never delimiter-specific in the first place, so it excludes
a trailing self-reference phrase regardless of whether a comma, a semicolon, a conjunction, a full stop,
or nothing at all separates it from the verb. This closes `24GROUND-P65` in full: every arrangement its
own row named (zero delimiters, conjunction join, period-joined two sentences) is now gated, across both
this unit and `gates/grounding-absence-scope`. This does not certify every conceivable arrangement a
future claim could use (a colon or dash join, a relative clause, an entirely different conjunction) — only
the three this finding's own row named, representative rather than exhaustive, same posture as every
other section in this document.

**Closed (amendment #6 + #7, `24GROUND-P66`):** (n)-(q) gate the IMPERSONAL branch's own over-cap mirror
(trailing-self-reference layout); (r)/(s) extend it to the FRONTED and SEMICOLON-SEPARATED arrangements —
the direct mirror of (g)/(h)/(i) amendment #6 itself named as a residual. Measured GREEN at authoring: the
fix amendment #6 built (`impersonalClauseAssertsSelfSilence`'s governed-object check) is already
clause-order- and delimiter-insensitive, the same way amendment #4's `activeTransitiveSubject` fix turned
out to be for (k)/(l)/(m). Still representative, not exhaustive — a colon or dash join, or a different
verb shape, is not separately gated — same posture as every other section in this document.

---

## §5 WHAT THIS UNIT DOES NOT GATE — named, not silently dropped

**The real entailer's own absence-scoring behaviour** — the LIVE defect's "argmax found it backed" half,
produced by the on-box NLI specialist scoring a topically-adjacent-but-silent passage as entailing an
absence claim that is NOT a verbatim quote of any corpus text — is **not reproducible under the lexical
backend** (§1, measured) and is **not executable in this reviewer's sandboxed session**: `gates/L3.8/
harness_l38_test.go`'s own `SC_ENTAIL_BIN=/opt/homebrew/var/sc-entail/scd-entail` et al. point outside the
repo tree, and this session's sandbox refuses `ls` on that path outright. A `//go:build livegate` unit
exercising the real entailer against a larger, realistic (equipment-list-shaped, SA80/Grayburn-shaped)
fixture, run by hand on the box per `scripts/mutants.sh --apply-live`'s own existing convention, is owed
and is NOT authored here — recording that honestly rather than asserting a red this session could not run.

**`24THREAD-P2`** (the companion finding — the follow-up's retrieval not seeing the thread) is a different
mechanism (retrieval, not attribution) and is not this unit's property.

**`24RETR-P26`** (the boot-log reranker label) is builder-lane, not a gate.

---

## §6 CHANGE LOG

| # | date | what changed | OPEN-FINDINGS row |
|---|---|---|---|
| 1 | 2026-10-15 | Amendment. Added `G-ABSCAP-f` (§3) — the combined control: (d)'s own verbatim sub-artifact-absence sentence with an unrelated self-reference phrase in a leading clause of the SAME claim. Fifth fixture sentence added to §2 (the ninth appended to `fixture-known-2` overall, after `gates/grounding-absence-scope/CONTRACT.md` §2's own four). Measured RED at authoring against the shipped `assertsAbsence` (the proxy this row's own text identifies — a whole-claim containment check, not a clause-scoped one — wrongly caps it, same as `assertsAbsence` wrongly capped (a)-(c) before `24GROUND-P58`'s own fix). Residual added: (f) covers one clause arrangement only (§4). | `OPEN-FINDINGS` **`24GROUND-P63`** (MED — over-refusal, the mirror-direction failure from this unit's own freshly-accepted non-vacuity control, axis-2 proxy gap: "does a corpus-reference token appear anywhere in this string" is not "is THIS absence assertion about the corpus itself") |
| 2 | 2026-10-15 | Amendment. Added `G-ABSCAP-g`/`-h` (§3) — the UNDER-cap mirror of (f): (a)'s own corpus-silence sentence, with its OWN self-reference clause split out by a comma (fronted adjunct for (g), trailing qualifier for (h)), must still be capped. Two fixture sentences added to §2 (the eleventh and twelfth appended to `fixture-known-2` overall, before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#2 pair). Measured RED at authoring against the shipped `assertsAbsence` — the per-clause OR the `24GROUND-P63` fix introduced requires BOTH axes in the SAME clause, so a claim that splits its own self-reference into a different clause from its own absence verb satisfies neither clause and is NOT capped, reopening (a)'s own live-measured shape. Residual added: (g)/(h) cover two of (f)'s three named arrangements, on the under-cap side only (§4). | `OPEN-FINDINGS` **`24GROUND-P64`** (HIGH — under-admission, reopens the `docs/00` §3 IMMUTABLE fabrication guarantee `24GROUND-P58` itself was filed to protect, via the clause-split mechanism `24GROUND-P63`'s own fix introduced) |
| 3 | 2026-10-15 | Amendment. Added `G-ABSCAP-i`/`-j` (§3) — the two remaining residuals amendment #2's own §4 named: (i) the semicolon-separated independent-preceding-clause arrangement, under-cap side; (j) the direct over-cap mirror of (f), self-reference trailing instead of leading. Two fixture sentences added to §2 (the fifteenth and sixteenth appended to `fixture-known-2` overall, before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#3 pair). **Measured GREEN at authoring, not red** — independently re-measured against the real `assertsAbsence` before writing either fixture sentence into this document: `absenceClauses` already splits on `;` identically to `,`, and both the impersonal-shape claim-wide check and the active-transitive clause-scoped check are insensitive to which clause (leading, trailing, or an independent preceding one) carries which axis — amendment #2's own mechanism already generalises to both arrangements by construction. Gated to convert an asserted-but-unmeasured §4 residual into a measured, mutant-proven one, per `REVIEW-r330`'s own note that this generalisation "is not independently measured here". No further builder work required; residual closed (§4). | `OPEN-FINDINGS` **`24GROUND-P64`** (HIGH — this amendment closes its two remaining named residuals; row may be closed once this unit's AND `gates/grounding-absence-scope`'s own amendment-#3 mutant passes both accept) |
| 4 | 2026-10-15 | Amendment. Added `G-ABSCAP-k` (§3) — (j)'s own sentence with the comma removed: the sub-artifact absence clause and the trailing self-reference phrase share ONE undivided clause, no delimiter at all between them. One fixture sentence added to §2 (the nineteenth appended to `fixture-known-2` overall, before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#4 sentence). **Measured RED at authoring, independently, via a disposable in-package probe against the real, unmodified `assertsAbsence`, before writing this row**: with no comma/semicolon present, `absenceClauses` yields ONE clause for the whole sentence, and the active-transitive branch's `clauseHasSelfReference` check — a whole-clause containment test — cannot tell a trailing provenance adjunct from a competing named subject; (j), the comma'd sibling, stays correctly green. Residual added: this amendment covers the no-delimiter arrangement of (j)'s own direction only — the conjunction-join and period-joined arrangements `24GROUND-P65`'s own row also names are NOT exercised (§4). | `OPEN-FINDINGS` **`24GROUND-P65`** (MED–HIGH — over-refusal, the mirror direction from `24GROUND-P64`, reachable through a MORE natural door than (j): no writer or generator is obliged to insert a comma before a short trailing prepositional phrase) |
| 5 | 2026-10-15 | Amendment. Added `G-ABSCAP-l`/`-m` (§3) — the two remaining arrangements amendment #4's own §4 named: (l) a conjunction join ("and") with no comma; (m) a period-joined two-sentence claim string. Two fixture sentences added to §2 (the twenty-first, and twenty-second/-third, appended to `fixture-known-2` overall, before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#5 pair). **Measured GREEN at authoring, not red** — independently re-measured (disposable in-package probe against the real, unmodified `assertsAbsence`, deleted before this amendment was frozen) before writing either fixture sentence: amendment #4's own `activeTransitiveSubject` fix cuts the clause at the matched absence verb's own byte offset, a cut point that was never delimiter-specific — it excludes a trailing self-reference phrase regardless of what, if anything, joins it to the verb. No further builder work required. §6's own mutant (item for (k), `g-abscap-k-collapse-subject-scope`) was RE-POINTED rather than re-authored, same discipline `gates/grounding-frame-clause-boundary`'s FCB-9/-10 amendment used: its `.gate` file was widened to a three-way alternation (k\|l\|m) after measuring directly that reverting `activeTransitiveSubject` reddens all three simultaneously. Residual closed: `24GROUND-P65` is now fully gated across both this unit and `gates/grounding-absence-scope` — every arrangement its own row named (zero delimiters, conjunction join, period-joined) is covered (§4). | `OPEN-FINDINGS` **`24GROUND-P65`** (this amendment closes its two remaining named residuals; row may be closed once this unit's AND `gates/grounding-absence-scope`'s own amendment-#5 mutant passes both accept) |
| 6 | 2026-10-15 | Amendment. Added `G-ABSCAP-n`/`-o`/`-p`/`-q` (§3) — the IMPERSONAL branch's own over-cap mirror: a genuinely-backed, named-sub-artifact absence phrased with a passive (n, and o as a second instance), bare-negation (p), or existential (q) verb, co-occurring with an unrelated trailing self-reference phrase. Four fixture sentences added to §2 (the twenty-seventh through thirtieth appended to `fixture-known-2` overall, before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#6 pair). **Measured RED at authoring, independently, via a disposable in-package probe against the real, unmodified `assertsAbsence`, before writing any row** (`cmd/scd` package `main` and `api/grounding` package `grounding`, both deleted before this amendment was frozen; `git status --short` clean before and after): unlike the active-transitive branch, whose `clauseHasSelfReference(activeTransitiveSubject(clause))` check is scoped to the clause the matched absence verb actually governs, the impersonal branch's axis-2 check (`claimHasSelfReference`) is computed ONCE, claim-wide, by OR-ing over every clause — it has no referent-awareness at all, so all four rows are wrongly capped by the shipped mechanism. Residual added: only the trailing-self-reference layout is gated; a fronted or semicolon-separated self-reference clause on the impersonal branch (the direct mirror of (g)/(h)/(i)) is NOT exercised (§4). | `OPEN-FINDINGS` **`24GROUND-P66`** (MED — over-refusal, filed by the prover, PASS 226: the same claim-wide self-reference scoping that correctly fixes the under-cap direction for impersonal shapes (amendments #2/#3's own `g`/`h`/`i`) creates the over-cap mirror for a genuinely-backed named-sub-artifact absence phrased impersonally) |
| 7 | 2026-10-16 | Amendment. Added `G-ABSCAP-r`/`-s` (§3) — amendment #6's own named residual: (n)'s own layout with the unrelated self-reference clause FRONTED (r, mirroring (g)) or SEMICOLON-separated (s, mirroring (i)) instead of trailing. Two fixture sentences added to §2 (appended after (q) and before `gates/grounding-absence-scope/CONTRACT.md` §2's own amendment-#7 pair). **Measured GREEN at authoring, not red** — independently re-measured (disposable in-package probe against the real, unmodified `assertsAbsence`, deleted before this amendment was frozen) before writing either fixture sentence: the builder's own `impersonalClauseAssertsSelfSilence` fix (amendment #6) reads only the matched clause's OWN governed object once that object is non-empty — it never falls back to the claim-wide `claimHasSelfReference` flag in that branch — so clause order and delimiter choice cannot affect the outcome, the same generalisation-by-construction amendment #3's (i)/(j) and amendment #5's (l)/(m) measured for the other two branches. The existing (n) mutant was RE-POINTED (its `.gate` widened to include `TestGABSCAPr`/`TestGABSCAPs`) rather than re-authored, same discipline (k)'s own file used for (l)/(m): it mutates the one line both the trailing and fronted/semicolon arrangements share. Residual closed: amendment #6's §4 note is fully gated — every arrangement it named (trailing, fronted, semicolon) is now covered, across both this unit and `gates/grounding-absence-scope`. | `OPEN-FINDINGS` **`24GROUND-P66`** (this amendment closes its own named residual; row may be closed once this unit's AND `gates/grounding-absence-scope`'s own amendment-#7 mutant passes both accept) |

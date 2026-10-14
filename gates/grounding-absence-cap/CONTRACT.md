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

**Measured against the shipped lexical veto at authoring time** (`api/grounding.NewLexicalVeto`, called
directly, not over the wire): once appended, `ChunkEntailmentScore` of `fixture-known-2`'s extended text
against EACH of the four sentences, quoted verbatim as the claim, is **exactly `1.0`** — fully backed. None
of the four is a paraphrase; each is the mechanism's own highest-confidence input, by construction.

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

**What (a)-(c) alone cannot see, and why (d) is not optional.** (a)-(c) alone pass under "cap anything that
looks like a negated description verb," which is the shipped list's own existing, named, unaddressed risk
(§0) — co-opting MORE false positives while fixing the false negatives the finding named. (d) alone cannot
see whether (a)-(c)'s shapes are covered at all — a fix that narrows `assertsAbsence` to require explicit
self-reference ("in the corpus"/"context"/"documents") without ALSO adding the passive and bare-negation verb
shapes passes (d) while leaving (a)-(c) exactly as broken as `24GROUND-P58` measured them. One dimension
(which phrasings count) and one dimension (what the phrasing must be ABOUT) are both live; neither arm
alone asks both.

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

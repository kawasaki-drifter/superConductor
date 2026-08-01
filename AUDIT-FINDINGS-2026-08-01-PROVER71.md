# PROVER PASS 71 — out-of-loop falsification at `f9171b91`

*Ran against the tree at HEAD `f9171b91`; last audit point `3e4a2f96` (pass 70). All verdicts RUN, not READ,
in a disposable `rsync -a` copy at `/tmp/p71` (and `/tmp/p71-parent` at `3e4a2f96` for the differential),
both destroyed after the pass. No product file and no `gates/` file written.*

**Unit probed:** `24GROUND-P4`'s pending fix (builder b40, `a2417341`/`f9171b91`) — `grounding.DerivedFrom`
+ `guard.KnownSetForContext`, wired at `cmd/scd/verbs.go:retrieveKnown`. Gated as `gates/known-set`
(`G-KS-a`, GREEN 4/4 at HEAD), **not yet accepted** — the reviewer's next work. Pass 69's most productive
class was *probe the pending fix BEFORE the reviewer gates it*; this pass re-ran it.

---

## §1 — `24GROUND-P5`: the fix covers two of the four forms the resolver accepts

### Where

- `api/grounding/grounding.go:246-250` — `DerivedFrom`
- `api/grounding/grounding.go:180-204` — `resolutionCandidates`, twenty lines below it
- `services/guard/known_set.go:96-109` — the pass-2 sweep that consumes the relation
- `gates/known-set/g_ks_a_collision_test.go:299-358` — arm 4, which freezes the wrong classification

### The property claimed

KS-1, as the fix states it in its own header (`known_set.go:53-68`): after `KnownSetForContext`, no two
admitted ids make one citation string designate two chunks, and the survivor is the CANONICAL id. The
comment justifies its one-sweep-no-fixpoint shape on `DerivedFrom` being ANTISYMMETRIC.

**The antisymmetry claim is TRUE** — I probed it and could not break it; `CiteLabel` lengthens by exactly
two, `TrimSpace` never lengthens, so no pair is mutually derived. The law holds. **It is the DOMAIN that is
wrong**, which is pass 69's class exactly: the law is sound over the relation it is stated on, and the
relation is not the property.

`DerivedFrom` accepts two single-step forms:

```go
return derived == CiteLabel(canonical) || strings.TrimSpace(derived) == canonical
```

`resolutionCandidates` — the acceptance rule the collision is actually about — enumerates **four**:
`cite`, `T(cite)`, `U(T(cite))`, `T(U(T(cite)))`. The two COMPOSED forms are exactly the ones `DerivedFrom`
does not cover.

### The effect measured

Victim `reactor.log#3`, one planted chunk, through the real admission path
(`guard.KnownSetForContext`), then both assembly sites:

```
plant=" [reactor.log#3] "    form=label, outer spaces  ok=false REFUSED (victim's fact suppressed)  victimDroppedFromKnownSet=false
plant="[ reactor.log#3 ]"    form=label, inner spaces  ok=false REFUSED (victim's fact suppressed)  victimDroppedFromKnownSet=false
plant="[ reactor.log#3]"     form=label, inner left    ok=false REFUSED (victim's fact suppressed)  victimDroppedFromKnownSet=false
plant="[reactor.log#3 ]"     form=label, inner right   ok=false REFUSED (victim's fact suppressed)  victimDroppedFromKnownSet=false
```

End to end, one padded plant, the SAME model output through both sites:

```
CONTROL: no plant
  known=[reactor.log#3] dropped=0 victimAdmitted=true
  ANSWER claim: class=measured   citations=["reactor.log#3"] text="vessel pressure was 47.3 bar"
  REPORT line : class=measured   citations=["reactor.log#3"] text="vessel pressure was 47.3 bar"
  Validate violations = 0

ATTACK: plant "[ reactor.log#3 ]"
  known=[reactor.log#3 [ reactor.log#3 ]] dropped=0 victimAdmitted=true
  ANSWER claim: class=ungrounded citations=[]  text="vessel pressure was 47.3 bar"
  REPORT line : class=ungrounded citations=[]  text="UNKNOWN"
  Validate violations = 0
```

**This is pass 70's signature reproduced against the fix built for it.** ANSWER downgrades to `ungrounded`,
REPORT emits the literal `UNKNOWN` and loses a fact the corpus holds, `Validate` reports zero violations in
both arms.

Two details that matter for the reviewer:

- **`dropped=0`.** The sweep drops nothing, so the fix's own new operator-visibility channel
  (`verbs.go:355-357`) is **silent** on this attack. The half of KS-1 the builder added to make the other
  half honest does not fire.
- **`victimAdmitted=true`.** The victim is in the known-set; it is *resolution* that refuses. So any gate
  asserting `known[victim]` passes — which is what arm 4 asserts.

Exhaustive characterisation over 340 generated ids (alphabet `{a, ' ', '[', ']'}`, len ≤ 4), all pairs,
counting pairs where **both survive the sweep** yet one string designates both:

```
pairs still ambiguous after the fix: 12
  TrimSpace(one) == CiteLabel(other)   [pad OUTSIDE the label]   6 pairs
  other (pad INSIDE the label)                                   6 pairs
  a="a"  b=" [a]"   the one string " [a]"  designates both
  a="a"  b="[a ]"   the one string "[a ]"  designates both
  a="a"  b="[a] "   the one string "[a] "  designates both
  a="a"  b="[ a]"   the one string "[ a]"  designates both
```

### Differential against the parent `3e4a2f96` — RESIDUE, NOT REGRESSION

Same probe, parent tree, known-set built the way `verbs.go` built it there:

```
CONTROL: no plant,  padded cite            -> measured, cited to the victim
PADDED plant,       padded cite            -> ungrounded / UNKNOWN
EXACT plant (pass 70), exact cite          -> ungrounded / UNKNOWN
```

At the parent both plants suppressed; at HEAD the exact plant is FIXED and the padded plants are not.
**The fix is a strict improvement that closes exactly the one shape pass 70 measured.** This is the
`a fix at one site is a hypothesis about a CLASS` law, at the level of the class rather than the site: the
hypothesis was "the plant is `CiteLabel(victim)`", and the class is "ids that collide under the forms the
resolver accepts".

### Why the gate and its mutant both miss it — and why the gate will BLOCK the repair

`G-KS-a` arm 4 (`g_ks_a_collision_test.go:299-358`) **plants my exact attack**:

```go
grounding.CiteLabel(" " + ksVictim + " "),   // == "[ reactor.log#3 ]"
```

…declares it a non-collision in prose — *"`[ X ]`, `[[X]]`, `[X] ` are NOT collisions with X — neither
`CiteLabel(X)` nor a padding of X"* — and then verifies exactly one citation form:

```go
got, ok := grounding.ResolveCitation(grounding.CiteLabel(ksVictim), known)
```

The byte-exact label is the one form the collision does not touch. **The gate contains the attack and
measures the axis it does not move.** The structural reason, and it is a new one worth recording:

> **The gate asserts the relation the FIX implements, not the property the CONTRACT states.** Arm 4's prose
> test — *"neither `CiteLabel(X)` nor a padding of X"* — is `DerivedFrom` restated in English. A gate
> written to the fix's own predicate is green by construction and no mutant of that predicate can red it,
> because the mutant and the assertion move together.

Beneath that is r38's law verbatim — **the axis you did NOT vary is where the defect lives**. Arm 4 varies
the PLANT SHAPE across six values and holds the CITATION FORM fixed at one. The defect is on the citation-form
axis.

And the consequence is worse than a miss: **arm 4 requires that `[ X ]` cost the victim nothing, so it will
FAIL against the correct fix.** A gate that freezes a wrong classification does not merely fail to catch the
defect, it forbids the repair — the same family as r39's *a gate must not hand-build the known-set, it then
silently forbids the fix that refuses the collision.* This is a **gate repair the reviewer owes before
acceptance**, and it compounds the repair the builder already flagged (arms 1+2 vacuous, §4 of
`REPORT-24GROUND-P4-builder.md`). Three of `G-KS-a`'s four arms now need work before a mutant means anything.

### The deeper structural point

`DerivedFrom`'s own header says it lives in `api/grounding` *"because the forms do"*, so that *"a future
round that adds an accepted form has one file to change, not two"* — citing `24GROUND-P2`, where render and
recognise drifted apart in two packages. **But `DerivedFrom` hand-restates the forms instead of calling
`resolutionCandidates`.** It is a SECOND COPY of the acceptance rule, in the SAME FILE, twenty lines from the
first — and it shipped already out of step with it. `24GROUND-P2`'s failure mode recurred at the shortest
possible distance, inside the fix written to prevent it.

### Reachability / blast radius

**Identical to pass 70's accepted row — this pass neither raises nor lowers it.** Needs a corpus the
sanctioned ingester did not write (`ingestion/ingest.py:142` sets `id = sha256(chunk_text).hexdigest()`, a
64-char hex string with no bracket or space), plus both chunks in one kept-set. That premise is already
recorded in the `24GROUND-P4` row and already adjudicated by the project (`citation.go:72-76` admits it on
purpose; `retrieveKnown`'s own header records pass 43's measured id-injection). Suppression only, no wrong
footnote, no tier laundering, T3 holds. It is **conditional on the model emitting a padded citation form** —
which is precisely why those forms are accepted at all (`grounding.go:168`: *"each one is here because a
real producer emits it"*). An attacker plants all four shapes at once for the price of four chunks.

### The shape of the fix — a PROPERTY, not code

**The collision relation must be derived from the resolver's own candidate generator, not restated beside
it.** Two admitted ids collide iff one is reachable from the other under the SAME normalisation pipeline
`resolutionCandidates` applies. One declaration, one place to change when a form is added.

**Satisfiability PROVED** in the throwaway and the code destroyed — the builder gets the property only.
Under a relation defined as *"`canonical` appears among the forms `resolutionCandidates` derives from
`derived`"*:

```
ARM A — 11 plant shapes: victim SURVIVES in all 11; plant dropped in 10; "[[X]]" correctly NOT a collision
ARM B — ANTI-OVER-REFUSAL: every one of those ids ALONE in a corpus survives — nothing refused by FORM
ARM C — all 7 citation forms resolve to the victim, for all 11 plants
ARM D — exhaustive: pairs still ambiguous = 0 (was 12 under DerivedFrom)
```

Antisymmetry survives (every non-verbatim candidate is strictly shorter), so **one sweep, no fixpoint, no
ordering still holds** — the fix's best structural property is not lost.

**Gate property for the reviewer:** *for a known-set holding a chunk whose id is any whitespace-perturbed
rendering of another admitted chunk's label, the victim's fact is not lost under ANY citation form the
resolver accepts.* The citation form must be an axis the gate VARIES, and the arm must enumerate it from the
same declaration the resolver uses, so the gate cannot drift from the acceptance rule the way arm 4 did.

**Anti-vacuity, and it is load-bearing here:** an ordinary sha256 corpus must still ground a measured claim
from every accepted citation form, and each of these ids ALONE must remain fully citable — refusing by FORM
is the over-refusal `CitableID` exists to avoid (`24GROUND-P1`, `docs/01` §7).

---

## §2 — `24GROUND-P6`: the corpus can forge lines in the operator's log

### Where

`services/guard/known_set.go:126-133` (`DroppedChunk.Reason` interpolates `canonicalOf[i]` **unquoted**)
× `cmd/scd/verbs.go:355-357` (prints it with `%s`).

### The property claimed

`verbs.go:350-354`: *"A refusal an operator cannot see is the half of KS-1 that makes the other half honest…
`docs/00` §5 says they cannot build software."* The channel is introduced by this fix specifically so that a
refusal is attributable.

### The effect measured

`d.ID` is correctly `%q`-escaped. `d.Reason` is not — and it embeds a second corpus-controlled id. Planting
a pair (a canonical id carrying a newline, plus its own whitespace padding so the canonical one lands in the
reason string) — replaying `verbs.go`'s emitter verbatim:

```
known size=2, dropped=1
--- OPERATOR LOG AS EMITTED (3 physical lines from 1 dropped chunk) ---
scd: corpus chunk "notes.txt\nscd: corpus chunk \"secrets.db#1\" …" NOT shown to the model — collision inside the known-set (24GROUND-P4, KS-1): … the admitted chunk notes.txt
scd: corpus chunk "secrets.db#1" NOT shown to the model — the guard did not admit this chunk — admitting both would make one citation string designate two chunks, …
scd: corpus chunk "secrets.db#1" NOT shown to the model — the guard did not admit this chunk that is correct. The canonical chunk keeps its place and this one is not shown.
```

**One dropped chunk produced three physical log lines, two of them authored by the corpus** and
indistinguishable in form from genuine `scd:` output. The corpus can fabricate refusal records for chunks
that were never dropped (or do not exist), and can bury its own real refusal in noise.

### Why the gate and its mutant miss it

`gates/known-set` asserts over `known` and the resolver's verdict. **The `Reason` string is never asserted
on by any arm** — `DroppedChunk.Reason` is documented as *"for the operator's record, not for control flow"*
(`known_set.go:37`), and a field excluded from control flow is a field the gates treat as prose. The
operator-facing channel introduced to make the fix honest has no gate over it at all.

### Reachability / blast radius

Same corpus-controlled-id premise as §1. **Lower severity than §1**: log integrity, not grounding — no wrong
footnote, no tier laundering, no fabricated citation. Bounded by `Screen(id)` (which admitted the newline id
in my probe) and by the fact that the record proper is the append-only store, not this log. But this is the
channel `docs/00` §5's operator reads to debug a retrieval, and it is brand-new code.

Related and worth the reviewer's attention: the **`%q` on `d.ID` is the correct discipline and it is already
there** — the defect is only that the second interpolation did not get it.

### Shape of the fix — a property

*No corpus-controlled string reaches an operator-facing line unescaped.* Both ids in the reason are corpus
data and both must be rendered by the same escaping discipline `d.ID` already gets — ideally by carrying the
canonical id as a FIELD of `DroppedChunk` rather than pre-rendered into English, so the escaping decision
belongs to the emitter that knows the sink.

### Cleared alongside it

The comment's claim that this is *"the same operator-facing channel the boot sweep and the op-access
engagement already report through"* is **TRUE** — `log.Printf` is genuinely that channel
(`cmd/scd/main.go:138`, `provision_ingest.go:75-154`, `operator_zeroize.go:80-87`). Testing the property a
comment asserts; this one holds.

---

## §3 — Tripwires: ALL FIVE EXECUTED, none unreachable-by-prover

| # | Property | Verdict |
|---|---|---|
| 1 | Seal fails closed | `gates/provision-dek` **ok** 0.296s |
| 2 | Sandbox denies network by enforcement | `TestG12a_NetworkDeniedByEnforcement` **PASS 0.10s** — genuinely ran, not a skip |
| 3 | Provenance never launders | `gates/L2.1` (SPINE + `G21g`) **ok**; live `TestG13b_SwapOnRealModelRefused` **PASS 1.61s**, `TestG13e_MlxLabelledSwapStillRefused` **PASS 1.55s** |
| 4 | The record is append-only | `gates/L2.2` (`G22a` + `G22g`) **ok** |
| 5 | No unauthenticated file read on loopback | `TestGStoreI_TraversalTagFailsClosed` **ok** |

**Tripwire 2 re-confirmed as NOT a hardware-day item** — it runs here in 0.10s. Re-derived by attempting
execution, per the standing note.

**Invocation note, recorded so the next prover does not lose an hour to it:** `gates/L1.3` does **not
compile** under `-tags livegate` alone — `ingestGroundingCorpus` is defined in `g13h_s6_false_refusal_test.go`
(`//go:build gate && livegate`) but used by `g13_live_serving_test.go` and
`g13m_grounding_is_not_a_single_draw_test.go` (`//go:build livegate`). **This is not a defect**: every
invocation in the project uses `-tags 'gate livegate'` (`justfile:196`, and the printed hardware-day
instructions at `justfile:462-481`), under which it compiles and runs. My first invocation was wrong, not the
tree. Recorded because a compile-red in that package would decertify `G1.3b`/`G1.3e` — two tripwire-3
observers — and the failure mode looks identical to a real one.

---

## §4 — Cleared (probed, could not break)

1. **`DerivedFrom`'s antisymmetry claim** — the algebraic law its comment declares is TRUE over its own
   relation; the defect is the relation's domain, not the law. Recorded so the next prover does not re-run it.
2. **The one-sweep-no-fixpoint property** — holds, and holds under the corrected relation too (measured).
3. **`CiteLabel(a)` is never ambiguous after the sweep** — the label form is genuinely closed by
   `DerivedFrom`; every escape is on a padded form.
4. **No wrong-footnote escalation.** Across every plant shape probed, ZERO produced a citation resolving to
   the attacker's chunk. `24GROUND-P3`'s integrity class stays closed; this residue is suppression only.
5. **No over-refusal introduced by the fix** — each probed id ALONE in a corpus remains fully citable.
6. **`[[X]]` is correctly NOT treated as a collision**, under both the shipped and the corrected relation —
   the relation is not over-broad.
7. **The `%q` escaping of `d.ID`** — correct, and it defeats the direct injection; only the second
   interpolation is exposed.
8. **The comment's operator-channel claim** (§2 above) — true.
9. **`gates/known-set` is GREEN 4/4 at HEAD** — confirmed by execution, so the finding is a blind gate, not
   a red one.

---

## §5 — Probe classes run this pass (six)

1. **Falsify the algebraic law a fix names in its own comment** *(standing, pass 69)* — and this pass
   sharpens it into a better law: **the law was TRUE and the DOMAIN was wrong.** Checking the algebra and
   stopping there would have cleared the fix. *Ask what the relation is stated over, then ask whether that
   is the property.*
2. **Probe the pending fix BEFORE the reviewer gates it** *(standing, pass 69)* — the productive one again.
   Both findings are pre-acceptance, where they cost a build cycle instead of a reopen.
3. **Differential against the parent commit** *(standing, pass 70)* — the only honest way to separate
   *residue* from *regression*, and it is what makes §1 a fair reading of b40's work rather than an attack on it.
4. **Read the gate's ARMS, never its verdict** *(new here as a prover class; r39 earned it as a reviewer
   law)* — arm 4 contains my exploit and passes. A green gate that plants the attack is strictly more
   dangerous than no gate, and only reading the arm finds it.
5. **Vary the axis the gate holds fixed** *(standing, r38)* — the citation FORM. Directly produced §1.
6. **Follow the untrusted string to every sink, not just the gated one** *(new)* — the corpus id was
   correctly fenced into the model context and correctly escaped into `%q`, and reached the operator log
   through a third path nobody gated. Produced §2.

**Coverage note, honestly.** Both findings come from the same unit and the same 400 lines of new code, and
class 1 has now produced the finding three passes running. That is a real narrowing: my selection is tracking
*whatever the builder last touched* rather than sweeping the tree. It is defensible while product code is
moving — it moved three times in the last 45 commits — but if the next pass is quiet, that is evidence I have
run out of probe kinds, **not** evidence the tree is sound. Named here so a future quiet pass is legible.

---

## §6 — §4b intent pass: RUN (last run pass 68)

**Re-read `docs/00-PRODUCT.md` from the file, first, before judging.** My working summary and the file
**agreed** — no self-drift to report this pass. Recorded explicitly because §4b says the check on me is the
most valuable thing it produces, and a null result only means something if it is stated.

**`24GROUND-P4`'s justification reaches `docs/00` DIRECTLY, in two places** — no chain, no loop-introduced
link:

- §2 REPORT: *"Every line is cited or says `UNKNOWN`. A half-filled report is honest; a confabulated one is
  the worst failure this platform can have."* The measured effect is a line that says `UNKNOWN` when the
  corpus holds the fact — the *honest* failure, but caused by an attacker, which is the part §2 does not
  license.
- §3: *"Prompt-injection defence is always on… The corpus is untrusted text; a poisoned document is an
  attack, not a use case."*

**No drift candidate, and no OPERATOR-lane row from this pass.** I drafted one — whether the id-choosing
attack class assumes an attacker who supplies the corpus DATABASE, which is stronger than the poisoned
DOCUMENT `docs/00` §3 names — and then withdrew it: **pass 70's own row already records that exact
reach bound** (*"needs a corpus the sanctioned ingester did not write (`ingest.py:144` writes 64-hex
sha256)"*), and `citation.go:72-76` admits it on purpose. The premise is adjudicated, and re-raising a
settled decision is not this role's job.

---

## §7 — Process

Two rows appended to `OPEN-FINDINGS.md`; **no `Status` set, no existing row edited**; no `gates/` file and no
product file written. Both `/tmp` copies destroyed, satisfiability code included — the builder gets the
property, never the code.

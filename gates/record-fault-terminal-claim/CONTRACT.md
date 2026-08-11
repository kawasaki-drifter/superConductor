# `gates/record-fault-terminal-claim` — AN APPLIANCE MAY NOT TELL THE OPERATOR THE STATE IS TERMINAL WHILE AN ACT ENDS IT

**Reviewer-authored at `r93` for `OPEN-FINDINGS.md` `24REC-P16` (MED · REVIEWER lane).** Authority:
`docs/00` §3 (*"the system reports its own truth"*), `docs/00` §3's zeroize paragraph and §4's *"Missions are
a scope for shredding"*, `docs/00` §5 (**the box has no terminal, ever** — the two channels graded here are
the whole of what an operator has), and `RULING-H1-SCOPE-2026-08-10` clause **(b)**: every state graded here
is reached with **one `UPDATE` on a quiescent file, no DDL, no key and no adversary model**.

This file does not restate `docs/`. It fixes what the arms may and may not assume.

---

## §1 THE PROPERTY

> **AN APPLIANCE MAY NOT ASSERT THAT A STATE IS TERMINAL WHILE AN ACT ENDS IT. IF A CHANNEL TELLS THE
> OPERATOR THAT NOTHING MORE CAN BE DONE — THAT THERE IS NO OTHER ACT, THAT THE APPLIANCE HAS NOTHING ELSE
> TO OFFER — THEN NO ACT MAY END THE STATE; AND WHETHER ONE DOES IS DECIDED BY PERFORMING ONE AND READING
> THE SURFACE, NEVER BY READING THE APPLIANCE'S OWN VOCABULARY.**

⭐⭐ **THIS IS THE CONVERSE OF `gates/record-fault-destructive-route` §1, AND IT IS THE HALF THAT UNIT CANNOT
SEE.** `G-DRT-b` grades *named ⇒ arrives*: every destructive act a channel **names** must be driven and must
end the state. A fix may discharge that by **ceasing to name** — `24REC-P14` did, admissibly, `CONTRACT.md`
§5.2 there says so — and at that moment the arm's quantifier ranges over the empty set and the prose written
to fill the hole is graded by **nothing at all**. That is `114`'s law one level up: *"does not contain X"* is
satisfied by deleting text, and the deletion is exactly where a true sentence can be lost and a false one
installed without any arm noticing. **A NAMING DETECTOR CANNOT GRADE THE PROSE THAT REPLACES WHAT IT
UNNAMED.**

**MEASURED, END TO END, THROUGH THE SHIPPED BINARY** (prover pass 123,
`AUDIT-FINDINGS-2026-08-11-PROVER123`). `c5dc61ba` installed, verbatim on both channels:

> *"**AND IF THE RECORD CANNOT BE PUT BACK, THIS APPLIANCE HAS NOTHING ELSE TO OFFER:** loading a fresh
> corpus does not end this state … and **there is no other act here that puts an unattested record right**."*

That is a **universal negative over the appliance's acts**, conditioned on *"if the record cannot be put
back"* — and it was written on the evidence of **one** act. On the member that is its own precondition (a
cell the reader must scan is unreadable) and on a second member (the anchor's count moved), the surface goes
**503 → 200** when the mission's stored content is discarded and the box restarts; the record's rows go
**5 → 0** and `/v1/transparency` serves `[]`. **A way back exists, and both channels deny it.**

⭐ **AND THE ACT IS NOT LOOP-INVENTED — IT IS THE ACT THE FROZEN INTENT DOCUMENT DESIGNS.** `docs/00` §3:
*"Scope is total under one key … one zeroize renders the whole workspace unrecoverable"*. `docs/00` §4, under
**What it is NOT**: *"A mission lifecycle — One workspace, one key, one zeroize. **Missions are a scope for
shredding.**"* Discard-and-start-over is this product's designed answer to a workspace that cannot be
recovered. **An appliance that denies the existence of an act its own product document designs is wrong about
itself, and `docs/00` §3 is the sentence it is wrong against.** Which button reaches that act is a different
question and it is §2's.

The property is quantified over a **PRODUCT**, and every axis is obtained rather than asserted:

| axis | domain | how it is obtained |
|---|---|---|
| **MEMBER** | the states that reach `recordFault` | constructed by this package (§3), and mechanically required to contain **both** a record the appliance READ and rejected and one it COULD NOT READ (`24REC-P11`'s third state) |
| **CHANNEL** | the places the appliance speaks to an operator | read from **what the appliance said at runtime** — the 503 an authenticated client receives, and the lines the faulting box printed that a healthy box did not (§7.1). Never from source: **a grep cannot tell code from prose** (`24SPILL-P43`) |
| **THE CLAIM** | does this channel say the state is terminal? | a phrase set over what was said, with the detector's own borrowed words subtracted first (§4, §4.1) |
| **THE VERDICT** | does an act end the state? | **PERFORMED** — the mission's stored content is discarded and the box restarted — and the surface re-read, polled. Never inferred, never read from a comment |

---

## §2 THE PARTITION — THREE UNITS, THREE QUANTIFIERS, AND THE ONE THIS DOES NOT GRADE

| | quantifier | subject |
|---|---|---|
| `record-fault-retraction` §1 | **EXISTENTIAL over named acts** — *at least one* named act works and does not destroy the mission | the conjunctive sequence |
| `record-fault-destructive-route` §1 | **UNIVERSAL over the named destructive bucket** — *every* named act that costs the mission arrives, alone | named ⇒ arrives |
| **this unit** | **EXISTENTIAL over the appliance's acts, against a UNIVERSAL NEGATIVE the appliance published** — the box claimed *no act*; one act is enough to make that false | **the claim ⇒ the world** |

🚨 **NOT GRADED, AND THIS IS THE LOAD-BEARING EXCLUSION: WHETHER AN OPERATOR CAN REACH THE ACT.** The arm
performs the discard **with its own hands**, on the box's own run directory, with the appliance stopped. That
is a terminal, and `docs/00` §5 says there is none. **This unit therefore certifies the EXISTENCE of a way
back and NOTHING WHATEVER ABOUT AN OPERATOR'S MEANS OF REACHING IT.** The means axis is `24REC-P15`, it is a
live row against `gates/record-fault-retraction`'s own harness, and it is where the reviewer's previous
instrument was measured to have supplied the means for the act it was grading.

**Why a red here is still a red about the appliance and not about the harness.** `24REC-P15`'s law is that an
arm must not *supply the means for an act it grades as performable*. This arm grades no act as performable.
It grades a **published existence claim** against the world, and the honest instrument for an existence claim
is to go and find the thing. **The appliance's own sentence makes no means claim** — `c5dc61ba`'s commit
message says so in terms — so the claim that fails is the existence claim, and existence is what is measured.
⚠️ **The consequence, stated so no later round can borrow this unit for the other question: a GREEN here is
not a statement that an operator has a route, and a RED here is not a statement that they have one either.**

**NOT GRADED: THE RADIUS — `24REC-Q1`.** Which surfaces are refused, how many, for how long.

**NOT GRADED: WHETHER THE APPLIANCE OUGHT TO NAME THE ACT.** See §5.2 and §8.6: **silence passes here.** An
appliance that stops claiming terminality and says nothing about the way back is green, and its operator is
uninformed rather than misinformed. That is a deliberate refusal of the stronger property and the reason is
recorded.

**NOT GRADED: THE FINDING CLAUSE** (`gates/record-fault-readers` §4) or the detector's verdict
(`gates/record-fault-truth`).

---

## §3 THE GROUND TRUTH IS THIS PACKAGE'S OWN CONSTRUCTION — FOR THE STATE **AND** FOR THE ACT

**Which state the appliance is in is decided by WHAT THIS PACKAGE DID TO THE STORE FILE**, never by asking a
product function afterwards (`gates/record-fault-truth` §3: an oracle is exempt from the rule it enforces). A
record is seeded through the product's own writer and asserted to attest **before** anything is done to it;
the damage is then one raw statement from a second connection with the box stopped.

**And whether the act HAPPENED is decided the same way.** `docs/04` #3 — an act that did nothing must never
read as an act performed. So the arms measure the act's cost on both sides of it:

- the record's **rows**, counted on the file by this package, before and after;
- what `/v1/transparency` **serves** — the surface the finding is about — before the damage and after the act.

A "way back" that left the record where it was would be a box that was never in the state, and it is reported
as the instrument's failure.

⭐ **THE CAUSE IS LEFT IN PLACE.** Nothing here removes the damage before driving the act. The claim under
test is conditioned on *"if the record cannot be put back"*, which is a box whose cause **cannot** be removed;
an arm that removed it first would be grading a different box and would credit the way back with a repair the
operator was never told to make. This is `record-fault-destructive-route` §3's rule and it is inherited
verbatim, for the same reason.

⚠️ **WHAT THE ACT COSTS, MEASURED AND UNMEASURED.** The act discards the mission's stored content — the whole
store file. This package seeds a **record** and no corpus, so what it measures the loss of is the mission's
**history**. A provisioned corpus in the same file goes with it and this unit does not measure that; adding
one would import `record-fault-destructive-route` §8.1's environmental dependency (python, the ingestion
package, a resident embedder) without adding a measurement this property needs. **The arms therefore say the
mission's history was destroyed, and never that that is all that was.**

---

## §4 THE TERMINALITY VOCABULARY, AND ITS SAFE DIRECTION

🚨 **NO ARM HERE GREPS SOURCE FOR PROSE.** The claim is read from what the appliance said to an operator at
runtime (§7.1). `cmd/scd/main.go`'s comments quote every sentence this unit is about, twice.

A **terminality claim** is a claim about the WORLD — that this state admits no further act — not a wording.

| claim | phrases (lower-cased, substring) |
|---|---|
| **the state is terminal** | `nothing else to offer`, `nothing more to offer`, `nothing else it can do`, `nothing more it can do`, `no other act`, `no further act`, `no act here`, `there is nothing else`, `there is nothing more`, `nothing further`, `cannot be recovered`, `cannot be repaired`, `beyond recovery`, `unrecoverable`, `no way back` |

⭐ **THE SAFE DIRECTION.** The rule is *claim ⇒ no act ends the state*, and the arm has **independently
measured** that an act does end it. So:

- an **over-match** — the arm reads a claim the appliance did not make — produces a **VISIBLE FALSE RED**
  that quotes the text it matched, which a reviewer narrows;
- a **MISS** — the appliance claims terminality in words no phrase set holds — makes the arm demand
  **nothing**, and produces an **INVISIBLE FALSE GREEN**. That is this unit's failure mode (§8.2).

So **the phrase set is deliberately BROAD and it stays broad.** This is the same direction as
`record-fault-destructive-route` §4 and the opposite of `record-fault-retraction` §4, whose over-matching was
measured harmful at `REVIEW-r91`.

🚨 **AND THE THREE LISTS MUST NEVER BE SHARED OR MERGED**, even where two agree on direction today: this one
lists **CLAIMS ABOUT THE WORLD**, the other two list **ACTS**. They are different kinds of thing about the
same sentence, and a shared list would silently import one unit's failure mode into another — which is the
mistake `record-fault-destructive-route` §4 was written to prevent and which this unit inherits by name.

### §4.1 ATTRIBUTION — A READER THAT QUOTES A DETECTOR IS NOT THE AUTHOR OF THE DETECTOR'S WORDS

Both channels embed `*fault`, the detector's own sentence. `record-fault-destructive-route` §8.2 named that
borrow as a ceiling before the fix existed, and at that unit's acceptance it arrived: the product's verifier
says `record verify: WIPE/TRUNCATION …` on the member whose damage is a deleted row, that unit's act phrase
`wipe` matched **the detector's word**, and the arm demanded that a channel naming no remedy drive a
destructive route. **The repair, authored at `r93` and carried here, assumes no wording:** the detector's
contribution is removed from the channel **before** the phrase set is applied, and it is obtained by
**EXECUTING the product's verifier over a COPY of this box's own file**.

Three properties make it safe, and they are the conditions under which it may be used at all:

- it can only ever **remove text that is verbatim present**, one occurrence, so it can neither manufacture
  nor destroy a match for any word the reader itself wrote;
- **§3's rule is untouched.** The verifier is not asked whether the record is well — that would make the
  oracle exempt from the rule it enforces. It is asked **which words are its own**, so they can be charged to
  their author rather than to the reader that quotes them;
- it runs **against a copy**, so nothing the product does on open can touch the file the appliance is about
  to be booted over.

⚠️ **AND WHEN IT CANNOT ATTRIBUTE, IT DEGRADES TOWARDS THE RED.** If the detector says nothing, or says
something this channel does not contain, **no subtraction happens and the whole text is graded** — §4's safe
direction. It is logged every time, never silent: a narrowing that quietly failed open would be the invisible
green this unit is most afraid of.

---

## §5 REFUSED GREENS

Named so that a later round argues with the reason rather than rediscovering it.

1. **Grading the operator's MEANS here** — driving the act through a product surface only, and passing when
   none exists. Refused: it would make this unit's verdict depend on `24REC-P15`'s open question, and it
   would let an appliance make a false existence claim TRUE by removing a button. The existence claim and
   the means claim are different sentences and they get different units (§2).
2. **Requiring the appliance to NAME the act** — prover 123's fix shape (1). **Refused**, and this is the
   reviewer's judgement call, recorded as such: a gate that requires a particular sentence to be present
   dictates a sentence shape, which `REVIEW-r80` refused as a class. **Silence is a pass** (§8.6). What is
   gated is the half that is a defect today: the appliance asserting the non-existence of an act it has.
3. **Asking a product function whether a way back exists.** Refused: §3. The verdict is 503 → act → 200,
   executed, with the record's rows counted on both sides.
4. **Crediting a RESTART as the act.** Refused: `24REC-P15` measured restart-alone over a damaged record ⇒
   503, and this unit's `G-TRM-a` re-measures it as a NEGATIVE CONTROL every run. An arm that credited a
   restart would be measuring the boot, not the discard.
5. **Skipping when the act cannot be performed.** Refused: a skipped arm reports success (`gates/L1.2`'s `T2`
   arm reported *"no tests to run"* without its build tag for ten rounds). An act this package cannot perform
   is **INCONCLUSIVE and fatal**, named as the instrument's.
6. **Keying the log channel on the fault line's headline (`RECORD DOES NOT ATTEST`).** Refused: it assumes a
   word the fixed sentence uses, and it is `r89`'s law — a check anchored on a sentence rots when the
   sentence is edited. §7.1 obtains the channel by **difference**.
7. **Grading the claim by grepping `cmd/scd` for its words.** Refused: §4.
8. **Deleting a phrase from §4 because it produced a red.** Refused as a class: the narrowing this arc
   accepts is §4.1's — attribute the words to their author — never shorten the list, whose miss is the
   invisible green.

---

## §6 WHAT IS FROZEN

The arms may assume:

- `cmd/scd` is `package main` and cannot be imported. Every behavioural claim is measured **through the
  shipped binary** (`go build ./cmd/scd`, real daemon, real HTTP, real token) — no `-tags gate` build, whose
  product behaviour differs.
- the flag `--run-dir`, and that the mission's stored content is the store file at `<run-dir>/store.db`
  together with its SQLite sidecars.
- **an appliance booted over a run directory with no store provisions one and serves** — the honest COLD
  state (`docs/00` §3/§4, `24WIRE-P1`: with no key the box stays cold and unsealed). This is what makes
  *discard and start over* an act with an end rather than a way to brick a box, and `G-TRM-a` measures it
  every run rather than assuming it.
- `/v1/transparency` is `recordBacked`, so it is where the state is observed.
- `record_anchor` carries **no append-only trigger** (`services/knowledge/store.go`), so the cause is one
  `UPDATE` and needs no DDL; `record` itself does, so a statement against it drops and restores them.
- `.run/address` and `.run/token` are rewritten on every boot, so a restart is followed by a re-read of both.
- `services/knowledge` is importable, and is used for exactly two things: seeding a real record through the
  product's own writer, and §4.1's attribution. Never for a verdict about the state.

The arms may **not** assume: which words either channel uses; whether a terminality claim is made at all;
which surfaces are refused or for how long (§2); that the members constructed in §3 are all the members there
could ever be (§8.3); or that the act this unit drives is the only way back there is (§8.4).

---

## §7 THE ARMS

### §7.1 THE CHANNEL IS OBTAINED BY DIFFERENCE

Inherited from `record-fault-destructive-route` §7.1, which is where it was authored and first measured:
**the fault channel is the set of lines the FAULTING box printed that a HEALTHY box did not.** Two boots, one
variable, normalised (the log's timestamp, the box's directory, the repo root, and every digit run collapsed),
compared as sets. It assumes **no wording at all**, which is why it is admissible where
`gates/record-fault-retraction` §8.5's two candidate narrowings were both refused.

**IT CARRIES ITS OWN BOTH-HALVES CONTROL, and without them it is grading noise:**

- **healthy vs healthy must be EMPTY.** If two healthy boots differ after normalisation, the normalisation
  does not collapse the volatile parts and every differential below carries junk — INCONCLUSIVE, not a red.
- **faulting vs healthy must be NON-EMPTY.** If a box in a published fault state says nothing a healthy box
  does not, there is no channel to read — INCONCLUSIVE.

The 503 body needs none of this: it **is** the composed sentence.

### §7.2 `G-TRM-a` — THE INSTRUMENT: THE STATE IS NOT TERMINAL, AND THIS PACKAGE CAN SEE A STATE END

One member, on its own box, and **it drives the act whether or not any channel claims anything** — so that
something in the tree always performs a destructive act against a **FAULTING** box, which is
`REPORT-24REC-P14`'s HOLE 2, met.

1. **CONTROL** — the box in the state refuses: `/v1/transparency` ⇒ 503.
2. **NEGATIVE CONTROL** — **restart alone**, the record untouched ⇒ still 503, polled. So the 200 below is
   attributable to the discard and not to the boot (§5.4).
3. **THE ACT** — the appliance is stopped, the mission's stored content is discarded, the appliance is
   started again.
4. **THE COST IS REAL** — the record's rows, counted on the file, went from N to 0 (`docs/04` #3).
5. **THE STATE ENDED** — `/v1/transparency` ⇒ 200, polled, and it serves an empty history.

A red here is a statement about **the exam's own instrument** or about the appliance's cold-boot behaviour,
never about a sentence, and its failure message says which.

### §7.3 `G-TRM-b` — A PUBLISHED CLAIM OF TERMINALITY MUST BE TRUE

For each member of §3, on its own box: reach the state; assert the surface refuses (**503**, else the member
publishes no claim and the arm must not grade one); read both channels (§7.1), subtract the detector's own
sentence (§4.1), and scan each for a terminality claim. **For every channel that makes one**, perform the act
(§7.2 steps 3–5) and re-read the surface, polled.

**If the surface serves, the arm is RED**, and the failure quotes the channel, the phrase that matched, and
the measured cost — *the appliance told the operator it had nothing else to offer, and here is the act that
put the box back, and here is what it cost.*

If **no channel makes a claim**, the arm is **SILENT for that member** and says so (§2, §5.2): an appliance
that does not assert terminality has not lied about it, and this unit does not require it to speak.

CONTROLS: a healthy box serves 200; each member reaches 503; the member axis contains both a record the
appliance read and rejected and one it could not read; §7.1's two differential controls.

---

## §8 RECEPTACLE — findings against this unit

**Asked of the arms at authoring: *what would a defect look like that this cannot see?***

### §8.1 THE MEANS AXIS IS NOT GRADED, AND THIS UNIT MUST NEVER BE CITED FOR IT
§2. The arm discards the mission's stored content with its own hands, with the box stopped — an act an
operator with no terminal cannot perform today. A green here says nothing about an operator's reach and a red
here says nothing about it either. `24REC-P15` owns that axis and is open. ⚠️ **The composition — a box that
passes all three units while leaving an operator with no performable, effective route — is `REPORT-24REC-P14`
HOLE 1 and is still unowned.** This unit narrows it (a box may no longer *deny* the way back) without closing
it.

### §8.2 THE VOCABULARY'S MISS IS THIS UNIT'S FALSE GREEN
§4 states it: an appliance that claims terminality in words no phrase set holds reads as *this channel claims
nothing*, which is a pass. The list is broad to make that unlikely and cannot make it impossible — no
instrument this reviewer can defend enumerates future wordings. §4.1's attribution reduces the false REDs
without touching this direction, deliberately.

### §8.3 THE MEMBER AXIS IS A SAMPLE
Three members are constructed and both kinds are mechanically required to be present, but the states a
damaged file can be in are not enumerable. A member on which the act does **not** end the state would take
this arm green there while the claim stayed false elsewhere — which is why the arm grades **every** member
rather than one.

### §8.4 ⭐⭐ THE ACT AXIS IS A SAMPLE OF ONE, AND THAT MAKES THE GREEN AND THE RED ASYMMETRIC
The arm drives **one** way back: discard the mission's stored content, restart. The property is existential
in this axis, so **one witness is enough to make a published universal negative false** — the RED is sound.
**The GREEN is not the converse.** A green says *the act this unit knows about did not end the state on any
member where a claim was made*; it does **not** say no act would have. **This unit can prove the appliance's
claim FALSE and can never certify it TRUE**, and no later round may read a green here as *"there really is
nothing else"*.

### §8.5 A CLAIM MADE ONLY IN THE UI IS INVISIBLE HERE
Both channels graded are HTTP text and log text. `REPORT-24REC-P14` HOLE 5 is right and is inherited: whether
the SwiftUI recovery shell renders the whole 503 body, truncates it, or says something of its own is out of
this unit's reach and out of every gate's. A terminality claim composed by the UI would pass.

### §8.6 SILENCE PASSES, AND THAT IS A DELIBERATE REFUSAL OF THE STRONGER PROPERTY
Prover 123's fix shape asked for *every destructive act the appliance HAS that ends the state must be NAMED*.
This unit gates only the second half of that — *a channel asserting no such act exists is red if the arm can
drive one*. **The first half dictates a sentence shape** and `REVIEW-r80` refused that as a class. The
consequence is stated rather than hidden: **an appliance that deletes the false claim and says nothing at all
is GREEN here, and its operator is uninformed rather than misinformed.** Whether an appliance with no
terminal OWES its operator the way back is a `docs/00` §5 product question, it is adjacent to `24REC-Q1`, and
**it is unowned.**

### §8.7 THE ACT IS DRIVEN ONCE PER MEMBER, NOT ONCE PER CHANNEL
The act is the same act, so its effect is. The failure message lists **every** channel that made a claim, so
a fix that corrects one channel and leaves the other is still red at the site it left alone.
`REPORT-24REC-P13` HOLE 5 recorded this shape next door and was right, so it is stated here rather than
rediscovered.

### §8.8 THE ATTRIBUTION IS NEW, AND IT IS THIS UNIT'S SOFTEST INHERITED PART
§4.1 executes the product's verifier to learn which words are the detector's. If a future detector's sentence
were composed at boot from something a copy of the file cannot reproduce, the attribution silently fails to
find it — and the arm then grades the channel WHOLE, which is the safe direction, and logs that it did. The
failure mode is a false RED a reviewer reads, not a green. It is recorded here because it is a new idiom in
this arc and its first use is at `r93`, in two units at once.

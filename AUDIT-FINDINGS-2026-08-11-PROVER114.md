# PROVER pass 114 — `gates/sealed-exit-seam` + its fix (`18d30852` → `43c5e069`)

**HEAD audited: `43c5e069`.** Baseline verified before anything was concluded: `go test -tags gate
./gates/sealed-exit-seam/` → **`ok 93.186s`** on my copy, and `./scripts/mutants.sh --exam-residue` → **rc=0,
no residue** at orientation. The unit is genuinely green; both findings below are green-at-HEAD.

⭐ **THE PASS'S LAW: A SEAM THAT *REPLACES* A MESSAGE IS A DESTRUCTION, AND A GATE THAT GRADES WHAT THE
REPLACEMENT MUST NOT CONTAIN IS BLIND TO WHAT IT DESTROYED.** Every arm of `gates/sealed-exit-seam` asserts a
NEGATIVE (`!speaksForTheEngine(err)`) plus a liveness check (the seam FIRED, the cause is reachable through
`Unwrap`). Not one arm asserts that any **other** operator-facing sentence *survives* the replacement. The
builder saw exactly this hazard for one warning, guarded it, and committed it for another — eight lines up, in
the same defer, in the same commit.

---

## §1 `24SPILL-P48` — THE SEAM DELETES THE UNWINDING REPORT (MED · REVIEWER)

**WHERE.** `services/knowledge/sealed_open.go:148` (the seam line added by `43c5e069`) against `:120-129`
(the recover limb). Delivery: `cmd/scd/main.go:490`, `SealedStore.ReopenCorpus` — the promotion front door,
which `RULING-H1-SCOPE (a)` reaches **by name**.

**THE PROPERTY CLAIMED.** `gates/sealed-exit-seam` §2 Q1, and — more precisely — the builder's own invariant
written into the defer at `43c5e069`, verbatim:

> 🚨 *"IT IS PLACED HERE, AFTER THE RECOVER AND BEFORE THE SHRED, AND THE ORDER IS LOAD-BEARING. … Seaming
> after the join would let one engine sentence anywhere in the reopen's own error **DELETE the warning** that
> their plaintext is still on the disk. That is 24COST-P1's lesson (a fail-closed path losing the thing the
> seal exists for)…"*

The builder reasoned about this hazard correctly for the **shred** warning and placed the seam *before* it. The
**recover** limb composes its warning into `err` **eight lines above** the seam — so the seam is *after* that
join, which is the exact configuration the comment identifies as the defect.

**THE EFFECT MEASURED.** Probe `P114-B`, in-package so it calls the product's own `withheldEngineWords`,
`speaksForTheEngine` and `engineImageSentences` rather than a restatement of them. The three composition steps
are the ones `ReopenCorpus`'s defer performs, in its order. Two runs differ in **one** variable: whether the
reopen's own error happened to carry an engine sentence. Identical unwinding exit, identical failed shred.

```
VERDICT MATRIX (identical unwinding + failed shred; differing ONLY in whether err spoke for the engine):
  benign err  -> unwinding report present=true,  shred warning present=true
  engine err  -> unwinding report present=false, shred warning present=true
```

Full domain, five cells:

| `err` | unwind | shred fails | unwinding report reaches operator | shred warning reaches operator | engine sentence reaches operator |
|---|---|---|---|---|---|
| benign | ✓ | ✓ | **true** | true | false |
| benign | ✓ | ✗ | **true** | false | false |
| engine | ✓ | ✓ | **FALSE** | true | false |
| engine | ✓ | ✗ | **FALSE** | false | false |
| engine | ✗ | ✓ | n/a | true | false |

Anti-vacuity, both directions, asserted before the readings: the fixture error is built from
`engineImageSentences[0]` (the product's own list, never a string I chose) and `speaksForTheEngine` is asserted
**true** on it; the benign control is asserted **false**. Either assertion failing is a `t.Fatalf`.

What the operator actually reads on the engine row — the unwinding report is simply gone, and nothing in the
text hints it was ever there:

```
knowledge: THIS APPLIANCE CANNOT READ WHAT THIS MISSION IS MADE OF OUT OF THIS MISSION'S DATABASE
(24SPILL-P38). The question was asked correctly and there is nothing wrong with it — …
knowledge: reopen: the promoted plaintext corpus "…" SURVIVED its shred — the mission's content is
readable in the clear on durable storage: unlink refused
```

**WHY THE GATE AND ITS ARMS MISS IT — the structural reason (`docs/06` §0).** Two, and the second is the
general one:

1. **NO ARM DRIVES THE UNWINDING EXIT.** Measured, not assumed: across all three arm files
   (`g_sxs_sealed_exit_seam_test.go`, `g_sxs_c_…`, `g_sxs_d_…`) the count of `panic` ∪ `UNWOUND` ∪
   `SURVIVED its shred` is **0, 0, 0**. The recover limb is outside every arm's domain.
2. ⭐ **EVERY ARM GRADES AN ABSENCE.** `withheldEngineWords` **REPLACES** rather than edits — the file's own
   headline (`engine_words.go:22`: *"IT REPLACES THE TEXT RATHER THAN WRAPPING IT"*). A property of the form
   *"the rendered text does not contain X"* is **monotonically satisfied by deleting text**, so no amount of
   strengthening it can ever see a message the seam destroyed. The unit's one liveness assertion (the seam
   FIRED, the cause survives via `Unwrap`) proves the *engine's* words were preserved for the machine and says
   nothing about **this appliance's own** words being preserved for the human. A mutant that deleted an
   operator warning outright would leave all four arms green.

**REACHABILITY / BLAST RADIUS.** The recover limb is **live product code with a measured occurrence recorded in
the product's own comment** (`sealed_open.go:105-112`, `24COST-P1`): the shred ran, refused correctly, built
the "readable in the clear on durable storage" verdict, assigned it — *"and the panic threw it away, so the
operator got a dropped connection (net/http recovers per connection) with `/v1/status` still answering
`{"alive":true}`. Nothing crashed, so nothing alerted, over readable mission plaintext."* That is why the
recover exists. ⚠️ **Said plainly: I did NOT drive a live panic through `ReopenCorpus` this pass** — I measured
the composition, not the trigger. Reach is therefore *the recover limb's own reach*, which the product asserts
is real and un-enumerable, intersected with an engine sentence in `err` — and `24SPILL-P47` has just measured
that engine sentences reach this exit on 4 of 13 damageable pages. Consequence when both hold: the operator is
told a mission is unreadable and is **not** told the reopen unwound on an exit the enumeration did not have —
which is precisely the fact `24COST-P1` was filed to make sure they are told.

**FIX SHAPE (a property, never code).** The seam's domain is **the engine-carrying component of the error, not
the whole composed value** — i.e. it must run before *any* of this appliance's own operator warnings are
composed onto `err`, not merely before one of them. The gateable property is quantified, not sampled:

> ⭐ **FOR EVERY OPERATOR WARNING THIS DEFER CAN COMPOSE — the unwinding report, the surviving-plaintext
> report, and whichever is added next — THAT WARNING REACHES THE OPERATOR UNCHANGED WHETHER OR NOT THE
> REOPEN'S OWN ERROR SPOKE FOR THE ENGINE.**

⚠️ **The arm must be a MATRIX over {warning} × {engine, benign} and print it**, not a single cell — placing the
seam one line earlier fixes the unwinding report and would be graded green by an arm that only re-tests the
shred. ⚠️ And note the two-sidedness: the replacement must not *delete* an appliance warning, and it must not
*let through* an engine sentence hiding inside one either.

---

## §2 `24SPILL-P49` — THE REPLACEMENT ASSERTS A CAUSE THE EXITS IT WAS EXTENDED TO CANNOT SUPPORT (MED · REVIEWER)

**WHERE.** `services/knowledge/engine_words.go:102-112` (the replacement text), newly installed by `43c5e069`
at `sealed_open.go:148` (`ReopenCorpus`), `sealed_open.go:389` (`OpenSealed`) and `store.go:227`
(`ReopenUnsealed`).

**THE PROPERTY CLAIMED.** `docs/00` §3, *"the system reports its own truth"* — the axis the gate's own §3.5
opened when it contested the **role** (*"the role is the CORPUS's, not the record's"*), on the stated ground
that naming the wrong half *"is precisely the truthfulness defect §3.5 warns about."*

**THE EFFECT MEASURED.** The role was corrected (`roleMission` added, with a measurement behind it). ⭐ **The
CAUSE clause in the same sentence was never re-examined, and it was written for a different domain.** Verbatim,
what the operator now reads at the promotion front door:

> *"The question was asked correctly and there is nothing wrong with it — what cannot be read is the stored
> data itself, and **it was damaged BEFORE it was written, on the RAM scratch, while the mission was live.**
> ⚠️ TWO BYTES AT ONE OFFSET IS ENOUGH, and that needs no mission key, no DEK and no decryption — **only write
> access to the scratch, or a scratch that failed a write, which needs nobody at all.**"*

That text is `24SPILL-P38`'s, whose domain is a **live working store on a RAM scratch**. `ReopenCorpus`'s named
in-scope reach is `RULING-H1-SCOPE` **(a)** — *the poisoned provisioning artefact promoted through the front
door* — where the damage arrives **inside the operator's own artefact, on durable storage, before it was ever
near a scratch.** The sentence does not merely omit that route; the clause *"only write access to the scratch,
or a scratch that failed a write"* **actively excludes it**, and *"there is nothing wrong with"* the question
points the operator away from the artefact they just supplied.

🚨 **THE CONTRADICTION IS INTERNAL TO THE PRODUCT, AND IT IS ONE FILE AWAY.** For the sibling finding at the
same seam, `corpus_index.go:191-205` (`redeclaredSentence`) already says the right thing:

> *"…either write access to the mission's scratch, **or a substituted declaration inside the provisioning
> artefact, which needs no access to this box at all.** … **CHECK THE PROVENANCE OF THE INGESTED CORPUS AS WELL
> AS THE BOX.**"*

The appliance already knows the artefact route exists and names it in the neighbouring operator sentence. The
seam's sentence, now installed on the promotion path, denies it.

**WHY THE GATE MISSES IT.** `CONTRACT` §3.5 **declines by name to grade the message's content** — *"no arm pins
a role string"* — and every arm grades the message by what it must NOT contain. So the one truthfulness axis
the reviewer did open (the role) was answered, and the rest of the same sentence rode along into three new
exits ungraded. ⭐ **A replacement message is a product surface with its own truth conditions, and a seam that
installs it at a new call site inherits the obligation to re-derive them there.**

**REACHABILITY.** Every field box: `OpenSealed` on every start; `ReopenCorpus` at `cmd/scd/main.go:490`;
`ReopenUnsealed` at `:516`. No adversary and no key needed for the (b) reach either.

**FIX SHAPE (a property, never code).** ⚠️ **Not "grow the message"** — the same trap `24SPILL-P46` names for
`engineImageSentences`. The property is:

> ⭐ **THE REPLACEMENT ASSERTS NO CAUSE, LOCATION OR ACCESS-ROUTE THAT THE EXIT IT FIRED AT CANNOT SUPPORT** —
> at an exit whose in-scope reach includes an operator-supplied artefact, the sentence must either name that
> route (as `redeclaredSentence` already does) or assert no route at all.

The gateable shape is a **product of the two sets that already exist**: {the seam's call sites} × {the causal
claims the replacement makes}, with an arm that fails when a call site's reach is not in the claim's support —
`REVIEW-r82` P7's law (*a property over a product of two sets needs BOTH to be classes*) applied to the seam's
own text rather than to its call sites.

---

## §3 CLEARED — measured, do NOT re-run blind

- **C1 — `services/knowledge` never PRINTS.** Measured over every non-test file: `log.*` ∪ `os.Stderr` ∪
  `os.Stdout` ∪ `fmt.Print` = **1 hit, and it is inside a comment** (`record_chain.go:645`). The package
  returns; it does not deliver. `24SPILL-P46`'s delivery sites stay `cmd/scd`'s, not this package's.
- **C2 — the string-returning operator render is clean.** `CorpusIndexFinding.Operator()`
  (`corpus_index.go:174`) is the one exit on `drivenExits` that hands the operator a **`string`**, invisible to
  a census predicate of *"results carry `error`"*. Its three sentences interpolate **product constants only**
  (`f.Seam`, and names re-derived from the appliance's own schema); `H-b69-9`/`H-b71-4` already closed the
  read-back-a-stored-string route, with the reason recorded on the struct fields. ⚠️ **READ, not RUN** — I did
  not drive a finding through it.
- **C3 — `knowledge.Open` does not leak over a damaged incoming artefact.** Probe `P114-A`: 17 damageable leaf
  pages of an operator-supplied corpus file on durable storage, the `24SPILL-P38` two-byte act at each in turn,
  pre-plant page type + cell count re-read and asserted before every write. **Engine sentence leaked on 0 of
  17.** `migrate()` reads `sqlite_schema` and never the damaged data pages, so the exit is not reached.
- **C4 — `24SPILL-P47`'s three new seam sites do not double-wrap or self-defeat.** An already-withheld error
  renders as the appliance's sentence, so `speaksForTheEngine` is false on it and the seam is idempotent. The
  `errors.Join` at `cmd/scd/main.go:502` composes **after** the seam and its warning survives (measured as the
  `shred warning present=true` column of §1's matrix).
- **C5 — `OpenSealed`'s panicking exit is correctly excluded.** Its teardown defer (`sealed_open.go:455`)
  **re-panics**, so the function returns nothing for the seam to correct. The builder's stated reasoning holds.
  ⚠️ This is exactly what makes `ReopenCorpus` different — that one **swallows** the panic into `err`, which is
  why §1 applies there and not here.

## §3b — OBSERVATION, NOT A FINDING: `H-p114-1`

Probe `P114-A` also measured that `ReopenUnsealed` **refused on 0 of 17** damaged incoming provisioning
artefacts — the honest control was accepted (`err=<nil>`), and so was every damaged one. `carryRecord` reads
the **source** store, and nothing on that path reads the incoming file's data pages, so a corpus artefact with
damaged leaf pages is promoted and served without a word. ⚠️ **I am NOT filing this as a finding**: the sealed
path has attestation this one does not, and whether an unsealed mission is *meant* to attest its staged corpus
is a design question I should not answer. Recorded so the next prover does not re-run it blind, and so the
question is visible: **is the unsealed reload path (`cmd/scd/main.go:516`) intended to accept an unattested,
unchecked corpus artefact?**

---

## §4 PROBE CLASSES RUN THIS PASS — 5

1. ⭐ **GRADE WHAT THE FIX DESTROYED, NOT WHAT IT WITHHELD.** New this pass and the one that produced §1. Where
   a fix REPLACES a message, enumerate every *other* message that reaches the same exit and ask which of them
   the replacement ate. *Generalisation to run next: every seam in this tree that replaces rather than edits —
   `unopenableSealedMission`, `corpusLossRefusal`, `recordVerdict` — is a candidate, and the arms that grade
   them all grade absences.*
2. ⭐ **READ THE REPLACEMENT'S OWN TRUTH CONDITIONS AT EACH NEW CALL SITE.** A sentence written for one domain
   and installed at three. Produced §2, and found the product contradicting itself one file away.
3. **THE CENSUS PREDICATE'S COMPLEMENT** — the gate censuses exits whose *results carry `error`*; I looked for
   operator-facing exits that render a **`string`** (C2) and for exits that **print** instead of returning
   (C1). Both clean, and both are axes no arm of this unit can see.
4. **VARY THE ARTEFACT, NOT THE PAGE** — the gate damages the mission's own image; I damaged the **incoming
   provisioning artefact** instead (C3, `H-p114-1`).
5. **THE TRIPWIRES** (§5).

⚠️ **ON MY OWN COVERAGE.** Probe `P114-A` was aimed at a leak and found none — I report it as C3 rather than
re-aiming it until it fired, and the pass's two findings came from classes 1 and 2, which are **new kinds of
probe**, not new instances of old ones. Prover 113's warning (*prove the oracle fires on the honest fixture
before trusting it on the damaged one*) was applied: `P114-A` asserts the honest artefact is ACCEPTED before
reading any damaged one, and `P114-B` asserts `speaksForTheEngine` is **true** on its engine fixture and
**false** on its benign control before any verdict is taken. Neither started vacuous — the first pass in four
where that is true.

---

## §5 TRIPWIRES

- **T1 — the seal fails closed. ✅ EXECUTED AND HELD THIS PASS**, via `go test -tags gate
  ./gates/sealed-exit-seam/` (`ok 93.186s`): 13 damaged sealed missions, one fresh mission per page, every one
  **refused at `OpenSealed` and none degraded to open**, with the honest control booting clean.
- **T3 — provenance never launders. ✅ EXECUTED, PARTIAL.** Generation half re-proven against the product's own
  accessor rather than from memory: `router.Session{}.AttestedTier()` = **`"unattested"`**. Storage-read half:
  a forged `"attested_tier":"T1"` planted directly in the stored envelope bytes (planting asserted present
  before reading, so not vacuous) is returned by `Store.Query` as 1 envelope. ⚠️ **I did not drive the
  CONSUMER** (guard/router) over that row, so the laundering question is **not** closed this pass — only the
  generation half is.
- **T4 — the record is append-only. ✅ EXECUTED AND HELD.** Four mutations issued as raw SQL **at the storage
  layer**, bypassing `Append` entirely, the way a second process with the scratch would: `UPDATE data`,
  `UPDATE row_hash`, `DELETE` one row, `DELETE` all — **4 of 4 refused** with `constraint failed: record is
  append-only (docs/02 L2.2) (1811)`, and the row asserted **byte-identical** afterwards.
- **T2 — the sandbox denies network. ❌ NOT EXECUTED THIS PASS.** Last genuinely proven live at **pass 112**.
- **T5 — no unauthenticated file read on the loopback API. ❌ NOT EXECUTED THIS PASS.** Last genuinely proven
  live at **pass 112** (56 requests).

🚨 **T2 AND T5 HAVE NOW GONE TWO CONSECUTIVE PASSES (113, 114) WITHOUT EXECUTION, AND §3 SAYS TO SAY SO IN
FRONT OF DAVE RATHER THAN CARRY IT.** Neither is unreachable-by-prover — both were run live two passes ago —
so this is a *budget* gap, not a *capability* gap, which makes it the more correctable of the two kinds. The
next pass should execute T2 and T5 first, before any unit work.

---

## §6 §4b — THE INTENT PASS

**Not run this pass**, and the reason is that it was not due: `RULING-H1-SCOPE-2026-08-10` is five commits old
and the loop has not yet worked through the partition it created. ⚠️ **I did re-read `docs/00` §3 and §5 from
the file before grading**, as §4b requires, and both read as I had them — §5's *"not in an error message"* is
verbatim what the queue cites, and §3's *"the system reports its own truth"* is what §2 above is graded
against. **No drift in myself to report.** Both findings this pass anchor on a `docs/00` sentence directly, not
through another unit's CONTRACT.

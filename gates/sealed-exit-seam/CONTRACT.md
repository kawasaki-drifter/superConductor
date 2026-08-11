# `gates/sealed-exit-seam` — THE SEAM'S CLASS IS EVERY OPERATOR-FACING EXIT OF THE PACKAGE, AND THE DAMAGE CLASS IS A PROPERTY OF THE FIXTURE'S SCHEMA

**Reviewer-authored, gate first, before the fix exists.** `OPEN-FINDINGS` **`24SPILL-P47`** (MED, prover pass
113, REVIEWER lane) **merged with `H-b82-4`**, whose scope P47 widens — the head of the reviewer queue
published at `REVIEW-r82-accept-engine-words-seam.md` §6.

**The product sentence being enforced is `docs/00` §5, verbatim:** *"no terminal, ever. Not in the recovery UI,
**not in an error message**, not as a stack trace leaking through a failure path."* The in-scope reaches are
**both** the ones `RULING-H1-SCOPE-2026-08-10.md` names: **(a)** the poisoned provisioning artefact promoted
through the front door, and **(b)** an availability failure reachable with **no adversary, no live box, no
key** — bit rot or a partial write, met later by an ordinary boot.

⭐ **THE HEADLINE, AND IT IS MEASURED:** `knowledge.OpenSealed` — **the boot every field box takes on every
start** — hands the operator

```
knowledge: sealed store "/var/folders/…/store.db": knowledge: the search index "corpus_fts" …
rebuilding it from the attested corpus failed: database disk image is malformed (11) (24SPILL-P30)
```

via `corpus_index.go:342` (`fts5Rebuild`) composed at `seal_corpus.go:412` (`corpusIndexSeamOpen`). **2 of 14
damageable leaf pages**, one fresh sealed mission each, the two-byte `24SPILL-P38` act planted on the **live**
scratch, sealed by the product's own `Close`, re-booted. Control: no plant ⇒ `Close=<nil> boot=<nil>`.
🚨 **`gates/engine-words-seam` is `ok` at HEAD with it live**, and so is every other unit in this family.

---

## §1 Why this is a NEW UNIT and not an arm added to `gates/engine-words-seam`

`gates/engine-words-seam` is **frozen and accepted** (r82, five mutants, 5/5 RED). Its **§5 scopes this ground
out BY NAME**:

> 🚨 *"**WHETHER THE SEAM IS COMPLETE ACROSS THE PACKAGE.** P3 censuses `*knowledge.Store`'s exported methods.
> It does not census `*SealedStore`, `knowledge.Open`/`OpenSealed`'s own returns beyond the one call each arm
> makes, or any exported function elsewhere in the package. … **Named because it will not fall out of these
> arms.**"*

**It did not fall out of them.** Widening that contract's wording to swallow P47 is the move its own §1
forbids and the move its change-log 1 (i) refused against `gates/seal-readback` — *"widening a frozen
contract's wording to swallow a new finding is how an accepted unit's mutants go vacuous."* The complement is
stated here; `gates/engine-words-seam` stays exactly as it is, and its §5 becomes a **hand-off that was
honoured** rather than a hole that was papered over.

⭐ **AND THE COMPLEMENT IS NOT "ONE MORE METHOD". IT IS TWO AXES AT NINETY DEGREES TO EACH OTHER.**

1. **THE EXIT AXIS.** `withheldEngineWords` has **eight call sites and none of them is in `sealed_open.go`**
   (measured, prover 113). `*knowledge.Store`'s exported method set is a **class in the method axis of ONE
   TYPE and a sample of the PACKAGE**. `OpenSealed` is not a method of `*Store`; neither is `ReopenCorpus`;
   neither is `RepairMissionCommitment`, which is an operator verb (`cmd/scd/repair.go:147`).
2. ⭐ **THE SCHEMA AXIS, AND THIS ONE IS NEW.** `G-EWS-d` was added at acceptance *specifically* to make the
   damage **site** a class, and its `damageablePages` is honestly *"a property of the image and never of the
   product"*. **But a page only exists because a table put it there.** So the enumeration is a class over the
   image and **A SAMPLE OVER THE SCHEMA**, and no arm can tell the difference, because *a fixture with no
   search index has no fts5 pages to be enumerated.*

🚨 **THE SECOND IS MEASURED ON BOTH PARTIES' OWN EVIDENCE, NOT ARGUED.**

| the evidence | what its fixture contains | what it therefore concluded |
|---|---|---|
| `gates/engine-words-seam` `G-EWS-d` | the RECORD. `newBox`+`buildHonestRecord` open a bare `knowledge.Open` store — **24 damageable pages, not one of them an fts5 page** | 24 pages × every `*Store` method: clean. `corpus_index.go:342` is **unreachable from every arm** |
| the builder's `H-b82-4` census, `services/knowledge/zz_p43_sealed_class_probe_test.go` @ `9918f63a` | **ZERO occurrences of `corpus_chunk`, ZERO of `corpus_fts`** (counted) — a record-only mission | 28 pages × every exported entry point ⇒ *"the leak set is EXACTLY `{ReopenCorpus}`"*, **the boot clean on all 28** |

⭐ **SO `H-b82-4` IS RECORDED AS ONE CALL SITE AND IT IS AT LEAST TWO — AND THE SECOND, `OpenSealed`, HAS THE
WIDER REACH.** A gate frozen over either fixture would grade the class and measure a sample of it, which is
the defect this whole family exists to catch, arriving for the third time in a third axis.

---

## §2 The property, in halves that must all hold

**Q1 — NO OPERATOR-FACING EXIT OF `services/knowledge` HANDS THE OPERATOR THE ENGINE'S OWN SENTENCE, AND
`OpenSealed` IS ONE OF THEM.** Over a sealed mission whose working image carries the `24SPILL-P38` act, every
error rendered by every exit renders in **this appliance's** words. `24SPILL-P47`; `docs/00` §5. ⚠️ **The
seam exists and is correct** (`engine_words.go`) — ⭐ **what is missing is a CALL SITE, not a statement**, and
⚠️ **the sentence is already ON `engineImageSentences`** (this is the CALL-SITE axis, not `24SPILL-P46`'s
SENTENCE axis), which is why no arm here greps for a list and no arm here asks the list to grow.

**Q2 — AND THE EXIT SET IS CENSUSED MECHANICALLY OVER THE WHOLE PACKAGE, NOT OVER ONE TYPE.** The arm parses
`services/knowledge`'s non-test sources and takes **every exported function and every method on an exported
type whose results carry `error` or `[]error`** — package-level functions included, which no reflection over
`*Store` can see. Each must be **driven** by this unit or be in a **declared, reasoned** exclusion set. **A
new exported error-returning exit added to the package reds this arm until someone decides which it is.**
That is the intended cost, and it is `gates/engine-words-seam` §2 P3's law applied to the population that
law's own arm could not reach.

**Q3 — AND THE FIXTURE'S SCHEMA IS A QUANTIFIED AXIS IN ITS OWN RIGHT. ⭐ THIS IS `24SPILL-P47`'s LAW AND THE
REASON THIS UNIT EXISTS RATHER THAN A SIXTH `G-EWS` ARM.** The damage class is enumerated over an image, and
the image's pages are put there by **tables**. So the arm censuses the **schema**: every table in the honest
mission's `sqlite_master` with a b-tree of its own must either **contribute at least one page to the damage
class** or be **declared, with the reason it cannot**. Page→table attribution is `dbstat` (measured available
under this module's driver, `modernc.org/sqlite v1.54.0`), not inference.

⭐ **AND THERE IS A FLOOR UNDERNEATH THE CENSUS, BECAUSE A CENSUS OVER AN EMPTY SCHEMA IS VACUOUS.** The
fixture must be a **mission**: the damage class must contain at least one page of the **record**, at least one
of the **corpus**, and at least one of the **search index**. ⚠️ **This is the assertion that reds if this
unit's fixture is ever built the way both existing pieces of evidence were built** — record-only, with
`corpus_index.go` structurally unreachable and every arm green over it.

**Q4 — AND THE DAMAGE SITE IS A CLASS, DRIVEN THROUGH THE PRODUCT'S OWN SEALED ROUTE.** Every damageable leaf
page of the honest mission's working image is planted, **one fresh sealed mission per page**, on the **LIVE**
scratch, sealed by the product's own `Close`, and met on the **next boot** by `OpenSealed` and then by every
exit that boot makes reachable. ⚠️ **This is not a model of the delivery.** `cmd/scd`'s boot is
`OpenSealed`'s caller and `main.go:210` renders what it returns.

**Q5 — AND THE SEAM MUST HAVE FIRED, WITH THE CAUSE STILL REACHABLE.** Across the sweep at least one refusal
must render *without* the engine's sentence while the engine's sentence is still reachable through
`errors.Unwrap`. `gates/engine-words-seam` §2 P8, carried here deliberately: **two distinct defects red it and
the arm says which** — a fixture in which the seam never fired (so *"nothing rendered the engine's words"* was
measured over a run with no engine words in it — `g-img-b`'s shape, which this family has paid for twice), and
a seam that fired and **discarded** the cause. ⚠️ **It pins no product string.**

**Q6 — AND IT IS NOT A BLANKET AT THE BOOT. THIS IS THE HALF THAT MAKES Q1 MEAN ANYTHING.** A boot that
answered every unopenable mission with one paragraph would satisfy Q1 by making the box unable to say
anything — `engine_words.go`'s own stated rule, and `24SPILL-P46`'s row names it *"the binding constraint"*.
Three **structurally different** refusals of `OpenSealed` — no artefact at all, an artefact whose commitment
is missing, and an artefact whose image is damaged — must come back as three **different** non-empty
sentences. ⚠️ **ASSERTED AS DISTINCTNESS, NEVER AS A STRING.** No arm here pins a product message; a blanket
is observable as **collapse**, which distinctness catches and a substring does not, and pinning wording would
be `docs/04` #3 and would rot on the next rephrase.

**Q7 — AND AT EACH EXIT THE SEAM COVERS EVERY PATH OUT OF IT, NOT THE ONE THE ACT HAPPENS TO TAKE.
🚨 ADDED AT ACCEPTANCE, AND IT IS THE ONE HOLE THE MUTANT PASS FOUND (§8 change log 2 — the reason is a
measurement).** Every function of `services/knowledge` that calls the seam must cover its own control flow in
one of exactly two shapes: **REGISTERED** — a `defer` at the function body's top level, registered *before*
every return the function can take (*"whatever exit this function takes"* is a sentence only a defer can say);
or **DELEGATED** — every return that hands back an error somebody *else* produced carries the seam itself,
which is what the eight pre-existing wrappers are. ⚠️ **A guard the function composed out of its own
arguments is not such a return** (`Store.Query`'s two bound checks name a caller's bad argument, read no
database, and have nothing to withhold) — and the classifier is required to make that distinction on a source
whose answer is written down before it is run on the product.

⭐ **WHY IT IS A SEPARATE HALF AND NOT AN ARGUMENT INSIDE Q1.** Q2's census is a genuine class in the **exit**
axis. The **return paths inside an exit** are a different axis, and this unit's fixture is a **sample of size
one** in it: `OpenSealed` has seven returns and all thirteen damaged pages leave through
`checkSealedMission`'s. **MEASURED — the builder's owed mutant (`CONTRACT` §6.4), applied to the tree at
`db2dfa30`: `G-SXS-a`, `-b`, `-c` and `-d` ALL GREEN, 82.570s.** The seam is still present, at a call site,
with the right role, replacing rather than wrapping, cause reachable — every census still counts it. What is
gone is the **quantifier**. `24COST-P1`'s law, one axis over: *a destruction enumerated per-exit is short by
whichever exit is added next.*

⚠️ **AND THIS HALF IS OBSERVED BY PARSING, WHICH IS STATED RATHER THAN DISGUISED. THE EFFECT HAS NO DOMAIN AT
THIS HEAD** — the other six returns of `OpenSealed` compose errors that are appliance-worded today
(`sealed_open.go:488` is `24SPILL-P36`'s own hand-installed replacement), so an arm that *drove* them would
assert nothing and look exactly as green (`H-b83-2`'s law). The property is **coverage of control flow**, and
a parser is the direct observation of control flow rather than a proxy for it: the arm enumerates every
return the function can take and asks which of them the seam is registered across. ⚠️ **What it does not
observe is that the seam FIRES — Q5 is that half, and neither is sufficient alone.**

---

## §3 The constraints on the fix's shape

1. ⭐ **THE SEAM ALREADY EXISTS AND MUST NOT BE FORKED, AND `engineImageSentences` MUST NOT SIMPLY GROW.**
   `withheldEngineWords` / `speaksForTheEngine` / `engineImageSentences` are one list and one replacement.
   `gates/engine-words-seam` §3.1 forbids the fork; **this finding does not need the list to change at all** —
   `database disk image is malformed` is already on it. **The defect is an absent call site.** Recorded so a
   fix that grows the list instead of seaming the exit is a recorded decision and not an accident.
2. 🚨 **AND IT REPLACES THE TEXT, IT DOES NOT WRAP IT.** `fmt.Errorf("%w")` and `errors.Join` compose the
   wrapped error's `Error()` into their own. **A wrapper is a longer message with the engine's words still in
   it.** Q1's arm observes the rendered text, so a wrapper reds it.
3. ⚠️ **AND `Unwrap` IS LOAD-BEARING.** Q5 requires the cause to stay reachable. An appliance that hides the
   engine's diagnosis from the operator **and throws it away** has not withheld it, it has lost it — and
   `docs/00` §3 requires the system to report its own truth to itself even when it does not print it.
4. ⚠️ **AND THE BOOT MUST STILL REFUSE.** An `OpenSealed` that **proceeds** over a working image whose search
   index cannot be rebuilt is strictly worse than one that leaks: it serves a mission whose citing path is
   unattested (`24SPILL-P30`, which is the finding this composition already carries by name). Q1's arm
   requires the boot to either open **cleanly** or refuse; a refusal that became a silent success is a fixture
   failure **and** a product failure, and the arm says which.
5. **AND THE ROLE IS THE CORPUS'S, NOT THE RECORD'S.** `withheldEngineWords` takes a role. The leak is in
   `corpus_index.go` and the operator's mission half is the **corpus**. **No arm pins the role string** —
   they are product constants and gating them would be a `docs/04` #3 name-check. Recorded because a fix that
   tells the operator the wrong half of their mission is unreadable is a truthfulness defect this unit would
   not see.

   🚨 **FALSIFIED BY THIS UNIT'S OWN ARM, AND THE ROW IS §8 change log 3.** This clause reasoned from prover
   113's single measured leak (`corpus_index.go`, at the boot) and generalised one page too far. `G-SXS-a`
   then measured **three** leaking exits on one fixture and **two of them leak through `carryRecord`** —
   *"knowledge: reopen (unsealed): carry record: carry record: read source anchor: …"* — which is the
   **RECORD**. All three exits read **both** halves of a mission, so either single-half role is a lie on the
   other half's page. The fix answered with a third role naming the **mission** and said so in the code;
   **that is the correct reading and this clause is the wrong one.** ⚠️ **No arm changes** — §3.5 correctly
   pins no role string and must not start. What is corrected is the instruction this clause gives the next
   author.
6. ⚠️ **AND `SealedStore.Close`'s EARLY RETURN IS NOT A LICENCE.** `sealed_open.go:547` returns before
   `detachScratch` when `Store.Close` errors. Prover 113 **CLEARED** that path as unreachable via a full
   scratch and it is not this unit's finding — but a fix that adds a new early return on the way to the seam
   would leave a mounted plaintext volume behind, which `24SPILL-P41` owns. Stated, not gated.

---

## §4 The fixture, and the traps it is built around

**The act is `24SPILL-P38`'s, verbatim in shape: TWO BYTES.** A `write(2)` at one file offset inflating one
b-tree leaf's cell count (leaf page type `0x0D`; cell count is the big-endian `uint16` at page offset 3; set
to `pageSize/2`). **No mission key, no DEK, no decryption, no SQL, no `sqlite3` binary** — the availability
reach, with no adversary in it.

⭐ **AND THE MISSION IS A MISSION, WHICH IS THE WHOLE POINT.** The corpus is staged into a file whose schema
`knowledge.Open` creates, chunks **and their fts5 rows** are inserted, and it is promoted through the
product's own `ReopenCorpus` — the **front door**, `RULING-H1-SCOPE` (a) by name. The record is written
through the product's own `Append`. **Q3's floor asserts all three families of table are in the damage class
before any verdict is taken**, because both existing pieces of evidence in this family were record-only and
both concluded the boot was clean.

⚠️ **A SEALED MISSION IS TWO ARTEFACTS, NOT ONE — AND THE FIXTURE FAILS LOUDLY IF IT COPIES ONE.** `store.db`
**and** the commitment published beside it. The builder paid for this at the r82 dry pass: a one-file copy
makes every boot refuse with `24SPILL-P27`'s half-restore message, *correctly*, and an arm that read that as
a product refusal would be measuring its own fixture. The per-page template is a **DIRECTORY**, and the copy
asserts it moved at least two files.

⚠️ **AND EVERY ITERATION ENDS IN `Zeroize`, NOT IN `Close` ALONE.** `SealedStore.Close` returns early when
`Store.Close` errors (`sealed_open.go:547`) and therefore never reaches `detachScratch`. An arm relying on
`Close` alone to tear down **leaks one mounted 64 MB RAM volume of mission plaintext per page**. Also paid for
by the builder, recorded here so it is not paid for again.

⚠️ **AND THE PLANT IS PROVEN, NEVER ASSUMED.** The page class is enumerated from a snapshot of the honest
working image, and at plant time the target page is re-read: it must still be a `0x0D` leaf whose cell count
is exactly the value the enumeration recorded. Anything else is a **fixture** failure and says so — a boot
that re-writes the image (`record_keyed`, the header change counter) must not be able to turn a stale offset
into a silent no-op plant.

⚠️ **AND THE BOX IS PROVEN WHOLE BEFORE IT IS TOUCHED.** The honest mission is booted, `VerifyRecord` `<nil>`,
the citing path answers, and the mission closes cleanly. An arm whose mission was already broken when it was
attacked reports a finding it inherited.

⚠️ **AND ONE HALF OF Q3's FLOOR IS WEAKER THAN IT LOOKS, MEASURED AT AUTHORING.** A mission provisioned with
**no corpus at all** still owns a `corpus_fts_data` page — an empty fts5 index writes one — so the
*search-index* clause of the floor is satisfied by a mission with nothing in it. It was the **corpus** clause
that caught the record-only control. The two clauses are therefore not redundant, and the third guard is the
fixture's own citing-path check (`Retrieve` must return chunks on the honest mission, asserted before any
verdict). ⚠️ **Deliberately NOT closed with a page-count threshold** — a fixture-scaled constant is `H-rbk-9`'s
defect, and this unit will not commit it to look stronger.

⚠️ **AND THE ENUMERATION'S DISCRIMINATOR IS THE IMAGE, NEVER THE PRODUCT.** A page set defined as *"the pages
the product leaked on"* is empty the day the fix lands and the arm passes **VACUOUSLY**. The predicate is
sqlite's own page format, and it is independent of every line the builder will write.

⚠️ **AND THE SEAL'S OWN REFUSAL IS EXPECTED, NOT A FAILURE.** `24SPILL-P38`'s certification refuses the
damaged image at `Close`, and `gates/seal-readback` §3.4 freezes the join order: the refusal is joined **after**
the ciphertext has landed, so the artefact exists to be booted. Prover 113 **CLEARED** that refusal as clean;
this unit asserts it anyway, because it is an exit of the package and Q2 is a census.

---

## §5 What these arms do NOT observe, named rather than discovered

- 🚨 **THE ABSOLUTE HOST PATH.** Both `24SPILL-P46` (C) and `24SPILL-P47` measured the leak carrying
  `/var/folders/…/store.db` **as well as** the engine's sentence, and `docs/00` §5 is about a terminal.
  **It is deliberately out of this unit and it wants its own row.** The reason is that it is a different
  property with a different fix shape — a path is *this appliance's* own words about *this appliance's* own
  filesystem, so no seam over `engineImageSentences` touches it, and gating it here would make Q1's arm red
  for a reason no filed finding asks the builder to fix. **A reviewer decision, recorded so it can be
  contested.**
- 🚨 **THE SENTENCE AXIS — `24SPILL-P46`.** This unit is the **CALL-SITE** axis. Every arm here uses the
  four-sentence list the product already holds, so a leak in sqlite's *other* words (`disk is full (13)`,
  `readonly database (1544)`, `unable to open database file (14)`) is invisible to every one of them **by
  construction**. P46 is the next row in the queue and it is not this one.
- ⚠️ **`cmd/scd`'s BOOT LOG.** P46 (C) measured the shipped binary's cold boot leaking, and P47's delivery is
  the same exit. **No arm here drives `cmd/scd`.** Q4 drives `knowledge.OpenSealed`, which is that log's
  source, and that is a **model of the last hop** — an honest one, since `main.go:210` renders what it gets,
  but a model. Named because it will not fall out of these arms.
- ⚠️ **EVERY DAMAGE SHAPE OTHER THAN THIS ONE.** The act is one two-byte cell-count inflation. A page the act
  cannot damage, a torn write, a bit flip in a payload rather than a header — same class, not driven here.
- ⚠️ **THE ROW AXIS OF THE SCHEMA CENSUS.** Q3 requires every table with rows to contribute a page. A table
  that is **empty** in this fixture contributes none, and its exclusion is declared rather than closed: the
  fixture is a class in the schema axis and a **sample in the row axis**, which is the same law one turn
  further down and is stated so the next author starts where this one stopped.
- ⚠️ **`CorpusIndexCustody`'s SILENCE.** It returns `(CorpusIndexFinding, bool)` and **no error**
  (`H-b82-6`, still open, BUILDER lane). It is driven and its `Operator()` rendering is read, but a defect it
  declines to report cannot be seen by any arm here, and a census cannot close that.

---

## §6 The obligations this contract puts on the builder's REPORT

1. **THE CALL SITES YOU ADDED, ENUMERATED, AND HOW YOU KNOW THAT IS ALL OF THEM.** Q2's census is a machine
   check over the package's exported error-returning exits and it is deliberately narrower than the claim
   (it cannot see an exit that leaks through a returned *value* rather than an error). State the method you
   used; if it was a grep, state the grep and what it cannot see.
2. **WHICH READ INSIDE THE BOOT YOU PUT ON THE SEAM.** `corpusIndexSeamOpen` (`seal_corpus.go:412`) and
   `corpusIndexSeamPromotion` (`sealed_open.go:263`) compose the *same* `fts5Rebuild` failure at two seams.
   If you seamed the **outermost** return of `OpenSealed` rather than the composition, say so — that is a
   legitimate shape and it is a different one, with different consequences for §3.5's role.
3. ⚠️ **AND WHETHER THE PROMOTION HALF CHANGED.** Prover 113 **CLEARED** the promotion as fail-closed (0 of 14
   damaged staging artefacts accepted) — **but its refusal carries the same sentence.** A fix that seams the
   boot and not `ReopenCorpus` leaves the front door leaking. The report should say which sites you took.
4. **AN OWED MUTANT** (`gates/corpus-index` §6.5's precedent, taken up three times since): name one defect
   these arms could not see, that you found while fixing this. **The best mutant of this unit will be the
   builder's** — the last two were.

---

## §7 Frozen signatures

Nothing new is introduced by this unit. What is **frozen** is the surface the arms bind to; drift in any of it
is a compile failure, which is red:

```go
// services/knowledge
func Open(path string) (*Store, error)
func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (*SealedStore, error)
func ReopenUnsealed(newCorpusPath string, old *Store) (*Store, error)
func RepairMissionCommitment(sealedPath string, dek []byte, scratchSizeMB int) (RepairOutcome, error)
func ShredCorpusFile(path string) error
func ShredStagingDir(dir string) error
func ShredOwnedRoot(dir string) error
func WorkingPlaintextGone(workPath string) (bool, error)
func (s *SealedStore) InstallAnchorKey(key []byte) error
func (s *SealedStore) ReopenCorpus(plaintextCorpusPath string) (served *Store, err error)
func (s *SealedStore) WorkingDir() string
func (s *SealedStore) Close() error
func (s *SealedStore) Zeroize() error
func (s *Store) InstallAnchorKey(key []byte) error
func (s *Store) Append(ctx context.Context, e envelope.Envelope) error
func (s *Store) Query(ctx context.Context, q Query) ([]envelope.Envelope, error)
func (s *Store) Retrieve(ctx context.Context, q RetrieveQuery) ([]Chunk, error)
func (s *Store) VerifyRecord(ctx context.Context) error
func (s *Store) CorpusIndexCustody() (CorpusIndexFinding, bool)
func (s *Store) Close() error
func (f CorpusIndexFinding) Operator() string
```

⚠️ **`SealedStore.Store` — the embedded/served `*Store` — is bound by every arm.** `gates/engine-words-seam`
G-EWS-c binds it too. A fix that moved the served store behind an accessor would break both units' arms, and
that is the compile-failure-is-red mechanism working, not a gate to weaken.

---

## §8 Change log

| # | date | what | why |
|---|---|---|---|
| 1 | 2026-08-11 | Unit authored, gate first, before the fix. `G-SXS-a`/`-b`/`-c`/`-d` frozen. | `OPEN-FINDINGS` `24SPILL-P47` (MED, prover pass 113, REVIEWER lane) merged with `H-b82-4`, head of `REVIEW-r82` §6's queue. **Four reviewer decisions recorded so they can be contested.** (i) ⭐ **A NEW UNIT, NOT AN ARM ON `gates/engine-words-seam`** — §1; that unit's §5 scopes this ground out **by name** and its own §1 forbids the widening. (ii) ⭐ **THE EXIT SET IS PARSED OVER THE PACKAGE, NOT REFLECTED OVER ONE TYPE** (§2 Q2) — reflection cannot see a package-level function, and `OpenSealed` is one. (iii) ⭐ **THE SCHEMA IS A QUANTIFIED AXIS WITH A FLOOR UNDER IT** (§2 Q3) — the census alone would pass over a record-only fixture whose schema is small *and complete*, which is exactly how both existing pieces of evidence concluded the boot was clean; the floor is what reds that. (iv) ⚠️ **THE ABSOLUTE HOST PATH IS OUT, AND SAID SO** (§5) — a different property with a different fix shape, and no filed finding asks the builder for it yet. |
| 2 | 2026-08-11 | ⭐ **`G-SXS-e` ADDED AT ACCEPTANCE, and §2 gains `Q7`.** `gates/sealed-exit-seam/g_sxs_e_the_paths_inside_an_exit_test.go`, with `mutants/g-sxs-e-the-seam-is-a-return-and-not-the-exit.sh`. | **The acceptance itself exposed the hole, which is the only condition under which a frozen unit may gain an arm** (`PROMPT-REVIEW` §4). The builder's owed mutant (`CONTRACT` §6.4, `REPORT-sealed-exit-seam-builder.md` §5) moves `OpenSealed`'s seam off the exit and onto the one return the act reaches — and **all four frozen arms are GREEN over it, measured twice: by the builder at `db2dfa30` (82.570s) and again at this acceptance.** ⭐ **THE EXITS ARE A CLASS AND THE RETURN PATHS INSIDE AN EXIT ARE A CLASS TOO**, and this unit's fixture is a sample of size one in the second axis. ⚠️ **Recorded as a reviewer decision with two contestable halves.** (i) **The instrument is a PARSER and the effect has no domain at this HEAD** — the other six returns of `OpenSealed` are appliance-worded today, so an arm that drove them would assert nothing (`H-b83-2`'s law); §2 Q7 says so rather than letting a structural check read as a driven one. (ii) **The classifier must pass a control whose answer is written down** — three covering shapes called covered and three defective shapes called uncovered — because a classifier that could not see a per-return seam would report this package clean in the same words a working one uses, which is `docs/04` #3 arriving inside the mechanism built to catch it. |
| 3 | 2026-08-11 | 🚨 **§3.5 IS CORRECTED IN PLACE: THE ROLE IS NOT THE CORPUS'S.** The clause stays (it correctly pins no role string); a `FALSIFIED` paragraph is appended naming what falsified it. | **Falsified by this unit's own `G-SXS-a`, and the builder was right to contest it.** §3.5 reasoned from prover 113's single measured leak and generalised one page too far: two of the three exits `G-SXS-a` measured leaking leak through `carryRecord`, which is the **record**, not the corpus. All three exits read **both** halves of a mission, so either single-half role is a lie on the other half's page — the truthfulness defect §3.5 itself warns about, spelled by §3.5. The fix's third role (`roleMission`) is the correct reading. **The builder asked for this row rather than editing the contract itself, which is the separation working**: `REPORT-sealed-exit-seam-builder.md` §8, *"the reviewer lands it; a builder's pen on that file is gate-writing."* **Nothing in any arm changes.** |
| 4 | 2026-08-11 (r96) | ⭐ **`RepairRecordAnchor` IS DRIVEN, not excluded.** `driveEveryExit` calls it on its own throwaway copy of the damaged working image, and it is named on `drivenExits`. **No arm, no assertion and no exclusion reason changes** — the census's population grew by one member and the sweep grew the reading that member owes. | **`G-SXS-b` WENT RED WHEN `24REC-P15`'s FIX SHIPPED (`REPORT-24REC-P15` HOLE 2), AND THAT IS THIS ARM WORKING — a new exported error-returning exit of `services/knowledge` joined the package's census the moment it existed, exactly as `mutants/g-sxs-b-a-new-exit-joins-the-package-unseamed.sh` says one would.** The builder handed it back rather than resolving it, correctly: the whole remediation is in `gates/`. ⭐ **DRIVE, NOT EXCLUDE, AND THE REASON IS THE EXIT'S OWN COMMENT:** `record_repair.go:91-96` says it is *"an EXPORTED, ERROR-RETURNING, OPERATOR-FACING exit … its return is rendered straight onto the operator's screen by `cmd/scd`'s dispatch"*, and its state of use is *precisely* one where the stored bytes did not come back. An exclusion would have been a reviewer decision that the loudest possible counter-example does not count. ⚠️ **The argument passed is the PLAINTEXT WORK IMAGE, never the sealed artefact** — the correction this arm already paid for on `knowledge.Open` (§4), and it is what `cmd/scd` hands the verb. **A change to a frozen accepted unit; recorded here and in `REVIEW-r96` §2, and the unit's five `G-SXS-a`/`-b` mutants are re-executed against the change rather than assumed to survive it.** |

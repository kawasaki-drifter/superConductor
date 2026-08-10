# `gates/engine-words-seam` — THE SEAM IS A CLASS OF CALL SITES, AND THE RECORD'S WRITER IS ON IT

**Reviewer-authored, gate first, before the fix exists.** `OPEN-FINDINGS` `24SPILL-P43` (MED, prover pass 110,
REVIEWER lane), the head of the reviewer queue published at `REVIEW-seal-readback-accept.md` §5.

**The product sentence being enforced is `docs/00` §5, verbatim:** *"no terminal, ever. Not in the recovery UI,
**not in an error message**, not as a stack trace leaking through a failure path."* The in-scope reach is the
one `RULING-H1-SCOPE-2026-08-10.md` names for the availability spine: **no adversary, no live box, no key** —
a scratch write that failed, or bit rot, met later by an ordinary operator verb.

---

## §1 Why this is a NEW UNIT and not an arm added to `gates/seal-readback`

`gates/seal-readback` is **frozen and accepted** (r80, nine mutants, 9/9 RED). Its `§2 P4` is written over
*"whichever reader found it"* and `G-RBK-d` drives five: the seal's own refusal, the boot, `Store.Retrieve`,
`Store.Query`, `Store.VerifyRecord`. **Widening a frozen contract's wording to swallow a new finding is how an
accepted unit's mutants go vacuous** — the decision recorded at that unit's change-log 1 (i), taken there
against `gates/seal-image` and taken here against `gates/seal-readback` for the same reason. The complement is
stated here; the original stays exactly as it is.

⭐ **AND THE COMPLEMENT IS NOT "ONE MORE READER". IT IS THE WRITER, AND IT IS THE SHAPE OF THE EVIDENCE.**
`Store.Append` is the record's **production writer** (`services/knowledge/store.go:383`), it is not on the
`withheldEngineWords` seam, and its delivery is `cmd/scd/main.go:133`–`:140`, which returns the error
**UNCHANGED** to the client on `/v1/ask`, `/v1/report` and `/v1/compute`. Measured by prover pass 110:

```
knowledge: refusing to append "p110" to the record: record anchor read: database disk image is malformed (11)
knowledge: refusing to append "p110" to the record: record tail: database disk image is malformed (11)
```

🚨 **AND THE RATE IS THE ARGUMENT, NOT THE COUNTER-ARGUMENT.** `record_anchor` is **one page and every
`Append` rewrites it**; the `record` tail page is the page **every `Append` inserts into**. The two leaking
sites are exactly the two pages in flight when a scratch write fails — which is this family's own
non-adversarial premise, not a corner of it.

⚠️ **AND THE NEW SEAL DOES NOT STAND BETWEEN THE OPERATOR AND THIS.** `Append` runs while the mission is
**LIVE**, hours before any `Close`. The whole-image certification `24SPILL-P38`'s fix installed refused
143/143 in prover pass 110's positive control and **is not on this path**.

---

## §2 The property, in halves that must all hold

**P1 — NO EXPORTED ENTRY POINT OF `*knowledge.Store` HANDS THE OPERATOR THE ENGINE'S OWN SENTENCE, AND
`Append` IS ONE OF THEM.** Over a mission whose record is damaged by the `24SPILL-P38` act, every error
returned by every exported entry point renders in **this appliance's** words. `24SPILL-P43` (P-a); `docs/00`
§5. The seam exists and is correct (`services/knowledge/engine_words.go`) — ⭐ **what is missing is a CALL
SITE, not a statement**, which is why no arm here greps for one.

**P2 — AND THE EVIDENCE IS A SWEEP OVER THE SITE CLASS, NOT A SAMPLE.** The damage is sited **twice, at two
different pages**: the page `record_anchor` lives on, and the `record` table's **tail** page. Each siting is
driven through the whole entry-point set. `24SPILL-P43` (P-c), stated there as the reason a gate may not be
written: 🚨 ***"a gate that merely adds `Append` to `G-RBK-d`'s five messages over the existing single payload
passes without fixing anything"*** — the two sites refuse through **different reads** (`record anchor read:`
at `record_chain.go:486`, `record tail:` at `:334`), and a fix that answers one leaves the other live.

⚠️ **THE TWO SITES ARE PROVEN DIFFERENT, NOT ASSUMED DIFFERENT.** The payload search below qualifies a page
for a site only when that site's read **refuses** *and the other site's read still **answers***. Without that
clause one page could satisfy both and the matrix would be one cell driven twice — which is `24SPILL-P43`'s
own defect reproduced inside the gate written for it.

**P3 — AND THE ENTRY-POINT SET IS CENSUSED MECHANICALLY, NOT LISTED BY HAND.** ⭐ **A SEAM IS A CLASS OF CALL
SITES AND A HAND-WRITTEN LIST IS A SAMPLE OF IT** — the law `24SPILL-P43` was filed for, and the law that
arrived one level down inside `gates/seal-readback` itself (that unit's change-log 2 (b): with `corpusExtent`
taken off the seam entirely, **all four arms stayed GREEN**). The arm reflects over `*knowledge.Store`'s
exported method set and fails if any method is neither driven nor in a **declared, reasoned** exclusion set.
**A method added to `Store` after this contract freezes reds this arm until someone decides which it is.**
That is the intended cost.

**P4 — AND `Append`'s OWN VERDICTS SURVIVE THE SEAM.** `errors.Is(err, knowledge.ErrRecordUnattested)` must
still hold over a record tampered behind the append-only surface. `24SPILL-P43` (P-b), and it says of itself:
⚠️ ***"that is the arm most likely to be missed."*** `cmd/scd/main.go:135` discriminates on exactly this
sentinel, and `24REC-P8`'s publication — the appliance's only in-flight tamper verdict — is **silently
disarmed** by a fix that wraps or replaces `Append`'s error without preserving `Unwrap`.

**P5 — AND IT IS NOT A BLANKET. THIS IS THE HALF THAT MAKES P1 MEAN ANYTHING.** A seam that replaced every
error with one paragraph would answer `docs/00` §5 by making the box unable to say anything at all —
`engine_words.go`'s own stated rule, gated here rather than trusted. Three **different** ordinary refusals —
an invalid envelope, a `Limit` the cap refuses, a tamper verdict — must come back with three **different**
non-empty sentences.

⚠️ **P5 IS ASSERTED AS DISTINCTNESS AND NOT AS A STRING.** No arm here pins a product message. A gate that
asserted *"the text still contains `refusing invalid envelope`"* would pin the fix's own wording and rot on
the next rephrase; a blanket is observable as **collapse**, which distinctness catches and a substring does
not.

**P6 — AND IT HOLDS THROUGH THE PRODUCT'S OWN SEALED ROUTE.** The same act, planted on a live mission's
scratch, sealed by the product's own `Close`, and met by `Append` on the **next boot** through `OpenSealed` —
the shape an appliance in the field is actually in. ⚠️ **The arms of P1–P5 drive `*Store` directly and that is
a MODEL of the delivery, not the delivery**; P6 is the arm that is not a model.

---

## §3 The constraints on the fix's shape

1. ⭐ **THE SEAM ALREADY EXISTS AND MUST NOT BE FORKED.** `withheldEngineWords` / `speaksForTheEngine` /
   `engineImageSentences` are one list and one replacement (`engine_words.go`, `seal_image.go:541`). A second
   list is a second thing to keep in step, and `engine_words.go`'s own comment is the argument: *"ONE list,
   shared with the classification `seal_image.go` already does, so a sentence added there is answered in both
   places by construction."* **No arm here checks this** — it is a constraint on shape, recorded so a fix that
   breaks it is a recorded decision rather than an accident.
2. 🚨 **AND IT REPLACES THE TEXT, IT DOES NOT WRAP IT.** `fmt.Errorf("%w")` and `errors.Join` both compose the
   wrapped error's `Error()` into their own. **A wrapper is a longer message with the engine's words still in
   it.** Already paid for once (`REPORT-seal-readback-builder.md`); P1's arm observes the rendered text, so a
   wrapper reds it.
3. ⚠️ **AND `Unwrap` IS LOAD-BEARING, IN BOTH DIRECTIONS.** P4 is the direction that costs: the cause must
   stay reachable by `errors.Is`. `engineWordsWithheld` already implements `Unwrap`; a fix that puts the seam
   **outside** `Append`'s sentinel wrapper, or that returns a bare `&engineWordsWithheld{}` in place of a
   verdict, disarms `cmd/scd/main.go:135`.
4. ⚠️ **AND THE WRITER MUST STILL REFUSE.** An `Append` that *proceeds* over an unreadable anchor or an
   unreadable tail is strictly worse than one that leaks — it mints an anchor over rows nothing attests
   (`24REC-P6`, `record_chain.go:424`-`:436`). P1's arm requires `Append` to return an error at both sites;
   silence there is a fixture failure **and** a product failure, and the arm says which.
5. **AND THE ROLE IS THE RECORD'S.** `withheldEngineWords` takes a role. `Append`, `Query` and `VerifyRecord`
   read *the record of what the box has done*; `Retrieve` reads *the corpus it was provisioned with*. **No arm
   pins the role string** — `roleRecord`/`roleCorpus` are product constants and gating them would be a
   `docs/04` #3 name-check. Recorded because a fix that tells the operator the wrong half of their mission is
   unreadable is a truthfulness defect this unit would not see.

---

## §4 The fixture, and the traps it is built around

**The act is `24SPILL-P38`'s, verbatim in shape: TWO BYTES.** A `write(2)` at one file offset inflating one
b-tree leaf's cell count (leaf page type `0x0D`; cell count is the big-endian `uint16` at page offset 3; set
to `pageSize/2`). No mission key, no DEK, no decryption, no SQL, no `sqlite3` binary.

⚠️ **THE PAGE IS SEARCHED FOR AND THEN PROVEN, NEVER GUESSED.** Carried forward from
`gates/seal-readback` §4, where it was measured by the **builder's** dry pass before any gate was written:
the first non-empty leaf gives an image that still reads out perfectly. Here the discriminator is stronger
than that unit's, because P2 needs two *different* pages:

| for site | this read must REFUSE with the engine's words | and this read must still ANSWER |
|---|---|---|
| `record_anchor` | `SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0` | `SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1` |
| `record` tail | `SELECT row_hash FROM record ORDER BY seq DESC LIMIT 1` | `SELECT count, tail_hash, mac FROM record_anchor WHERE id = 0` |

🚨 **AND THE HARM ORACLE IS A ROW READ AND NEVER A `count(*)`.** `SELECT count(*) FROM record` over the
corrupt image returns `<nil>` and the right number — it is answered off an index and never touches the damaged
leaf. Measured twice already (`gates/seal-readback` §4, `REPORT-frontier-dry-builder-72147b87` §3.2 trap 1).
The tail probe reads `row_hash`, a column that only exists in the table leaf, for exactly that reason.

⚠️ **AND THE DISCRIMINATOR IS RAW SQLITE, NOT THE PRODUCT.** A search whose qualifying condition were *"the
product leaked"* would find no payload once the product stops leaking, and the arm would pass **VACUOUSLY the
day the fix lands**. The engine's refusal of a specific read is the property the fixture needs and it is
independent of every line the builder will write.

⚠️ **AND THE BOX IS PROVEN WHOLE BEFORE IT IS TOUCHED.** Reopened, `VerifyRecord` `<nil>`, one honest `Append`
accepted, closed. An arm whose store was already broken when it was attacked reports a finding it inherited.

⚠️ **AND THE PLANT IS MADE WHILE THE STORE IS CLOSED, ON P1–P5.** A `pwrite` behind an open sqlite
connection's page cache is not a defined observation, and an arm built on one is flaky rather than wrong.
P6's arm plants on the **live** scratch, as `gates/seal-readback` does, and takes its verdict on the **next
boot** — where the reader is a fresh connection and the cache question does not arise.

---

## §5 What these arms do NOT observe, named rather than discovered

- 🚨 **WHETHER THE SEAM IS COMPLETE ACROSS THE PACKAGE.** P3 censuses `*knowledge.Store`'s exported methods.
  It does not census `*SealedStore`, `knowledge.Open`/`OpenSealed`'s own returns beyond the one call each arm
  makes, or any exported function elsewhere in the package. ⭐ *A fix at one site is a hypothesis about a
  class* — this contract narrows the class from *"one reader"* to *"`*Store`'s exported surface × two damage
  sites"* and that is still not *"every operator-facing exit"*. **Named because it will not fall out of these
  arms.**
- ⚠️ **EVERY OTHER DAMAGE SITE.** Two pages are driven. `corpus_chunk`'s pages, the FTS index, `record_time`,
  `record_keyed`, `corpus_chunk_source` and the schema page are the same class and are not driven here;
  `gates/seal-readback` `G-RBK-d` drives the corpus half through the boot, and `24REC-P3`'s custody is the
  anchor tables' detector.
- ⚠️ **`Store.Query`'s NON-ENGINE LEAK.** Prover pass 110 measured `illegal base64 data at input byte 408`
  (`encoding/base64`'s words, not sqlite's) on a content scramble and **deliberately did not file it**,
  leaving the scoping to the reviewer. **It is out of this unit** and stated so it is a decision: `docs/00` §5
  is about a terminal, and the four `engineImageSentences` are the list the product itself chose as the thing
  it will not say. Widening this unit to *"any dependency's words"* would make P5's distinctness half
  unsatisfiable by construction. **It wants its own row.**
- ⚠️ **THE PAIR PROBLEM.** `Store.Query` returns 57 of 60 rows **and** an error over this payload. What a
  caller should do with that pair is `gates/seal-readback` §5's standing residual and `H-r72-1`'s territory;
  no arm here asserts it.
- ⚠️ **THE LIVE HANDLE'S PAGE CACHE.** §4's last note. Whether a mission that is *already serving* meets the
  damage on the connection it is already holding is not observed by any arm, in either direction.

---

## §6 The obligations this contract puts on the builder's REPORT

1. **THE CALL SITES YOU ADDED, ENUMERATED, AND HOW YOU KNOW THAT IS ALL OF THEM.** P3's census is a machine
   check over `*Store`'s exported methods and it is deliberately narrower than the claim. State the method you
   used to find the class — and if it was a grep, state the grep and what it cannot see.
2. **P4, MEASURED AND NOT REASONED.** Show `errors.Is(err, ErrRecordUnattested)` `true` after your change, at
   `Append`, over a real tamper. `24SPILL-P43` (P-b) predicts this is the arm that gets missed.
3. **WHICH READS INSIDE `Append` YOU PUT ON THE SEAM.** `anchorAgreementTx` has at least four reads that can
   carry the engine's words (`record extent:`, `record tail:`, `record anchor read:`, `record keyed-marker
   read:`) and this unit's arms grade only the rendered result. If you seamed the **outermost** return, say so
   — that is a legitimate shape and it is a different one from seaming each read, with different consequences
   for `Unwrap`.
4. ⚠️ **AND WHETHER `InstallAnchorKey` IS ON IT.** It reads `record_keyed` and `record_anchor` on every open of
   every keyed store and it is exported. The census will tell you; the report should say what you decided.
5. **AN OWED MUTANT** (`gates/corpus-index` §6.5's precedent, taken up twice since): name one defect these
   arms could not see, that you found while fixing this. The best mutant of this unit will be the builder's.

---

## §7 Frozen signatures

Nothing new is introduced by this unit. What is **frozen** is the surface the arms bind to, and drift in any of
it is a compile failure, which is red:

```go
// services/knowledge
func Open(path string) (*Store, error)
func OpenSealed(sealedPath string, dek []byte, missionID string, scratchSizeMB int) (*SealedStore, error)
func (s *Store) InstallAnchorKey(key []byte) error
func (s *Store) Append(ctx context.Context, e envelope.Envelope) error
func (s *Store) Query(ctx context.Context, q Query) ([]envelope.Envelope, error)
func (s *Store) Retrieve(ctx context.Context, q RetrieveQuery) ([]Chunk, error)
func (s *Store) VerifyRecord(ctx context.Context) error
func (s *Store) Close() error
var ErrRecordUnattested error
```

⚠️ **`ErrRecordUnattested`'s IDENTITY is frozen, not its text.** P4 asks `errors.Is`. A fix free to replace the
sentinel with a new one would satisfy every arm here and break `cmd/scd/main.go:135`.

---

## §8 Change log

| # | date | what | why |
|---|---|---|---|
| 1 | 2026-08-10 | Unit authored, gate first, before the fix. `G-EWS-a`/`-b`/`-c` frozen. | `OPEN-FINDINGS` `24SPILL-P43` (MED, prover pass 110, REVIEWER lane), head of `REVIEW-seal-readback-accept.md` §5's queue. **Four reviewer decisions recorded so they can be contested.** (i) ⭐ **A NEW UNIT, NOT AN ARM ON `gates/seal-readback`** — §1. (ii) ⭐ **THE ENTRY-POINT SET IS REFLECTED OVER, NOT LISTED** (§2 P3) — the finding's own law is that a hand-written list is a sample, and a gate that hand-lists the class reproduces the defect it was written for; the cost (a new exported method reds the arm) is accepted deliberately. (iii) ⭐ **THE PAYLOAD SEARCH'S DISCRIMINATOR IS RAW SQLITE AND REQUIRES THE OTHER SITE TO STILL ANSWER** (§4) — a search qualifying on *"the product leaked"* passes vacuously the day the fix lands, and a search without the exclusion clause can return the same page twice and call it a sweep. (iv) ⚠️ **P5 IS DISTINCTNESS, NOT A SUBSTRING** (§2 P5) — the blanket is the failure mode `engine_words.go` names for itself, it is observable as collapse, and pinning a product string would be `docs/04` #3. |

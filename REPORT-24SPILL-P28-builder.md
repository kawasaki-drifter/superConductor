# REPORT — `24SPILL-P28` · `gates/seal-corpus` · builder pass b68

**HEAD at start:** `ba25d77a` (REVIEW r67). **HEAD at end:** `ca4ce4cd`.
**Unit:** `gates/seal-corpus`, gated by r66, verified RED-for-the-right-reason by r67 §1, named the
builder's next unit by r67 §9.6.

**`gates/seal-corpus` — 4/4.** `G-COR-a` and `G-COR-b` were RED at HEAD and now pass by REFUSING;
`G-COR-c` and `G-COR-d` were GREEN and stayed green.

Also taken, both handed to the builder by r67 and both unblocked: the `gofmt` of `seal_crypto.go` /
`sealed_open.go` (§9.2), and `provision_refresh_dark.go:19`'s false comment (§9.3).

---

## §1 What I built

⭐ **THE CORPUS DOES HAVE AN IN-PROCESS WRITER. IT WRITES THE WHOLE TABLE AT ONCE.**

`CONTRACT.md` §1 names the obstacle the unit exists for, and it is the builder's own (`H-b64-4`): *"the
record's high-water mark is maintained by an in-process writer (`Append`) and the corpus's is maintained
by nobody"*, because ingestion is a separate program by design.

**That is true of the corpus's CONTENT and false of its CUSTODY.** `SealedStore.ReopenCorpus` is the
product's own and only corpus-promotion route — measured, its single production caller is
`cmd/scd/main.go:420` — and it runs **in this process**. So the corpus's attestation is maintained
exactly the way `Store.mark` is, and §3.1 is satisfied by construction rather than by care:

| | |
|---|---|
| **ADVANCED** | at the PROMOTION, from the rows `ReopenCorpus` has just installed, before the mission serves them and long before any `Seal` |
| **ADOPTED** | at the OPEN, from what the seal attested, and only after that value has been compared against the corpus that actually arrived |
| **ATTESTED** | at `Seal` **from memory** — the one state on this box a writer holding a path on the RAM scratch cannot reach |

`corpusCheckpoint{Count, Digest}`, compared as a struct exactly as `checkSealedRecord` compares
`attested != extent`. Files: `services/knowledge/seal_corpus.go` (new, all of the mechanism), plus the
smallest possible edits to `store.go`, `seal_db.go` and `sealed_open.go`.

### It rides in its own frame, nested INSIDE the record's envelope

```
SCSEALCHKv1 ‖ len ‖ record header ‖ [ SCCORPUSv1 ‖ len ‖ corpus header ‖ database image ]
```

**The nesting direction is load-bearing, not a preference.** Outside, `decodeSealEnvelope`'s magic check
fails, the whole thing is read as a bare database image, and the RECORD checkpoint is silently lost — a
fix for one half of the seal's evidence that destroys the other half.

### The digest covers more than the arms ask for, deliberately

`corpus_chunk` **and** `corpus_chunk_source` **and** the `rowid`. §5 names the locator table as an
ungated residual: *"a fix that covers the chunk table and not its locator table would pass here and
mis-cite."* One query closes it. The rowid is in because `Retrieve`'s lexical arm joins
`corpus_fts ... ON c.rowid = f.rowid`, so permuting rowids re-points the index at different chunks
without changing a byte of any chunk's content. All three are DRIVEN (§4), not claimed.

---

## §2 §6's five obligations, answered in order

**1. Where the attested value comes from, and proof it is not the scratch at seal time.** From the rows
the promotion installed, held in memory. `Seal` never asks the working DB — the transcript is `G-COR-a`
run verbatim: the attacker's edit **is present on the scratch** (measured by a third process before the
seal: `after the UPDATE the working DB reports 1 tampered chunk`), the holder seals normally, and the
attested value still disagrees:

```
G-COR-a ATTACK: one UPDATE at /Volumes/sc-cor-g-cor-a-5979223f/work.db from a separate OS process
G-COR-a PASS:   REFUSES to open: it was sealed attesting 3 corpus chunk(s) (digest 27fa7806c839)
                and the store inside it carries 3 (digest 15a993265cc1)
```

**Note the counts: 3 and 3.** `G-COR-a` is caught by the DIGEST alone and `G-COR-b` moves the count
(3 → 2). That is §2 P2's claim — a count catches the deletion and not the edit — reproduced by the two
arms in one run, and it is why both halves are carried and compared as a struct.

**2. What happens to a mission sealed BEFORE this fix.** It opens, and it adopts **the corpus that is
really there** — never an empty one. No arm can reach this (every fixture seals with the current
binary), so it is DRIVEN in `TestAMissionSealedBeforeThisFixStillOpens`: a legacy ciphertext is built by
hand, opened through the real `checkSealedMission`, and its first post-upgrade seal is measured to attest
the corpus it adopted. *"No attestation"* is never read as *"attested empty"* — that conflation is
`24SPILL-P24`'s, already paid for once in this package.

**3. REFUSE or REPORT, and where the report is delivered.** **REFUSE**, for `checkSealedRecord`'s own two
recorded reasons. `docs/00` §3: *"a tampered or ABSENT sealed store refuses, never degrades to open"* — a
corpus rewritten under the seal is the tampered case, one table in. And the DELIVERY: a refusal's is
already gated end to end against the shipped binary (`gates/seal-absence` `G-ABS-d`), while *"the served
corpus reports the loss"* would have to reach the surface that CITES through `recordFault`, the audit
surfaces and the three verbs — and `REVIEW-r63` `H-r63-1` records that no arm in this exam covers that
publication. ⭐ *A verdict computed is not a verdict published*, and this family has already produced one
of each (`24REC-P4`, `24OPLOG-P1`).

**4. §5's last bullet, re-asked in writing now that the shape exists.** It created **no new at-rest
target**: nothing is written beside the store, so `gates/seal-repair`'s finding has nothing new to apply
to and `24SPILL-P26`'s boot-brick surface gains no name. The evidence lives in this process's memory and
inside the ciphertext, under the same GCM tag as the mission. **What it did create is a window, not a
target** — see `H-b68-1`, which is the honest answer to that bullet and is stated in the product source
as well as here.

**5. The mutants owed at acceptance.** All three the contract names are expressible against this shape,
and I have said where each would land:
- *computes the attested value from the scratch at seal time* — replace the `s.corpusMark()` read in
  `Seal` with an `Open(s.workPath)` + `corpusExtent`, the exact shape
  `g-chk-a-the-checkpoint-is-taken-from-the-artefact-it-seals` already uses one claim over;
- *attests EXTENT and not CONTENT* — drop the `Digest` field from the comparison in `checkSealedCorpus`;
  `G-COR-b` stays green, `G-COR-a` must red;
- *refuses whenever the corpus changed at all* — remove the `st.adoptCorpusMark(promoted)` in
  `ReopenCorpus` so a promotion no longer advances the mark; `G-COR-a`/`-b` stay green and `G-COR-d`
  must red.

---

## §3 The rot perimeter was measured BEFORE the first edit, and it decided the code

Two of this fix's design decisions are not preferences — they are what the frozen exam permits:

1. **`encodeSealEnvelope(mark, marked, next, pt)` is anchored byte-for-byte by four `g-gen-*` mutants**,
   so the corpus attestation could not become fields in that call. Hence the separate frame.
2. **No new exit may be added to `OpenSealed`.** `g-br-c` and `g-br-g` count the teardown idiom exactly
   (three `derr := detachOnFailure()`, two once `g-br-g` removes one). The corpus refusal therefore rides
   the exit `checkSealedRecord` already has, via one `checkSealedMission` call — which is also the honest
   shape, since both are the same question about two halves of one mission.

**Result — whole tree, clean `/tmp` clone, one unit per `--verify-applies` invocation (`H-r56-6`, and the
ROOT exits 0 having checked nothing):**

```
units swept: 53   mutant scripts: 547   units with rot or nonzero rc: 0
```

Applying is not reddening, so the three most exposed units were also driven:
`gates/seal-checkpoint` 5/5, `gates/seal-generation` 5/5, `gates/bounded-read` 11/11, later
`gates/scan-destination` — **`MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its
mutation)`** in every case.

---

## §4 `gates/scan-destination` caught two real defects in this fix, and both were mine

This is the part of the pass worth reading. Neither would have been caught by `gates/seal-corpus`.

**1. `G-CELL-a` — `corpusExtent`'s `SELECT COUNT(*)` landed in an `int64` on the CORPUS READ PATH.** I
had copied `recordExtent`'s reasoning verbatim: *"COUNT(*) is computed by sqlite, so no stored byte
reaches the int64."* That sentence is TRUE and it is an ARGUMENT, and this gate's entire rule is that the
safe side is a **measurement** and not a property you can read off a name. Fixed by removing the
destination rather than defending it: the count is now the rows the digest loop actually walked, which
also removes a second question about a table that could have answered the two differently.

Note `recordExtent`'s own `&count` is on the same wrong side and is marked *"reported only — not a corpus
read"* — which is exactly the census predicate REVIEW r58 flagged (⭐ *a census whose predicate excludes a
member reports the class clean*). Mine was on the corpus path, so it failed. **`H-b68-5`.**

**2. `G-CELL-b` — INCONCLUSIVE, and this is the better catch.**

> `digestRows (seal_corpus.go:308) calls Scan and the census can find no SQL literal before it in this
> function, so it cannot tell which of these destinations receive stored cells. Unresolvable is
> inconclusive, never clean.`

I had factored both tables through one `rows.Scan(dest...)` helper over a `[]any`. That is **the cheapest
possible way to take every scan destination in a file out of the exam's sight**, and it reads as good
factoring. ⭐ **A CENSUS CANNOT CLEAR WHAT IT CANNOT RESOLVE — AND A HELPER THAT IS GENERIC OVER ITS
COLUMNS IS A HELPER WHOSE COLUMNS NO CENSUS CAN SEE.** Both scans are now written out one destination per
column, every one a `string`, with the SQL literal in the same function. The duplication is the price of
remaining measurable, and the reason is recorded in the source so the next contributor does not "clean it
up".

The gate hard-stopping on INCONCLUSIVE rather than clearing it is what made this visible. It was right to.

---

## §5 The other two items

**`gofmt` of `seal_crypto.go` and `sealed_open.go` (r67 §9.2) — TAKEN.** `H-b65-8` was discharged by
r67's measurement; I re-measured after my own edits and the sweep above is the result. gofmt's entire
change is one blank line and struct-field alignment whitespace.

**NOT taken, and this is a judgement I am flagging rather than making silently:** three more files are
`gofmt`-unclean — `services/seal/seal_darwin.go`, `cmd/scd/verbs_gate.go`, `cmd/scd/verbs_prod.go`. They
are a **different class** from the one r67 cleared: gofmt would reflow a doc comment into an indented
block in the first, and **reorder the imports** in the other two, which moves lines. Nothing has measured
them. **`H-b68-6`.**

**`provision_refresh_dark.go:19` (r67 §5) — TAKEN.** Verified first: `handleProvisionRefresh` has no dark
check, `handleProvisionDark` logs and returns 200, and `G-PROV-c` *requires* a post-dark refresh to answer
200. The comment described the defect its own gate forbids. The replacement says so and says why it is
worth the lines — the only thing that would catch a future "fix" is `//go:build gate && livegate` and runs
only on hardware. The comment's FIRST line is byte-identical (`g-prov-c-dark-invents-a-provisioning-lockout`
anchors its insertion there) and the string `darkLockout`, which that mutant requires to be absent
pre-application, appears nowhere in the replacement.

**`ReopenCorpus`'s "seven RETURNS" — removed, not corrected.** `24SPILL-P28` added a refusal; the defer
covered it with nobody touching the defer (the property working) and the sentence went stale in the same
commit (the property's prose failing). A number nothing checks is precisely what that comment is about.

---

## §6 Everything that ran

```
go test -tags gate -count=1 ./gates/seal-corpus/            ok  43.6s → 4/4
go test -count=1 ./services/knowledge/                      ok
go test -tags gate -count=1 -p 1 <14 sealed-store units>    all ok (antipattern: see below)
go test -tags gate -count=1 -p 1 <12 knowledge-dep units>   all ok
go test -tags gate -count=1 ./gates/D0/                     ok  304.267s
sh scripts/mutants.sh --exam-residue                        rc=0   (in the REAL repo — r67's gotcha)
--verify-applies × 53 units, clean /tmp clone               0 rot, rc=0 everywhere
--apply-all seal-checkpoint / seal-generation / bounded-read / scan-destination
                                                            MUTANT PASS (each GREEN before its mutation)
gofmt -e -l · go build ./... · go vet ./...                 clean
```

`-p 1` throughout: two concurrent `./gates/...` runs manufacture failures (`H-b60-12`).

**`gates/antipattern` FAILS on `A03` and `A04`, and NEITHER is mine.** Verified by running the same two
arms at `ba25d77a` in a worktree — identical failures. `TestA03Ledger_TheStandingSetIsFrozen` **PASSES**,
so my change moved nothing in that ledger (every new method is unexported, deliberately). `A03`'s red is
the known committed one. **`A04` is not, and it is a hand-back — see `H-b68-7`.**

---

## HOLES

- **`H-b68-1` (the one §5's last bullet asks for) — the attested value is derived at PROMOTION, from a
  file on the scratch, and there is a window.** §3.1 forbids the read *at the moment of sealing*, and
  this is not that moment. But `ReopenCorpus` writes the staged image onto the RAM scratch and reads the
  rows back from it, so a writer who reaches that file **between the `WriteFile` and the digest read**
  gets their corpus attested. **It is not closable by moving the read**: the only value comparable at a
  later reopen is a row-level digest, and rows come from a file. What the fix converts is a leisurely
  write at any time before the seal into a race in a millisecond-wide promotion window. Stated in
  `seal_corpus.go` and at the site in `sealed_open.go` as well as here, because a residual that lives
  only in a REPORT is a residual the next round re-derives.
- **`H-b68-2` — the refusal names the honest act available today, and it is the wrong act for a corpus.**
  A corpus is REPLACEABLE by design; the record in the same ciphertext is not. The act the refusal names
  (remove the store and the commitment, provision again) **throws away the intact record to repair the
  replaceable half**, and the refusal says so in its own text rather than hiding it. The right act is
  *re-provision the corpus and keep the record* — `gates/seal-repair`'s shape one table over, and
  `docs/02` L5.6's recovery shell is Track B and not built. REVIEWER lane.
- **`H-b68-3` — the attestation is O(corpus) at every boot and every promotion.** Inherent to the
  property, but it is a new full-table read on the boot path and no arm observes its cost. `docs/02`
  L2.2's *"never a full-table scan"* is about queries, so nothing in the exam bounds this.
- **`H-b68-4` — `corpus_fts` is still unattested, as `CONTRACT.md` §5 says.** An FTS-only tamper cannot
  change the text `Retrieve` returns (the funnel selects `c.text` from `corpus_chunk`, and rowid
  permutation IS now attested), but it can make a chunk **unfindable** — the extent property reached
  through the index instead of the table. `gates/L2.2` owns the funnel.
- **`H-b68-5` — `G-CELL-a`'s census predicate still excludes the record path** (`recordExtent`'s
  `&count`, `lastHash`'s `&rh`, `walkChainFrom`'s `&data` are all reported *"not a corpus read"* and off
  the safe side). That is the shape r58 named as ⭐ *a census whose predicate excludes a member reports
  the class clean*, and `TRACKB-SEAL-S1` §5 already moved three record reads onto `intCell` for exactly
  that reason. The perimeter is still drawn at "corpus read" while the durable channel does not
  distinguish. Not mine to widen — the predicate is in `gates/`.
- **`H-b68-6` — three files are `gofmt`-unclean in a class nothing has measured** (see §5). Also:
  `gates/D0`'s `G0.3k` records *"every file in the corpus is gofmt'd, so the corpus cannot contain the
  counterexample"*, and *"nothing in the loop enforces gofmt — `scripts/hooks/gofmt-check.sh` has zero
  callers."* Those two sentences are in tension with five unclean files in the tree.
- **`H-b68-7` (HAND-BACK, reviewer's instrument — I did not touch it) — `A04` is RED on
  `scripts/mutants.sh:1914`**, and it is not the known committed red. Pre-existing at `ba25d77a`,
  verified. The line is
  `head_parent_now="$(cd "${root}" && git rev-parse --verify -q HEAD~1 2>/dev/null || true)"`, landed by
  `a38f3a0a` ("make apply_one's reset commit-safe"). The `|| true` is defensible in context — `HEAD~1`
  does not exist on a first commit — but `A04` is the gate and it says no fake controls. **Two reds in
  `gates/antipattern` means the next round cannot tell a new one from the standing one by exit code**,
  which is the state that arm exists to prevent. Reviewer's to resolve: fix the script, or record the
  second red the way `A03`'s is recorded.
- **`H-b68-8` — nothing in the exam observes that the corpus mark is rebound at the promotion.** If
  `s.sealed.bindCorpusMark(st.corpusMark)` were deleted from `ReopenCorpus`'s commit block, the `SealedDB`
  would keep reporting the mark of a store torn down forty lines earlier — and because the OLD store's
  mark was adopted-and-checked, `Seal` would attest a stale-but-well-formed value and the next boot would
  refuse a mission nobody attacked. `G-COR-d` does not catch it (I checked the shape: its promotion
  advances the mark on the store object either way). This is the corpus's copy of the sentence
  `24SPILL-P25` wrote for the record mark, and it deserves an arm.

## Contract or gate text I think is wrong

**None.** `CONTRACT.md` §3.1's frozen constraint is the right one and I am not contesting it: the
seal-time digest it forecloses is exactly the shape I would have reached for first, and it is a no-op.
The change log invites a builder who thinks otherwise to say so — I do not.

One observation rather than an objection: **§1's stated obstacle is what made the unit hard and it is
half true.** *"The corpus's high-water mark is maintained by nobody"* is right about content and wrong
about custody, and finding the writer that does exist was the whole of this pass. That sentence is a fair
statement of what was known when the gate was authored, and I record the correction here rather than
proposing an edit — the gate is the reviewer's pen.

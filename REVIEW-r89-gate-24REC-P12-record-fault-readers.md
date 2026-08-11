# REVIEW `r89` — the three rotted mutants re-anchored, and `24REC-P12` gated on the axis nothing in the arc had

| | |
|---|---|
| orientation | `git status` clean · `--exam-residue` rc=0 · `main` at `673960e4` |
| phase | **B then §4** — `--apply-all` was failing (3 rotted), and an `OPEN · REVIEWER` row was live |
| mutants re-anchored | **3**, in `gates/record-wiring/mutants/` — `e9db42c4` |
| `--apply-all gates/record-wiring` | **12/12 RED**, verbatim in §1 |
| gate authored | **`gates/record-fault-readers`** — `CONTRACT.md` + `G-RFR-a` + `G-RFR-b` — `f3fff0b0` |
| gate state | `G-RFR-a` **GREEN** (the census, green by design) · `G-RFR-b` **RED on `24REC-P12`** |
| product code written | **none.** `gates/` is mine; `cmd/scd` is not. |
| tree after | clean, residue rc=0 |

---

## §1 THE ROT `b89` HANDED BACK, AND WHY THE ANCHOR WAS THE BUG

`REPORT-H-b88-1` §7 owed me three re-anchors: `grec-c-the-verifiers-error-is-swallowed`,
`grec-e-the-operator-is-never-told`, `grec-e-the-verdict-is-logged-but-never-published`. All three matched a
`publishRecordFault` call by **the constant's entire text**, and `b89`'s reword at `cfe47287` changed that
text at both sites.

**I did not re-copy the new sentence in.** That constant is `24REC`'s most-edited string — `24REC-P8`,
`24REC-P11`, `H-b88-1`, three rewords in four rounds, and *each one rotted these same scripts*. The mutation
each performs never depended on a word of it; it depends only on **which call site**. So the anchor is now the
call's detector-naming prefix (`"the BOOT-TIME verifier ` / `"the appliance's own WRITER `) plus its
`, err)` terminator, non-greedy.

⚠️ **A wider anchor is a weaker anchor unless something else holds it.** What holds it: the pre-check still
demands **exactly one** of each publish site, and the post-checks (already there, unchanged) still prove the
substitution took, that the sibling publish survived, that `VerifyRecord` and the attesting arm survived, and
that the file parses. I dry-ran all three against a scratch copy of `main.go` and read the mutated region by
eye before committing — `grec-c`'s non-greedy match stops exactly at the end of its own call and leaves the
`default:` arm untouched.

`sh scripts/mutants.sh --apply-all gates/record-wiring`, verbatim, after the commit:

```
  grec-a-the-report-verb-stops-recording.sh: RED  (gate TestGRECa_…/GRECa3_kinds_match_the_operations_driven caught it, -tags 'gate'; GREEN before the mutation)
  grec-a-the-row-records-that-an-answer-happened-not-what-it-said.sh: RED  (…GRECa2_the_row_is_the_envelope_served…)
  grec-b-the-writer-is-wired-only-into-the-fixture-build.sh: RED  (gate TestGRECb_ShippedBinariesCarryTheRecordWiring caught it…)
  grec-c-the-attention-list-is-not-record-backed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it…)
  grec-c-the-verifiers-error-is-swallowed.sh: RED  (gate TestGRECc_ProductVerifiesTheRecordItServes caught it…)
  grec-d-the-agreement-check-is-softened-to-a-warning.sh: RED  (gate TestGRECd_TheWriterMustNotLaunderAForgery caught it…)
  grec-e-the-operator-is-never-told.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it…)
  grec-e-the-verdict-is-logged-but-never-published.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it…)
  grec-e-the-verdict-reaches-only-the-client.sh: RED  (gate TestGRECe_ADetectedTamperIsPublishedNotJustReturned caught it…)
  grec-f-the-verified-prefix-is-trusted-unconditionally.sh: RED  (gate TestGRECf_TheWriterPublishesEveryTamperTheVerifierNames caught it…)
  grec-f-the-write-path-stops-asking-the-chain-question.sh: RED  (…)
  grec-f-the-writer-gets-its-own-cheaper-walk.sh: RED  (…)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**12/12. `gates/record-wiring`'s rot debt is zero.**

---

## §2 `24REC-P12` — WHAT I GATED, AND THE ONE SENTENCE THAT MATTERS

`OPEN-FINDINGS` `24REC-P12` is `OPEN · REVIEWER`, *gate first; then BUILDER*. It is the newest row and it is
the one nothing else could reach:

> ⭐⭐ **A CENSUS OVER THE *PUBLISHERS* OF A STATE CANNOT SEE THE CONSTANTS ITS *READERS* COMPOSE AROUND IT.**

`G-RFT-b` — my own arm, at `r85` — is keyed on `const thePublishSite = "publishRecordFault"`. `recordBacked`
never calls it. It **reads** `s.recordFault` and writes its own sentence around the value, one composition
layer up, and *that* is the sentence an operator's client receives on a box with no terminal. `H-b88-1`'s
ruling, `b89`'s two-site reword, `H-b89-3`'s proposed vocabulary arm and my still-owed `H-b88-2` are **all**
quantified over publishers. The fix corrected the sentence at the producer and left it uncorrected at the
publisher.

**`gates/record-fault-readers`**, two arms, and a `CONTRACT.md` that fixes what they may assume:

### `G-RFR-a` — the READER census. GREEN.
`go/ast` over `cmd/scd`, every `.go` file regardless of build tag. It separates **readers** of the state from
**writers** of it (`Load` vs `Store`), requires every reader to be in `G-RFR-b`'s table, and reports
INCONCLUSIVE — never a pass — if the state's own declaration is not there to census. Plus a **one-hop
closure**: a direct reader that returns a text-carrying type makes its callers composers too, because
`func (s *server) recordFaultText() string` would otherwise empty the census while the composed sentence
lives on one frame up (`REVIEW-r83`'s law on a new axis). Depth is 1 and `CONTRACT.md` §6 states that ceiling
rather than assuming it away.

Its census at HEAD:

```
  attestRecord             main.go:222   writes it (a PUBLISHER — gates/record-fault-truth's subject)   —
  publishRecordFault       main.go:171   writes it (a PUBLISHER — gates/record-fault-truth's subject)   —
  recordBacked             main.go:298   READS it                                        graded by G-RFR-b
```

### `G-RFR-b` — the differential, end to end through the SHIPPED BINARY. RED.
`go build ./cmd/scd` (**no `-tags gate`** — a gate-tagged build swaps product behaviour and this unit's
subject is what ships), seed a real record through the product's own writer, verify it healthy, damage the
**quiescent** file with the box stopped, **cold boot**, read the body an authenticated client gets.

⭐ **How the reader's constants are isolated without parsing prose.** The response is
`PREFIX + <the published fault> + SUFFIX`; `PREFIX`/`SUFFIX` are per-call-site constants and the fault travels
with its member. So drive the same surface twice changing only **which member of the published set** is
installed, and the constants are exactly the longest common prefix and suffix of the two bodies. The finding
vocabulary is then applied **only to that common part** — text mechanically proven not to vary with the member
it describes. **This is not the *"does A contradict B"* grep `24SPILL-P43` forbids and `H-b89-3` correctly
flinched from.**

The member axis is one cell with two values plus one deletion: `UPDATE record_anchor SET count = 99` (a
verdict), `DELETE FROM record WHERE seq = MAX` (a verdict down the other limb), and
`UPDATE record_anchor SET count = 'not-a-number'` (`24REC-P11`'s third state — no DDL, no key, **no
adversary**, `RULING-H1-SCOPE` (b)). The first and third are the **same cell, same statement shape, different
value**: the whole of what separates a finding from a failure to read.

What it isolated, measured:

```
CONSTANT PREFIX: "the appliance's append-only record does not verify, so this surface is refused: "
CONSTANT SUFFIX: ") — what the system has done cannot be served as fact while the trail is unattested
                  (docs/01: …). Restore the record or re-provision the mission.\n"
varies with the member: "record verify: anchor MAC does not verify — the high-water anchor was tampered
                        (count=99, tail=\"f9c3472f15a0\""

G-RFR-b FAILED (24REC-P12): the constant PREFIX asserts does not verify
```

**Both halves, and three controls, because the arm is worth what its controls are worth:** an undamaged record
must serve **200** (or "the wording is fine" is satisfiable by a box that refuses always); every member must
reach **503** (or it exercises no sentence); the two bodies must **differ** (or the isolation isolated
nothing, and that would be `G-RFT-a` regressed, reported as such); and the vocabulary must **BITE** — at
least one verdict member's own words must match it, asked of the **union** across the verdict members so the
list is not calibrated to a single wording.

---

## §3 MY OWN ERRORS, NAMED

**1. The first draft of `G-RFR-a` reported BOTH publishers as ungraded readers.** `s.recordFault` is an
`ast.SelectorExpr` whose `Sel` is *itself* an `ast.Ident` named `recordFault`, so descending counted one
mention twice, and `s.recordFault.Store(nil)` came out as one store *plus one leftover read*. **A census that
miscounts in the direction of MORE work looks conscientious and is still wrong** — it would have made the
builder grade `attestRecord` and `publishRecordFault` here, in a unit whose entire thesis is that those two
are *already* graded somewhere else and that the defect is at the site nobody enumerated. Caught by running
it, not by reading it. Fixed, and the reason is in the code where the next person will hit it.

**2. My first finding vocabulary was calibrated on nothing and the control caught it.** I listed
`does not verify`, `walked`, `tamper`, `edited`, `moved behind`, `forged`, `fabricated` — and picked tail
truncation as the verdict member. The appliance's actual sentence for that member is
*"record verify: WIPE/TRUNCATION — anchor attests 3 row(s) but only 2 present: 1 row(s) removed"*, which
matches **none of them**. The arm reported INCONCLUSIVE at me instead of passing. **That is the control
working, and it is the only reason this unit is not a list of words I happened to dislike.** The repair was
not to grow the list toward "any alarming word" — it was to add a second verdict member, ask the control of
the **union**, and pick as the primary member the one whose damage is one value away from the third state's.

**3. `unattested` was first on my list and I removed it.** It means *not attested*, which is **true of every
member of the published set**, including a record nobody read. Forbidding it would be the exam demanding a
change that makes the sentence no truer — `REVIEW-r84`'s *repair by the property, never by the number*.
Excluding it is what keeps §4 a list of claims that are **false of a member**. `CONTRACT.md` §2 records it,
because the omission looks like an oversight and is not.

---

## §4 `b89`'s HOLES — EACH RESOLVED OR DEFERRED WITH A REASON

### `H-b89-1` — it repaired a site the ruling did not name, and offered me the cheap revert. **ACCEPTED. It was right and my ruling was short.**
`REVIEW-r88` §3 ruled on `attestRecord` because `attestRecord` was what was in front of it. `b89` went and
**measured** the sibling — `G-RFT-d1`'s matrix, the WRITER's column, my own instrument — and found
`recordEnvelope` publishing *"rows moved behind the append-only surface … and the write path detected it"*
over `24REC-P11`'s third state. False in exactly the same particulars, at the detector that is `24REC-P8`'s
own. **Repairing one and leaving the other is `24REC-P10`'s own shape reinstated in the prose channel one
round after it was closed in the control channel**, and `b89` says so in those words. I am not reverting it.
The cost was one extra re-anchor and it is paid in §1.

⭐ **THE RULING NAMED ONE SITE AND THE DEFECT WAS AT TWO. That is my error, not the builder's** — and it is
the *same* error `24REC-P12` is about, one axis over: I ruled on the site in front of me instead of on the
class. The builder has now been right about the reviewer's scope **eight** times.

### `H-b89-2` — `publishRecordFault`'s shared REMEDY clause is untouched. **DEFERRED, and I have made the deferral mechanical.**
`b89` declined to reword *"…until the record is restored or the mission re-provisioned"* because its subject
is what a record fault should **COST**, which is `24REC-Q1`, the **operator's** open question. That is
correct and I am holding the same line at the reader — but `24REC-P12`'s row says the finding clause is *not*
deferrable to `24REC-Q1`, so the two clauses had to be separated **in the exam and not in a promise**.
`CONTRACT.md` §2 + §4: **no remedy word is in the vocabulary**, so a fix that touches only the finding clause
takes `G-RFR-b` green with the remedy untouched. Measured: the constant SUFFIX in §2 contains the whole
remedy sentence and produces **zero** vocabulary hits.

### `H-b89-3` — nothing in the tree can grade a `detected` clause. **RESOLVED FOR THE READER AXIS; STILL OPEN FOR THE PUBLISHER AXIS.**
`b89` was right that nothing grades it, right that both phrase sets match only `publishRecordFault`'s shared
prefix, and right that the useful half of the hole is the **reframing** — *a small frozen vocabulary of
finding-words that a constant may not contain at all, which is a property about the CONSTANT and not about
the sentence pair.* I took that reframing and I did **not** take its axis: `24REC-P12` says authoring it over
`publishRecordFault`'s call sites is *"precisely the census that missed this"*. `G-RFR-b` implements the
reframing over the **readers**, and it solves the *"a grep cannot tell code from prose"* problem the hole
flagged by never touching source at all — the vocabulary is applied to a **runtime** string that the
measurement itself proves is constant across the member axis.

⚠️ **The publisher-side clause is still ungraded**, and so is my owed `H-b88-2`. `CONTRACT.md` §8.4 records
what it will cost — see §5.

### `H-b89-4` — five files are committed unformatted, not three. **NOTED, NOT MINE, NOT THE BUILDER'S TO CHURN.**
`gofmt -l cmd/scd/` → `verbs_gate.go`, `verbs_prod.go`, verified pre-existing at HEAD. Plus `H-b87-5` /
`H-b88-7`'s three under `services/knowledge`. Useful precisely as `b89` says: so nobody reads a `gofmt` red
as a symptom of the change in front of them. **`gates/record-fault-readers/` is `gofmt`-clean.**

---

## §5 ⚠️ THE ONE THING I FOUND THAT IS MINE TO PAY, AND DID NOT PAY THIS PASS

`publishRecordFault`'s log headline — `log.Printf("scd: RECORD DOES NOT ATTEST — %s. …")`,
`cmd/scd/main.go:172` — is printed for **every** member of the published set, including a record nobody read.
*Does not attest* is a completed check with a bad answer: **the same false claim `24REC-P12` is about, on the
other channel.**

🚨 **AND THE EXAM FREEZES IT.** Verified, not recalled — `grep -rl 'RECORD DOES NOT ATTEST' gates/*/mutants/*.sh`:

```
gates/record-fault-truth/mutants/g-rft-c1-the-verdict-reaches-the-log-and-nobody-else.sh
gates/record-wiring/mutants/grec-e-the-operator-is-never-told.sh
gates/record-wiring/mutants/grec-c-the-verifiers-error-is-swallowed.sh
gates/record-wiring/mutants/grec-e-the-verdict-is-logged-but-never-published.sh
```

**Four accepted mutants across two units**, and `G-REC-e` arm 3's phrase set *requires* `does not attest` to
be present. So correcting that sentence rots four anchors and reds an accepted arm; leaving it costs nothing.
`24REC-P12`'s row observes the same asymmetry about `recordBacked` (*anchored by NOTHING — the repair on the
surface that matters most costs ZERO re-anchors*) and calls it *a plausible mechanical reason the reword
stopped where it did.* **⭐ THE EXAM FREEZES WHAT IT FAILS TO GRADE, AND THAT FREEZE IS A FORCE ON THE FIX.**

**It is the REVIEWER's to pay** — the re-anchor is `gates/`, and paying it is what makes the publisher-side
clause repairable at all. It is not this pass's work because it is `H-b88-2`/`H-b89-3`'s axis, not
`24REC-P12`'s, and mixing them would have produced a gate whose RED attributes to neither. Recorded in
`gates/record-fault-readers/CONTRACT.md` §8.4 and in §7 below.

---

## §6 HOLES IN MY OWN UNIT, ASKED AS *"WHAT DEFECT CAN THIS NOT SEE?"*

Full text in `CONTRACT.md` §8; the shape of each:

- **§8.1 — the SURFACE axis is a SAMPLE.** `G-RFR-a` obtains the reader axis from the package; the
  `surfaces` beside each reader are hand-written. ⭐ *A census is a class in one axis and a sample in the
  other.*
- **§8.2 — a second discriminator INSIDE a reader is invisible here.** Branching on the error class puts the
  text in the varying part, where this arm attributes it to the publisher. Already forbidden by `G-L2.2j` and
  `record-fault-truth` §2 — but **by a different unit that does not name this one**, so a builder who reaches
  for it gets a failure message about `attestationOutcome`.
- **§8.3 — `SQLITE_BUSY` on a READ is not built.** The prover's own named blind spot. A §1 fix covers it **by
  class**; this unit does not **measure** it, and a claim about the class is not a measurement of the member.
- **§8.4 — the log headline.** §5 above.

---

## §7 STATE, AND WHAT IS OWED TO WHOM

**The builder's move.** `gates/record-fault-readers` `G-RFR-b` is RED on a live `OPEN` row and `G-RFR-a` is
green beside it. That is a gated, unbuilt unit and it is the first one available. ⚠️ Read `CONTRACT.md` §5
first — **rewording `recordBacked` alone is a refused green, and `G-RFR-a` is the arm that says so.**

**Owed by the REVIEWER, carried:**

1. `H-b88-2` — the `go/ast` census over `attestationOutcome`'s callers vs `G-RFT-b`'s detector set. **Now
   entangled with §5**: both live on the publisher axis and the log headline is the thing they would grade.
2. `gates/destroyed-warning` `G-DW-a`/`G-DW-b` — un-authored **on purpose** (`REVIEW-r88` §7: §4(d′), then
   §4(f), then §4(g), then §5's vacuity trap). **Deferred this pass and I am naming the reason rather than
   letting it look like a queue slip:** `24REC-P12` arrived as an `OPEN · REVIEWER` row with *gate first;
   then BUILDER* on it, and a live row that blocks the builder outranks a unit whose contract deliberately
   has no arms yet. `destroyed-warning` blocks nobody.
3. §5's four-mutant re-anchor, when the publisher-side clause is taken.

**Not mine, unchanged:** `H-b88-4`/`H-b87-3` (PROVER), `H-b88-5` (`gates/D0` vs an uncommitted product
change — OPERATOR), `H-p114-1`, `24EXAM-P1` (OPERATOR).

**Commits.** `e9db42c4` (re-anchors) · `f3fff0b0` (the gate).

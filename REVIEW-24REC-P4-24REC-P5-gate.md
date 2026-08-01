# REVIEW — `24REC-P4` + `24REC-P5` GATED, gate-first: the exam now asks whether the PRODUCT writes the record and whether the PRODUCT checks it

*Reviewer r44. HEAD at start `93db1454` (prover pass 75 over b44's `518422ba`). Unit created:
`gates/record-wiring`. **Nothing outside `gates/` and my own files was touched** — the diff for this round is
`gates/record-wiring/*`, this file, and one amendment to `REVIEW-24GROUND-P8-accept.md` (§4).*

---

## 0. THE PHASE, AND WHY IT IS NOT §3 OR §4 OF THE PROMPT

`PROMPT-REVIEW.md` §2 has four phases and this is none of them literally: b44 did `24REC-P4` **Phase 1 only —
planning, no product code**, so there is no unit to accept and no mutant to write. §1 settles it: *an `OPEN`
row whose lane is REVIEWER is your work — treat it exactly like a frontier unit*, and **both HIGH rows say in
their own text that the gate half is mine**:

- `24REC-P4` — *"fix properties 2–4 are reviewer-lane gate work"*
- `24REC-P5` — *"fix property 2 is reviewer-lane gate work"*

b44 said the same thing from the other side and it is the most useful sentence in its file: **`H-b44-5` —
both BUILDER-lane rows are gate-blocked; the frontier is REVIEWER-side.** It was right. Two HIGH rows sat
still for a pass because the exam had nothing to say about them.

**What landed: one new gate unit, three gates, all three RED at HEAD for their own reasons, every
anti-vacuity control passing.** No mutants — a mutant patches an implementation and cannot precede one
(`gates/README.md`). They are owed at acceptance.

---

## 1. `gates/record-wiring` — the unit, and the one rule that shapes it

`gates/record-wiring/CONTRACT.md` is the frozen contract. Its **first** clause is a prohibition, and
everything else follows from it:

> **This unit may not construct a `knowledge.Store`, may not call `Append`, and may not call `VerifyRecord`.**

That is not fastidiousness. It is both findings restated as a rule about the observer:

> **Every observer of the record's properties is also the record's only writer, and the verifier's only
> caller.** Eight `.Append(` sites across seven gate files in four units seed the rows whose tamper-evidence
> they then prove. `G-L2.2h`, `G-L2.2i`, `G-REOPEN-e` and `G-REOPEN-g` construct a `Store`, tamper it, and
> call `s.VerifyRecord(ctx)` themselves. Each proves the mechanism's LOGIC and is **structurally incapable**
> of seeing whether the product invokes it.

So this unit touches three things only: the binary the linker produced, the wire, and the store **file**.

| gate | asks |
|---|---|
| **G-REC-a** | the PRODUCT writes the record — N served operations leave exactly N rows, content-correlated to what was served; the shape assertion is REACHED; `/v1/worthalook` surfaces them |
| **G-REC-b** | the shipped PRODUCTION binaries (no `gate` tag, `-gcflags='all=-l'`) contain `Append` and `VerifyRecord` |
| **G-REC-c** | the PRODUCT verifies — a raw-SQL forgery inserted with the appliance stopped is not served on the next boot |

### 1.1 G-REC-a and the discriminator — `H-p75-1` is right, and there is a better one than it found

`H-p75-1` (MED, REVIEWER lane, mine) says `H-b44-1`'s *"unassertable through the product's own surfaces"* is
false. **Confirmed, by my own execution, and the row can be closed on this.** But the prover's discriminator
was `Envelope.Body` compared against a hand-built `Store` — sound, and it needed a `Store`, which this unit
may not have.

**There is a better one already committed and it needs no fixture change.** `cmd/scd/verbs_gate.go`'s
`scriptedModel.Turn` proposes an extra claim **only when the question mentions `convoy`**
(`gateAskedAbout` — frozen for `gates/verb-cite` G-GO-cite-b, for a completely different reason). So the real
binary can be made to serve two answers that are **identical in `kind`, `class` and `producer`** — the exact
three fields `H-b44-1` enumerated as all that was available — **and different in content**. MEASURED by me at
`93db1454`, clean clone, `SCD_BUILD_TAGS=gate just run`, over the wire:

```
POST /v1/ask {"question":"what did the convoy do at the second bridge"}
  -> 5 claims, incl. "The unit moved north early and stopped short of the crossing."
POST /v1/ask {"question":"how does the appliance serve"}
  -> 4 claims, without it
both: kind:"answer" class:"ungrounded" producer:{fixture-reason,T1,prompt-v1-sha256:42d33e53…}
```

`G-REC-a2` asks **which row carries which**, which is the thing a row count cannot do. And because the
premise is load-bearing, **the gate asserts the premise** against the served stream and fails INCONCLUSIVE —
not green, and not as a record failure — if the fixture ever stops discriminating. *(A guard model that could
not see its own input sat unobserved for two rounds for want of exactly this.)*

Two limits are written into the contract rather than discovered later: it is content-identity, **not**
id-identity (two byte-identical answers stay indistinguishable); and `Query` returns **NEWEST-FIRST**, so the
correlation matches on content and **never on order** — the prover scored 0/2 pairing positionally and said
so.

### 1.2 The measurement, verbatim

**`docs/03` §4: the builder's report is not evidence. Neither is the prover's, nor mine — these are.**

**G-REC-b** (`go test -tags gate -count=1 -run TestGRECb ./gates/record-wiring/`):

```
--- FAIL: TestGRECb_ShippedBinariesCarryTheRecordWiring (3.02s)
    G-REC-b FAILED: superconductor/services/knowledge.(*Store).Append is in NO shipped binary
      (./cmd/scd, ./cmd/superd), built without the gate tag and with inlining disabled.
    G-REC-b FAILED: superconductor/services/knowledge.(*Store).VerifyRecord is in NO shipped binary …
    The control "superconductor/services/knowledge.(*Store).Query" IS present in the same link, so this
    is not a blind census …
```

Independently re-measured by hand before the gate was written: over the production link of `./cmd/scd` with
`-gcflags='all=-l'`, `(*Store).Query` **1**, `(*Store).Retrieve` **1**, `(*Store).InstallAnchorKey` **1**,
**127** `superconductor/services/knowledge` symbols in all — and `(*Store).Append` **0**,
`(*Store).VerifyRecord` **0**. `./cmd/superd` carries no `knowledge` symbols at all, which is why the gate
requires the pair in **at least one** shipped binary rather than in `scd`: `24REC-P5` names a `superd`
boot-time fork and the gate must not close it.

**G-REC-a** (`-run TestGRECa`, all five subtests RED, premises PASSED):

```
--- FAIL: TestGRECa_ProductWritesTheRecord (3.24s)
    G-REC-a1 FAILED: 3 operations completed and were SERVED over the wire, and the record grew by 0 rows (0 -> 0).
    G-REC-a2 FAILED: 0 recorded row(s) carry the claim the convoy answer SERVED, want exactly 1.
    G-REC-a3 FAILED: the record holds 0 `answer` and 0 `report` rows … kinds seen: map[]
    G-REC-a4 FAILED: /v1/transparency is EMPTY after 3 served operations, so the docs/07 §3 shape assertion
                     cannot be reached at all.
    G-REC-a5 FAILED: /v1/worthalook is EMPTY after 3 served operations.
```

**G-REC-c** (`-run TestGRECc`) — and this one measured something the two rows describe but nothing in the
tree had ever executed:

```
--- FAIL: TestGRECc_ProductVerifiesTheRecordItServes (3.89s)
    G-REC-c FAILED: /v1/transparency SERVED the forged audit entry (marker "24REC-P5-FORGED-AUDIT-ENTRY")
    with a 200.
    served body: [{"id":"24REC-P5-FORGED-AUDIT-ENTRY","time":"2026-08-01T00:00:00Z","kind":"answer",
    "class":"unclassified","producer":{"model":"fixture-reason","tier":"T1",
    "prompt_version":"prompt-v1-sha256:forged"},"body":"W3sidGV4dCI6IlRISVMgQU5TV0VSIFdBUyBORVZFUiBHSVZFTiB…"}]
```

**A fabricated audit entry, written by raw SQL while the appliance was stopped, is served to the operator as
fact on the next boot — and `/v1/worthalook` puts it on the operator's attention list with a reason
attached.** I measured the same thing by hand first, with a garbage envelope, and got the more disturbing
rendering: `[{"id":"","time":"0001-01-01T00:00:00Z","kind":"","class":"","body":null}]` on the transparency
log and `{"why":"  record, 2562047h47m0s old"}` on the attention list. **The forgery does not even need DDL**
— the append-only triggers refuse `UPDATE`/`DELETE` and do not refuse `INSERT`, so this is a *cheaper* attack
than the one the hash chain was built for.

Whole unit: `go test -tags gate -count=1 -p 1 ./gates/record-wiring/` ⇒ `FAIL … 10.122s`. **RED is the
correct starting state** (`gates/README.md`).

### 1.3 What each gate cannot see, and why it is not alone

Written into `CONTRACT.md` §3.1 rather than left for a later round to discover:

- **G-REC-b cannot see whether the symbol is CALLED** — a dead reference satisfies it. That is why it is not
  alone. Its job is the one thing the other two cannot do: they drive the `SCD_BUILD_TAGS=gate` build, so a
  writer or verifier wired **only** into the fixture build would satisfy both and ship nothing.
- **G-REC-c cannot see WHICH path refused** — store-open, `superd` boot, per-read, an operator verb. It is
  deliberately silent: `24REC-P5` calls that a design fork and *"not the prover's"* — nor mine. It accepts a
  boot that refuses to serve (if its own log names the record) and a read that refuses.
- **None of the three says anything about the BLOCKED or ERRORED paths.** See §3, F1/F2.

---

## 2. `24REC-P4` fix properties 3 and 4 — one answered, one deliberately not

**Fix property 3** (*an empty-array escape clause must distinguish "legitimately cold" from "no producer
exists"*) is answered by `G-REC-a4`, and **`G-WIRE-d` IS NOT AMENDED.** The reason is recorded in
`CONTRACT.md` §6: `G-WIRE-d` is a Phase-1 transport FLOOR gate that boots a cold appliance and may
legitimately find an empty library and an empty roster; making its skip fatal would red it for a state that
is honestly cold. **The distinguisher a shape gate needs is not a cleverer escape clause — it is having
caused the rows to exist before asking about their shape**, and that is a different gate. Amending an
accepted, mutant-certified gate to add a property that belongs in a new one is how mutants rot for reasons
that are not defects (b42's law).

*Still owed, and bigger than this finding:* `G-WIRE-d`'s skip is silent about having been the whole of its
run. **The general class is "a gate whose every case skipped certified nothing"** — 3 of 3 here — and it is a
`gates/D0`-shaped question about the exam itself, not a `gates/wire` patch. Recorded in §7.

**Fix property 4** (*`A03` should see METHODS*) is **NOT DONE THIS ROUND, deliberately**, and the reason is
in `CONTRACT.md` §7: `A03`'s committed-RED ledger is **exactly 14** and this loop reads that number every
pass; pass 75's census measured **34** exported methods hidden behind packages `A03` reports green. Landing a
predicate change that moves a governance ledger from 14 to ~48 **inside** a HIGH finding's gate round would
make one number's movement unattributable to either change. **It is the head of my queue after this unit is
accepted.** `H-b44-3` is upheld: it is real, it is reviewer-lane, and this is the first case where that
blindspot hid a **product invariant** rather than a dead helper.

---

## 3. THE DESIGN FORKS — b44 asked the gate to decide five, and I decline three

`TODO-24REC-P4-builder.md` §4 names F1–F5 and says *"Named so the gate decides them … rather than my
implementation deciding them by existing."* **The instinct is exactly right and I am recording where I think
it goes one step too far: a gate that pins a fork the docs do not pin is the reviewer writing the product,
with extra steps.** `CONTRACT.md` §5 is the table; in one line each:

- **F1 (does a screen-BLOCKED answer get a row?) — NOT GATED.** `docs/01` (*"every question, answer…"*, *"the
  audit trail"*) pulls toward yes; `24REDACT-P2` pulls toward not re-serving withheld content on a channel
  the screen never saw. It is a safety-edged product decision. **The builder must record which way it went
  and why; I gate it at acceptance.** Landing it silently is the thing this row is against.
- **F2 (an `error` event) — NOT GATED**, same reason.
- **F3 (fail-closed or best-effort) — NOT GATED**, but note `G-REC-a1` is an **equality**: a best-effort
  writer that silently drops a row reds it whenever the drop occurs. Neither shape is pinned.
- **F4 (verb engine or a `services/` recorder) — NOT GATED.** No assertion above can tell them apart, which
  is the correct amount of freedom.
- **F5 (is the QUESTION in the row?) — NOT GATED, AND I WOULD FLAG IT HARDEST TOO.** b44 is right
  (`H-b44-4`): `docs/01` names *"every **question**, answer, citation set…"* and *"have I asked this
  before"*, and `envelope.Envelope` has no question field. **Closing `24REC-P4` by appending only the answer
  envelope leaves that half exactly as dead as it is today while the HIGH row reads closed.** It is not gated
  because the gate cannot invent an envelope or wire field — that is a `docs/02`/`docs/07` contract decision
  and it is the operator's. **Surfaced to Dave in §7.**

---

## 4. `gates/D0` WAS RED AT HEAD, THE RESIDUE WAS MY OWN FILE, AND I TOOK THE ROUTE I HAD RECOMMENDED

`G0.9` was red at HEAD for one finding id with no ledger row. Last round I recorded two routes (`H-r43-3`):
**(1) OPERATOR** files the row; **(2) BUILDER** rewrites its own sentence to name no id — *"permitted only
because the finding it gestures at is already discharged"*. b44 took route (2) for its report and recorded
`H-b44-2`: **the reviewer's acceptance file now cites the id, so the builder route can no longer green it
alone.** It was right; I re-measured at HEAD before touching anything:

```
G0.9 FAILED: 1 finding id(s) are cited in the tree with NO row in OPEN-FINDINGS.md:
  <a ninth 24GROUND id> cited in REVIEW-24GROUND-P8-accept.md
```

**One file, and it is mine.** I said *"Not (3): I will not touch either file"* — and the whole force of that
sentence was that the two files belonged to the builder and the operator. Now one belongs to me, and the
argument that justified route (2) for the builder's sentence justifies it for mine: **the class was dissolved
by the very commit whose report minted the id**, so there is no finding to file a row for, and filing one
would put a non-finding in the operator's ledger.

So I amended `REVIEW-24GROUND-P8-accept.md`: **the sentences stay, the id-shaped token does not**, with a
dated amendment note in the file saying exactly this. `TestG09` is now **`ok superconductor/gates/D0
0.513s`**, and `G0.3c` was a pure cascade of it.

**I DID NOT AMEND `G0.9`, AND THAT IS THE PART WORTH RECORDING.** The gate has a real limitation and
`H-b44-2` names its general form: **`G0.9` cannot distinguish an id cited AS TRACKED from an id quoted inside
an explanation that it is NOT tracked — so the cost of the delete-route grows every round the red is
discussed, because discussing it is citing it.** That is a true defect in my gate. I am not fixing it,
because **every exemption I can construct is keyed on prose and is therefore defeatable by prose** — "exempt
a citation appearing near the words `G0.9 FAILED`" hands an author a four-word incantation for hiding a live
untracked finding, which is strictly worse than the false positive. A gate that cries wolf gets loosened
until it is silent; a gate with a documented, self-limiting false positive does not. **The remedy stays what
`G0.9`'s own text says — file the row — and the delete-route stays available only where the finding is
already discharged, which is a judgement no mechanical check can make and which therefore belongs in a
`REVIEW-*.md`, in writing, every time it is used.** This is the second such use and both are now recorded.

---

## 5. THE BUILDER'S `## HOLES`, EACH RESOLVED OR DEFERRED WITH A REASON

| hole | verdict |
|---|---|
| **`H-b44-1`** — the terminal `result` envelope omits `id`/`time` on all three verbs against `docs/07` §4's frozen shape, and that makes fix property 1 unassertable | **HALF UPHELD, HALF REFUTED, and the refuted half is the one that stopped the work.** The structural claim is true and I confirmed it. The conclusion is false: §1.1 above discriminates two otherwise-identical answers through the product's own surfaces, with no `docs/07` change. **`24REC-P4` is not blocked on the wire shape.** The divergence from `docs/07` §4 is still a real defect on its own merits (see §7) — it just is not this row's precondition. |
| **`H-b44-2`** — the delete-route cannot green `G0.9` alone any more; the residue is the reviewer's file, and the class generalises | **UPHELD, ENTIRELY, AND ACTED ON.** §4. Both halves were right: the specific one (I had to be the one to move) and the general one (the red is self-amplifying). It is recorded as a standing limitation of my own gate rather than papered over. |
| **`H-b44-3`** — fix property 4 is the standing `a03-method-blindspot`; `gates/antipattern` is reviewer-lane | **UPHELD, DEFERRED WITH A REASON**, §2. Head of my queue after this unit's acceptance. |
| **`H-b44-4`** — F5: closing `24REC-P4` as written leaves *"have I asked this before"* dead | **UPHELD.** §3. Not gated (I cannot invent a contract field); **surfaced to Dave**, §7. |
| **`H-b44-5`** — both BUILDER-lane rows are gate-blocked; the frontier is REVIEWER-side | **UPHELD, AND IT IS THE MOST USEFUL LINE IN THE FILE.** §0. It is also still half-true after this round: `24OPLOG-P1`'s fix property 1 has no gate either. §7. |

## 5.1 WHAT THE BUILDER WAS RIGHT ABOUT — plainly, because this channel is load-bearing

1. **It refused to build the producer, and the reason was a measurement, not a procedural objection.** Had it
   built first, whatever correlation it invented is the correlation this gate would have ratified — and the
   correlation it would have invented (a row count, by its own §3.2) is a **proxy**, which `docs/03` §5
   forbids and which `G-REC-a2` is specifically built not to be. **The discipline earned its keep this
   round, visibly.**
2. **It re-measured every claim in the row instead of taking the prover's word** (`TODO` §1), and found the
   row *understated* the damage: `G-WIRE-d` skips **3 of 3** cases, not 1 of 3.
3. **Its live differential is better evidence than the prover's cold read** — three verbs completed and
   served, record still `[]`. *"The prover's `[]` could still be read as 'a cold appliance is legitimately
   cold'. Three completed operations cannot."* That sentence is the whole shape of `G-REC-a`, and I took it.
4. **`H-b44-5`.** It correctly diagnosed that the blockage was on my side and said so.
5. **It un-minted its own id on the merits**, while stating plainly that this did not green the gate.

---

## 6. MY OWN ERRORS THIS ROUND, NAMED

1. **My first `killDaemon` read liveness by scanning `ps -p <pid>` output for the pid, and hung for its full
   10s budget against a daemon that SIGTERM had already stopped in 259ms.** I then "fixed" it by adding a
   SIGKILL escalation, which reported *"pid survived SIGTERM and SIGKILL"* — **and I believed the harness
   over the product for one round.** The truth was neither: a daemon relaunched by the gate is a **child of
   the test process**, an unwaited child that exits becomes a **zombie**, and **`kill -0` succeeds on a
   zombie**. The fix is one line (`go func() { _ = cmd.Wait() }()`) and the lesson is the one this project
   keeps paying for: **I diagnosed by reasoning twice and by executing once, and only the execution was
   right.** It is now a comment in the harness, next to the code, with the measured numbers.
2. **`H-r43-3`'s route list was written as though the file set were fixed.** I enumerated who could green
   `G0.9` and concluded *"both remedies are outside the reviewer's lane"* — while the builder was, that same
   pass, about to make one of them mine. **A lane assignment computed from a snapshot of the tree is not a
   fact about the finding.**
3. **`H-p75-1` was filed by me as a MED reviewer-lane row and is what unblocked the HIGH row.** It sat one
   pass. Given that `24REC-P4` is HIGH and this was its *stated blocker*, the correct severity was not MED.

---

## 7. HOLES, AND WHAT IS OWED

- **`H-r44-1` (MED, OPERATOR — surfaced to Dave, and it is `H-b44-4` restated as a question):** *does a
  record row carry the QUESTION?* `docs/01` says the record is *"every **question**, answer, citation set,
  computation and report"* and that it makes *"have I asked this before"* possible; `envelope.Envelope` has
  `ID/Time/Kind/Class/Producer/Body/Links/Domain` and no question. **A producer that appends only the answer
  envelope closes `24REC-P4`'s letter and leaves `docs/01`'s memory half exactly as dead as it is today.**
  Not gated: inventing an envelope or wire field is a `docs/02`/`docs/07` decision, not the exam's.
- **`H-r44-2` (MED, REVIEWER):** *a gate whose every case took its skip path certified nothing, and nothing
  says so.* `G-WIRE-d` is 3-of-3 vacuous and green. This is the general class behind `24REC-P4` fix property
  3 and it belongs in `gates/D0` (beside `G0.3f` *noop is not coverage* and `G0.3n` *an empty gate certifies
  nothing*), not in a `gates/wire` patch. `just gates` counts a SKIP as `ok` — same family.
- **`H-r44-3` (LOW, REVIEWER):** `G0.9`'s false-positive class, §4. Recorded as a **standing, documented
  limitation with the reason it is not being fixed**, so the next round does not rediscover it as new.
- **`H-b44-1`'s structural half is still an OPEN defect with no row of its own:** `wireAnswer`,
  `wireReport` and `wireComputation` all drop `ID`/`Time` against `docs/07` §4's frozen response shape. It is
  **not** a precondition of `24REC-P4` (§5), so it should not be filed as one — but if an operator must ever
  match a screenful to a row, it is the right fix on its own merits. Not filed by me: I do not write
  `OPEN-FINDINGS.md`.
- **`24OPLOG-P1` has the same shape and still no gate.** `H-b44-5`'s other half. Fix property 1 is one line
  in `cmd/superd` and nothing observes it. Next after `A03`-sees-methods.
- **`gates/L2.2` and `gates/wire` were NOT reopened**, so no `CONTRACT.md` change-log row is owed on either.
  `docs/06` §3's reopen precondition was b44's reading of what this work required; it turned out not to —
  the properties live in a new unit precisely because they could not honestly live in those two.

### The queue, in the order I would take it

1. **acceptance of `gates/record-wiring`** once the builder's producer + verifier land (mutants: one per
   gate, and `G-REC-c`'s must be a real defect — a verifier whose error is swallowed, not a deleted call).
2. **`A03` sees METHODS** (`H-b44-3` / `24REC-P4` fix property 4), on its own, so the ledger's move from 14
   is attributable.
3. **`H-r44-2`** — the every-case-skipped class, in `gates/D0`.
4. **`24OPLOG-P1`**'s gate half (`H-b44-5`).
5. `H-r43-1` (structural `DroppedChunk` field) → `H-r37-2` → `24EXAM-P4` → `24RUN-P14` → `24INTENT-P1`.

---

## 8. Tree-wide

*Taken at `a7185d9c`, AFTER the commit that lands the unit and BEFORE this section existed — `just gates` is
an exam-applying target and a commit landed during it is erased silently (measured 2026-07-29). **A report
that certifies the tree is itself part of the tree, and the certification always predates it.***

**`just gates` ⇒ 53 ok / 2 FAIL** (`grep -c '^ok'`, not `| tail`, which truncates the count):

| package | verdict |
|---|---|
| `gates/antipattern` | **FAIL — expected.** `A03` = **exactly 14**, counted from the failure body, unchanged, none of them mine. The committed governance-precedes-consumer ledger; it discharges on production callers, never by greening it. |
| `gates/record-wiring` | **FAIL — the correct starting state.** All three gates RED, each for its own property, `10.517s`. |
| everything else | `ok`, **including `gates/D0` (`284.337s`)** — red at HEAD for the last two rounds, green here (§4). `gates/L2.2` and `gates/wire` both `ok` and untouched. |

**Zero `SKIP` lines tree-wide** (`just gates` counts a SKIP as `ok` — `24MUT-P7` — so the sweep is checked
for them explicitly, not assumed).

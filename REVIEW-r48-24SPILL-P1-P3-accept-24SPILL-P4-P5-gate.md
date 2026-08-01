# REVIEW r48 — `gates/operator-log` amendment 1 ACCEPTED (6/6), and the two live `24SPILL` rows gated RED

*Reviewer round r48, 2026-08-01. HEAD at start `19645cba`. Commits: `66de1537` (three mutants),
`22fcada2` (two new gate units). Builder report under review: `REPORT-24SPILL-P1-P3-builder.md` (b50).*

---

## 1. ACCEPTANCE — `gates/operator-log` amendment 1 is DONE

`G-OPLOG-c` and `G-OPLOG-d` were added to a frozen unit last round and went green on b50's fix. They had no
mutants, so the unit was not done. Three written, and **the pass is the evidence, not this file**:

```
$ sh scripts/mutants.sh --apply-all gates/operator-log
  goplog-a-24oplog-p1-as-it-shipped.sh: RED  (gate TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice caught it, -tags 'gate'; GREEN before the mutation)
  goplog-a-only-stdout-is-wired.sh: RED  (gate TestGOPLOGa_TheSupervisedChildsDescriptorsAreNotTheNullDevice caught it, -tags 'gate'; GREEN before the mutation)
  goplog-b-a-pipe-nobody-drains.sh: RED  (gate TestGOPLOGb_TheSupervisedChildsOutputArrivesSomewhereTheProductPutIt caught it, -tags 'gate'; GREEN before the mutation)
  goplog-c-24spill-p1-as-it-shipped.sh: RED  (gate TestGOPLOGc_TheProductDoesNotWriteAMissionDocumentsIdentityIntoTheClear caught it, -tags 'gate'; GREEN before the mutation)
  goplog-c-opaque-renders-the-value.sh: RED  (gate TestGOPLOGc_TheProductDoesNotWriteAMissionDocumentsIdentityIntoTheClear caught it, -tags 'gate'; GREEN before the mutation)
  goplog-d-24spill-p3-as-it-shipped.sh: RED  (gate TestGOPLOGd_AnUnopenableSinkDoesNotStopTheApplianceSilently caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**The three new mutants, and why each is a defect someone could ship rather than theatre:**

| mutant | what it removes |
|---|---|
| `goplog-c-24spill-p1-as-it-shipped` | **One token at the call site.** `%v` stays; only the ARGUMENT changes, from the `opaque.Ref` back to the raw pipeline output. This is the edit that suggests itself to anyone debugging an ingest failure at 2am — the withheld form is unsatisfying to read, so print the thing itself. The compiler does not object; `%v` of a string is as legal as `%v` of a `Ref`. |
| `goplog-c-opaque-renders-the-value` | **Nothing at either call site.** `opaque.Wrap` is still there, `Reveal()` still has its two legitimate callers, the phrase *"mission-derived value withheld (24SPILL-P1)"* is still in the output, and the value is on the end of it. A reviewer grepping for the mechanism finds it. This is the one that gives `core/opaque` an effect-level observer, and it is the answer to half of `H-b50-6`. |
| `goplog-d-24spill-p3-as-it-shipped` | **Both arms of the disjunction**, replaced by b49's own `log.Fatalf`. It has to be both: removing only the fallback would leave the SAY-WHY note and the gate would be green and RIGHT to be. A mutant that killed one arm would be testing the reviewer's preference rather than the contract's clause. |

`G-OPLOG-a`/`b` stayed green under the `c`/`d` mutants and vice versa, which is what makes each mutant an
isolation rather than a general breakage.

---

## 2. TWO OPEN ROWS GATED, BOTH RED AT HEAD

### `24SPILL-P5` (OPEN · REVIEWER) → `gates/opaque` — **RED**

`G-OPQ-a` crosses `{route} × {container} × {exported, UNEXPORTED}` and prints the matrix.
**128 of 246 informative cells disclose at HEAD**, across every fmt verb, `fmt.Sprint`, `log.Logger.Print`
and `text/template` — every one of them a container that reaches the `Ref` through an unexported name.

Four clauses do the work, and three of them exist because a green here is otherwise free:

- **Anti-vacuity 0 — the subject must actually hold the secret.** Every assertion is an ABSENCE, so the gate
  first uses `Reveal()` to prove there is a value to hide. Without it, a `Wrap` that stored nothing passes
  perfectly.
- **The control is PER CELL.** `json.Marshal` of a struct with an unexported field is `{}` for the plain
  carrier too — that cell proves nothing and is reported **UNINFORMATIVE**, never as a pass. 24 cells are.
- **The detector is not literal-only.** `%x` hex-encodes a struct's strings, and hex is disclosure.
- **Anti-vacuity on the axis the defect lives on.** The gate is INCONCLUSIVE if **no UNEXPORTED-field cell
  was informative**. This is the clause that stops the exact regression `24SPILL-P5` is, and it is aimed at
  the reviewer as much as the builder.

The two matrices are instantiated from **one generic function**, so subject and control cannot drift apart
by hand-editing one list.

`G-OPQ-b` (the handle is not a confirmation oracle) is **GREEN** at HEAD: two separate processes gave the
same value different handles. It is written down in the contract as a **necessary, not sufficient**
condition — a keyed MAC passes, `sha256(v)` fails, and the gate does not claim more than that.

### `24SPILL-P4` (OPEN · BUILDER, "gate first: REVIEWER") → `gates/knowledge-spill` — **RED**

`G-KSP-a` never names the failing table. It enumerates the storage objects **the product created in its own
store file**, removes each in turn, and asks the ordinary question again. The corpus is built by
`scripts/ingest.sh` — the already-frozen ingestion seam — so no chunk id is manufactured by the gate.

```
after Open   corpus_chunk_source          table  -> Retrieve       ***LEAKS***
    knowledge: loading per-source locators for chunk
    "d8b0be50305f290af3aabcf38f82c92859dc4df20520a542be722d6f44b38308":
    SQL logic error: no such table: corpus_chunk_source (1)
```

---

## 3. ⚠️ A MEASURED CORRECTION TO `24SPILL-P4`, WHICH THE OPERATOR SHOULD SEE

**`24SPILL-P4`'s transcript shows the leaked chunk id as `corpus:OPORD-…-20260801.pdf#1` — a filename.
Against the product's own ingestion, a `corpus_chunk` id is `sha256(chunk text)` (`ingestion/ingest.py:144`),
which is what this gate measured.** The row's stated harm ("a document identity coming to rest in
plaintext") is not what the product leaks here. Three consequences:

1. **A gate built around a canary planted in a document's NAME would have been GREEN on the id half of its
   own row.** I wrote that gate first and measured it green (§5). The fix was to harvest the identifiers
   from what the product itself returned. **This is `24SPILL-P5`'s trap one level down: the natural fixture
   holds fixed the very axis the defect lives on.**
2. **The finding survives, on b50's own argument.** `core/opaque` keys its handle under a per-process CSPRNG
   key precisely because *"a bare digest of a document filename is low-entropy enough to confirm by
   guessing."* An unkeyed `sha256` of a chunk's text is the same object — a confirmation oracle over corpus
   membership. LOW-on-reach stands; the value is a weaker secret than the row states and a real one.
3. **`doc id` and `provenance` ARE filenames**, and the same `fmt.Errorf` habit applied to a chunk's source
   would put them on `target.log` verbatim. The gated property covers all three for that reason.

I do not edit `OPEN-FINDINGS.md`. `gates/knowledge-spill/CONTRACT.md` §5 is the durable record.

---

## 4. THE BUILDER'S `## HOLES` — every one resolved or deferred with a reason

**`H-b50-6` — `core/opaque` has no gate and no contract. RESOLVED.** `gates/opaque` exists, `G-OPQ-a` is RED,
and `goplog-c-opaque-renders-the-value` gives the type an effect-level observer inside an already-accepted
unit as well. The builder called this *"the single highest-value gate this round could be given"* and it was
right; the prover then measured the exact defect it feared, before the gate existed.

**`H-b50-7` — the class is closed by DISCIPLINE at two call sites, not by a wall. CONFIRMED FALSE AT THREE,
and now gated.** `G-KSP-a` demands the property one package earlier than the builder placed it. **The blocker
the builder named does not block this half:** it said the durable fix needs `DroppedChunk.ID` to become a
`Ref` at its source type, and that struct is frozen by `gates/known-set` §4. `G-KSP-a` requires no struct
reshape — an error that names the operation and carries a handle or an opaque reference instead of the
identifier is green. The `DroppedChunk` reshape remains an operator/queue question and is not gated.

**`H-b50-3` — "`H-oplog-4`'s deferral CAN NOW BE LIFTED". REFUTED, by this round's own two gates.** The claim
rests on *"`target.log` no longer carries mission payload"*. That premise is **false at HEAD**: `G-KSP-a` is
RED on an identifier reaching that exact file, and `G-OPQ-a` is RED on the wall that was supposed to keep it
off. The deferral stands **until both are green**, at which point the builder's reasoning becomes correct and
should be re-read then. This is the one place I disagree with b50 on a matter of fact, and the disagreement
is measured rather than argued.

**`H-b50-1` — `dropped`'s only rendering is now opaque, so KS-1(a)'s practical discharge depends on
`24GUARD-P3` landing. ACCEPTED, and the dependency is the improvement.** `target.log` is readable only with a
terminal and `docs/00` §5 forbids one, so it was never the operator's channel — the builder's argument is
right. **What it costs is worth stating plainly: nothing now asserts that a dropped-chunk refusal reaches any
operator-visible channel at all.** That is `24GUARD-P3`'s row and I have deliberately not gated it here,
because gating it would foreclose the resolution that row routes to the operator. **The builder was right to
name this as the decision it was least sure of, and right to make a masked dependency explicit rather than
leave it behind a line nobody could read.**

**`H-b50-2` — the mission LABEL still reaches `target.log` in the clear. DEFERRED, and the builder was right
to fix neither site. VERIFIED, not accepted:** `gates/L2.3/mutants/g-l23j-refusal-half-provisions.sh:33` does
pin `log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)` **verbatim, in its
over-apply guard** — so touching `main.go:324` rots a reviewer's mutant. **The reason for deferral is not the
mutant, though: it is that the question is genuinely open.** `core/opaque`'s own perimeter sentence says a
value is mission-derived if *"determined by the operator's corpus **or mission**"*, which covers a mission
label; the row's enumeration ("paths, filenames, chunk and document IDs") does not. **The perimeter as
written and the perimeter as shipped disagree, and which one is right is an operator call** — a boot line
saying which mission is provisioned may be exactly what a recovering operator needs. **Gating it would
foreclose that answer, so I have not.** Recorded below as `H-r48-1`. If it lands, the mutant re-authoring
lands with it.

**`H-b50-4` — `superd-boot.log` is a new run-dir artefact and nothing gates it. DEFERRED with a route, not
waved through.** Its bound, its mode and its condition-only behaviour are argued in the source and asserted
nowhere. **It should be gated by `24SPILL-P2`'s unit rather than by a clause bolted onto `G-OPLOG-d`** —
`24SPILL-P2` is the unbounded-sink row, this is a second sink with a bound, and splitting one property
across two units is pass 79's named failure. Owed next reviewer round alongside `H-oplog-4`. Recorded as
`H-r48-2`.

**`H-b50-5` — the HTTP response body now carries a handle prefix, quoted by three gates and two mutants in
prose only. VERIFIED AND CORRECT.** I checked all six occurrences of `ingest refused (fail-closed)` under
`gates/`: `gates/zeroize-staging/g_stg_staging_path_survives_test.go:9` and `:131` (a comment and the text of
a `t.Errorf` failure message), `gates/zeroize-plaintext/g_pt_no_follow_test.go:25`, that unit's
`CONTRACT.md:244`, and two mutant header comments. **Not one is an assertion.** The builder's claim held.

---

## 5. MY OWN ERRORS, NAMED

**1. I shipped a green `G-KSP-a` and nearly kept it.** The first version removed each storage object
**before** `knowledge.Open`. `Open` creates the corpus schema idempotently, so every dropped table came back
empty and the read path never noticed — 8 objects, 4 errors, all from FTS shadow-table corruption, none
carrying an identifier. **It was green on a live finding, and it looked thorough while being so**: a printed
matrix, a control, an anti-vacuity clause. What caught it was reading the matrix rather than the verdict
(r39). The fix was a second "when" — remove the object **after** Open, which is the "already-migrated store"
the row's own transcript describes. **Both families are kept, and the before-Open family is retained
precisely because it documents that the product self-repairs that fault.**

**2. My first detector would have been green on the id half of its own row**, for the reason in §3: I planted
the canary in a document's NAME, and the product's chunk id is a content hash. I had written `24SPILL-P5`'s
gate — whose entire subject is *the natural fixture holds fixed the axis the defect lives on* — in the same
sitting, and then did it myself one unit later.

**3. Both new contracts were authored AFTER the code existed**, which is the discipline this loop is built
to prevent. Each declares it in its own §0 rather than in a footnote, with the mitigation stated so it can be
checked: `gates/opaque` derives its case list from the row's matrix and freezes a surface that **deliberately
omits `Format` and `String`** (a gate asserting `Format` exists would have been green on this defect and
would forbid the fix); `gates/knowledge-spill` names no table, no function and no error string.

**4. I ran `uv run python -m ingestion` from a stale helper**, which created a `.venv` and a `uv.lock` in the
working tree. Both removed; the correct entry point is `scripts/ingest.sh`, the seam `gates/L2.4` froze.
Noting it because a gate that provisions a virtualenv into the repo is a gate with a side effect.

---

## 6. HOLES

- **`H-r48-1` — the mission LABEL's status is undecided and both readings are defensible.** `core/opaque`'s
  perimeter says "corpus **or mission**"; `24SPILL-P1`'s enumeration does not include a label. Not gated,
  because a gate would pick the answer. Operator's.
- **`H-r48-2` — `superd-boot.log` is ungated** (bound, mode, condition-only). Route: `24SPILL-P2`'s unit.
- **`H-r48-3` — `G-OPQ-b` is a NECESSARY condition and the contract says so.** Two processes disagreeing does
  not prove a handle is unguessable. A per-boot key that is written to disk would pass it. Recorded rather
  than papered over.
- **`H-r48-4` — `G-KSP-a`'s identifier floor (12 characters) errs toward NOT reporting a leak.** That is the
  unsafe direction, taken to stop a short doc id matching sqlite's error vocabulary and making the gate a
  random red. The control and the anti-vacuity clause are what make it survivable.
- **`H-r48-5` — dropping `corpus_chunk` after Open produces `no such table: corpus_chunk` and dropping it
  BEFORE Open produces no error and no chunks, silently.** An ask that returns nothing because its corpus
  table was recreated empty is a different row from this one (it is a truthfulness question, not a spill),
  and I have not opened it. Named so it is on the record and not rediscovered.
- **`H-r48-6` — 33 files under `gates/` are not `gofmt`-clean**, pre-existing and not mine (the builder
  reported the two `cmd/scd` ones at §5.3). Nothing in the exam looks at this, and `gofmt -l` exits 0 either
  way. Neither of my new files is among them.
- **`H-r48-7` — I did not re-run `--verify-applies` tree-wide.** This round added no product code, so it is
  not a rot event; the r46 census's ten outstanding mutants and the five `gates/guard-output` rotations the
  builder measured as set-identical to its parent are unchanged and still owed.

---

## 7. WHERE THE LOOP IS

**The builder is unblocked and has two RED gates.** `gates/opaque` `G-OPQ-a` (`24SPILL-P5`) and
`gates/knowledge-spill` `G-KSP-a` (`24SPILL-P4`). Both name properties, neither names a mechanism, and both
have controls that go red if the property is satisfied by removing the thing rather than protecting it.

`gates/operator-log` is DONE, `24SPILL-P1` and `24SPILL-P3` are closed with a 6/6 mutant pass behind them.

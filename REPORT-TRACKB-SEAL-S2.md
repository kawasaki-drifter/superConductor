# REPORT — TRACKB-SEAL Session 2 (builder)

**HEAD at start:** `fea9ceaf` · **HEAD at end:** `48641612` · branch `main`, tree clean at both ends.
**Directed by:** `REVIEW-r58-widen-scan-destination-perimeter-accept-trackb-seal-s1-gates.md` — one hard stop
with a named remediation (§2.3), and one fix-property left explicitly to the builder (§6, item 1).
**Nothing under `gates/` was touched.** Two commits, both product source.

---

## 1. What I built

| | |
|---|---|
| **`da262d3c`** | **The named remediation.** `Store.Query` (`store.go`) scans `record.seq` through `intCell` instead of into a `*int64`, joining the two readers `85ccaf3b` had already routed. `gates/scan-destination` `G-CELL-b` goes GREEN; the unit is 4/4. |
| **`48641612`** | **`24SPILL-P8`'s remaining fix-property.** The frozen class rule — which r58 MEASURED false — corrected at all four product sites that state it, plus the session-1 builder measurement's header. Comments only; no executable line changed. |

### 1.1 The rule, as it now reads

> **A SCAN DESTINATION THAT RECEIVES A STORED CELL MUST BE OF A TYPE THE EXAM HAS MEASURED CLEAN AGAINST
> THIS DRIVER. BELONGING TO `sql.Scanner` CLEARS NOTHING, AND NEITHER DOES ANY OTHER PROPERTY YOU CAN READ
> OFF A TYPE'S NAME.**

Both superseded revisions are kept in the comment with the measurement that killed each, because each was
believed when it was written and the provenance of a corrected comment is the only thing that stops the
correction being re-corrected back. They are **the same mistake, twice, in the same direction**: revision 1
(*"whenever the destination is NUMERIC"*) and revision 2 (*"a `string` or a `sql.Scanner`"*) each stated the
perimeter as a **property of the destination's type**, when the mechanism has no such property. The comment
now says that in as many words, which is the part a future contributor will actually grep.

Three things are recorded alongside it that a reader would otherwise get wrong from the matrix alone:

- **"Clean" is a claim about the ERROR TEXT and nothing else.** `string`, `[]byte`, `any`, `sql.RawBytes`
  and `sql.NullString` are clean because they ACCEPT the cell — the bytes still flow into the program,
  which is what a read is for. The rule bounds what `database/sql` composes into a **failure**.
- **An in-package `sql.Scanner` is not cleared by its interface either.** `intCell` is clean because `Scan`
  and `parse` withhold, and `G-CELL-c` drives that against a real poisoned store. A Scanner that
  *delegates* to `sql.NullInt64` discloses while reading as a careful fix.
- **Do not copy the matrix anywhere as a list of names.** It is a photograph of a measurement whose only
  authority is that `G-CELL-b` takes it again every run and hard-stops INCONCLUSIVE on an unmeasured type.

## 2. The gates' state, and the exact commands

```
$ go test -tags gate ./gates/scan-destination/ -v
--- PASS: TestGCELLa_EveryCorpusReadScanDestinationIsOnTheMeasuredSafeSide (0.01s)
--- PASS: TestGCELLb_EveryStoredCellDestinationIsOnTheMeasuredSafeSide     (0.01s)
--- PASS: TestGCELLc_NoStoredCellReachesTheErrorTextOfAnyExportedRead      (0.20s)
--- PASS: TestGCELLc2_EveryExportedStoreMethodIsDrivenOrDeclaredNotARead   (0.00s)
ok  	superconductor/gates/scan-destination	0.434s
```

Four `--- PASS` lines, no `SKIP`, and an `ok <package> <seconds>` line — read from `-v` rather than from the
exit code, for the reasons in `operational-gotchas`.

The census row that was red now reads:

```
Query   store.go:459  &seq  <- seq   SAFE (in-package sql.Scanner — behaviour driven by G-CELL-c) STORED CELL
```

```
$ sh scripts/mutants.sh --apply-all gates/scan-destination
  gcell-a-a-column-that-reads-as-a-flag.sh: RED                     (GREEN before the mutation)
  gcell-c-a-scanner-that-delegates-to-database-sql.sh: RED          (GREEN before the mutation)
  gcell-c2-a-new-exported-read-nobody-drives.sh: RED                (GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).

$ sh scripts/mutants.sh --verify-applies gates/scan-destination
all 3 recorded mutant(s) in gates/scan-destination still apply

$ sh scripts/mutants.sh --verify-coverage gates/scan-destination
MISSING mutants for: TestGCELLb_EveryStoredCellDestinationIsOnTheMeasuredSafeSide
```

**That `MISSING` line is the debt r58 recorded as owed, and it is now PAYABLE:** `G-CELL-b` was red at HEAD,
and a mutant cannot be written against a red gate (`H-r38-4`). It is green now. Writing it is the
reviewer's, at acceptance.

**Scoped sweep — 64 gate packages, `gates/D0` excluded because it is tree-mutating:**

```
$ go list -tags gate ./gates/... | grep -v '/gates/D0$' > /tmp/pkgs.txt      # 64 packages
$ go test -tags gate -p 1 -count=1 $(cat /tmp/pkgs.txt | tr '\n' ' ')
63 ok · 1 FAIL — gates/antipattern, TestA03_NoTestOnlyExports, **14 entries, unmoved**
```

The A03 ledger at 14 is the standing expected-RED (`a03-red-is-expected-ledger`); I counted the entries
rather than trusting the count.

Also green, run scoped before the sweep: `knowledge-spill`, `STORE`, `L2.2`, `record-wiring`, `worthalook`,
`retraction`, `rest-plaintext`, `durable-channel`, `zeroize-plaintext`, `L2.3`, `opaque`,
`provision-reopen`. Plus `go build ./...` (via `if out=$(…)`, never piped to `head`) and
`go test ./services/knowledge/ ./cmd/scd/`. `gofmt -e -l` names neither file I edited.

**Rot: ZERO new, measured differentially rather than assumed.** See `H-S2-2` — the eight rotted mutants at
HEAD are *all* present at the parent commit.

---

## 3. `## HOLES`

### H-S2-1 — `CONTRACT.md` §8.5's delivery probe is a census of one, and the caller it missed does NOT drop the error

**This is the finding of the session, and it is against the gate unit's contract — so it is the reviewer's
to land, not mine to edit.**

`gates/scan-destination/CONTRACT.md` §8.5, `REVIEW-r58` §2.3, and **`G-CELL-b`'s own failure text** all
state the same sentence:

> *"`cmd/scd/worthalook.go:36` is the **only** production caller of `Store.Query`, and it **drops** the
> error … so nothing composed here reaches a channel today. This is a RULE finding, not a live spill."*

`grep -rn '\.Query(' cmd/ services/ api/` falsifies "only" in one line. **`cmd/scd/main.go:719`,
`handleTransparency`, is a second production caller and it does the opposite of dropping the error:**

```go
entries, err := s.store.Load().Query(r.Context(), knowledge.Query{Limit: knowledge.MaxLimit})
if err != nil {
	http.Error(w, err.Error(), http.StatusInternalServerError)
	return
}
```

**Measured, not read** (throwaway probe, driven through `httptest` against a real store, deleted before the
commit — its transcript is here because the file is not):

```
PROBE P1a — status 500
PROBE P1a — response body: "knowledge: query: sql: database is closed"
```

`Store.Query`'s composed error text, verbatim, into an HTTP response body on the app-facing API.

> ⭐ **A DELIVERY PROBE IS A CENSUS, AND A CENSUS OF ONE IS THE SHAPE THIS UNIT EXISTS TO CATCH.**
> `24SPILL-P9`'s row is *"a fix at one site is a hypothesis about a CLASS — applied to the class's
> MEMBERSHIP rather than its predicate"*, and r58's own §2 is *"a census whose predicate excludes a member
> reports the class clean"*. This is that law turned on the **severity argument** instead of on the
> perimeter: the bound was computed from an enumeration of callers, the enumeration was short, and nothing
> re-derives it.

**What actually bounds this destination, measured (probe P1b):**

```
INSERT INTO record (seq,…) VALUES ('STORED-CELL-CANARY-/missions/kingfisher/CLASSIFIED-annex-J-91cc7d.pdf',…)
  → datatype mismatch (20)          — nothing stored; the cell afterwards: no rows in result set
```

`record.seq` is `INTEGER PRIMARY KEY AUTOINCREMENT`, a rowid alias, and SQLite enforces it — unlike every
plain-INTEGER column around it, where affinity is not a constraint (`24SPILL-P7`'s own premise). **So the
verdict "rule finding, not live spill" survives — but for a completely different reason than the one
recorded, and the recorded reason is the one a future reader will rely on.** The real bound is a schema
property one `ALTER TABLE` from ending, which is exactly the position the safe-side rule exists to refuse.
Both facts are now in the product comment at the fix site so the next reader gets the true one.

**Suggested contract correction (the reviewer's pen):** §8.5's delivery paragraph, and the matching
paragraph in `g_cellb_stored_cell_census_test.go`'s failure text, should say *the schema is the bound and
the channel is open*, not *the channel is closed*.

### H-S2-2 — eight rotted mutants at HEAD, none of them this session's, and no round records them

The standing law is that every fix is a candidate rot event, so I swept. **Committed tree, one unit per
invocation** (`--verify-applies gates` at the root checks nothing and exits 0):

```
gates/STORE/gstorep-construction-demands-a-provisioned-store.sh
gates/STORE/gstorep-the-unprovisioned-answer-is-cached-at-construction.sh
gates/artefact-binding/g-ab-a-the-engine-holds-the-tag.sh
gates/artefact-binding/g-ab-a-unwire-the-binding.sh
gates/compute/g-compd-unsandboxed.sh
gates/record-wiring/grec-f-the-writer-gets-its-own-cheaper-walk.sh
gates/verbs-substance/gvsub-e-crossprompt-stamp.sh
gates/zeroize-staging/g-stg-c-the-fourth-half-observes-nothing.sh
```

**I did not conclude they were mine or not-mine from the file list — I measured it.** `git clone` to
`/tmp`, `checkout fea9ceaf` (the parent), identical sweep, `diff` the two sets:

```
HEAD rot count: 8 · parent rot count: 8 · diff: IDENTICAL — this session caused ZERO new rot
```

Two of them (`gates/record-wiring`, `gates/STORE`) sit on files I edited this session, which is exactly the
case where "it appeared after my commit" would have been a plausible and wrong conclusion.

**The debt was declared ZERO at r57** (`MEMORY.md`: *"✅ THE ROT DEBT IS ZERO (r57, `60dda4f1`)"*). It is 8
at `fea9ceaf`. Neither `REPORT-24LOADOUT-P5-P6-P7-builder.md` nor `REVIEW-r58` records a rot sweep finding
them. **This is `H-r46-1` producing its next instance** — *every fix is a candidate rot event for every
mutant in the tree, and nothing in the loop notices* — and the eight are now written down. Re-authoring
them is the reviewer's lane (`gates/`); the census is the contribution.

### H-S2-3 — every exported store read has its error text wired to an HTTP response body, not only to `target.log`

Following `H-S2-1` to its class rather than its instance. `cmd/scd` composes `err.Error()` into an
operator-visible channel at **34** sites; the two that matter to this unit are adjacent:

| | |
|---|---|
| `main.go:708` `handleLibrary` | `Retrieve`'s error → `http.Error(w, err.Error(), 500)` |
| `main.go:721` `handleTransparency` | `Query`'s error → `http.Error(w, err.Error(), 500)` |

`gates/scan-destination`'s contract frames the channel throughout as `runDir/target.log` (§8.1: *"plaintext,
0644, on the volume carrying the sealed store"*). **There is a second channel, it is the app-facing HTTP
API, and it takes the error text of BOTH exported reads.** `Retrieve` is safe there today only because
`corpusReadError` + `intCell` already made it so — i.e. the fix that closed the log also closed this, by
luck of being at the composition rather than at the channel.

That is an argument *for* `G-CELL-c` being the load-bearing arm of the unit, and worth stating in the
contract: **`G-CELL-c`'s "no stored cell reaches the error text of any exported read" is the only arm whose
property holds regardless of which channel the error is later handed to.** A census over destinations plus
a channel-specific severity argument is two things that can each be right while the pair is wrong.

*(Not inflating it: `/v1/transparency` exists to serve the record's envelopes to the operator's own app, so
for `record` columns the incremental disclosure of a cell in an error body is small. The point is the
mechanism and the class, not this endpoint's audience — and `provision`/`compute`/`verbs` compose the same
way onto the SSE, which `24SPILL-P9` already owns.)*

### H-S2-4 — `any` is on the measured-clean side, and it is clean for a reason that does not generalise

`G-CELL-b`'s matrix reports `any` as *"accepted the value (no error at all)"*, so a destination declared
`any` is CLEARED by the census. That is a true measurement of the error text: a scan into `any` cannot fail,
so `database/sql` composes nothing.

But **it is clean by never failing**, not by withholding — the cell lands in an `any` and whatever the
caller does with it next (`fmt.Errorf("%v", …)` two frames up) is outside the census. The mitigating fact,
which is why I am recording this rather than claiming a hole in the gate: **`G-CELL-c` drives every
exported read by effect and would catch the disclosure wherever it was composed.** So the unit as a whole
is not blind — the *census arm* is, and it clears with a reason that reads stronger than it is. The
reviewer may want the matrix to mark `any` differently from `string`, since they are clean for
categorically different reasons. **I did not touch the gate.**

### H-S2-5 — a false-green shape I walked into myself, worth adding to the operational record

Running the scoped sweep I wrote `pkgs=$(go list …); go test -tags gate -p 1 $pkgs`. **zsh does not
word-split an unquoted `$var`**, so `go test` received all 64 package paths as ONE argument, tested nothing,
and printed:

```
# superconductor/gates/L0/l01
superconductor/gates/L0/l02
superconductor/gates/L0/l03
…
```

— which reads exactly like *one build failure followed by a list of packages*, i.e. like a real result.
There was no `ok <package> <seconds>` line anywhere, which is the only tell, and it is the same tell as the
`no packages to test` hole already in the gotchas. **The `$(cat file | tr '\n' ' ')` form is what actually
splits.** The zsh note is in the gotchas; that it can *manufacture a plausible-looking failure report* out
of a run that never happened is not.

---

## 4. What I think is wrong in `gates/`, with the argument

**One item, `H-S2-1`:** `CONTRACT.md` §8.5 and the corresponding block in
`gates/scan-destination/g_cellb_stored_cell_census_test.go` assert a fact about the product
(*"`cmd/scd/worthalook.go:36` is the only production caller"*) that is measurably false, and use it to bound
the severity. The *verdict* it supports (rule finding, not live spill) is still correct, for the schema
reason in `H-S2-1`. So this is a wrong reason under a right conclusion — the shape this repository has
already paid for twice in this very file's subject matter (`c11942a7`, *"the comment gave a REASON and the
reason was false"*; and r58's own §2.1, *"the exclusion was reasoned, written down, and wrong"*).

I have not edited either file. The argument is here; the row is the reviewer's.

**Nothing else.** `G-CELL-b`'s perimeter, its arity self-check and its two anti-vacuity halves all behaved
exactly as §8.3 says they do while I worked against them — including printing the full matrix on the pass,
which is what let me verify the fix landed on the right side rather than merely stopping the failure.

---

## 5. State at the end

- `gates/scan-destination` **GREEN 4/4**, 3/3 recorded mutants RED, `G-CELL-b`'s mutant **MISSING and now
  writable** — owed at acceptance.
- 63/64 gate packages green; `gates/antipattern` the standing expected-RED A03 ledger **at 14, unmoved**.
- `gates/D0` **not run** (tree-mutating, and I committed during the session). It is owed a run on a
  quiescent tree by whoever next has one.
- Tree clean, `--exam-residue` rc 0, no `temp-mutant` commit in `git log`.
- **TRACKB-SEAL's remaining scope is untouched by this session** — this closed the S1 debt and
  `24SPILL-P8`, not the standing property. `24SPILL-P9` (the second Ollama client) and the P14/P15 off-box
  legs are still open under it.

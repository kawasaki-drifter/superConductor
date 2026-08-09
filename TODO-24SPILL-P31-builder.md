# TODO — 24SPILL-P31 / `gates/corpus-schema`

**Unit:** `gates/corpus-schema` (authored r70, gate-first, committed at `9c784601`).
**Finding:** `OPEN-FINDINGS` `24SPILL-P31` (MED) — ⭐ *A CHECK ANCHORED ON AN UNATTESTED DECLARATION IS A
CHECK THE ATTACKER RE-AIMS.*
**Property (§2 P-a):** the structure the citing path resolves through must be one this appliance **DEFINED**,
not one it **FOUND**.

Measured starting state (this box, `go test -tags gate ./gates/corpus-schema/`):

```
--- FAIL: TestGSchA_ASubstitutedDeclarationDoesNotChooseWhichAttestedDocumentAnswers (9.98s)
--- FAIL: TestGSchB_AChecksOwnAnchorMayNotBeTheAttackersSentence (7.72s)
--- FAIL: TestGSchC_TheSameDeclarationInsideTheProvisioningArtefact (1.93s)
    (G-SCH-d green)   FAIL  superconductor/gates/corpus-schema  31.4s
```

That is exactly the state `CONTRACT.md` §4 predicts, so the gate is measuring what it claims to.

---

## The shape of the fix, decided before writing it

1. **THE AUTHORITY IS `knowledge.Open`'s OWN SCHEMA, AND IT IS ONE CONSTANT.** `corpusIndexDDL` moves out of
   `store.go`'s schema literal into `corpus_schema.go`, and `migrate()` builds the schema **from that
   constant**. The authority and the act that establishes it are then the same string by construction — a
   second hand-written copy would be free to drift, and a drifted authority re-declares every honest mission
   back to a shape the product no longer creates. §3.2 is satisfied: it lives in the BINARY, never inside the
   artefact it certifies.
2. **THE ANSWER IS REPAIR-AND-REPORT, and the repair does not read the attacker's sentence.** On a
   declaration that is not this build's: `DROP` the structure that was FOUND, `CREATE` the one this appliance
   DEFINES, rebuild it from `corpus_chunk`, and re-verify — both that the stored declaration is now ours and
   that the index agrees with the content table **our** declaration names. §2 P2 is met structurally, not by
   luck: the content table is named by the product constant, so `content='sc_shadow'` is never consulted.
3. **DETECT FIRST, THEN REPAIR, THEN PUBLISH** — `gates/corpus-index` §3.1's rule, unchanged. An
   unconditional re-declaration would green every arm and spend the intrusion signal.
4. **ONE SEAM CALL SITE, BOTH SEAMS.** The call goes inside `takeCorpusIndexCustody`, which is already called
   from `checkSealedMission` (open) and `ReopenCorpus` (promotion). It runs BEFORE `fts5Tables` and therefore
   after `checkSealedCorpus`/`corpusExtent` have put `corpus_chunk` beside its attestation — the rebuild
   source is CHECKED, not merely found.

## 🚨 The rot perimeter, worked out BEFORE the first edit

Every fix is a candidate rot event for every mutant in the tree (`H-r46-1`). `gates/corpus-index`'s four
mutants all patch `services/knowledge/corpus_index.go` and their anchors are:

| mutant | anchor that must survive |
|---|---|
| `g-idx-a` | the exact `('integrity-check', 1)` line; `('integrity-check', 0)`; `VALUES('rebuild')`; `s.publishCorpusIndexFinding(finding)`; `tables, err := fts5Tables(ctx, s.db)` |
| `g-idx-b` | same `('integrity-check', 1)` line |
| `g-idx-e-…-unconditionally` | `if fts5AgainstContent(ctx, s.db, table) == nil {` ×1; `finding := CorpusIndexFinding{Seam: seam, WellFormed: true, Repaired: true}`; **replaces everything from that line to the first `return nil\n}`** |
| `g-idx-e-…-silent` | the exact four lines `if len(finding.Diverged) > 0 { s.publishCorpusIndexFinding(finding) } return nil` |

**Consequences, and they decided the design:**

- The publication block in `takeCorpusIndexCustody` **must stay byte-identical** → the schema custody
  publishes its own finding from its **own function in its own file**, never by widening that condition.
- Nothing may be declared before `finding := …` and used after it → the added call site is a self-contained
  `if err := …; err != nil { return err }` above `fts5Tables`, so the unconditional-rebuild mutant's deletion
  cannot leave an unused variable (**a mutant that stops COMPILING is a mutant that rotted silently**).
- All new code lives in **`services/knowledge/corpus_schema.go`**, which no mutant patches.

Verified before starting: no mutant in the tree (638 scripts) anchors on `corpus_fts`, on `USING fts5`, or on
`store.go`'s schema literal near it (`g22g`/`g22b` anchor on the record triggers).

---

## Items, in order

1. ~~Read the gate, the contract, the finding; measure the RED.~~ **DONE.**
2. ~~Work out the rot perimeter above.~~ **DONE.**
3. ~~**`corpus_schema.go`** — the constant, the defined set, `canonicalDeclaration`, `storedDeclaration`,
   `takeCorpusSchemaCustody`.~~ **DONE.**
4. ~~**`store.go`** — `migrate()` builds the schema from the constant.~~ **DONE.**
5. ~~**`corpus_index.go`** — one call site; `CorpusIndexFinding.Redeclared`; `Operator()` names it.~~ **DONE.**
6. ~~Measure the canonical form against what sqlite actually stores.~~ **DONE** — `corpus_schema_test.go`;
   sqlite stores the statement back without `IF NOT EXISTS` and the round trip holds.
7. ~~`gates/corpus-schema`.~~ **DONE — 4/4.**
8. ~~Neighbours + the full tree.~~ **DONE — 72 ok / 1 FAIL (`antipattern` A03=14, the known ledger).**
   🚨 `gates/scan-destination` `G-CELL-b` WAS RED ON MY FIRST SPELLING and the gate was right — fixed at
   `7acfc157`. 🚨 `gates/zeroize-staging` `G-STG-w` is flaky **at `9c784601` too** → hand-back `H-b71-6`.
9. ~~`--verify-applies`, one unit per invocation.~~ **DONE — 23 units, 328 mutants, ROT: ZERO.**
10. ~~Cost.~~ **DONE — O(schema): 4–9 µs, FLAT from 0 to 20 000 chunks.**
11. ~~`REPORT-24SPILL-P31-builder.md`.~~ **DONE**, incl. all three owed mutants written, run and deleted —
    two of the contract's three §6.5 predictions confirmed, **one measured wrong**.

---

## HOLES

- **H-b71-1 — THE REVIEWER'S r70 PASS IS UNFINISHED AND I BUILT ON TOP OF IT ANYWAY.** There is no
  `REVIEW-r70*.md` in the tree. What exists is five `wip r70:` commits ending at `9c784601`, and
  `gates/corpus-schema/CONTRACT.md` cites "REVIEW r70 §3", "REVIEW-r70 `H-r70-1`" and "`H-r70-2`" as though
  the file were written. `gates/corpus-index/CONTRACT.md`'s new change-log row 2 also records an acceptance
  ("mutant pass 4/4 RED, arms 5/5 green") whose review file does not exist. I took the unit because the gate
  directory is COMMITTED and complete (4 arms, a contract with a frozen change log) and `PROMPT-BUILD` §0
  forbids stalling — but **the builder cannot see the reviewer's hand-backs, and `H-r70-1`/`H-r70-2` are
  cited to a document I cannot read.** If r70 was interrupted mid-pass, the hand-backs it intended for me are
  lost. Nothing in the loop notices an unfinished round; that is the hole.
- **H-b71-2 — THE APPLIANCE STILL ADOPTS AND REPAIRS AN FTS5 INDEX IT DID NOT DEFINE.** `fts5Tables`
  enumerates every `USING fts5` table in the store and `takeCorpusIndexCustody` integrity-checks and rebuilds
  each one. Under P-a's own principle that is the wrong verb for a structure the appliance never defined —
  but it is not on the citing path (`Retrieve` names `corpus_fts` literally), no arm drives it, and
  `gates/corpus-index` §5's new final bullet is the reviewer explicitly REFUSING to gate the opposite. Left
  alone deliberately rather than widened past the contract. Named here so it is a decision and not an
  oversight.
- **H-b71-3 — ONE HISTORICAL DECLARATION MAKES THE VERSION-MOVE BRANCH UNMEASURABLE.** §6.3 asks what happens
  to a mission whose schema legitimately MOVED. The repair shape answers it (re-declare to the current
  definition, rebuild from the attested corpus) but the *discrimination* an operator would want — "this is
  the previous release's declaration" vs "this is nobody's declaration" — needs a list of every declaration
  this product has ever defined, and that list has exactly one element today. A one-element census is
  vacuous, so it is not built. The moment the declaration first moves is the moment to build it. Full
  argument in `REPORT` §6.3.
- **H-b71-4 — THE ATTACKER'S OWN DDL TEXT IS DELIBERATELY NOT REPORTED.** The operator's channel is
  `cmd/scd` writing `.run/scd.log`, which is durable storage OUTSIDE the seal (`H-b69-9`). Composing the
  substituted `CREATE …` text into that line would hand an attacker a chosen-plaintext write to a file the
  seal does not cover — a `24SPILL`-family defect manufactured by the fix for one. The sentence therefore
  names only the PRODUCT CONSTANT `corpus_fts`. The cost is that the operator is told the declaration was
  substituted but not to what; the diagnostic value is in the sealed store, which they still have.
- **H-b71-5 — `sqlite_schema` IS READ AS TEXT, AND THAT IS SOUND HERE FOR A REASON WORTH STATING.**
  `H-b69-6` recorded "it is still a test on text" as an honest limit of `fts5Marker`. It is a **weaker** limit
  here: sqlite RE-PARSES `sqlite_schema.sql` to construct the vtab, so for a virtual table the stored text
  *is* the definition — a declaration that reads as ours behaves as ours. The residual is the reverse
  direction only: a declaration that MEANS the same thing and is SPELLED differently (extra whitespace, case,
  a redundant quote) is treated as foreign and repaired. Cost of that false positive is one rebuild plus a
  log line, and `G-SCH-d` measures no honest mission hits it.

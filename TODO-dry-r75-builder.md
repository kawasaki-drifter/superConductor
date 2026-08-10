# TODO — builder dry pass after REVIEW r74 (`ebbeb06b`)

**PHASE 1 — PLANNING. No implementation, and there is nothing to implement.**

## 0. Which unit — the answer is NONE, and it is measured, not assumed

`PROMPT-BUILD.md` §2: *"The newest `REVIEW-*.md` says which unit is gated and ready."*
`REVIEW-r74` §8 says, in its own words: ⚠️ **"NO NEXT UNIT WAS GATED, AND THAT IS A DEBT."** Both live rows
(`24SPILL-P36` HIGH, `24SPILL-P35` MED) are **`OPEN · REVIEWER` (gate first; then BUILDER)** in
`OPEN-FINDINGS.md`, verified by reading the rows and not the review's summary of them.

So §2's fallback applies: *the next un-built unit in `docs/02` order that has a `gates/` directory, subject
to `BUILD-QUEUE.md`*. Checked, and the answer is still none:

| check | result |
|---|---|
| `go vet -tags gate ./gates/...` | **rc=0, zero output** — every gate package compiles, so no unit's product package is missing. §4's "a newly-gated unit's gates do not compile" state does not exist anywhere in the tree. |
| a census of all 66 `gates/*` dirs for **zero recorded mutants** (a gate-first unit cannot have them) | exactly **one**: `gates/artefact-attestation` — and it is **GREEN** (`ok 3.375s`), i.e. built, not awaiting a build. See `## HOLES` H-dry75-1. |
| `BUILD-QUEUE.md` QUEUED list | Q1–Q4 recorded LANDED; Q5–Q8 are all *reviewer-first* property statements with no gate directory. |
| `BUILD-QUEUE.md` NOT-QUEUED list | L2.5, L5, `asr`, OCR/Whisper, L4 plugin wiring, SE-custody packaging — none may be started. |

**PROMPT-BUILD §2's instruction for this state is to stop and say so.** §0's instruction is to never stall.
Both are satisfied by the precedent this repo already set for a dry pass — builder r27 (`974ca2da`,
*"nothing gated, so both 24SEC-5 fix shapes priced by measurement"*) and `c8e595e2` (frontier dry): **build
nothing, measure that building nothing was correct, and price what the next gate will rest on.**

## 1. The plan, in order

1. **Prove the "nothing is gated" claim rather than assert it** — a full serial `go test -tags gate -p 1
   ./gates/...` sweep. A unit awaiting a builder is a RED unit; the sweep is the only thing that can say so
   about all of them at once. ⚠️ ONE serial invocation, nothing else touching the tree, **no `git commit`
   while it runs** (`gates/D0`'s temp-mutant commit destroys it).
2. **Tree-wide mutant census** (`just mutants`) — read the MISSING set by name, not the exit code.
3. **Price `24SPILL-P36` (HIGH, the row r74 says it would gate next).** Prover pass 104 §1 gives five
   properties (P-a…P-e) and one mechanic. Three questions it leaves open decide the arms, and all three are
   measurable **without writing a fix**: which statement forces the parse; what it costs against the O(db)
   alternatives; and whether the obvious implementation is race-free.
4. **Price `24SPILL-P35` (MED, RED for three passes)** if 3 leaves room — its prover row explicitly asks for
   the cost question to be *"asked afresh rather than inherited"*.
5. `REPORT-frontier-dry-*.md` with the numbers and `## HOLES`.

**All measurement happens in a throwaway `/tmp` clone** (`H-r56-6`: a dirty tracked file anywhere makes rot
reports lie). No product file in the real tree is touched this pass.

## 2. What blocks what

- 1 blocks everything: no commits, and no second `./gates/...` run, until the sweep is finished
  (`H-b60-12` — a comparison sweep is tree-mutating and two concurrent runs manufacture failures).
- 3 and 4 block only the report.
- Nothing blocks 2 except 1's serialisation.

## HOLES

- **H-dry75-1 — `gates/artefact-attestation` has been GREEN with ZERO mutants since 2026-08-02, and it is
  the only unit in the tree in that state.** `--verify-coverage` names all three arms MISSING
  (`TestGAAa_…` / `TestGAAb_…` / `TestGAAc_…`). It was gated at r57, built green by b60, and **b60 filed
  this itself as `H-b60-6` citing `H-r57-1`** — so it is a debt that has been declared twice and paid
  never. Eight days and roughly seventeen reviewer rounds. Not mine to pay (mutants are the reviewer's, at
  acceptance), and *not hidden* — the machinery reports it on every `just mutants` — which makes it the
  cheapest thing on the reviewer's board.
- **H-dry75-2 — `OPEN-FINDINGS.md`'s Status column is materially stale, and it is the file the fallback
  rule in `PROMPT-BUILD.md` §2 is adjacent to.** `24SPILL-P30`…`P34` are all still `OPEN · REVIEWER` though
  every one is fixed, gated, mutant-certified and accepted; `24SPILL-P6/-P7/-P9/-P10/-P11` still read
  `OPEN · BUILDER (gate first: REVIEWER)` though r51/r52 accepted them. A builder that trusted the Status
  column instead of the newest `REVIEW-*.md` would start work on five already-closed rows. It is Dave's
  file (r74 §5 records the same constraint for `H-b76-3`), so this is flagged and not touched.
- **H-dry75-3 — the builder lane is empty and only the reviewer can fill it.** Both live rows are
  gate-first. This is the second consecutive round with no product work available to a builder, and the
  gap is not a lack of findings (nine in the `24SPILL` corpus family) but a lack of gates. Recorded because
  it is a property of the loop's shape, not of this pass.

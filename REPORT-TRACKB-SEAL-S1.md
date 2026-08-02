# REPORT — TRACKB-SEAL Session 1 (plaintext AT REST)

**Mode:** ATTENDED, operator-led (Dave). The loop is retired to scheduled-only (`docs/03` §7).
**Authority:** `docs/00` §1/§3 > `docs/02` > `SESSION-TRACKB-SEAL.md`.

---

## Exit criteria — status

| # | Criterion | Status |
|---|---|---|
| 1 | Census committed, every non-seal durable write ruled | **DONE** — `959fb547` |
| 2 | STAGE-P1 early return fixed, proven by driving `st == nil` | **DISCHARGED — no fix needed** |
| 3 | SPILL-P6 second logger closed | **DONE**, and one NEW disclosure found and closed |
| 4 | Standing detector GREEN and RED-provable | **DONE** — `2b179efc`, 3 arms, 2 mutants executed |
| 5 | `just tripwire` green before first and after last commit | before ✓ / after: pending |
| 6 | `./drive.sh 4` as scheduled falsifier after the fixes | pending |

## What the census found that the ledger did not

The brief named three members and said *don't trust the list*. Deriving the perimeter from the LINKER
(`go list -deps ./cmd/scd ./cmd/superd` → 25 packages, no build tags so the shipped default is in scope)
gave 32 write sites and 3 child-process writers.

- **STAGE-P1**: live in the brief's terms, but its line reference was stale (`main.go:370`, not `:175`) —
  and the defect itself was **already fixed**, at a different site: `ReopenCorpus`'s deferred shred
  (`sealed_open.go:112–134`, from 24COST-P1) runs on every exit including the `st == nil` ones.
- **SPILL-P1**: fixed, confirmed by reading as the brief directs.
- **SPILL-P6**: closed *at the named site*; the CHANNEL was not ruled — `.run/target.log` has 81 other
  `log.*` writers.
- **NEW — COMPUTE** (`CENSUS §4`): `job.py`, the model-generated code, plus the compute scratch, written to
  `$TMPDIR` — measured to be the same durable device as the sealed store — with `os.RemoveAll` (unlink, no
  overwrite), behind a `defer` no abnormal exit reaches, and named by **no zeroize half**.
- **NEW — the RECORD read path** (`CENSUS §5`): measured DISCLOSING a stored cell verbatim onto
  `target.log`.

## The three things worth remembering

1. **A census whose predicate excludes a member reports the class clean.** `gates/scan-destination`
   G-CELL-a *does* enumerate the record reads — and marks them "reported only — not a corpus read".
2. **A gate that observes a fixture observes the fixture's properties.** G-L23e claims a whole-volume
   canary scan and walks a `t.TempDir()` over an A03 zero-caller constructor.
3. **A fix's claimed coverage is a hypothesis.** Two defects in my own work were caught by driving it, not
   reading it — and one was a comment asserting coverage the code did not have.

## Owed to the reviewer (I did not touch `gates/` except the authorised unit)

- `24CANARY-P1` — G-L23e observes a fixture. Now has a working sibling in `gates/rest-plaintext`.
- **NEW** — `gates/scan-destination` G-CELL-a's census predicate is corpus-only; the record read path was
  outside it and was disclosing. Fixed in the product; the gate's perimeter is the reviewer's.

## The detector (criterion 4) — `gates/rest-plaintext`

Three arms, two recorded mutants, both EXECUTED. The matrix is the evidence that no arm subsumes another:

| | mutant A (main drops the half) | mutant B (half destroys nothing) |
|---|---|---|
| **G-REST-a** deterministic | GREEN | **RED** |
| **G-REST-b** half census (source) | **RED** | GREEN |
| **G-REST-c** live, shipped binary | **RED** | **RED** |

G-REST-a's GREEN under mutant A is not a weakness discovered late — it is the limitation `CONTRACT` §3
DECLARES, and the mutant is what proves the declared hole is real rather than rhetorical.

The live arm needs **hdiutil only, no Ollama**: it plants the artefacts the ingest path promotes rather
than provisioning through the embedder. A gate that needs a resident model runs on hardware days, and this
property has to be observable more often than that.

## Two defects in my own work, both caught by driving it rather than reading it

1. Wiring alone put `<root>/l12run-*/job.py` a **sibling** of the per-run tree, so the per-run shred missed
   the generated code — while the comment at the call site said it covered it. `sandbox.WithWorkBase` now
   rebases per run and the handler fails closed if it cannot.
2. A first draft added `NewRunnerIn`; with the rebase in place nothing in production called the zero-arg
   form, and **A03 immediately and correctly named `NewRunner` as a zero-caller export.** The second
   constructor was deleted rather than annotated. The A03 ledger is byte-identical to its baseline (14),
   verified by diff against a clean clone.

`G-REST-b` also failed on its own arithmetic before it ever saw a product defect (it required 2 appended
halves where `main()` composes 3 — `keyHalves` is SPREAD at the declaration, `ShredHalf` is APPENDED). Left
recorded in the code as the cheapest demonstration that the count is load-bearing.

## Open, and NOT caused by this session: `gates/D0` `TestG03e2`

`gates/D0` fails in the main working repository on `TestG03e2_RestoreDoesNotEatUncommittedWork`, which
reports `A gates/D0/fixtures/g03e-staged-new.txt` as an unrestored path.

**It is not this session's doing, and that was established by execution rather than assertion:** fresh
clones of the session-start commit `3ed2a74f`, of the census commit `959fb547`, and of this session's HEAD
`2b179efc` all **PASS**, run back to back. The main repository fails **deterministically** (3/3); clones
pass **deterministically**. So the cause is main-repo-local state that a clone does not inherit — it is not
tracked content, not `.git/info/exclude`, not assume-unchanged bits, and not `.git/exam-clean-point`
(copying that into a passing clone did not reproduce it). I did not identify it further and stopped rather
than keep pulling on a thread outside this session's property.

Consequence to state plainly: **the exam is not all-green in the working repository.** 63 units `ok`;
`gates/antipattern` is the standing expected-RED A03 ledger (unmoved, 14) and `gates/D0` is the above.
`docs/03` §7 classifies exam-integrity findings as RETIRED-MOOT while the loop is off, which is why this is
reported rather than fixed here — and it REOPENS on any loop restart, which criterion 6 is.

## Owed to the reviewer

- `24CANARY-P1` — G-L23e observes a fixture. It now has a working sibling in `gates/rest-plaintext`, but
  the row is still open and the gate still claims something it does not do.
- **NEW** — `gates/scan-destination` G-CELL-a's census predicate is *"the enclosing function reads a corpus
  table"*, so it enumerates the record read path and marks it "reported only". That path was MEASURED
  disclosing. Fixed in the product; widening the gate's perimeter is the reviewer's.
- **NEW** — `gates/D0` `TestG03e2` above.

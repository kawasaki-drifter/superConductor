# REVIEW r300 — ACCEPTANCE: `gates/ingest-nested-corpus` (24INGEST-P7) and `gates/L3.7` T10 (24THREAD-P2)

Phase at round start: two units greened by the builder with no mutant pass yet —
`gates/ingest-nested-corpus` (`17ef4ccae`) and `gates/L3.7` T10 (`cac52377a`/`40f8e4fc1`). Per
`docs/03-METHOD.md` §2/§3, acceptance (the mutant pass) comes before gating anything new, so both were
worked this round, in commit order.

## 1. `gates/ingest-nested-corpus` (24INGEST-P7) — ACCEPTED

CONTRACT.md's "Owed at acceptance" names one mutant: re-introduce the silent `continue` for a
subdirectory entry, no content check, no raise — must turn G-INC-a/-b RED while leaving G-INC-c/-d GREEN.

Wrote `gates/ingest-nested-corpus/mutants/g-inc-silent-skip.sh` + `.gate`. First pass used a `.gate`
pattern matching all five `TestGINC*` tests; the runner correctly refused it as **vacuous for
G-INC-c/-d/-e** (`24MUT-P11`'s own rule: a mutant certifies the gates it reddens, not every gate its
pattern happens to select). Narrowed the pattern to `TestGINCa_NestedDocumentRefusesTheRun|
TestGINCb_RefusalNamesTheSubdirectory` — the two this mutation actually reddens — and re-ran.

```
$ sh scripts/mutants.sh --apply-all gates/ingest-nested-corpus
g-inc-silent-skip: applied and compiles
  g-inc-silent-skip.sh: RED  (gate TestGINCa_NestedDocumentRefusesTheRun|TestGINCb_RefusalNamesTheSubdirectory
         caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Verified by hand, not assumed: applied the mutation directly against the working tree (not via git
clone — this gate calls `ingestion.ingest.ingest_dir` as a real subprocess in the repo root, so no
commit is needed to observe the effect), confirmed the exact predicted split (a/b FAIL, c/d PASS, e
SKIPs because nothing refused), then reverted the file content by hand (not `git checkout` — this
repo's own rule — back to the committed text, confirmed by `git diff --stat` showing no change).

G-INC-a/b/c/d/e all green at HEAD, unmutated, before and after. Unit DONE.

## 2. `gates/L3.7` T10 (24THREAD-P2) — ACCEPTED, with a recorded rot in a sibling mutant

CONTRACT.md §5 item 8 names two owed mutants, both independent:

- **(a) the fusion mutant** — reverts `threadFusedRetrievalQuery` to the bare question even with prior
  turns present.
- **(b) the blanket-widen mutant, "the one that matters"** — widens retrieval unconditionally rather
  than from the thread's own carried text, so T10's CONTROL arm (no thread) must go RED while its
  THREADED arm stays green.

Wrote `l37-fuse-reverted.sh`/`.gate` and `l37-blanket-widen-retrieval.sh`/`.gate`. (b) is necessarily
keyed to this fixture's own trigger term (`threadFusedRetrievalQuery` is mutated to unconditionally
append the literal word `"Harrow"` to every fused query, regardless of thread state) — recorded here
because the fixture's retrieval dispatch is itself query-content-keyed (`cmd/scd/verbs_gate.go:908`,
`strings.Contains(q, "harrow")`), so there is no state-free way to demonstrate "unconditional widening"
without using the one term this fixture can observe. The mutation's SHAPE — append a fixed breadth term
on every call, independent of whether a thread exists or carried anything — is the generic defect
CONTRACT names; the literal content is incidental to observability, not to the property.

Both measured RED individually via `sh scripts/mutants.sh --apply`, then re-confirmed inside the full
unit sweep:

```
l37-fuse-reverted: applied and compiles
  l37-fuse-reverted.sh: RED  (gate TestL37T10_ThreadedRetrievalFusion caught it, -tags 'gate'; GREEN before the mutation)
l37-blanket-widen-retrieval: applied and compiles
  l37-blanket-widen-retrieval.sh: RED  (gate TestL37T10_ThreadedRetrievalFusion caught it, -tags 'gate'; GREEN before the mutation)
```

### The sweep found a rot in `l37-scale-recapped-lookup` (T9, `24THREAD-P1`, accepted at r279)

Running the FULL unit sweep (`sh scripts/mutants.sh --apply-all gates/L3.7`, foreground, to completion —
not scoped to T10 alone) turned up a mutant that stayed green when it should not have:

```
l37-scale-recapped-lookup: applied and compiles
  l37-scale-recapped-lookup.sh: GREEN (gate TestL37T9_ThreadCitationSurvivesCorpusScale STAYED GREEN under this mutant — the gate is VACUOUS)
```

This is exactly the "your word is not the pass" discipline doing its job: a narrower, T10-only run would
never have surfaced it. Measured the cause directly (not assumed): T10's fusion makes T9's own turn-2
query, after the fix, equal to `scaleEchoQuestion + " " + scaleSeedQuestion` — and the fixture's
retrieval dispatch for T9 (`cmd/scd/verbs_gate.go:906`, written before T10 existed) fires on ANY query
*containing* `"scalecheck seed"`, which a fused query now does by construction, regardless of whether
`threadChunks`'s own by-id re-fetch (T9's actual mechanism, mutated by this mutant) still works. Ordinary
retrieval now reaches the same chunk by an unrelated path, masking the mutation.

This is **not a product regression** — `threadChunks` is untouched by T10's work and I read it in full
to confirm it is still exactly the targeted, uncapped-by-id lookup T9 certified. It is a fixture-design
collision: a dispatch condition written for a world without query fusion stopped discriminating once
fusion (T10's whole point) started carrying turn-1's literal text into every later query in the thread.
`24THREAD-P1` is not reopened.

Recorded in `gates/L3.7/CONTRACT.md` §5 item 7 (dated note) and change log row 5a: the required fix —
narrow `cmd/scd/verbs_gate.go:906` from `strings.Contains(q, "scalecheck seed")` to an exact match
against turn 1's own un-fused question (`q == strings.ToLower(scaleSeedQuestion)`) — is **BUILDER-owed**
(it is a `cmd/scd/verbs_gate.go` change, the licensed `-tags gate` injection surface, same class as this
unit's own change-log items 3/4, never a reviewer edit). Reasoned through why this closes the collision
for any thread length (fusion always prepends the CURRENT question first, so a fused query can never
equal `scaleSeedQuestion` alone) without touching turn 1's own ranking. Re-running
`l37-scale-recapped-lookup` to confirm RED again is reviewer-owed once that lands.

**Disposition: T10 (24THREAD-P2) is accepted on its own two required mutants, both measured RED.**
`--apply-all gates/L3.7` as a WHOLE is not yet a clean pass — this is recorded honestly rather than
glossed, per this file's own rule that a reviewer's word is not the pass. The repair is small, scoped,
and does not touch product logic; it is the next builder-lane task for this unit.

## 3. The builder's HOLES (`REPORT-24THREAD-P2-builder.md`)

- Both owed mutants (CONTRACT §5 item 8): resolved above — both written and measured RED this round.
- `e.retrieve`'s real (production) implementation untouched: no action needed — confirmed correct by the
  builder, independently re-confirmed by reading `retrieveKnown` in full; the real dense/BM25/RRF path
  ranks whatever string it is handed, same division of labor T9 already established.
- Nothing read as wrong or in tension with `docs/00`/`docs/02`/CONTRACT.md: agreed, no correction needed
  on my own pass either — except the sibling-mutant collision above, which is a gap in THIS unit's own
  exam (the fixture), not in `docs/`.

## 4. What the builder was right about

The builder's extraction of `priorQuestionsOldestFirst` out of `threadQuestionsBlock` (shared by both the
drafting-prompt block and the new retrieval-fusion function) is the correct call — it is exactly the kind
of de-duplication that keeps "what counts as a thread's prior questions" from drifting between the two
call sites, and it is what made the T9 collision mechanically traceable in one place rather than two.

## 5. My own error, named

My first `.gate` pattern for `g-inc-silent-skip` (`TestGINC`, matching all five tests) would have shipped
a mutant the runner itself correctly flagged as partially vacuous — I wrote the broad pattern before
checking which tests the mutation actually reddens, the same mistake `24MUT-P11` already exists to catch.
Caught by the tool, not by me reading carefully enough first; narrowed before `--apply-all` certified it.

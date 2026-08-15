# TODO — `24GROUND-P21` / `gates/grounding-case` (`G-CAS`) — builder

**Unit selected from `REVIEW-r137` §8.1: `24GROUND-P21` / `G-CAS`, RED and waiting for the builder.**
Opened at `fe009932b`. Every measurement below is pinned to an explicit SHA, never `HEAD`
(`REVIEW-r136` §4 — `gates/D0` commits its mutations, so HEAD is not quiescent while it runs).

---

## 1. THE STARTING STATE, MEASURED NOT ASSUMED

```
$ go test -tags gate -count=1 ./gates/grounding-case/
  G-CAS-a FAIL (6/6 subtests)   G-CAS-b FAIL (2/2)   G-CAS-c FAIL on the witnesses, green on the controls
  G-CAS-d ok                    G-CAS-e FAIL (trailing/pump/lower)   G-CAS-f ok
```

Matches `CONTRACT` §4's frozen table exactly. Nothing to re-derive.

## 2. THE GAP, READ OFF THE CODE — one branch, two consequences, both directions

`api/grounding/support.go:689` (`contentTokenOf`):

```go
if len(trimmed) == 1 && trimmed[0] >= 'A' && trimmed[0] <= 'Z' {
    return strings.ToLower(trimmed), true // an entity label, not an article
}
```

**THE CLASSIFIER IS THE CASE OF THE LETTER.** That is the whole defect, and it fails in both directions:

| | what the letter is | what the code calls it | consequence |
|---|---|---|---|
| `On A Bench Rig, A Valve Closes.` | ARTICLE | entity label ⇒ content | the article is "material the claim kept", so the fronted adjunct reads SHORTENED, not DROPPED ⇒ **false ADMIT** (`G-CAS-a`, `-b`, `-c`) |
| `the alarm is raised by pump b.` ⊢ `… pump a.` | NAME | article ⇒ stopword, dropped | the claim's `a` never has to be covered ⇒ **false ADMIT**, a substituted-entity fabrication (`G-CAS-e`) |

**One branch, two symptoms, opposite signs.** `24GROUND-P19` fixed the *tokeniser disagreement* between the
two sides of the bound; it did not touch *which reading the tokeniser picks*, and it could not — that is the
residual its own comment records at `:685`, which `REVIEW-r137` §6 has now measured as a false ADMIT rather
than the false REFUSE the comment claims.

## 3. THE FIX SHAPE I INTEND — stop classifying, and make both consumers conservative

**NO NEW LIST, NO NEW POSITION, NO NEW MARK.** The arc is `24GROUND-P15` (a lexicon), `24GROUND-P16` (a
position), `24GROUND-P17` (a mark), `24GROUND-P19` (a tokeniser), `24GROUND-P21` (a case). A fix that adds a
preposition list to decide "is the word before this letter a noun?" is the next row in that column and I am
not writing it.

> **A LONE LETTER IS EITHER AN ENTITY LABEL OR THE INDEFINITE ARTICLE, AND NOTHING AVAILABLE TO AN AIR-GAPPED
> HEURISTIC DECIDES WHICH.** Reading it by the CASE of the letter is reading the typography of the document,
> which whoever wrote the corpus chose (`docs/00`:44). So the fix stops deciding, and answers each of the two
> questions the token feeds in the direction that cannot ship a fabrication:

1. **COVERAGE (condition 1) TREATS IT AS A NAME.** `contentTokenOf` returns a lone ASCII letter as content
   **in any case**. If it is a name, a claim that swaps it is a substituted-entity contradiction and coverage
   must refuse it (`G-CAS-e`). If it is an article, requiring the chunk to carry one too costs a projection
   that swapped a determiner — a REFUSAL, visible and honest (`docs/01` §7), never an invention.
2. **THE ADJUNCT BOUND (conditions 5 and 6) TREATS IT AS NOT MATERIAL THE CLAIM KEPT.** A lone letter is
   never evidence that an adjunct survived into the claim, on either side of that membership test. If it is
   an article, the claim's article says nothing about the adjunct; if it is a name, the noun it labels is
   beside it and carries the survival on its own.

**Both halves are needed and neither alone is the fix** — (1) alone reds `G-CAS-a`/`-b` differently (the
lower-case forms would start admitting); (2) alone leaves `G-CAS-e` red. Verified by hand against every row
of all five tables before writing a line (§4).

**THE VACUITY BRANCH MUST BE COMPUTED FROM THE SAME CLEANSED SET AS THE SURVIVAL TEST**, or
`G-CAS-d/self/bound` reds: `valve a closes under a sustained overpressure condition.` cited whole yields the
phrase `under a`, whose only content is the lone letter. Cleanse first, then ask "does this phrase assert
anything", then ask "did any of it survive". One set, two questions — `24GROUND-P19`'s own law.

## 4. ORDER OF WORK

1. ~~Read `REVIEW-r137`, `CONTRACT.md`, the gate file, `support.go` whole.~~ DONE.
2. ~~Baseline sweep of every gate package that names `grounding`, **with its count printed**~~ — DONE, and
   the count matters: `CONTRACT` §7.2 records a reviewer sweep that measured 1 package and printed `FAIL`.
3. Capture the failing LINES of every standing FAIL, so "unchanged" is a diff and not an assumption.
4. Implement §3 in `api/grounding/support.go`. Nothing else.
5. `go test -tags gate ./gates/grounding-case/` — all six arms.
6. Re-sweep; diff every standing FAIL line-by-line against step 3.
7. Cost probe over the shipped corpus (`zz_p17_punctuation_cost_probe_test.go`), before and after — **and
   say what it is worth**, which is little: the corpus holds no standalone capital and no title-cased line
   (`CONTRACT` §6, third bullet, two rounds old).
8. `gates/D0` alone, `just tripwire` alone, `scripts/citations.sh --check`, `go build ./... && go vet ./...`.
9. `REPORT-24GROUND-P21-builder.md` with `## HOLES`.

## 5. BLOCKS

- Step 6 blocks 9. Nothing else blocks anything.
- `gates/D0` and `just tripwire` must each be run **ALONE** — two roles have now measured that this tree's
  checks assume they are the only thing running (`REPORT-24GROUND-P19-builder.md` HOLE 3, `REVIEW-r137` §3.3
  row 3). Not a hole I am re-filing; a constraint on my own commands.

## HOLES

*(filled as they are found; carried into `REPORT-24GROUND-P21-builder.md`)*

1. **`dropsScopeAdjunct`'s recorded ceiling is prose the code no longer has.** `REVIEW-r137` §3.3 row 2
   deferred my own P19 hole back to me by name: *"the builder owns its own comments and should correct that
   one in its next pass, citing this line."* It is in scope for this pass as a comment correction only, and
   it is in the same function this fix touches.
2. **The standing FAILs are now SIX, not three.** `REPORT-24GROUND-P19-builder.md` §2 records three
   (`grounding-support-per-clause`, `grounding-support-within-sentence`, `antipattern`). This pass's baseline
   sweep also FAILs `gates/provision`, `gates/provision-owns-its-ingestor` and
   `gates/provision-owns-its-interpreter` — packages that pattern-match `grounding` in prose and were
   therefore outside the P19 sweep's frame, not new reds. Diffed, not assumed (step 3).
3. **`CONTRACT` §6 asks whether this corner should be deferred at all.** `G-CAS-e`'s lower-case rows are a
   second defect inside one property and the frozen file says so, offering the operator one arm to park. I am
   building it, because the file that governs me is the gate as frozen. Recorded so the choice is visible.

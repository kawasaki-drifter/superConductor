# REPORT — `24DISP-P1` / `gates/ask-dispatch` `G-DISP-f`, builder lane

Reopened by REVIEW-r195 (`cc89dc792`): `G-DISP-f`, a 15-row realistic-phrasing regression census, was
added RED (12/15 misrouted) against `24DISP-P1` (prover pass 189, HIGH). Contract:
`gates/ask-dispatch/CONTRACT.md` §1a. Gate: `gates/ask-dispatch/g_dispatch_seam_test.go`.

## Status: GATES GREEN (`G-DISP-a` through `f`) — awaiting reviewer's next acceptance mutant pass

## What I built

`cmd/scd/verbs.go`, `calculationSignal` and `documentSignal` (commit `2704336fd`), per `24DISP-P1`'s
"shape of the fix" (`AUDIT-FINDINGS-2026-09-22-PROVER189.md`):

- **`calculationSignal`**: the digit-operator clause now requires whitespace (`\s+`, was `\s*`) around
  the operator token, so a bare hyphenated identifier or date fragment (`"3-1"`, `"220-14"`, `"2026-03-11"`,
  `"12-13"`, `"88-4"`, `"7-9"`, `"100-200"`, `"09-21"`) no longer reads as subtraction. `\bcalculate\b` and
  `\bcompute\b` no longer fire unconditionally — they now require an actual digit within ~25 characters
  (either order: verb-then-digit or digit-then-verb), which is the arithmetic object the CONTRACT's own §2
  hole named as missing. This excludes intransitive/passive use with no numeric object ("did anyone
  calculate the tolerance stack-up", "how was the offset originally computed") and the standalone noun use
  ("the compute node") since neither carries a digit anywhere in the sentence. `square root` is unchanged.
- **`documentSignal`**: now requires the authoring verb to be immediately followed by an article
  (`a`/`an`/`the`) and then `report`/`document` within a couple of intervening words — a genuine
  verb-governs-object relation. "Write a report describing..." still matches (0 words between article and
  noun). "Is there a draft report anywhere..." (article precedes the authoring word, not a verb-object
  relation) and "Who prepared the document referenced on line 7-9?" no longer match.

Neither regex names or special-cases any of the 15 census strings — both changes are general grammatical
narrowings (whitespace-bounded operators, digit-proximity for an arithmetic object, verb-governs-article-
then-object for document authoring), consistent with the original heuristic's own reasoning style.

Did NOT touch `classifyAskKind`'s dispatch switch, `handleAsk`, `handleReport`, `handleCompute`,
`streamAnswer`, `streamReport`, `streamComputation`, or any assembler — CONTRACT.md §0's "does not own"
list, confirmed by `G-DISP-a` through `e` staying green, unaffected, across this change.

## Method note

Verified the candidate regexes against all three original CONTRACT fixtures plus the 15-row census with a
disposable in-package probe (`cmd/scd/zz_probe_test.go`, added, run, then deleted) *before* editing
`verbs.go` for real — the same disposable-probe discipline `24DISP-P1` itself used (prover pass 189).
Confirmed `git status --short cmd/scd/` clean of the probe before committing the real fix.

The gate's `bootFixtureBinary` harness clones HEAD via `git clone`, not the working tree (same reason
REVIEW-r195 committed before running the gate) — the fix had to be committed (`2704336fd`) before the gate
run could observe it; the uncommitted diff alone still showed `G-DISP-f` red.

## Gate run (HEAD `2704336fd`, `CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`, 7.5s)

```
--- PASS: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report
--- PASS: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
--- PASS: TestAskDispatch/GDISPf_realistic_plain_questions_stay_on_answer
PASS
```

## Integrity checks, all green (post-commit `2704336fd`)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=364 resolving=359)
sh scripts/lineage.sh --check                                         # violations=0, files=388
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # PASS
just tripwire                                                          # deterministic subset GREEN
git status --short                                                    # clean except pre-existing
                                                                       #  ops/conductor/DIGEST + .driver.lock
```

## HOLES (carried from CONTRACT.md §2, unchanged by this round — not new, not closed)

- **Mechanism-blind, still.** `G-DISP-f` constrains 15 realistic rows, not exhaustiveness — a 16th
  realistic phrasing this exam never tries could still misroute. This is the CONTRACT's own named,
  permanent limit (§2), not something this round could close by construction.
- **Genuinely-ambiguous-input default-to-answer** is asserted by construction (the asymmetric bar: strong
  signal required to leave `answer`, nothing required to stay) but is not, and per CONTRACT.md §2 cannot
  be, separately gated.
- **`documentSignal`'s article requirement is itself a narrower surface heuristic, not a parser.** A real
  document request phrased without an article directly after the verb (unusual English — no fixture covers
  it, and none of the 15 census rows are actually document requests, so this could not be measured either
  way this round) would fall through to `answer` — the safe/conservative direction per P12, not the unsafe
  one, but worth naming as a residual shape the narrower regex trades against.
- **No claim this is the ONLY viable narrowing.** `24DISP-P1`'s "shape of the fix" named this direction
  (whitespace/context around the digit-operator clause; require an arithmetic object for calculate/compute)
  as *a* property to satisfy, not a specific regex — CONTRACT.md §0 leaves mechanism to the builder. The
  reviewer's `overfit-to-the-fifteen` mutant is the intended check on whether this generalizes past the 15
  rows or merely happens to satisfy them; I did not write that mutant (not mine to write) and cannot
  self-certify against it.

## Nothing found wrong in CONTRACT.md/GATES.md this round

`G-DISP-f`'s fixture set and assertion (`kind=="answer"` for all 15 rows) matched the measured `24DISP-P1`
finding exactly, including the two-row label correction REVIEW-r195 already made in `OPEN-FINDINGS.md`
(the gate itself was never wrong — only the finding row's prose summary had two rows transposed, already
fixed before this round started). No disagreement with the CONTRACT to report.

## Next

Reviewer's acceptance mutant pass adding `census-narrowing-regresses` and `overfit-to-the-fifteen`
(`gates/ask-dispatch/CONTRACT.md` §3), on top of re-confirming the original five (`G-DISP-a/b` red on
stuck-on-answer, `G-DISP-d` red on kind-not-stamped, `G-DISP-e` red on report/compute-door-touched,
`G-DISP-a` red on bait-leaks-through) still hold against the now-changed regexes. I did not write
`mutants/` — not mine to write.

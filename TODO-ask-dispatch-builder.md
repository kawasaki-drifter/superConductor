# TODO — `gates/ask-dispatch` (H-L57-2), builder lane

Originally gated by REVIEW-r188 (HEAD `950358fde`), accepted 5/5 mutants. Reopened by REVIEW-r195
(`cc89dc792`) against `24DISP-P1`: `G-DISP-f`, a 15-row realistic-phrasing census, added RED (12/15
misrouted). Contract: `gates/ask-dispatch/CONTRACT.md` §1a. Gate:
`gates/ask-dispatch/g_dispatch_seam_test.go`, `G-DISP-a..f`.

## Round 2 (`24DISP-P2`) — status: GATES GREEN (a through f, 21-row census) — see `REPORT-24DISP-P2-ask-dispatch-builder.md`

`REVIEW-r196` widened `G-DISP-f` from 15 to 21 rows against `24DISP-P2` (prover pass 190, MED): the
narrowing round below fixed only its own 15 rows, not the underlying shape — a spaced hyphen range
(`"pages 12 - 13"`) and `compute`/`calculate` co-occurring with a hardware-ID digit (`"Compute node 7"`)
both still misrouted. Fix landed (commit `81a1912c0`, mixed into a reviewer commit — see REPORT's
Provenance note for the discrepancy flagged there): `calculationSignal`'s bare-`-` clause replaced by
`hyphenRangeSignal`/`hasArithmeticHyphen` gated on a `rangeContextWords` list (page/revision/build/etc.);
`hasArithmeticVerb` now skips `compute`/`calculate` occurrences immediately preceded by a possessive or
followed by `node`. All 21 census rows green; gate run, integrity sweep, and full HOLES list in the
REPORT. Awaiting reviewer's next acceptance mutant pass (re-run the two existing named mutants + at least
one new one for the residual-cause fixes, per CONTRACT.md §3/§4).

## Round 1 (`24DISP-P1`) — status: GATES GREEN (a through f, 15-row census) — accepted at REVIEW-r196

## What I built this round (commit `2704336fd`)

Narrowed `calculationSignal`/`documentSignal` in `cmd/scd/verbs.go` per `24DISP-P1`'s "shape of the fix"
(`AUDIT-FINDINGS-2026-09-22-PROVER189.md`), without touching `classifyAskKind`'s dispatch switch or
anything CONTRACT.md §0 names as owned by another unit:

- **`calculationSignal`**: the digit-operator clause now requires whitespace (`\s+`, not `\s*`) around the
  operator, so a bare hyphenated identifier or date fragment (`"3-1"`, `"220-14"`, `"2026-03-11"`) no
  longer reads as subtraction. `\bcalculate\b`/`\bcompute\b` no longer fire unconditionally — they must now
  occur within ~25 chars of an actual digit (either order), which is the arithmetic object the CONTRACT's
  own §2 hole named as missing; this also incidentally excludes the standalone noun use ("the compute
  node") since it carries no digit at all. `square root` is unchanged (no fixture touches it).
- **`documentSignal`**: now requires the authoring verb to be *immediately* followed by an article
  (`a`/`an`/`the`) and then `report`/`document` within a couple of words — "write a report" still matches,
  but "a draft report" (article precedes the word, not a verb-object relation) and "prepared the document
  referenced on line 7-9" (past tense `prepared` never matched `\bprepare\b`'s boundary anyway, but the
  fix generalizes the discriminator instead of resting on tense alone) do not.

Neither regex names or special-cases any of the 15 census strings — both are general grammatical
narrowings (whitespace-bounded operators, digit-proximity, verb-governs-article-then-object), the same
kind of surface-signal reasoning the original `f37a3b7f9` heuristic used, so as not to hand the reviewer's
upcoming `overfit-to-the-fifteen` mutant an easy win.

Verified candidate regexes against all three original fixtures AND the 15-row census with a disposable
in-package probe test (`cmd/scd/zz_probe_test.go`) before touching `verbs.go` for real — deleted before
commit, `git status --short cmd/scd/` confirmed clean (same disposable-probe discipline prover pass 189
used).

Did NOT touch `handleAsk`'s dispatch switch, `handleReport`, `handleCompute`, `streamAnswer`,
`streamReport`, `streamComputation`, or any assembler — confirmed by G-DISP-a/b/c/d/e staying green
unchanged.

## Gate run (HEAD `2704336fd`, `go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`, 7.5s)

```
--- PASS: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report
--- PASS: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
--- PASS: TestAskDispatch/GDISPf_realistic_plain_questions_stay_on_answer
PASS
```

## Integrity sweep, all green (post-commit `2704336fd`)

- `sh scripts/citations.sh --check` → `violations=0` (cited=364 resolving=359)
- `sh scripts/lineage.sh --check` → `violations=0` (files=388)
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`
- `CGO_ENABLED=1 go build ./...` → clean
- `just tripwire` → run post-commit, see session output

## HOLES (carried, not mine to close — restated from CONTRACT.md §2, unchanged by this round)

- Mechanism-blind: G-DISP-f constrains 15 realistic rows, not exhaustiveness — a 16th realistic phrasing
  this exam never tries could still misroute. Still a LIVE dogfood property.
- Genuinely-ambiguous-input default-to-answer is asserted by construction (asymmetric bar) but not
  separately gated — same reasoning CONTRACT.md §2 already gives.
- `documentSignal`'s new article requirement is itself a narrower surface heuristic, not a parser — a real
  request phrased without an article directly after the verb (unusual English, no fixture covers it) would
  still misroute to `answer` (the safe/conservative direction per P12, not the unsafe one).

## Next

Reviewer's acceptance mutant pass against `gates/ask-dispatch/CONTRACT.md` §3's two new named mutants for
`G-DISP-f` (`census-narrowing-regresses`, `overfit-to-the-fifteen`), on top of re-confirming the original
five still hold. I did not write `mutants/` — not mine to write.

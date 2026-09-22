# REPORT — `24DISP-P2` / `gates/ask-dispatch` `G-DISP-f` (widened to 21 rows), builder lane

Continuation of `24DISP-P1`'s narrowing round. Prover pass 190 (`24DISP-P2`, MED) measured that the
`2704336fd` narrowing fixed only its own 15-row census, not the underlying shape: two residual causes,
both siblings of `24DISP-P1`'s original mechanism. `REVIEW-r196` (`d61796fe8`) widened `G-DISP-f` from 15
to 21 rows (the finding's own 6 fresh rows, verbatim) and confirmed it honestly RED (6/21 misrouted).
Contract: `gates/ask-dispatch/CONTRACT.md` §1a/§4. Gate: `gates/ask-dispatch/g_dispatch_seam_test.go`.

## Status: GATES GREEN (`G-DISP-a` through `f`, 21-row census) — awaiting reviewer's next acceptance mutant pass

## Provenance note on this round

The fix below was written by an interrupted driver context (labelled "builder round" in
`ops/conductor/DIGEST-20260922.md`'s `14:34 | 4 | builder` row) that never landed a commit or a REPORT
before its context ended. A following reviewer context (`REVIEW-r197`, `81a1912c0`) picked up the
interrupted tree; its own write-up states it "left `cmd/scd/verbs.go` (the builder's uncommitted fix)...
untouched" and committed only its own review artifacts — **but the actual `81a1912c0` diff contains
`cmd/scd/verbs.go` with 79 insertions, i.e. the fix WAS committed**, alongside the REVIEW file, contradicting
that commit's own message. I did not rewrite this history (not this role's call, and the fix itself is
correct — see below) but am flagging the discrepancy for the reviewer/an audit pass: a REVIEW commit's
prose should not claim a file was left uncommitted when its own diff includes that file. This round's
work is: verifying the already-committed fix is correct and complete, running the gate + integrity sweep,
and filing the REPORT that commit's own text says doesn't exist yet.

## What was built (`cmd/scd/verbs.go`, landed in `81a1912c0`)

Two residual causes named by `24DISP-P2`, both addressed:

- **Spaced hyphen still read as subtraction.** `24DISP-P1`'s fix excluded only the BARE hyphenated form
  (`"3-1"`) by requiring whitespace around the operator — but a spaced page/revision/build range
  (`"pages 12 - 13"`, `"revision 4 - 2"`, `"build 12 - 13"`) satisfies that same whitespace requirement and
  still misrouted. Fix: `calculationSignal`'s digit-operator clause no longer includes the bare `-` symbol
  at all (`times|plus|minus|divided by|multiplied by|[+*/]` — `-` removed); a new `hyphenRangeSignal`
  (`(\w+)\s+\d+\s+-\s+\d+`) captures the word governing the first number, and `hasArithmeticHyphen` treats
  it as subtraction only when that governing word is NOT in `rangeContextWords` (page/pages/revision/rev/
  build/version/ticket/part/sensor/batch/line/chapter/section/serial/item/model/unit/id) — ordinary
  engineering/provenance vocabulary naming an identifier or range, not a quantity to subtract.
- **`compute`/`calculate` near any digit, not near an arithmetic object.** The `24DISP-P1` fix required a
  digit within ~25 chars but did not distinguish a verb's arithmetic object from a digit that merely
  co-occurs as a hardware identifier (`"Compute node 7 rebooted..."`, `"Is compute node 3 still
  provisioned?"`, `"Node 7's compute usage..."`). Fix: `hasArithmeticVerb` now skips an occurrence of
  `calculate`/`compute` when it is immediately preceded by a possessive (`'s`, e.g. "Node 7's compute
  usage") or immediately followed by `node` (e.g. "compute node 7") — both noun-phrase readings regardless
  of digit proximity — and only falls back to the original digit-proximity rule otherwise.

Neither change touches `classifyAskKind`'s dispatch switch or any assembler; `G-DISP-a/b/c/d/e` stay green
unchanged (CONTRACT.md §0's "does not own" list).

## Gate run (HEAD `81a1912c0`, `CGO_ENABLED=1 go test -tags gate -run TestAskDispatch -v ./gates/ask-dispatch/`, 8.1s)

```
--- PASS: TestAskDispatch/GDISPa_document_shaped_ask_routes_to_report
--- PASS: TestAskDispatch/GDISPb_calculation_shaped_ask_routes_to_computation
--- PASS: TestAskDispatch/GDISPc_plain_question_still_answers
--- PASS: TestAskDispatch/GDISPd_kind_always_stamped_and_closed
--- PASS: TestAskDispatch/GDISPe_direct_doors_unaffected
--- PASS: TestAskDispatch/GDISPf_realistic_plain_questions_stay_on_answer
PASS
```

All 21 rows (15 original + 6 from `24DISP-P2`) route to `kind=="answer"`, confirmed by reading the census
(`g_dispatch_seam_test.go:186-210`) against the fix's own logic — each of the 6 new rows' governing word
(`pages`, `revision`, `build`) is in `rangeContextWords`, and each `compute` occurrence is either
node-suffixed or possessive-prefixed.

## Integrity checks, all green (HEAD `81a1912c0`)

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0 (cited=366 resolving=361)
sh scripts/lineage.sh --check                                         # violations=0, files=388
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     # PASS
```

`git status --short` clean of product changes (only `ops/conductor/DIGEST-20260922.md` and the untracked
`ops/conductor/.driver.lock/`, both driver bookkeeping, not mine).

## HOLES (carried, not new)

- **Mechanism-blind, still.** 21 rows constrain 21 rows, not exhaustiveness — a fresh, disjoint census
  could still find a 22nd misrouting shape. Same permanent limit CONTRACT.md §2 already names.
- **`rangeContextWords` is a closed list.** A range-context noun not on the list (e.g. "spec 12 - 13",
  "clause 4 - 2") would still misroute to `computation` — the fix generalizes the mechanism (govern-word
  lookup) but the word list itself is finite and could rot the same way the original heuristic did.
- **`hasArithmeticVerb`'s node/possessive exclusions are narrow, structural checks, not a parser** — a
  differently-worded hardware-ID phrasing that doesn't match `'s` or `node` immediately adjacent (e.g. "the
  compute unit numbered 7") would fall through to the digit-proximity rule and could still misroute. No
  fixture covers this; not measured either way this round.
- **The commit-message/diff discrepancy in `81a1912c0`** (see Provenance note above) — handing back, not
  fixing.

## Next

Reviewer's acceptance mutant pass against the 21-row census: re-run `census-narrowing-regresses` and
`overfit-to-the-fifteen` (both should still redden/stay-vacuous the same way), plus at least one new mutant
targeting the two residual-cause fixes this round made (per CONTRACT.md §3's own note that the next pass
"adds at minimum one new mutant targeting whichever of the two residual causes... the fix addresses
structurally"). I did not write `mutants/` — not mine to write.

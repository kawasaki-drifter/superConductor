# REVIEW r167 — `gates/lineage-census` acceptance sweep for `G-LIN-i`; close `24LINEAGE-P6`

*Reviewer lane, delegated (`docs/00` §6, 2026-09-19). Not operator-reviewed.*

## 0. Phase and priority

Per ADDENDUM §4 (the priority-governor rule this same session's builder found already landed at
`f0ad20254`): among OPEN reviewer-lane findings, `24CONF-P1` (HIGH) is fully gated already
(`gates/conductor-rails`, `REVIEW-r157`/`r158`) and blocked on D-7 (operator applies
`.claude/settings.json`) — re-confirmed this round (`CGO_ENABLED=1 go test -tags gate ./gates/conductor-rails/...`
still fails in the real tree exactly as `TODO-conductor-rails.md` predicted: `ollama run` of an unresident
model pulls it, unguarded, for every role). `24CONF-P11`'s reviewer half is also already done this session
(`G-CIT-l` authored gate-first at `aef8f2c1c`, confirmed genuinely RED against both directions) and is
waiting on the builder, not on me. Neither had further reviewer-actionable work this round.

The next-highest live reviewer-lane item was `24LINEAGE-P6` (MED, prover pass 182): `G-LIN-i` — landed by
the builder this same session (`9ff82d6ae`, Round 7/8 of `TODO-lineage-census.md`) — has a CONTRACT §9
clause that overpromises what the shipped code does. Since this is squarely "does the just-landed unit's
own acceptance hold," I first ran the unit's overdue mutant pass (owed since `G-LIN-i` landed and never
run this session), then closed `24LINEAGE-P6` in the same pass since both concern the same section.

## 1. Acceptance sweep for `G-LIN-i` (`gates/lineage-census`) — this had never been run since 9ff82d6ae

`sh scripts/mutants.sh --apply-all gates/lineage-census`, foreground, to completion (three full runs this
round; final one below). First run surfaced three real problems:

- **`i-prefix-credit` STAYED GREEN (vacuous).** The existing `no_prefix_credit` subtest attests a SHORT
  name and queries a LONGER sibling tag — a direction `grep -Fxq` → `-Fq` can never distinguish, since the
  lookup searches for the (long) binding name *within* the (short) attested line, and a longer needle can
  never be a substring of a shorter haystack. **Fixed:** added
  `longer_attested_line_does_not_credit_a_shorter_binding_it_contains`, which attests a *longer* line
  containing the binding's shorter name as a literal prefix — the direction the mutation actually breaks.
  Confirmed RED under the mutant, PASS at HEAD.
- **`i-unreadable-not-checked` STAYED GREEN (vacuous).** Dropping the dedicated `[ ! -r manifest ]` check
  changed nothing the test observed, because the immediately-following `grep`'s own `rc>1` guard already
  produces `CANNOT ANSWER` for the same unreadable-file shape — the two routes differ only in `cannot()`'s
  message text. **Fixed:** strengthened `unreadable_manifest_cannot_answer` to assert the dedicated check's
  own wording ("exists but is not readable") fired, not the generic grep-failure backstop's. Confirmed RED
  under the mutant.
- **`e-grep-status-ignored` FAILED TO APPLY** — anchor count rotted 4 → 6. `G-LIN-i`'s attestation arm
  added two more `grep`+rc call sites of the identical shape (the manifest read, the clean-bindings
  isolation read) that this unit's standing mutant already covers four of. **Re-derived, never re-pointed**,
  per standing discipline — third rot on this same mutant (3→4 at D-8, now 4→6), recorded in its own file's
  history the same way the prior two were.

Committed the fixes alone first (`60de97c94`) so `--apply-all` would not read the working tree as
self-mutation, then re-ran the full sweep:

```
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

49/49 (then 50/50 after §2 below), `--exam-residue` clean before and after every run this round, tree
`git status --porcelain` clean immediately after each run.

## 2. `24LINEAGE-P6` (prover pass 182) — CONTRACT overpromise vs. shipped code

Measured: CONTRACT §9's "held clean" clause read "regardless of column order or surrounding markdown table
syntax." The shipped read is `grep -Ei '^ATTESTED:[[:space:]]'` — a true column-1 anchor, no wrapper
tolerance at all. No fixture in the unit's history ever exercised a wrapped marker (`manifest()` only ever
emits the bare form), so nothing had ever caught the CONTRACT text being wrong. The two real, already-
committed `ops/conductor/MBOM-ATTESTATION.md` rows were themselves hand-written backtick-wrapped and
silently stopped attesting anything until the builder found it as a side effect of an unrelated fix
(`TODO-lineage-census.md` Round 7) — exactly the failure `24LINEAGE-P6` names.

**Chose option (b) from the finding's own fork (narrow CONTRACT, don't widen the code):** a line-anchored
`grep` is observable and cheap to verify; a markdown-aware parser accepting table cells, bullets,
blockquotes, and backtick-wrapping would be a fifth grammar this project owes its own gate for, on a file
only lane processes write in the first place (not an adversarial input). This also matches D-10's own
stated design goal for this file ("the exam verifies a row EXISTS and is SHAPED correctly") — simple and
strict over permissive and parsed.

- Narrowed CONTRACT §9's "held clean" clause to state the strict reading plainly, with the correction
  dated and reasoned inline (not a silent rewrite).
- Added `wrapped_marker_is_not_recognized` (backtick / table-cell / bullet / blockquote / leading-
  whitespace cases) — all PASS at HEAD, confirming the code was already right and only the CONTRACT text
  was wrong.
- Per `REVIEW-r161`'s own precedent (a green gate on already-shipped behaviour still needs a mutant before
  it counts as exam coverage): added `i-anchor-not-column-one` (drops the `^` anchor — exactly the false
  promise the old CONTRACT text made). Confirmed RED.
- Added the two change-log rows this unit's history was missing (`G-LIN-i`'s own landing, never recorded
  by anyone — `24LINEAGE-P4` flagged this gap too — and this acceptance-sweep round).

Committed together (`9d291d63a`).

## 3. Final verification, this round's HEAD

```
sh scripts/mutants.sh --apply-all gates/lineage-census   -> MUTANT PASS (50/50 RED), foreground, to completion
sh scripts/mutants.sh --exam-residue                     -> clean (exit 0, no output)
go test -tags gate -count=1 ./gates/lineage-census/...   -> ok, 19/19 top-level
sh scripts/citations.sh --check                          -> violations=0
sh scripts/lineage.sh --check                             -> violations=0, un-attested=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/ -> ok
just tripwire                                             -> deterministic subset GREEN; lineage-census-reach 19/19 EXECUTED
CGO_ENABLED=1 go build ./...                              -> clean
```

`git status --short` clean apart from the pre-existing `ops/conductor/DIGEST-20260920.md` (harness-owned,
not mine) and untracked `build/` (scratch, pre-existing convention, contains this round's sweep logs
alongside prior rounds').

## 4. What the builder was right about

Round 7/8's `TODO-lineage-census.md` independently caught and fixed the exact same backtick-wrapping bug
in the two committed manifest rows that `24LINEAGE-P6` names, and explicitly flagged it as "not mine to
fix" — correctly deferring the CONTRACT-vs-code judgment call to this lane rather than guessing. It also
correctly named the missing fixture as the thing needed to close the gap, which is exactly what §2 above
adds. That hand-off was accurate in every particular.

## 5. My own errors, named

First draft of the two new CONTRACT.md change-log rows was inserted at the TOP of the table, under the
header — wrong; the table is oldest-first (every existing row confirms this) and I nearly landed the
newest entries first. Caught before committing by re-reading the table's actual ordering rather than
assuming, and moved both rows to the true end.

## 6. Not touched this round

- `OPEN-FINDINGS.md` — not edited (Dave sets Status); `24LINEAGE-P6` is resolved in substance, row left for
  the operator/auditor to close.
- `24LINEAGE-P4`'s other still-open items (the CONTRACT.md Round-4 change-log row — now added as part of
  §2 above, incidentally; the ring-compound false-positive gate and the unenumerated-tag closure fixture
  per family were previously closed at `REVIEW-r161`/`r162` per that row's own text, so nothing further was
  owed there this round beyond the change-log gap, which is now closed).
- `24CONF-P1`, `24CONF-P11` (reviewer halves already complete, waiting on builder/operator — see §0).
- `24LINEAGE-P5` items 1/2/4 — builder/operator lane, untouched.

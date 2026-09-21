# REPORT — 24GROUND-P37 / SUP-2 (builder pass, 2026-09-21)

## What I found at session start

`gates/grounding-support/CONTRACT.md` §5-§7 and `G-SUP-i`/`G-SUP-j`/`G-SUP-k` in
`g_sup_a_lexical_overlap_is_not_a_support_relation_test.go` were already authored, uncommitted, in the
working tree — reviewer work against `24GROUND-P37` (HIGH, `AUDIT-FINDINGS-2026-09-21-PROVER184.md`, the
diagnosis of the live `24GROUND-P36` 9/9 grounding failure). RED at HEAD, as CONTRACT §6 states.

## What I built

`sentenceBacksClaim`'s condition (3) (`api/grounding/support.go`, order/relation check) could not tell a
TRUE relation inversion ("A exceeds B" ⊬ "B exceeds A") from a genitive/PP alternation of a single
attribute-noun ("the loop operates at a pressure of X" ⊢ "the pressure of the loop is X") — both change local
bigram adjacency, only one changes truth value. Added `admitsBlockRelocation` (+ `containsRun` helper),
consulted as a fallback ONLY when the ordinary bigram check fails: does the claim equal the chunk's own token
sequence with exactly one contiguous block (length ≥ 2) cut out and reinserted elsewhere, with everything
else — in particular whatever sits on both sides of the cut — landing back exactly where the chunk put it?
No vocabulary, no attribute-noun lexicon (same "read off the sentence" posture conditions (5)/(6) already
use, and required by `G-SUP-j`'s "closes the class, not the one measured instance" design).

**Hand-verified before writing code, then measured after:** all four SUP-2 arms.
- `G-SUP-i`/`G-SUP-j` (must ADMIT): exactly one valid split each — the ENTITY block relocates; the
  ATTRIBUTE+VALUE remainder is literally contiguous in the chunk both before and after excision.
- `G-SUP-d`/`G-SUP-k` (must REFUSE): no valid split for either — every candidate block's "remainder" fails to
  reappear as literal chunk material, because a true argument swap breaks the surrounding text too, not just
  the two edges of the swapped token.

## Where it stands — RED, blocked on a cross-unit conflict, not on this fix

`admitsBlockRelocation` works exactly as designed (confirmed directly: a chunk-only variant of `G-SUP-i`'s
pair, with the trailing "under standard load" clause removed, returns `backs=true` through the full
`ChunkBacksClaim` path). But `G-SUP-i`/`G-SUP-j` AS FIXTURED are still RED, because condition (6)
(`dropsScopeAdjunct`, `24GROUND-P16`) independently refuses them: both chunks end in a trailing "under X"
clause the claims drop, and condition (6) exists specifically to refuse that, position-independently.

This is not a gap in my fix — it is a genuine conflict between two frozen exams. `G-SUP-i`'s chunk is the
VERBATIM corpus sentence that `gates/grounding-frame-position`'s already-accepted `b1T_trailing_shipped` row
freezes to `backs: false` for the SAME dropped clause, even for a plain verbatim-prefix claim with no
reordering at all. Filed as `ops/conductor/DECISIONS-PENDING.md` D-12, with three options and a
recommendation (trim the fixture chunks, the smallest change that doesn't touch condition (6) or
`grounding-frame-position`'s frozen row) — not ruled on here, per the conductor addendum (proposer never
equals decider).

## Verification run this pass

```
CGO_ENABLED=1 go build ./...                                                    # clean
go test -tags gate -run TestGSUP_ChunkMustActuallyBackTheClaim ./gates/grounding-support/ -v
  # 11/13 pass; G-SUP-i, G-SUP-j RED (condition (6), see above); all else green including G-SUP-d/k
```

Regression sweep (every unit that reaches `sentenceBacksClaim`/`ChunkBacksClaim`, scoped per CLAUDE.md — never
bare `./gates/...`), each run twice (with my fix, and with `support.go` swapped back to HEAD) where it showed
red, to separate pre-existing red from anything I introduced:

- Green, unaffected: `grounding-frame-position` (+ `ceiling`), `grounding-frame-punctuation` (+ `ceiling`),
  `grounding-case`, `grounding-bare-value`, `grounding-negation-count`, `grounding-determiner`,
  `grounding-segmentation`, `grounding-veto-decision`, `grounding-veto-denial-wrapper`,
  `grounding-veto-injection`, `grounding-veto-seam`, `grounding-support-per-fact`,
  `grounding-support-within-sentence`, `entail-respawn-reverify`, `entail-activation`, `gates/D0` `TestG09`.
- Red BOTH with my fix and at HEAD (confirmed pre-existing, unrelated — a `report the ... line is UNKNOWN`
  wire-report assertion, not `sentenceBacksClaim`): `grounding-frame-class`, `grounding-projection`,
  `grounding-veto-coverage`, `provenance-class-closure`.
- `grounding-support-per-clause`: no packages (uncompiled at HEAD, pre-existing, documented in `support.go`
  condition (5)'s own comment as never-built — `24GROUND-P10` SUPERSEDED).

```
sh scripts/citations.sh --check     # violations=0
sh scripts/lineage.sh --check       # violations=0, un-attested=0, files=375
```

## What I committed

- `api/grounding/support.go` — `admitsBlockRelocation` + `containsRun`, condition (3)'s fallback wiring.
- `TODO-24GROUND-P37-builder.md`, this report, `ops/conductor/DECISIONS-PENDING.md` D-12.

**NOT committed** (not mine to commit — reviewer-authored, `gates/`): `gates/grounding-support/CONTRACT.md`,
`gates/grounding-support/g_sup_a_lexical_overlap_is_not_a_support_relation_test.go`. Both were already
modified, uncommitted, in the working tree at session start. Flagging the same hazard D-4's note already
named for a different pair of files: `docs/03` §6 — an uncommitted memory is one `git clean` from gone.
Someone with the pen (reviewer or adjudicator) should commit these, or route D-12's option 1 through the
reviewer first if the fixture is going to change anyway.

## HOLES

- `admitsBlockRelocation`'s match is byte-for-byte token identity — a real constraint, and I could not
  construct a false-admit for either inversion fixture by hand (tried every split for both). Not a proof of
  completeness: a sentence whose predicate recurs with genuinely symmetric surrounding tokens on both sides
  (contrived, not seen in this corpus) is the named, un-closed ceiling — same posture conditions (4)/(5)/(6)
  already take toward their own.
- CONTRACT §1's second candidate fix axis (wiring `activateEntail`'s NLI specialist into the self-provisioned
  loadout path) is untouched — explicitly deferred to the reviewer by `CONTRACT.md` itself, out of this
  builder pass's scope.
- D-12 is the live blocker: `24GROUND-P36`/`24GROUND-P37` do not actually resolve end-to-end until it is
  ruled and, if option 1, the fixture is trimmed and this gate goes green.

## ADDENDUM (2026-09-21, continuation session)

D-12 was ruled (option 1, `e8eeaeb39`) and the reviewer trimmed `G-SUP-i`/`G-SUP-j`'s fixture chunks
accordingly (found uncommitted in the working tree at this session's start, same as the original CONTRACT
amendment). Re-ran the gate and the full regression sweep listed above with no code changes: `gates/grounding-
support` is now green 13/13 (`G-SUP-i`/`G-SUP-j` ADMIT, `G-SUP-d`/`G-SUP-k` still REFUSE), every regression
unit above still green, tripwires clean. No product code change was needed — `admitsBlockRelocation` worked
exactly as designed once the fixture stopped colliding with condition (6). See `TODO-24GROUND-P37-builder.md`
"OUTCOME PART 2" for the full command list. Builder-side work on this unit is done; still not committing
`gates/grounding-support/CONTRACT.md`, the test fixture, or the reviewer's new
`gates/grounding-support/mutants/g-sup-ij-drop-block-relocation.{gate,sh}` acceptance mutant — all
reviewer-authored, not builder's to commit or run.

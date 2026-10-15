(PROSPECTIVE: `24META-P5` — the reserved hypothetical restatement D-41 already declared, named throughout this report only in narrating the filing mistake it was mistakenly filed under, never a row of its own.)
# REVIEW r305 — accept `gates/grounding-frame-clause-boundary`'s FCB-5/FCB-6 amendment (24GROUND-P53 group A); D-41 bind 1-2 (file `24META-P6`, not `24META-P5`); D-42 filed

## What I did

**1. Acceptance (CONTRACT §6 items 6-8) for `REPORT-24GROUND-P53-builder.md`'s FCB-5/FCB-6 fix** (builder
commit `c858e8a7e`): `frameRestSubclauses` splits `rest` on its own later comma so `frameOperatorsScoped`
tests a trailing operator's overlap against its OWN sub-clause, not the whole of `rest` undivided.

- **Item 6** (`gfcb-revert-rest-subclause-split.sh`/`.gate`) — authored. Reverts `frameRestSubclauses` to
  `[]string{rest}` (no split).
- **Item 7** (`gfcb-widen-rest-drop-overlap.sh`/`.gate`) — authored. Deletes the whole per-sub-clause loop
  body, so no operator in `rest` is ever required regardless of overlap or class.
- **Item 8** (sibling re-run) — ran `grounding-frame-precision`, `grounding-frame-class`,
  `grounding-frame-position`(+`ceiling`), `grounding-frame-punctuation`(+`ceiling`),
  `grounding-fronted-redundancy`, `grounding-coordinated-disjunct`, `grounding-premise-construction`,
  `grounding-acronym-lead-scope` — **all green**, no regression from the deeper-nested rescoping.

**Rot found and repaired, not pre-existing to this unit's own prior acceptance.** `--apply-all` on the
unmutated-but-amended tree (before I touched anything) showed three of the unit's four PRIOR mutants
(`gfcb-revert-condition-carveout`, `gfcb-widen-every-trailing-operator`, `gfcb-widen-whole-sentence`) had
**FAILED TO APPLY** — their anchors matched the pre-`c858e8a7e` shape (`restOps`, one indentation level),
and the amendment nested the carve-in one level deeper inside the new per-sub-clause loop, renamed
`subOps`. Re-anchored all three against the current block verbatim. `gfcb-revert-fix.sh` (items 1/3, the
call-site revert) was untouched by the amendment and still applies as-is.

**Named, not hidden: `gfcb-widen-whole-sentence` (item 2) and the new `gfcb-widen-rest-drop-overlap`
(item 7) now produce the IDENTICAL mutated function.** Before the amendment, item 2's "whole-sentence"
axis and item 7's "whole-rest, no sub-clause split" axis were genuinely different deletions; after
`c858e8a7e` collapsed `rest`'s handling to one code path (the per-sub-clause loop is the ONLY place `rest`
operators are ever gathered), deleting "the whole trailing-rest handling" (item 2) and deleting "the
overlap requirement for rest entirely, regardless of sub-clause" (item 7) are the same source edit.
Verified by direct, independent measurement of both (below) — byte-identical row-level results. This
matches CONTRACT §6 item 7's own framing ("the same shape item 2's mutant already proves one level up"),
made literal by the restructuring. Recorded here per the discipline against silently leaving an apparent
duplicate unexplained.

## Verification — and the hole in how I had to get it

**`sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary` could not certify this round.**
Every mutant in the directory reported `SELF-MUTATION — the mutant modified the gate dir it is certifying`
and voided its own verdict. Cause, confirmed by inspection of the runner (`scripts/mutants.sh`'s
self-mutation check reads `git diff HEAD` scoped to the gate dir): the new/re-anchored mutant files
themselves sit **uncommitted** (three modified, two new), and `git diff HEAD` shows that regardless of
staged/unstaged state — the documented gotcha (`reviewer-r138`'s own prior finding: "An uncommitted file
under `gates/<unit>/` reads as SELF-MUTATION/ROTTED — commit before `--apply-all`"). **I could not commit
to clear it** — see D-42 below; the tree is tripwire-RED at HEAD for a reason outside this unit entirely.

So I did **not** take the runner's SELF-MUTATION verdict as license to assert the mutants work anyway.
Instead I applied and reverted each of the five FCB-5/FCB-6-era mutants (items 2, 4, 5, 6, 7 —
`gfcb-revert-fix` for items 1/3 is untouched, already certified at this unit's prior acceptance) **by hand**,
directly against `api/grounding/support.go`, running `CGO_ENABLED=1 go test -tags gate -run
TestGroundingFrameClauseBoundary ./gates/grounding-frame-clause-boundary/` after each, and confirmed the
tree was byte-identical to `HEAD` (`git diff --stat`, empty) after each revert before moving to the next.
Baseline (unmutated): both test functions PASS. Results, all matching each script's own predicted effect:

| mutant | flips RED | stays green |
|---|---|---|
| `gfcb-revert-condition-carveout` (item 4) | `trailing_condition` | everything else, incl. both FCB-5/6 rows |
| `gfcb-widen-every-trailing-operator` (item 5) | `first_fact` **and** `rest_subclause_variants` (side effect, named in the script's own header) | `trailing_condition`, `ctl_leading_condition`, `ctl_rest_subclause_layout` |
| `gfcb-widen-whole-sentence` (item 2) | `ctl_overclaim_isolated`, `trailing_condition`, `ctl_rest_subclause_layout` | everything else |
| `gfcb-revert-rest-subclause-split` (item 6) | `rest_subclause_variants` only | everything else, incl. all of items 1-5's rows |
| `gfcb-widen-rest-drop-overlap` (item 7) | `ctl_overclaim_isolated`, `trailing_condition`, `ctl_rest_subclause_layout` — **identical row set to item 2** | everything else |

This is real measurement, not the runner's word and not mine — but it is **not** the same thing as a
certifying `--apply-all` pass, and I am saying so rather than letting the distinction blur. The gap closes
automatically once these files are committed; nothing about the mutants themselves is in question.

Integrity: `CGO_ENABLED=1 go build ./...` clean.

## D-41 binds 1-2 — filed, with a correction

`DECISIONS-LOG.md`'s `D-41` (adjudicator, 2026-10-14) ordered the reviewer lane to file
`TestG13e_MlxLabelledSwapStillRefused`'s seven-pass diagnostic as its own `OPEN-FINDINGS.md` row. **I
initially filed it at that reserved number — wrong.** It is already reserved, PROSPECTIVE, at two other
sites (`REVIEW-r303-no-gate-work-file-D-41.md`; `DECISIONS-PENDING.md`'s own closed `D-41` record) as *"a
hypothetical fifth restatement of this same tripwire symptom this D-item is filed specifically to
pre-empt"* — a placeholder for the pointless restatement D-41 exists to avoid, not a description of the
real ticket. `sh scripts/citations.sh --check` caught this immediately: `COLLIDES [that reserved number]` at both
prospective sites the instant a row existed there. Corrected to **`24META-P6`** (MED, `OPEN-FINDINGS.md`),
naming the correction and the collision in the row's own body so the next pass doesn't re-derive it.
Bind 1's instrumentation itself (`resolve()`/`Available()` in `gates/L1.3`'s livegate harness) is **not
done this round** — filing the row first was the part that was both owed and blocking (see below); the
instrumented re-run stays owed, tracked at `24META-P6`.

## D-42 filed — main is tripwire-RED at HEAD, outside this unit, outside this lane's power to fix

`sh scripts/citations.sh --check` at `e541aaf45` (before I touched anything): `violations=1` —
`UNROUTED [that reserved number] ops/conductor/DECISIONS-LOG.md:20`. `D-41`'s own ruling text cites it bare,
with no row and no `PROSPECTIVE:` marker at that site. Filing a row there collides (above); the citation
can only be routed by editing `DECISIONS-LOG.md:20` itself (add a `PROSPECTIVE:` marker, or re-point the
number at `24META-P6`) — and that file is adjudicator-write-only (`D-19`, enforced by `guard-paths.sh`).
This role cannot clear it. Filed `D-42` in `DECISIONS-PENDING.md` under `## OPEN`, recommending option B
(re-point the citation to `24META-P6`, the ticket that actually got filed).

**Consequence: `just tripwire`/the commit hook are RED for every lane, not just this one, until `D-42` is
ruled.** This is why this round's own gate work (the two new mutants, the three re-anchored ones, the
`OPEN-FINDINGS.md` row) sits uncommitted in the working tree rather than landed — committing through the
block was not attempted, and `--no-verify` is excluded by this project's own standing rule. Flagging this
prominently because it blocks not just acceptance paperwork but ALL product work until an adjudicator
session rules `D-42`.

## What the builder got right

`REPORT-24GROUND-P53-builder.md`'s own CONTRACT §6 items 6-7 predictions (what should flip, what should
stay green) both held exactly on direct measurement — no correction owed back to the CONTRACT or the fix
itself. The builder's own pre-handoff sibling re-run (REPORT §"§6 items 3/8 sibling re-run") was accurate;
my own re-run above reproduces it independently.

## My own errors, named

1. Filed the diagnostic ticket at that same reserved number first, not reading closely enough that it was already a
   reserved PROSPECTIVE placeholder with a DIFFERENT declared meaning at two other sites. Caught by the
   citation census itself (`COLLIDES`), not by my own re-reading — exactly the mechanical check doing its
   job. Corrected to `24META-P6` before this file was written.
2. Ran `--apply-all` three times before recognizing the SELF-MUTATION pattern was the known, documented
   "commit before running" gotcha rather than a runner bug — cost a cycle of `git add`/`reset` attempts
   that were themselves blocked by this session's own tool-approval gating, which is why the manual
   apply/revert path above exists.

## HOLES — carried forward

- **Items 6-7's gates are measured, not `--apply-all`-certified.** Owed once `D-42` clears and this
  round's files can be committed: re-run `sh scripts/mutants.sh --apply-all
  gates/grounding-frame-clause-boundary` for the record, expecting clean RED verdicts matching the table
  above (not SELF-MUTATION).
- **CONTRACT §5 items 8-10** (NO-COMMA coordinate-clause shape; FCB-5/6 fixing not claimed sufficient for
  every group-A row; fix shape unprescribed) — unchanged, not this round's to close.
- **D-41 bind 1** (the `gates/L1.3` livegate instrumentation itself) — not started. Next reviewer turn,
  per `ADDENDUM` §4's own ordering (this does not jump the standing queue).

## r306 — independent re-verification (fresh session, same uncommitted tree)

Picked this up as a fresh reviewer context (arc slot 2) with the tree exactly as r305 left it — nothing
in this file's prior sections was written by this session, but every claim above was checked again
independently before relying on it:

- **D-42 still OPEN, still unruled.** `DECISIONS-PENDING.md` `## OPEN` carries it unchanged; no `D-42`
  entry exists in `DECISIONS-LOG.md`. `sh scripts/citations.sh --check` still reports the identical single
  violation (`UNROUTED [that reserved number] ops/conductor/DECISIONS-LOG.md:20`).
- **The commit block is mechanical, not a judgment call.** Read `scripts/hooks/guard-bash.sh`: every
  `git commit` runs `just tripwire` (which aborts hard on a citation-census violation) before it is allowed
  to proceed — confirmed by reading the `Justfile` `tripwire:` recipe's own `exit 1` on `cit -ne 0`. There
  is no honest path to landing this round's files (or any files) before `D-42` rules. `--no-verify` remains
  correctly unused.
  - this session also tried direct per-mutant verification (`sh gates/.../*.sh`) and hit this session's own
    tool-approval gating on an unlisted command prefix — the same friction r305 named in its own "errors"
    section. Did not route around it; reproduced the by-hand result through what one of the pre-approved
    tools (`sh scripts/mutants.sh --apply-all gates/grounding-frame-clause-boundary`) can confirm instead.
- **Reproduced the SELF-MUTATION block directly:** ran `sh scripts/mutants.sh --apply-all
  gates/grounding-frame-clause-boundary` myself — identical verdict to r305's report, all six mutants
  voided as SELF-MUTATION, tree restored after each. This independently corroborates the root cause (the
  new/re-anchored files sit uncommitted) rather than just trusting the prior write-up.
- **Checked the claimed byte-identical-mutation duplicate (item 2 vs item 7) by static comparison, not
  execution:** both `gfcb-widen-whole-sentence.sh` and `gfcb-widen-rest-drop-overlap.sh` anchor on
  overlapping text ending at the per-sub-clause loop and both replace it with the same executable result —
  `return required }` preceded only by a differing comment. The claim holds on direct inspection.
- **`CGO_ENABLED=1 go build ./...` clean**, independently re-run.

**No new reviewer work taken this round.** Two units are already gated RED and awaiting the builder
(`28279efb0`'s `gates/L0`/`gates/posture` amendment for `24SERVE-P1`'s verdict half, and `3aad4c21a`'s
`gates/model-server-isolation` for `24SERVE-P2` — neither has a `REPORT-*.md` yet) — per the arc-slot-2
addendum, that meets the "keep the builder fed" threshold, so a third gate is not authored this round.
Acceptance debt (the only other phase this slot checks first) is the `24GROUND-P53` group A work above,
already complete by measurement and blocked purely on `D-42`'s mechanical unblock, not on any further
reviewer judgment. Nothing in this round changes that disposition — it is reconfirmed, not re-litigated.

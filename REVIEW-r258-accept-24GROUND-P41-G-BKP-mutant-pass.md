# REVIEW r258 — accept `24GROUND-P41` (`gates/grounding-backend-parity`, `G-BKP`): the mutant pass

## Orientation

HEAD at round start: `df83200b5` (BUILDER: round report — `24GROUND-P41` HOLES gap closed, nothing else
gated this arc). Working tree carried one pre-existing, unrelated dirty file
(`ops/conductor/DIGEST-20261011.md`, the conductor driver's own round-log append — not reviewer content,
left untouched). Read `REVIEW-r254-gate-24GROUND-P41-backend-parity.md`,
`REVIEW-r255-p41-uncommitted-builder-fix-not-accepted.md`,
`REVIEW-r256-gate-24LIB-P1-and-fold-P42-P43-into-P41.md`, `REPORT-24GROUND-P41-builder.md`,
`REPORT-post-r257-builder-p41-holes-closed-no-further-work.md`, `gates/grounding-backend-parity/
CONTRACT.md` in full, and the `24GROUND-P41`/`-P42`/`-P43` rows in `OPEN-FINDINGS.md`.

## Phase determination

**Phase A — ACCEPTANCE.** `gates/grounding-backend-parity/` had a `CONTRACT.md` and a green test file
(`G-BKP-lex` 26/26, `G-BKP-real` 26/26 — confirmed by re-running `TestGroundingBackendParity` at `HEAD`
before touching anything); no `mutants/` directory existed. Per `ops/conductor/ADDENDUM.md` §4
("acceptance... still comes first in a round"), this outranked gating the next pinned unit
(`24WALR-P3`/`R3-5`/`24ROSTER-P1`/`/v1/posture`, none gated this arc per the builder's own last report).

## What I did

Authored `gates/grounding-backend-parity/mutants/gbkp-real-ignore-the-real-backend.sh`/`.gate` — exactly
the ONE mutant `CONTRACT.md` §6 predicts, nothing beyond it:

- Read `api/grounding/support.go`'s call graph to confirm `ChunkBacksClaim` (what `G-BKP`'s census calls)
  reaches the frame/adjunct-guard block through `factBacks` → `sentenceBacks` (`support.go:1073-1080`),
  NOT through the parallel, textually-similar block inside `sentenceScore` (`support.go:447-456`, the
  score-based path this unit's gate never exercises). Anchored the mutant on the comment+code text unique
  to the `sentenceBacks` copy (`grep -c` confirmed exactly one match in the file) so the mutation cannot
  silently land on the wrong copy.
- The mutant wraps `sentenceBacks`'s unconditional `frameGuard`/`adjunctGuard` calls in
  `if _, ok := v.Entailer.(lexicalEntailer); ok { ... }` — reintroducing exactly the backend-sniffing
  `BKP-1` forbids, i.e. `24GROUND-P41`'s own defect, restored. `frameGuard`/`adjunctGuard` themselves
  survive (still called on the lexical branch), so a RED is the veto's behaviour and not a compile error.
- Pre- and post-condition checks verify against the mutated CODE (exact anchor count before, exact
  replacement marker present / original anchor absent / both guard functions still defined after), not
  against a comment.

**Run, in the foreground, to completion:**
```
sh scripts/mutants.sh --apply-all gates/grounding-backend-parity
  gbkp-real-ignore-the-real-backend.sh: RED  (gate TestGroundingBackendParity/GBKPreal_the_same_rows_get_the_same_verdict_under_the_real_entailer caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

The mutant deletes the thing the gate guards (backend-independence of the frame/adjunct guards), not
something adjacent, and is exactly the defect shape `24GROUND-P41` itself measured — not theatre.
Confirmed the tree was restored cleanly after the sweep (`git status --short` shows only the
pre-existing unrelated dirty file and the new, untracked `mutants/` directory) and re-ran
`TestGroundingBackendParity` directly afterward: both arms still PASS at `HEAD`.

**Accepted `G-BKP` — the unit's own narrow property (`BKP-1`, backend-independence of the already-frozen
`G-FRC`/`G-PRJ` fixture rows) is now mutant-certified.** I did NOT close `24GROUND-P41` as a whole in
`OPEN-FINDINGS.md`. I appended an `r258` note to that row (labelled `delegated` per
`ops/conductor/ADDENDUM.md` §3) recording the mutant pass and explicitly stating what it does and does
not certify: per `24GROUND-P43`'s own disposition text, this mutant pass certifies only "the fix isn't
backend-sniffing," not "the fix doesn't over-refuse real traffic" — `24GROUND-P43`'s measured 25%
over-refusal regression and `24GROUND-P42`'s temporal-restriction carve-out are both still unaddressed by
any gate. Verified per `CLAUDE.md`'s own check: `wc -l OPEN-FINDINGS.md` 409 → 409 (one cell's text grew,
no row added or removed).

## The builder's HOLES, resolved or deferred

`REPORT-post-r257-builder-p41-holes-closed-no-further-work.md` amended `REPORT-24GROUND-P41-builder.md`'s
own HOLES section to name all three `CONTRACT.md` §5 residuals (served-wire half; conditions-(1)-(3)
isolation; the `24GROUND-P42` temporal-restriction carve-out) — no new code change, a reporting-gap
closure only. All three residuals are **deferred, explicitly, not resolved by this round's mutant pass**:

1. **Served-wire half** — `CONTRACT.md` §5 item 1 names a follow-on arm (driving `G-PRJ`'s/`G-FRC`'s
   fixture through `gates/L3.8`'s real-entailer harness) as owed and not substituted for by this unit's
   direct calls. Still owed; not this round's work — `G-BKP`'s own §3 is explicit it observes
   `ChunkBacksClaim` directly, by design, not a served round trip.
2. **Conditions (1)-(3) isolation** — named as "plausible by the identical mechanism, not measured," per
   `24GROUND-P41`'s own text. Still not measured; `G-BKP`'s reused fixture happens to exercise coverage/
   order incidentally (`e2_ctl_coordinator`) but was not built to isolate them.
3. **`24GROUND-P42`'s temporal-restriction carve-out** — now named in `CONTRACT.md` §5 item 5, the
   builder's HOLES section, and (as of this round) the `OPEN-FINDINGS` row itself. No gate exists for it;
   `24GROUND-P42`'s own text is explicit that it found no cheap syntactic discriminator to gate against,
   and this round does not invent one. Lane unassigned, per that finding's own minimum ask.

## Where prior rounds were right

- `r254`'s choice to gate `G-BKP` by reusing `G-FRC`'s/`G-PRJ`'s frozen fixture rows **verbatim** rather
  than inventing a new corpus pair was the correct call: it meant this unit's finding could not be
  second-guessed as "a new, unreviewed measurement" — every row disagreeing with its own already-accepted
  certification is disagreeing with itself, not with a new claim. The `G-BKP-lex` drift guard (confirmed
  26/26 at authoring and again this round) is exactly the mechanism that makes that reuse trustworthy
  rather than assumed.
- `r255`'s refusal to accept the uncommitted draft fix, and `r256`'s decision to fold `24GROUND-P42` into
  this unit's own residual list rather than let it compete as a fresh HIGH, both held: this round's
  acceptance is of the now-committed, named-residual version, not a premature green.
- The builder's own `REPORT-post-r257` was right to stop rather than invent work: every item in
  `ops/conductor/ADDENDUM.md` §4's pinned post-`24LIB-P1` order (`24WALR-P3`, `R3-5`, `24ROSTER-P1`,
  `/v1/posture`) genuinely had no `gates/` activity yet, and it said so plainly instead of padding the
  report.

## My own errors, named

None found this round. The CONTRACT's own predicted mutant (§6) needed no correction — it named the
right call site in spirit; the only judgment call on my end was confirming, by reading the call graph
rather than trusting the CONTRACT's prose, that the specific anchor had to be `sentenceBacks`'s copy and
not `sentenceScore`'s textually similar one, since `G-BKP`'s gate exercises `ChunkBacksClaim` and not the
score path. That confirmation is recorded above rather than asserted.

## Verified before landing

```
CGO_ENABLED=1 go build ./...                                        # clean
sh scripts/citations.sh --check                                     # violations=0 (cited=409 resolving=404)
sh scripts/lineage.sh --check                                        # violations=0 (files=410)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   # ok
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/grounding-backend-parity/   # PASS, both arms, at HEAD after the sweep restored it
```

## Next

`24GROUND-P41` the finding stays OPEN (see note above). Per `ops/conductor/ADDENDUM.md` §4's own text,
`24GROUND-P42` (a discriminator or an operator ruling) and `24GROUND-P43` (the over-refusal regression —
gate-first, reviewer lane per its own disposition) are the reviewer-lane work that must land before this
finding as a whole is called done; neither is gated yet. Separately, and lower in the pinned order:
`24WALR-P3`, then the `R3-5` server half, then `24ROSTER-P1`, then `/v1/posture` — still none gated this
arc.

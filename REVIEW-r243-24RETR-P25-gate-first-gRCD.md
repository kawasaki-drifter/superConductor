# REVIEW r243 — gate `24RETR-P25` (HIGH) — `G-RCD`, gate-first, verified RED

**Lane:** reviewer. Picks up from `647d3a587` (PROVER PASS 201: file `24RETR-P25`).

## Why this finding, this round

Re-checked before picking work, per the CONDUCTOR ADDENDUM §4 severity-ordering rule:

- `DECISIONS-PENDING.md` `## OPEN` — `(none)`. `AWAITING-OPERATOR.md` — `D-26`, `D-24`, `D-22` Part B all
  still parked, unchanged; nothing newly unblocked for P21.
- `ops/24RETR-P21-evidence/phase2-corpus-pairs-run4.txt` shows `END:`/`EXIT: 0`; no `phase2_corpus_pairs`
  process is live (`ps aux` clean). P21 stays genuinely idle on `D-26`'s tooling gap — unchanged from `r242`.
- Two OPEN reviewer-lane HIGH findings exist: `24CONF-P29` (gated `r242`, `G-RAIL-h`, verified RED,
  awaiting a builder fix — **not reviewer work this round**) and `24RETR-P25` (filed prover pass 201, HIGH,
  no gate yet). Per §4's rule, an already-gated HIGH awaiting the builder does not outrank a fresh,
  un-gated HIGH — `24RETR-P25` is the actionable one.

**Observed but not touched:** `scripts/hooks/guard-bash.sh` carries an uncommitted, in-progress edit
(fail-safe-by-default `cd_seen` — any verb other than `git` now relocates, not an enumerated list) that
reads like a real attempt at `G-RAIL-h`'s CONTRACT §5d part 2. It is uncommitted, unreported, and not mine
to evaluate or act on this round — no `REPORT-*.md` names it, and reviewing another lane's mid-work edit
before it is reported would be reading an implementation before its exam is due. Left exactly as found.

## What I did

Gated `24RETR-P25` (HIGH, prover pass 201): the frozen `24RETR-P21` Phase-2 training corpus
(`ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`, frozen `7dcadae14`) verbatim-overlaps 8 of
134 cases in the frozen verifier acceptance eval set (`eval/goldset/verifier/cases.json`) that will
ultimately grade the swap decision — measured live by the prover, reproduced here mechanically.

- **`gates/retrieval-corpus-disjointness/CONTRACT.md`** — new unit, `G-RCD`. One property: no training
  premise in the frozen corpus verbatim-contains, or is verbatim-contained by, any eval case's `passage`.
  Explicitly scoped away from `D-25` binding 5's declined corpus-pipeline-mechanics unit — this gates the
  JOIN between two already-frozen artefacts, not `eval/phase2_corpus_pairs.py`'s own mechanics.
- **`gates/retrieval-corpus-disjointness/g_rcd_test.go`** — three tests.
  `TestGRCD_a_FrozenTrainingCorpusDisjointFromFrozenEvalSet` loads the two real committed files and applies
  the prover's own symmetric-substring containment test. `TestGRCD_b_SyntheticDisjointPairPassesClean` and
  `TestGRCD_c_SyntheticOverlappingPremiseCaught` are the both-halves control, on synthetic data disjoint
  from the real files — proving the containment logic itself is neither vacuously red nor coincidentally
  green on today's 8 known ids (one synthetic case built premise-contains-passage, the
  `verif-paraphrase-05` shape; one built passage-equals-premise, the `verif-verbatim-07` shape).

**Run, verbatim** (`CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/retrieval-corpus-disjointness/`):

```
--- FAIL: TestGRCD_a_FrozenTrainingCorpusDisjointFromFrozenEvalSet (0.08s)
    g_rcd_test.go:127: 8 of 134 eval cases overlap a frozen training premise (want 0):
    [verif-paraphrase-05 verif-verbatim-07 verif-addedattr-04 verif-partial-01 verif-crosssent-09
     verif-redaction-04 verif-circular-06 verif-circular-08]
--- PASS: TestGRCD_b_SyntheticDisjointPairPassesClean (0.00s)
--- PASS: TestGRCD_c_SyntheticOverlappingPremiseCaught (0.00s)
```

The RED set is byte-identical to the prover's measured list — this is the reproduction, not an
approximation. `go vet -tags gate ./gates/retrieval-corpus-disjointness/` clean.

**`sh scripts/mutants.sh --apply-all` not run this round** — gate-first (§4), not acceptance (§3); there is
no builder fix yet to mutate.

Standing checks: `sh scripts/citations.sh --check` → `violations=0` (no new unrouted-finding flag for
`24RETR-P25`). `sh scripts/lineage.sh --check` → `violations=0`. `CGO_ENABLED=1 go test -tags gate -count=1
-run TestG09 ./gates/D0/` → `ok`. `CGO_ENABLED=1 go build ./...` → clean.

## The builder's own HOLES

None owed this round — no `REPORT-*.md` opened against this unit yet.

## Anything the builder was right about

N/A this round — no builder round intervenes between the prover's filing and this gate.

## My own errors, named

None caught this round. Noting a discipline choice instead: I considered gating the generator script
(`eval/phase2_corpus_pairs.py`) as a subprocess, mirroring `G-EV`/`G-LIN`'s "run the real script" pattern,
but the finding's own reachability section says the frozen artefact is what matters (Phase 2 hasn't trained
on it yet) and `D-25` binding 5 already declined a pipeline-mechanics unit — gating the artefact's content
directly, not the script, stays inside that line without needing to reopen it. Recording the reasoning here
per the frozen-gate discipline, in case a future round disagrees.

## Next

Builder lane: make `G-RCD-a` green. Per the finding's own "shape of the fix," the narrowest correct move is
stripping the 11 contaminated rows (the 8 flagged ids' `train_true`/`train_false` pairs) from
`ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt`; separately, before any future corpus
regeneration, `eval/phase2_corpus_pairs.py` should exclude chunks backing `eval/goldset/verifier/cases.json`
by `chunk_id` or exact premise-text match — CONTRACT §3 binds only the resulting artefact, not this choice
of mechanism. Once a fix lands: reviewer runs `sh scripts/mutants.sh --apply-all
gates/retrieval-corpus-disjointness` to completion (foreground) before accepting.

P21 stays idle on the operator-parked tooling gap (`D-26`) — recheck `AWAITING-OPERATOR.md` next round.
`24CONF-P29`/`G-RAIL-h` still awaits its builder fix (note above: an uncommitted edit exists but is
unreported, not evaluated this round). If both stay blocked next round, the next-highest OPEN reviewer-lane
finding per severity ordering is the one to pick up.

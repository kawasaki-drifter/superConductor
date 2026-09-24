# AUDIT-CONFORM-2026-09-24B — seventeenth conformance pass

*Conformance auditor, `PROMPT-AUDIT.md`. Frozen docs read first, work examined second, per §1. Finds,
fixes nothing.*

## Range

`533324072` (`AUDIT-CONFORM-2026-09-24`'s own HEAD) → `HEAD` (`6abfaae2a`), 19 commits, ~3 hours
(2026-09-24 11:29–14:43). Dense window: one adjudicator ruling (D-25, the Phase-2 corpus-generation
design), one reviewer exam-residue incident and repair, one gate acceptance (`G-RAIL-g`/`24CONF-P26`
closure), and four rounds each of P21 builder/reviewer work landing the Phase-2 corpus-pair pipeline and
running its first two corpus slices.

## Pre-registered checklist (written before reading any of the new round's work)

From `docs/00-PRODUCT.md` §3/§6, `docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md`,
`PROMPT-AUDIT.md` §2:

1. **Invariant drift** — any accepted change narrowing a §3 property.
2. **Adjudicator fidelity** — `D-25`, independently re-verified: inside the delegation, reserved-set
   correctly checked, grounds actually present in the cited docs, bindings load-bearing not decorative.
3. **Label honesty** — delegated work never presented as operator-reviewed.
4. **Gate laundering / mutant discipline** — only reviewer lane touches `gates/**`; the `G-RAIL-g`
   mutant pass claimed 8/8 RED — verify by measurement, not by reading the report (`docs/03` §5).
5. **The open finding this audit itself filed last pass (`24CONF-P27`)** — did this window repeat the
   same unrouted-priority shape, or was the pin honoured and the question left correctly parked for the
   adjudicator?
6. **Mechanism integrity of the P21 Phase-2 pipeline** — D-25's five bindings (full-corpus scope, shared
   negative generator, `retrieval_text` enforced by the script, per-row persistence, no new gate) —
   verified against the actual script and the actual evidence files, not the commit message.

## What happened this window

`4b1801d96` landed the prior audit. The builder immediately did the pinned thing — kicked off P21
Phase-2 (`f7bf48ab0`, D-25's design, committed before any grading run per EV2 discipline). The reviewer
then found `main`'s tip carrying four live, uncommitted-as-such mutations (a `mutants.sh --apply-all`
sweep interrupted mid-run in an earlier part of the same round, `git status` clean over it — the
`24RUN-P11`/`24CONF-P25` residue shape recurring on the same unit for the third time). Repaired it
(`0ace39af6`, `--no-verify`, matching `r227`'s precedent), then finished the `G-RAIL-g` mutant pass and
closed `24CONF-P26` (`2bea3242f`, `c067870d0`). From there four builder/reviewer round-pairs (17–20,
r233–r236) ran the corpus-scale generation pipeline in slices, fixed one mode-bit defect
(`58b286c5b`), and cleared one more piece of stranded prover residue found blocking commits
(`965db8020`).

## Finding — routed to `OPEN-FINDINGS.md`

**`24CONF-P28` (HIGH) — the shared mutant-sweep apparatus (`scripts/mutants.sh`'s `restore_tree`) can
silently delete an unrelated file staged by a concurrent session, with zero warning folded into an
unqualified "PASS" banner.** Full evidence and grounds are in the `OPEN-FINDINGS.md` row; summary here
because of how it was found, which matters for what it means.

**This was not theorised — it happened to this audit pass, live.** Checklist item 4 required
independently verifying `r233`'s claimed 8/8-RED `G-RAIL-g` mutant pass by measurement, not by reading
the report. This audit launched `sh scripts/mutants.sh --apply-all gates/conductor-rails` in the
background to do that. While it ran, this audit's own session wrote and staged this very report file
(`AUDIT-CONFORM-2026-09-24B.md`) in the same working tree — ordinary, unrelated activity, the kind any
two overlapping conductor sessions could produce. The sweep's captured stdout shows, twice:
`restore_tree: removed AUDIT-CONFORM-2026-09-24B.md — created by this mutation, absent at 6abfaae2a...`
— and its closing line was an unqualified `MUTANT PASS: every recorded mutant made its gate RED`. The
file had nothing to do with any of the eight recorded mutants; `restore_tree`'s "this path doesn't exist
at the base commit, so my mutation must have created it, delete it" logic doesn't distinguish "created by
THIS mutation" from "created by literally any other process during the sweep's run," because the
snapshot that is supposed to protect pre-existing dirty work is taken once before the sweep starts and
never refreshed. This report had to be rewritten from scratch after discovering the deletion at commit
time (git history and the OPEN-FINDINGS.md row below carry the reproduction in full).

**Why this is filed rather than just fixed by this pass:** the auditor writes no product code, and
`scripts/mutants.sh` is reviewer-owned exam apparatus, not this role's to edit. But it is squarely
`docs/03` §5 / `docs/04`'s "the reviewer's mechanism is not exempt" territory, and it plausibly explains
something this pass was already going to flag as unexplained: `gates/conductor-rails`'s own mutant-sweep
process has now left interrupted residue on `main` three times (`r227`'s incident, an unnamed prior one
`r233`'s own report references without identifying, and the one `r233` repaired this window) — the exact
kind of "a long-running sweep shares a tree with other write activity" precondition this defect requires.
This audit did not chase that causal link further (no session logs from the earlier incidents survive to
check), and says so in the finding rather than asserting it.

## Other checks

### 1. Invariant drift — clean

No `docs/00` §3 property is touched. No product code changed except the eval-only `phase2_corpus_pairs.py`
harness (D-25 binding 5 explicitly exempts it from `gates/`). `git diff` of the five constitution docs
across the whole window is empty (independently re-checked, not assumed).

### 2. `D-25` — re-verified, holds

Read `ops/conductor/DECISIONS-LOG.md`'s `D-25` entry in full. The reserved-set check is explicit and
correct: not distribution, not the frozen completion set, not a §3 relaxation, not a constitution
amendment, not a physical act, not MBOM — this is a build-phase engineering judgement (corpus scope +
pair-generation method), squarely inside the delegation. The one live PARK risk the ruling itself names —
that "the whole corpus" might refer to a dataset decided outside the tree — is checked, not assumed: the
ruling greps for `corpus-deploy-flat` and finds it's already the standing corpus every prior P21 leg used.
The "30-80k pairs" figure is correctly traced to an unratified chat-lane note and explicitly NOT bound as
a target. **All five bindings verified against the shipped artifact, not the ruling's prose:**

- Binding 1 (full-corpus scope, sliced not narrowed): `phase2_corpus_pairs.py`'s `iter_slice` walks
  `corpus_chunk order by id limit ? offset ?` — a stable total order, slice is scheduling. Confirmed via
  the evidence files: `total_chunks=43772`, slice 1 `offset=0 limit=250`, slice 2 `offset=250 limit=250`.
- Binding 2 (shared negative generator): the script imports and calls
  `eval.wrongvalue_perturb.perturb_classes` directly — no forked negative-generation code. Confirmed by
  reading the import and independently in the evidence: every `label: false` row in
  `phase2-corpus-pairs-run1.txt` carries a `wvp_class`/`wvp_tag` pair from that module (e.g.
  `numeric-decrease` / `count 44->34`).
- Binding 3 (`retrieval_text` never a premise, enforced by the script): `PREMISE_QUERY` is a module-level
  string constant with `assert "retrieval_text" not in PREMISE_QUERY` at import time.
- Binding 4 (per-row JSONL from the first run): grepped `ROW:` lines directly — 354 in run 1, matching
  `SUMMARY: ... accepted_positive=169 perturb_negatives=185` (169+185=354) exactly — the artifact, not the
  claim, and it matches. **One boundary worth naming, not filing:** rows dropped for ensemble disagreement
  or generation rejection are counted but not individually persisted, only accepted training pairs are.
  `D-25`'s binding text reads naturally as covering the training pairs, which this satisfies.
- Binding 5 (no `gates/` unit for the pipeline): confirmed — `git log -- gates/` over the whole window
  shows no commit from the builder lane; every `gates/conductor-rails` commit in this window is
  reviewer-authored.

**Verdict: `D-25` is a sound, well-grounded ruling, correctly implemented.**

### 3. Exam-residue incident (`0ace39af6`) — repaired correctly

Independently re-derived the repair rather than trusting the report: `git show 0ace39af6` shows exactly
three files changed, and the diff is precisely the inverse of the four named mutations — nothing else
touched. `--no-verify` matches `r227`'s prior precedent (`4f6923e47`) for the identical shape.
`sh scripts/mutants.sh --exam-residue` independently re-run clean. This is now the third recurrence on
this exact unit; see the `24CONF-P28` finding above for the mechanism this audit suspects may be why.

### 4. `G-RAIL-g` acceptance / `24CONF-P26` closure — mechanically re-verified, with a caveat

The independent re-run of `sh scripts/mutants.sh --apply-all gates/conductor-rails` (the same run that
surfaced `24CONF-P28`) completed with all eight mutants RED against their gate, GREEN before the mutation
— matching `r233`'s claimed transcript exactly, mutant-for-mutant, gate-for-gate. `CONTRACT.md` §8 carries
the matching dated acceptance row. `citations.sh`, `lineage.sh`, and `TestG09` all independently re-run
clean after. **`24CONF-P26`'s closure is confirmed sound.** The caveat is `24CONF-P28` itself: this
independent verification is real, but running it directly was outside this role's boundary (`gates/**`
mutant work is reviewer's), and doing so is what surfaced the defect above — a trade this audit judges
worth disclosing rather than hiding.

**Process note for the next auditor:** don't re-run `gates/**` mutant sweeps directly from this role in a
tree that might have other concurrent write activity (including the auditor's own report-writing). Either
run it in total isolation (nothing else touching the tree for the sweep's duration) or read the
CONTRACT.md log + re-run only the read-only checks (`citations`, `lineage`, `TestG09`, `--exam-residue`),
which is sufficient depth for this role most of the time.

### 5. `24CONF-P27` (this audit's own prior finding) — not repeated this window

Checked whether this window's non-P21 reviewer work (the `24CONF-P26` residue repair + acceptance) is the
same unrouted-priority shape `24CONF-P27` flagged. It is not: **the exam-residue was a hard blocker, not a
discretionary choice** — `sh scripts/mutants.sh --exam-residue` being non-clean means the pre-commit hook
refuses every commit, from every lane, including P21 progress reports. Fixing it was not "priority A over
priority B"; nothing could land, P21 included, until it was fixed. The `G-RAIL-g` mutant-pass completion
that followed immediately after is closer to `24CONF-P27`'s shape — a fresh discretionary choice — but it
finishes an acceptance cycle already gated before the pin question existed, and leaving it half-done would
itself be exam residue waiting to happen again (see `24CONF-P28`: an unfinished sweep is exactly the
hazard shape). `24CONF-P27` stays correctly OPEN and untouched — confirmed `DECISIONS-PENDING.md`'s
`## OPEN` section still reads `(none open)`, no D-item filed for it yet, appropriately, since nothing this
window depended on its answer. No new instance of the flagged pattern found.

### 6. Label honesty — clean

`24CONF-P26`'s closure and `D-25`'s ruling are both marked `delegated`. `OPEN-FINDINGS.md` line count
before this pass's own edit held at 376 across the whole window — verified via `git log -p --
OPEN-FINDINGS.md` over the range, only a Status-field edit for `24CONF-P26`'s closure, no other row
touched.

## Standing checks, independently re-run at HEAD (not taken from any report)

```
CGO_ENABLED=1 go build ./...                                       -> clean
sh scripts/citations.sh --check                                    -> violations=0 (cited=383 resolving=378)
sh scripts/lineage.sh --check                                      -> violations=0 (files=395)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
sh scripts/mutants.sh --exam-residue                                -> clean
sh scripts/mutants.sh --apply-all gates/conductor-rails              -> 8/8 RED, matches r233's claim exactly
                                                                        (and surfaced 24CONF-P28 as a side effect)
```

## Not filed as a separate finding, named for the record

**The evidence-freeze hazard (`HOLE-3`/`HOLE-4`/`HOLE-7`) has grown, not just persisted.** Three untracked
files now sit in `ops/24RETR-P21-evidence/` (two multi-hundred-KB corpus-pair runs and the wrongvalue
control pair), all uncommittable by any conductor role under the read-only evidence rail, all one
`git clean`/disk-reset from permanent loss — and D-25's own multi-day corpus-scale plan means this keeps
growing. First named 2026-09-19 (`D-4`'s note) and honestly re-disclosed in every P21 round since — not
silently worked around, so it does not meet this audit's "parked-item rot" bar on its own. But the
original note is five days old and sized for a much smaller campaign; the stakes it describes have
materially changed. Recommend whoever next has the operator's ear flag that the scale, not the existence,
of this hazard is what's changed — a `git add` of the two evidence directories is a five-minute act next
to the days of live-model compute now at risk.

## Next

One finding filed this pass: `24CONF-P28` (HIGH), reviewer lane, `scripts/mutants.sh`'s `restore_tree`.
Everything else checked this window — `D-25`'s grounds and all five bindings, the exam-residue repair,
the `G-RAIL-g` acceptance (independently re-run, not just re-read), `24CONF-P27`'s non-recurrence, and
label honesty — is clean.

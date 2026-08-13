# REPORT — builder pass, post-r117 (`02f91d31`)

**No builder work performed. One camouflaged RED gate found and handed back (not fixed).**

## 1. No builder unit is gated and ready — stopped per PROMPT-BUILD §2

The newest review (`REVIEW-r117`) *landed* `24TRIP-P16`, a REVIEWER-lane fix whose entire body lives in
gate/justfile machinery (census in `gates/antipattern/antipattern_test.go`, tripwire selection in `justfile` +
`gates/D0`). It did **not** gate a new product unit for the builder. Its own "Builder's HOLES / hand-backs"
section says as much: *"None new — no builder pass since r116."*

I confirmed the frontier is builder-empty:

- **OPEN frontier rows are all REVIEWER/OPERATOR lane, gate-first:** `24GROUND-P4`, `24GROUND-P9`,
  `24REC-P18`, `24REC-P19` each carry `**OPEN** — REVIEWER lane (gate first)`. `24GROUND-Q1` is **RESOLVED**
  (operator (b)-redirect: veto goes meaning-aware, lexical-granularity axis retired). `24GROUND-P10` is
  **SUPERSEDED** by that redirect (its `gates/grounding-support-per-clause/` gate is now a dead-end axis).
- **The only builder-surfaced item — the `24SWEEP` creation-half seam** (REPORT post-r115, `f45b4469`) — is
  **reviewer-coupled and ungated.** No `gates/*creation*` / creation-half gate directory exists
  (`ls gates/*creation* → no matches`); r115/r116/r117 all recorded that this seam is not authorable
  black-box and awaits a **reviewer gate-first** authoring. A builder must not build an ungated unit
  (PROMPT-BUILD §2), so there is nothing to build here.

Per §2: no un-built unit is gated ⇒ **stop and say so.** I did not start an ungated unit.

## 2. FOUND (hand-back, REVIEWER/OPERATOR lane — I did not touch it): D0 `G0.9` is RED at HEAD, camouflaged

While verifying r117's *"all gates green"* claim I ran the scoped `go test -tags gate ./gates/antipattern/
./gates/D0/`. `gates/antipattern` is GREEN. **`gates/D0` FAILS** on
`TestG09_CitedFindingIdsHaveLedgerRows` (the `24LEDGER-P1` finding-routing gate):

```
G0.9 FAILED: 2 finding id(s) are cited in the tree with NO row in OPEN-FINDINGS.md:
  `24GROUND-P11` cited in REVIEW-r105-gate-24GROUND-P10-per-clause.md, gates/grounding-support-per-clause/CONTRACT.md
  `24REC-P20`   cited in REVIEW-r101-accept-24REC-P19-partial-schema.md
```

### Diagnosis (precise)
Both ids are **hypothetical forward-references**, not citations of recorded findings:
- `gates/grounding-support-per-clause/CONTRACT.md:19` — *"a `24GROUND-P11` one granularity finer must be
  gated by a fresh reviewer, not this one"*; `REVIEW-r105:75` — *"disqualifies me from gating any
  `24GROUND-P11` one granularity finer"*. Used as a self-disqualification device.
- `REVIEW-r101:109` — *"disqualifies me from gating any next-state hole inside this same guard (a
  hypothetical `24REC-P20`)"*. Same device.

`G0.9`'s scanner matches the `NN<UPPER>-P<N>` id shape inside these prose hypotheticals and demands a
first-column row. Its remediation text offers only two categories — *"FILE THE ROW"* or *"fix the typo"* —
and has **no category for an id named hypothetically to explain a disqualification rule.**

### Why it stayed invisible
`G0.9` is **not in `just tripwire` and not in `just gates`** (grep of the recipes = 0). It is only exercised
by a full `./gates/D0/` run — which the tree avoids because a *different* D0 test makes git commits / mutates
the working tree (recovered `gatesD0-test-makes-commits`). So this red has ridden since REVIEW-r101
(`b2b32d8bc`-era) / REVIEW-r105 (`2b32d8bc`) — every reviewer/prover pass since ran named D0 tests
(`TestG10/11/12`) or `just tripwire`, never `TestG09`.

### Why this is a hand-back, not builder work
Every candidate fix lands on a surface the builder must not touch:
- **File the rows** → `OPEN-FINDINGS.md` is the operator's ledger (audits append; Dave sets status). Not the
  builder's, and — for `24GROUND-P11` — the axis it names is **retired**, so a row would route a finding that
  by operator decision will never be worked.
- **Rephrase the citations** → they live in `REVIEW-r101`/`REVIEW-r105` (reviewer artefacts) and
  `gates/grounding-support-per-clause/CONTRACT.md` (**a gate file — forbidden to the builder in its
  entirety**, PROMPT-BUILD §3).
- **Widen `G0.9` to exempt hypotheticals** → `gates/D0/g09_finding_routing_test.go` is gate machinery. If the
  gate is wrong (over-matching prose hypotheticals), that is the reviewer's to decide and change — I diagnose,
  I do not route around it (§3).

**Suggested resolution (reviewer/operator's call, argued not taken):** the honest fix is (a) at the
citation sites — reviewers should not write a gate-parseable finding-id for something explicitly hypothetical
(use prose like "the next-finer level" instead of a coined `24GROUND-P11`), which removes the dangling
reference at its source; and/or (b) a `G0.9` refinement that exempts an id the sentence marks "hypothetical".
`24GROUND-P11` specifically is now a **permanently** dangling ref (its axis is retired by Q1), so its citation
in the P10 contract/review is best excised, not rowed.

## HOLES

- **`./gates/D0/` mutates the working tree.** This pass, a full `./gates/D0/` run appended a line to
  `scripts/run.sh` (staged `MM`). Recovered with `git restore --staged` + `git checkout --`; tree verified
  clean. Known issue (`gatesD0-test-makes-commits`); flagged again because it is *why* `G0.9`'s red is
  camouflaged — the one gate that would catch unrouted ids is in the one package everyone avoids running whole.
- No product or gate change made this pass. Tree clean.

## Commands run
- `go test -tags gate ./gates/antipattern/ ./gates/D0/` → antipattern GREEN, D0 **FAIL** (`TestG09`).
- `go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows ./gates/D0/ -v` → the 2 unrouted ids above.
- `ls gates/*creation*` → no matches (no creation-half gate dir).
- tree-pollution recovery on `scripts/run.sh`; `git status --short` → clean.

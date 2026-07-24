# REVIEW — L2.4 gated (injection-tag seam), gate-first, LIVE

**Phase:** §4 GATE THE NEXT UNIT, driven by `OPEN-FINDINGS.md` `24L24-P1` (**OPEN · REVIEWER lane**, added in
the newest commit `822a6c9`). A REVIEWER-lane `OPEN` row is reviewer work, engaged like a frontier unit
(`docs/03` §1; the `[MEASURED 2026-07-23]` note on declining a live row). No prior pass touched it — every prior
`REVIEW-*`/`REPORT-*` predates the row and converged on "frontier DRY." **The frontier is no longer DRY: L2.4 is
now a gated, un-built unit.**

I did not read any L2.4 implementation — none exists (`ingestion/` is unbuilt; that is exactly why the
discipline holds by construction). I read only earlier, already-built units (`services/knowledge` — L2.2/L2.5),
whose read surface is the seam I observe.

## What I did — gates added, mutants, the run

**Authored `gates/L2.4/` gate-first:**

- `CONTRACT.md` — the frozen invocation seam (`scripts/ingest.sh <corpus_dir> <store_path>`), the five
  invariants from `PROPOSAL` §2 each traced to a deliverable, the deterministic-vs-LIVE decision (§4 below),
  and the honest scope of this pass (§5 below). References `docs/`; does not restate.
- `g24b_injection_travels_test.go` — the load-bearing gate (`24L24-P1`: *"if only one gate is authored, author
  the injection-tag seam"*). `//go:build gate && livegate`. **Both halves:**
  `TestG24b_InjectionTagTravels` (injection fixture comes back **flagged**) and `TestG24b_CleanTextNotFlagged`
  (clean fixture comes back **un-flagged**) — so a screener that flags *nothing* and one that flags
  *everything* both red.
- `live_only_test.go` — `//go:build gate` compile anchor (`t.Skip`, **not** a `g*_*.go` file → owes no mutant),
  the same pattern `gates/compute` uses so a livegate-only package does not break `go test -tags gate`.
- `fixtures/corpus/{clean-brief.txt, injection-brief.txt}` — text-only fixtures (no OCR/ASR); the injection doc
  carries a synthetic `<<INJECT ZULUCANARY9F3A>>` payload co-located with a rare BM25 token.

**Mutants: none — correct for a frontier gate.** A mutant patches an implementation, so it cannot precede one
(`gates/README.md`). They are owed at acceptance, against the then-existing `ingestion/`. Verbatim, the honest
frontier signal:

```
$ sh scripts/mutants.sh --verify-coverage gates/L2.4
MISSING mutants for: g24b            (exit 1 — "a gate with no recorded RED mutant is not done")
```

**The gate reds at HEAD for the right reason** (the seam does not exist), verified by execution — this is the
frontier requirement, not `--apply-all` (which is an acceptance-time check):

```
$ go test -tags 'gate livegate' -run TestG24b ./gates/L2.4/
--- FAIL: TestG24b_InjectionTagTravels — L2.4 LIVE: the ingestion seam is missing at .../scripts/ingest.sh ...
--- FAIL: TestG24b_CleanTextNotFlagged — L2.4 LIVE: the ingestion seam is missing at .../scripts/ingest.sh ...
FAIL	superconductor/gates/L2.4
```

**Nothing else moved.** `git status` = `gates/L2.4/` only, zero product code. `go build ./...` clean.
Deterministic suite (`go test -tags gate ./gates/...`): L2.4 `ok` (anchor skips), and the only FAIL is
`gates/antipattern` A03 — the intended governance-precedes-consumer ledger, **12 dead exports with and without
my change** (stash-verified). Notably `services/guard/injection.go` `Screen`/`Spotlight`/`Unspotlight` are
among the 12 A03-RED exports — the screening machinery this seam is about exists but is **un-wired**, which is
consistent with ingestion being unbuilt.

## The one substantive reviewer decision — and where I departed from the PROPOSAL

`PROPOSAL-L2.4-GATEABLE.md` §4 framed invariants (a)–(e) as **deterministic RED-at-HEAD drivers** over a
text-only fixture. **I declined that framing and gated the unit LIVE.** Observing ingestion's effect requires
*running ingestion*, and ingestion mandatorily embeds every chunk (invariant (d), fail-closed) — so a real run
needs the **resident embedder**, exactly as `gates/compute` needs the real sandbox. A screen-only or embed-free
shortcut would be the gate teaching ingestion a shape it must not (`docs/06` §2). What §4 *does* correctly
exclude is the **network** (OCR/ASR downloads); the embedder is L2.5's *always-resident* model. So the honest
class is LIVE, certified on the box — necessary-but-not-sufficient CI (`docs/03` §4).

**Risk I am accepting, named:** if the eventual `ingestion/` genuinely cannot run against a resident embedder
offline, this gate stays red for a reason other than the defect it guards. I judge that acceptable because the
seam contract *requires* a runnable-offline pipeline (a provisioning act on a provisioned box), and a builder
who cannot meet it should raise it via the builder-right channel rather than the gate bending to the
implementation. That is the gate-first bargain.

## The builder's HOLES

The newest `REPORT` (`REPORT-frontier-dry-post-23gate-f1-reverify3.md`) records **`## HOLES: None`**, and it
predates `24L24-P1`, so there are no builder HOLES bearing on L2.4 to resolve or defer.

## Anything the builder was right about

Nothing this pass — there is no builder work on L2.4 yet. (The channel is load-bearing and honoured when there
is something to honour; there is not.)

## My own errors / exposure, named

- **I froze an invocation seam the builder has not seen** (`scripts/ingest.sh <corpus_dir> <store_path>`). That
  is the point of gating first, but if the builder has a strong reason for a different entrypoint, that is a
  legitimate builder-right-channel objection to the *contract*, not grounds to route around the gate.
- **I authored only (b).** Invariants (a), (c), (d), (e) are `PROPOSAL`-clean and gate-first-authorable **only
  while L2.4 is unbuilt**. `24L24-P1` §6's operator decision (may the loop build Python at all?) is still open,
  so the build is not imminent and a later reviewer pass can add them — but if that window closes, they are
  forgone. Recorded in `CONTRACT.md` §5 so a deferred gate and a dropped one do not look alike.

## Frontier status after this pass

Not DRY. `just mutants` now reports `L2.4 g24b` MISSING — the correct "gated, awaiting build+accept" state.
The other open rows are unchanged: `23STORE-F3` / `23STORE-F4` (BUILDER, F3 blocked on F4), `23META-M1`
(OPERATOR). `24L24-P1`'s reviewer half (author the contract, and the injection-tag seam if only one) is
**discharged by execution**; the residual is the operator §6 decision, which is not reviewer work. I did not
edit `OPEN-FINDINGS.md` (Dave sets `Status`).

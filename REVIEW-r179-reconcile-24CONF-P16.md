# REVIEW r179 — reconcile `24CONF-P16` (HIGH, prover pass 186, `01dae03aa`)

**Phase.** `OPEN-FINDINGS` had exactly one live `REVIEWER`-lane row and it is HIGH — the addendum's work-
selection rule (§4) makes it the thing to work, ahead of any lower-severity thread. No unit is mid-build, no
`--apply-all` is failing, no frozen gate's mutants are empty — this is neither §3 nor §4 of the reviewer
prompt in the "new unit" sense; it is the file-a-frontier-item case `OPEN-FINDINGS`'s own rules carve out
("a `REVIEWER`-lane row is reviewer work, to be picked up like any other frontier item").

## What the finding said

The non-gate builder probe `api/grounding/zz_p17_punctuation_cost_probe_test.go` (`TestP17Cost_...`) reds a
`t.Fatalf` when any span moves `REFUSED → ADMITTED` across the shipped corpus, because that would falsify the
monotonicity proof `support.go`'s condition (6) comment claims — the proof `G-FPP-c` and the refuse arms of
`G-FRC`/`G-FPS` lean on to call themselves "safe by construction" beyond their own finite, enumerated rows.
The prover measured it firing: **48 spans moved**, self-disclosed twice by the builder as "Hole 3," and this
range's own acceptance write-up (`REVIEW-r178.md`) named neither the probe, P17, nor monotonicity once.

## What I measured, first — before touching any frozen file

Re-ran the probe fresh (not taken from the prover's transcript):

```
CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus -v
```

Reproduces: 48 `NEWLY ADMITTED`. I then read every one of the 48 logged lines by hand (not sampled) and found
**all 48 are contiguous substrings of exactly one sentence** — `coolant-spec.txt` line 3, *"The primary
coolant loop operates at a nominal pressure of 47.3 bar under standard load."* — and every one of the 48
retains the token `nominal`. No other of the five shipped-corpus sentences appears anywhere in the 48.

That sentence is not a stranger to this reviewer's own recent work: it is exactly `G-FPP-c`'s former `c5`
(moved to `G-FPP-e` as `e9`, required ADMITTED) and `G-FPS-b`'s `b1T_trailing_shipped` — both re-recorded from
REFUSED to ADMITTED at change log #3/#4 of `gates/grounding-frame-punctuation` and `gates/grounding-frame-
position` respectively, `2026-09-21`, `D-13`/`D-14`, on the recorded ground that *"under standard load" is
the reference condition "nominal" already denotes, not a competing regime the corpus ever gives a different
figure for* — a ruling `gates/grounding-scope-baseline` (`SBL-1`) and `gates/grounding-scope-baseline-fronted`
(`SBLF-1`) exist specifically to make, with their own `b3`-style control mutants proving the carve-out does
NOT over-generalize to a genuinely exceptional regime.

**So the 48 are not a fresh, uncharacterized admission path.** They are the intended, already-accepted,
already-partially-mutant-certified effect of that exact re-recording, measured by a probe whose `t.Fatalf`
wording predates it and still reads as an unscoped universal ("no row that was REFUSED can become ADMITTED,
full stop"). The prover's finding is right that it FIRED and right that nobody had written down why that
firing is not itself a fresh safety hole — that gap is what this pass closes.

## What I checked before calling it bounded, not assumed

- Grepped every row of `G-FPP-c` (`c1`–`c4`, `c6`), every row of `G-FRC` (`a`–`e`), and every row of `G-FPS`
  (`a`–`e`, `r`) for the sentence or the `nominal` + trailing-`under`-clause pattern. **None contains it.**
  `G-FRC`'s own `nominal` row (`e1`) is a different sentence entirely (no trailing baseline qualifier), so it
  is untouched.
- Checked whether `G-FPS` already has *direct* mutant coverage of this exact carve-out, independent of the
  general monotonicity proof: it does — `gfps-b-delete-the-baseline-carve-out` (change log #4), added
  precisely because the re-recording left `G-FPS-b` without its own certifying mutant. That part of the
  "safe by construction" reliance was already converted to mechanical coverage before this finding was filed.
- `G-FPP-e`'s arm (which now contains `e9`) is covered by its own certifying mutant (#3,
  `gfpp-e-refuse-every-comma-less-prepositional-opening`), re-run in full after the c5→e9 move
  (`REVIEW-r178`'s `--apply-all` result) — so `e9`'s required-ADMITTED value is not resting on the probe
  either.

## What this pass did — `gates/` only, no product code, no `REPORT-*.md`

Added, with a recorded reason in each change log (`docs/03` §4's requirement for touching a frozen artefact):

- `gates/grounding-frame-punctuation/CONTRACT.md` — §6 residual 7 (the full measurement above) + change log #4.
- `gates/grounding-frame-class/CONTRACT.md` — §6 residual 6 (checked, unaffected) + change log #4.
- `gates/grounding-frame-position/CONTRACT.md` — §6 residual 8 (checked, already the strongest case) + change
  log #5.

**No table value, no required verdict, no mutant, no arm changed anywhere.** Re-ran `sh scripts/citations.sh
--check` (violations=0, cited=356 resolving=351), `sh scripts/lineage.sh --check` (violations=0, files=375),
and `TestG09` (ok) after the edits — prose-only changes to `gates/` still must not move any of the three.

## What I did NOT do, and why — named rather than silently dropped

1. **Did not reword the probe's `t.Fatalf`/comment, `REPORT-24GROUND-P17-builder.md:133-134`, or
   `support.go:2571`'s comment.** Those are the builder's files (`REPORT-*.md` is explicitly off-limits to me;
   the probe is a labelled `BUILDER PROBE`; `support.go` is product code). The correct fix there is a
   *reword to name the exception*, not a strike — the underlying proof is still true outside the named class —
   and that is a judgment call about product-adjacent prose I should not make unilaterally in a builder file.
   This is now the actionable, scoped instruction the next builder round needs, rather than a rediscovery.
2. **Did not wire the probe into `just tripwire`** (`24CONF-P15`'s standing proposed fix, which would have
   caught this the same round it happened). Deliberately deferred: wiring in the probe's CURRENT unscoped
   assertion would make `just tripwire` permanently red over intended, already-accepted behaviour — trading
   the visibility hole for a worse one (a tripwire people learn to ignore). This should happen once the
   builder's reword lands, not before.
3. **Did not touch `docs/00`–`02`.** Not needed — no invariant changed, only a proof's stated scope was
   corrected against a probe that predates the exception.

## What the prover was right about

The measurement (48 spans, RUN not READ) is correct and reproduced exactly. The structural complaint — a
self-disclosed, self-instructing failure sitting uncorrected through this range's own acceptance round — is
also correct: `REVIEW-r178.md` should have connected the c5→e9/`b1T` re-recording to the P17 probe's
assertion and did not. That is this reviewer's own gap, named rather than argued away.

## What the prover overstated, and the correction

Calling the 48 spans evidence that `G-FPP-c`/`G-FRC`/`G-FPS`'s refuse arms are "not safe by construction after
all" reads as an unbounded, fresh hole. Measured directly: it is one bounded, named, partially-already-
certified exception, not a new failure mode, and no row of any of the three units' own tables is wrong. The
finding's severity and its "fix shape" section were otherwise accurate and are exactly what this pass acted
on.

## Disposition

Reviewer-lane portion of `24CONF-P16` is discharged. `Status` is Dave's/the audit channel's to set, not mine —
I have not edited `OPEN-FINDINGS.md`. Builder-lane work remains: reword the three cited comments to name the
exception. `24CONF-P15`'s tripwire-wiring fix remains queued behind that reword.

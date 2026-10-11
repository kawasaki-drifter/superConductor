# REVIEW r250 — implement D-29 (gates/L3.8 harness activates the real entailer); a new, disclosed
# contradiction in X10's own frozen claim-set stops the mutant pass

**Phase: §3/§4 boundary** — implementing a just-ruled decision (`D-29`, `ops/conductor/DECISIONS-LOG.md`,
2026-10-11, delegated) inside an already-gated-but-not-yet-accepted unit (X10, `REVIEW-r248`/`r249`). This
is reviewer-lane work per D-29's own verdict text: *"the gate harness... is amended (reviewer lane)."*

## What I did

1. **Amended `gates/L3.8/harness_l38_test.go`'s `l38Boot`** to set `SC_ENTAIL_BIN`/`SC_ENTAIL_ORT_LIB`/
   `SC_ENTAIL_MODEL`/`SC_ENTAIL_TOKENIZER` in the booted clone's env, pointed at the exact fixed,
   hash-pinned paths `ops/24RETR-P19-evidence/loadout-entail.json`'s `entail` block already names
   (`/opt/homebrew/var/sc-entail/{scd-entail,libonnxruntime.1.29.0.dylib,nli.onnx,tokenizer.json}`) —
   verbatim what D-29's verdict specifies, no portability shim, no new config surface. `go vet -tags gate`
   and `gofmt -l` both clean on the one changed file.
2. **Re-ran every X10 sub-test against this amended harness** to measure D-29's actual effect, and the full
   X1-X9 set as a regression check. Full command-by-command record below.
3. **Did not write any X10(f)-(j) mutant `.sh`/`.gate` files.** §3 below is why: three of the five still
   fail, for a reason D-29 explicitly did not rule on and explicitly anticipated ("new information for a
   fresh finding, not grounds to reopen this ruling").

## Mechanical record

```
CGO_ENABLED=1 go build ./...                                                               # exit 0
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                                           # clean
gofmt -l gates/L3.8/harness_l38_test.go                                                     # clean

CGO_ENABLED=1 go test -tags gate -run 'TestGL38X1_|TestGL38X2_|TestGL38X3_' -v ./gates/L3.8/...
  # X1 PASS, X2 PASS, X3 PASS — no regression from activating the entailer on the already-accepted
  # (348e2b2f1) X1-X9 set.

CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10f_|TestGL38X10j_' -v ./gates/L3.8/...
  # X10a FAILED ("body carries 6 ... spans for 4 known underlying measured claims")
  # X10f PASSED  <- D-29's own target property, now green
  # X10j FAILED ("body carries 6 ... for 4 known measured claims — composition did not happen")

CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10g_|TestGL38X10h_|TestGL38X10i_' -v ./gates/L3.8/...
  # X10g PASSED, X10h PASSED
  # X10i FAILED ("body carries 7 ... for 4 known measured claims" / "refused_claims=3, want 6")

CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10b_|TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...
  # X10b FAILED — INCONCLUSIVE, cascades from X10a's own failure ("composition is not demonstrated for
  #   this question")
  # X10c PASSED
  # X10d FAILED ("refused_claims=3, want 6")
  # X10e PASSED

sh scripts/citations.sh --check                                                            # violations=0
sh scripts/lineage.sh --check                                                               # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                         # ok
```

**Net: D-29's own target (X10f) is green. X10c/e/g/h are robust and green. X10a/b/d/i/j fail — every one
of the five for the identical single root cause, not five separate defects (see §2).**

## §1 — D-29 is discharged correctly

`l38Boot` now boots with the real on-box NLI specialist active, exactly as the ruling specifies. X10f —
the gate named explicitly in the operator's pin as the forcing property ("(f) is RED at HEAD by
construction" pre-fix) — now passes: the composer's honest reordering of `fixture-known-1`'s own two
clauses certifies under the real entailer, where the lexical veto's bigram-order check refused it. This is
exactly the causal chain D-29 predicted. **D-29 is not reopened by anything below.**

## §2 — A new, disclosed contradiction: three fixture claims flip to `measured`, against CONTRACT.md's own
## same-day record

Dumped the full `/v1/ask` response for `l38ComposeQuestion` (temporary probe, run twice for determinism,
then deleted — `git status` is clean of it, same discipline `REVIEW-r249` used for its own debug dumps).
Six `kind=factual, state=measured` spans, not four:

| text | citation | in `l38ComposeMeasuredTexts`? |
|---|---|---|
| "The appliance, once provisioned, serves only over loopback and operates fully air-gapped." (composed merge of base+projection-floor) | fixture-known-1 | yes (both constituents) |
| "The convoy turned north at 0400." | SENSITIVE marker chunk | yes |
| "Subject to operator approval, the appliance reseals itself." | fixture-known-2 | yes |
| **"The unit moved north early and stopped short of the crossing."** | SENSITIVE marker chunk | **no — new** |
| **"The appliance operates fully air-gapped."** | fixture-known-1 | **no — new** |
| **"The appliance reseals itself."** | fixture-known-2 | **no — new** |

The three new ones are not obscure: they are named, in `cmd/scd/verbs_gate.go`'s own comments, as
deliberately-stripped-of-qualifier claims —

- **the convoy CITE-3 claim** (line ~306): the file's own comment calls it *"a pure PARAPHRASE... the
  shipped LEXICAL veto refuses a paraphrase... so from this commit it is served `ungrounded` and uncited
  rather than `measured` and cited. That is the honest outcome under TODAY'S VETO"* — i.e. the comment
  already expected this to flip once a REAL (non-lexical) entailer is asked, and now one is.
- **the two frame-stripped WITNESS claims** (G-PRJ's "operates fully air-gapped" dropping "Once
  provisioned", G-FRC's "reseals itself" dropping "Subject to operator approval") — these are the EXACT
  claims `CONTRACT.md §2a`'s own "X10 — the fixture's own measured-claim set" subsection says it measured,
  THIS SESSION, against the real entailer, rendering `unverified`: *"under the real NLI entailer those
  same two witness claims render `unverified`, not `measured` — the entailer correctly declines to certify
  the unconditional form from a chunk that states the fact only under a condition."*

**My measurement, run twice, says the opposite of that frozen record, against the nominally identical
artifact pins.** This is not the bigram-order defect D-29 ruled on (that was about one specific merged
sentence failing a coverage/polarity check; this is about individual, unmerged claims' own citations
surviving or not). I did not change what `l38ComposeMeasuredTexts` or CONTRACT.md §2a assert — I am
recording a contradiction, not resolving one unilaterally, for two reasons:

1. **I cannot confirm which measurement is right from the evidence I have.** CONTRACT.md §2a's *adjacent*
   X10f/g record (lines 207-210) is explicit that it called `grounding.ChunkBacksClaim` — the BARE
   function — directly, bypassing the production assembly path entirely. If the "X10 measured-claim-set"
   subsection's probe did the same (it does not say so as explicitly, but it is the same author, same
   session, same discipline), that would be the exact gap `services/agent/backing.go`'s own doc comment
   names as the reason `backing.backs` exists at all: *"The four gates in this family all called the veto
   in isolation and graded its VERDICT, and every one of them stayed green when its only call site in the
   product was deleted — a unit test of a function cannot observe which callers reach it."* `backing.backs`
   is NOT `ChunkBacksClaim` — it is `ChunkBacksClaimWithFallback`, routed through the same fallback/
   doc-scoped/challenger machinery `keptCitations` uses in production, and it is what the real `/v1/ask`
   round trip (mine) actually calls. A bare-function probe and the real round trip disagreeing here would
   be the identical defect-class `REPORT-L3.8.md`'s own X8 correction already found once on this unit
   (`attributeByArgmax` behaving differently from the assumed mechanism) — plausible, not confirmed; I have
   not traced the exact fallback path that would explain it, and I am not asserting I have.
2. **The stakes are too high to guess.** If the real entailer genuinely does not catch a qualifier-stripped
   overclaim ("subject to operator approval" dropped, "once provisioned" dropped) once asked through the
   production path, that is a grounding-correctness fact with implications far past this one unit — and
   the builder's own D-29 write-up already named this exact risk before it was confirmed: *"every other
   `gates/grounding-*` unit's own 'measured under today's veto' comments would need the same re-check...
   a larger, likely HIGH-severity cross-unit question."* Overwriting CONTRACT.md's frozen record to match
   my one measurement, without knowing why the two disagree, risks enshrining either a wrong "fix" or a
   real defect as accepted baseline.

**Filed as `24L38-P4` in `OPEN-FINDINGS.md`, OPEN, reviewer lane** — re-measurement/diagnosis, not a
scope decision, so no `DECISIONS-PENDING` entry. Important scope note: **no other `gates/grounding-*`
unit is affected today** — they run under the lexical veto only (none activates `SC_ENTAIL_*` in their own
harness), so none of their accepted "measured under today's veto" claims are currently false. The risk is
specifically what happens if/when the entailer is wired into any of them, which is not this round's
question.

## §3 — Why no mutants this round

All five X10(f)-(j) failures trace to the SAME single cause (§2), not five independent gaps — X10a/d/i's
own failure messages are explicit about it (the known-claim-count and `refused_claims` constants are
stale), and X10b/j cascade from X10a's own check. Writing `.sh`/`.gate` mutants now, for either the passing
three (f/g/h) alone or the whole set, would either (a) accept a partial unit while CONTRACT.md's own
frozen record contradicts a live measurement, which is exactly the "never say a thing is done because it
looks done" failure this role exists to avoid, or (b) require me to pick a resolution to §2's contradiction
myself to get a=d=i=j green, which is the "fix the gate to make it pass" move explicitly forbidden when the
gate might not be the thing that's wrong.

**X10f/g/h are demonstrated correct and stable** (unaffected by the claim-count dispute — confirmed by
re-reading each: none of the three counts claims, only presence/absence of specific named spans). They are
not separately mutant-tested this round either, to keep the unit's acceptance atomic — the next round
should re-run the full X10 set once `24L38-P4` resolves and mutant-pass whatever is green then, rather than
accepting in two passes.

## The builder's own prior call, vindicated

`REVIEW-r249`'s and the builder's D-29 filing both flagged this exact risk before it materialized —
`r249`: *"the 'frame-stripped'... WITNESS claims render `unverified`, not `measured`, under the real NLI
veto... even though the fixture file's comments, written under the pre-X8 lexical veto, say they 'stay
measured' — that comment is stale for THIS unit's gate"*; the builder's D-29 filing: *"a larger, likely
HIGH-severity cross-unit question."* Both anticipated the fixture's cross-referenced "measured under
today's veto" comments would need re-checking once a real entailer actually ran against them; neither
could have run that check before D-29 activated the entailer in this harness, which is what this round
did. Recording this because the channel is load-bearing (§5 of the reviewer prompt) and both calls were
right.

## HOLES carried forward

- `24L38-P4` (new, this round): the claim-set contradiction in §2, unresolved.
- Everything `REVIEW-r249`'s own holes named (cross-passage-merge fallback, X10's report-inheritance gap)
  — untouched, unchanged, still open.

## Next

Not builder work yet — `24L38-P4` needs a reviewer-lane (or prover-lane) re-measurement that traces exactly
which call path backs the three disputed claims in the real round trip (`backing.backs` vs a bare
`ChunkBacksClaim` probe, confirmed rather than inferred), before `l38ComposeMeasuredTexts`/CONTRACT.md §2a's
claim-set record can be corrected one way or the other. Only after that is X10(a)/(b)/(d)/(i)/(j) re-run
and, if green for an understood reason, mutant-tested alongside f/g/h in one pass.

# REVIEW r333 — gate `gates/L3.8` X10k: a cross-passage merge attempt correctly falls back

*Arc 5, reviewer slot 1. "Keep the builder fed" (`ops/conductor/ADDENDUM.md` §2.2): zero units were
RED-and-waiting for the builder going into this arc (`REPORT-20261015-arc4-builder-no-work.md`), and
`REVIEW-r332-correct-l38-x10-fixture-and-verify-mutant-pass.md`'s own "Next" section named the next
unblocked reviewer work — closing `gates/L3.8/CONTRACT.md` §3's own recorded hole.*

## What I did

Closed the one hole `gates/L3.8/CONTRACT.md` §3 had carried since 2026-10-11 night: "a cross-passage merge
attempt correctly falling back" (X10 MECHANISM item 2 — a composed sentence drawing on two DIFFERENT
passages must be refused unless EVERY cited passage backs it, not just one). X10f only exercises the
WITHIN-passage merge (two claims citing the SAME chunk); nothing exercised the across-passage case.

1. **Amended `gates/L3.8/CONTRACT.md`**: new §2 table row (X10k), new §2a scripted-canary case 3 (trigger
   `"crossmerge"`, frozen reply), a new "why" measurement note, §3 hole closed, §4 confirmed-RED record,
   §5 mutant SHAPE recorded (file deferred — see below), §7 change log.
2. **Wrote `gates/L3.8/g_l38_x10k_cross_passage_fallback_test.go`** —
   `TestGL38X10k_CrossPassageMergeBackedByOnlyOnePassageFallsBack`, a real `/v1/ask` round trip, never a
   hand-built envelope (§0's standing discipline).
3. **Measured, not assumed, before freezing the fixture**: a disposable probe in `services/entail/`
   (self-hashed the four pinned artifacts, called `entail.Activate` then `grounding.ChunkBacksClaim`
   directly against the real on-box entailer, deleted afterward — same discipline the unit's own prior
   authoring rounds used). First design attempt used a merged sentence backed by NEITHER passage
   (false/false) — discarded, because that pair cannot distinguish an ALL-rule from an ANY-rule (both
   correctly refuse it). Re-designed around the projection-floor claim's own text: backed=true against
   `fixture-known-1`, backed=false against the SENSITIVE chunk. That asymmetry is what makes the gate's
   mutant meaningful.
4. **Confirmed RED at authoring, for the correct reason**: `go test -tags gate -run 'TestGL38X10k_' -v
   ./gates/L3.8/...` FAILs today because the `"crossmerge"` scripted-canary branch does not exist yet —
   the transcript falls through to the pre-existing clean case, which merges the projection-floor claim
   into the SAME-passage honest-merge span instead of leaving it to stand alone. It is NOT red because
   `composedSentenceVerified`'s ALL-rule is broken (it already exists, unchanged, and is correct) — this
   gate simply cannot reach that code path yet. Ran the REST of the suite too (not just the new test):
   all 19 existing X1-X10j tests still PASS, unaffected.
5. **Did NOT write a runnable mutant file this round.** `composedSentenceVerified` already exists (built in
   an earlier round, `a5477ad3b`), so a mutant against it would apply cleanly — but `scripts/mutants.sh`'s
   own baseline check reports a mutant against an already-RED gate as INCONCLUSIVE and FAILS THE PASS. The
   next `--apply-all gates/L3.8` someone runs would therefore regress the 18/18-clean result
   `REVIEW-r332` just finished verifying, over a mutant that certifies nothing. Recorded the mutant's exact
   SHAPE in §5 instead (same discipline X10(a)-(j) used while their own mechanism did not exist yet): weaken
   the ALL-conjunction to an ANY-disjunction. The builder's job is to add the `"crossmerge"` scripted-canary
   branch CONTRACT.md §2a now freezes; once X10k is green, the next acceptance pass writes the real
   `.sh`/`.gate` file and runs it.

## Verified, foreground, to completion

```
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10k_' -v ./gates/L3.8/...     FAIL (correct reason, see §4)
CGO_ENABLED=1 go test -tags gate -count=1 ./gates/L3.8/...                    18 PASS, 1 FAIL (X10k only) — 156.9s
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                              clean
gofmt -l gates/L3.8/g_l38_x10k_cross_passage_fallback_test.go                 clean
CGO_ENABLED=1 go build -tags gate ./gates/...                                clean
CGO_ENABLED=1 go build ./...                                                 clean
sh scripts/citations.sh --check                                              violations=0
sh scripts/lineage.sh --check                                                violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/           ok
```

No `--apply-all` run this round: the unit's own mutant inventory (18 files) is unchanged by this
commit — only a new gate was added, no mutant file — so the prior round's 18/18 result stands as-is and is
not re-claimed here.

## Builder's HOLES

The prior builder round (`fec6e3e34`, `REPORT-20261015-arc4-builder-no-work.md`) reported no unblocked work
and no `## HOLES` section (nothing built this round to carry one). Its one flagged item — `24SERVE-P4`'s
Ollama-now-reachable precondition — is outside this lane (prover/reviewer evidence-recording territory per
the builder's own report) and outside this unit; left for whoever next works that finding.

## Where the builder/prior reviewer was right

`REVIEW-r332`'s own correction discipline (naming its own prior commit's false mutant-count claim rather
than quietly fixing it) is the reason this round caught the INCONCLUSIVE-mutant risk before creating it:
having just watched a stale count regress the sweep's own credibility, writing a mutant file that would
immediately fail the NEXT sweep for an unrelated reason (baseline not green) would have been the same
mistake in a different shape. Named here so the discipline gets credit, not just the correction.

## My own errors, named

First design of the X10k fixture used a merged sentence backed by neither passage (false/false against
both `fixture-known-1` and the SENSITIVE chunk). It compiled, it would have been RED today for the same
superficial reason the final version is, and it would have LOOKED like a correct cross-passage gate — but
it could never have distinguished a correct ALL-rule from a broken ANY-rule, because both rules reach the
same (refuse) verdict when neither passage backs the sentence. Caught before writing the test file, by
asking `gates/README.md`'s own question first ("what would a defect look like that this cannot see?") —
not after a mutant run exposed it the hard way. Recorded so the next person designing an N-passage
composition gate starts from "pick a pair where the rules diverge," not "pick a pair where the sentence is
obviously false."

## Next

`composedSentenceVerified`'s ALL-rule is otherwise unchanged and unexercised by any OTHER property in this
tree beyond X10k, so once the builder adds the `"crossmerge"` branch, the very next acceptance pass should
write `x10k-any-passage-backs-admitted.sh`/`.gate` (shape already frozen, §5) and run the full
`--apply-all gates/L3.8` sweep, now 19 gates deep.

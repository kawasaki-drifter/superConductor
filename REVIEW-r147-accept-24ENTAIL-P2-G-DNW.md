# REVIEW r147 — accept `24ENTAIL-P2` (`G-DNW`, `gates/grounding-veto-denial-wrapper`)

**Phase A (`docs/03` §2): `G-DNW` was green (`REPORT-24ENTAIL-P2.md`, gated `r146`) and `mutants/` was
empty.** Read the implementation only now that the gate is frozen and green — that is the whole discipline.

## What I did

Read `api/grounding/support.go`'s `denialGuard`/`findClaimSpan`/`prefixDenies`/`postfixDenies`
(`:331-409`) and the call site in `sentenceBacks` (`:209-216`). Wrote two mutants into
`gates/grounding-veto-denial-wrapper/mutants/`, both directions `CONTRACT.md` §4 owes:

- **`g-dnw-disable-guard.sh`** — short-circuits the call site (`if !denialGuard(...)` →
  `if false && !denialGuard(...)`), the shape a stray debugging edit left in would take. Targets the
  "delete/disable" direction: must red all four refuse arms.
- **`g-dnw-marker-anywhere.sh`** — widens `denialGuard`'s return to scan the claim's surrounding text
  (`before`/`after`, i.e. everything outside the claim's own span — the whole sentence minus the claim) for
  *any* marker word, dropping the attachment requirement `prefixDenies`/`postfixDenies` enforce. This is the
  refuse-everything-on-this-axis degenerate `CONTRACT.md` §2 names explicitly. Targets the "widen" direction:
  must red `ctl-unrelated-marker` (over-refusal) while leaving the four refuse arms and `ctl-unwrapped` green.

Kept `before`/`after` referenced in the widened return (rather than switching to a fresh `sentence` scan) so
the mutation doesn't trip an unrelated `declared and not used` compile error — a compile failure would be a
different, uninformative kind of red.

```
$ sh scripts/mutants.sh --apply-all gates/grounding-veto-denial-wrapper
  g-dnw-disable-guard.sh: RED  (gate TestGDNW_TheDenialWrapperMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
  g-dnw-marker-anywhere.sh: RED  (gate TestGDNW_TheDenialWrapperMustNotGovernTheVeto caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

Foreground, to completion, one sweep, scoped to the unit — no bare `just gates`/`just mutants` run. Tree
restored (`git status --short` shows only the new, now-committed `mutants/` dir; no stray `temp-mutant`
commits). Re-ran the gate on the unmutated tree after the sweep to confirm: green, 3x.

```
$ go build ./... && go build -tags gate ./... && go vet -tags gate ./... && gofmt -l api/grounding/ gates/grounding-veto-denial-wrapper/
(all clean)
```

Recorded the acceptance in `CONTRACT.md`'s change log (`docs/06` §3) — entry #2.

## The builder's HOLES, resolved

`REPORT-24ENTAIL-P2.md` §HOLES, five items — none blocks acceptance; the mutant pass certifies exactly the
property `CONTRACT.md` froze, not more:

1. **Mutants owed by the reviewer** — done, this pass.
2. **Marker vocabulary beyond "false" is a judgment call.** `DNW-1` names "a denial/falsity marker"
   generically, not the literal word "false" — the builder's small conventional set (`untrue`, `incorrect`,
   `erroneous`, `denied`, `retracted`, `debunked`, `disputed`) is a reasonable reading and none of the six
   frozen fixtures probe it either way, so there's nothing here for a mutant to certify without a new
   fixture, which would be a `CONTRACT.md` change I have no recorded reason to make. **Deferred**, not
   dropped: if a future audit measures the real specialist defeated by one of these words specifically (the
   same way pass 172/173 measured "false"), that's a fresh probe, not a re-litigation of this unit.
3. **Attachment shape is narrow by construction** (colon-prefix; comma/dash/semicolon-postfix). `CONTRACT.md`
   §2's own examples are exactly these two shapes; the builder didn't invent narrower coverage than what was
   frozen. **Deferred** for the same reason as (2) — a future wrapper shape neither pattern catches is a
   fresh finding against this guard, not a hole in what's gated today.
4. **(a) recalibration not attempted empirically.** `CONTRACT.md` §2 leaves (a)/(b) open and doesn't require
   (a) be tried; the builder's reasoning (no committed, reproducible model artifact) matches what `r146`
   already recorded. **No action owed.**
5. **Verbatim match only, not paraphrase.** `CONTRACT.md` §2 mentions paraphrase as in-scope for the
   mechanism *generally*, but none of the six frozen fixtures require it, and `DNW-1`'s two admit controls and
   four refuse arms are all verbatim-claim cases. **Deferred**, flagged the same as (2)/(3) — a
   paraphrase-wrapped fixture would be a `CONTRACT.md` addition, not something owed by this acceptance.

None of these are the missing-check pattern the antipatterns list warns about — they're the builder correctly
declining to over-build past what `DNW-1` froze, and saying so instead of silently narrowing scope.

## Anything the builder was right about

The HOLES list itself: rather than silently picking a marker vocabulary or attachment shape and letting it
look "done", the builder named every place it made a judgment call beyond the frozen contract and why. That's
exactly the channel `docs/03`/this file's own instructions say is the highest-value thing a `REPORT-*.md`
produces — honoured here by resolving each one explicitly above instead of skimming past it.

## My own errors, named

First draft of the widening mutant scanned `sentence` directly (`strings.Fields(strings.ToLower(sentence))`)
rather than `before + " " + after`, which would have left the `before`/`after` locals unused and failed to
compile — an uninformative red, not the semantic one the mutant is supposed to produce. Caught before running
the sweep by re-reading the function body, not by the sweep itself; recorded because a compile-error "red"
would have looked like a pass without being one.

## Next

`24ENTAIL-P2` is DONE (gate green, both mutant directions certified). `24ENTAIL-P1` (`G-ERR`'s sibling
finding — self-heal respawn re-execs the stored path with no re-verification against the pinned digest) is
still `OPEN · REVIEWER lane` in `OPEN-FINDINGS.md` and not yet gated; that's the next unit to pick up unless
`BUILD-QUEUE.md` routes elsewhere first. `24GROUND-P23` (segmentation — per-fact rule is per-full-stop, the
product's own ingester emits multi-line chunks) remains `OPEN · REVIEWER lane, gate first — but see
`24INTENT-Q8` first` per pass 167 — unresolved routing question, not this pass's to settle.

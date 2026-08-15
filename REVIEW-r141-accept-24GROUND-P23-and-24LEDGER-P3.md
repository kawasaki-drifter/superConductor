# REVIEW r141 — accept `gates/grounding-segmentation` (G-SEG, `24GROUND-P23`) and `G-CIT-j` (`24LEDGER-P3`); repair a stale baseline red found along the way

## Phase

Both units the builder handed back in `REPORT-24GROUND-P23-builder.md` and `REPORT-24LEDGER-P3-builder.md`
report every gate green and no `mutants/` yet — phase A, ACCEPTANCE, for both. `gates/grounding-segmentation`
had no `mutants/` contents at all; `gates/citation-routing`'s `G-CIT-j` (added at acceptance in `r140`, per
that review's own backfill) was green with its mutant pass still owed. Read the implementation only now that
both gates are frozen and green (`docs/03` §3) — `api/grounding/support.go`'s `factBacksClaim` /
`splitLines` / `startsNewFact` / `endsMidValue` / `stripListMarker`, and `scripts/citations.sh`'s
`parseLedgerFile` / the two-call `BEGIN` block.

## Part 1 — `gates/grounding-segmentation` (`G-SEG`, `24GROUND-P23`): ACCEPTED

Five mutants against `api/grounding/support.go`, each a hypothesis from `CONTRACT.md` §5, **measured, not
assumed** (§5's own standing instruction — four of six predictions in the sibling `24GROUND-P21` unit were
wrong when actually run):

| mutant | CONTRACT §5 item | predicted | measured |
|---|---|---|---|
| `gseg-1-shipped-defect-reproduced` | 1 — the shipped defect, reproduced | `-a`/`-c` RED, rest green | **matched exactly** |
| `gseg-2-naive-split-on-every-newline` | 2 — split on every `\n` | `-a`/`-e` green, `-d` RED, `-c` "possibly RED" | `-a`/`-e`/`-c` all green, `-d` RED — **`-c`'s hedge was hedged as "possibly RED" and measured green**; recorded as the correction, not silently |
| `gseg-3-frame-not-rederived-per-line` | 3 — frame conditions (4)-(6) not re-derived per line | `-a` green, `-c` RED | **matched exactly** |
| `gseg-4-keyed-to-the-bullet-marker` | 4 — keyed to literal `"- "` | bulleted subtests green, plain subtests RED, on both `-a` and `-c` | **matched exactly**, confirmed at subtest granularity |
| `gseg-5-punctuated-control-regresses` | 5 — `splitSentences` rewrite drops the builder reset as a side effect | `-e` RED, rest unaffected | **matched exactly** |

CONTRACT §5 item 6 (the census arms) is not a mutant — `apply_one` refuses mutating the unit under
certification (rc 3, `REVIEW-r132`); `-f` is certified by every other mutant's own run, as designed.

`gseg-3` required inventing a mechanism the shipped fix does not contain (frame conditions (4)-(6) reading a
third `frameSentence` parameter instead of the split `chunkFact`) — CONTRACT §5 item 3 names the defect shape
but not an implementation, and `sentenceBacksClaim`'s frame conditions and content conditions share one
`chunkText` parameter in the real code, so isolating "content is per-line, frame is pooled" as a real,
compiling mutant needed a three-call-site signature split (the function signature, the one call site, and
the three frame-condition reads). Hand-verified against a scratch copy before committing to the `.sh` (the
diff is exactly five lines, all named), then re-verified through the recorded mutant script itself.

```
$ sh scripts/mutants.sh --apply-all gates/grounding-segmentation
  gseg-1-shipped-defect-reproduced.sh: RED  (gate TestGSEGa_CrossLineRecombinationIsRefused|TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother caught it, -tags 'gate'; GREEN before the mutation)
  gseg-2-naive-split-on-every-newline.sh: RED  (gate TestGSEGd_TheWrapFloorASoftWrappedSentenceIsStillOneFact caught it, -tags 'gate'; GREEN before the mutation)
  gseg-3-frame-not-rederived-per-line.sh: RED  (gate TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother caught it, -tags 'gate'; GREEN before the mutation)
  gseg-4-keyed-to-the-bullet-marker.sh: RED  (gate TestGSEGa_CrossLineRecombinationIsRefused|TestGSEGc_TheConverseAHedgeOnOneLineDoesNotRefuseAFlatClaimOnAnother caught it, -tags 'gate'; GREEN before the mutation)
  gseg-5-punctuated-control-regresses.sh: RED  (gate TestGSEGe_ThePunctuatedControlAlreadyRefusesTheRecombination caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

`go build -tags gate ./...` and `gofmt -l api/grounding/support.go
gates/grounding-segmentation/g_seg_a_fact_boundary_is_not_only_a_full_stop_test.go` clean after restore;
`git diff api/grounding/support.go` empty (every mutation restored cleanly, five times).

**`gates/grounding-segmentation` is ACCEPTED.**

## Part 2 — `gates/citation-routing` `G-CIT-j` (`24LEDGER-P3`): ACCEPTED, and a stale baseline red found and repaired along the way

One mutant, the shipped defect reproduced: `scripts/citations.sh` reverted to a single hard-coded
`OPEN-FINDINGS.md` and the archive left unexcluded from the citation scan — the three anchors (the `find`
exclusion, the `-v ledgerarchive=` argument, and the `BEGIN` block's two-call read) patched together as one
mutation, `parseLedgerFile` left standing unused (survives so a RED attributes to the call site, not to a
missing function).

```
$ sh scripts/mutants.sh --apply-all gates/citation-routing
  [... gcit-c through gcit-i, all RED as previously certified in r134-r139 ...]
  gcit-j-1-hardcoded-single-ledger-file.sh: RED  (gate TestGCITj_TheLedgerFileSetIsClosed caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**First attempt at this sweep surfaced a real, pre-existing baseline defect, not a problem with the new
mutant.** `gcit-h-the-tripwire-swallows-the-census-exit` (an *already-accepted* mutant from a prior round,
untouched by anything in this pass) came back **VACUOUS** — `TestGCITh_TheTripwireVerdictDependsOnTheCensus`
stayed green under a mutation that removes the tripwire's `exit 1` after an aborted census. Traced it by hand
(`SC_CITATIONS_ROOT` against a constructed fixture, `just tripwire` run directly): `just tripwire` *did* exit
non-zero and *did* mention "citations" — but for the WRONG reason. `gates/D0`'s `G0.9`
(`TestG09_CitedFindingIdsHaveLedgerRows`) was independently RED at clean HEAD, because **my own predecessor's
`REVIEW-r140-gate-24LEDGER-P3-and-24GROUND-P23-segmentation.md:22` quotes the literal id-shaped token for
`gates/citation-routing`'s own synthetic fixture id** — spelled `ghostID(60)` in the gate's own source — in
prose, which is id-shaped and has no ledger row. The builder had already hit and worked around this exact
trap in its own `REPORT`/`TODO` files (commit `56926cabe`, reworded to describe the id without typing it),
and flagged in its `## HOLES` that the `REVIEW-*.md` half was "not mine to edit" — correctly: it is
reviewer-owned. It sat unfixed because nobody had re-run `TestG09` against my own file since I wrote it.

**This is exactly the `mutants.sh` baseline trap, in the wild, not in its own test suite`: an already-RED
observation makes every subsequent RED look like evidence when it is coincidence.** `TestGCITh`'s assertions
(exit non-zero, mentions "citations", does not print "deterministic subset GREEN") were ALL satisfied by the
unrelated `G0.9` failure regardless of whether the swallowed-`exit 1` mutation was present — the gate could
not currently tell the two apart. Fixed by rewording `REVIEW-r140`'s own line 22 the same way the builder
reworded its files — the `UNROUTED` marker plus the literal fixture id → `UNROUTED` at both sites of the
fixture's own synthetic ghost id, `ghostID(60)` — which is reviewer-owned, so mine to fix directly, not to
gate. Re-verified:

```
$ go test -tags gate -run TestG09_CitedFindingIdsHaveLedgerRows -v ./gates/D0/...
--- PASS: TestG09_CitedFindingIdsHaveLedgerRows

$ sh scripts/citations.sh --check
CENSUS: cited=280 resolving=275 declared=0 violations=0

$ just tripwire
TRIPWIRE: deterministic subset GREEN — every line above printed its own OBSERVED count.
```

Then re-ran the full unit sweep from a genuinely clean baseline — all twelve mutants (`gcit-c` through
`gcit-j`) RED, none vacuous, none inconclusive. **`G-CIT-j` and `gates/citation-routing` as a whole are
ACCEPTED**, with the pre-existing `gcit-h-the-tripwire-swallows-the-census-exit` certification now resting on
a real baseline for the first time since `24LEDGER-P3` landed.

`go build -tags gate ./...`, `sh -n scripts/citations.sh`, `git diff scripts/citations.sh justfile` empty
after restore — clean.

## The builder's HOLES, resolved or deferred

From `REPORT-24GROUND-P23-builder.md`:
- **Zero-newline safety argument, not independently re-verified** — accepted as-is. The regression sweep the
  builder ran (15 gate packages + 4 non-gate suites, all green) plus this round's five mutants, none of which
  touch the zero-newline path, is sufficient corroboration; re-instrumenting prover pass 167's own count is
  not this round's job and nothing here casts doubt on it.
- **`endsMidValue` is a heuristic and is the fix's own ceiling** — no arm exercises it directly (correctly:
  CONTRACT §2 does not ask for it) and no mutant here targets it either, for the same reason. Left as a named
  ceiling, not a hole in this acceptance.
- **Numbered-list markers, markdown tables** — out of scope by CONTRACT §2, explicitly. No action.

From `REPORT-24LEDGER-P3-builder.md`:
- **`G0.9` still FAILs at HEAD, cited as "not mine to edit either side of"** — **discharged this round**, see
  Part 2. The builder's diagnosis (a reviewer-owned citation, not a regression from its own change) was
  exactly right; it stopped at the boundary it correctly identified rather than routing around it by rewording
  a file it doesn't own.

## What the builder was right about, again

Both builders independently hit the same trap — a literal, id-shaped token in their own prose tripping
`G0.9` — and both diagnosed it correctly rather than either ignoring it or overstepping into a file they
don't own. `REPORT-24LEDGER-P3-builder.md`'s HOLE said, in effect, "this is real, it's yours, I'm naming it
and stopping" — which is exactly what let this round find and fix it instead of it sitting one more round as
an unexplained tripwire red. That is the HOLES channel doing its job.

## My own errors, named

The stale citation of the fixture's own synthetic ghost id in `REVIEW-r140` was **mine** (or my predecessor's,
same seat) — written without checking whether the token I was quoting to describe the defect would itself trip the same detector
the row was about. Cost: one full mutant-sweep round where `gcit-h`'s certification rested on a coincidence
instead of on the property, undetected until this pass happened to re-run `TestGCITh` and I traced why a
mutation didn't move it. The general lesson, not new but worth restating: quoting an id-shaped token in
reviewer prose to *describe* a finding is itself a citation as far as the census is concerned, and needs the
same care the builder already learned to take in its own files.

## Mutant counts

`gates/grounding-segmentation/mutants/`: 5 (new, this round). `gates/citation-routing/mutants/`: 12 total (11
carried from `r134`-`r139`, 1 new — `gcit-j-1-hardcoded-single-ledger-file`, this round).

## Next

Both units are DONE. `24GROUND-P24` (the U+2019 apostrophe gap) stays unrouted per `24INTENT-Q8`'s ruling,
unchanged by this round (`REVIEW-r140` already recorded that). Gating the next queued unit is deferred to a
separate round — this one is acceptance-only, and CONTRACT-authoring a fresh unit gate-first deserves its own
undivided pass rather than being appended here.

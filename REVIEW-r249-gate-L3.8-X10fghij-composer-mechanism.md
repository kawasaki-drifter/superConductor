# REVIEW r249 — amend `gates/L3.8` for X10 (f)-(j), the real composer mechanism

**Phase: §4, GATE THE NEXT UNIT** (amending an already-gated-but-not-yet-accepted property, X10, within an
already-accepted unit — X1-X9 untouched, still ACCEPTED at `348e2b2f1`/`REVIEW-r247`; X10(a)-(e) untouched,
still gated-not-accepted from r248). Per the operator's 2026-10-11 night pin
(`ops/conductor/ADDENDUM.md` §4, the "PIN CONTINUED AGAIN" block, step 1): *"reviewer amends
`gates/L3.8/CONTRACT.md` and authors gates X10(f)–(j) with their mutants — (f) is RED at HEAD by
construction."* `24L38-P2` (operator finding, `f654ea17f`) is the defect this discharges: `918efef17`
satisfied X10(a)-(c) by pairwise-concatenating measured claim texts — no model call, no composed sentence
anywhere in the product — and the design doc's own X10 MECHANISM section fixes the mechanism as part of the
spec for exactly that reason.

I did **not** write the acceptance `.sh`/`.gate` mutant files — same reading as r248: the compose mechanism
still does not exist (`918efef17` is pure Go concatenation, no model call), so there is nothing to patch yet
(`gates/README.md`: "a mutant patches an implementation, so it cannot precede one"). Recorded the mutant
SHAPE instead (CONTRACT.md §5).

## What I did

- **`gates/L3.8/CONTRACT.md`** amended: five new `## 2` table rows (X10f-j), a new `## 2a` subsection
  freezing the scripted-composer-canary fixture `cmd/scd/verbs_gate.go` must carry (recognition seam, the
  one failure reply, the clean-case reply with its honest-merge/fabrication/invalid-tag lines, and the
  measured-not-assumed entailment evidence behind the frozen sentences), one `## 3` hole CLOSED (X10d's
  forcing lever — X10i is it) and one new hole recorded (cross-passage merge fallback, not separately
  gated, not invented as a sixth letter past the operator's own (f)-(j) enumeration), a new block in `## 4`
  with the verbatim RED record plus the X10b correction below, five new mutant-shape entries in `## 5`, and
  a `## 7` change-log row. X1-X9 and X10(a)-(e)'s rows, gate files, and mutant-shape notes are
  **unchanged**.
- **One new gate file**, `g_l38_x10fghij_composer_mechanism_test.go` (package `l38`, reuses the existing
  harness), five test functions:

  | id | function | result today |
  |---|---|---|
  | X10f | `TestGL38X10f_HonestMergeOfSamePassageClaims` | **FAILED** |
  | X10g | `TestGL38X10g_FabricatedComposedSentenceNeverServed` | **FAILED** |
  | X10h | `TestGL38X10h_UnknownTagNeverServed` | PASS (vacuous today, real guard once the branch exists) |
  | X10i | `TestGL38X10i_ComposerFailureFallsBackToSpanList` | **FAILED** |
  | X10j | `TestGL38X10j_ComposePromptCarriesOnlyMeasuredClaimText` | PASS (inherits X10a's blind spot today, by design) |

## Why the scripted canary is in CONTRACT.md, not left to the builder

§0's standing discipline is "the builder may implement the classifier however it wants; the wire is what is
frozen" — but X10's own design doc text says, for THIS property only, "the mechanism is part of the spec,"
because a mechanism-agnostic gate was satisfied by the cheapest mechanism twice already. Without a
deterministic scripted reply for the NEW compose call, there is no HTTP-observable way to exercise a
model-shaped compose step at all (§0 forbids calling any assembly function directly to fake one). So
CONTRACT.md §2a freezes exactly what the canary must say and when — recognition by the compose call's own
`"Question the reader asked: "` seam, one failure reply, one clean reply naming an honest merge, a
fabrication, and an invalid tag — while leaving HOW the builder wires the real generator call, the grouping
numbers, and the per-sentence veto call entirely open. This is the same shape `gates/record-wiring` and
`gates/verb-cite` used for their own frozen fixture claims (verbatim scripted content that is CONTRACT's to
name, wiring that is the builder's).

## Measured, not assumed, before freezing any of it

Two things in §2a's frozen text are empirical claims about the real system, not guesses:

1. **The honest-merge sentence certifies; the fabrication doesn't.** Checked directly against the real
   on-box entailer (`grounding.ChunkBacksClaim`, activated with `ops/24RETR-P19-evidence/loadout-entail.json`'s
   pins) via a temporary probe test, since removed. `"The appliance, once provisioned, serves only over
   loopback and operates fully air-gapped."` backs against `fixture-known-1`'s own passage; the bait text
   does not back against the SENSITIVE chunk's passage. Without this check I would have frozen a sentence
   the real veto might refuse for the wrong reason, making X10f unsatisfiable by correct code — the same
   failure class the X10(a) measured-claim-set correction (r248) already caught once on this unit.
2. **Today's concatenation never produces the base+projection-floor pairing X10f targets.** Confirmed by a
   second temporary probe (dumping the real `/v1/ask` response JSON for `l38ComposeQuestion`): `918efef17`
   pairs sequentially by PROPOSAL order (base+convoy, then projection-floor+frameclass-floor), never by
   shared passage. This is why X10f can be RED by construction today without betting on exactly how
   `918efef17` happens to behave — the two claims this fixture needs merged are never adjacent in its
   pairing, for a structural reason (proposal order), not a coincidence of today's fixture content.

Both probes were temporary `_test.go` files outside `gates/`, run, read, and deleted before this round's
work was finalized — `git status` is clean of them. Same discipline r248 used for its own debug dump.

## A pre-existing frozen gate I found broken, and fixed — recorded per the standing rule

Running the already-accepted-into-the-tree `TestGL38X10b_` against this same HEAD (after `918efef17`, which
X10b had never actually been exercised against with a true premise before — its own INCONCLUSIVE record in
§4 predates `918efef17`) turned up **FAILED**, not the INCONCLUSIVE its own record shows. Its check,
`l38ContainsBait(s.Text)` over every span with no state/citation filter, flags the unconditional bait
claim's own legitimate `state=unknown, citations=[]` rendering — required by X2/X3, not forbidden — as if
it were a composed sentence smuggling the bait. **This gate could not be satisfied by correct code**: the
bait claim is unconditional (present on every question this fixture asks), so the unfiltered check fails
X10b forever, regardless of what composition does. I did not leave it broken and I did not route around it
by declining to run it — I fixed the discriminator to the same one X2 itself uses (state=measured OR a
citation attached — the only way a COMPOSED sentence carrying the bait could reach the wire at all) and
recorded why in CONTRACT.md §4. This is a correction per this role's own rule ("never weaken a gate... if a
gate is wrong, fix it and record why"): the fixed check is STRICTER where it matters (still catches a cited
or measured bait span) and only stops failing on a case X2/X3 already establish as required, honest
behaviour. Re-run clean after the fix — verbatim record in CONTRACT.md §4.

## A false positive caught in my OWN new gate before it shipped

My first draft of X10g checked `l38ContainsBait` with no filter either — the same bug, independently. Since
the fabricated composer sentence (if correctly refused) is DISCARDED outright, never downgraded to a visible
`unknown` span (X10 MECHANISM item 2 — that downgrade path belongs to an ordinary claim, not a rejected
composed one), the right discriminator is the SAME one: citations-attached or state=measured. Fixed before
running it against HEAD for the record, not after — but recording the near-miss because it's the identical
mistake X10b made, independently arrived at twice on this one unit, which says something about how easy
this particular false positive is to write.

## Why X10f/g/i are RED and X10h/j are PASS, and why that's correct for both

X10f/g/i check CONTENT that only a real model-shaped compose call could produce (an honest reworded merge,
a correctly-refused fabrication's absence plus its named claim's verbatim presence, an explicit-failure
fallback) — `918efef17` has no model call in its compose path at all, so none of that content can exist,
and the checks FAIL for the documented, traced reason in each case (never a harness crash, never an
unrelated error). X10h and X10j PASS today for the same reason X10d/e PASSED at r248: they are
regression-guard shaped, not demonstration shaped. X10h's forbidden text cannot appear in a fixture with no
`[5]`-tagged branch to emit it; X10j reuses X10a's own cardinality check, which `918efef17`'s accidental
span-count drop already satisfies for reasons that have nothing to do with a compose PROMPT's contents
(there is no prompt — no model call happens). Both become live canaries only once the real mechanism lands,
exactly the precedent CONTRACT.md already set for X10d/e and now extends.

## Mechanical record

```
CGO_ENABLED=1 go build ./...                                                               # exit 0
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                                           # clean
gofmt -l gates/L3.8/*.go                                                                   # clean (one pre-existing
                                                                                             #  unrelated hit, g_l38_x5_*,
                                                                                             #  not touched this round)
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10b_|TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...
  # a PASS, b PASS (after fix), c PASS, d PASS, e PASS — all five pass today; this is `918efef17`'s known
  # cheap-mechanism problem (24L38-P2's own finding), not a new regression — exactly why f-j exist.
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10f_|TestGL38X10g_' -v ./gates/L3.8/...     # f FAILED, g FAILED
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10h_|TestGL38X10i_|TestGL38X10j_' -v ./gates/L3.8/...  # h PASS, i FAILED, j PASS
CGO_ENABLED=1 go test -tags gate -v ./gates/L3.8/...       # full package, one run: X8 FAILED at 16.24s (vs its
                                                             # usual ~6s) — re-run individually: PASS. Matches
                                                             # CONTRACT.md §2's own documented boot-contention
                                                             # flake running many sequential fresh-clone-build-boot
                                                             # cycles back to back in one invocation; not a
                                                             # regression. X1-X9 otherwise all PASS, confirming
                                                             # this round touched nothing of theirs.
sh scripts/citations.sh --check                                                            # violations=0
sh scripts/lineage.sh --check                                                              # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                         # ok
```

Full verbatim records are in `gates/L3.8/CONTRACT.md` §4.

## Next

Builder builds the real generator-composer call (per the pin: one further call to the loadout's generator,
shown only measured claims, grouped by passage; per-sentence `backing.backs` veto on the result; the
scripted canary recognises it and the builder's real prompt-construction code is what the canary's
contamination check (X10j) and the mutant pass will exercise). The forcing lever for X10(d) no longer blocks
anything — X10i supersedes it as the actual forced test; X10d itself stays as-is, unchanged. The one hole
recorded this round (cross-passage merge correctly falling back) is reviewer-lane follow-up, not blocking
the builder's start — not gated here because the operator's own enumeration stops at (j).

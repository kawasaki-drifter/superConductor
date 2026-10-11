# REVIEW r248 — amend `gates/L3.8` for X10 (composed prose), gate (a)-(e)

**Phase: §4, GATE THE NEXT UNIT** (a new property within an already-accepted unit, not a reopening of
one — X1-X9 are untouched, still ACCEPTED at `348e2b2f1`/`REVIEW-r247`, still frozen). Per the operator's
2026-10-11 evening pin (`ops/conductor/ADDENDUM.md` §4, step 1): *"Reviewer amends `gates/L3.8/CONTRACT.md`
for X10 ... and authors its gates ... X10 (a)-(e), including the summary-length gate that makes the
behaviour accepted at `348e2b2f1` RED."* `24L38-P1` (filed by the operator, `fc8d457d0`) is the finding
this discharges: L3.8 as accepted has the explainer's wire shape and none of its prose — `body` is the
pre-L3.8 claim list one-to-one, `summary` restates every measured claim verbatim. No X10 implementation
exists (`grep -rln "ComposeExplanation\|compose" --include=*.go services/agent cmd/scd` finds nothing
resembling a compose step), so this was gated cold, same discipline as X1-X9: never read toward what X10
should look like in code, only what `docs/design/L3.8-explainer.md`'s X10 bullet and `24L38-P1`'s own row
require on the wire.

I did **not** write the acceptance mutants (`.sh`/`.gate` files) — the addendum's phrasing ("authors its
gates and mutants") reads to me as shorthand for "the whole exam" rather than a literal instruction to
precede the implementation with mutants, which `gates/README.md` forbids outright ("a mutant patches an
implementation, so it cannot precede one") and which X1-X9's own history on this exact unit already
settled (r246 gated, r247 — after the builder built — mutated and accepted). I followed the method
prompt's phase separation over the addendum's imprecise wording and recorded the mutant SHAPE instead
(CONTRACT.md §5), the same pattern X1-X9 used at their own gate-authoring round. If this reading is wrong,
that is exactly the kind of thing to flag back.

## What I did

- **`gates/L3.8/CONTRACT.md`** amended: five new `## 2` table rows (X10a-e), a new `### X10` subsection,
  two new `## 3` holes, a new `### X10` block in `## 4` with the verbatim RED record, five new mutant-shape
  entries in `## 5`, and a `## 7` change-log row. X1-X9's rows, gate files, and mutant-shape notes are
  **unchanged** — nothing relaxed, nothing re-litigated.
- **One new gate file**, `g_l38_x10_composed_prose_test.go` (package `l38`, reuses the existing
  `harness_l38_test.go`), five test functions:

  | id | function | result today |
  |---|---|---|
  | X10a | `TestGL38X10a_CompositionHappensAtScale` | FAILED |
  | X10b | `TestGL38X10b_ComposedSpanNeverSmugglesBaitAndCoverageHolds` | INCONCLUSIVE (depends on a) |
  | X10c | `TestGL38X10c_SummaryCappedAtThreeSentences` | **FAILED — the summary-length gate** |
  | X10d | `TestGL38X10d_RefusalAccountingUnaffectedByComposition` | PASS (pre-existing invariant) |
  | X10e | `TestGL38X10e_ComposedOutputByteStable` | PASS (pre-existing invariant) |

## Why X10a/c are FAILED, not INCONCLUSIVE, and why that's correct

X1-X9's authoring-time record is all INCONCLUSIVE, because the wire fields didn't exist at all. X10 is
different: the wire fields (`summary`/`body`) already exist and are already accepted — X10 is testing
whether the EXISTING, SHIPPED form has prose in it, and it doesn't. So the honest signal is a genuine
FAILED assertion against real, accepted, running code, not a "feature not built yet" premise check. This
is the distinction `24L38-P1`'s own framing makes ("correct by the contract; not what the operator asked
for") and it is why X10c in particular is named explicitly in the pin: it is the one gate that converts
that framing into a mechanical RED against TODAY's accepted behavior.

## A gate I wrote wrong, caught before it shipped — recorded per the standing discipline

X10(a) needs "four or more measured claims" in one answer (`docs/design/L3.8-explainer.md` X10). No single
existing fixture topic branch supplies that many, so I combined three question-scoped topics
(`projection`+`frameclass`+`convoy`) in one question — reuse, no new fixture, per CONTRACT §0. My first
draft hardcoded the expected measured-claim set as the FIVE texts `gates/grounding-projection`'s and
`gates/grounding-frame-class`'s own CONTRACTs name as their "witness" pairs, on the strength of those
CONTRACTs' own comments ("today's veto admits it", "must stay measured"). Running the gate against that
constant **passed** — composition appeared demonstrated when none exists. I did not trust the pass: a
one-off debug dump of the real response showed two of those five texts (the frame-STRIPPED "witness" form
of each pair) actually render `unverified` under the real NLI entailer, not `measured` — true and correct
behavior (X8's own conservatism, correctly refusing an over-generalized claim), but NOT what those sibling
units' comments say, because those comments were written under the old lexical veto. The span count had
shrunk below my hardcoded five for a reason that had nothing to do with composition, which made the gate
vacuous — "a [premise] that measured nothing and reported success," the same family of defect
`gates/README.md` names first. Fixed by re-deriving the question and the constant from an actual measured
round trip rather than from a sibling unit's prose. **Lesson applied to myself, per this role's own
standing rule**: a CONTRACT's comment about what "stays measured" is a claim about the state of the
system when it was written, not a fact I get to inherit without re-measuring it against today's code.

## X10(d) — the half I could not gate black-box, named rather than faked

`docs/design/L3.8-explainer.md` X10 names a "composer failure (model error, nothing certifies) falls back
to the span list" guarantee. Forcing that failure deterministically, from outside, through a real HTTP
round trip, needs a fixture lever — a scripted composer response the real entailer is guaranteed to refuse
— that cannot exist before the compose mechanism itself does (CONTRACT §0: the mechanism is the builder's,
not mine to pick). I gated the checkable half instead (composition must not change `refused_claims`'s
count, confirmed `== 6` for this fixture) and recorded the uncheckable half as a HOLE (§3) rather than
writing a gate that would look like it tested fallback-on-failure but actually couldn't force the failure
at all — the same discipline `gates/L5.7`/`gates/worthalook-resolve` used for their own client-only halves,
and the same one X4's own ambiguity note on this unit already set.

## The builder's prior work, confirmed still correct

Re-ran X1-X9 after adding X10's files (shared harness, shared package): all nine still PASS, unchanged.
Nothing about X10's authoring touched X1-X9's gates, mutants, or the implementation they certify.

## Mechanical record

```
CGO_ENABLED=1 go build ./...                                                         # exit 0
CGO_ENABLED=1 go vet -tags gate ./gates/L3.8/...                                     # clean
gofmt -l gates/L3.8/g_l38_x10_composed_prose_test.go                                 # clean
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X1_|TestGL38X2_|TestGL38X3_|TestGL38X4_' -v ./gates/L3.8/...  # 4/4 PASS
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X5_|TestGL38X6_|TestGL38X7_|TestGL38X8_|TestGL38X9_' -v ./gates/L3.8/...  # 5/5 PASS
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10a_|TestGL38X10b_' -v ./gates/L3.8/...   # a FAILED, b INCONCLUSIVE
CGO_ENABLED=1 go test -tags gate -run 'TestGL38X10c_|TestGL38X10d_|TestGL38X10e_' -v ./gates/L3.8/...  # c FAILED, d/e PASS
sh scripts/citations.sh --check                                                      # violations=0
sh scripts/lineage.sh --check                                                        # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/                   # ok
```

Full verbatim test output is in `gates/L3.8/CONTRACT.md` §4's new X10 subsection.

## Next

Builder builds the compose-then-verify step to green X10a/b/c (per the pin, step 2: AFTER grounding, from
measured claims only, never touching the grounding pipeline/entailer/drafting prompt — a `DECISIONS-PENDING`
entry if it can't be done without touching them). X10d's forcing lever and X10's own report-inheritance
extension are reviewer-lane follow-ups, named as holes above, not blocking the builder's start. At
acceptance, mutants get written against the real implementation for the first time — X10b above all,
since "skip the per-sentence entailment" is the lever that decides whether composition can re-introduce
the exact confabulation-dressed-as-glue failure X2 already exists to forbid.

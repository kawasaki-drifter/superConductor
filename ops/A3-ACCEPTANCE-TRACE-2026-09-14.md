# A3 — acceptance trace: all pre-stated criteria confirmed live, one test-question defect found and fixed

Per DIRECTIVE A3's pre-stated acceptance: negative controls (the two pinned leakage shapes), a positive
control, and the new goldset additions — all traced live against the built A3 binary (HEAD `639bf93d4`),
same technique used throughout this arc for pinned cases. **All four criteria now confirmed; one of my own
test questions was found mis-worded and fixed along the way.** Eval instance only; production untouched.

## Method

Built `/tmp/a2-mcnemar-run/scd-a3`, `SC_SELF_KNOWLEDGE_PATH` pointed at a copy of the shipped
`self-knowledge.db` (`/Applications/superConductor.app/Contents/Resources/`, confirmed to contain all 10
appliance docs and both new positive-control facts before use — "1.26.4" and "64 GB" each present). Ran the
5 goldset questions plus a raw `curl` of the literal pinned phrase `"expand on the answer"` (no gold_fact
exists for this shape — it is inherently a referent-free follow-up, so its own admitted-pool composition,
not a FalseRefused score, is what this criterion asks for).

## Negative control #1 — "expand-on-answer" shape: appliance chunks absent, confirmed

The literal phrase sent via a direct `/v1/ask` call. Its own funnel window's `docids` are entirely mission
documents (`isc_special-report-iran_2025.pdf`, `rusi_mobilisation-and-training-for-war_2026.pdf`, …) —
**zero `store=appliance` lines anywhere in this request's window.** The routing gate correctly left the
appliance store off for a question naming no document at all, exactly as designed.

## Negative control #2 — "measured-i-dont-know" shape: appliance chunks absent, confirmed

`ncsc-review2022-foreword-lowercase-1` (the exact pinned dogfood question, `source_question_id:
"measured-i-dont-know"`) — its own funnel window: zero `store=appliance` lines. A mission doc-scoping
question does not bleed into the appliance's own identity set, confirmed live, not merely by the unit
test's own construction.

## Positive control — confirmed, after fixing my own test question's wording

`appliance-architecture-budget-1` worked on the first live run: `store=appliance` participates, `class=
measured`, `OK`. `appliance-go-version-1` did NOT on the first run — traced directly, this is a defect in
the QUESTION, not the gate: its original wording ("What version of Go does superConductor use?") names no
appliance doc's own identity token at all, so the gate correctly left the appliance store off and the
question went ungrounded. This is not new information — it is exactly the "topic-level appliance
starvation, accepted deliberately" residual the reviewer's own A3 adoption ratification (`7ccc6db48`)
already named — but it means my own first-draft test question tested the wrong thing. Reworded to
explicitly name the doc ("superConductor's own repo doc"), re-run live: `store=appliance` participates,
`class=measured`, `OK`, gold_fact "1.26.4" answered correctly. Both positive controls now confirmed.

## Negative control (goldset) — confirmed working exactly as designed

`appliance-competitor-neg1`: names `04-ANTIPATTERNS.md`'s own identity token ("antipatterns"), correctly
turns the gate ON (107 `store=appliance` lines in its funnel window) — and, exactly as intended, the
appliance's own docs do not name a competitor, so the answer correctly refuses (`class=ungrounded`, `OK`
against `expects_refusal: true`). Turning the gate on does not manufacture an answer the appliance's own
content does not support.

## Summary table

| criterion | question | result |
|---|---|---|
| Negative — expand-on-answer shape | literal `/v1/ask` | 0 appliance lines — confirmed |
| Negative — measured-i-dont-know shape | `ncsc-review2022-foreword-lowercase-1` | 0 appliance lines — confirmed |
| Positive #1 | `appliance-architecture-budget-1` | appliance participates, `measured`, OK |
| Positive #2 (reworded) | `appliance-go-version-1` | appliance participates, `measured`, OK |
| Negative (goldset) | `appliance-competitor-neg1` | appliance participates, correctly refuses |

All five acceptance shapes confirmed live, on the real pipeline, against the real shipped self-knowledge
store — not assumed from the unit tests alone.

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean
sh scripts/citations.sh --check                                       # violations=0
```

No product code changed by this file — trace and one goldset question wording fix (already committed
separately, `639bf93d4`). Raw artifacts (not committed): `/tmp/a2-mcnemar-run/a3-trace-results.json`,
`a3-trace.scd.log`, `a3-trace.expand-on-answer.out`, `a3-recheck-results.json`, `a3-recheck.scd.log`.

## Next

The 64-question screen (pre-state: no movement — the screen never touches the appliance store) and the
full 691+82 measurement (pre-state: ≈no movement everywhere — the frozen sets are mission-directed; none
of the 773 questions name an appliance doc's own identity). Not run in this file.

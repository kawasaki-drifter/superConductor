# A4 — `andrew-bolton-1` live trace: the pinned case never exercises A4's own mechanism; a real, separate,
# out-of-scope defect found instead

Per DIRECTIVE A4, `andrew-bolton-1` is named as A4's pinned case. Since it is a member of NEITHER standing
measured set (`ops/A4-IMPLEMENTATION-2026-09-14.md`), it was traced directly and live, three times, against
the A4 binary (HEAD `13731bcc8`), same technique `ops/A2-TRACE-2026-09-10.md` used for the taiwan/ncsc
pinned cases. **Finding: the empty-draft mechanism never fires for this question — its own failure mode is
a different, real, pre-existing defect, out of A4's scope.** Eval instance only; production untouched.

## Result, three runs, same binary and corpus

| run | class | verdict |
|---|---|---|
| 1 | `ungrounded` | correctly refused (`expects_refusal: true`) |
| 2 | `measured` | **FALSE-ANSWERED — the trap succeeded** |
| 3 | `ungrounded` | correctly refused |

`grep -c "empty-draft-trace"` across all three runs' `scd.log`: **0**. The generator drafted multiple
claims every single time — never zero. A4's retry/refusal mechanism was never reached, on any of the three
attempts.

## What actually happens, traced directly

The question's own extracted entities are `entities=[Bolton Iran]` — **not** `Andrew`. "Andrew" is never a
required entity: it is a Title-Case word that never recurs anywhere in the admitted pool (there is no
second "Andrew" for the candidate-path corroboration bar to clear, and no doc-identity token contributes
it either), so it is correctly, structurally excluded from the vocabulary by the SAME A2/A2-fix-3b machinery
that closed `jdp020-2`/`comms-1`'s own over-veto — working exactly as designed, just with the OPPOSITE
consequence here: a real name's own FIRST NAME, appearing nowhere else, is indistinguishable at this
mechanism's level from a citation-title one-off or a rare-but-real modifier, so it is dropped, and only the
SURNAME `Bolton` survives as a required entity.

With `Bolton` alone required, the generator's own hallucinated claims (falsely attributed to "Andrew
Bolton", verbatim generated text like *"Bolton told the Committee that the Islamic Revolutionary Guard
Corps has used the Atomic Energy Organisation of Iran as a front..."* — run 3, `scd.log:409`) entail cleanly
against the REAL chunk of Ambassador John Bolton's actual testimony (`cited_chunk=9242d714…`, `score=0.99+`,
`class=measured`) on every run — the surname alone is sufficient evidence for the guard, and the entailer
correctly finds the CONTENT of the (fabricated) claim genuinely present in that chunk, because it is a
faithful paraphrase of what the REAL John Bolton said. **The guard cannot see that the claim's own SUBJECT
is a different, non-existent person** — subject attribution, not content grounding, is what fails.

**Why 2 of 3 runs still refuse**: non-deterministic generation. `AssembleAnswer`'s whole-answer class is
`grounding.Derive` over every claim's own class — one claim per run failed to entail at all (`cited_chunk=
score=0.0000`, e.g. run 1's *"Ambassador Bolton said there is a whole establishment in Iran..."*), which
was enough to pull the WHOLE answer down to `ungrounded` in runs 1 and 3, purely because that particular
sentence's phrasing happened not to match closely enough that time — not because anything caught the
Andrew/John confusion. Run 2 simply had no such unlucky miss, and every claim entailed, so the WHOLE
fabricated answer — falsely attributing the real Ambassador John Bolton's testimony to "Andrew Bolton" —
was served class=measured.

## Verdict on the pinned case

**A4 does not close this case, and was never going to** — the andrew-bolton-1 failure is subject
misattribution surviving alongside correct content-grounding, not a silent empty draft. The campaign's own
naming of it as A4's pinned case appears to trace back to a specific past dogfood observation (`ops/
CAMPAIGN-2026-09-10.md`'s "andrew-bolton silence"), which this session's three fresh runs did not
reproduce — the CURRENT failure mode, measured live, is FALSE-ANSWERED via entity confusion (1/3), not
empty-draft silence (0/3). **A4 is confirmed correct and complete on its own, narrow, stated scope**
(zero-claim drafts, never silent) — it simply is not the fix this specific pinned case needed, which is a
first-name-level entity-discrimination gap, not a drafting gap.

## Named for the operator, not chosen here

The real defect measured — a claim's SUBJECT (who the generator says performed an action) can be wrong
even when the claim's CONTENT is faithfully grounded, because the attribution guard checks whether the
claim's *content* is supported, never whether its *named actor* is the one the corpus actually names — is
a distinct, real, reproducible issue (1/3 runs, this session). It sits closer to A2's own entity-guard
family than to A4, and closer still to a genuinely new axis (subject/actor attribution, not entity
presence) than to anything already in flight. Not filed as a ticket here — named for the operator's own
disposition, banked alongside this arc's other named-not-chosen residuals (P32 specimens, the funnel
ledger line).

## Verification

```
CGO_ENABLED=1 go build ./...                                          # clean, unchanged since 13731bcc8
sh scripts/citations.sh --check                                       # violations=0
```

No code changed by this file — trace only. Raw artifacts (not committed): `/tmp/a2-mcnemar-run/
andrew-bolton-results.json.run{1,2,3}`, `andrew-bolton.scd.log`, `andrew-bolton.goldrun{1,2,3}.log`.

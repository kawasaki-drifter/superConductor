# Chronic flappers — standing list, 2026-09-04

15 questions discordant (FalseRefused differs) in BOTH independently-measured identical-config
pairs of the current champion (guard v1.1): the original `2026-09-01-corrected687-runA/runB`
(pre-Phase-2, but the same incumbent verifier) and this arc's own
`2026-09-04-guardv1.1-floor-runA/runB`. See `eval/baselines/README.md`'s "floor re-measurement"
section for how this list was derived.

```
contest-x5, iiss-europe-defence-2, ipa-bulkacq-3, ipco2023-x4, isc-ar2325-2, isc-erwt-x1,
jccn125-1, jccn125-2, jccn125-x2, jcn118-x1, jcn218-3, jdp001-4, medopc-1, medopc-x3, rusi-osint-3
```

## Bounded flapper note (24RETR-P4 Phase 2b DIRECTIVE Step 0, ≤1h, no fix, no tuning)

**Question asked:** do these 15 share a per-claim score signature — i.e., do they flip because the
entailment score sits near `grounding.CalibratedThreshold` (0.5), a genuinely borderline call the
threshold is bound to disagree with itself on some fraction of the time?

**Method:** per-claim scores recovered from the `floor-runA`/`floor-runB` server log
(`scd: verifier-trace claim=... score=... class=...`, `cmd/scd/attribute.go`'s `logVerifierTrace`)
by matching each question's served `AnswerText` to its logged claim text — not from the goldrun
`results.json` `funnel_log` field, which is empty for manually-launched isolated-instance runs (the
known readFrom/target.log gap, `24RETR-P8`).

| question | runA score / class | runB score / class |
|---|---|---|
| contest-x5 | 0.9956 / measured | 0.0 / ungrounded |
| iiss-europe-defence-2 | 0.9982 / measured | 0.0 / ungrounded |
| ipa-bulkacq-3 | 0.0 / ungrounded | 0.9299 / measured |
| ipco2023-x4 | 0.9945 / measured | (no match found — see note) |
| isc-ar2325-2 | 0.9942 / measured | 0.0 / ungrounded |
| isc-erwt-x1 | 0.7298 / measured | 0.0 / ungrounded |
| jccn125-1 | 0.0 / ungrounded | 0.9969 / measured |
| jccn125-2 | 0.0 / ungrounded | 0.9819 / measured |
| jccn125-x2 | 0.9951 / measured | 0.0 / ungrounded |
| jcn118-x1 | 0.0 / ungrounded | 0.9984 / measured |
| jcn218-3 | 0.9983 / measured | 0.0 / ungrounded |
| jdp001-4 | 0.9868 / measured | 0.0 / ungrounded |
| medopc-1 | 0.0 / ungrounded | 0.9978 / measured |
| medopc-x3 | 0.9957 / measured | 0.0 / ungrounded |
| rusi-osint-3 | 0.9839 / measured | 0.4989 / ungrounded |

**Finding: NO shared near-threshold signature, for 14 of the 15.** The "measured" side of nearly
every flip scores 0.73–1.00 — a confident, unambiguous entailment, nowhere near 0.5 — while the
"ungrounded" side scores exactly 0.0, meaning no admitted candidate produced ANY partial match at
all (not a near-miss under threshold). That shape — confident hit on one run, total miss on the
other, never a close call — points at the flip happening UPSTREAM of the entailment scorer itself:
a different generated claim, or a different retrieved/admitted candidate set, between two runs of
the identical config, not the scorer wavering on a stable input near its cutoff. **`rusi-osint-3` is
the one exception**: 0.4989 vs. threshold 0.5 — a genuine, hairline-close miss, the shape the
question above was actually asking about, but it's one case among fifteen, not the group's pattern.
`ipco2023-x4`'s runB claim text wasn't recoverable by this matching method (likely a multi-claim
answer or an empty/near-empty `AnswerText` this pass didn't handle) — not chased further, bounded.

**No fix, no tuning proposed.** This note only characterises the shape of the noise; it does not
diagnose why claim generation or retrieval varies between identical-config runs, which is a larger
question than this bounded pass covers.

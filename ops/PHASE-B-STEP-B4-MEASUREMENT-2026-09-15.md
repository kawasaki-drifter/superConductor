# Phase B — B4 measurement: answer-neutrality and latency, MEASURED

Per `ops/CAMPAIGN-2026-09-10.md` B4: "answer-neutrality asserted (emission-only diff scope + sample-w3-55
paired run within known floors); latency reported honestly: time-to-first-verified-claim AND
time-to-first-progress-event, vs old time-to-first-token." `ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md`
left this unmeasured; this closes it. **Eval instance only — production at :51260 untouched throughout**
(verified: neither run touched `~/Library/Application Support/superConductor/run/`; both arms ran against
throwaway copies of the pinned `full-a3` corpus store under `/private/tmp/b4-eval/`).

## Method

- **Before**: `/private/tmp/a2-mcnemar-run/scd-a3` — the pre-Phase-B binary already on record from A3's
  own ratified full measurement (`ops/A3-FULL-MEASUREMENT-2026-09-15.md`), reused rather than rebuilt.
- **After**: freshly built at this session's HEAD (through the B6-app-side commit,
  `e77d085cf`), `CGO_ENABLED=1 go build -o /private/tmp/b4-eval/scd-after ./cmd/scd/`.
- **Corpus**: both arms ran against independent copies of the SAME pristine, already-provisioned store
  (`/private/tmp/a2-mcnemar-run/full-a3/run/store.db`, the exact corpus A3's own ratified measurement
  used) — copied fresh per arm so neither run's recorded mission entries could contaminate the other's
  starting state.
- **Question set**: `eval/goldset/sample-w3-55.json`, the named 55-question stratified sample (table 8,
  operator-phrased 24, prose 23).
- **Config**: `SC_LOADOUT=provisioning/loadout.json`, real `SC_ENTAIL_*` artifacts (NLI entailment
  specialist active on both arms — confirmed in each boot log: "NLI entailment specialist active
  (meaning-aware veto)"), real Ollama models (`gpt-oss:20b` reasoning, `llama-guard3:1b` content guard).
- **Scorer**: `eval/mcnemar_falserefused.py`, the committed script, unmodified.

## A real bug found and fixed mid-measurement — reported, not hidden

The FIRST paired run (before this fix) reported 0 fixed / 13 regressed / p=0.0009 — a result that would
have READ as a statistically significant regression. **It was not a product regression.**
`eval/cmd/goldrun/main.go` — a dev/QA tool, not `gates/`, so outside this session's earlier dual-hand
gate-diff sweep (correctly scoped to `gates/` per the reviewer-owned boundary) — still decoded
`claims[].citations` as `[]string`, the shape B2 replaced with citation objects. `encoding/json` silently
fails that field (`UnmarshalTypeError`) on any claim carrying a real citation, and `goldrun`'s own error
path turned that into an empty `eval.ServedAnswer{}` — indistinguishable from a genuine false-refusal to
the scorer. **Measured, not inferred**: 25 of 55 after-arm answers in the first run showed the exact
zero-value signature (`Class:"", AnswerText:"", Citations:null`, e.g. `contest-4` at 13.5s — far faster
than a real generation); the 13 "regressed" questions all shared it.

Fixed in `eval/cmd/goldrun/main.go` (commit `4deb8b352`), verified via a standalone decode test against
both the empty-citations and real-citation-object shapes before re-running anything, then the after-arm
was re-run in full against the corrected tool. The broken run's raw output is preserved at
`/private/tmp/b4-eval/after-results-BROKEN-golddecode.json` rather than deleted, for anyone who wants to
verify this account directly.

This is exactly the kind of gap the dual-hand `gates/` sweep cannot catch by construction (goldrun is not
a gate) — worth naming plainly rather than only fixing quietly: a wire-shape change's blast radius
includes every consumer, not only the ones under `gates/`, and this session's own sweep should have
checked `eval/` and `spikes/` alongside `gates/` from the start. (`spikes/ground-probe/main.go`'s own
`Citations []string` was checked and is unaffected — it talks to Ollama's `/chat/completions` directly,
parsing the MODEL's pre-grounding proposal shape, never `cmd/scd`'s served wire.)

## Answer-neutrality — the corrected, real result

```
=== b4-w3-55-rerun ===
common questions: 55; excluded (no gold_fact): 0; present-only-one-side: 0

category            n  b(fix)  c(regress)  chi2     p
operator-phrased    24       1           1  0.50  0.4795
prose               23       1           0  0.00  1.0000
table                8       0           0  0.00  1.0000
OVERALL             55       2           1  0.00  1.0000
```

**b=2, c=1, p=1.0000 — no movement, squarely inside this campaign's own established noise floor**
(`648c1047f` run1-vs-run2b: b=14 c=12 p=0.8445, the standing comparison point). Named flips: FIXED
`ncsc-review2021-2`, `ncsc-review2022-7`; REGRESSED `geostrategy-deterrence-4` — a single discordant pair
in each direction is exactly what run-to-run model sampling variance produces on its own (see
`eval/baselines/README.md`'s own noise-floor runs for the same shape at larger n). Raw rates: before
76.4%, after 74.5% (both consistent with this sample's own known-hard baseline; the paired comparison
above, not the raw rate delta, is the number that answers "did anything change").

**Confirms the structural claim already made in `ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md`**: B1/B2/B3/
B6 touched only the SSE-emission layer (`cmd/scd/verbs.go` + the wire manifest + app-side decode structs),
never `services/agent`, `api/grounding`, or `services/knowledge`'s retrieval/grounding logic — now checked
against real served answers, not only against the file list a `git diff` shows.

## Latency — measured, both directions of the honest framing B4 asks for

5-question probe (`ajp01-1/2/3`, `chatham-nuclear-cyber-3`, `chatham-offensive-cyber-4`), raw SSE event
timestamps captured per-question against both arms (`/private/tmp/b4-eval/{before,after}.latency.json`):

| question | before: first `token` | after: first `stage` | after: first `adjudication` (≈ first verified claim) | after: total |
|---|---|---|---|---|
| ajp01-1 | 36.289s | **0.349s** | 20.631s | 20.631s |
| ajp01-2 | 51.614s | **0.291s** | 26.330s | 26.330s |
| ajp01-3 | 42.979s | **0.434s** | *(timed out at 150s — see note)* | 150.435s |
| chatham-nuclear-cyber-3 | 12.884s | **0.613s** | 18.770s | 18.770s |
| chatham-offensive-cyber-4 | 16.071s | **0.351s** | 17.129s | 17.130s |

**Two honest findings, not one flattering one:**

1. **time-to-first-progress-event improved dramatically and genuinely**: under 0.7s in every sample, vs
   12.9–51.6s for the OLD system's first `token`. This is real: B6's `stage` events fire immediately after
   each pipeline phase completes, independent of model generation time.
2. **time-to-first-verified-claim did NOT improve, and reporting otherwise would be dishonest**: in EVERY
   sampled question, on BOTH arms, the first content-bearing event (old: `token`; new: `adjudication`) and
   the terminal `result` land at the IDENTICAL timestamp. This is not a regression B1–B6 introduced — it is
   a pre-existing architectural fact this measurement makes visible for the first time: `streamAnswer`
   drafts the ENTIRE answer in one synchronous, non-streaming model call (`agent.NewLoop`/`loop.Run`)
   before any content-bearing event is ever flushed. The OLD system's "live-typing" `token` events were
   never actually live-per-token — they were a synchronous burst emitted in the same instant as the
   terminal `result`, every single time, in this data. **B1 did not delete a real latency advantage; it
   deleted the appearance of one.** A genuine time-to-first-verified-claim improvement would require
   actual incremental/streaming generation from the model provider, which is out of scope for a wire-
   emission pass and not something this campaign item claimed to add.

One timeout in the probe (`ajp01-3`, 150s, the probe's own timeout ceiling) — a real slow generation on
that question (it completed normally, `class=ungrounded`, within the main 55-question goldrun's own
150s budget in a separate pass), not a hang; noted rather than dropped silently.

## Disposition

**B4 SHIPS.** Answer-neutrality confirmed by a real paired run (not merely asserted from the diff scope),
after a real measurement-tooling bug was found and fixed rather than glossed over. Latency reported both
ways B4 asked for, including the one that doesn't flatter this pass. Raw artifacts retained at
`/private/tmp/b4-eval/` (not committed — multi-hundred-MB corpus copies and per-question JSON) for anyone
who wants to re-derive any number above directly.

## Next

Per the directive: stop for adjudication. B5 (the glass drill on operator zero) is operator-scheduled with
the reviewer executing, as ever — untouched here. Open items carried forward: the B3 claim-set consistency
check (deferred, `ops/PHASE-B-STEP-B3-2026-09-15.md`); a manual UI drive of the app's progress-lane
rendering (the rifle question, B6's own "drill check") before B5.

# REVIEW — `24RETR-P19` ACCEPTED, on the AMENDED terms. Ship it; the remeasurement recommendation is WITHDRAWN, and the efficacy gain is filed where it actually lives: behind `24RETR-P20`.

*Reviewer: Claude (chat lane), with builder re-verification. Branch `24RETR-P19-widen-claim-entity-guard`,
5 commits: `11b3bc4fd` (evidence archive) · `850ab8775` (instrumentation) · `56efcee6f` (behavioural fix) ·
`05d5baf50` (builder report) · `c44855c11` (report amendment §7 + review-1 evidence fold-in). Nothing under
`gates/` touched. Date 2026-09-18.*

---

## 0. RESULT, STATED FIRST

| | |
|---|---|
| **`24RETR-P19` ACCEPTED — merge the branch** | Both halves of the docket's own two-sided bar are satisfied ON THE AMENDED READING: safety MET AND IMPROVED (FalseAnswered 7.53% → 4.30%, McNemar b=4/c=1, sole regression `ipco-annual-report-2024-neg51` traced to generation variance, not Fix A); efficacy null (82.22% → 82.22%, b=18/c=18 exact tie) is TRACED TO STRUCTURE, not left as noise. |
| **The builder's original §5 explanation was WRONG for the fix's own cohort, and the builder's amendment (`c44855c11`) says so** | "Draft noise swallowed the effect" holds for the general 18/18 discordant churn; it does NOT hold for the 45 guard-rescued questions. 44 of 45 drafted claims and scored **0.0000 on every candidate** live — they were not lost to draft-presence flips. |
| **Where they actually went: past the widened guard, into the entailer wall** | Proven three ways (§2). The rescued cohort transferred from the P19 bucket into the pre-existing entailer-stage bucket — the successor docket's problem, not this one's. |
| **The noise-controlled remeasurement recommendation is WITHDRAWN** | It would spend ~2h40m/arm × several runs to look under the noise floor for a gain that is not under the noise floor — it is gated behind an unshipped successor. Predicted null; do not run it. |
| **Fix A is live, wired, and monotonically safe** | Call-site wiring verified on the branch (`scoreOf` → `*WithFallbackDocScoped`, `c.DocID` threaded via ctx into `entityGuard`); binary symbol check: `scd-after` carries 4 `WithFallbackDocScoped` symbols, `scd-before` 0; replay 0 monotonicity violations on both the 298-case and 43-case inputs. |
| **Builder re-verification: byte-identical** | The builder independently re-ran all four review tools against the same live logs and reproduced every number, including the `ncsc-review2023-6` correction (its 0.997 belonged to an unrelated claim; its number-bearing claims zeroed — it JOINS the cohort, hence 44 not 43; `jdp200-2` is the sole outlier, measured-but-wrong-fact). |
| **Process finding upheld: the Fix B scope leak was caught by the builder's own tracing** | First draft widened the SHARED stopword list, touching the question-side guard the docket forbade; caught via goldrun discordant tracing before any conclusion was drawn; corrected with `claimSideOnlyStopwords`; superseded run kept in evidence, labelled, unused. This is the standard working. |
| **Successor filed for operator decision** | `24RETR-P20` row drafted (reviewer-drafted, operator files — OPEN-FINDINGS is append-by-audit, Status-by-Dave). Cohort, pinned repro cases, first task and open questions named in the row. |

---

## 1. THE ACCEPTANCE, VERBATIM

```
FR:  564/686 -> 564/686   McNemar b=18 c=18            (before/after arm results, re-derived)
FA:  7/93    -> 4/93      McNemar b=4  c=1             (sole regression neg51, traced §4 of report)
replay (real functions, frozen claims):  149 -> 104 zeroed, 45 rescued, 0 monotonicity violations
replay (real functions, LIVE claims):    29  -> 6  zeroed, 23 rescued, 0 monotonicity violations
strings -a scd-after  | grep -c WithFallbackDocScoped   4
strings -a scd-before | grep -c WithFallbackDocScoped   0
go build ./... && go vet ./...                          clean (builder-verified, tree clean)
```

## 2. THE CENTRAL TRACE — WHY THE EFFICACY NULL IS STRUCTURE, NOT NOISE

Fate of the 45 guard-rescued IDs in the live after-run: **44 drafted claims and hard-zeroed every
candidate** (43 + `ncsc-review2023-6` post-correction); 1 (`jdp200-2`) measured-but-wrong-fact. Zero were
empty-draft flips. Then, three independent proofs the widened guard PASSED live for the cohort and the zero
came from the entailer:

1. **Replay on live inputs.** The builder's own `replay_entity_guard.go` (real exported functions), fed the
   live after-run's own drafted claims + live chunk texts + live DocIDs: 23/43 pass the widened guard.
2. **Monotonicity.** The live scorer's premise is `Primary = ParentText ⊇` the probe's `corpus_chunk.text`
   (`ScoredTextOf`), `ExtractEntityWords` is the same function the internal guard calls, DocIDs identical —
   guard passage is monotone in premise text, so an offline pass entails a live pass.
3. **Direct in-run proof.** `eq-2` and `eq-x4` show `used_fallback=true` on candidate traces — reachable
   ONLY after the guard passes and the Entails call runs. The entailer ran and returned non-entailment.

Consequence: raw `Class=ungrounded` moved 498 → 482 (the sliver the entailer cleared); the rest of Fix A's
mechanical yield is impounded behind the entailer wall. The candidate trace cannot yet distinguish
guard-zero from entailer-zero (both collapse to `score=0.0000`) — that ambiguity forced this review through
offline replay instead of a grep, and is `24RETR-P20`'s named first task (`zero_reason`).

## 3. WHAT SHIPS, AND ON WHAT GROUNDS

`56efcee6f` ships on: correctness (unit-tested, both entailer backends, stage-1/stage-2 parity structural),
monotone safety (0 violations, two independent replays), safety-metric improvement (FA 7→4 inside the
historical noise CI, in the favourable direction, with the one regression traced away from Fix A), and
NECESSITY — P20's gains cannot materialise while the guard still zeroes the cohort upstream. Its efficacy is
measured jointly with P20, and P20's before-arm inherits this branch as its baseline.

## 4. EVIDENCE

`ops/24RETR-P19-evidence/` (triage + goldrun + mechanism-probe + superseded pre-fix run, labelled) and
`ops/24RETR-P19-evidence/review-1/` (this review's tools and outputs: `p19_review.py`,
`build_live_probe.py`, `live-claims-probe.json`, `p19_fallback_check.py`, `replay-out.txt`, README).
Report: `REPORT-24RETR-P19-builder.md` §§1–6 + amendment §7 (`c44855c11`); §5 stands verbatim, superseded.

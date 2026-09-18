# REVIEW — `24RETR-P20` ACCEPTED. The STOP at the decision gate was correct; the characterisation is ratified with two reviewer-run extensions that reshape the adjudication; the "challenger" framing error was the REVIEWER'S, caught by the builder.

*Reviewer: Claude (chat lane), on branch `24RETR-P20-entailer-wall` (4 commits: `ed6b469ea` Phase 0 ·
`9a4228a7d` Phase 0 tracker fix · `50c13f18e` Phase 1 characterisation · `75a72674d` report).
Date 2026-09-18.*

---

## 0. RESULT, STATED FIRST

| | |
|---|---|
| **`24RETR-P20` ACCEPTED — merge the branch** | Both phases delivered; the decision gate honoured per the docket's own instruction ("only implement a fix if the characterisation itself yields something narrow" — it did not: the majority mechanism is model calibration, the minority is an anti-fabrication guard needing its own adversarial verification). Stopping WAS the deliverable. |
| **Every headline number re-derived byte-identical** | 345 prod-zero of 352 pairs; 192 `non-entailment` (55.7%) / 153 `numeric-guard` (44.3%); Phase 0's tests green on the branch; `citations.sh --check` violations=6 confirmed pre-existing on main (P19 archival debt, not this docket's). |
| **The reviewer's adversarial probe FAILED, honestly** | Reviewer suspected the 44.3% was inflated by correct rejections of non-answer chunks; the join proves all 345 scored pairs are answer-chunk pairs by construction, and the reviewer's counter-example (`ncsc-review2021-1`, claim's central number outside the chunk) sits in the report's own documented 16.4% remainder. The report survived the attack it wasn't warned about. |
| **Framing correction CONFIRMED — and the error was the reviewer's** | Independently re-verified from `activateEntail`'s two distinct branches/boot lines and the loadout's `entail.model` pin (`nli.onnx` = incumbent `nli-deberta-v3-small`): whole-chunk challenger mode never ran. "Challenger whole-chunk arm" entered the ledger row and the P20 kick-off prompt from the reviewer's unverified reading of one boot-log phrase. P19's conclusions are unaffected (its guard-passage proofs are path-independent). Ledger amendment accompanies this acceptance; builder credited for catching a reviewer error with three independent checks. |
| **The Phase 0 tracker-bug catch is commended by name** | Initial numbers said 71.6% numeric-guard; the pinned repro cases (`eq-2`/`eq-x4` — pinned for exactly this) exposed last-write-wins overwriting real verdicts; corrected to highest-prob-wins with a regression test BEFORE any number was published. A builder who distrusts its own instrumentation first is the standard. |
| **Reviewer extension 1 — the mechanisms are SERIAL, not parallel** | From the report's own raw evidence: only 9/153 (6%) `numeric-guard` pairs clear the raw entailer once unblocked; 144/153 hit the calibration cliff behind the guard. The wall is ~97% cliff-limited (336/345). Option 2's standalone realistic yield is ~9 pairs, not "up to ~37%" — the ceiling wording was honest, the raw data sharpens it decisively. |
| **Reviewer extension 2 — LLM-judge probe (measured, not argued)** | `ops/24RETR-P20-evidence/judge-probe/`: qwen3:14b zero-shot over 472 tasks (345 wall pairs + 7 sanity positives + 120 constructed wrong-value controls). Cliff recovery **71%** (136/192, a floor: narrow-chunk premise, no parent text); numeric-guard bucket 37%; sanity 7/7; **false-accept 20%** (24/120) including a future-dated event, wrong IPA section, wrong enactment years. Conclusions: the cliff is an out-of-distribution JUDGMENT problem and is fixable; a naked LLM judge is inadmissible in this trust path; `numericGuard`'s existence is vindicated by the very model that beats the incumbent on semantics. A second-teacher probe (`olmo3-think:32b`) was in flight at acceptance time; its results append to the same evidence directory. |
| **Successor shape, for operator adjudication** | The three costed options merge: hybrid campaign — `numericGuard` narrowed per Option 2 (incidental year/section citations) as the retained deterministic number gate, plus Option 3's teacher-distilled verifier (sovereign teacher preferred; the 24 probe false-accepts join the adversarial negative set for free). `24RETR-P21` reserved. Direction noted as converging; the operator's word files it. |

## 1. VERBATIM

```
independent recount:  prod-zero 345/352; non-entailment 192 (55.7%); numeric-guard 153 (44.3%)
go test ./api/grounding (branch)                       ok
answer-chunk join: 345/345 pairs is_answer=true; non-answer pairs: 0
serial dependency:  raw-entailer clears 9/153 numeric-guard pairs; 144/153 cliff-blocked
judge probe (qwen3:14b): wall-non-entailment YES 136/192 (71%); wall-numeric-guard YES 57/153 (37%);
                         sanity 7/7; control false-accepts 24/120 (20%)
citations.sh --check (main): violations=6 (pre-existing, 24RETR-P19 archival)
```

## 2. EVIDENCE

`ops/24RETR-P20-evidence/` (harness, raw characterisation, this acceptance's judge-probe subdirectory:
`judge_probe.py`, `judge_probe2.py`, `judge-results.jsonl`, `probe.log`; the olmo3-think results land as
`judge-results-olmo3-think-32b.jsonl` when complete and are NOT part of this commit).
Report: `REPORT-24RETR-P20-builder.md` §§0–7. Ledger: `24RETR-P20` row amendment committed alongside the
merge of this branch.

#!/usr/bin/env python3
"""24RETR-P21 Phase-1 clean-pair re-validation -- AND-ensemble precision on the spotcheck sample.
Same methodology as REPORT-24RETR-P21-phase1-addendum-spotcheck.md (gpt-oss+olmo3-think original run),
re-run against the clean roster gpt-oss:20b + gemma4:26b (olmo excluded, D-5 broad lineage ruling)."""
import json, sys
from collections import defaultdict

MODELS = sys.argv[1:] or ["gpt-oss-20b", "gemma4-26b"]
OUT = "/Users/dave/code/ai-root/superConductor/ops/24RETR-P21-evidence"

verdicts = {}
for m in MODELS:
    d = {}
    for line in open(f"{OUT}/spotcheck-results-{m}.jsonl"):
        r = json.loads(line)
        d[(r["chunk_id"], r["kind"], r["claim"])] = r["verdict"]
    verdicts[m] = d

keys = set(verdicts[MODELS[0]])
for m in MODELS[1:]:
    keys &= set(verdicts[m])
print(f"common keys across {MODELS}: {len(keys)}")

pos_keys = [k for k in keys if k[1] == "spotcheck-positive"]
neg_keys = [k for k in keys if k[1] == "spotcheck-negative"]
print(f"positive pairs: {len(pos_keys)}  negative pairs: {len(neg_keys)}")

print()
print("--- per-model ---")
for m in MODELS:
    pos_yes = sum(1 for k in pos_keys if verdicts[m][k] == "YES")
    neg_yes = sum(1 for k in neg_keys if verdicts[m][k] == "YES")
    print(f"  {m}: positive recall {pos_yes}/{len(pos_keys)} ({100*pos_yes/len(pos_keys):.1f}%)  "
          f"wrong-value false-accept {neg_yes}/{len(neg_keys)} ({100*neg_yes/len(neg_keys):.1f}%)")
    unparse = [k for k in keys if not verdicts[m][k] in ("YES", "NO")]
    if unparse:
        print(f"    unparseable/error verdicts: {len(unparse)}")

print()
print("--- AND-ensemble (accept only if ALL models say YES; reject only if ALL say NO; else dropped) ---")
def and_class(key):
    vs = [verdicts[m][key] for m in MODELS]
    if all(v == "YES" for v in vs):
        return "YES"
    if all(v == "NO" for v in vs):
        return "NO"
    return "DROP"

pos_and = [and_class(k) for k in pos_keys]
neg_and = [and_class(k) for k in neg_keys]
pos_correct = sum(1 for v in pos_and if v == "YES")
pos_dropped = sum(1 for v in pos_and if v == "DROP")
pos_wrong = sum(1 for v in pos_and if v == "NO")
neg_correct = sum(1 for v in neg_and if v == "NO")
neg_dropped = sum(1 for v in neg_and if v == "DROP")
neg_wrong = sum(1 for v in neg_and if v == "YES")

print(f"  positive: correct(YES) {pos_correct}/{len(pos_keys)} ({100*pos_correct/len(pos_keys):.1f}%)  "
      f"dropped {pos_dropped}/{len(pos_keys)} ({100*pos_dropped/len(pos_keys):.1f}%)  "
      f"wrong(NO) {pos_wrong}/{len(pos_keys)}")
print(f"  negative: correct(NO) {neg_correct}/{len(neg_keys)} ({100*neg_correct/len(neg_keys):.1f}%)  "
      f"dropped {neg_dropped}/{len(neg_keys)} ({100*neg_dropped/len(neg_keys):.1f}%)  "
      f"wrong(YES) {neg_wrong}/{len(neg_keys)}")

n_total = len(keys)
n_labeled = pos_correct + pos_wrong + neg_correct + neg_wrong
n_wrong = pos_wrong + neg_wrong
n_raw_correct = pos_correct + neg_correct
print()
print(f"  raw combined accuracy (dropped counted as miss): {n_raw_correct}/{n_total} "
      f"({100*n_raw_correct/n_total:.1f}%)")
print(f"  precision-where-labeled: {n_raw_correct}/{n_labeled} "
      f"({100*n_raw_correct/n_labeled if n_labeled else 0:.2f}%)")
print(f"  false-accept rate on negatives (ensemble wrong-YES / total negatives): {neg_wrong}/{len(neg_keys)} "
      f"({100*neg_wrong/len(neg_keys):.2f}%)")

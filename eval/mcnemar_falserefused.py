#!/usr/bin/env python3
"""McNemar for FalseRefused (gold-answerable questions) -- reimplements the arc's own two standing
exclusion filters (TASKS.md / eval/baselines/README.md, verbatim):
  1. a question with no gold_fact is excluded from n entirely (negative controls are FalseAnswered's turn)
  2. a chronic flapper (the named FLAPPERS set) is excluded from b/c and reported separately, per the
     "no credit for noise flips" invariant.
Faithfully reimplements eval/goldrun.go's FalseRefused (Class != "measured" OR answer text does not state
the gold fact / an alternative, substring match, case-insensitive, unicode-whitespace-normalized) rather
than approximating it as Class != "measured" alone.
"""
import json
import math
import re
import sys
from collections import defaultdict

# The reduced, RE-DERIVED chronic-flapper set (eval/CHRONIC-FLAPPERS-2026-09-04.md's original 15,
# narrowed by the 2026-09-09 champion re-baseline's own three-way stability check to the 4 that still
# flap: iiss-europe-defence-2, ipco2023-x4, isc-erwt-x1, jccn125-1 -- the other 11 proved stable-correct
# across all three champion-baseline repeats and neg56 proved a stable negative control).
FLAPPERS = {"iiss-europe-defence-2", "ipco2023-x4", "isc-erwt-x1", "jccn125-1"}


def mcnemar(b, c):
    n = b + c
    if n == 0:
        return 0.0, 1.0
    chi2 = (abs(b - c) - 1) ** 2 / n
    p = math.erfc(math.sqrt(chi2 / 2)) if chi2 > 0 else 1.0
    return chi2, p


def load(path):
    with open(path) as f:
        return {r["question"]["id"]: r for r in json.load(f)}


_WS_RE = re.compile(r"\s", re.UNICODE)


def normalize_spaces(s):
    return _WS_RE.sub(" ", s)


def answer_states_gold_fact(question, answer_text):
    t = normalize_spaces(answer_text or "").lower()
    gold = question.get("gold_fact") or ""
    if gold and normalize_spaces(gold).lower() in t:
        return True
    for alt in question.get("gold_fact_alternatives") or []:
        if normalize_spaces(alt).lower() in t:
            return True
    return False


def false_refused(row):
    served = row.get("served") or {}
    if served.get("Class") != "measured":
        return True
    return not answer_states_gold_fact(row["question"], served.get("AnswerText", ""))


def run(before_path, after_path, label):
    before = load(before_path)
    after = load(after_path)
    common = sorted(set(before) & set(after))

    cats = defaultdict(lambda: {"n": 0, "b": 0, "c": 0, "flips_b": [], "flips_c": []})
    flapper_rows = []
    n_excluded_no_gold = 0
    n_excluded_missing = 0

    for qid in common:
        bef, aft = before[qid], after[qid]
        if not bef["question"].get("gold_fact"):
            n_excluded_no_gold += 1
            continue  # filter 1: gold-answerable only
        fb, fa = false_refused(bef), false_refused(aft)
        cat = bef["question"]["category"]
        if qid in FLAPPERS:
            if fb != fa:
                flapper_rows.append((qid, cat, fb, fa))
            continue  # filter 2: chronic flappers excluded from b/c, reported separately
        d = cats[cat]
        d["n"] += 1
        if fb == fa:
            continue
        if fb and not fa:
            d["b"] += 1  # fixed: was false-refused, now correctly answered
            d["flips_b"].append(qid)
        else:
            d["c"] += 1  # regressed: was correct, now false-refused
            d["flips_c"].append(qid)

    only_before = sorted(set(before) - set(after))
    only_after = sorted(set(after) - set(before))
    if only_before or only_after:
        n_excluded_missing = len(only_before) + len(only_after)

    print(f"=== {label}: {before_path} vs {after_path} ===")
    print(f"common questions: {len(common)}; excluded (no gold_fact): {n_excluded_no_gold}; "
          f"present-only-one-side: {n_excluded_missing} (before-only={len(only_before)}, after-only={len(only_after)})")
    if only_before:
        print(f"  before-only ids (first 10): {only_before[:10]}")
    if only_after:
        print(f"  after-only ids (first 10): {only_after[:10]}")
    print()
    print(f"{'category':22s} {'n':>5s} {'b(fix)':>7s} {'c(regress)':>10s} {'chi2':>7s} {'p':>8s}")
    tot = {"n": 0, "b": 0, "c": 0}
    for cat in sorted(cats):
        d = cats[cat]
        for k in tot:
            tot[k] += d[k]
        chi2, p = mcnemar(d["b"], d["c"])
        print(f"{cat:22s} {d['n']:5d} {d['b']:7d} {d['c']:10d} {chi2:7.2f} {p:8.4f}")
    chi2, p = mcnemar(tot["b"], tot["c"])
    print(f"{'OVERALL':22s} {tot['n']:5d} {tot['b']:7d} {tot['c']:10d} {chi2:7.2f} {p:8.4f}")

    print(f"\n=== FLAPPER rows (excluded from b/c above, {len(FLAPPERS)} named, "
          f"{len(flapper_rows)} discordant this pair) ===")
    for qid, cat, fb, fa in flapper_rows:
        print(f"  {qid} ({cat}): before FalseRefused={fb} -> after FalseRefused={fa}")

    print("\n=== Named flips: FIXED (was false-refused, now correctly answered) ===")
    for cat in sorted(cats):
        for qid in cats[cat]["flips_b"]:
            print(f"  {qid} ({cat})")
    print("\n=== Named flips: REGRESSED (was correctly answered, now false-refused) ===")
    for cat in sorted(cats):
        for qid in cats[cat]["flips_c"]:
            print(f"  {qid} ({cat})")

    return tot, cats, flapper_rows


if __name__ == "__main__":
    if len(sys.argv) not in (3, 4):
        print("usage: mcnemar_falserefused.py <before-results.json> <after-results.json> [label]", file=sys.stderr)
        sys.exit(2)
    label = sys.argv[3] if len(sys.argv) == 4 else "run"
    run(sys.argv[1], sys.argv[2], label)

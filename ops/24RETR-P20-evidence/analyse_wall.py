#!/usr/bin/env python3
"""24RETR-P20 Phase 1 -- analyse wall-characterisation-raw.json (characterise_wall.go's output).

For every guard-passing (claim, chunk) pair, characterise_wall.go ran the REAL provisioned entailer
directly (single Entails calls, no decomposition, no threshold) against Primary (ParentText, when one
exists) and Fallback (the narrow chunk text). This script buckets the result: is the wall a hard label
cliff, premise-length/truncation-correlated, table-premise-specific, or calibration (probs just under
0.5)? The buckets are not mutually exclusive by construction -- a pair can be BOTH truncated AND (on its
fallback form) a hard non-entailment -- so each is reported against its own denominator, named.
"""
import json
import statistics
import sys
from collections import Counter, defaultdict

d = json.load(open(sys.argv[1] if len(sys.argv) > 1 else "ops/24RETR-P20-evidence/wall-characterisation-raw.json"))

print(f"=== total guard-passing pairs scored: {len(d)} ===\n")

# --- 1. PRIMARY form (ParentText when present, else the chunk's own text -- the real production Primary) ---
primary_labels = Counter(r["primary_label"] for r in d)
primary_trunc = sum(1 for r in d if r.get("primary_truncated"))
primary_err_other = sum(1 for r in d if r.get("primary_err") and not r.get("primary_truncated"))
print("--- PRIMARY premise form (production's real Primary: ParentText if present, else narrow text) ---")
print(f"label distribution: {dict(primary_labels)}")
print(f"truncated (ErrWouldTruncate): {primary_trunc} ({100*primary_trunc/len(d):.1f}%)")
print(f"other entailer error: {primary_err_other}")
non_err = [r for r in d if not r.get("primary_err")]
print(f"non-error calls: {len(non_err)}")
ent = [r for r in non_err if r["primary_label"] == "entailment"]
non_ent = [r for r in non_err if r["primary_label"] != "entailment"]
print(f"  of which label=entailment: {len(ent)}  label!=entailment: {len(non_ent)}")
if non_ent:
    probs = [r["primary_prob"] for r in non_ent]
    print(f"  non-entailment prob stats: min={min(probs):.4f} p50={statistics.median(probs):.4f} "
          f"p90={sorted(probs)[int(0.9*len(probs))]:.4f} max={max(probs):.4f}")
    near_thresh = sum(1 for p in probs if 0.3 <= p < 0.5)
    hard_zero = sum(1 for p in probs if p < 0.01)
    print(f"  hard zero (prob<0.01): {hard_zero} ({100*hard_zero/len(non_ent):.1f}% of non-entailment)")
    print(f"  near-threshold (0.3<=prob<0.5, a calibration story): {near_thresh} "
          f"({100*near_thresh/len(non_ent):.1f}% of non-entailment)")
if ent:
    eprobs = [r["primary_prob"] for r in ent]
    below_thresh = sum(1 for p in eprobs if p < 0.5)
    print(f"  of label=entailment: {len(ent)}, below CalibratedThreshold=0.5: {below_thresh}")

print()
print("--- FALLBACK premise form (narrow chunk text only, scored whenever a parent existed) ---")
fb = [r for r in d if r.get("used_parent")]
print(f"pairs with a distinct fallback scored: {len(fb)}")
fb_labels = Counter(r["fallback_label"] for r in fb)
print(f"label distribution: {dict(fb_labels)}")
fb_trunc = sum(1 for r in fb if r.get("fallback_truncated"))
print(f"truncated: {fb_trunc}")

# --- 2. Truncation correlation: does truncation explain the wall, or is non-entailment happening anyway? ---
print()
print("--- Truncation vs. non-entailment (are these the same population?) ---")
trunc_rows = [r for r in d if r.get("primary_truncated")]
non_trunc_rows = [r for r in d if not r.get("primary_truncated") and not r.get("primary_err")]
print(f"primary truncated: {len(trunc_rows)}  primary scored clean (no error): {len(non_trunc_rows)}")
clean_non_ent = sum(1 for r in non_trunc_rows if r["primary_label"] != "entailment")
print(f"of the CLEANLY-SCORED (non-truncated, no error) pairs: {len(non_trunc_rows)}, "
      f"non-entailment: {clean_non_ent} ({100*clean_non_ent/len(non_trunc_rows) if non_trunc_rows else 0:.1f}%)")
print("-> truncation is NOT the dominant mechanism if this rate is still high on the untruncated set.")

# When primary truncates, does the FALLBACK (which never truncates on this corpus's narrow chunks, since
# scd-entail's own window comfortably covers a single paragraph) then entail?
trunc_fallback_rescued = 0
trunc_fallback_scored = 0
for r in trunc_rows:
    if r.get("used_parent") and r.get("fallback_label"):
        trunc_fallback_scored += 1
        if r["fallback_label"] == "entailment" and r["fallback_prob"] >= 0.5:
            trunc_fallback_rescued += 1
print(f"of {len(trunc_rows)} primary-truncated pairs, {trunc_fallback_scored} had a fallback call; "
      f"{trunc_fallback_rescued} of those clear threshold on the fallback "
      f"({100*trunc_fallback_rescued/trunc_fallback_scored if trunc_fallback_scored else 0:.1f}%)")

# --- 3. Premise length correlation ---
print()
print("--- Premise length vs. verdict (PRIMARY form) ---")
buckets = [(0, 500), (500, 1500), (1500, 4000), (4000, 8000), (8000, 999999)]
for lo, hi in buckets:
    rows = [r for r in d if lo <= r["primary_len"] < hi]
    if not rows:
        continue
    trunc_n = sum(1 for r in rows if r.get("primary_truncated"))
    ent_n = sum(1 for r in rows if r["primary_label"] == "entailment" and not r.get("primary_err"))
    print(f"  [{lo:>6}-{hi:<6}) chars: n={len(rows):4d}  truncated={trunc_n:4d} ({100*trunc_n/len(rows):5.1f}%)  "
          f"entailment={ent_n:4d} ({100*ent_n/len(rows):5.1f}%)")

# --- 4. Table vs prose ---
print()
print("--- Table-premise vs. prose (PRIMARY form) ---")
for label, rows in (("table", [r for r in d if r["is_table"]]), ("prose", [r for r in d if not r["is_table"]])):
    if not rows:
        print(f"  {label}: n=0")
        continue
    trunc_n = sum(1 for r in rows if r.get("primary_truncated"))
    clean = [r for r in rows if not r.get("primary_err")]
    ent_n = sum(1 for r in clean if r["primary_label"] == "entailment")
    print(f"  {label}: n={len(rows):4d}  truncated={trunc_n:4d} ({100*trunc_n/len(rows):5.1f}%)  "
          f"of clean-scored={len(clean):4d}, entailment={ent_n:4d} "
          f"({100*ent_n/len(clean) if clean else 0:5.1f}%)")

# --- 5. Doc family ---
print()
print("--- By doc family (doc_id prefix before first '_') ---")
fam = defaultdict(list)
for r in d:
    prefix = r["doc_id"].split("_")[0]
    fam[prefix].append(r)
rows_sorted = sorted(fam.items(), key=lambda kv: -len(kv[1]))
for prefix, rows in rows_sorted[:20]:
    trunc_n = sum(1 for r in rows if r.get("primary_truncated"))
    clean = [r for r in rows if not r.get("primary_err")]
    ent_n = sum(1 for r in clean if r["primary_label"] == "entailment")
    print(f"  {prefix:35s} n={len(rows):4d}  truncated={trunc_n:3d}  entailment(of clean)={ent_n:3d}/{len(clean):3d}")

# --- 6. Named repro cases ---
print()
print("--- PRODUCTION call pattern (ChunkEntailmentScoreWithFallbackDocScopedReason -- per-SENTENCE")
print("    decomposition, real guards, real truncate-then-retry-on-Fallback: what the shipped code ACTUALLY sees) ---")
prod_zero = [r for r in d if r["prod_score"] == 0]
prod_nonzero = [r for r in d if r["prod_score"] > 0]
print(f"prod_score > 0 (would certify): {len(prod_nonzero)} ({100*len(prod_nonzero)/len(d):.1f}%)")
print(f"prod_score == 0 (refused): {len(prod_zero)} ({100*len(prod_zero)/len(d):.1f}%)")
prod_reasons = Counter(r["prod_zero_reason"] for r in prod_zero)
print(f"zero_reason distribution over the {len(prod_zero)} refused pairs: {dict(prod_reasons)}")
prod_used_fb = sum(1 for r in prod_zero if r["prod_used_fallback"])
print(f"of the refused pairs, used_fallback=true (primary truncated, retried narrow chunk): {prod_used_fb} "
      f"({100*prod_used_fb/len(prod_zero) if prod_zero else 0:.1f}%)")
non_ent_zero = [r for r in prod_zero if r["prod_zero_reason"] == "non-entailment"]
if non_ent_zero:
    pprobs = [r["prod_zero_prob"] for r in non_ent_zero]
    hard = sum(1 for p in pprobs if p < 0.01)
    print(f"of {len(non_ent_zero)} production non-entailment refusals: hard-zero (prob<0.01)={hard} "
          f"({100*hard/len(non_ent_zero):.1f}%), prob stats min={min(pprobs):.4f} "
          f"p50={statistics.median(pprobs):.4f} max={max(pprobs):.4f}")
print()
print("--- Does the SINGLE-CALL whole-premise truncation rate (raw probe, above) predict production's")
print("    behaviour, or does per-sentence decomposition mostly avoid it? ---")
raw_trunc_prod = [r for r in d if r.get("primary_truncated")]
prod_trunc_among_raw_trunc = sum(1 for r in raw_trunc_prod if r.get("prod_zero_reason") == "truncated-no-fallback"
                                  or r.get("prod_used_fallback"))
print(f"of {len(raw_trunc_prod)} pairs where the RAW single whole-premise call truncated, "
      f"{prod_trunc_among_raw_trunc} ({100*prod_trunc_among_raw_trunc/len(raw_trunc_prod) if raw_trunc_prod else 0:.1f}%) "
      f"also show truncation/fallback-retry in the REAL per-sentence production path")
print("-> a low percentage here means per-sentence decomposition genuinely avoids most of the raw-probe's")
print("   truncation by working on much shorter individual sentences, even over a long ParentText.")

print()
print("--- Named pinned repro cases ---")
for qid in ("eq-2", "eq-x4", "chatham-nuclear-cyber-2"):
    rows = [r for r in d if r["question_id"] == qid]
    if not rows:
        print(f"  {qid}: NOT FOUND in scored cohort")
        continue
    for r in rows:
        print(f"  {qid} chunk={r['chunk_id'][:12]}... primary_label={r['primary_label']} "
              f"primary_prob={r['primary_prob']:.4f} primary_err={r.get('primary_err','')!r} "
              f"primary_len={r['primary_len']} is_table={r['is_table']}")
        print(f"    PRODUCTION: score={r['prod_score']:.4f} used_fallback={r['prod_used_fallback']} "
              f"zero_reason={r.get('prod_zero_reason','')!r} zero_prob={r.get('prod_zero_prob',0):.4f}")

#!/bin/sh
# D-27 — strip the 10 rows in the frozen 24RETR-P21 Phase-2 training corpus that verbatim-overlap
# a frozen verifier-eval passage (24RETR-P25, gate G-RCD-a).
#
# STAGED, NOT RUN. `ops/24RETR-P21-evidence/` is frozen evidence -- guard-paths.sh mechanically
# blocks every conductor role, every mode, from writing there ("no session edits it, any role, any
# mode"). Only the operator, running outside any conductor session, can apply this. See
# ops/conductor/DECISIONS-PENDING.md D-27 for the full fork and ops/conductor/AWAITING-OPERATOR.md.
#
# The fix logic is Python (docs/05-REPO.md §2 zones Python to ingestion/ and the sandbox only —
# this .sh wrapper with the interpreter embedded inline is the same shape scripts/hooks/guard-bash.sh
# already uses to stay out of the product tree as a standalone .py file, per its own H12 note).
#
# Usage (operator, interactively, from repo root):
#   sh ops/conductor/prepared-diffs/D-27-strip-contaminated-rows.sh --apply
# Dry run (default, no write) prints what would change:
#   sh ops/conductor/prepared-diffs/D-27-strip-contaminated-rows.sh
#
# After applying: `CGO_ENABLED=1 go test -tags gate -v -run TestGRCD_a
# ./gates/retrieval-corpus-disjointness/` must go GREEN (0 overlaps); this script's own verification
# step (below) checks the same property before writing, using the identical symmetric-substring
# containment test CONTRACT.md §0 specifies, so a red gate after applying means this script's own
# check disagrees with the Go gate and neither should be trusted until reconciled.

APPLY_FLAG="$1"

python3 - "$APPLY_FLAG" <<'PYEOF'
import json
import sys

apply = (sys.argv[1] if len(sys.argv) > 1 else "") == "--apply"

TARGET = "ops/24RETR-P21-evidence/phase2-corpus-pairs-sample4000.txt"
EVAL_SET = "eval/goldset/verifier/cases.json"

# The 7 distinct chunk_id prefixes named in AUDIT-FINDINGS-2026-09-25-24RETR-P25.md's table
# (verif-crosssent-09 shares its chunk with verif-addedattr-04 -- 8 eval cases, 7 distinct chunks).
CONTAMINATED_CHUNK_PREFIXES = [
    "168ba748e7",  # verif-paraphrase-05
    "021ca2e1e6",  # verif-verbatim-07
    "0742b24fc0",  # verif-addedattr-04 AND verif-crosssent-09 (same chunk)
    "171cbb9493",  # verif-partial-01
    "0a496d049a",  # verif-redaction-04
    "06fa52964c",  # verif-circular-06
    "000e3bcec2",  # verif-circular-08
]


def overlaps(a, b):
    return a in b or b in a


with open(EVAL_SET) as f:
    cases = json.load(f)
passages = [c["passage"] for c in cases if c.get("passage")]

header_lines = []
rows = []
with open(TARGET) as f:
    for line in f:
        if line.startswith("ROW:"):
            rows.append((line, json.loads(line[4:].strip())))
        else:
            header_lines.append(line)

kept, dropped = [], []
for line, r in rows:
    if any(r["chunk_id"].startswith(p) for p in CONTAMINATED_CHUNK_PREFIXES):
        dropped.append((line, r))
    else:
        kept.append((line, r))

if len(dropped) != 10:
    print(f"REFUSING: expected exactly 10 contaminated rows, found {len(dropped)}. "
          f"Re-check CONTAMINATED_CHUNK_PREFIXES against a fresh audit before applying.",
          file=sys.stderr)
    sys.exit(1)

# Verify: after dropping, zero remaining premises overlap any eval passage (the exact
# symmetric-substring test gates/retrieval-corpus-disjointness/CONTRACT.md §0 specifies).
remaining_overlaps = [
    p for p in passages
    for _, r in kept
    if overlaps(p, r.get("premise", ""))
]
if remaining_overlaps:
    print(f"REFUSING: {len(remaining_overlaps)} overlap(s) would remain after this strip -- "
          f"the fix is incomplete. Not writing.", file=sys.stderr)
    sys.exit(1)

true_dropped = sum(1 for _, r in dropped if r.get("label") is True)
false_dropped = sum(1 for _, r in dropped if r.get("label") is False)
print(f"Dropping {len(dropped)} rows ({true_dropped} True, {false_dropped} False):")
for _, r in dropped:
    print(f"  {r['chunk_id'][:12]}... {r['doc_id']} label={r.get('label')}")
print(f"Rows: {len(rows)} -> {len(kept)}")
print("Post-strip disjointness check: 0 overlaps confirmed (matches G-RCD-a's own property).")

if not apply:
    print("\nDRY RUN -- no file written. Re-run with --apply to write.")
    sys.exit(0)

# Rebuild SUMMARY line's two counts to stay consistent with the stripped row set.
new_header = list(header_lines)
for i, line in enumerate(new_header):
    if line.startswith("SUMMARY:"):
        parts = line.rstrip("\n").split()
        out = []
        for tok in parts:
            if tok.startswith("accepted_positive="):
                n = int(tok.split("=")[1]) - true_dropped
                out.append(f"accepted_positive={n}")
            elif tok.startswith("perturb_negatives="):
                n = int(tok.split("=")[1]) - false_dropped
                out.append(f"perturb_negatives={n}")
            else:
                out.append(tok)
        new_header[i] = " ".join(out) + "\n"

with open(TARGET, "w") as f:
    f.writelines(new_header)
    for line, _ in kept:
        f.write(line)

print(f"\nWROTE {TARGET}. Now run:")
print("  CGO_ENABLED=1 go test -tags gate -v -run TestGRCD_a ./gates/retrieval-corpus-disjointness/")
print("to confirm G-RCD-a is green, then hand back to the loop for the reviewer's mutant pass.")
PYEOF

#!/usr/bin/env sh
# MUTANT (g-inc-silent-skip) — CONTRACT.md "Owed at acceptance": re-introduce today's HEAD behaviour —
# a subdirectory encountered during enumeration is `continue`d with ZERO record, no content check, no
# IngestError — exactly the defect 24INGEST-P7 names (docs/04 #14, "silent loss reported as success").
# PREDICTED EFFECT: G-INC-a and G-INC-b go RED (ingest_dir no longer refuses on notes/nested.txt; the
# refusal message check in G-INC-b has nothing to check because nothing refuses). G-INC-c/G-INC-d stay
# GREEN (an empty/dotfile-only subdirectory already succeeded before this fix existed, and still does —
# this mutant does not change their outcome, proving it is the narrow regression this unit guards, not
# a coincidence of some other check).
set -eu

f="ingestion/ingest.py"
[ -f "${f}" ] || { echo "g-inc-silent-skip: ${f} missing" >&2; exit 1; }

python3 - "${f}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path) as fh:
    text = fh.read()

before = (
    "        if os.path.isdir(full):\n"
    "            # 24INGEST-P7: a tree walk is a separate, larger unit (its own doc_id/locator scheme) — this\n"
    "            # function enumerates one level only (docs/02 L2.4's flat-corpus contract). A subdirectory\n"
    "            # holding real content would otherwise vanish with no record (docs/04 #14, measured\n"
    "            # 2026-09-10: a 69-document corpus organised in subfolders silently ingested as 2 top-level\n"
    "            # PDFs). Refuse, naming the offending subdirectory, unless it holds nothing but noise — the\n"
    "            # same dotfile shape 24INGEST-P4 already treats as inert one level up.\n"
    "            nested = [e for e in sorted(os.listdir(full)) if not e.startswith(\".\")]\n"
    "            if nested:\n"
    "                raise IngestError(\n"
    "                    f\"corpus dir '{corpus_dir}' contains subdirectory '{n}' with {len(nested)} \"\n"
    "                    f\"entr{'y' if len(nested) == 1 else 'ies'} (e.g. '{nested[0]}') — ingest_dir does not \"\n"
    "                    f\"walk subdirectories and refuses rather than silently dropping them. Flatten the \"\n"
    "                    f\"corpus (move its contents to the top level) and re-provision.\"\n"
    "                )\n"
    "            continue\n"
)
after = (
    "        if os.path.isdir(full):\n"
    "            continue  # MUTANT g-inc-silent-skip: silently drop the subdirectory, no content check, no raise\n"
)
n = text.count(before)
if n != 1:
    sys.stderr.write(
        "g-inc-silent-skip: expected anchor exactly once in " + path + "; found " + str(n) + " — ROTTED\n"
    )
    sys.exit(1)
text = text.replace(before, after, 1)
with open(path, "w") as fh:
    fh.write(text)
PYEOF

grep -qF 'MUTANT g-inc-silent-skip' "${f}" || { echo "g-inc-silent-skip: marker absent" >&2; exit 1; }
if ! compileout=$(python3 -m py_compile "${f}" 2>&1); then
    echo "g-inc-silent-skip: the mutated file DOES NOT COMPILE" >&2
    echo "${compileout}" >&2
    exit 1
fi
echo "g-inc-silent-skip: applied and compiles"

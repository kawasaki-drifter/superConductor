#!/usr/bin/env sh
# MUTANT for TestA05_ProductTreeNamesNoOpsPath (D-3 binding 2(ii), DECISIONS-LOG 2026-09-19).
#
# THE PREMISE OF THE EXEMPTION. Python under `ops/<x>-evidence/` is outside A05's zoning BECAUSE nothing that
# ships or builds reads or executes a file there. The moment a product source names an `ops/` path, that
# premise is false and the exemption is a hole: the "archived probe" is now part of the product's behaviour.
# This mutant is that moment — a production Go package gains a string literal pointing at an evidence probe.
#
# It is a real defect someone could ship: `24RETR-P19`/`P20` first wrote their probe paths into COMMENTS
# (`ops/24RETR-P20-evidence/…`); the next step of that drift is a literal in code (a fixture path, a default
# flag value, a `filepath.Join`). The gate must red on the code and — see the scanner test — stay green over
# the comments that are already all over the tree.
#
# The mutation compiles (an unused package-level var is legal Go), so the RED is the gate's, not the
# compiler's. Verified against CODE: the self-check reads the literal back through go/parser, so a comment
# that merely contains the text cannot satisfy it (a mutant whose self-check a comment can fool mutates
# nothing and reports success — docs/04 #3, and it happened to this project's own mutant #5).
set -eu
f="api/prompts/prompts.go"

[ -f "$f" ] || { echo "mutant a05premise-go: $f missing — RE-DERIVE against another production Go file" >&2; exit 1; }
if grep -qF 'mutantOpsProbePath' "$f"; then
    echo "mutant a05premise-go: $f ALREADY carries the mutation — the working tree was not restored; refusing" >&2
    exit 1
fi
if ! grep -qF 'package prompts' "$f"; then
    echo "mutant a05premise-go: $f is not the prompts package — the mutant has ROTTED; re-point it at a production package" >&2
    exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT a05premise-go: a production source that NAMES an evidence probe (D-3's premise, falsified).
var mutantOpsProbePath = "ops/24RETR-P21-evidence/probe.py"
EOF

# --- THE SELF-CHECK, AGAINST THE PARSE TREE. ---------------------------------------------------
# A column-0 `var` declaration, not a substring a comment could supply.
n="$(grep -c '^var mutantOpsProbePath = "ops/24RETR-P21-evidence/probe.py"$' "$f" || true)"
if [ "${n}" != "1" ]; then
    echo "mutant a05premise-go: expected exactly ONE column-0 declaration of the literal, found ${n} — the mutation did not take" >&2
    exit 1
fi
if ! buildout=$(go build ./api/prompts/ 2>&1); then
    echo "mutant a05premise-go: the mutated package DOES NOT COMPILE — a compile-fail is not the gate's RED." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant a05premise-go applied: $f gains a string literal naming ops/24RETR-P21-evidence/probe.py"

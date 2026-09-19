#!/usr/bin/env sh
# MUTANT for TestA05_ProductTreeNamesNoOpsPath (D-3 binding 2(ii) + the ruling's "no product OR BUILD path"),
# the BUILD-PATH half.
#
# D-3's premise is not only "the shipped binary never reads ops/" — its grounds say "no product or build path
# reads or executes a file under ops/*-evidence/", and `justfile` is the build's front door. A recipe that
# runs `python3 ops/24RETR-P21-evidence/…` makes the archived probe a build step, which falsifies the
# premise exactly as a Go literal would. Measured zero `ops/` in the justfile on 2026-09-19.
#
# Verified against the recipe's own text at column 4 (a recipe body line), not a full-line `#` comment —
# the gate strips those, so a mutant a comment could satisfy would be certifying nothing.
set -eu
f="justfile"

[ -f "$f" ] || { echo "mutant a05premise-justfile: $f missing" >&2; exit 1; }
if grep -qF 'a05-mutant-recipe' "$f"; then
    echo "mutant a05premise-justfile: $f ALREADY carries the mutation — the working tree was not restored; refusing" >&2
    exit 1
fi

cat >> "$f" <<'EOF'

a05-mutant-recipe:
    python3 ops/24RETR-P21-evidence/probe.py
EOF

n="$(grep -c '^    python3 ops/24RETR-P21-evidence/probe.py$' "$f" || true)"
if [ "${n}" != "1" ]; then
    echo "mutant a05premise-justfile: expected exactly ONE recipe body line naming the probe, found ${n} — the mutation did not take" >&2
    exit 1
fi
echo "mutant a05premise-justfile applied: $f gains a recipe that runs ops/24RETR-P21-evidence/probe.py"

#!/usr/bin/env sh
# MUTANT for TestA05_ProductTreeNamesNoOpsPath (D-3 binding 2(ii), DECISIONS-LOG 2026-09-19) — the SWIFT half.
#
# Binding 2(ii) names "Go/Swift source in the product tree". The Go mutant proves the scan reaches Go; this
# proves it reaches the app target, whose sources already carry a dozen COMMENTS naming `ops/…` notes
# (`superConductor/App.swift`, `Answer.swift`, `AskClient.swift`) — so a scanner that regexes for `ops/` reds
# on the tree as it stands, and one that skips Swift never sees this. The mutation is a string LITERAL
# (code), appended to an existing product file; the gate must red on it and stay green over those comments.
#
# Verified against CODE: the self-check anchors the declaration at column 0 where a comment cannot satisfy it.
set -eu
f="superConductor/Wire.swift"

[ -f "$f" ] || { echo "mutant a05premise-swift: $f missing — RE-DERIVE against another product Swift file" >&2; exit 1; }
if grep -qF 'mutantOpsProbePath' "$f"; then
    echo "mutant a05premise-swift: $f ALREADY carries the mutation — the working tree was not restored; refusing" >&2
    exit 1
fi

cat >> "$f" <<'EOF'

// MUTANT a05premise-swift: an app source that NAMES an evidence probe (D-3's premise, falsified).
let mutantOpsProbePath = "ops/24RETR-P21-evidence/probe.py"
EOF

n="$(grep -c '^let mutantOpsProbePath = "ops/24RETR-P21-evidence/probe.py"$' "$f" || true)"
if [ "${n}" != "1" ]; then
    echo "mutant a05premise-swift: expected exactly ONE column-0 declaration of the literal, found ${n} — the mutation did not take" >&2
    exit 1
fi
echo "mutant a05premise-swift applied: $f gains a string literal naming ops/24RETR-P21-evidence/probe.py"

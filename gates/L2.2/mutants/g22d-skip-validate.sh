#!/bin/sh
# g22d — Append stops validating.
#
# The store is where envelope.Validate() is enforced on the way in. A store that accepts an
# envelope with no provenance class has silently created something citable as anything (docs/00
# §3: classes never launder). This deletes the Validate-and-refuse guard, so the zero-value
# Envelope is appended without complaint. Run from the repo root.
set -eu
f=services/knowledge/store.go

if ! grep -qF 'if err := e.Validate(); err != nil {' "$f"; then
	echo "g22d-skip-validate: target validate-guard not found in $f" >&2
	exit 1
fi

perl -0777 -i -pe 's/\tif err := e\.Validate\(\); err != nil \{\n\t\treturn fmt\.Errorf\("knowledge: refusing invalid envelope: %w", err\)\n\t\}\n//' "$f"

# Verify against CODE, not the comment: line 130's doc comment mentions "envelope.Validate()",
# whose substring "e.Validate()" would fool a bare grep -F (the exact comment-fooling antipattern).
# The guard STATEMENT is unambiguous code and only appears once.
if grep -qF 'if err := e.Validate(); err != nil {' "$f"; then
	echo "g22d-skip-validate: mutation did not apply — the validate-guard is still present in $f" >&2
	exit 1
fi

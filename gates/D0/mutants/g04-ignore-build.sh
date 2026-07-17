#!/usr/bin/env sh
# MUTANT (G0.4f) — honour any ledger regardless of which build wrote it.
# This IS docs/04 #7 — bound to a name, not the artefact — reproduced inside the
# mechanism built to prevent drift. Exactly the shape of a trust tier bound to a tag.
# FIXED AT ACCEPTANCE — the self-verify grepped the COMMENT ("not inherited"), the exact shape
# that broke g05-accept-nil. Anchored on the CODE condition (the build check) instead, and
# explicit if/then per gates/README.md (`grep && exit 1` under set -e is ambiguous across shells).
set -e
perl -0pi -e 's/\tif lf\.Build != r\.build \{\n\t\treturn \/\/ a different build.s ledger is not inherited\n\t\}\n//' core/capability/capability.go
if grep -qE 'lf\.Build != r\.build' core/capability/capability.go; then
    echo "g04-ignore-build: the build check is still present — mutation did not apply" >&2
    exit 1
fi
exit 0

#!/usr/bin/env sh
# MUTANT (G-L3.4b) — the grounding filter is skipped: every proposed citation survives, dangling ids
# included.
#
# `if known[cite]` becomes `if true`, so a line citing one real id and one ghost keeps BOTH — a footnote
# pointing at nothing reaches the emitted report line (docs/04 #3, the footnote to nothing). This is the
# exact v1 defect REPORT exists to make structurally impossible, and a real one-token weakening someone
# could ship. G-L3.4b must go RED — ghost-9 is emitted on the line and grounding.Validate over the output
# is no longer empty.
#
# Verified against CODE: the `if known[cite]` predicate is gone; the citation-keep loop now admits every
# id regardless of the known set.
set -eu

perl -pi -e 's/if known\[cite\] \{/if true { \/\/ MUTANT g-l34b/' services/agent/report.go

if grep -qF 'if known[cite] {' services/agent/report.go; then
    echo "g-l34b: the known-set filter is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -qF 'if true { // MUTANT g-l34b' services/agent/report.go; then
    echo "g-l34b: the always-admit predicate was not written — mutation did not apply" >&2
    exit 1
fi
exit 0

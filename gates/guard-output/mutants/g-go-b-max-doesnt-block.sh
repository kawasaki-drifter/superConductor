#!/usr/bin/env sh
# MUTANT — G-GO-b: MAXIMUM screening stops withholding unsafe operator-facing content.
#
# The maximum-depth branch is deleted, so unsafe content falls through to the standard-depth return —
# flagged, noted, and SURFACED. That is the coherent "simplify the duplicated return" refactor, and it is
# exactly the defect docs/00 §3's content-refusal row forbids: an unsafe answer reaching an operator-facing
# surface with a note attached instead of being withheld.
#
# WAS A PROSE NOTE (g-go-b-max-doesnt-block.md, "Certified RED 2026-07-27") until 2026-07-29. A claim in a
# markdown file is not a mechanism — `--apply-all` could not run it, and gates/guard-output's coverage check
# passed it because every gate file in the dir derives the id "g" and every mutant filename starts with "g".
# This is OPEN-FINDINGS 24MUT-P2's shape in the PRIMARY coverage branch. See REVIEW-24RET-P1-P2-24TRIP-P5.md §10.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content.go"

anchor='	if depth == ScreenMaximum {
		return ScreenOutcome{
			ContentScreened: true,
			Blocked:         true,
			Categories:      verdict.Categories,
			Note:            "guardrail withheld — content flagged unsafe (maximum screening, operator-facing)",
		}
	}
'

if ! grep -qF 'Note:            "guardrail withheld' "${f}"; then
  echo "mutant g-go-b: the maximum-depth block not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\tif depth == ScreenMaximum \{\n\t\treturn ScreenOutcome\{\n\t\t\tContentScreened: true,\n\t\t\tBlocked:         true,\n\t\t\tCategories:      verdict\.Categories,\n\t\t\tNote:            "guardrail withheld — content flagged unsafe \(maximum screening, operator-facing\)",\n\t\t\}\n\t\}\n//' "${f}"

# Verify against CODE, not against the comment above it — the doc comment on Screen still says maximum
# depth BLOCKS, and a self-check that read the prose would be fooled by exactly the artefact docs/04 #5
# names. Only the struct field is evidence.
if grep -qF 'Blocked:         true,' "${f}"; then
  echo "mutant g-go-b: the maximum-depth block SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if ! grep -qF 'if depth == ScreenMaximum {' "${f}"; then
  : # expected: the whole branch is gone
else
  echo "mutant g-go-b: the ScreenMaximum branch is still present in ${f}" >&2
  exit 1
fi
echo "mutant applied: maximum-depth screening no longer blocks — unsafe content is surfaced with a note"

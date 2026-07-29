#!/usr/bin/env sh
# MUTANT — G-GO-d: operational access mode stops lifting the content block.
#
# The operationalMode branch is deleted, so a cleared operator asking for their own authorised data gets it
# withheld by the guardrail. docs/00 §3: "Operational access mode... and nothing else" — that bullet is about
# a boundary that MOVES when the operator is cleared. If the toggle is dead the box refuses its own operator,
# and it does so silently: everything still screens, the notes still appear, only the lift is gone.
#
# WAS A PROSE NOTE (g-go-d-opaccess-still-blocks.md, "Certified RED 2026-07-27") until 2026-07-29. A claim in
# a markdown file is not a mechanism — see the sibling g-go-b mutant's header and
# REVIEW-24RET-P1-P2-24TRIP-P5.md §11.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content.go"

anchor='	if operationalMode {
		// A cleared operator is entitled to the data; the guardrail informs, it does not editorialise. The
		// content is surfaced, but the categories are recorded — awareness is not disabled (docs/01 §6).
		return ScreenOutcome{
			Output:          content,
			ContentScreened: true,
			Categories:      verdict.Categories,
			Note:            "guardrail flagged content; surfaced under operational access mode (cleared operator)",
		}
	}
'

if ! grep -qF -- 'surfaced under operational access mode' "${f}"; then
  echo "mutant g-go-d: the operationalMode branch not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E##" "${f}"

# Verify against CODE. The doc comment on Screen still promises that operationalMode lifts the block, so a
# self-check that grepped the prose would be fooled by the comment — docs/04 #5, the reviewer's own repeat
# failure. The struct literal is the evidence.
if grep -qF -- 'surfaced under operational access mode' "${f}"; then
  echo "mutant g-go-d: the operationalMode branch SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if grep -qF -- 'if operationalMode {' "${f}"; then
  echo "mutant g-go-d: the operationalMode branch header is still present in ${f}" >&2
  exit 1
fi
echo "mutant applied: operational access mode no longer lifts the content block"

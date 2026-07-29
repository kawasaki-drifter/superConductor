#!/usr/bin/env sh
# MUTANT — G-GO-wire-b: the guard's block never reaches the WIRE.
#
# `screenAndMaybeBlock` still screens, still emits the `screened` event, and returns FALSE — one word — so
# the caller treats a blocked answer as passed and streams the terminal `result` anyway. The guardrail is
# intact and correct, its own unit gates stay green, and the unsafe T3 operator-facing answer goes out.
#
# That gap between "the screen says block" and "the wire withholds" is why a wire gate exists at all, and it
# is invisible to every gate that stops at Screen()'s return value. A one-word regression that leaves the
# whole content-refusal layer looking healthy is exactly the shape docs/04 catalogues.
#
# WAS A PROSE NOTE (g-go-wire-b-no-withhold.md, "Certified RED 2026-07-27") until 2026-07-29 — see the
# sibling g-go-b mutant's header and REVIEW-24RET-P1-P2-24TRIP-P5.md §10.
#
# Anchor and check both go through the ENVIRONMENT, not through shell interpolation into a perl -e string:
# the first draft of this mutant mutated correctly and then FAILED its own self-check, because the check
# grepped for a literal leading indent that the heredoc did not preserve. A mutant whose verification is
# more fragile than its mutation reports "misread the source" about code it read perfectly well.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/verbs.go"

ANCHOR='			"screening":  depth.String(),
		})
		return true
	}
	return false
}'
NEVER='			"screening":  depth.String(),
		})
		return false
	}
	return false
}'
export ANCHOR NEVER

has() { perl -0ne 'exit(index($_, $ENV{'"$1"'}) >= 0 ? 0 : 1)' "${f}"; }

if ! has ANCHOR; then
  echo "mutant g-go-wire-b: screenAndMaybeBlock's withhold block not found in ${f} — misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\Q$ENV{ANCHOR}\E/$ENV{NEVER}/' "${f}"

# Verify against CODE, both directions: the withhold is gone AND the observation survives. If the mutation
# had deleted the `screened` event instead, the gate would red for the wrong reason and certify nothing
# about withholding.
if has ANCHOR; then
  echo "mutant g-go-wire-b: the withhold return SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if ! has NEVER; then
  echo "mutant g-go-wire-b: the flipped return is NOT in ${f} after the edit" >&2
  exit 1
fi
if ! grep -qF -- 'sw.event("screened"' "${f}"; then
  echo "mutant g-go-wire-b: the screened event was removed — wrong mutation" >&2
  exit 1
fi
echo "mutant applied: screenAndMaybeBlock never withholds — a blocked answer still streams its result"

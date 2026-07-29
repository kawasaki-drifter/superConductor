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
# sibling g-go-b mutant's header.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/cmd/scd/verbs.go"

anchor='			"screening":  depth.String(),
		})
		return true
	}
	return false
}'
never='			"screening":  depth.String(),
		})
		return false
	}
	return false
}'

if ! grep -qF -- 'outcome := e.guard.Screen(context.Background(), text, depth, op)' "${f}"; then
  echo "mutant g-go-wire-b: screenAndMaybeBlock not found in ${f} — the mutant misread the source" >&2
  exit 1
fi
before="$(grep -c '		return true' "${f}")"

perl -0pi -e "s#\Q${anchor}\E#${never}#" "${f}"

after="$(grep -c '		return true' "${f}")"
if [ "${after}" -ne "$((before - 1))" ]; then
  echo "mutant g-go-wire-b: the withhold return was NOT flipped in ${f} (${before} -> ${after})" >&2
  exit 1
fi
# ...and specifically the one in screenAndMaybeBlock: the `screened` event must still be emitted, or the
# mutation deleted the observation instead of the withholding, and the gate would red for the wrong reason.
if ! grep -qF -- 'sw.event("screened"' "${f}"; then
  echo "mutant g-go-wire-b: the screened event was removed — wrong mutation" >&2
  exit 1
fi
echo "mutant applied: screenAndMaybeBlock never withholds — a blocked answer still streams its result"

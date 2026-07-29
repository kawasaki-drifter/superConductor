#!/usr/bin/env sh
# MUTANT — G-GO-f: a DEAD guard model bricks the box instead of degrading visibly.
#
# The guard-unavailable return is switched from "pass unscreened, flag Degraded, signal the supervisor" to
# "Blocked: true" — the coherent fail-closed instinct, and the one docs/01 §6 rules against: fail-open on
# AVAILABILITY, fail-loud on AWARENESS. A guardrail that blocks when its own model dies takes the whole
# appliance down with it, and the operator sees a content refusal rather than a broken guard.
#
# Only the !Alive return is mutated; the Classify-error twin below it is left intact, so what reds is
# specifically the path G-GO-f drives (fakeGuard up=false).
#
# WAS A PROSE NOTE until 2026-07-29 — see the sibling g-go-b mutant's header.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content.go"

anchor='		return ScreenOutcome{Output: content, ContentScreened: false, Degraded: true, Note: "guardrail offline — outputs unscreened"}
	}

	verdict, err := g.model.Classify(ctx, content)'
bricked='		return ScreenOutcome{ContentScreened: false, Degraded: true, Blocked: true, Note: "guardrail offline — outputs unscreened"}
	}

	verdict, err := g.model.Classify(ctx, content)'

if ! grep -qF -- 'verdict, err := g.model.Classify(ctx, content)' "${f}"; then
  echo "mutant g-go-f: the guard-unavailable return not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e "s#\Q${anchor}\E#${bricked}#" "${f}"

if ! grep -qF -- 'Degraded: true, Blocked: true' "${f}"; then
  echo "mutant g-go-f: the dead-guard return was NOT switched to Blocked in ${f}" >&2
  exit 1
fi
# ...and only ONE of the two twins moved, or the mutation is wider than the gate it certifies.
n="$(grep -c 'Degraded: true, Blocked: true' "${f}")"
if [ "${n}" -ne 1 ]; then
  echo "mutant g-go-f: ${n} returns were bricked, expected exactly 1 (the !Alive path)" >&2
  exit 1
fi
echo "mutant applied: a dead guard model now BLOCKS — the box bricks silently instead of degrading visibly"

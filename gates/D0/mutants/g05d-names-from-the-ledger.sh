#!/usr/bin/env sh
# MUTANT (G0.5d) — Names() is read off the exercised LEDGER instead of the registration map.
#
# The second catalogue, built by hand, one field away. It is a plausible edit for a plausible reason:
# Status() already unions caps and the ledger (so a build that ran a capability reports it after a
# restart, before re-registration), and making Names() "consistent with Status" is a one-line change
# that reads like tidying. It is the defect G0.5d is worded against — "any divergence is a second
# catalogue, and a second catalogue drifts" — and it is docs/04 #15 in the smallest possible form:
# the advertised list stops deriving from the thing that can actually serve.
#
# Both of G0.5d's halves bite it. The count half reds immediately (two registered, zero advertised),
# and on a machine whose ledger is non-empty the phantom half reds instead: a name carried by the
# ledger is advertised by Names() and cannot be Invoke()d, because Invoke resolves against caps.
#
# Verified against CODE: the anchor is the whole four-line body of Names(). `for n := range r.caps {`
# alone occurs twice in this file (Names and Status), so a single-line anchor would be ambiguous and
# could silently mutate the wrong function.
set -eu

if ! perl -0ne 'exit(/\tout := make\(\[\]string, 0, len\(r\.caps\)\)\n\tfor n := range r\.caps \{\n\t\tout = append\(out, n\)\n\t\}\n/ ? 0 : 1)' core/capability/capability.go; then
    echo "g05d-names-from-the-ledger: the Names() body does not match the recorded shape in" >&2
    echo "                            core/capability/capability.go — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's#\tout := make\(\[\]string, 0, len\(r\.caps\)\)\n\tfor n := range r\.caps \{\n\t\tout = append\(out, n\)\n\t\}\n#\tout := make([]string, 0, len(r.exercised))\n\tfor n := range r.exercised {\n\t\tout = append(out, n)\n\t}\n#' core/capability/capability.go

if ! perl -0ne 'exit(/\tout := make\(\[\]string, 0, len\(r\.exercised\)\)\n\tfor n := range r\.exercised \{/ ? 0 : 1)' core/capability/capability.go; then
    echo "g05d-names-from-the-ledger: Names() still derives from the registration map — mutation did not apply" >&2
    exit 1
fi
exit 0

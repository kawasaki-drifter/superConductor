#!/usr/bin/env sh
# MUTANT (G0.4b) — a capability that RAN AND SUCCEEDED still reports never-fired.
#
# `Invoke` stops recording the success. Every other assertion in G0.4 survives it: the cold start is
# still never-fired (G0.4a), a failed run is still not exercised (G0.4c), an unregistered name is
# still absent (G0.4e). The ledger simply never advances, so /v1/status reports a build in which
# nothing has ever run — and it reports it with total confidence, forever.
#
# This is the pessimistic direction, which is why it is shippable: a status that under-claims looks
# safe, and "never-fired" is the honest-looking answer. It is exactly as much of a lie as
# over-claiming, and it is the lie that makes the whole ledger inert — docs/04 #15's mechanism
# reduced to a constant. G0.4b is the ONLY gate that observes the transition itself.
#
# Verified against CODE: the call site is matched, and the check is that no `r.markExercised(name)`
# call remains anywhere in the file (the method's own declaration reads `func (r *Registry)
# markExercised(name string)` and is deliberately not matched by this anchor, so it stays and the
# package still compiles — which is what makes this a silent behaviour change rather than a build
# break).
set -eu

before="$(grep -c 'r\.markExercised(name)' core/capability/capability.go)"
if [ "${before}" -ne 1 ]; then
    echo "g04b-success-never-records: expected exactly 1 'r.markExercised(name)' call site in" >&2
    echo "                            core/capability/capability.go, found ${before}. Invoke has been" >&2
    echo "                            reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's#\n\tr\.markExercised\(name\)##' core/capability/capability.go

if grep -q 'r\.markExercised(name)' core/capability/capability.go; then
    echo "g04b-success-never-records: the record call survived — mutation did not apply" >&2
    exit 1
fi
exit 0

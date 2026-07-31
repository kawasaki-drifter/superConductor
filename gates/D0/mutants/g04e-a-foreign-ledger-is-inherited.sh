#!/usr/bin/env sh
# MUTANT (G0.4e) — `Registry.load()` stops checking the build identity, so a ledger written by a DIFFERENT
# build is inherited whole and its names appear in `Status()`.
#
# docs/04 #7 — "bound to a name, not the artefact" — reproduced in the mechanism `docs/01` §2.3 built to
# prevent exactly that. The ledger is keyed by (build identity, name); delete the key's first component and
# a rebuilt handler under a reused name inherits a stale `exercised`, and a name this build never had at
# all appears as a capability it has run.
#
# A REAL BUG SOMEONE COULD SHIP, and it reads like dead code: `load()`'s own header already promises that
# any failure "leaves the exercised set empty", the JSON parse succeeded, and the remaining early return
# looks like a leftover guard against a case the parse has already handled. It is the whole of the artefact
# binding.
#
# WHY THIS SITE AND NOT `Status()` ITSELF, recorded because it is the finding that produced this mutant:
# `Status()` keys its map from `r.caps` and `r.exercised` and nothing else, so no mutation of it can
# introduce a name the process was never given. G0.4e's original single assertion — a never-mentioned key
# is absent — is a property of a Go map rather than of this implementation, and is uncertifiable by
# construction. The ledger load is the ONE route by which this code can over-report a name, so it is the
# only place a mutant of this property can live. See REVIEW-r19-accept.md §6.
#
# ATTRIBUTION, stated rather than assumed: this also reddens G0.4f, which asserts the same binding from the
# other side (a registered name must not inherit a foreign `exercised`). That is correct and expected — a
# mutant certifies the gates it REDDENS (24MUT-P11), and naming one of two under-claims, which is the
# honest direction. G0.4f keeps its own mutant.
#
# Verified against CODE (core/capability/capability.go, load()): exactly one occurrence, and it is the only
# comparison of the ledger's build to this one anywhere in the package.
set -eu

OLD='	if lf.Build != r.build {
		return // a different build'"'"'s ledger is not inherited
	}'
NEW='	// MUTANT g04e-a-foreign-ledger-is-inherited (the build identity check is gone)'
export OLD NEW

before="$(grep -cF 'if lf.Build != r.build {' core/capability/capability.go)"
if [ "${before}" -ne 1 ]; then
    echo "g04e-a-foreign-ledger-is-inherited: expected exactly 1 build-identity check in" >&2
    echo "                                    core/capability/capability.go, found ${before}." >&2
    echo "                                    load() has been reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 'BEGIN{$o=$ENV{OLD};$n=$ENV{NEW}} s/\Q$o\E/$n/' core/capability/capability.go

if grep -qF 'if lf.Build != r.build {' core/capability/capability.go; then
    echo "g04e-a-foreign-ledger-is-inherited: the build check survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -qF 'MUTANT g04e-a-foreign-ledger-is-inherited' core/capability/capability.go; then
    echo "g04e-a-foreign-ledger-is-inherited: the replacement is not present — did not apply." >&2
    exit 1
fi
if ! go build ./core/capability/ >/dev/null 2>&1; then
    echo "g04e-a-foreign-ledger-is-inherited: the mutated package does not compile — a gate that cannot" >&2
    echo "                                    build is red for the wrong reason and certifies nothing." >&2
    exit 1
fi
exit 0

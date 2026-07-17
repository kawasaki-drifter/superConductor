#!/usr/bin/env sh
# MUTANT (G2.1a) — a core package reaches INSIDE Domain.
#
# This is docs/04 #10 reproduced exactly: the previous build's equivalent check measured
# IMPORTS while the coupling was stringly-typed — a core package that re-implemented the pack's
# contract as a local struct (NO import of envelope) and read inside the map. A green import
# check certified the regression. G2.1a observes the READ, so this must make it RED.
#
# The mutation adds precisely that shape to a core package: a local Domain-shaped struct with
# no envelope import, and a read of p.Domain["tak"]. It is a real, compiling, shippable defect
# — the exact way a developer "just grabs the TAK type out of Domain" in the core.
#
# Verified against CODE, not the comment: grep for the read line, explicit if/then (a bare
# `grep && exit 1` under set -e is ambiguous across shells).
set -eu

cat >> core/capability/capability.go <<'GO'

// --- injected by mutant g21a-core-reads-domain (docs/04 #10) ---
type domainProbe struct{ Domain map[string][]byte }

func peekTAK(p domainProbe) []byte { return p.Domain["tak"] }
GO

if ! grep -qE 'p\.Domain\["tak"\]' core/capability/capability.go; then
    echo "g21a: the Domain read was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0

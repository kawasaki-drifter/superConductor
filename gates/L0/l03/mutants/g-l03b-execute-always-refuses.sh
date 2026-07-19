#!/usr/bin/env sh
# MUTANT (G-L03b, the other half) — Execute refuses EVERYTHING, even an allow-listed id.
#
# G-L03a (refuse a non-allow-listed id) is passed vacuously by a broker that refuses every id — the
# guard that never permits looks identical to the one that guards correctly (docs/03 §4, "both
# halves, always"; the "reports VACUOUS over everything" twin). This mutant IS that broker: the
# allow-list condition is forced always-true, so even `restart` — genuinely present in the map AND
# on the allow-list — is refused and its action never fires. A broker that heals nothing guards
# nothing useful. G-L03b must go RED, which is what makes G-L03a's refusal mean something rather
# than being true by universal refusal.
#
# `id` stays referenced, so this compiles. Verified against CODE, explicit if/then.
set -eu

perl -0pi -e 's/\tif !b\.allow\[id\] \{/\tif true || !b.allow[id] { \/\/ MUTANT: refuse everything/' core/repair-broker/broker.go

if ! grep -qF 'if true || !b.allow[id] { // MUTANT: refuse everything' core/repair-broker/broker.go; then
    echo "g-l03b: the allow-list check was not forced always-refuse — mutation did not apply" >&2
    exit 1
fi
exit 0

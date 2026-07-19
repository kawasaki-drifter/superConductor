#!/usr/bin/env sh
# MUTANT (G-L03a) — the allow-list check is neutered: a map-present, non-allow-listed id runs.
#
# THE v1 defect (docs/04 #9): the allow-list guarded nothing for nine days live. Here the guard's
# condition is short-circuited to false — the one-line "temporarily disable the check" a dev
# ships — so a dangerous playbook that is PRESENT in the map (capability) but absent from the
# allow-list (permission) is no longer refused: Execute falls through to the map lookup, finds it,
# and RUNS it. The refusal is observed as an EFFECT — the gate reads that the dangerous action
# fired — not merely as a returned error (docs/04 #14). G-L03a must go RED.
#
# `id` stays referenced, so this compiles — a real, shippable regression. Verified against CODE,
# explicit if/then.
set -eu

perl -0pi -e 's/\tif !b\.allow\[id\] \{/\tif false && !b.allow[id] { \/\/ MUTANT: allow-list check neutered/' core/repair-broker/broker.go

if ! grep -qF 'if false && !b.allow[id] { // MUTANT: allow-list check neutered' core/repair-broker/broker.go; then
    echo "g-l03a: the allow-list check was not neutered — mutation did not apply" >&2
    exit 1
fi
exit 0

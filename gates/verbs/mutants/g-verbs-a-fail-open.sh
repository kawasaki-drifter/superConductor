#!/usr/bin/env sh
# MUTANT (G-VERBS-a) — the WRITE surface FAILS AUTH OPEN. The six POST routes are re-mounted on
# `s.withWireVersion` (stamps X-Wire-Version, NO token check) instead of `s.product` (version +
# per-run token). This is the "split-brain fail-open on the write surface" the CONTRACT names: the
# reads stay authenticated (G-WIRE-a unaffected) while the verbs — the MOST sensitive surface, the
# ones that invoke the model and mutate state — answer with no token. A verb-specific fail-open, so
# it isolates G-VERBS-a from G-WIRE-a rather than shadowing it.
#
# `s.withWireVersion` takes the same http.HandlerFunc, so the binary STILL BUILDS, BOOTS and SERVES —
# the gate must catch the fail-open by observing the wire, not by the build breaking (a build break
# reddens every gate and proves nothing about G-VERBS-a).
#
# RE-AUTHORED 2026-07-28 (reviewer, at the gates/retraction acceptance). The original targeted
# `s.product(s.handleVerbNotBuilt)` — the Phase-2 placeholder mount, DELETED at 8ca1664 when Phase 4
# wired the real provision handlers. From that commit the mutation silently stopped applying, and
# because nothing re-ran `--apply-all gates/verbs`, G-VERBS-a's fail-OPEN direction sat uncertified
# for the whole interval while the unit still read as accepted. This is 24L24's "a reshaped producer
# ROTS its gates" one level down: it rots their MUTANTS too, and a rotted mutant is silent — it fails
# only when someone re-runs it. The six handlers are now named literally, from the gate's own
# postRoutes table, and each is asserted present BEFORE substitution, so the next reshape fails loudly
# on the exact route it renamed instead of quietly matching nothing.
set -eu

# Exactly the six routes gates/verbs/g_verbs_test.go's postRoutes declares. Substituted one at a time:
# a blanket s/product/withWireVersion/ would also unmount the READ and operator surfaces, redden
# G-WIRE-a and G-OP-* as collateral, and prove nothing about this gate.
handlers="handleAsk handleReport handleCompute handleProvisionIngest handleProvisionRefresh handleProvisionDark"

for h in ${handlers}; do
  if ! grep -qF "s.product(s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: mutation did not apply — no s.product(s.${h}) mount in cmd/scd/main.go" >&2
    echo "                     the route table was reshaped; re-author this mutant against it" >&2
    exit 1
  fi
  perl -pi -e "s{s\\.product\\(s\\.${h}\\)}{s.withWireVersion(s.${h})}" cmd/scd/main.go
done

# Verify against CODE (comments are not evidence): every verb mount now bypasses the token check...
for h in ${handlers}; do
  if ! grep -qF "s.withWireVersion(s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: ${h} was not re-mounted" >&2
    exit 1
  fi
  if grep -qF "s.product(s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: the authenticated ${h} mount survives" >&2
    exit 1
  fi
done

# ...and the READ surface is untouched, or this stops isolating G-VERBS-a from G-WIRE-a.
for h in handleWire handleRoster handleLibrary handleWorthALook handleTransparency; do
  if ! grep -qF "s.product(s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: the READ route ${h} lost s.product — over-applied" >&2
    exit 1
  fi
done
echo "mutant applied: all 6 POST verb routes mounted without the per-run token check"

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
#
# RE-AUTHORED AGAIN 2026-08-01 (reviewer, r47), ROTTED FOR THE SECOND TIME AND FOR THE SAME REASON THE
# HEADER ABOVE ALREADY DIAGNOSED: naming the mount literally (`s.product(s.handleAsk)`) fixed the 2026-07-28
# rot and left the mutant just as brittle, because the literal encodes the handler's COMPOSITION and not the
# property. The 24REC arc wrapped ask/report/compute in `s.recordBacked(...)`, three of the six literals
# stopped matching, and the mutant refused to apply. Loudly — which is why it is repairable — but G-VERBS-a's
# fail-OPEN direction was uncertified for the interval, and nothing in the loop noticed (H-r46-1). `gates/L1.3`
# g13h and `gates/worthalook` wal-route-registered-unauthenticated rotted on the same two product files in the
# same interval; the three are ONE class and were repaired together.
#
# SO THE ANCHOR IS NOW THE ROUTE, NOT THE MOUNT. Each handler's registration line is located by the handler
# name, and `s.product(` on THAT LINE becomes `s.withWireVersion(`; every other wrapper rides through
# untouched. A future wrapper cannot rot this. What still fails loudly, correctly, is the route disappearing,
# the handler being renamed, or the mount ceasing to be authenticated — each of which is a re-authoring
# question and not something to paper over.
set -eu

# Exactly the six routes gates/verbs/g_verbs_test.go's postRoutes declares. Substituted one at a time:
# a blanket s/product/withWireVersion/ would also unmount the READ and operator surfaces, redden
# G-WIRE-a and G-OP-* as collateral, and prove nothing about this gate.
handlers="handleAsk handleReport handleCompute handleProvisionIngest handleProvisionRefresh handleProvisionDark"

for h in ${handlers}; do
  if [ "$(grep -c "mux.HandleFunc(.*s.product(.*s.${h})" cmd/scd/main.go)" -ne 1 ]; then
    echo "g-verbs-a-fail-open: mutation did not apply — ${h} is not registered exactly once through" >&2
    echo "                     s.product(...) in cmd/scd/main.go. The route table was reshaped, or this" >&2
    echo "                     verb is no longer authenticated; re-author against it." >&2
    exit 1
  fi
  perl -pi -e "if (/mux\\.HandleFunc\\(.*s\\.${h}\\)/) { s{s\\.product\\(}{s.withWireVersion(} }" cmd/scd/main.go
done

# Verify against CODE (comments are not evidence): every verb mount now bypasses the token check...
for h in ${handlers}; do
  if [ "$(grep -c "mux.HandleFunc(.*s.withWireVersion(.*s.${h})" cmd/scd/main.go)" -ne 1 ]; then
    echo "g-verbs-a-fail-open: ${h} was not re-mounted" >&2
    exit 1
  fi
  if grep -q "mux.HandleFunc(.*s.product(.*s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: the authenticated ${h} mount survives" >&2
    exit 1
  fi
done

# ...and the READ surface is untouched, or this stops isolating G-VERBS-a from G-WIRE-a.
for h in handleWire handleRoster handleLibrary handleWorthALook handleTransparency; do
  if ! grep -q "mux.HandleFunc(.*s.product(.*s.${h})" cmd/scd/main.go; then
    echo "g-verbs-a-fail-open: the READ route ${h} lost s.product — over-applied" >&2
    exit 1
  fi
done
if ! gofmt -e cmd/scd/main.go >/dev/null 2>&1; then
  echo "g-verbs-a-fail-open: cmd/scd/main.go does not parse after the mutation." >&2
  exit 1
fi
echo "mutant applied: all 6 POST verb routes mounted without the per-run token check"

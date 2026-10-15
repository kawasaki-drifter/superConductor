#!/usr/bin/env sh
# MUTANT (G-LIVE-a) — withLiveness emits exactly ONE liveness event, then stops, instead of a periodic
# marker for as long as work is in flight. This is the CONTRACT's own named defect shape
# (gates/ask-liveness/CONTRACT.md §5, "single-shot heartbeat"): with the 11s scripted "glacial" delay
# and a 5s max-gap bound, two intermediate liveness events are required (ceil(11/5)-1=2); collapsing to
# one leaves a >5s gap on whichever side of it the remaining time falls.
set -eu

f="cmd/scd/verbs.go"

if ! grep -qF 'ticker := time.NewTicker(livenessInterval)' "${f}"; then
  echo "g-live-a-single-shot-heartbeat: target ticker line not present in ${f} — refusing to mutate nothing" >&2
  exit 1
fi

# Stop the ticker (it never fires again, Stop() does not close the channel but suppresses future
# sends) immediately after the first emission — one heartbeat, then silence for the rest of the call.
perl -0pi -e 's{case <-ticker\.C:\n\t\t\tsw\.event\("liveness", struct\{\}\{\}\)}{case <-ticker.C:\n\t\t\tsw.event("liveness", struct{}{})\n\t\t\tticker.Stop() // MUTANT: single-shot, never fires again}' "${f}"

if ! grep -qF 'ticker.Stop() // MUTANT: single-shot, never fires again' "${f}"; then
  echo "g-live-a-single-shot-heartbeat: mutation did not apply" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-live-a-single-shot-heartbeat: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0

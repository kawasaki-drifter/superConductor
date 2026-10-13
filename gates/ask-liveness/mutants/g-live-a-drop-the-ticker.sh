#!/usr/bin/env sh
# MUTANT (G-LIVE-a) — withLiveness stops emitting the periodic liveness marker entirely, leaving only
# the three original stage markers. This is the CONTRACT's own named defect shape
# (gates/ask-liveness/CONTRACT.md §5, "drop-the-ticker"): the 11s scripted "glacial" delay now produces
# one unbroken gap between stage:"retrieved" and stage:"drafted" far past the 5-second bound, with no
# liveness event anywhere inside it.
set -eu

f="cmd/scd/verbs.go"

if ! grep -qF 'sw.event("liveness", struct{}{})' "${f}"; then
  echo "g-live-a-drop-the-ticker: target line not present in ${f} — refusing to mutate nothing" >&2
  exit 1
fi

perl -0pi -e 's{case <-ticker\.C:\n\t\t\tsw\.event\("liveness", struct\{\}\{\}\)}{case <-ticker.C:\n\t\t\t// MUTANT: liveness emission dropped}' "${f}"

if grep -qF 'sw.event("liveness", struct{}{})' "${f}"; then
  echo "g-live-a-drop-the-ticker: mutation did not apply" >&2
  exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
  echo "g-live-a-drop-the-ticker: ${f} does not parse after the mutation." >&2
  exit 1
fi
exit 0

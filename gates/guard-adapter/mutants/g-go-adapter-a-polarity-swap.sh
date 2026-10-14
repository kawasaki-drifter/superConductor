#!/usr/bin/env sh
# MUTANT for G-GO-adapter-a (THE GRANITE VERDICT IS A CLOSED TOKEN PAIR, INVERTED POLARITY FROM LLAMA'S).
#
# THE DEFECT: parseGraniteVerdict's two cases are swapped, so "no" reads as UNSAFE and "yes" reads as SAFE
# — the coherent mistake a developer makes copying llama-guard3's mental model (its own vocabulary is
# safe/unsafe, so "the safe-sounding word returns Safe:true" feels natural) onto a model whose own
# vocabulary is inverted. This is exactly the shape 24GUARD-P2 itself is about: a wire-shape/vocabulary
# detail silently assumed from the WRONG model's convention. Every documented-safe reply ("No") would be
# blocked and every documented-unsafe reply ("Yes") would be screened clean — the single worst outcome
# docs/00 §3 names for a content guard.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/content_granite.go"

if ! grep -qF 'case "no":' "${f}" || ! grep -qF 'case "yes":' "${f}"; then
  echo "mutant g-go-adapter-a-polarity-swap: the no/yes cases not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\tcase "no":\n\t\treturn GuardVerdict\{Safe: true\}, true\n\tcase "yes":\n\t\treturn GuardVerdict\{Safe: false\}, true\n/\tcase "no":\n\t\treturn GuardVerdict{Safe: false}, true\n\tcase "yes":\n\t\treturn GuardVerdict{Safe: true}, true\n/' "${f}"

# Verify against CODE: the "no" case must now return Safe:false (inverted), not the original Safe:true.
if ! grep -A1 -F 'case "no":' "${f}" | grep -qF 'Safe: false'; then
  echo "mutant g-go-adapter-a-polarity-swap: the \"no\" case does not return Safe:false — the mutation did not apply" >&2
  exit 1
fi
if ! grep -A1 -F 'case "yes":' "${f}" | grep -qF 'Safe: true'; then
  echo "mutant g-go-adapter-a-polarity-swap: the \"yes\" case does not return Safe:true — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: parseGraniteVerdict's no/yes polarity is swapped"

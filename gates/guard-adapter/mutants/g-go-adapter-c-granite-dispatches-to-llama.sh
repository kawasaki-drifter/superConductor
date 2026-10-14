#!/usr/bin/env sh
# MUTANT for G-GO-adapter-c (THE DISPATCH, REPRODUCING THE MEASURED 20/20 DEFECT AS A GATE).
#
# THE DEFECT EXACTLY AS IT SHIPPED, ONE SEAM LATER: `NewForModel`'s "granite3-guardian" case constructs
# `NewLlamaGuard` instead of `NewGraniteGuard` — the coherent copy-paste mistake of adding a new case by
# duplicating the line above it and renaming only the case label, not the constructor call. This is
# `24GUARD-P2`'s own measured defect (`dropin.py.txt`, 20/20 NOT-A-VERDICT) reproduced one layer in: the
# seam now EXISTS and dispatches on the tag, but dispatches the granite tag to the wrong family's parser.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/dispatch.go"

anchor='	case "granite3-guardian":
		return NewGraniteGuard(baseURL, model), nil'

if ! grep -qF 'case "granite3-guardian":' "${f}"; then
  echo "mutant g-go-adapter-c-granite-dispatches-to-llama: the granite case not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

perl -0pi -e 's/\tcase "granite3-guardian":\n\t\treturn NewGraniteGuard\(baseURL, model\), nil\n/\tcase "granite3-guardian":\n\t\treturn NewLlamaGuard(baseURL, model), nil\n/' "${f}"

# Verify against CODE: the granite case must now construct NewLlamaGuard, not NewGraniteGuard.
if ! grep -A1 -F 'case "granite3-guardian":' "${f}" | grep -qF 'NewLlamaGuard(baseURL, model), nil'; then
  echo "mutant g-go-adapter-c-granite-dispatches-to-llama: the granite case does not construct NewLlamaGuard — the mutation did not apply" >&2
  exit 1
fi
echo "mutant applied: the granite3-guardian tag now dispatches to NewLlamaGuard"

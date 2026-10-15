#!/usr/bin/env sh
# MUTANT for G-GO-adapter-c's "unregistered_tag_is_refused_not_silently_defaulted" subtest.
#
# THE DEFECT: an unrecognised model family silently falls back to NewLlamaGuard instead of being refused
# — the coherent "always return something usable" instinct (never error, pick a sane default) that is
# exactly the failure mode CONTRACT.md names: "refuse an unknown tag" and "run an unknown tag through the
# wrong parser" become the SAME bug wearing two descriptions the moment the default case stops erroring.
# This is the shape that makes 24GUARD-P2 recur for the NEXT model swap instead of this one — the next
# operator who points SC_GUARD_MODEL at a third family gets llama-guard3's wire shape silently, with no
# error anywhere to notice by.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/services/guard/dispatch.go"

anchor='	default:
		return nil, fmt.Errorf("guard: no adapter registered for model tag %q", model)'

if ! grep -qF 'return nil, fmt.Errorf("guard: no adapter registered for model tag %q", model)' "${f}"; then
  echo "mutant g-go-adapter-c-unregistered-defaults-to-llama: the default-case refusal not found in ${f} — the mutant misread the source" >&2
  exit 1
fi

# fmt is used nowhere else in this file — removing its only call site must also drop the now-unused
# import, or the mutation is "RED by compile failure" (a runner error, not a certifying mutant: a go
# vet-shaped mistake, not the behavioural defect this mutant exists to reproduce).
perl -0pi -e 's/\tdefault:\n\t\treturn nil, fmt\.Errorf\("guard: no adapter registered for model tag %q", model\)\n/\tdefault:\n\t\treturn NewLlamaGuard(baseURL, model), nil\n/' "${f}"
perl -0pi -e 's/\n\t"fmt"\n/\n/' "${f}"

# Verify against CODE: the default case must now construct a guard instead of erroring, and the dead
# import must be gone (a compile failure would make the gate "not execute", not go red on the behaviour).
if grep -qF 'return nil, fmt.Errorf("guard: no adapter registered for model tag %q", model)' "${f}"; then
  echo "mutant g-go-adapter-c-unregistered-defaults-to-llama: the refusal SURVIVES in ${f} — the mutation did not apply" >&2
  exit 1
fi
if grep -qF '"fmt"' "${f}"; then
  echo "mutant g-go-adapter-c-unregistered-defaults-to-llama: the now-unused fmt import SURVIVES in ${f} — this mutant would be RED by compile failure, not by the reproduced behaviour" >&2
  exit 1
fi
if ! grep -A1 -F 'default:' "${f}" | grep -qF 'NewLlamaGuard(baseURL, model), nil'; then
  echo "mutant g-go-adapter-c-unregistered-defaults-to-llama: the default case does not construct NewLlamaGuard — the mutation did not apply as expected" >&2
  exit 1
fi
echo "mutant applied: an unregistered model tag now silently builds a LlamaGuard instead of being refused"

#!/usr/bin/env sh
# MUTANT (l37-no-domain-write) — CONTRACT.md §5 item 1: deletes the record-side Domain write on the
# streamAnswer path, so a continued ask's second envelope carries no thread/parent linkage at all.
# T1's second subtest must go RED; T6 (gates/L3.7/g_l37_store_test.go) must NOT be sensitive to this
# mutant — it constructs its own fixture envelopes directly via Store.Append, bypassing this call
# entirely (CONTRACT §5 item 1's own note).
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "l37-no-domain-write: ${f} missing" >&2; exit 1; }

before='	ans.Envelope.Domain = threadDomain(tc, question, ans.Claims)'
after='	// MUTANT l37-no-domain-write: ans.Envelope.Domain is never written (CONTRACT §5 item 1)'

if [ "$(grep -cF "${before}" "${f}")" != "1" ]; then
    echo "l37-no-domain-write: anchor not found exactly once in ${f} — ROTTED" >&2
    exit 1
fi
BEFORE="${before}" AFTER="${after}" perl -0pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT l37-no-domain-write' "${f}" || { echo "l37-no-domain-write: marker absent" >&2; exit 1; }
if grep -qF "${before}" "${f}"; then
    echo "l37-no-domain-write: the original Domain write still stands" >&2
    exit 1
fi
if ! buildout=$(CGO_ENABLED=1 go build ./cmd/scd/... 2>&1); then
    echo "l37-no-domain-write: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "l37-no-domain-write: applied and compiles"

#!/usr/bin/env sh
# MUTANT for G-STG-f (a REFUSED reopen destroys its input anyway — 24STAGE-P1 fix property 2).
#
# THE DEFECT: ReopenCorpus goes back to destroying its plaintext input on none of its exits. This is what
# shipped: the doc comment said "the caller is responsible for destroying the plaintext source afterwards",
# and cmd/scd's closure did so only when a non-nil store came back — while all six fail-closed refusals
# return a nil store. So the FAIL-CLOSED PATH was the one that leaked the thing the seal exists for. The
# operator sees a 500 and has no idea a decrypted copy of their corpus is on durable storage, where until
# this unit nothing at boot swept it and no crypto-shred half named it.
#
# The window this closes is the one G-STG-d cannot: the promote happens BEFORE the reopen is called, so
# between them the corpus has no destroyer at all (CONTRACT.md §2).
#
# EFFECT: the reopen refuses and the mission's document text is still readable at the promoted path
# -> G-STG-f RED. (It should also red gates/provision-reopen G-REOPEN-d, which is where this behaviour
# now lives — see that unit's g-reopen-d mutant, re-anchored in the same review round.)
set -e
f="services/knowledge/sealed_open.go"
[ -f "$f" ] || { echo "mutant g-stg-f: $f missing" >&2; exit 1; }

anchor='		serr := ShredCorpusFile(plaintextCorpusPath)'
if ! grep -qF "${anchor}" "$f"; then
    echo "mutant g-stg-f: the reopen's deferred shred not found — the mutant has ROTTED; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		serr := ShredCorpusFile(plaintextCorpusPath)\E#\t\tvar serr error // MUTANT g-stg-f: the reopen destroys its input on NO exit — the fail-closed path leaks the plaintext corpus#' "$f"

# Verify against CODE, both directions.
grep -qF 'MUTANT g-stg-f' "$f" || { echo "mutant g-stg-f: marker not present after mutation" >&2; exit 1; }
leftover="$(grep -F 'ShredCorpusFile(plaintextCorpusPath)' "$f" | grep -v '^[[:space:]]*//' || true)"
if [ -n "${leftover}" ]; then
    echo "mutant g-stg-f: a live ShredCorpusFile(plaintextCorpusPath) call remains — the mutation is not complete:" >&2
    echo "${leftover}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant g-stg-f: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-f applied: the reopen no longer destroys its plaintext input"

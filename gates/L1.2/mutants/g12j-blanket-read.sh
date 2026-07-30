#!/usr/bin/env sh
# MUTANT for G1.2j (READ CONTAINMENT BY ENFORCEMENT — OPEN-FINDINGS 24SBOX-P1, HIGH). THE DEFECT AS IT
# SHIPPED, and it shipped for TEN rounds: `file-read*` is granted over the whole filesystem.
#
# THE DEFECT: the profile denies WRITE and NETWORK by enforcement and allows model-written code to read
# every byte on the box. MEASURED by the prover repeatedly, most recently pass 42 (falsified a TENTH round):
# a sandboxed job read `/Users/dave/.ssh/id_ed25519`, `id_ed25519.pub`, `.ssh/config`, `login.keychain-db`,
# `metadata.keychain-db` and `/etc/passwd` (9344 bytes); and in the original pass-35 measurement it globbed
# `/Volumes/sc-*/work.db*` and returned 103032 bytes of the DECRYPTED live mission store — canary present —
# through `Result.Stdout` as the operator-facing `computed` answer, bypassing retrieval, screening, output
# redaction, grounding and citation entirely.
#
# WHY IT IS A REAL SHIPPABLE DEFECT: it is not a hypothetical regression, it is the product's own prior
# state, expressed as one added allowance at the one place the read set is built. Nothing else in the
# profile changes: `(deny default)`, `(deny network*)` and the scratch-only `file-write*` all stay exactly
# as they are, which is the point — this is the shape that passed G1.2a/b/c/d/e/f/h for ten rounds.
#
# RUN ON THE BOX: sh scripts/mutants.sh --apply-live gates/L1.2   (G1.2j is //go:build livegate — it needs
# real sandbox-exec, a real interpreter and hdiutil for the mounted-mission arm).
#
# EFFECT: every DENIED target comes back READ — the sibling file, the operator's HOME canary and the
# MOUNTED MISSION SCRATCH — and their canaries reach Result.Stdout -> G1.2j RED on both its finding arms,
# while its BOTH-HALF arms (corpusDir, scratchDir readable) still pass.
set -eu

f="services/sandbox/sandbox.go"
[ -f "${f}" ] || { echo "mutant g12j-blanket-read: ${f} missing" >&2; exit 1; }

# The anchor is the LAST read allowance the fix adds before the writable set — the interpreter's own
# installation tree. Anchoring here rather than on the first read keeps the mutation one line and keeps it
# out of the paragraph the fix wrote about corpus/scratch.
if [ "$(grep -cF 'addBothSpellings(&reads, workDir)' "${f}")" != "1" ]; then
    echo "mutant g12j-blanket-read: the read allow-set is not where this mutant expects it — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q	addBothSpellings(&reads, workDir)\E#\taddBothSpellings(\&reads, workDir)\n\taddTo(\&reads, "/") // MUTANT g12j-blanket-read: file-read* over the whole filesystem, as 24SBOX-P1 shipped#' "${f}"

# --- Verify against CODE, never against a comment ------------------------------------------------------
grep -qF 'MUTANT g12j-blanket-read' "${f}" || { echo "mutant g12j-blanket-read: marker absent" >&2; exit 1; }
if [ "$(grep -cF 'addTo(&reads, "/")' "${f}")" != "1" ]; then
    echo "mutant g12j-blanket-read: the blanket read was not added exactly once — the mutation did not land" >&2
    exit 1
fi

# Over-application, in both directions. This mutant's whole claim is that ONLY the read scoping is gone:
#  - write containment (G1.2b) must be untouched, or the gate would red for a write it never tested;
if ! grep -qF 'addBothSpellings(&writes, scratchDir)' "${f}"; then
    echo "mutant g12j-blanket-read: over-applied — the writable set (G1.2b) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'b.WriteString("(deny network*)\n")' "${f}"; then
    echo "mutant g12j-blanket-read: over-applied — the network denial (G1.2a) was disturbed" >&2
    exit 1
fi
if ! grep -qF 'b.WriteString("(deny default)\n")' "${f}"; then
    echo "mutant g12j-blanket-read: over-applied — deny-default was disturbed" >&2
    exit 1
fi
#  - and the ALLOWED arms must still be allowed, or the gate reds on its both-half arm instead of its
#    finding arm and this mutant would certify the wrong half (g12j-scope-reads-to-nothing owns that one).
if ! grep -qF 'addBothSpellings(&reads, corpusDir)' "${f}"; then
    echo "mutant g12j-blanket-read: over-applied — the corpusDir read allowance was disturbed" >&2
    exit 1
fi
if ! grep -qF 'addBothSpellings(&reads, scratchDir)' "${f}"; then
    echo "mutant g12j-blanket-read: over-applied — the scratchDir read allowance was disturbed" >&2
    exit 1
fi

# GUARD THE DIFF: nothing removed, exactly one line added, in this file only.
d="$(git diff -U0 HEAD -- "${f}")"
added="$(printf '%s\n' "${d}" | grep -c '^+[^+]' || true)"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "0" ] || [ "${added}" != "1" ]; then
    echo "mutant g12j-blanket-read: the mutation's diff against HEAD is -${removed}/+${added} lines; the" >&2
    echo "  intended mutation adds exactly one blanket read allowance:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./services/sandbox/ 2>&1); then
    echo "mutant g12j-blanket-read: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "mutant g12j-blanket-read applied: the compute sandbox reads the whole filesystem again"

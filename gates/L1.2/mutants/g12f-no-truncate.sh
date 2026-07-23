#!/usr/bin/env sh
# MUTANT (G1.2f) — stdout is truncated at MaxOutput, at the wrapper.
#
# Neuter the cap in cappedWriter.Write: append EVERY byte instead of only what fits under `max`. A
# 1,000,000-byte flood then comes back whole, so len(Stdout) > MaxOutput and G1.2f goes red. Output
# that is unbounded is the defect this gate exists to catch.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-live gates/L1.2  (livegate)
set -eu

target=services/sandbox/sandbox.go
if [ ! -f "${target}" ]; then
    echo "g12f: ${target} missing — L1.2 unbuilt." >&2
    exit 1
fi

perl -0777 -i -pe 's!\tif room := w\.max - len\(w\.buf\); room > 0 \{\n\t\tif room > len\(p\) \{\n\t\t\troom = len\(p\)\n\t\t\}\n\t\tw\.buf = append\(w\.buf, p\[:room\]\.\.\.\)\n\t\}\n\treturn len\(p\), nil\n!\tw.buf = append(w.buf, p...) // MUTANT-mf truncation removed\n\treturn len(p), nil\n!' "${target}"

# Verify against CODE (docs/04 #5).
if ! grep -q 'MUTANT-mf truncation removed' "${target}"; then
    echo "g12f: the no-truncate mutation did not land in ${target} — mutation did not apply" >&2
    exit 1
fi
if grep -q 'p\[:room\]' "${target}"; then
    echo "g12f: the truncating slice p[:room] is still present — cap not removed" >&2
    exit 1
fi
exit 0

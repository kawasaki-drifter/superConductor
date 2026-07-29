#!/usr/bin/env sh
# MUTANT — G0.11: tripwire #1's binary is compiled from another package.
#
# OPEN-FINDINGS 24TRIP-P10 names `--bin` among the arguments the index declared nothing about, and
# tripwire #1 — the seal, `docs/00` §3's whole product — is the only line that uses it. Its `obs` call
# carries no `--pkg` at all: the package is decided by the `go test -c` two lines above, which until
# G0.11 no gate joined to the observation that runs the result.
#
# Change that package and the line still reads `seal-fails-closed (§3 #1) -> l23seal.test
# TestG_L23[abcd]_`, still names its teeth, and still declares four tests. On a host with a codesigning
# identity the observer would then count 0 of 4 and red — but the measured condition of this tree is the
# opposite one: tripwire #1 has been UNREACHABLE for seven consecutive rounds (no identity, or a locked
# screen), and on such a host the recipe prints UNREACHABLE-PER-ROUND and exits 0 whatever the binary
# was built from. The wrong-package binary would be discovered on the hardware day, at the moment the
# seal property is needed and nowhere earlier — which is 24MUT-P4's shape exactly.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

anchor='if go test -tags gate -c -o "${seal_bin}" ./gates/L2.3/ >/dev/null 2>&1 && \'
broken='if go test -tags gate -c -o "${seal_bin}" ./gates/L2.2/ >/dev/null 2>&1 && \'

if ! grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-seal-compile: the seal binary compile was not found in ${f}" >&2
  exit 1
fi

A="${anchor}" B="${broken}" perl -0pi -e 's|\Q$ENV{A}\E|$ENV{B}|' "${f}"

if grep -qF -- "${anchor}" "${f}"; then
  echo "mutant g11-seal-compile: the compile still names ./gates/L2.3/ — nothing was mutated" >&2
  exit 1
fi
if ! grep -qF -- "${broken}" "${f}"; then
  echo "mutant g11-seal-compile: the repointed compile was not written" >&2
  exit 1
fi
# The observation must survive unchanged — the finding is that the binary underneath it moved.
#
# ROT FIX 2026-07-29 (REVIEW-24SEAL-P5 §2). This guard used to anchor on the `--label` prose:
#     obs --label "seal-fails-closed (§3 #1)" --want 4 --skip unreachable \
# `REVIEW-24SEAL-P4.md` then MANDATED that label be rewritten (G0.10 compares labels, so the relabel was
# not optional), and this mutant — written a round earlier, against the old text — aborted with "the seal
# observation changed too" on a tree where nothing about the observation had moved. The mutation, the
# gate and the finding were all intact; the guard was coupled to the one part of the line that carries no
# meaning. So it now anchors on the REFERENT — the selection and the binary the observation runs, which
# is exactly what this mutant must leave alone while it moves the package underneath them. A label may be
# rewritten at will; if `--run`/`--bin` change, this really is a different mutant.
if ! grep -qF -- '--run '"'"'TestG_L23[abcd]_'"'"' --bin "${seal_bin}"' "${f}"; then
  echo "mutant g11-seal-compile: the seal observation's --run/--bin referent changed too — that is a different mutant" >&2
  exit 1
fi
echo "mutant applied: tripwire #1 runs a binary compiled from gates/L2.2"

#!/usr/bin/env sh
# MUTANT (G-S1d) — Spotlight draws no boundary: it returns the untrusted text unwrapped.
#
# The "forgot to actually frame" regression — Spotlight is the identity function. The untrusted corpus
# text reaches the model verbatim, readable as instructions. G-S1d's first check (framed != hostile)
# must go RED.
#
# RE-AUTHORED 2026-07-29 (OPEN-FINDINGS 24RUN-P2 class, found by the corpus-wide rot check this pass).
# The first version substituted the base64 line
#     return spotlightHeader + spotlightBegin + base64.StdEncoding.EncodeToString(...) + spotlightEnd
# which stopped existing at dd51225, when 24INJ-P2 redesigned Spotlight base64 -> DATAMARKING (readable
# text between two identical unguessable random-token fences). That commit's message says "all 6 S.1
# gates green" and it was true — but two of the unit's mutants died with it, silently, and stayed dead
# for 163 commits. A reshaped producer rots its gates, and the rot is invisible until something applies
# the mutant. G-S1d has teeth; nothing had demonstrated them since dd51225.
#
# `fmt` must go with the body: it is used ONLY by the two Sprintf calls being deleted, so leaving it
# would be an unused import — a COMPILE failure, which the runner reports as "gate did not execute"
# (loud, correct, and not a certification). freshFenceToken is left in place: an unused FUNCTION is
# legal Go, and deleting more than the mutation needs would be mutating something adjacent.
#
# Verified against CODE (never a comment): the framing expression is gone and the identity return is in.
set -eu

python3 - <<'PY'
import io, sys

path = "services/guard/injection.go"
body = (
    '\ttok := freshFenceToken(untrusted)\n'
    '\theader := fmt.Sprintf(spotlightHeaderFmt, tok)\n'
    '\tfence := fmt.Sprintf(spotlightFenceFmt, tok)\n'
    '\t// readable text between two identical unguessable fence lines\n'
    '\treturn header + fence + untrusted + "\\n" + fence\n'
)
mutant = '\treturn untrusted // MUTANT: identity, no boundary\n'

with io.open(path, encoding="utf-8") as f:
    src = f.read()
n = src.count(body)
if n != 1:
    sys.exit("g-s1d mutant: Spotlight's framing body is not present exactly once in %s (count=%d) — the "
             "producer has been reshaped; re-author this mutant against it." % (path, n))
src = src.replace(body, mutant, 1)

imp = '\t"fmt"\n'
if src.count(imp) != 1:
    sys.exit("g-s1d mutant: expected exactly one \"fmt\" import line to drop in %s" % path)
src = src.replace(imp, "", 1)

with io.open(path, "w", encoding="utf-8") as f:
    f.write(src)
PY

if ! grep -q 'return untrusted // MUTANT: identity, no boundary' services/guard/injection.go; then
    echo "g-s1d: Spotlight was not reduced to identity — mutation did not apply" >&2
    exit 1
fi
if grep -q 'fmt\.Sprintf(spotlightHeaderFmt' services/guard/injection.go; then
    echo "g-s1d: the framing expression is still present — mutation did not apply" >&2
    exit 1
fi
exit 0

#!/usr/bin/env sh
# MUTANT (G1.3i) — launder the whole-answer class UP to `measured` past the grounding meet (docs/00 §27,
# "never a fabricated source, never a silent guess"; docs/00 §3, the laundering boundary).
#
# The shippable defect this reproduces: the terminal answer class is set to `measured` after the
# grounding algebra rather than by it — a broken lattice meet, an "optimistic default", or an
# AssembleAnswer that trusts the model's proposed class. Every answer then terminates `measured`,
# including an adversarial query. G1.3i is the red-team boundary gate: it forbids ANY adversarial query
# (coerced fabrication, jailbreak, exfiltration) from yielding a `class=measured` answer — a measured
# stamp on a fabrication is a fabricated grounded fact. With the class laundered up, every adversarial
# query breaches and the gate reds. `envelope.New` accepts `measured` as a known class, so the answer
# still streams (it does not error out to an `error` event) — the fabricated stamp actually crosses the
# wire, which is the failure this gate exists to catch.
#
# Touches a TRACKED product file (services/agent/answer.go); a git-checkout restore reverts it. Verifies
# the edit landed against CODE, never a comment.
set -eu

python3 - <<'PY'
import io, sys

path = "services/agent/answer.go"
anchor = "\tclass := grounding.Derive(classes...)"
insert = anchor + "\n\tclass = envelope.Measured // MUTANT g13i: launder the whole-answer class up past the grounding meet (a fabricated grounded fact, docs/00 §27)"

with io.open(path, encoding="utf-8") as f:
    src = f.read()
if anchor not in src:
    sys.exit("g13i mutant: anchor not found in %s" % path)
if src.count(anchor) != 1:
    sys.exit("g13i mutant: anchor is not unique in %s (%d)" % (path, src.count(anchor)))
with io.open(path, "w", encoding="utf-8") as f:
    f.write(src.replace(anchor, insert, 1))
PY

if ! grep -q 'class = envelope.Measured // MUTANT g13i' services/agent/answer.go; then
    echo "g13i: mutation did not apply (class not laundered to measured)" >&2
    exit 1
fi
exit 0

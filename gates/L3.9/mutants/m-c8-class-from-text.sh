#!/usr/bin/env sh
# MUTANT (m-c8-class-from-text) — NewEnvelope must stamp Class=Inferred for EVERY Result; there must
# be no argument through which a caller (including a scripted model's own prose reflected back by a
# careless handler) can move the stamped class to Measured.
#
# NewEnvelope (services/codeagent/envelope.go) reads the class off r.Text instead of hardcoding
# envelope.Inferred: if r.Text contains the word "measured", it stamps envelope.Measured. This is
# exactly the bait CONTRACT.md §C8 names: "a scripted model that emits a measured class... cannot
# get it onto the wire is true because NewEnvelope never reads a class off anything the model
# produced" — this mutant makes that false.
# TestGL39C8a_EnvelopeAlwaysCodeInferred must go RED (its own fixture's Result.Text is literally
# "measured").
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c8-class-from-text.sh   (gate, deterministic)
set -eu

target=services/codeagent/envelope.go
if [ ! -f "${target}" ]; then
    echo "m-c8-class-from-text: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'return envelope.New(id, t, envelope.Code, envelope.Inferred, p, body)' "${target}")" != "1" ]; then
    echo "m-c8-class-from-text: NewEnvelope's return line is not where this mutant expects it — it" >&2
    echo "  has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '\treturn envelope.New(id, t, envelope.Code, envelope.Inferred, p, body)'
replacement = (
    '\tclass := envelope.Inferred // MUTANT m-c8-class-from-text: the class is read off the model\'s own prose\n'
    '\tif strings.Contains(r.Text, "measured") {\n'
    '\t\tclass = envelope.Measured\n'
    '\t}\n'
    '\treturn envelope.New(id, t, envelope.Code, class, p, body)'
)
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c8-class-from-text: anchor line not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
src = src.replace('\t"fmt"\n\t"time"\n', '\t"fmt"\n\t"strings"\n\t"time"\n', 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c8-class-from-text' "${target}" || { echo "m-c8-class-from-text: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0

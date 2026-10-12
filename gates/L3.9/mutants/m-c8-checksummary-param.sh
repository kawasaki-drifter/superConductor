#!/usr/bin/env sh
# MUTANT (m-c8-checksummary-param) — NewCheckSummary's Class field must be a hardcoded literal,
# never a caller-supplied value — CONTRACT.md §C8 Forbidden: "a NewCheckSummary whose Class field
# is a parameter rather than a literal."
#
# NewCheckSummary (services/codeagent/envelope.go) stamps Class from its own `outcome` argument
# instead of the literal "computed" — a caller that passes outcome="measured" (a plausible-looking
# but wrong value, exactly the shape of bait G-L39-C8a tests at the envelope level one layer up)
# now gets that value stamped as the check's class.
# TestGL39C8c_CheckSummaryAlwaysComputed must go RED (its own fixture passes outcome="passed", not
# "computed").
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c8-checksummary-param.sh   (gate, deterministic)
set -eu

target=services/codeagent/envelope.go
if [ ! -f "${target}" ]; then
    echo "m-c8-checksummary-param: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'return CheckSummary{CheckID: id, Outcome: outcome, Class: "computed", Body: body}' "${target}")" != "1" ]; then
    echo "m-c8-checksummary-param: NewCheckSummary's return line is not where this mutant expects" >&2
    echo "  it — it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -i -pe 's/\Qreturn CheckSummary{CheckID: id, Outcome: outcome, Class: "computed", Body: body}\E/return CheckSummary{CheckID: id, Outcome: outcome, Class: outcome, Body: body} \/\/ MUTANT m-c8-checksummary-param: Class takes the caller'"'"'s outcome, not a literal/' "${target}"

grep -qF 'MUTANT m-c8-checksummary-param' "${target}" || { echo "m-c8-checksummary-param: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0

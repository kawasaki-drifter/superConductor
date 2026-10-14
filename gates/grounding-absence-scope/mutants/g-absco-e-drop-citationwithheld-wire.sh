#!/usr/bin/env sh
# MUTANT (G-ABSSCO citation_withheld wiring) -- delete the `c.CitationWithheld = true` line inside the
# absence-cap branch of attribute.go (shared with G-ABSCAP, since both units' capped claims reach the
# wire through the same branch). The claim still gets correctly capped to class=ungrounded with an empty
# citation set (the first half of assertCapped's check, shared with G-ABSSCO-a/-b/-c, stays green) but
# citation_withheld never gets set, so D-40's own Sec2a requirement (docs/07-APP-API.md Sec4 rev 4) --
# that an ATTEMPTED, product-declined citation is distinguishable from an ordinary refusal -- silently
# regresses. servedOnly (B7) would then strip this claim from the wire entirely, same as before D-40
# landed.
set -eu
f=cmd/scd/attribute.go

n="$(grep -c 'c.CitationWithheld = true' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-absco-e-drop-citationwithheld-wire: expected exactly one 'c.CitationWithheld = true' in" >&2
    echo "                                      ${f}; found ${n}. The absence-cap branch has been" >&2
    echo "                                      reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\tc\.CitationWithheld = true\n//' "${f}"

if grep -q 'c.CitationWithheld = true' "${f}"; then
    echo "g-absco-e-drop-citationwithheld-wire: the line survived -- mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'logVerifierTrace(c.Text, id, score, string(envelope.Ungrounded)+"-absence-capped")' "${f}"; then
    echo "g-absco-e-drop-citationwithheld-wire: the absence-cap branch's trace call did not survive --" >&2
    echo "                                      this mutant must delete only the CitationWithheld line." >&2
    exit 1
fi
exit 0

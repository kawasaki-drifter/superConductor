#!/usr/bin/env sh
# MUTANT (RSC-1 of CONTRACT.md §6, item 2) -- swap which section a heading's own citations are
# attributed to: after the per-heading loop builds wireSecs in template order, swap the first two
# sections' own Lines. Measured directly: for CONTRACT §4's three-heading fixture (Alpha, Beta, Gamma),
# this puts the Alpha fixture chunk's citation under "Beta" and the Beta fixture chunk's citation under
# "Alpha", while the headings themselves stay in template order. RSC-1 must go RED.
set -eu
f=cmd/scd/verbs.go

n="$(grep -c 'for id, info := range secInfo {' "${f}")"
if [ "${n}" -ne 1 ]; then
    echo "g-rsc-2-swap-section-attribution: expected exactly one secInfo range loop in ${f}; found ${n}." >&2
    echo "                                   streamReport's outline loop has been reshaped -- re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/(\t\t\tfor id, info := range secInfo \{\n\t\t\t\tinfoByID\[id\] = info\n\t\t\t\}\n\t\t\}\n)(\t\tsw\.event\("stage", wireStage\{Stage: "drafted"\}\)\n)/$1\t\tif len(wireSecs) >= 2 {\n\t\t\twireSecs[0].Lines, wireSecs[1].Lines = wireSecs[1].Lines, wireSecs[0].Lines\n\t\t}\n$2/' "${f}"

if ! grep -qF 'wireSecs[0].Lines, wireSecs[1].Lines = wireSecs[1].Lines, wireSecs[0].Lines' "${f}"; then
    echo "g-rsc-2-swap-section-attribution: the swap line did not land -- mutation did not apply" >&2
    exit 1
fi
exit 0

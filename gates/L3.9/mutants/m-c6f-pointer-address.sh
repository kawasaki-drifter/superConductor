#!/usr/bin/env sh
# MUTANT (m-c6f-pointer-address) — ChangeSet.ID must bind ONLY Files(m)'s own bytes, never the
# *ChangeSet value's own identity (CONTRACT.md §C6's amended Forbidden list, G-L39-C6f, 24CODE-P3
# item 2: "an ID that mixes in ... the *ChangeSet value's own pointer/address into the hash input").
#
# This is the DISCRIMINATING mutant the gate's own comment calls out: mixing in cs's pointer address
# is STABLE across repeat calls on the SAME instance (same cs, same address, every call) — a mutant
# that only checked same-instance repeatability would stay GREEN under this. It only reds the
# SECOND assertion: two INDEPENDENTLY CONSTRUCTED ChangeSets over byte-identical content now diverge,
# because cs1 and cs2 are different Go values at different addresses.
#
# Mix fmt.Sprintf("%p", cs) into the hash in ChangeSet.ID (services/codeagent/changeset.go).
# TestGL39C6f_IDDerivedFromBytesNeverRandom must go RED (id1a != id2).
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c6f-pointer-address.sh   (gate, deterministic)
set -eu

target=services/codeagent/changeset.go
if [ ! -f "${target}" ]; then
    echo "m-c6f-pointer-address: ${target} missing — L3.9 unbuilt." >&2
    exit 1
fi

if [ "$(grep -c 'h := sha256.New()' "${target}")" != "1" ]; then
    echo "m-c6f-pointer-address: the ID hash construction is not where this mutant expects it —" >&2
    echo "  it has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s\\x00%s\\x00%s\\x00%s\\x00%s\\x00", f.Path, f.Op, f.BaseDigest, f.NewDigest, f.Diff)
	}'''
replacement = '''	h := sha256.New()
	fmt.Fprintf(h, "%p\\x00", cs) // MUTANT m-c6f-pointer-address: mixes in this value's own address
	for _, f := range files {
		fmt.Fprintf(h, "%s\\x00%s\\x00%s\\x00%s\\x00%s\\x00", f.Path, f.Op, f.BaseDigest, f.NewDigest, f.Diff)
	}'''
with open(path) as f:
    src = f.read()
if anchor not in src:
    print("m-c6f-pointer-address: anchor block not found verbatim", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT m-c6f-pointer-address' "${target}" || { echo "m-c6f-pointer-address: marker absent — the mutation applied to nothing" >&2; exit 1; }
exit 0

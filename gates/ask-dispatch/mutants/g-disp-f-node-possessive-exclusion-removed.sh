#!/usr/bin/env sh
# MUTANT (G-DISP-f, "node-possessive-exclusion-removed") — new, 2026-09-22, against `24DISP-P2`'s second
# residual-cause fix (81a1912c0): `hasArithmeticVerb` skips a `calculate`/`compute` occurrence immediately
# preceded by a possessive ("Node 7's compute usage") or immediately followed by "node" ("compute node 7")
# before falling back to the digit-proximity rule. A real, shippable bug in this shape: the two `continue`
# guards are dropped (e.g. an over-eager cleanup pass, a merge conflict resolved the wrong way) — every
# `calculate`/`compute` occurrence within 25 chars of any digit misroutes again, regardless of whether it
# names appliance hardware, exactly the defect `24DISP-P2` measured, isolated to just this one cause (the
# spaced-hyphen-range fix is untouched, unlike the blunter "census-narrowing-regresses" full revert).
# Targets: CONTRACT.md §3's "one new mutant targeting whichever of the two residual causes ... the fix
# addresses structurally" — this is the compute-as-hardware-ID half.
#
# NOTE: heredocs here write to a temp file rather than sitting inside $(...) — this box's /bin/sh is bash
# 3.2.57 (2007, arm64-apple-darwin), which mis-parses a single-quote character inside a heredoc body when
# that heredoc is itself nested in command substitution ($(cat <<'EOF' ... EOF)); the plain
# redirect-to-file form does not trip it. Confirmed by bisection against the sibling mutants.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-f-node-possessive-exclusion-removed: ${f} missing" >&2; exit 1; }

tmp_before="$(mktemp)"
tmp_after="$(mktemp)"
trap 'rm -f "${tmp_before}" "${tmp_after}"' EXIT

cat > "${tmp_before}" <<'BEFORE_EOF'
func hasArithmeticVerb(q string) bool {
	for _, loc := range calcVerbSignal.FindAllStringIndex(q, -1) {
		start, end := loc[0], loc[1]
		if strings.HasSuffix(strings.TrimRight(q[:start], " "), "'s") {
			continue // "Node 7's compute usage" — possessive noun phrase, not a verb
		}
		if strings.HasPrefix(strings.TrimLeft(q[end:], " "), "node") {
			continue // "compute node 7" — noun-phrase hardware name, not a verb
		}
		lo, hi := start-25, end+25
BEFORE_EOF

cat > "${tmp_after}" <<'AFTER_EOF'
func hasArithmeticVerb(q string) bool { // MUTANT g-disp-f-node-possessive-exclusion-removed: possessive/node noun-phrase guards dropped, falls straight to digit-proximity
	for _, loc := range calcVerbSignal.FindAllStringIndex(q, -1) {
		start, end := loc[0], loc[1]
		lo, hi := start-25, end+25
AFTER_EOF

BEFORE=$(cat "${tmp_before}")
AFTER=$(cat "${tmp_after}")

count=$(BEFORE="${BEFORE}" perl -0777 -ne 'my $c = () = /\Q$ENV{BEFORE}\E/g; print $c' "${f}")
if [ "${count}" != "1" ]; then
    echo "g-disp-f-node-possessive-exclusion-removed: expected exactly 1 occurrence of the pre-fix block, got ${count} — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" AFTER="${AFTER}" perl -0777 -pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-f-node-possessive-exclusion-removed' "${f}" || { echo "g-disp-f-node-possessive-exclusion-removed: marker absent" >&2; exit 1; }
if grep -qF 'possessive noun phrase, not a verb' "${f}"; then
    echo "g-disp-f-node-possessive-exclusion-removed: possessive guard still present" >&2
    exit 1
fi
if grep -qF 'noun-phrase hardware name, not a verb' "${f}"; then
    echo "g-disp-f-node-possessive-exclusion-removed: node guard still present" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-f-node-possessive-exclusion-removed: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-f-node-possessive-exclusion-removed: applied and compiles"

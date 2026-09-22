#!/usr/bin/env sh
# MUTANT (G-DISP-f, "hyphen-range-context-emptied") — new, 2026-09-22, against `24DISP-P2`'s first
# residual-cause fix (81a1912c0): `rangeContextWords` is the list of range/identifier nouns
# (page/revision/build/ticket/part/sensor/batch/...) that keeps a SPACED hyphen range ("pages 12 - 13",
# "revision 4 - 2", "build 12 - 13") from reading as subtraction. A real, shippable bug in this shape: the
# list is emptied (e.g. a config/data file swapped for an empty one, a merge that drops the literal but
# leaves the lookup call intact) — `hasArithmeticHyphen` then treats EVERY spaced hyphen pair as
# subtraction again, exactly the defect `24DISP-P2` measured, isolated to just this one cause (the
# node/possessive compute-verb exclusion is untouched, unlike the blunter "census-narrowing-regresses"
# full revert). Targets: CONTRACT.md §3's "one new mutant targeting whichever of the two residual causes
# ... the fix addresses structurally" — this is the spaced-hyphen-range half.
#
# NOTE: heredocs here write to a temp file rather than sitting inside $(...) — this box's /bin/sh is bash
# 3.2.57 (2007, arm64-apple-darwin), which mis-parses a single-quote character inside a heredoc body when
# that heredoc is itself nested in command substitution ($(cat <<'EOF' ... EOF)); the plain
# redirect-to-file form does not trip it. Confirmed by bisection against the sibling mutants.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-f-hyphen-range-context-emptied: ${f} missing" >&2; exit 1; }

tmp_before="$(mktemp)"
tmp_after="$(mktemp)"
trap 'rm -f "${tmp_before}" "${tmp_after}"' EXIT

cat > "${tmp_before}" <<'BEFORE_EOF'
var rangeContextWords = map[string]bool{
	"page": true, "pages": true, "revision": true, "rev": true, "build": true,
	"version": true, "ticket": true, "part": true, "sensor": true, "batch": true,
	"line": true, "chapter": true, "section": true, "serial": true, "item": true,
	"model": true, "unit": true, "id": true,
}
BEFORE_EOF

cat > "${tmp_after}" <<'AFTER_EOF'
var rangeContextWords = map[string]bool{} // MUTANT g-disp-f-hyphen-range-context-emptied: every spaced hyphen range now reads as subtraction
AFTER_EOF

BEFORE=$(cat "${tmp_before}")
AFTER=$(cat "${tmp_after}")

count=$(BEFORE="${BEFORE}" perl -0777 -ne 'my $c = () = /\Q$ENV{BEFORE}\E/g; print $c' "${f}")
if [ "${count}" != "1" ]; then
    echo "g-disp-f-hyphen-range-context-emptied: expected exactly 1 occurrence of the pre-fix block, got ${count} — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" AFTER="${AFTER}" perl -0777 -pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-f-hyphen-range-context-emptied' "${f}" || { echo "g-disp-f-hyphen-range-context-emptied: marker absent" >&2; exit 1; }
if grep -qF '"page": true' "${f}"; then
    echo "g-disp-f-hyphen-range-context-emptied: rangeContextWords entries still present" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-f-hyphen-range-context-emptied: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-f-hyphen-range-context-emptied: applied and compiles"

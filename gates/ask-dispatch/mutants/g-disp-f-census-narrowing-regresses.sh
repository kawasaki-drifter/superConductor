#!/usr/bin/env sh
# MUTANT (G-DISP-f, "census-narrowing-regresses") — CONTRACT.md §3: "revert the fix's whitespace/context
# requirement back to bare digit-adjacency (or equivalent) -> G-DISP-f red again." Reverts calculationSignal
# to its pre-24DISP-P1 shape: `\s*` instead of `\s+` around the arithmetic operator (so a bare hyphenated ID
# or ISO-date fragment reads as subtraction again) and an unrestricted `\b(calculate|compute)\b` with no
# digit-proximity requirement (so intransitive/passive use fires again) — the exact regression 24DISP-P1
# measured and G-DISP-f exists to catch, reproduced as a mutation rather than re-argued.
#
# NOTE: heredocs here write to a temp file rather than sitting inside $(...) — this box's /bin/sh is bash
# 3.2.57 (2007, arm64-apple-darwin), which mis-parses a single-quote character inside a heredoc body when
# that heredoc is itself nested in command substitution ($(cat <<'EOF' ... EOF)); the plain
# redirect-to-file form does not trip it. Confirmed by bisection against this exact file.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-f-census-narrowing-regresses: ${f} missing" >&2; exit 1; }

tmp_before="$(mktemp)"
tmp_after="$(mktemp)"
trap 'rm -f "${tmp_before}" "${tmp_after}"' EXIT

cat > "${tmp_before}" <<'BEFORE_EOF'
var calculationSignal = regexp.MustCompile(`square root` +
	`|\d+\s+(times|plus|minus|divided by|multiplied by|[+\-*/])\s+\d+` +
	`|\b(calculate|compute)\b.{0,25}?\d` +
	`|\d.{0,25}?\b(calculate|compute)\b`)
BEFORE_EOF

cat > "${tmp_after}" <<'AFTER_EOF'
var calculationSignal = regexp.MustCompile(`square root` + // MUTANT g-disp-f-census-narrowing-regresses: 24DISP-P1's whitespace+proximity fix reverted to bare digit-adjacency
	`|\d+\s*(times|plus|minus|divided by|multiplied by|[+\-*/])\s*\d+` +
	`|\b(calculate|compute)\b`)
AFTER_EOF

BEFORE=$(cat "${tmp_before}")
AFTER=$(cat "${tmp_after}")

count=$(BEFORE="${BEFORE}" perl -0777 -ne 'my $c = () = /\Q$ENV{BEFORE}\E/g; print $c' "${f}")
if [ "${count}" != "1" ]; then
    echo "g-disp-f-census-narrowing-regresses: expected exactly 1 occurrence of the pre-fix block, got ${count} — ROTTED" >&2
    exit 1
fi

BEFORE="${BEFORE}" AFTER="${AFTER}" perl -0777 -pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"

grep -qF 'MUTANT g-disp-f-census-narrowing-regresses' "${f}" || { echo "g-disp-f-census-narrowing-regresses: marker absent" >&2; exit 1; }
if grep -qF '\s+(times|plus|minus|divided by|multiplied by|[+\-*/])\s+\d+' "${f}"; then
    echo "g-disp-f-census-narrowing-regresses: the whitespace-bounded operator clause still stands" >&2
    exit 1
fi
if grep -qF '.{0,25}?\d' "${f}"; then
    echo "g-disp-f-census-narrowing-regresses: the digit-proximity clause still stands" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-f-census-narrowing-regresses: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-f-census-narrowing-regresses: applied and compiles"

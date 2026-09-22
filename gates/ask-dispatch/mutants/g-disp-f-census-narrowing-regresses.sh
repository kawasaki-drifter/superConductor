#!/usr/bin/env sh
# MUTANT (G-DISP-f, "census-narrowing-regresses") — repaired 2026-09-22 against the 24DISP-P2 fix
# (81a1912c0): the BEFORE block below is the full calculationSignal/hyphenRangeSignal/rangeContextWords/
# hasArithmeticHyphen/calcVerbSignal/digitAnywhere/hasArithmeticVerb/looksLikeCalculation subsystem as it
# stands after BOTH 24DISP-P1 and 24DISP-P2's narrowing fixes landed (the P1-era one-var-block shape no
# longer exists in the tree, which rotted this mutant's exact match). The AFTER block reverts the whole
# subsystem to the naive pre-P1 baseline (bare digit-adjacency hyphen, unrestricted calculate/compute) —
# the same regression this mutant has always asserted, re-anchored to the current code shape.
# CONTRACT.md §3: "revert the fix's whitespace/context requirement back to bare digit-adjacency (or
# equivalent) -> G-DISP-f red again."
#
# NOTE: heredocs here write to a temp file rather than sitting inside $(...) — this box's /bin/sh is bash
# 3.2.57 (2007, arm64-apple-darwin), which mis-parses a single-quote character inside a heredoc body when
# that heredoc is itself nested in command substitution ($(cat <<'EOF' ... EOF)); the plain
# redirect-to-file form does not trip it. Confirmed by bisection against this exact file (original author).
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-f-census-narrowing-regresses: ${f} missing" >&2; exit 1; }

tmp_before="$(mktemp)"
tmp_after="$(mktemp)"
trap 'rm -f "${tmp_before}" "${tmp_after}"' EXIT

cat > "${tmp_before}" <<'BEFORE_EOF'
var calculationSignal = regexp.MustCompile(`square root` +
	`|\d+\s+(times|plus|minus|divided by|multiplied by|[+*/])\s+\d+`)

// hyphenRangeSignal captures a spaced "N - M" pair together with the word immediately governing the
// first number, so hasArithmeticHyphen can tell subtraction ("what is 47 - 12") from an identifier/
// version range named by a range-context noun ("pages 12 - 13", "revision 4 - 2", "build 12 - 13") —
// 24DISP-P2. A BARE hyphen ("3-1") never reaches here at all: it fails calculationSignal's whitespace
// requirement upstream, same as before (24DISP-P1) — this only disambiguates the already-spaced form.
var hyphenRangeSignal = regexp.MustCompile(`(\w+)\s+\d+\s+-\s+\d+`)

// rangeContextWords name a numbered range or identifier rather than a quantity to subtract — ordinary
// engineering/provenance vocabulary (page/revision/build/version numbers, part/ticket/serial/sensor
// IDs), not the census fixture strings themselves.
var rangeContextWords = map[string]bool{
	"page": true, "pages": true, "revision": true, "rev": true, "build": true,
	"version": true, "ticket": true, "part": true, "sensor": true, "batch": true,
	"line": true, "chapter": true, "section": true, "serial": true, "item": true,
	"model": true, "unit": true, "id": true,
}

func hasArithmeticHyphen(q string) bool {
	for _, m := range hyphenRangeSignal.FindAllStringSubmatch(q, -1) {
		if !rangeContextWords[m[1]] {
			return true
		}
	}
	return false
}

// calcVerbSignal locates "calculate"/"compute" occurrences so hasArithmeticVerb can tell the arithmetic
// VERB ("Calculate 47 times 12...", "how was the offset computed") from the noun-phrase "compute node" /
// "compute usage" that names a piece of appliance hardware, not an action, even when a digit sits nearby
// — 24DISP-P2 ("Compute node 7 rebooted...", "Is compute node 3 still provisioned?", "Node 7's compute
// usage..."). A word immediately governed by a possessive ("'s") or immediately governing "node" is a
// noun-phrase reading regardless of digit proximity; everything else falls back to the original
// digit-proximity rule (its arithmetic object), 24DISP-P1.
var calcVerbSignal = regexp.MustCompile(`\b(calculate|compute)\b`)
var digitAnywhere = regexp.MustCompile(`\d`)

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
		if lo < 0 {
			lo = 0
		}
		if hi > len(q) {
			hi = len(q)
		}
		if digitAnywhere.MatchString(q[lo:hi]) {
			return true
		}
	}
	return false
}

func looksLikeCalculation(q string) bool {
	return calculationSignal.MatchString(q) || hasArithmeticHyphen(q) || hasArithmeticVerb(q)
}
BEFORE_EOF

cat > "${tmp_after}" <<'AFTER_EOF'
var calculationSignal = regexp.MustCompile(`square root` + // MUTANT g-disp-f-census-narrowing-regresses: 24DISP-P1/P2's whitespace+context+node/possessive protections all reverted to bare digit-adjacency
	`|\d+\s*(times|plus|minus|divided by|multiplied by|[+\-*/])\s*\d+` +
	`|\b(calculate|compute)\b`)

func looksLikeCalculation(q string) bool {
	return calculationSignal.MatchString(q)
}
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
if grep -qF 'rangeContextWords' "${f}"; then
    echo "g-disp-f-census-narrowing-regresses: rangeContextWords still present -- hyphen-range exclusion not reverted" >&2
    exit 1
fi
if grep -qF 'hasArithmeticVerb' "${f}"; then
    echo "g-disp-f-census-narrowing-regresses: hasArithmeticVerb still present -- node/possessive exclusion not reverted" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-f-census-narrowing-regresses: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-f-census-narrowing-regresses: applied and compiles"

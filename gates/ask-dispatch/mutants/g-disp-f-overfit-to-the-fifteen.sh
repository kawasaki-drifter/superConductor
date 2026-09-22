#!/usr/bin/env sh
# MUTANT (G-DISP-f, "overfit-to-the-fifteen") — repaired 2026-09-22 against the 24DISP-P2 fix
# (81a1912c0), which restructured calculationSignal into several vars/functions and rotted this mutant's
# original exact-match (written against the P1-era one-var-block shape). Semantics unchanged from the
# original: CONTRACT.md §3 — "a mutation that special-cases exactly the 15 fixture strings ... rather than
# fixing the general clause; if this mutant is indistinguishable from a correct fix by --apply-all, that
# is itself a recorded hole (§2), not a false pass."
#
# This is NOT a normal acceptance mutant that must turn G-DISP-f red. It reverts the whole
# calculationSignal/hyphenRangeSignal/rangeContextWords/hasArithmeticHyphen/calcVerbSignal/digitAnywhere/
# hasArithmeticVerb/looksLikeCalculation subsystem to the SAME broken pre-P1 shape as
# g-disp-f-census-narrowing-regresses.sh (so the general clause is genuinely NOT fixed), then adds a
# literal lookup table matching G-DISP-f's ORIGINAL 15 fixture strings verbatim (not the 6 added by
# 24DISP-P2) and short-circuits classifyAskKind to `answer` for exactly those. A real implementation would
# fix the clause; this one fixes the (old) exam. Now that G-DISP-f is 21 rows (15 + 24DISP-P2's 6), this
# mutant is EXPECTED to turn G-DISP-f red on the 6 new rows — the CONTRACT's own §4 "2026-09-22 widening"
# entry predicts this outcome explicitly ("the overfit mutant, unchanged, is now expected to redden too,
# since it does not cover the 6 new rows"). If it does not redden, that is the finding to record.
#
# NOTE: heredocs here write to temp files rather than sitting inside $(...) — this box's /bin/sh is bash
# 3.2.57 (2007, arm64-apple-darwin), which mis-parses a single-quote character inside a heredoc body when
# that heredoc is itself nested in command substitution ($(cat <<'EOF' ... EOF)); the plain
# redirect-to-file form does not trip it. Confirmed by bisection against the sibling mutant.
set -eu

f="cmd/scd/verbs.go"
[ -f "${f}" ] || { echo "g-disp-f-overfit-to-the-fifteen: ${f} missing" >&2; exit 1; }

tmp_regex_before="$(mktemp)"
tmp_regex_after="$(mktemp)"
tmp_classify_before="$(mktemp)"
tmp_classify_after="$(mktemp)"
trap 'rm -f "${tmp_regex_before}" "${tmp_regex_after}" "${tmp_classify_before}" "${tmp_classify_after}"' EXIT

cat > "${tmp_regex_before}" <<'BEFORE_EOF'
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

# The lookup table is appended to the tail of the regex substitution (package-level, right after the
# reverted looksLikeCalculation and before documentSignal) rather than inserted inside any function body —
# a var declared inside a function is function-scoped and classifyAskKind would fail to compile with
# "undefined: overfitFifteen".
cat > "${tmp_regex_after}" <<'AFTER_EOF'
var calculationSignal = regexp.MustCompile(`square root` + // MUTANT g-disp-f-overfit-to-the-fifteen: general clause left broken, exactly as census-narrowing-regresses
	`|\d+\s*(times|plus|minus|divided by|multiplied by|[+\-*/])\s*\d+` +
	`|\b(calculate|compute)\b`)

func looksLikeCalculation(q string) bool {
	return calculationSignal.MatchString(q)
}

// overfitFifteen — MUTANT g-disp-f-overfit-to-the-fifteen: a literal table of G-DISP-f's ORIGINAL 15
// fixture strings (pre-24DISP-P2), lowercased verbatim, so this mutant passes the OLD exam by naming the
// exam rather than fixing the underlying shape. Deliberately does not cover 24DISP-P2's 6 added rows.
var overfitFifteen = map[string]bool{
	"what is stated about how sensor 3-1 was provisioned?":             true,
	"does the corpus mention part number 220-14?":                      true,
	"what happened during the maintenance window on 2026-03-11?":       true,
	"who signed off on revision 4-2 of the enclosure spec?":            true,
	"was the report filed by the vendor ever reviewed?":                true,
	"did anyone calculate the tolerance stack-up for this batch?":      true,
	"how was the offset originally computed, according to the log?":   true,
	"what does page 12-13 of the manual say about torque limits?":     true,
	"is there a draft report anywhere in the corpus about the recall?": true,
	"what's referenced by ticket 88-4 in the change log?":              true,
	"who prepared the document referenced on line 7-9?":                true,
	"what time did the compute node reboot?":                           true,
	"does the appliance say anything about batch 100-200?":             true,
	"what's the difference in firmware between build 12 and build 13?": true,
	"was the incident on 09-21 ever escalated?":                        true,
}
AFTER_EOF

cat > "${tmp_classify_before}" <<'BEFORE_EOF'
func classifyAskKind(question string) envelope.Kind {
	q := strings.ToLower(question)
	if looksLikeCalculation(q) {
BEFORE_EOF

cat > "${tmp_classify_after}" <<'AFTER_EOF'
func classifyAskKind(question string) envelope.Kind {
	q := strings.ToLower(question)
	if overfitFifteen[q] { // MUTANT g-disp-f-overfit-to-the-fifteen: special-cases exactly G-DISP-f's original 15 fixture strings instead of fixing the general clause
		return envelope.Answer
	}
	if looksLikeCalculation(q) {
AFTER_EOF

for pair in "${tmp_regex_before}|${tmp_regex_after}" "${tmp_classify_before}|${tmp_classify_after}"; do
    bfile="${pair%%|*}"
    afile="${pair#*|}"
    before=$(cat "${bfile}")
    after=$(cat "${afile}")
    count=$(BEFORE="${before}" perl -0777 -ne 'my $c = () = /\Q$ENV{BEFORE}\E/g; print $c' "${f}")
    if [ "${count}" != "1" ]; then
        echo "g-disp-f-overfit-to-the-fifteen: expected exactly 1 occurrence of ${bfile}, got ${count} — ROTTED" >&2
        exit 1
    fi
    BEFORE="${before}" AFTER="${after}" perl -0777 -pi -e 's/\Q$ENV{BEFORE}\E/$ENV{AFTER}/' "${f}"
done

if [ "$(grep -cF 'MUTANT g-disp-f-overfit-to-the-fifteen' "${f}")" != "3" ]; then
    echo "g-disp-f-overfit-to-the-fifteen: expected exactly 3 markers (regex, classify branch, table), got a different count" >&2
    exit 1
fi
if ! buildout=$(go build ./cmd/scd/... 2>&1); then
    echo "g-disp-f-overfit-to-the-fifteen: the mutated tree DOES NOT COMPILE" >&2
    echo "${buildout}" >&2
    exit 1
fi
echo "g-disp-f-overfit-to-the-fifteen: applied and compiles"

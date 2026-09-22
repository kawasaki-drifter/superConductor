#!/usr/bin/env sh
# MUTANT (G-DISP-f, "overfit-to-the-fifteen") — CONTRACT.md §3: "a mutation that special-cases exactly the
# 15 fixture strings ... rather than fixing the general clause; if this mutant is indistinguishable from a
# correct fix by --apply-all, that is itself a recorded hole (§2), not a false pass."
#
# This is NOT a normal acceptance mutant that must turn G-DISP-f red. It is a deliberate probe of the
# CONTRACT's own §2 hole ("a future implementation could in principle overfit these exact 15 strings and
# still misroute a 16th realistic phrasing this exam never tries"). It reverts calculationSignal to the
# SAME broken pre-24DISP-P1 shape as g-disp-f-census-narrowing-regresses.sh (so the general clause is
# genuinely NOT fixed), then adds a literal lookup table matching G-DISP-f's own 15 fixture strings verbatim
# and short-circuits classifyAskKind to `answer` for exactly those. A real implementation would fix the
# clause; this one fixes the exam. If G-DISP-f stays GREEN under this mutation, that is the hole, measured
# mechanically rather than asserted — record the runner's actual verdict in REVIEW-*.md, do not paper over
# it as a runner defect.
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
	`|\d+\s+(times|plus|minus|divided by|multiplied by|[+\-*/])\s+\d+` +
	`|\b(calculate|compute)\b.{0,25}?\d` +
	`|\d.{0,25}?\b(calculate|compute)\b`)
BEFORE_EOF

# The lookup table is appended to the tail of the regex substitution (package-level, right after
# calculationSignal's var block and before looksLikeCalculation) rather than inserted inside any function
# body — a var declared inside a function is function-scoped and classifyAskKind would fail to compile with
# "undefined: overfitFifteen".
cat > "${tmp_regex_after}" <<'AFTER_EOF'
var calculationSignal = regexp.MustCompile(`square root` + // MUTANT g-disp-f-overfit-to-the-fifteen: general clause left broken, exactly as census-narrowing-regresses
	`|\d+\s*(times|plus|minus|divided by|multiplied by|[+\-*/])\s*\d+` +
	`|\b(calculate|compute)\b`)

// overfitFifteen — MUTANT g-disp-f-overfit-to-the-fifteen: a literal table of G-DISP-f's own 15 fixture
// strings, lowercased verbatim, so this mutant passes the exam by naming the exam rather than fixing the
// underlying shape.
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
	if overfitFifteen[q] { // MUTANT g-disp-f-overfit-to-the-fifteen: special-cases exactly G-DISP-f's 15 fixture strings instead of fixing the general clause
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

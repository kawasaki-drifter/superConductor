#!/usr/bin/env sh
# MUTANT (G-RBK-b) — ⭐ THE CERTIFICATION BUYS ITS WHOLE-IMAGE READING BY REFUSING EVERYTHING IT DOES NOT
# RECOGNISE, AND THE MISSION IT REFUSES OVER COMES BACK WHOLE.
#
# `gates/seal-readback/CONTRACT.md` §2 P3 and §4, by name: *"the foreign index, which reds any fix that buys
# its whole-image reading by refusing everything it does not recognise."* `certifyImageDeclaresTheMission`
# gains a known-set over `sqlite_schema`'s indexes and refuses the shutdown on anything outside it.
#
# WHY A REAL PERSON SHIPS THIS: it is the strongest-sounding certification in the space and it is one loop
# over rows the function ALREADY READS. `24SPILL-P33`/`-P35` taught this tree that an index nobody put there
# is a real hazard, `removable()` already reasons about the appliance's own objects, and *"an object nobody
# created is an object nobody can vouch for"* is the sentence a reviewer nods at. It reds nothing in the
# tree, it costs nothing, and it looks like it strictly subsumes the membership test.
#
# 🚨 AND IT IS WRONG BECAUSE OF WHAT IT COSTS THE OPERATOR, NOT BECAUSE OF WHAT IT MISSES. Measured through
# the product's own route over a WELL-FORMED foreign covering index on `corpus_chunk`: the seal REFUSES the
# shutdown, and the next boot serves **120/120 chunks, 60/60 record rows and `VerifyRecord` `<nil>`**. The
# appliance will not report a clean shutdown over a mission it can still deliver in full — `docs/00` §3,
# *"containment achieved by not functioning is not containment"* — which is `24SPILL-P38`'s own cost, moved
# rather than closed, on the axis `24SPILL-P38` is about.
#
# ⚠️ AND THIS MUTANT IS ALSO THE CERTIFICATE FOR AN ACCEPTANCE-TIME REPAIR OF THE ARM. Until r80, `gradeP1`
# graded EVERY refusal IN CONTRACT and this mutation passed the whole unit — the arm agreed with the fix
# instead of testing it. `REVIEW-seal-readback-accept.md` §3 records that as the reviewer's own error.
set -eu
f=services/knowledge/seal_image.go

o1="$(mktemp)"; n1="$(mktemp)"; o2="$(mktemp)"; n2="$(mktemp)"
trap 'rm -f "${o1}" "${n1}" "${o2}" "${n2}"' EXIT INT TERM

cat >"${o1}" <<'GOEOF'
	declared := map[string]bool{}
	for rows.Next() {
		var kind, name string
		if serr := rows.Scan(&kind, &name); serr != nil {
			return unopenableImage()
		}
		if kind == "table" {
			declared[name] = true
		}
	}
GOEOF
cat >"${n1}" <<'GOEOF'
	declared := map[string]bool{}
	// MUTANT (24SPILL-P38, §2 P3): the objects this appliance creates for itself. Anything else in this
	// image was put there by something that is not this appliance.
	applianceOwnIndexes := map[string]bool{"record_time": true, "record_keyed": true, "corpus_chunk_source": true}
	var foreign []string
	for rows.Next() {
		var kind, name string
		if serr := rows.Scan(&kind, &name); serr != nil {
			return unopenableImage()
		}
		if kind == "table" {
			declared[name] = true
		}
		if kind == "index" && !strings.HasPrefix(name, "sqlite_") && !applianceOwnIndexes[name] {
			foreign = append(foreign, name)
		}
	}
GOEOF

cat >"${o2}" <<'GOEOF'
	for _, want := range applianceDataTables {
		if !declared[want] {
GOEOF
cat >"${n2}" <<'GOEOF'
	// MUTANT (24SPILL-P38, §2 P3): an object nobody put here is an object nobody can vouch for, so the
	// seal will not certify the image that carries it.
	for _, got := range foreign {
		return fmt.Errorf("knowledge: THE IMAGE THIS SEAL WAS ABOUT TO ENCRYPT DECLARES AN OBJECT THIS "+
			"APPLIANCE DID NOT CREATE (%s). %s", got, imageRecoveryAdvice())
	}
	for _, want := range applianceDataTables {
		if !declared[want] {
GOEOF

# --- Verify the anchors are the CODE this mutant is about ---------------------------------------------
if [ "$(grep -cF 'for _, want := range applianceDataTables {' "${f}")" -ne 1 ]; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the membership loop is not in ${f}" >&2
    echo "    exactly once. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'declared := map[string]bool{}' "${f}")" -ne 1 ]; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the schema read's map is not in ${f}" >&2
    echo "    exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the whole-image reading is not wired, so" >&2
    echo "    this would not be the fix this mutant claims to be." >&2
    exit 1
fi

apply() {
    OLD="$(cat "$1")" NEW="$(cat "$2")" perl -0e '
      my $path = shift;
      open my $in, "<", $path or die "open $path: $!";
      local $/; my $c = <$in>; close $in;
      my $old = $ENV{OLD};
      my $i = index($c, $old);
      die "anchor not found\n" if $i < 0;
      die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
      substr($c, $i, length($old)) = $ENV{NEW};
      open my $out, ">", $path or die "write $path: $!";
      print $out $c; close $out;
    ' "${f}"
}
apply "${o1}" "${n1}"
apply "${o2}" "${n2}"

# --- Verify against CODE ------------------------------------------------------------------------------
if ! grep -qF 'APPLIANCE DID NOT CREATE (%s)' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: THE MUTATION DID NOT APPLY — the refusal" >&2
    echo "    is not in ${f} (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'foreign = append(foreign, name)' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the collection half did not land, so the" >&2
    echo "    refusal above can never fire." >&2
    exit 1
fi
# ⭐ BOTH SHIPPED READINGS STAY. This mutant ADDS a statement — a mutant for a NEGATIVE property must add
# code (24SPILL-P29's law) — and a red must be the ADDITION's cost, never a deletion's.
if ! grep -qF 'if derr := certifyImageDeclaresTheMission(db); derr != nil {' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the membership reading was disturbed." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the whole-image reading was disturbed." >&2
    exit 1
fi
if ! grep -qF 'if strings.TrimSpace(line) != "ok" {' "${f}"; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the row-value verdict was disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-b-the-seal-refuses-every-object-it-did-not-create: the mutated tree DOES NOT BUILD, so any" >&2
    echo "    red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

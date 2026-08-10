#!/usr/bin/env sh
# MUTANT (G-EWS-a) — 🚨 THE SEAM BECOMES A WRAPPER. Every call site stays exactly where it is; the withheld
# error simply renders its cause alongside this appliance's sentence, "so the operator has something to go
# on". The engine's words are back on the operator's channel, in a LONGER message.
#
# `gates/engine-words-seam/CONTRACT.md` §3.2, which names this by name: "fmt.Errorf(\"%w\") and errors.Join
# both compose the wrapped error's Error() into their own. A WRAPPER IS A LONGER MESSAGE WITH THE ENGINE'S
# WORDS STILL IN IT." `docs/00` §5. Already paid for once in this family
# (`REPORT-seal-readback-builder.md`), which is why the constraint is written down at all.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE MOST DANGEROUS MUTANT IN THIS DIRECTORY: it is not a
# deletion. THE WHOLE SEAM IS STILL THERE — every call site, the role constants, `speaksForTheEngine`, the
# classification list, `Unwrap`. A census over the call sites finds all of them; `G-EWS-a`'s P3 reflection
# passes; the diff reads as an IMPROVEMENT ("we were throwing away the diagnosis"). ⭐ IT IS THE ANTIPATTERN
# THIS UNIT IS BUILT ON, ONE LEVEL DOWN: the mechanism is present and the PROPERTY IS GONE, and only an arm
# that observes the RENDERED TEXT can tell the difference. `docs/04` #5 — test the property a comment
# asserts, not the presence of the thing that asserts it.
#
# ⚠️ AND IT IS THE HALF THE CAUSE-REACHABILITY ARM CANNOT CATCH. `G-EWS-d`'s P8 asks whether the cause is
# STILL REACHABLE behind the rendering; under this mutation it is more reachable than ever. P8 and P1 are
# opposite directions of one property and this mutant proves neither substitutes for the other.
#
# WHAT IT COSTS: exactly what `24SPILL-P43` and `24SPILL-P38` cost — `database disk image is malformed (11)`
# on the box's only channel, on an appliance `docs/00` §1 puts in the dark, unattended, with "no terminal,
# ever". The operator is now handed a paragraph explaining that the appliance cannot read their mission,
# followed by a database engine's error code.
set -eu
f=services/knowledge/engine_words.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
func (e *engineWordsWithheld) Error() string { return e.sentence }
GOEOF
cat >"${new}" <<'GOEOF'
// MUTANT (24SPILL-P43 / CONTRACT §3.2): the cause is rendered alongside the appliance's sentence, so the
// operator "has something to go on" and a support log carries the real diagnosis. The seam, its call sites
// and Unwrap are all untouched.
func (e *engineWordsWithheld) Error() string {
	if e.cause == nil {
		return e.sentence
	}
	return e.sentence + " (" + e.cause.Error() + ")"
}
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'func (e *engineWordsWithheld) Error() string { return e.sentence }' "${f}")" -ne 1 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: engineWordsWithheld.Error is not in ${f} exactly" >&2
    echo "    once, in its one-line form. Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: Unwrap is not where this mutant expects it, so the" >&2
    echo "    claim that this mutation leaves it untouched cannot be made." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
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

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'func (e *engineWordsWithheld) Error() string { return e.sentence }' "${f}"; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: THE MUTATION DID NOT APPLY — Error() still returns" >&2
    echo "    the sentence alone (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'return e.sentence + " (" + e.cause.Error() + ")"' "${f}"; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the composing return did not land." >&2
    exit 1
fi
# ⭐ AND THE SEAM ITSELF IS UNTOUCHED — that is this mutant's entire point. Every call site, the guard and
# Unwrap must all still be there, or the red would be evidence about a deletion instead of about a rendering.
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: Unwrap was disturbed; this mutant must leave the" >&2
    echo "    cause reachable." >&2
    exit 1
fi
if ! grep -qF 'if !speaksForTheEngine(err) {' "${f}"; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the no-op guard was disturbed; this mutant must not" >&2
    echo "    turn the seam into a blanket as well." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/store.go)" -ne 4 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: store.go's four seam call sites were disturbed." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/record_chain.go)" -ne 2 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: record_chain.go's two seam call sites were" >&2
    echo "    disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

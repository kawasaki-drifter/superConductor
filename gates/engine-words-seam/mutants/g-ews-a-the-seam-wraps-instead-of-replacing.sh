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

# ⭐ RE-AUTHORED 2026-08-11 (REVIEW-r84). ROT CLASS: **A FIXTURE-SCALED CONSTANT**, and it is the reviewer's.
# The over-apply checks below used to read `grep -cF 'withheldEngineWords(' store.go -ne 4`. `43c5e069`
# (the 24SPILL-P47 fix) installed a FIFTH seam call site at `store.go:227` — a legitimate widening of exactly
# the class this unit exists to enforce — and this mutant ROTTED, silently, in the same commit that made the
# property stronger. It then survived a seven-mutant pass, a repair and an acceptance unnoticed (H-b85-2).
# ⭐ A COUNT OF A PRODUCT IDIOM IS AN ASSERTION THAT THE IDIOM WILL NEVER BE USED AGAIN, and every law this
# family has earned — *give the class one home*, *a fix at one site is a hypothesis about a class* — is an
# instruction to use it again. Bumping 4 to 5 would re-arm the trap for the sixth call site.
# THE REPAIR IS THE PROPERTY THE CONSTANT WAS STANDING IN FOR: this mutant edits engine_words.go and NOTHING
# ELSE, so the honest question is not *how many* call sites there are but whether THIS MUTATION DISTURBED
# THEM — asked of the files themselves, against HEAD, with no number in it at all.
# ⚠️ AND THE FLOOR IS NOT DECORATION: `git diff --quiet` over a file with zero call sites passes, so a
# refactor that moved the seam out of store.go entirely would leave this check green while asserting nothing.
# The floor is what makes the undisturbed-ness mean something. It is a `>= 1`, never an `== N`.
sites_store="$(grep -cF 'withheldEngineWords(' services/knowledge/store.go)"
sites_chain="$(grep -cF 'withheldEngineWords(' services/knowledge/record_chain.go)"
if [ "${sites_store}" -lt 1 ] || [ "${sites_chain}" -lt 1 ]; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the seam is installed at ${sites_store} site(s) in" >&2
    echo "    store.go and ${sites_chain} in record_chain.go. With none in a file, 'this mutation left the" >&2
    echo "    call sites undisturbed' is a claim about nothing. Re-author against the current shape." >&2
    exit 1
fi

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
if ! git diff --quiet HEAD -- services/knowledge/store.go services/knowledge/record_chain.go; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the seam's call sites were disturbed — this mutant" >&2
    echo "    edits engine_words.go and nothing else, so a red must be about the RENDERING and not about a" >&2
    echo "    call site that came off. Changed:" >&2
    git diff --name-only HEAD -- services/knowledge/store.go services/knowledge/record_chain.go >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-a-the-seam-wraps-instead-of-replacing: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

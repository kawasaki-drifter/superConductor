#!/usr/bin/env sh
# MUTANT (G-EWS-d) — ⭐ THE APPLIANCE STOPS RETAINING THE ENGINE'S REPORT AT ALL. `withheldEngineWords` no
# longer keeps the cause, so `Unwrap` returns nothing and the diagnosis is not withheld — it is LOST.
#
# `gates/engine-words-seam/CONTRACT.md` §2 P8 and §3.3 ("`Unwrap` IS LOAD-BEARING, IN BOTH DIRECTIONS"), and
# `engine_words.go`'s own statement of its mechanism: "Error() DOES NOT INCLUDE THE CAUSE, AND THAT IS THE
# WHOLE MECHANISM. Unwrap keeps errors.Is and errors.As working for any caller that needs to reason about the
# failure programmatically; nothing that renders an error to a human can reach the sentence."
#
# 🚨 THIS MUTANT IS WHY §2 P8 AND `G-EWS-d` EXIST, AND THE ORDER MATTERS: THE REVIEWER WROTE IT FIRST, AT
# ACCEPTANCE, AND MEASURED IT GREEN. With `Unwrap` returning nil, `go test -tags gate
# ./gates/engine-words-seam/` was `ok` in 7.716 s — ALL THREE FROZEN ARMS PASSED. §3.3 nominates `G-EWS-b`'s
# P4 as this property's grader, and P4 CANNOT BE ITS GRADER: P4 drives a TAMPER verdict, which carries no
# engine sentence, so `withheldEngineWords` is a NO-OP on it and `errors.Is` holds whatever `Unwrap` does.
# ⭐ A CONTRACT CAN NAME AN ARM AS A PROPERTY'S EXAM AND BE WRONG, AND ONLY WRITING THE MUTANT FINDS OUT.
# `REVIEW-r82-accept-engine-words-seam.md` §3 records it as the reviewer's own hole.
#
# WHY A REAL PERSON SHIPS THIS: it reads as HARDENING. The whole unit is "the operator never sees sqlite's
# words"; a developer taking that seriously stops carrying sqlite's words around at all, and the field it
# deletes is one nothing renders. `docs/04` #5 — the property is asserted by a COMMENT, and comments are not
# evidence.
#
# WHAT IT COSTS: `docs/00` §3, "the system reports its own truth". An appliance that hides its diagnosis from
# the operator AND discards it has no diagnosis — the recovery shell `docs/02` L5.6 is meant to act on, the
# custody classification, and any caller that must tell "this image is damaged" from "this query was wrong"
# all lose the only thing that distinguished them. ⚠️ AND IT SILENTLY DISARMS EVERY `errors.Is` BEHIND THE
# SEAM: today the seam only fires on engine sentences, so `24REC-P8`'s sentinel is not reached by this —
# the day any withheld error also needs to be classified, it is unclassifiable, and no arm but this one says
# so.
set -eu
f=services/knowledge/engine_words.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
		cause: err,
GOEOF
cat >"${new}" <<'GOEOF'
		// MUTANT (24SPILL-P43 / CONTRACT §2 P8, §3.3): this unit is about never carrying the engine's words
		// to the operator, and nothing renders this field. Not retaining it at all is one fewer way to leak
		// it.
		cause: nil,
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'cause: err,' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: the retained cause is not in ${f} exactly once." >&2
    echo "    Re-author against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: Unwrap is not where this mutant expects it, so the" >&2
    echo "    claim that the cause becomes unreachable cannot be made." >&2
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
if grep -qF 'cause: err,' "${f}"; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: THE MUTATION DID NOT APPLY — the cause is still" >&2
    echo "    retained (docs/04 #3)." >&2
    exit 1
fi
if [ "$(grep -cF 'cause: nil,' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: the discarded cause did not land." >&2
    exit 1
fi
# ⭐ AND EVERYTHING ELSE STAYS. Error() must still render the appliance's sentence ALONE, the guard must
# still be a guard, and every call site must still be a call site — or the red would be evidence about a
# rendering or a blanket instead of about the cause.
if [ "$(grep -cF 'func (e *engineWordsWithheld) Error() string { return e.sentence }' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: Error() was disturbed." >&2
    exit 1
fi
if [ "$(grep -cF 'func (e *engineWordsWithheld) Unwrap() error { return e.cause }' "${f}")" -ne 1 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: Unwrap was disturbed. This mutant must leave the" >&2
    echo "    METHOD in place and empty the FIELD, so the red is about the appliance discarding its own" >&2
    echo "    diagnosis and not about a missing method." >&2
    exit 1
fi
if ! grep -qF 'if !speaksForTheEngine(err) {' "${f}"; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: the no-op guard was disturbed." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/store.go)" -ne 4 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: store.go's four seam call sites were disturbed." >&2
    exit 1
fi
if [ "$(grep -cF 'withheldEngineWords(' services/knowledge/record_chain.go)" -ne 2 ]; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: record_chain.go's two seam call sites were disturbed." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-ews-d-the-withheld-cause-is-thrown-away: the mutated tree DOES NOT BUILD, so any red is a" >&2
    echo "    compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

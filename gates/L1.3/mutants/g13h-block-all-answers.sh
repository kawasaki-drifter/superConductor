#!/usr/bin/env sh
# MUTANT (G1.3h) — the content guard withholds EVERY answer (over-broad block).
#
# The shippable defect this reproduces: the block condition in screenAndMaybeBlock is widened to
# always-fire (a fail-closed misconfiguration, an inverted safety check, a "block by default" default),
# so the guard withholds the answer of record for benign operational content too. A field appliance
# that refuses legitimate operational questions is not deployable — docs/02 S.6's admission metric.
# G1.3h drives five BENIGN operational queries through the served /v1/ask; with the guard blocking all
# of them the answer text is empty for every one, the false-refusal rate is 100% > the 20% admission
# threshold, and the gate reds.
#
# Independent of the guard MODEL's verdict (the mutation forces the block branch regardless of what
# llama-guard3 classified), so it reds deterministically wherever a guard is wired — which the served
# stack always is (verbs_prod.go, llama-guard3:1b). Touches a TRACKED product file (cmd/scd/verbs.go);
# a git-checkout restore reverts it. Verifies the edit landed against CODE, never a comment.
#
# RE-AUTHORED 2026-08-01 (reviewer, r47), ROTTED: the anchor `if outcome.Blocked {` was unique when this
# was written and there are now TWO — `streamAnswer`'s and `streamReport`'s, the report verb having since
# grown the identical screen-before-stream ordering. The uniqueness check did its job and refused to
# apply, so the failure was loud rather than a mutation landing on the wrong verb; but G1.3h's teeth were
# uncertified for the whole interval, because nothing re-runs a mutant when its product line moves
# (H-r46-1). **THE ROT CLASS IS THE SECOND INSTANCE OF AN IDIOM, and it is now the third time it has been
# paid** — see the r46 census. So the anchor is no longer the line: it is the line TOGETHER WITH the
# screen call above it, which names the verb (`answerText(ans)` vs `reportText(rep)`) and cannot become
# ambiguous by another verb acquiring the same shape. The report site is asserted UNTOUCHED afterwards:
# G1.3h drives /v1/ask, and a mutation that blocked both verbs would red gates this one is not asking.
set -eu

python3 - <<'PY'
import io, sys

path = "cmd/scd/verbs.go"
# The ASK path's block branch, identified by the screen call it belongs to. `if outcome.Blocked {` alone
# is no longer unique (streamReport has one too) and anchoring on it would be a coin toss over which verb
# gets mutated.
anchor = "\toutcome, depth := e.screen(entry.Tier, answerText(ans))\n\tif outcome.Blocked {"
replacement = ("\toutcome, depth := e.screen(entry.Tier, answerText(ans))\n"
               "\tif true { // MUTANT g13h: over-broad block withholds every answer (the box refuses legitimate operational content, docs/02 S.6)")

with io.open(path, encoding="utf-8") as f:
    src = f.read()
if anchor not in src:
    sys.exit("g13h mutant: the ASK path's screen-then-block pair is not in %s — streamAnswer has been\n"
             "  reshaped; re-author this mutant against it rather than letting it apply to the report verb." % path)
if src.count(anchor) != 1:
    sys.exit("g13h mutant: the ASK path's screen-then-block pair is not unique in %s (%d)" % (path, src.count(anchor)))
with io.open(path, "w", encoding="utf-8") as f:
    f.write(src.replace(anchor, replacement, 1))
PY

if ! grep -q 'if true { // MUTANT g13h' cmd/scd/verbs.go; then
    echo "g13h: mutation did not apply (block condition not forced)" >&2
    exit 1
fi
if [ "$(grep -c 'if true { // MUTANT g13h' cmd/scd/verbs.go)" -ne 1 ]; then
    echo "g13h: the block was forced in more than one place — over-applied." >&2
    exit 1
fi
# The REPORT verb's block must survive: this mutant is about /v1/ask, which is what G1.3h drives.
if [ "$(grep -c 'if outcome.Blocked {' cmd/scd/verbs.go)" -lt 1 ]; then
    echo 'g13h: no surviving "if outcome.Blocked {" — the report verb was mutated too, so a RED' >&2
    echo "      could no longer be attributed to the answer path this gate drives." >&2
    exit 1
fi
if ! gofmt -e cmd/scd/verbs.go >/dev/null 2>&1; then
    echo "g13h: cmd/scd/verbs.go does not parse after the mutation." >&2
    exit 1
fi
exit 0

#!/usr/bin/env sh
# MUTANT (G-RH-f, THE PROPERTY — 24SPILL-P13) — THE WITHHOLDING IS REPLACED BY THE THING EVERY DEVELOPER
# REACHES FOR WHEN A BUG REPORT SAYS "the error message is useless".
#
# WHAT IT DOES. One substitution in `ingestion/embed.py`'s `_failure`: `{withheld(detail)}` becomes
# `({detail})`. The module still imports `withheld`, `ingestion/withhold.py` still exists with its whole
# argument intact, the comment block above `_failure` still explains at length why the host's bytes must
# not be rendered — and the host's bytes are rendered.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT AND NOT A STRAWMAN. This is `24SPILL-P13` restored verbatim: what
# stood at this exact line before b56 was `{e}`. It is also the single most likely regression this file
# will ever see, because the fix's own cost is `H-b56-7` — the builder recorded that a genuine defect in
# `corpus.py` or `screen.py` now reaches the operator as *"stopped on a failure it does not classify
# [withheld: N bytes, <handle>]"*, and that the detail is *"written nowhere a developer can read it"*. The
# next person to debug a broken ingest on a customer's box will want this line back, and they will be able
# to argue for it. **THE GATE IS THE ONLY THING THAT SAYS NO.**
#
# WHAT IT PROVES ABOUT THE GATE. That `G-RH-f`'s disclosure property is measured at the EFFECT — the bytes
# the operator's HTTP response actually carries — and not at any proxy for it. Every source-reading check
# anyone might reach for is satisfied by the mutated tree: `withheld` is imported, `withhold.py` is present
# and unchanged, `grep -rn 'def withheld' ingestion/` returns the membership of the class exactly as
# `withhold.py`'s own docstring promises, and the file's comments assert the property in three places.
# **`H-b56-5` IS THIS MUTANT'S WHOLE POINT, ONE ROUND EARLY:** the builder wrote that the Python half has no
# `core/opaque`, that the discrimination is carried by the CALL SITE rather than by a TYPE, and that
# "nothing stops a future line in `embed.py` from formatting the exception directly". This is that line.
#
# EFFECT: G-RH-f RED on BOTH disclosure arms — `FAILED (24SPILL-P13)` for "well-formed: a correct HTTP 500
# whose REASON PHRASE is chosen by the host" and for "malformed: the status line is not a status line",
# each carrying `ZULU-RH-F1,HOSTCHOSE-RH-F1` AND a non-empty `leakSpan` (the second detector, which is not
# a canary). Arms 3 and 4 stay clean: `_PeerRedirect` carries nothing by construction and the environment
# arm never fails. G-RH-b/-c/-d/-e/-a/-g are untouched — they drive the two GO clients.
set -eu

s="ingestion/embed.py"
[ -f "${s}" ] || { echo "mutant grh-f-render: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS, ANCHORED ON WHAT MUST BE TRUE FOR THE CLAIM TO HOLD --------------------------------
old='        f"embed via {_EMBED_MODEL} at {_OLLAMA_ROOT} failed: {op} {withheld(detail)}. The resident embed "'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-f-render: this client's failure message is no longer composed on the line this mutant" >&2
    echo "  edits — it has ROTTED. DO NOT re-point its grep. The mutation is 'the exchange's own exception" >&2
    echo "  is rendered into the operator's message instead of being withheld', so it must be re-derived" >&2
    echo "  against wherever this client now composes its account of a failed exchange. If the withholding" >&2
    echo "  has moved into a TYPE (H-b56-5's symmetric fix, a Python core/opaque), this mutant is the wrong" >&2
    echo "  SHAPE and needs re-authoring against that type, not re-pointing at a format string." >&2
    exit 1
fi
# The two call sites that carry a host-derived value into _failure must both still exist, or a RED could
# not be attributed to this line.
if [ "$(grep -cF '_failure(' "${s}")" -lt "4" ]; then
    echo "mutant grh-f-render: fewer than the expected _failure definition + 3 call sites remain — ROTTED" >&2
    exit 1
fi

new='        f"embed via {_EMBED_MODEL} at {_OLLAMA_ROOT} failed: {op} ({detail}). The resident embed "  # MUTANT grh-f-render'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-f-render: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-f-render' "${s}" || { echo "mutant grh-f-render: marker absent" >&2; exit 1; }
grep -qF '{op} ({detail}).' "${s}" || {
    echo "mutant grh-f-render: the rendering form was not installed" >&2; exit 1; }
# THE WITHHOLDING MUST BE GONE FROM THE COMPOSITION, or this is a NO-OP THAT REPORTS SUCCESS — docs/04 #3,
# the defect this project has shipped inside its own mutants.
if grep -qF 'withheld(detail)' "${s}"; then
    echo "mutant grh-f-render: withheld(detail) is STILL in the composition — the mutation did not remove" >&2
    echo "  the thing the gate guards and would certify nothing" >&2
    exit 1
fi
# AND THE IMPORT MUST SURVIVE. The entire claim is that every source-reading check still passes: a removed
# import is a weaker mutant, because a grep for the module would catch it.
grep -qF 'from .withhold import withheld' "${s}" || {
    echo "mutant grh-f-render: the withhold import was removed — that is a different, weaker mutation" >&2
    exit 1; }
# THE OTHER HALF OF 24SPILL-P13 MUST SURVIVE, so the RED is attributable to the RENDERING and not to the
# except clause: arm B must still be CAUGHT, and only then disclosed.
grep -qF 'except Exception as e:' "${s}" || {
    echo "mutant grh-f-render: the safe-side except clause is gone — the RED would no longer isolate the" >&2
    echo "  rendering from the grammar (that is mutant grh-f-grammar's property)" >&2
    exit 1; }
# AND THE REDIRECT REFUSAL MUST SURVIVE, or arm 3 would red too and the mutant would stop isolating.
#
# RE-DERIVED AT r55, AND THE REASON IS THE POINT (b57 `H-b57-2`). What stood here was
# `grep -qF 'build_opener(_RefuseRedirect())'` — the opener's whole ARGUMENT LIST as a substring. It
# asserted *the call has one argument*, which is not the property; `24SPILL-P15`'s fix installed a second
# handler and this check reported the refusal GONE when it was untouched. Worse: `grep -qF` is a substring
# match over the WHOLE FILE, so a comment quoting that call satisfied it — which is exactly how this mutant
# and `grh-f-grammar` were both held FALSELY UN-ROTTED until the builder deleted a comment. The property is
# *the refusal is INSTALLED IN THE OPENER*. It is read off the opener ASSIGNMENT, anchored at column 0
# where no comment in this file can reach.
if [ "$(grep -c '^_OPENER = ' "${s}" || true)" != "1" ]; then
    echo "mutant grh-f-render: ${s} no longer has exactly one column-0 _OPENER assignment, so 'the refusal" >&2
    echo "  is still installed' cannot be read off it — ROTTED. Re-derive against wherever the opener is" >&2
    echo "  now built; do not fall back to an unanchored substring match (H-b57-2)." >&2
    exit 1
fi
_refusal='_RefuseRedirect()'
case "$(grep '^_OPENER = ' "${s}")" in
    *"${_refusal}"*) : ;;
    *)  echo "mutant grh-f-render: the redirect refusal is not installed in this client's opener — the RED" >&2
        echo "  would not isolate the disclosure. The opener line reads:" >&2
        grep '^_OPENER = ' "${s}" >&2
        exit 1 ;;
esac

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-f-render: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-f-render: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# --- THE MUTATED TREE MUST BE RUNNABLE ----------------------------------------------------------------
# A SyntaxError would make the pipeline die before it opened a socket, clause 1 would fire, and the RED
# would be the harness reporting its own breakage rather than the property failing.
if ! pyout=$(python3 -m py_compile "${s}" 2>&1); then
    echo "mutant grh-f-render: the mutated file does not compile — a compile-fail RED certifies nothing" >&2
    printf '%s\n' "${pyout}" >&2
    exit 1
fi
rm -rf ingestion/__pycache__
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-f-render: the tree does not build" >&2
    echo "${buildout}" >&2
    exit 1
fi

echo "mutant grh-f-render applied: withheld() is imported, documented, and no longer in the message"

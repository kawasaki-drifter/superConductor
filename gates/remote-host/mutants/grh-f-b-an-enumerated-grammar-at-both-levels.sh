#!/usr/bin/env sh
# MUTANT (G-RH-f, THE PROPERTY — 24SPILL-P13 arm B) — THE `except` CLAUSE GOES BACK TO A LIST OF THE
# EXCEPTION TYPES ITS AUTHOR HAD HEARD OF, AT BOTH LEVELS.
#
# WHAT IT DOES. Two substitutions, one per level, and each is the exact text that stood there before b56:
#
#   ingestion/embed.py   `except Exception`  ->  `except (urllib.error.URLError, OSError, ValueError)`
#   ingestion/ingest.py  `except Exception`  ->  `except (IngestError, embed.EmbedError)`
#
# `http.client.BadStatusLine` derives from `HTTPException` -> `Exception` and from NONE of those, so a host
# whose status line is not a status line escapes both clauses, the pipeline dies unhandled, and
# `cmd/scd/provision_ingest.go`'s `lastLine()` puts the traceback's last line —
# `http.client.BadStatusLine: <the mission chunk verbatim>` — into the operator's 422 body. `docs/00` §5 is
# a hard rule with no channel exemption.
#
# **WHY IT IS TWO FILES, WHICH IS THE MEASUREMENT THIS MUTANT REALLY MAKES.** r54 applied each half ALONE
# and ran the gate:
#
#   embed.py's clause enumerated, ingest.py's left broad   ->  G-RH-f GREEN  (ok 2.235s)
#   both enumerated                                        ->  G-RH-f RED    (arm B, both canaries)
#
# `24SPILL-P13` was fixed in DEPTH — the seam's own clause AND the pipeline's outer clause — and the outer
# one absorbs the inner one's loss into a withheld message. So **NO SINGLE-FILE MUTATION OF THE GRAMMAR IS
# OBSERVABLE BY THIS GATE**, and a mutant that mutated one file would have been a no-op reporting success
# (`docs/04` #3) — the exact defect this project has shipped inside its own mutants three times. The two
# substitutions are ONE defect, not two: it is the same enumerated grammar, written by the same hand, at
# the two places that hand wrote it. Recorded here rather than split, because splitting it would produce
# two mutants of which neither reds.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `except Exception` reads as sloppy to every linter and most reviewers
# — `ruff`'s `BLE001` flags it by name — and the tidy-up that narrows it to "the errors we actually expect"
# is one of the most ordinary refactors in Python. **A REFUSAL PRESENT IS NOT A REFUSAL REACHED** is this
# repository's own first law, and this is it in the language the third client is written in.
#
# WHAT IT PROVES ABOUT THE GATE. That `G-RH-f`'s arm B measures the operator's ACTUAL 422 body through the
# real route, and not the seam's message in isolation. Nothing in `ingestion/` looks wrong under this
# mutation: every refusal string is still composed safely, `withheld()` is still called everywhere it was,
# and both clauses name real, plausible types. The disclosure happens in the gap BETWEEN the two files,
# which is the only place a per-file check cannot look.
#
# EFFECT: G-RH-f RED on `malformed: the status line is not a status line` with
# `***CARRIES THE HOST'S BYTES*** ZULU-RH-F1,HOSTCHOSE-RH-F1`. The well-formed arm stays CLEAN and is the
# in-file control: `HTTPError` IS a `URLError`, so it is still caught and still withheld — which is what
# makes this a statement about the GRAMMAR and not about the rendering (that is `grh-f-render`).
set -eu

e="ingestion/embed.py"
i="ingestion/ingest.py"
for f in "${e}" "${i}"; do
    [ -f "${f}" ] || { echo "mutant grh-f-grammar: ${f} missing" >&2; exit 1; }
done

# --- PRECONDITIONS ------------------------------------------------------------------------------------
#
# WHICH `except Exception` IS THE SUBJECT, DECIDED BY CODE AND NOT BY A COMMENT. `embed.py` has TWO: the
# exchange's, which is the one 24SPILL-P13 is about, and the vector-coercion one below it, which is a
# different failure and must be left exactly as it is. They are told apart by the CLAUSE THEY RAISE, so
# this mutant anchors on the pair (broad clause -> the exchange's own EmbedError) rather than on the
# comment that happens to sit between them. A comment is not evidence and it is not an anchor either.
raise_e='raise EmbedError(_failure("the HTTP exchange did not complete with a usable reply", e)) from None'
if [ "$(grep -cxF '    except Exception as e:' "${e}")" != "2" ]; then
    echo "mutant grh-f-grammar: ${e} no longer has exactly two broad except clauses (the exchange's and" >&2
    echo "  the vector coercion's) — ROTTED. DO NOT re-point this grep: the mutation is 'the safe side" >&2
    echo "  becomes an enumerated grammar', and it has to be re-derived against however this client now" >&2
    echo "  decides which failures it handles." >&2
    exit 1
fi
if [ "$(grep -cF "${raise_e}" "${e}")" != "1" ]; then
    echo "mutant grh-f-grammar: the exchange's own refusal is not raised exactly once in ${e}, so the two" >&2
    echo "  broad clauses cannot be told apart by code — ROTTED" >&2
    exit 1
fi
if [ "$(grep -cxF '    except Exception as e:' "${i}")" != "1" ]; then
    echo "mutant grh-f-grammar: ${i} does not have exactly one broad except clause — ROTTED, same reason" >&2
    exit 1
fi
# The narrow clause ABOVE the broad one in ingest.py is the text this mutation restores into it, so it has
# to still be there in the shape the mutation assumes.
grep -qxF '    except (IngestError, embed.EmbedError) as e:' "${i}" || {
    echo "mutant grh-f-grammar: ${i}'s enumerated clause is not the shape this mutant re-uses — ROTTED" >&2
    exit 1; }

# 1. The seam's clause stops being the safe side. Matched as (clause .. the exchange's own raise), so the
#    vector-coercion clause below it cannot be hit by accident.
RAISE="${raise_e}" perl -0777 -i -pe '
    s/^import urllib\.request$/import urllib.error  # MUTANT grh-f-grammar\nimport urllib.request/m
        or die "mutant grh-f-grammar: the urllib.error import could not be added\n";
    my $r = quotemeta($ENV{RAISE});
    s/    except Exception as e:(.*?$r)/    except (urllib.error.URLError, OSError, ValueError) as e:  # MUTANT grh-f-grammar$1/s
        or die "mutant grh-f-grammar: the seam substitution did not fire\n";
' "${e}"

# 2. The pipeline's outer clause stops being the safe side, so nothing below catches what escaped.
perl -0777 -i -pe '
    s/^    except Exception as e:$/    except (IngestError, embed.EmbedError) as e:  # MUTANT grh-f-grammar/m
        or die "mutant grh-f-grammar: the pipeline substitution did not fire\n";
' "${i}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
for f in "${e}" "${i}"; do
    grep -qF 'MUTANT grh-f-grammar' "${f}" || { echo "mutant grh-f-grammar: marker absent in ${f}" >&2; exit 1; }
done
# The EXCHANGE's clause must have narrowed and the VECTOR COERCION's must be untouched — exactly one broad
# clause left in the seam, and none at all one level up.
if [ "$(grep -cxF '    except Exception as e:' "${e}")" != "1" ]; then
    echo "mutant grh-f-grammar: ${e} should have exactly one broad clause left (the vector coercion's,"  >&2
    echo "  which this mutation must not touch) — the substitution hit the wrong clause or both" >&2
    exit 1
fi
if grep -qxF '    except Exception as e:' "${i}"; then
    echo "mutant grh-f-grammar: ${i} STILL has a broad except clause — the mutation is a NO-OP there and," >&2
    echo "  as r54 measured, one level alone leaves this gate GREEN" >&2
    exit 1
fi
grep -qF 'except (urllib.error.URLError, OSError, ValueError) as e:' "${e}" || {
    echo "mutant grh-f-grammar: the enumerated grammar was not installed in ${e}" >&2; exit 1; }
if [ "$(grep -cF 'except (IngestError, embed.EmbedError) as e:' "${i}")" != "2" ]; then
    echo "mutant grh-f-grammar: ${i} does not now carry the enumerated clause twice — the outer clause was" >&2
    echo "  not narrowed and the traceback route stays closed" >&2
    exit 1
fi
# THE RENDERING MUST STILL BE WITHHELD, so the RED is attributable to the GRAMMAR: the well-formed arm goes
# through the same _failure() and must stay clean, which is this mutant's in-file control.
grep -qF 'withheld(detail)' "${e}" || {
    echo "mutant grh-f-grammar: the withholding is gone from ${e} — the RED would no longer isolate the" >&2
    echo "  grammar from the rendering (that is mutant grh-f-render's property)" >&2
    exit 1; }
# THE REDIRECT REFUSAL MUST SURVIVE, or arm 3 would red too and this mutant would stop isolating.
#
# RE-DERIVED AT r55 for the reason recorded in full in `grh-f-render` (b57 `H-b57-2`): the check that stood
# here matched the opener's whole ARGUMENT LIST as an unanchored substring, so it asserted *the call has one
# argument* rather than *the refusal is installed*, and a COMMENT quoting that call could satisfy it. Read
# off the opener assignment, anchored at column 0.
if [ "$(grep -c '^_OPENER = ' "${e}" || true)" != "1" ]; then
    echo "mutant grh-f-grammar: ${e} no longer has exactly one column-0 _OPENER assignment — ROTTED. The" >&2
    echo "  survival check must be re-derived against wherever the opener is now built, and must not fall" >&2
    echo "  back to an unanchored substring match (H-b57-2)." >&2
    exit 1
fi
_refusal='_RefuseRedirect()'
case "$(grep '^_OPENER = ' "${e}")" in
    *"${_refusal}"*) : ;;
    *)  echo "mutant grh-f-grammar: the redirect refusal is not installed in this client's opener — the RED" >&2
        echo "  would not isolate arm B. The opener line reads:" >&2
        grep '^_OPENER = ' "${e}" >&2
        exit 1 ;;
esac

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
# TWO FILES IS THE POINT, AND THE GUARD SAYS SO: exactly these two, and nothing else in the product.
changed="$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | sort)"
expected="$(printf '%s\n%s\n' "${e}" "${i}" | sort)"
if [ "${changed}" != "${expected}" ]; then
    echo "mutant grh-f-grammar: the mutation must touch exactly ${e} and ${i}; it touched:" >&2
    printf '%s\n' "${changed}" >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${e}" "${i}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "2" ]; then
    echo "mutant grh-f-grammar: the diff removes ${removed} line(s); this mutation replaces exactly 2 —" >&2
    echo "  ONE except clause per file. The urllib.error import is a pure INSERT and removes nothing:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

# --- THE MUTATED TREE MUST BE RUNNABLE ----------------------------------------------------------------
for f in "${e}" "${i}"; do
    if ! pyout=$(python3 -m py_compile "${f}" 2>&1); then
        echo "mutant grh-f-grammar: ${f} does not compile — a compile-fail RED certifies nothing" >&2
        printf '%s\n' "${pyout}" >&2
        exit 1
    fi
done
rm -rf ingestion/__pycache__
if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-f-grammar: the tree does not build" >&2
    echo "${buildout}" >&2
    exit 1
fi

echo "mutant grh-f-grammar applied: both refusals are present, plausible, and unreachable from BadStatusLine"

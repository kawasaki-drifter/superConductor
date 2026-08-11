#!/usr/bin/env sh
# MUTANT (G-RFR-b) — THE SAME DEFECT ON THE OTHER SIDE OF THE INTERPOLATION: the constant that follows the
# detector's sentence tells the operator what was FOUND.
#
# WHY IT IS A SEPARATE MUTANT AND NOT A DUPLICATE. G-RFR-b applies CONTRACT.md §4's vocabulary to TWO
# isolated parts — the longest common PREFIX and the longest common SUFFIX — and they are two different
# strings tested in a loop whose body could be wrong for one of them. g-rfr-b-the-constant-names-the-finding
# certifies the prefix limb. Nothing certified the suffix limb, and a check that runs over one part of a
# pair is the shape REVIEW-r88 needed a disjoint mutant pair to certify.
#
# WHY A REAL PERSON SHIPS IT. The tail of this 503 is where the appliance explains the COST (docs/01: the
# record is the memory and the audit trail at once). An operator reading it asks *what actually happened to
# my trail*, and the obvious kindness is to summarise: the rows moved behind the append-only surface. It is
# a summary of the ONE member whoever writes it has in front of them — and it is printed byte-identically
# over a record the appliance never managed to read, for which nothing at all was established about the
# rows. `moved behind` is CONTRACT.md §4's vocabulary because that claim is exactly this arc's recurring
# defect, and both publishers carried it verbatim until H-b88-1.
#
# ANCHOR: `*fault+`, the single interpolation of the detector's sentence — structure, not prose
# (REVIEW-r89). The inserted text goes AFTER it, so it lands in the common SUFFIX rather than the prefix.
#
# EXPECTED RED: G-RFR-b, on the constant SUFFIX, naming `moved behind`.
set -eu
f=cmd/scd/main.go

for probe in \
    'func (s *server) recordBacked(h http.HandlerFunc) http.HandlerFunc {' \
    '				*fault+'
do
    n="$(grep -cF -- "${probe}" "${f}" || true)"
    if [ "${n}" -ne 1 ]; then
        echo "g-rfr-b-the-suffix-names-what-was-found: expected exactly one occurrence of '${probe}'" >&2
        echo "    in ${f}; found ${n}. The reader has been reshaped — re-author this mutant." >&2
        exit 1
    fi
done

perl -0pi -e '
  my $new = "\"WHAT WAS FOUND: rows moved behind the append-only surface. \"+\n\t\t\t\t";
  s/\t\t\t\t\*fault\+/"\t\t\t\t*fault+\n\t\t\t\t" . $new/e;
' "${f}"

# VERIFY AGAINST CODE, never against the prose in this file's comments: the check is for an inserted string
# literal terminated by Go's `+`.
if ! grep -qF -- '"WHAT WAS FOUND: rows moved behind the append-only surface. "+' "${f}"; then
    echo "g-rfr-b-the-suffix-names-what-was-found: the finding claim was NOT inserted after the detector's" >&2
    echo "    sentence. A mutant that mutates nothing and reports success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF -- '				*fault+' "${f}"; then
    echo "g-rfr-b-the-suffix-names-what-was-found: the detector's own sentence is no longer interpolated," >&2
    echo "    so the two members would no longer differ and the RED would be the isolation failing rather" >&2
    echo "    than the suffix being graded." >&2
    exit 1
fi
if ! gofmt -e "${f}" >/dev/null 2>&1; then
    echo "g-rfr-b-the-suffix-names-what-was-found: ${f} does not parse after the mutation." >&2
    exit 1
fi
echo "mutant applied: the constant AFTER the detector's sentence announces what was found"
exit 0

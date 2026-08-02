#!/usr/bin/env sh
# MUTANT (G-DUR-b) — A THIRD PACKAGE STARTS WRITING TO THE CHANNEL, AND THE FIX IS WHAT MAKES IT DO SO.
#
# =====================================================================================================
# RE-AUTHORED AT r52. WHY, AND WHY IT IS NOT A RE-POINTED GREP.
# =====================================================================================================
#
# This mutant ROTTED at b54: its second `perl` anchored on the exact line `24SPILL-P9` told the builder to
# delete (`fmt.Errorf("inference: engine returned HTTP %d: %s", …, strings.TrimSpace(string(raw)))`). The
# builder found it, diagnosed it, and correctly did not touch it — it is under `gates/`.
#
# **AND THE ROT WAS NOT THE INTERESTING PART. ITS REASON HAD BECOME FALSE.** The old script argued:
#
#	"`services/inference` already composes the reasoning engine's WHOLE non-200 response body into an
#	error … Prover pass 82 cleared it explicitly and CONDITIONALLY: that error reaches `http.Error` only,
#	never a logger … This mutation is that condition failing."
#
# That premise is gone: the body is not composed into the error at all any more. A mutant re-pointed at the
# new `return` would still have gone red, and it would have argued from evidence that no longer exists —
# which is `H-b54-5` exactly (*a mutant can APPLY, RED, and still carry a reason nothing re-examines*), and
# r51's law is that a rotted guard is RE-DERIVED, never re-pointed.
#
# **THE RE-DERIVED ARGUMENT IS STRICTLY BETTER, AND IT EXISTS ONLY BECAUSE THE FIX LANDED.** The pressure
# that produces this defect is now `24SPILL-P9`'s own remedy. The operator reads
# `[mission-derived value withheld (24SPILL-P1): 507 bytes, handle=…]`, and *"what did the engine actually
# say?"* becomes a live, sympathetic, entirely reasonable field question. The obvious repair is to log the
# bytes **beside** the withholding return — leaving the perimeter visibly intact one line below, which is
# what makes it pass review. `gdur-a-a-cap-is-not-a-perimeter` is the same shape pointed at the renderer;
# this is it pointed at the census.
#
# WHAT IT DOES. Adds `log/slog` and one `slog.Default().Error(…, "body", string(raw))` inside the non-200
# arm, ABOVE the untouched `hostFailure` return.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT. `slog.Default()` needs no wiring, no constructor and no plumbing
# through three layers, and it names no destination at all. **AND THAT IS THE ENTIRE FINDING:**
# `cmd/superd` hands `cmd/scd` fd 1 and fd 2 pointing at `runDir/target.log`, so a package that starts
# logging starts writing plaintext to the volume that carries the sealed store, OUTSIDE it, surviving a
# completed zeroize. The author of these four lines has no reason to know that — which is why the census is
# a gate and not a convention.
#
# EFFECT: G-DUR-b RED, naming `superconductor/services/inference` as an UNDECLARED producer on the durable
# channel. THE WITHHOLDING IS UNTOUCHED AND IS ASSERTED TO BE SO BELOW — the point is that a package can
# lose this property with `24SPILL-P9`'s fix fully intact one line away.
set -eu

s="services/inference/ollama.go"
[ -f "${s}" ] || { echo "gdur-b-a: ${s} missing" >&2; exit 1; }

# --- PRECONDITIONS, RE-DERIVED FROM THE PROPERTY AND NOT COPIED FROM A LINE -----------------------------
#
# The mutation is "a logger lands INSIDE the non-200 arm, BESIDE whatever that arm returns". So what has to
# hold is (1) there is a non-200 arm, (2) it is not already logging, and (3) the package is a NON-producer
# today — which is what makes its appearance in the census a change. None of these is the text of a return.
if [ "$(grep -cxF '	if resp.StatusCode != http.StatusOK {' "${s}")" != "1" ]; then
    echo "gdur-b-a: ${s} does not have exactly one non-200 arm to log from. ROTTED — re-derive the" >&2
    echo "  mutation against whatever failure path now reads the host's reply; DO NOT re-point this grep" >&2
    echo "  at a line that merely looks similar. The mutation is 'this package starts writing to the" >&2
    echo "  durable channel', and the arm is only where the pressure to do it comes from." >&2
    exit 1
fi
if grep -qE 'log/slog|"log"' "${s}"; then
    echo "gdur-b-a: ${s} ALREADY imports a logger, so it is already a producer and a RED here would not be" >&2
    echo "  attributable to this mutation" >&2
    exit 1
fi
if ! grep -qxF '	"net/http"' "${s}"; then
    echo "gdur-b-a: the import block is not the shape this mutation edits. ROTTED." >&2
    exit 1
fi
# THE WITHHOLDING MUST BE IN PLACE BEFORE WE START. The whole re-derived argument is that the fix is the
# PRESSURE; if the bytes were still in the error, this would be the old mutant with the old premise.
if ! grep -qF 'hostFailure(' "${s}"; then
    echo "gdur-b-a: ${s} no longer withholds the host's reply, so the argument this mutant rests on (a" >&2
    echo "  developer logs the raw bytes BECAUSE they were withheld) is not true of this tree. ROTTED —" >&2
    echo "  re-derive it, do not re-point it." >&2
    exit 1
fi

# --- THE MUTATION -------------------------------------------------------------------------------------
perl -0777 -i -pe '
    my $n = 0;
    $n += s/\t"net\/http"\n/\t"log\/slog" \/\/ MUTANT gdur-b\n\t"net\/http"\n/;
    $n += s/\tif resp\.StatusCode != http\.StatusOK \{\n/\tif resp.StatusCode != http.StatusOK {\n\t\t\/\/ MUTANT gdur-b: the operator asked what the engine actually said; the error only gives them a\n\t\t\/\/ byte count and a handle. Put the reply in the log where support can find it.\n\t\tslog.Default().Error("inference: engine returned non-200", "status", resp.StatusCode, "body", string(raw))\n/;
    die "gdur-b-a: only $n of 2 substitutions fired\n" unless $n == 2;
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
if ! grep -qF '"log/slog" // MUTANT gdur-b' "${s}"; then
    echo "gdur-b-a: mutation did not apply — the import was not added" >&2
    exit 1
fi
if ! grep -qF 'slog.Default().Error("inference: engine returned non-200"' "${s}"; then
    echo "gdur-b-a: PARTIAL — the import landed and the CALL did not, which would leave an unused import" >&2
    echo "          and red the gate on a COMPILE ERROR rather than on the census. (This guard has already" >&2
    echo "          earned its place once: it is what caught the b54 rot cleanly instead of producing a" >&2
    echo "          meaningless red.)" >&2
    exit 1
fi
# --- THE RE-DERIVED CLAIM, ASSERTED MECHANICALLY ------------------------------------------------------
#
# The mutant's whole argument is that the census bites with `24SPILL-P9`'s fix FULLY INTACT. If the mutation
# had disturbed the withholding, the RED would be about a disclosure regression and G-DUR-a's subject, not
# about the census. Checked as an ORDERING — the logger is ABOVE the withheld return, inside the same arm.
arm="$(grep -nxF '	if resp.StatusCode != http.StatusOK {' "${s}" | head -1 | cut -d: -f1)"
logline="$(grep -nF 'slog.Default().Error("inference: engine returned non-200"' "${s}" | head -1 | cut -d: -f1)"
withheld="$(grep -nF 'hostFailure(fmt.Sprintf("the engine host returned HTTP %d"' "${s}" | head -1 | cut -d: -f1)"
if [ -z "${arm}" ] || [ -z "${logline}" ] || [ -z "${withheld}" ] \
   || [ "${logline}" -le "${arm}" ] || [ "${withheld}" -le "${logline}" ]; then
    echo "gdur-b-a: the logger did not land INSIDE the non-200 arm and ABOVE its withheld return" >&2
    echo "  (arm=${arm:-?} log=${logline:-?} withheld=${withheld:-?}). The claim this mutant makes is that" >&2
    echo "  a package joins the durable channel WITH the disclosure fix intact one line below; if the two" >&2
    echo "  are not in that relation the RED is measuring something else." >&2
    exit 1
fi

# The package must still be linked into the supervised child, or the census would never look at it and the
# gate would be green for a reason that has nothing to do with what this mutant claims.
if ! go list -deps ./cmd/scd 2>/dev/null | grep -qx 'superconductor/services/inference'; then
    echo "gdur-b-a: precondition broken — services/inference is no longer in the supervised child's build," >&2
    echo "          so the census does not census it" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "gdur-b-a: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "gdur-b-a: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "gdur-b-a applied: services/inference logs the withheld reply beside the withholding return"

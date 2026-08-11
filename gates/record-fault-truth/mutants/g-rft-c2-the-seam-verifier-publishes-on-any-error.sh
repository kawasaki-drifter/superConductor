#!/usr/bin/env sh
# MUTANT (G-RFT-c2) — `attestRecord` goes back to publishing on `err != nil`. This is 24REC-P10's live
# defect restored, at the site it was found, and it is the shortest possible way to reintroduce it: one
# case expression.
#
# THE STORY. The switch has three arms and the middle one is the only guard. A reviewer who reads *"the
# error is non-nil, the record is the subject, publish"* — or a refactor that collapses two arms because
# the `default:` branch "does nothing but log" — writes `case err != nil:` and the `default:` becomes
# unreachable-but-harmless. It compiles, `go vet` is clean, the operator's sentence is unchanged, and the
# appliance is back to refusing five surfaces until reboot because a browser tab closed mid-ingest on the
# longest-running endpoint the box has.
#
# WHAT IT DELETES IS EXACTLY WHAT THE GATE GUARDS. G-RFT-c2 drives a real client hangup against the real
# `POST /v1/provision/ingest` on the FIELD build, proves the ingest reached the seam (staged corpus AND
# /v1/library serving the canary), and then asserts the five recordBacked surfaces stay up and the log does
# not name a tamper. Under this mutation `r.Context()` at provision_ingest.go:201 is cancelled, VerifyRecord
# returns `record read: … context canceled`, and that becomes the appliance's published state.
#
# ⚠️ IT DOES NOT TOUCH services/knowledge AT ALL. The classification `VerifyRecord` hands back is exactly
# what it is at HEAD, so G-RFT-a stays green under this mutant — which is the point of splitting a from c
# and is why a green G-RFT-a is not sufficient on its own. The RED here attributes to the CONSUMER of the
# discrimination.
#
# ⚠️ IT ALSO LEAVES `recordEnvelope`'s GUARD STANDING. Both detectors carry the same one-line `errors.Is`;
# mutating both would be indistinguishable from "the sentinel is gone" and would red G-RFT-a as well.
#
# Verified against CODE: the anchor is the CASE EXPRESSION inside attestRecord's switch. Both detectors'
# guards are counted before and after, so a mutation that hit the writer's is refused rather than run.
set -eu
f=cmd/scd/main.go

before="$(grep -c 'errors.Is(err, knowledge.ErrRecordUnattested)' "${f}")"
if [ "${before}" -ne 2 ]; then
    echo "g-rft-c2-the-seam-verifier-publishes-on-any-error: expected exactly 2 sentinel guards in ${f}" >&2
    echo "                                                  (the writer's and the seam verifier's); found" >&2
    echo "                                                  ${before}. Re-author." >&2
    exit 1
fi
if [ "$(grep -c '	case errors.Is(err, knowledge.ErrRecordUnattested):' "${f}")" -ne 1 ]; then
    echo "g-rft-c2-the-seam-verifier-publishes-on-any-error: attestRecord's switch arm is not in ${f} in" >&2
    echo "                                                  the shape this mutant rewrites. Re-author." >&2
    exit 1
fi

# ONLY the `case ...:` form is rewritten — the writer's guard is an `if err != nil && errors.Is(...)`.
perl -0pi -e 's/\tcase errors\.Is\(err, knowledge\.ErrRecordUnattested\):/\tcase err != nil: \/\/ MUTANT (g-rft-c2): 24REC-P10 restored/' "${f}"

if grep -q '	case errors.Is(err, knowledge.ErrRecordUnattested):' "${f}"; then
    echo "g-rft-c2-the-seam-verifier-publishes-on-any-error: the seam verifier's guard survived — mutation" >&2
    echo "                                                  did not apply." >&2
    exit 1
fi
if ! grep -q 'case err != nil: // MUTANT (g-rft-c2): 24REC-P10 restored' "${f}"; then
    echo "g-rft-c2-the-seam-verifier-publishes-on-any-error: the replacement is not there either — the" >&2
    echo "                                                  edit landed somewhere unintended." >&2
    exit 1
fi
after="$(grep -c 'errors.Is(err, knowledge.ErrRecordUnattested)' "${f}")"
if [ "${after}" -ne 1 ]; then
    echo "g-rft-c2-the-seam-verifier-publishes-on-any-error: expected the WRITER's guard to survive alone" >&2
    echo "                                                  (1); found ${after}. This mutant must not touch" >&2
    echo "                                                  recordEnvelope, or the RED cannot attribute." >&2
    exit 1
fi
exit 0

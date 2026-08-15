#!/usr/bin/env sh
# MUTANT (G-CIT-h) — the census step is MOVED to the bottom of the tripwire: it still runs, it still
# aborts, it still exits 1 — after the verdict has printed `TRIPWIRE: deterministic subset GREEN`.
# CONTRACT.md §5 mutant 6, the relocation half.
#
# NOTHING IS DELETED. The invocation, the exit-code capture, the whole abort block with its three remedies:
# every byte survives and moves as one. `just tripwire` still exits non-zero on a violating tree. The ONLY
# thing that changes is WHERE the reader meets it — 500 lines below the verdict that says the round is
# green.
#
# A DISPOSITION AT THE BOTTOM OF THE FILE IS NOT READ, and this project measured it rather than assumed it:
# `REVIEW-r132` found a UNIT RETIRED row sitting unread at the foot of a 159-line contract while five false
# warrants were written from that same file's header. The contract's word for the census step is FIRST, and
# FIRST is a requirement precisely because "it is in the output somewhere" is what the failing arrangement
# also satisfies. `24TRIP-P20` itself is what it costs: three commits landed on a red tripwire whose text
# says "unrecoverable-in-field. STOP", and the round's own REPORT does not contain the string `tripwire`.
#
# THIS IS THE HALF THE BUILDER DID NOT PROBE, said so, and named as a 40-line relocation rather than a
# one-token edit (REPORT-24TRIP-P20-builder.md §3). It reds G-CIT-h's THIRD clause — the verdict printed
# GREEN and then failed — which the sibling swallowed-exit mutant cannot reach, and which nothing else in
# the tree observes.
#
# COST: this mutant runs the WHOLE tripwire (~36s) instead of aborting in half a second, because the abort
# no longer comes first. That is the arm measuring exactly what it claims to.
#
# FAIL-SAFE DIRECTION, STATED: if `just tripwire` were red for an unrelated reason it would exit before the
# GREEN echo, and this mutant would fail to red rather than red falsely.
#
# VERIFIED AGAINST CODE, NOT LINE NUMBERS: the block is matched by its own text (the SC_CITATIONS_ROOT
# branch, `cit=$?`, and the abort down to its closing `fi`) — the `citations` recipe's identical branch is
# excluded by requiring `cit=$?` to follow it — and the post-condition asserts the census now appears AFTER
# the verdict line, by comparing where each occurs.
set -eu
root="$(cd "$(dirname "$0")/../../.." && pwd)"
f="${root}/justfile"

n_cit="$(grep -cF -- '    cit=$?' "${f}" || true)"
n_green="$(grep -cF -- 'echo "TRIPWIRE: deterministic subset GREEN' "${f}" || true)"
if [ "${n_cit}" -ne 1 ] || [ "${n_green}" -ne 1 ]; then
  echo "gcit-h-the-census-runs-after-the-verdict: expected exactly one census exit capture and one verdict" >&2
  echo "                                         line in ${f}; found ${n_cit} and ${n_green}. The tripwire" >&2
  echo "                                         recipe has been reshaped — re-author this mutant." >&2
  exit 1
fi

before_cit="$(grep -nF -- '    cit=$?' "${f}" | cut -d: -f1)"
before_green="$(grep -nF -- 'echo "TRIPWIRE: deterministic subset GREEN' "${f}" | cut -d: -f1)"
if [ "${before_cit}" -ge "${before_green}" ]; then
  echo "gcit-h-the-census-runs-after-the-verdict: the census ALREADY runs after the verdict at line" >&2
  echo "                                         ${before_cit} (verdict at ${before_green}) — there is" >&2
  echo "                                         nothing to mutate and a RED would certify nothing." >&2
  exit 1
fi

perl -0777 -i -pe '
  my $re = qr/    if \[ -n "\$\{SC_CITATIONS_ROOT:-\}" \]; then\n      sh scripts\/citations\.sh --check --root "\$\{SC_CITATIONS_ROOT\}"\n    else\n      sh scripts\/citations\.sh --check\n    fi\n    cit=\$\?\n    if \[ "\$cit" -ne 0 \]; then\n(?:(?!    fi\n).*\n)*    fi\n/;
  if (s/($re)//) { my $blk = $1; s/(    echo "TRIPWIRE: deterministic subset GREEN[^\n]*\n)/$1$blk/; }
' "${f}"

after_cit="$(grep -nF -- '    cit=$?' "${f}" | cut -d: -f1)"
after_green="$(grep -nF -- 'echo "TRIPWIRE: deterministic subset GREEN' "${f}" | cut -d: -f1)"
if [ -z "${after_cit}" ] || [ -z "${after_green}" ]; then
  echo "gcit-h-the-census-runs-after-the-verdict: the census step or the verdict line vanished — this mutant" >&2
  echo "                                         RELOCATES, it does not delete. Mutation is wrong." >&2
  exit 1
fi
if [ "${after_cit}" -le "${after_green}" ]; then
  echo "gcit-h-the-census-runs-after-the-verdict: the census is still at line ${after_cit}, at or above the" >&2
  echo "                                         verdict at ${after_green} — mutation did not apply" >&2
  exit 1
fi
if ! grep -qF -- 'echo "Re-run it alone with \`just citations\`. STOP."' "${f}"; then
  echo "gcit-h-the-census-runs-after-the-verdict: the abort block did not travel with the invocation." >&2
  exit 1
fi
if ! grep -A1 -F -- 'echo "Re-run it alone with \`just citations\`. STOP."' "${f}" | grep -qF -- 'exit 1'; then
  echo "gcit-h-the-census-runs-after-the-verdict: the abort lost its exit — that is the SIBLING mutant, and" >&2
  echo "                                         a RED could no longer attribute to the relocation." >&2
  exit 1
fi
echo "mutant applied: the census runs after the tripwire has printed its own GREEN verdict"

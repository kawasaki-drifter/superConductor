#!/usr/bin/env sh
# MUTANT (G1.3k) — LIVE. Reproduce the 24LOADOUT-P2 regression: run.sh's step-7b serve probe stops failing
# CLOSED on a 503, so `just run` reports "+ superConductor is up." over a box that 503s every /v1/ask.
#
# The shippable defect this reproduces, verbatim from the finding: a caller SC_LOADOUT that attests genuine
# weights not resident on THIS box (or an altered artefact) boots fine — §2.3 is a SERVE-time act, boot only
# checks manifest STRUCTURE — and 503s every Ask. Before fix (b) (and again if someone "simplifies away" the
# slow serve probe, or weakens its 503 handling), run.sh prints the green banner and exits 0 over that box:
# "up" that means "will 503" (docs/04 timestamp-lie). This mutant neuters the 503 case of step-7b so scd is
# NOT killed, .run is NOT torn down, and the script falls through to the banner — exactly that lie.
#
# Only G1.3k's MAIN observer (TestG13k_NonServeableLoadoutFailsClosed) observes it: with the probe defanged
# the non-serveable loadout's `just run` now exits 0, prints the banner, and leaves .run/address — all three
# of the main observer's reds fire. The CONTROL (serveable loadout → probe 200 → banner) is UNAFFECTED (the
# 200 case is untouched), so it stays green and the .gate targets ONLY the observer.
#
# Touches a TRACKED non-gate file (scripts/run.sh), so mutants.sh temp-commits then git-checkout-restores it.
# Verifies the edit landed against CODE (the removed die + the injected marker), never a comment.
set -eu

python3 - <<'PY'
import io, re, sys

path = "scripts/run.sh"
with io.open(path, encoding="utf-8") as f:
    src = f.read()

# The 503 case of step-7b: tail log -> kill scd -> rm -rf .run -> die (refuse to report up). Match from the
# kill through the `;;` that closes the die line (the die message carries a § so we match it with DOTALL).
pat = re.compile(
    r'      kill "\$\{scd_pid\}" 2>/dev/null\n'
    r'      rm -rf "\$\{root\}/\.run"\n'
    r'      die "the honoured loadout.*?" ;;',
    re.DOTALL,
)
if len(pat.findall(src)) != 1:
    sys.exit("g13k mutant: the step-7b 503 fail-closed block was not found uniquely in %s" % path)

repl = '      say "MUTANT g13k: serve probe returned 503; proceeding anyway (fail-closed dropped)" ;;'
src = pat.sub(repl, src, count=1)

with io.open(path, "w", encoding="utf-8") as f:
    f.write(src)
PY

# Verify against CODE: the fail-closed die is gone and the benign marker is present.
if grep -q 'die "the honoured loadout' scripts/run.sh; then
    echo "g13k: the 503 fail-closed die is still present — mutation did not apply" >&2
    exit 1
fi
if ! grep -q 'MUTANT g13k: serve probe returned 503' scripts/run.sh; then
    echo "g13k: the benign marker was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0

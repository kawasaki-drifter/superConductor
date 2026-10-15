#!/usr/bin/env sh
# MUTANT (G-CODEr, 24CODE-P3 item 3) — main()'s boot sweep for the code-verb mirror root is wrapped in
# an `if false` and never runs, so a SIGKILLed scd's orphaned mirror (the model's own prior edits)
# survives every subsequent boot again — exactly the pre-fix defect 24CODE-P3 item 3 named, and the
# identical shape CENSUS-TRACKB-SEAL-S1 closed for computeRoot().
#
# A real ship-able bug: the compute-root sweep and the code-root sweep are two near-identical blocks
# sitting back to back in main() (b20's own commit put this one immediately after the other). A merge
# conflict resolution, or a "let me comment this out to debug the compute sweep" that forgets to put it
# back, disables the second of two look-alike blocks without anyone noticing — the kind of edit that
# passes review because the surrounding comment block (which still reads correctly) is not evidence,
# only the code is.
#
# .gate is the standalone TestGCoder_BootSweepReachesAnOrphanedMirror — not a TestCode$ subtest, this
# gate needs no jail/task harness and no shared closure state from an earlier t.Run.
#
# RUN ON THE BOX:  sh scripts/mutants.sh --apply-all gates/code   (gate-only, no livegate needed)
set -eu

target=cmd/scd/main.go
if [ ! -f "${target}" ]; then
    echo "g-coder: ${target} missing." >&2
    exit 1
fi

python3 - "${target}" <<'PYEOF'
import sys
path = sys.argv[1]
anchor = '''	if serr := cryptoshred.Shred(knowledge.CodeMirrorHalf(codeRoot(*runDir))); serr != nil {
		log.Printf("scd: BOOT SWEEP FAILED (24CODE-P3 item 3) — a PRIOR code session's mirror (the "+
			"model's own edits) may still be readable under %q, and this box is about to serve over it: %v",
			codeRoot(*runDir), serr)
	}'''
replacement = '''	if false { // MUTANT g-coder: boot sweep for the code mirror root never runs
		if serr := cryptoshred.Shred(knowledge.CodeMirrorHalf(codeRoot(*runDir))); serr != nil {
			log.Printf("scd: BOOT SWEEP FAILED (24CODE-P3 item 3) — a PRIOR code session's mirror (the "+
				"model's own edits) may still be readable under %q, and this box is about to serve over it: %v",
				codeRoot(*runDir), serr)
		}
	}'''
with open(path) as f:
    src = f.read()
if src.count(anchor) != 1:
    print("g-coder: anchor not found exactly once — rotted against the source it targets", file=sys.stderr)
    sys.exit(1)
src = src.replace(anchor, replacement, 1)
with open(path, "w") as f:
    f.write(src)
PYEOF

grep -qF 'MUTANT g-coder' "${target}" || { echo "g-coder: marker absent — mutation did not apply" >&2; exit 1; }
exit 0

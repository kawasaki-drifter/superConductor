#!/usr/bin/env sh
# MUTANT (G-RH-g, DIRECTIONS 1 AND 2) — HARDENING THE PATH OF A SPAWNED PROGRAM SILENTLY MOVES IT OUT OF
# ITS DECLARATION.
#
# WHAT IT DOES. `exec.Command("ps", …)` becomes `exec.Command("/bin/ps", …)`.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT — AND IT IS BARELY A DEFECT AT ALL, WHICH IS THE POINT. Pinning the
# absolute path of a spawned program so a hijacked `PATH` cannot substitute another binary is ORDINARY
# HARDENING. It is the change a security review asks for. Somebody will make it, they will be right to,
# and the census must survive it honestly rather than by luck.
#
# **WHAT IT PROVES ABOUT THE GATE, AND IT PROVES TWO THINGS AT ONCE ON PURPOSE.** The declaration key is
# `<file>:<the program expression as written>` — not a line number, which would rot on every edit and teach
# whoever repaired it to re-point the key instead of re-deriving the claim (r51's law). So changing the
# program changes the key, and BOTH halves of the census speak:
#
#   - DIRECTION 1 — `services/sandbox/sandbox.go:"/bin/ps"` is a spawn site nothing accounts for;
#   - DIRECTION 2 — `services/sandbox/sandbox.go:"ps"` is a declaration whose subject no longer exists.
#
# **THE SECOND IS THE HALF THAT MAKES THE FIRST MEAN ANYTHING.** A rule that rejects everything passes
# *"rejects a `gates/` diff"*. Without direction 2, a declaration list is write-only: entries accumulate,
# their subjects move away, and the next spawn site to take a departed name inherits an exemption nobody
# wrote for it. `G-RH-a` has the same arm for the same reason, and `H-b54-3` is the measurement of what it
# is worth.
#
# AND IT MUST BE REPAIRED BY RE-DERIVING, NOT BY EDITING THE KEY. The correct response to this gate's red
# is to re-read what `/bin/ps` is and write the declaration again; typing the new string into the map
# without doing so is the rot this project has paid for six rounds running (`H-r46-1`).
#
# EFFECT: G-RH-g RED TWICE — once on `A SHIPPED COMMAND SPAWNS SOMETHING AND NOTHING IN THIS TREE SAYS
# WHETHER IT CAN TALK TO A HOST` naming `services/sandbox/sandbox.go:413`, and once on `A DECLARATION NAMES
# A SEAM IT NO LONGER DESCRIBES` naming the old key. Both are correct and neither is a duplicate of the
# other. Every other gate stays GREEN. RE-READ THE FAILING LINES.
set -eu

s="services/sandbox/sandbox.go"
[ -f "${s}" ] || { echo "mutant grh-g-pspath: ${s} missing" >&2; exit 1; }

old='	out, err := exec.Command("ps", "-axo", "pgid=,rss=").Output()'
if ! grep -qxF "${old}" "${s}"; then
    echo "mutant grh-g-pspath: the process-table read is no longer spelt exec.Command(\"ps\", …) — this" >&2
    echo "  mutant has ROTTED. DO NOT re-point its grep: the mutation is 'a spawned program's NAME changes" >&2
    echo "  and its declaration does not follow', and it must be re-derived against whatever spawn site now" >&2
    echo "  carries a bare program name AND a declaration in declaredNonOutboundSeams()." >&2
    exit 1
fi
# The claim is that the OLD key is declared and the NEW one is not. If either half is untrue the RED lands
# somewhere other than where this mutant says it does.
if ! grep -qF 'services/sandbox/sandbox.go:"ps"' gates/remote-host/g_rh_seam_census_test.go; then
    echo "mutant grh-g-pspath: the ps spawn site is no longer DECLARED, so this mutation would red only" >&2
    echo "  direction 1 and the stale-declaration half would be uncertified. ROTTED — re-derive." >&2
    exit 1
fi
if grep -qF 'sandbox.go:"/bin/ps"' gates/remote-host/g_rh_seam_census_test.go; then
    echo "mutant grh-g-pspath: /bin/ps is ALREADY declared, so this mutation would be a silent no-op" >&2
    exit 1
fi

new='	// MUTANT grh-g-pspath: pin the absolute path so a hijacked PATH cannot substitute another binary.
	out, err := exec.Command("/bin/ps", "-axo", "pgid=,rss=").Output()'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-g-pspath: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-g-pspath' "${s}" || { echo "mutant grh-g-pspath: marker absent" >&2; exit 1; }
grep -qF 'exec.Command("/bin/ps", "-axo", "pgid=,rss=")' "${s}" || {
    echo "mutant grh-g-pspath: the pinned path was not installed" >&2; exit 1; }
if grep -qF 'exec.Command("ps", "-axo"' "${s}"; then
    echo "mutant grh-g-pspath: the bare 'ps' spawn survived — the declaration would still match and the" >&2
    echo "  stale half would not fire" >&2
    exit 1
fi
# THE OTHER SPAWN SITES MUST BE UNTOUCHED, so the red is "one site moved" and not "the scanner broke".
for prog in 'r.sandboxExec' 'interpreter'; do
    grep -qF "exec.Command(${prog}" "${s}" || {
        echo "mutant grh-g-pspath: the ${prog} spawn site vanished — this mutant would no longer isolate" >&2
        echo "  a single moved declaration" >&2; exit 1; }
done

# --- OVER-APPLICATION ---------------------------------------------------------------------------------
if [ -n "$(git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ | grep -vxF "${s}" || true)" ]; then
    echo "mutant grh-g-pspath: the mutation touched files other than ${s}:" >&2
    git diff --name-only HEAD -- services/ cmd/ core/ api/ ingestion/ scripts/ >&2
    exit 1
fi
d="$(git diff -U0 HEAD -- "${s}")"
removed="$(printf '%s\n' "${d}" | grep -c '^-[^-]' || true)"
if [ "${removed}" != "1" ]; then
    echo "mutant grh-g-pspath: the diff removes ${removed} line(s); this mutation replaces exactly one:" >&2
    printf '%s\n' "${d}" >&2
    exit 1
fi

if ! buildout=$(go build ./... 2>&1); then
    echo "mutant grh-g-pspath: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing" >&2
    echo "${buildout}" >&2
    exit 1
fi
if ! fmtout=$(gofmt -e -l "${s}" 2>&1) || [ -n "${fmtout}" ]; then
    echo "mutant grh-g-pspath: the mutated file is not gofmt-clean:" >&2
    printf '%s\n' "${fmtout}" >&2
    exit 1
fi

echo "mutant grh-g-pspath applied: a declared spawn site changed its program name and left its reason behind"

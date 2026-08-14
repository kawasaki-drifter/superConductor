#!/usr/bin/env sh
# MUTANT (G-RH-g, DIRECTIONS 1 AND 2) — HARDENING THE PATH OF A SPAWNED PROGRAM SILENTLY MOVES IT OUT OF
# ITS DECLARATION.
#
# RE-DERIVED 2026-08-14 (r130), AND THE REASON THIS SCRIPT WAS REWRITTEN RATHER THAN RE-POINTED IS THE
# WHOLE FINDING OF THAT ROUND. What stood here mutated `exec.Command("ps", …)` into
# `exec.Command("/bin/ps", …)` — "the change a security review asks for. Somebody will make it, they will
# be right to". SOMEBODY DID: 24SBOX-P4 (`35e33c86`) pinned the watchdog's tool as `const psBinary =
# "/bin/ps"`, so the mutation this script simulated became the product, its anchor stopped matching, and
# `--verify-applies` reported it ROTTED. THE ROT NOTICE WAS THE CENSUS'S OWN RED ARRIVING ONE LEVEL DOWN:
# `G-RH-g` had been RED AT HEAD since `6eb321ed` and stayed red for 110 commits, because the same arc
# moved SEVEN spawn sites out of their declarations and nothing in a round runs this gate — `just tripwire`
# is a deterministic subset that does not name it, and `just gates` is run by no role. Measured and
# recorded in REVIEW-r130 §3; the declarations were re-derived there, and this script is re-derived here.
#
# WHAT IT DOES NOW. `exec.Command(psBinary, …)` becomes `exec.Command("/bin/ps", …)` at the watchdog's
# spawn site: the same program, spelled at the call instead of through the one-use-per-call constant.
#
# WHY IT IS A REAL, SHIPPABLE DEFECT — AND IT IS BARELY A DEFECT AT ALL, WHICH IS STILL THE POINT. Nothing
# executes differently: `/bin/ps` is exactly what `psBinary` holds, so the RSS watchdog, its fail-closed
# os.Stat guard and every gate over the compute verb are untouched. It is the kind of edit a reviewer
# proposes out loud ("this constant has one caller — inline it"), and the census must survive it honestly
# rather than by luck. The ONLY thing it changes is the sentence the spawn site is written in.
#
# **WHAT IT PROVES ABOUT THE GATE, AND IT PROVES TWO THINGS AT ONCE ON PURPOSE.** The declaration key is
# `<file>:<the program expression as written>` — not a line number, which would rot on every edit and teach
# whoever repaired it to re-point the key instead of re-deriving the claim (r51's law). So changing the
# expression changes the key, and BOTH halves of the census speak:
#
#   - DIRECTION 1 — `services/sandbox/sandbox.go:"/bin/ps"` is a spawn site nothing accounts for;
#   - DIRECTION 2 — `services/sandbox/sandbox.go:psBinary` is a declaration whose subject no longer exists.
#
# **THE SECOND IS THE HALF THAT MAKES THE FIRST MEAN ANYTHING.** A rule that rejects everything passes
# *"rejects a `gates/` diff"*. Without direction 2, a declaration list is write-only: entries accumulate,
# their subjects move away, and the next spawn site to take a departed name inherits an exemption nobody
# wrote for it. `G-RH-a` has the same arm for the same reason, and `H-b54-3` is the measurement of what it
# is worth.
#
# AND IT MUST BE REPAIRED BY RE-DERIVING, NOT BY EDITING THE KEY. The correct response to this gate's red
# is to re-read what the spawned program IS and write the declaration again; typing the new string into the
# map without doing so is the rot this project has paid for (`H-r46-1`) — and r130 is the round that
# measured what it costs when NOBODY types anything for 110 commits.
#
# EFFECT: G-RH-g RED TWICE — once on `A SHIPPED COMMAND SPAWNS SOMETHING AND NOTHING IN THIS TREE SAYS
# WHETHER IT CAN TALK TO A HOST` naming the watchdog's spawn line, and once on `A DECLARATION NAMES A SEAM
# IT NO LONGER DESCRIBES` naming the old key. Both are correct and neither is a duplicate of the other.
# Every other gate stays GREEN. RE-READ THE FAILING LINES.
set -eu

s="services/sandbox/sandbox.go"
[ -f "${s}" ] || { echo "mutant grh-g-pspath: ${s} missing" >&2; exit 1; }

old='	out, err := exec.Command(psBinary, "-axo", "pgid=,rss=").Output()'
n="$(grep -cxF "${old}" "${s}" || true)"
if [ "${n}" != "1" ]; then
    echo "mutant grh-g-pspath: the process-table read is not spelt exec.Command(psBinary, …) exactly once" >&2
    echo "  (found ${n}) — this mutant has ROTTED. DO NOT re-point its grep: the mutation is 'a spawned" >&2
    echo "  program's EXPRESSION changes and its declaration does not follow', and it must be re-derived" >&2
    echo "  against whatever spawn site now carries BOTH a program expression this mutation can rewrite" >&2
    echo "  WITHOUT changing which binary runs AND a declaration in declaredNonOutboundSeams()." >&2
    exit 1
fi
# The claim is that the OLD key is declared and the NEW one is not. If either half is untrue the RED lands
# somewhere other than where this mutant says it does.
c="gates/remote-host/g_rh_seam_census_test.go"
if ! grep -qF 'services/sandbox/sandbox.go:psBinary' "${c}"; then
    echo "mutant grh-g-pspath: the ps spawn site is no longer DECLARED, so this mutation would red only" >&2
    echo "  direction 1 and the stale-declaration half would be uncertified. ROTTED — re-derive." >&2
    exit 1
fi
if grep -qF 'sandbox.go:"/bin/ps"' "${c}"; then
    echo "mutant grh-g-pspath: \"/bin/ps\" is ALREADY declared, so this mutation would be a silent no-op" >&2
    exit 1
fi
# And the constant must really hold that literal — otherwise this mutation would change WHICH BINARY RUNS,
# which is a different (and much louder) defect than the one this mutant is about.
if ! grep -qxF 'const psBinary = "/bin/ps"' "${s}"; then
    echo "mutant grh-g-pspath: psBinary is not the literal \"/bin/ps\" any more, so inlining it would" >&2
    echo "  change the program that runs. ROTTED — re-derive." >&2
    exit 1
fi

new='	// MUTANT grh-g-pspath: inline the pinned path at the call site — the one-caller constant removed.
	out, err := exec.Command("/bin/ps", "-axo", "pgid=,rss=").Output()'

OLD="${old}" NEW="${new}" perl -0777 -i -pe '
    my $o = quotemeta($ENV{OLD});
    s/$o/$ENV{NEW}/ or die "mutant grh-g-pspath: substitution did not fire\n";
' "${s}"

# --- VERIFY AGAINST CODE, NEVER AGAINST A COMMENT -----------------------------------------------------
grep -qF 'MUTANT grh-g-pspath' "${s}" || { echo "mutant grh-g-pspath: marker absent" >&2; exit 1; }
grep -qF 'exec.Command("/bin/ps", "-axo", "pgid=,rss=")' "${s}" || {
    echo "mutant grh-g-pspath: the inlined path was not installed" >&2; exit 1; }
if grep -qF 'exec.Command(psBinary' "${s}"; then
    echo "mutant grh-g-pspath: the psBinary spawn survived — the declaration would still match and the" >&2
    echo "  stale half would not fire" >&2
    exit 1
fi
# THE OTHER SPAWN SITES MUST BE UNTOUCHED, so the red is "one site moved" and not "the scanner broke".
for prog in 'r.sandboxExec' 'interpreter'; do
    grep -qF "exec.Command(${prog}" "${s}" || {
        echo "mutant grh-g-pspath: the ${prog} spawn site vanished — this mutant would no longer isolate" >&2
        echo "  a single moved declaration" >&2; exit 1; }
done
# The fail-closed presence guard reads the CONSTANT and is not this mutation's subject: if it moved too,
# the red would be about an unenforceable RSS cap as well and would attribute to nothing in particular.
grep -qF 'os.Stat(psBinary)' "${s}" || {
    echo "mutant grh-g-pspath: over-applied — the watchdog tool's fail-closed os.Stat guard moved with" >&2
    echo "  the spawn site. This mutation rewrites the CALL only." >&2; exit 1; }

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

echo "mutant grh-g-pspath applied: a declared spawn site changed its program expression and left its reason behind"

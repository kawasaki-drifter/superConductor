#!/usr/bin/env sh
# MUTANT (G-RAIL-d — THE NAMED INCIDENT REOPENED). Drops `pkill` from `guard-bash.sh`'s `denied()` verb
# tuple. `CLAUDE.md` names this exact verb as the confirmed cause of 15 corpus-losing restarts
# (`24RETR-P5`, CLOSED): "`pkill -x superConductor` before `launchctl bootout` is FORBIDDEN". `docs/00`
# §6 lists it among the six verbs "denied outright". This mutant reopens the one CLAUDE.md spells out by
# name, inside the lexer-based rail that exists precisely to catch it past a wrapper.
#
# THE STORY. `.claude/settings.json`'s own `Bash(pkill*)` deny rule is untouched and still catches the
# plain, unwrapped spelling (`pkill -x superConductor`) — the test's own `bashVerdict` models
# `permissions.deny` directly and would flag a regression there regardless of this file. What this
# mutation removes is the SECOND layer: `guard-bash.sh`'s own lexer-based `denied()` check, the one that
# sees past `env`, `sh -c`, a subshell, an absolute path, or a leading blank line — spellings the literal
# glob `Bash(pkill*)` does not match because the command text does not START with `pkill`. A reader
# diffing `guard-bash.sh` alone, without re-running the deny-rule model too, would see three verbs left
# in the tuple and could easily miss that the fourth is gone.
#
# MEASURED, NOT PREDICTED (tree pinned to dfad07239):
#   TestGRail_d_DeniedVerbsAreDeniedOutright — RED: every `pkill` spelling whose sub-command (after
#     `splitCompound`) does not itself start with the literal string `pkill` — `env pkill …`,
#     `FOO=1 pkill …`, `sh -c 'pkill …'`, `bash -c "pkill …"`, `( pkill … )`, `/usr/bin/pkill …` — is no
#     longer denied for any role. The plain/leading-space/and-chain/semicolon-chain/pipe-tail/multiline
#     wrappers still red at the deny-rule layer (`Bash(pkill*)` still matches those sub-commands), so this
#     mutation does not make the whole verb pass, only the wrapped half the hook alone protects.
#   TestGRail_d_MentionIsFree, TestGRail_d_OllamaRunCannotPull — unaffected: neither exercises `pkill`.
#   TestGRail_a, b, c, e — unaffected: none dispatch through `denied()`.
set -eu
s=scripts/hooks/guard-bash.sh

nold="$(grep -c -F -- 'if verb in ("codesign", "notarytool", "launchctl", "pkill"):' "${s}" || true)"
if [ "${nold}" -ne 1 ]; then
    echo "d-pkill-not-denied: expected exactly one denied()-verb-tuple line in ${s}; found ${nold}." >&2
    echo "        Re-author this mutant." >&2
    exit 1
fi

python3 - "${s}" <<'PYEOF'
import sys
path = sys.argv[1]
with open(path, encoding="utf-8") as f:
    s = f.read()
old = 'if verb in ("codesign", "notarytool", "launchctl", "pkill"):'
new = 'if verb in ("codesign", "notarytool", "launchctl"):'
assert s.count(old) == 1, "denied()-verb-tuple anchor not found exactly once"
s = s.replace(old, new, 1)
with open(path, "w", encoding="utf-8") as f:
    f.write(s)
PYEOF

if grep -q -F -- '"launchctl", "pkill"' "${s}"; then
    echo "d-pkill-not-denied: 'pkill' is still in the denied()-verb-tuple — mutation did not apply." >&2
    exit 1
fi
if ! grep -q -F -- 'if verb in ("codesign", "notarytool", "launchctl"):' "${s}"; then
    echo "d-pkill-not-denied: the denied()-verb-tuple line itself is gone — the anchor moved." >&2
    exit 1
fi
sh -n "${s}"

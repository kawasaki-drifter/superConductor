#!/usr/bin/env sh
# MUTANT (G-PRJ-a, G-PRJ-d) — the downgrade still happens (class flips measured->ungrounded, citation
# still dies, text still intact) but `downgradeReason` is never populated from either door's source —
# the exact pre-D-30-bind-3 state `REPORT-20261013-round9-builder.md` wired away. CONTRACT §2a.
#
# THE STORY. `services/agent/answer.go`'s downgrade branch sets `downgradeReason` from
# `citeDowngradeReason` (door 1) or, failing that, `c.DowngradeReason` (door 2, attribute()'s hint). A
# fix that reverts those two lines to a no-op leaves the DISPOSITION identical — `servedOnly` (B7) still
# sees `Class != "measured"`, but now ALSO sees `DowngradeReason == ""`, so its own
# `Class == Measured || DowngradeReason != ""` floor (cmd/scd/verbs.go) no longer admits the claim and
# B7 strips it exactly as it did before D-30 bind 3's wiring landed. `G-PRJ-w` (the anti-refusal floor,
# already certified) would also catch this at the wire layer; this mutant is scoped one level upstream,
# at the field itself, so `G-PRJ-a`/`G-PRJ-d`'s own membership assertion is what is shown to be load-
# bearing, not merely redundant with `w`.
#
# WHAT SURVIVES. `class` still flips to `envelope.Ungrounded` and `kept`/`citations` are untouched — only
# the two assignment lines inside the `if` are deleted. `G-PRJ-b`/`c`/`e` (admit floor, never enter this
# branch) are unaffected; this mutant must not touch them.
#
# Verified against CODE: the anchor is the two-line door-1/door-2 fallback inside the downgrade branch;
# the post-condition asserts both lines are gone and the surrounding `if class == ... { class = ... }`
# survives, so a RED attributes to the FIELD and not to the disposition breaking.
set -eu
s=services/agent/answer.go

n="$(grep -c 'downgradeReason = citeDowngradeReason' "${s}" || true)"
n2="$(grep -c 'downgradeReason = c.DowngradeReason' "${s}" || true)"
nif="$(grep -c 'if class == envelope.Measured && len(kept) == 0 {' "${s}" || true)"
if [ "${n}" -ne 1 ] || [ "${n2}" -ne 1 ] || [ "${nif}" -ne 1 ]; then
    echo "gprj-i-never-stamp-the-reason: expected exactly one door-1/door-2 fallback pair and one downgrade" >&2
    echo "                              guard in ${s}; found ${n}, ${n2}, ${nif}. The wiring has been" >&2
    echo "                              reshaped — re-author this mutant." >&2
    exit 1
fi

perl -0pi -e 's/\t\t\tdowngradeReason = citeDowngradeReason\n\t\t\tif downgradeReason == "" \{\n\t\t\t\tdowngradeReason = c\.DowngradeReason\n\t\t\t\}\n//' "${s}"

if grep -q 'downgradeReason = citeDowngradeReason' "${s}"; then
    echo "gprj-i-never-stamp-the-reason: the door-1 fallback survived — mutation did not apply." >&2
    exit 1
fi
if grep -q 'downgradeReason = c.DowngradeReason' "${s}"; then
    echo "gprj-i-never-stamp-the-reason: the door-2 fallback survived — mutation did not apply." >&2
    exit 1
fi
if ! grep -q 'if class == envelope.Measured && len(kept) == 0 {' "${s}"; then
    echo "gprj-i-never-stamp-the-reason: the downgrade guard itself was deleted too. It must SURVIVE, so" >&2
    echo "                              the RED is the missing FIELD and not the missing DISPOSITION." >&2
    exit 1
fi
if ! grep -q 'class = envelope.Ungrounded' "${s}"; then
    echo "gprj-i-never-stamp-the-reason: the downgrade itself was deleted too — see above." >&2
    exit 1
fi
exit 0

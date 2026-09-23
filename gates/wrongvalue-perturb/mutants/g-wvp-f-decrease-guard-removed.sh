#!/usr/bin/env sh
# g-wvp-f-decrease-guard-removed — reintroduces the exact defect prover pass 198 measured
# (24RETR-P24): drops the `if dec_value >= 0:` guard so `numeric-decrease` is appended
# unconditionally again, the same real-bug shape the builder's fix (REPORT-24RETR-P24-builder-
# decrease-omission.md) removed.
#
# G-WVP-f must go RED — section-at-floor-0 goes back to emitting a numeric-decrease member with a
# negative value ("Per section -1 of the appendix."), the omission property this gate exists to
# guard is gone.
# G-WVP-a/b/c/d/e stay GREEN — none of them exercise the omission path; section-above-floor's own
# decrease value never went negative, so the control row still passes even unconditionally.
#
# Run from repo root. Applies + verifies against CODE, not comments.
set -e

python3 - <<'PY'
p = "eval/wrongvalue_perturb/perturb.py"
s = open(p).read()
old = (
    "    if dec_value >= 0:\n"
    "        dec_text = claim[:start] + str(dec_value) + claim[end:]\n"
    "        members.append(\n"
    "            {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'})\n"
    "    return members"
)
new = (
    "    dec_text = claim[:start] + str(dec_value) + claim[end:]  # MUTANT g-wvp-f-decrease-guard-removed: drops the >= 0 guard\n"
    "    members.append(\n"
    "        {'class': 'numeric-decrease', 'text': dec_text, 'tag': f'{kind} {value}->{dec_value}'})\n"
    "    return members"
)
if old not in s:
    raise SystemExit("g-wvp-f-decrease-guard-removed: anchor not found in %s -- ROTTED" % p)
if s.count(old) != 1:
    raise SystemExit("g-wvp-f-decrease-guard-removed: anchor found %d times, want 1 -- ROTTED" % s.count(old))
s = s.replace(old, new, 1)
open(p, "w").write(s)
r = open(p).read()
if 'MUTANT g-wvp-f-decrease-guard-removed' not in r or 'if dec_value >= 0:' in r:
    raise SystemExit("g-wvp-f-decrease-guard-removed: mutation did not apply cleanly")
PY

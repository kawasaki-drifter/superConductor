#!/usr/bin/env sh
# MUTANT (G-VSUB-c) — THE CONFABULATED REPORT, "the worst failure this platform can have" (docs/00 §2),
# reproduced. In AssembleReport (services/agent/report.go), an ungroundable line — one with no surviving
# citation — is replaced with the literal `UNKNOWN`. This mutant makes it state its DRAFTED PROSE instead:
# `Text: Unknown` becomes `Text: l.Text`. The line now asserts model-drafted text the corpus does not
# support, uncited, as if it were part of the report — precisely the confabulation UNKNOWN exists to forbid.
#
# G-VSUB-c observes the EFFECT (∃ report line whose text is literally `UNKNOWN`) and goes RED: the
# ungroundable line surfaced as prose, not UNKNOWN. `Unknown` remains a package-level const (unused
# package consts are legal) and `l` stays used, so services/agent STILL BUILDS — the gate catches the
# confabulation by the absent UNKNOWN line on the wire.
set -eu

perl -pi -e 's#Text: Unknown,#Text: l.Text,#' services/agent/report.go

# Verify against CODE: the ungroundable line must now carry drafted prose, not the UNKNOWN sentinel.
if ! grep -qF 'Text: l.Text,' services/agent/report.go; then
    echo "gvsub-c-unknown-to-prose: mutation did not apply — line does not carry drafted prose" >&2
    exit 1
fi
if grep -qF 'Text: Unknown,' services/agent/report.go; then
    echo "gvsub-c-unknown-to-prose: original 'Text: Unknown,' still present" >&2
    exit 1
fi
exit 0

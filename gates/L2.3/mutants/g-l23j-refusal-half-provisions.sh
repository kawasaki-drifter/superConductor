#!/usr/bin/env sh
# MUTANT (G-L23j, second half) — THE HALF-CONSUMED REFUSAL: scd still refuses `-se-custody` when the SE key
# is unobtainable, but it has already written the per-run capability token into the PRODUCTION run dir
# before deciding.
#
# The mutation is the plausible refactor, not sabotage: "mint the token first so the run dir is ready by
# the time we serve." It leaves the refusal itself completely intact — the box still exits non-zero with
# the same message — so a gate that only checked "did it refuse?" stays green over it. What it breaks is
# that a REFUSED seal path must consume NOTHING: an operator or a supervisor that reads .run/ finds a live
# capability token for a mission that was never sealed. This is the 24SRES-P1 shape (superd half-consumed
# a REFUSED Resolve into the production run dir) applied to the seal.
#
# Its purpose here is to prove the second half of G-L23j has teeth. The first mutant
# (g-l23j-se-custody-falls-back-to-pbkdf2) kills the refusal; this one leaves the refusal and kills only
# its totality — so if G-L23j had asserted merely "it exited non-zero", this mutant would expose that.
#
# G-L23j must go RED.
set -eu

# Move the token mint + write ABOVE the provisioning block, i.e. before the log.Fatalf that refuses.
# `#` is the s/// delimiter: Go braces inside \Q…\E unbalance perl's brace-delimited form.
perl -0pi -e 's#\QstorePath := filepath.Join(*runDir, "store.db")\E#storePath := filepath.Join(*runDir, "store.db")\n\t\tearlyToken, etErr := mintToken()\n\t\tif etErr != nil {\n\t\t\tlog.Fatalf("scd: token: %v", etErr)\n\t\t}\n\t\tif etwErr := os.WriteFile(filepath.Join(*runDir, "token"), []byte(earlyToken+"\\n"), 0o600); etwErr != nil {\n\t\t\tlog.Fatalf("scd: writing token: %v", etwErr)\n\t\t}#' \
    cmd/scd/main.go

# Verify against CODE, not against the comment at main.go:147 which still describes the original ordering.
if ! grep -qF 'earlyToken, etErr := mintToken()' cmd/scd/main.go; then
    echo "g-l23j-refusal-half-provisions: mutation did not apply — the token is still minted after provisioning" >&2
    exit 1
fi

# The refusal itself must be UNTOUCHED — otherwise this mutant duplicates the first one instead of
# isolating the totality property.
if ! grep -qF 'log.Fatalf("scd: provision sealed store (mission %q): %v", *missionID, perr)' cmd/scd/main.go; then
    echo "g-l23j-refusal-half-provisions: over-applied — the fail-closed refusal was disturbed" >&2
    exit 1
fi
exit 0

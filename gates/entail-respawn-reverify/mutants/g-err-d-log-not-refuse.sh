#!/usr/bin/env sh
# MUTANT (G-ERR §5.5, LOGGED NOT REFUSED): a digest mismatch on (re)spawn is written to stderr but no
# longer returned as an error — spawnLocked falls through and starts the (tampered) helper anyway. Not
# expected of a sane fix attempt, but free to catch: G-ERR-a must go RED (the mismatch was observed and
# reported, but did not refuse).
set -eu
f=services/entail/client.go
grep -q 'return fmt.Errorf("entail artifact %q: digest mismatch on (re)spawn (have %s, want %s)", a.Path, got, a.SHA256)' "${f}" \
  || { echo "g-err-d: anchor not found" >&2; exit 1; }
perl -0pi -e 's/return fmt\.Errorf\("entail artifact %q: digest mismatch on \(re\)spawn \(have %s, want %s\)", a\.Path, got, a\.SHA256\)/fmt.Fprintf(os.Stderr, "entail artifact %q: digest mismatch on (re)spawn (have %s, want %s)\\n", a.Path, got, a.SHA256)/' "${f}"
grep -q 'fmt.Fprintf(os.Stderr, "entail artifact %q: digest mismatch on (re)spawn' "${f}" || { echo "g-err-d: did not apply" >&2; exit 1; }
exit 0

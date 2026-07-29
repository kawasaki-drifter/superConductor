#!/usr/bin/env sh
# MUTANT (G-OP-e) — THE SHELL SWALLOWS THE SHRED'S ERROR AND REPORTS THE MISSION DESTROYED.
#
# `Shell.Zeroize`'s last line becomes `_ = s.shred(); return nil`. The shred still RUNS — every other gate
# in this unit still passes, because every one of them asks only whether it ran — and the answer the
# operator gets stops depending on whether it worked.
#
# This is the shipping defect one layer down (OPEN-FINDINGS 24ZERO-P2), reproduced at the layer that can be
# observed on an unbundled host: `cmd/scd/provision.go:149-153` is `shred(); _ = os.Remove(wrappedPath);
# return nil` and `/v1/operator/zeroize` answers 200 `{"zeroized":true}` on precisely that nil. It is also
# exactly the kind of edit that gets made for a good reason — "the volume is scrubbed either way, don't
# fail the operator's request over a keychain hiccup" — which is how the swallow idiom always arrives.
#
# What it costs, measured: `LoadOrCreatePersistentKey` returns OSStatus -25308 on a LOCKED data-protection
# keychain, which is the state a CAPTURED box is in when the operator fires zeroize. The SE key survives,
# the mission is fully recoverable, `sealed.Zeroize()` scrubs the plaintext so the box looks shredded, and
# the operator is told at the confirm boundary that it is gone. docs/00 §3: destroying the key destroys the
# data, mathematically, not physically.
#
# A04 cannot see this: it scans the justfile, the pre-commit config and scripts/ for `|| true`, so the
# identical antipattern written in Go is outside its scan domain entirely.
#
# G-OP-e must go RED.
set -eu

# Anchored positionally on the function, not on the bare `return s.shred()` string: `#` is the s///
# delimiter because Go braces inside \Q…\E unbalance perl's brace-delimited form.
perl -0pi -e 's#\Qreturn ErrNothingToShred\E\n\t\}\n\t\Qreturn s.shred()\E#return ErrNothingToShred\n\t}\n\t_ = s.shred()\n\treturn nil#' \
    services/operator/operator.go

# Verify against CODE. The doc comment above Zeroize still says "Returns the refusal (or the shred's own
# error), nil on an authorised, SUCCESSFUL shred" and is left there ON PURPOSE — a check that read the
# comment would report success over a function that now returns nil unconditionally (docs/04 #5).
if ! grep -qF '_ = s.shred()' services/operator/operator.go; then
    echo "gop-e-shred-error-swallowed: mutation did not apply — Zeroize still returns the shred's error" >&2
    exit 1
fi

# Over-application: the shred must still RUN (or this reds G-OP-a instead, and certifies the wrong gate),
# the authorization must be untouched, and the cold-box branch must still be its own honest error.
if ! grep -qF 'if err := s.authorize(auth.Zeroize, grant, sig); err != nil {' services/operator/operator.go; then
    echo "gop-e-shred-error-swallowed: over-applied — Zeroize's authorization was disturbed (that is G-OP-b/c)" >&2
    exit 1
fi
if ! grep -qF 'return ErrNothingToShred' services/operator/operator.go; then
    echo "gop-e-shred-error-swallowed: over-applied — the cold-box branch was disturbed" >&2
    exit 1
fi
exit 0

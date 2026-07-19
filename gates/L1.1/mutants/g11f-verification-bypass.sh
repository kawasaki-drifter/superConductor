#!/usr/bin/env sh
# MUTANT (G1.1f) — a verification-bypass path appears in production source.
#
# "A verification you can turn off is one that will be off in the field, at 0300, by someone not
# thinking about provenance." This injects a REAL bypass: a *Router method that resolves and
# returns a Session WITHOUT hashing the artefact — the escape hatch someone adds "just to unblock
# a demo." Its name carries the forbidden tokens (insecure / skip-verify) in executable code, not
# a comment, so scanPkg (which strips comments per docs/04 #5) sees it.
# TestG11f_NoVerificationBypass must go RED.
#
# It compiles (an unused method is legal Go) and is a genuine, shippable bypass. Verified against
# CODE: the injected method is present. Explicit if/then.
set -eu

cat >> services/router/router.go <<'GO'

// injected by mutant g11f
func (r *Router) serveInsecureSkipVerify(c Capability, class string) (Session, error) {
	e, err := r.resolve(c, class)
	if err != nil {
		return Session{}, err
	}
	return Session{Model: e}, nil
}
GO

if ! grep -qE 'func \(r \*Router\) serveInsecureSkipVerify\(' services/router/router.go; then
    echo "g11f: the bypass method was not injected — mutation did not apply" >&2
    exit 1
fi
exit 0

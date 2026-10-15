#!/usr/bin/env sh
# MUTANT (G-L58-a) — status() CACHES the first e.bind(ctx) result instead of re-probing it on every
# call. This is the second defect CONTRACT.md's own "Mutants" section names: "drop the re-probe so
# the SECOND call still reads true while armed" — the exact "cached, not re-probed" shape the gate
# exists for (24LOADOUT-P6/AA-1, services/router.Router.Serve's own doc: "EVERY Serve, NEVER CACHED").
#
# Injected as two edits to cmd/scd/code.go: a package-level cache (hit flag + the two values) added
# right before status(), and the body changed to consult/populate it instead of calling e.bind(ctx)
# unconditionally. The binary still builds, boots and serves; the gate must catch the stale read by
# observing the wire across three calls, not a build break.
set -eu

perl -0777 -pi -e 's/(func \(e \*codeEngine\) status\(ctx context\.Context\) wireCodeStatus \{)/var (\n\tcodeStatusCacheHit     bool\n\tcodeStatusCacheServing bool\n\tcodeStatusCacheModel   string\n)\n\n$1/' cmd/scd/code.go

perl -0777 -pi -e 's/\tserving := false\n\tmodel := ""\n\tif _, sess, err := e\.bind\(ctx\); err == nil \{\n\t\tserving = true\n\t\tmodel = sess\.Model\.Name\n\t\}\n/\tserving := false\n\tmodel := ""\n\tif codeStatusCacheHit {\n\t\tserving = codeStatusCacheServing\n\t\tmodel = codeStatusCacheModel\n\t} else {\n\t\tif _, sess, err := e.bind(ctx); err == nil {\n\t\t\tserving = true\n\t\t\tmodel = sess.Model.Name\n\t\t}\n\t\tcodeStatusCacheHit = true\n\t\tcodeStatusCacheServing = serving\n\t\tcodeStatusCacheModel = model\n\t}\n/' cmd/scd/code.go

# Verify against CODE (comments are not evidence): both edits must now be present.
if ! grep -qF 'codeStatusCacheHit     bool' cmd/scd/code.go; then
    echo "g-l58-a-drop-the-reprobe: mutation did not apply (cache vars)" >&2
    exit 1
fi
if ! grep -qF 'if codeStatusCacheHit {' cmd/scd/code.go; then
    echo "g-l58-a-drop-the-reprobe: mutation did not apply (cache branch)" >&2
    exit 1
fi
exit 0

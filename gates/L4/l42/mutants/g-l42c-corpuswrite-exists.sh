#!/usr/bin/env sh
# MUTANT (G-L4.2c) — add a CorpusWrite data scope, making corpus-write grantable.
#
# docs/04 #4 / L2.2 reproduced: the corpus is read-mostly and the running system NEVER writes it, so
# the corpus-write scope must not EXIST to be granted. G-L4.2c proves that by ABSENCE — a fixture
# referencing plugin.CorpusWrite must not compile. This mutant adds the const, the exact regression
# the gate guards against ("the pack layer clearly needs to write the corpus, add the scope"). Now
# the fixture compiles, so the gate's `go build` of the must-not-compile fixture succeeds.
# TestGL42c_CorpusWriteUnconstructable must go RED.
#
# Verified against CODE: the CorpusWrite CONST (not a comment) now exists. The witness matches the
# const declaration exactly, so the many comment mentions of "CorpusWrite" do not fool it (docs/04
# #5 — a self-check fooled by a comment). Explicit if/then.
set -eu

perl -pi -e 's/\tRecordAppend DataScope = "record:append"/\tRecordAppend DataScope = "record:append"\n\tCorpusWrite  DataScope = "corpus:write"/' services/plugin/manifest.go

if ! grep -q 'CorpusWrite  DataScope = "corpus:write"' services/plugin/manifest.go; then
    echo "g-l42c-corpuswrite-exists: the CorpusWrite const was not added — mutation did not apply" >&2
    exit 1
fi
exit 0

#!/usr/bin/env sh
# MUTANT (G-PT-h) — THE UNIT'S OWN FIX PROPERTY, DELETED. Zeroize returns nil whatever survived.
#
# THIS IS THE MUTANT THE BUILDER ASKED FOR (REPORT-24ZERO-P3 §3, H-pt-7 row 1), AND IT WAS MEASURED
# GREEN, 7/7, AGAINST THE ACCEPTED GATE SET. That is the strongest single sentence in that report:
# 24ZERO-P3's whole fix property (2) is that a destroy step on the irreversible path may not have a
# signature with nowhere to put a failure — and a `Zeroize() error` that answers nil regardless has the
# signature and none of the property. The type is now the thing that reassures the reader, which makes
# this regression LESS likely to be caught by eye than the void version it replaced.
#
# Why nothing saw it: G-PT-g asks Zeroize for a nil on a HEALTHY mission (anti-vacuity, correctly), and
# nothing constructed a mission whose Zeroize FAILS. G-PT-a drives ShredCorpusFile directly, so the
# propagation shredFile -> shredDBFiles -> Scrub -> Zeroize was never exercised in the failing direction.
# G-PT-h builds that mission — a real sealed store on a real RAM scratch whose working plaintext cannot be
# unlinked — and this mutant is the certification that it does something.
#
# The reachable state is the one the finding is about: a locked or captured appliance, where the unlink is
# refused and the volume will not detach, at the moment the operator fires the one irreversible act.
#
# G-PT-h must go RED.
set -eu

perl -0pi -e 's#\Qs.key.destroy() // crypto-shred the DEK (idempotent: a re-fired zeroize must not report a second failure)\E\n\s*\Qreturn errors.Join(problems...)\E#s.key.destroy()\n\t_ = problems\n\treturn nil // MUTANT g-pt-h: the destroy step reports success whatever survived#' \
    services/knowledge/sealed_open.go

# Verify against CODE. The doc comment above Zeroize still says "IT RETURNS A NON-NIL ERROR NAMING WHAT
# SURVIVED" on purpose — prose is not evidence (docs/04 #5).
if ! grep -qF 'MUTANT g-pt-h: the destroy step reports success whatever survived' services/knowledge/sealed_open.go; then
    echo "g-pt-h-zeroize-reports-nil: mutation did not apply — Zeroize still reports what survived" >&2
    exit 1
fi

# Over-application, positionally: Scrub ends in the SAME line (`return errors.Join(problems...)`) and is
# the other mutant's subject. Exactly one such return must be left — Scrub's.
if [ "$(grep -cF 'return errors.Join(problems...)' services/knowledge/sealed_open.go)" != "0" ]; then
    echo "g-pt-h-zeroize-reports-nil: over-applied — sealed_open.go should have no joined-problems return left" >&2
    exit 1
fi
if ! grep -qF 'return errors.Join(problems...)' services/knowledge/seal_db.go; then
    echo "g-pt-h-zeroize-reports-nil: over-applied — Scrub (seal_db.go) was disturbed; this mutant is about Zeroize" >&2
    exit 1
fi
# ...and the two things Zeroize DOES must survive: the scrub and the detach are still attempted, so this
# stays "the report is a lie" rather than "the destruction stopped happening".
if ! grep -qF 'if err := s.sealed.Scrub(); err != nil {' services/knowledge/sealed_open.go; then
    echo "g-pt-h-zeroize-reports-nil: over-applied — the scrub call was disturbed" >&2
    exit 1
fi
if ! grep -qF 'if err := s.detachScratch(); err != nil {' services/knowledge/sealed_open.go; then
    echo "g-pt-h-zeroize-reports-nil: over-applied — the detach call was disturbed" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "g-pt-h-zeroize-reports-nil: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
exit 0

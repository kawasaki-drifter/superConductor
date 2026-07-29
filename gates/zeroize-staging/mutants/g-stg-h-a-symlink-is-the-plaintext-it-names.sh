#!/usr/bin/env sh
# MUTANT for G-STG-h (the destruction does not reach outside the directory it is scoped to — 24STAGE-P3,
# second effect: the shred that is too STRONG).
#
# THE DEFECT: the traversal's classification goes back to `!info.IsDir()`. That is the code that SHIPPED at
# 4597e00 and it is one word, which is the whole reason 24STAGE-P3 was a HIGH: every non-directory entry is
# taken to BE the plaintext it appears to be, and a symlink is neither.
#
#   shredFile opens the path O_WRONLY (seal_db.go:53) and open(2) FOLLOWS a link, so the random-byte
#   overwrite lands on the TARGET — wherever on the box that target lives — while only the os.Remove lands
#   on the link. Prover pass 38 measured 83 bytes of the operator's notes overwritten and the whole call
#   reporting nil. This is the direction nothing was watching: every other gate in this unit asks "did the
#   plaintext survive?", i.e. whether the destruction was too WEAK.
#
# It reproduces the FIRST effect too (a link is filed as plaintext), which is why its .gate is G-STG-h and
# not G-STG-g: G-STG-g's subject is the staging PATH, reached before the classification, and g-stg-g-the-
# walk-follows-the-configured-path is the mutant for that one. Kept separate deliberately — the two effects
# were separate findings in the row and each gate must be certified by a mutant that reds IT.
#
# EFFECT: the operator's file outside the staging dir is overwritten with random bytes -> G-STG-h RED.
set -e
f="services/knowledge/staging_shred.go"
[ -f "$f" ] || { echo "mutant g-stg-h: $f missing" >&2; exit 1; }

if ! grep -qxF '		case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-h: the entry-type classification not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

perl -0pi -e 's#\Q		case info.Mode().IsRegular():\E\n.*?\n\Q			sc.plaintext = append(sc.plaintext, p)\E\n\Q		case info.Mode()&os.ModeSymlink != 0:\E\n\Q			sc.classifyLink(root, p)\E#\t\tcase !info.IsDir(): // MUTANT g-stg-h: !IsDir, as 24STAGE-P3 shipped — a symlink IS taken to be the plaintext it names\n\t\t\tsc.plaintext = append(sc.plaintext, p)#s' "$f"

# Verify against CODE, both directions. A comment is never evidence (docs/04 #5): the doc comment above
# still says "IsRegular, not !IsDir" and every paragraph about the bound is still in the file, deliberately.
grep -qF 'MUTANT g-stg-h' "$f" || { echo "mutant g-stg-h: marker not present after mutation" >&2; exit 1; }
grep -qxF '		case !info.IsDir(): // MUTANT g-stg-h: !IsDir, as 24STAGE-P3 shipped — a symlink IS taken to be the plaintext it names' "$f" ||
    { echo "mutant g-stg-h: the !IsDir classification is not in the source — the mutation did not land" >&2; exit 1; }
if grep -qF 'case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-h: the IsRegular classification survives — the mutation did not land" >&2
    exit 1
fi
# A DELETION mutant needs a post-check that the deleted thing is GONE (H-p3-7, the builder's, and it is
# right: g-reopen-d rotted SILENTLY last round precisely because a deletion that did not happen looks
# exactly like one that did). The link classifier must no longer be REACHED from the traversal.
if grep -qF 'sc.classifyLink(root, p)' "$f"; then
    echo "mutant g-stg-h: the traversal still routes symlinks to the classifier — the mutation did not land" >&2
    exit 1
fi
# ...and the destruction must still be the overwriting one, or the mutant proves something else entirely.
grep -qF 'if err := shredFile(p); err != nil {' "$f" ||
    { echo "mutant g-stg-h: over-applied — the plaintext loop no longer calls shredFile." >&2; exit 1; }

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-h: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-h applied: the traversal classifies on !IsDir, so shredFile follows a link out of the staging dir"

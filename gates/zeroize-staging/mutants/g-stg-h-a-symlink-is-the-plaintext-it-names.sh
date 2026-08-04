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
# RE-AUTHORED 2026-07-30 (24STAGE-P6 acceptance, reviewer's, and it is not a repair of a broken mutant — it
# is a SECOND SITE arriving). This mutant was ONE line and it MEASURED GREEN at a61d5b2, correctly: obligation
# 11 put `O_NOFOLLOW` on the destruction's own open, so a symlink handed to shredFile by a mutated traversal is
# refused by the kernel and the operator's bytes survive. THE LAW (REVIEW-24STAGE-P5-accept.md §2): a mutant
# that removes only PART of a multi-decision fix MEASURES GREEN — the other decisions contain it. The builder
# measured which decision holds this one, arm by arm, and handed the table over (REPORT-24STAGE-P6-builder.md
# §4): D2, `O_NOFOLLOW`.
#
# So the mutation is now the PAIR, because the property is now held in two places and the defect is only a
# defect when both are absent. It is still one believable regression: the traversal classifies on `!IsDir` and
# the destruction opens the artefact the way it did for the whole life of the product before 24STAGE-P6.
set -e
f="services/knowledge/staging_shred.go"
g="services/knowledge/staging_links_unix.go"
[ -f "$f" ] || { echo "mutant g-stg-h: $f missing" >&2; exit 1; }
[ -f "$g" ] || { echo "mutant g-stg-h: $g missing" >&2; exit 1; }

if ! grep -qxF '		case info.Mode().IsRegular():' "$f"; then
    echo "mutant g-stg-h: the entry-type classification not found — the mutant has ROTTED against the source it targets; re-author it" >&2
    exit 1
fi

# RE-ANCHORED 2026-08-04 (r61) — 24SPILL-P19's CENSUS. The regular-file case no longer appends to
# sc.plaintext at all: it reads the entry's link count, tallies it in nameCensus and holds the entry in
# `regulars`, and the plaintext set is decided AFTER the walk. The symlink case also gained an `own`
# argument (24SPILL-P23). So the old site-1 pattern matched nothing and this mutant reported ROT.
#
# THE MUTATION IS UNCHANGED IN SUBSTANCE: the classification becomes `!info.IsDir()`, so a symlink is
# admitted as though it were the plaintext it names, and the symlink case — the one thing standing between
# this destruction and a file outside the staging directory — stops existing. It admits into `regulars`
# rather than sc.plaintext because that is where an admitted entry goes now; with no link count read, the
# census discharges it (names 0 <= 1) and it reaches the shred exactly as before.
perl -0pi -e 's#\Q		case info.Mode().IsRegular():\E.*?\Q			sc.classifyLink(root, entry, own)\E#\t\tcase !info.IsDir(): // MUTANT g-stg-h: !IsDir, as 24STAGE-P3 shipped — a symlink IS taken to be the plaintext it names\n\t\t\tregulars = append(regulars, entry)#s' "$f"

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
if grep -qF 'sc.classifyLink(root, entry, own)' "$f"; then
    echo "mutant g-stg-h: the traversal still routes symlinks to the classifier — the mutation did not land" >&2
    exit 1
fi
# ...and the destruction must still be the overwriting one, or the mutant proves something else entirely.
grep -qF 'if err := shredClassified(sc.root, e); err != nil {' "$f" ||
    { echo "mutant g-stg-h: over-applied — the plaintext loop no longer calls shredClassified." >&2; exit 1; }

# --- SITE 2: the DESTRUCTION's own open stops declining a link (obligation 11, 24STAGE-P6) -------------
# This is `os.OpenFile(path, os.O_WRONLY, 0)` as it stood for the whole life of the product before a61d5b2,
# expressed at the one line that decides it. O_NONBLOCK is left alone deliberately: this mutant is about
# FOLLOWING, and g-stg-k-the-fifo-is-opened-like-a-file is the one that removes the other flag.
anchor2='const destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK'
if ! grep -qxF "${anchor2}" "$g"; then
    echo "mutant g-stg-h: the destruction's open flags are not where this mutant expects them — it has ROTTED" >&2
    echo "  against the source it targets; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Qconst destructionOpenFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK\E#const destructionOpenFlags = syscall.O_NONBLOCK // MUTANT g-stg-h: the destruction FOLLOWS the name again#' "$g"

# Verify against CODE. The paragraphs above this line still explain that O_NOFOLLOW is obligation 11 and cite
# the ELOOP measurement, ON PURPOSE (docs/04 #5): a self-check that read them would certify a destruction
# that follows links. The DELETION post-check is an exact-line check and not a count, because
# `syscall.O_NOFOLLOW` also appears in that prose — a count guard on a recurring string is the rot class the
# builder diagnosed at REPORT-24STAGE-P6-builder.md §4.
grep -qxF 'const destructionOpenFlags = syscall.O_NONBLOCK // MUTANT g-stg-h: the destruction FOLLOWS the name again' "$g" ||
    { echo "mutant g-stg-h: the mutated flags line is not in the source — the mutation did not land" >&2; exit 1; }
if grep -qxF "${anchor2}" "$g"; then
    echo "mutant g-stg-h: the O_NOFOLLOW flag SURVIVES — the mutation did not land" >&2
    exit 1
fi
# Over-application: the fstat-based bound must be UNTOUCHED. If it went too, this stops being the symlink
# mutant and becomes the hard-link one (g-stg-j-24stage-p4-as-it-shipped's second site).
grep -qF 'names, ok := hardLinkCount(fi)' services/knowledge/seal_db.go ||
    { echo "mutant g-stg-h: over-applied — descriptorRefusal's link count was disturbed" >&2; exit 1; }

# --- SITE 3: the destruction resolves the collected PATHNAME again (obligation 11, 24STAGE-P7) ----------
#
# RE-AUTHORED 2026-07-30 (24STAGE-P7 acceptance, reviewer's, and again NOT a repair — a THIRD SITE arriving,
# by exactly the law the site-2 note above records). At aeffbac0 the two-site mutant MEASURED GREEN and the
# gate was not vacuous: `scanStagingDir` now takes `os.OpenRoot` before it walks and every destruction
# resolves its name THROUGH that descriptor, and os.Root refuses a name that leaves the root whatever the
# open flags say. So with the pin in place a symlink out of the staging directory cannot be followed even by
# a destruction that has been told not to decline links — measured, this mutant GREEN, G-STG-h passing.
#
# WHICH MAKES O_NOFOLLOW A NO-OP THROUGH THE PIN, and that is the builder's measurement (H-p7-1, and the
# commit message of c726748c): os.Root resolves in-root symlinks ITSELF. So the minimal set of decisions
# whose absence breaks G-STG-h's property is now THREE — the classification admits the link, the pin stops
# refusing the escape, and the open stops declining it — and a mutant short of any one of them measures
# green because the others contain it. This is the product as it stood at 4597e00, one believable revert.
if [ "$(grep -cF 'return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})' "$f")" != "1" ]; then
    echo "mutant g-stg-h: the destruction's target construction is not where this mutant expects it — it has" >&2
    echo "  ROTTED against the source it targets; re-author it" >&2
    exit 1
fi
perl -0pi -e 's#\Q	return shredTarget(destructionTarget{root: root, name: e.rel, display: e.path, want: &e.id})\E#\treturn shredTarget(destructionTarget{name: e.path, display: e.path}) // MUTANT g-stg-h site 3: the destruction resolves the collected pathname again#' "$f"

grep -qF 'MUTANT g-stg-h site 3' "$f" || { echo "mutant g-stg-h: site 3 marker absent" >&2; exit 1; }
if grep -qF 'destructionTarget{root: root, name: e.rel' "$f"; then
    echo "mutant g-stg-h: the pin is still routed to the destruction — site 3 did not land" >&2
    exit 1
fi
# The PIN ITSELF must survive, because pruneClassified still uses it and a mutant that removed os.OpenRoot
# would red four other gates in this unit and name none of them.
grep -qF 'pinned, perr := os.OpenRoot(root)' "$f" ||
    { echo "mutant g-stg-h: over-applied — the scan's pin was disturbed" >&2; exit 1; }

# GUARD THE DIFF, per file, and the two halves are guarded DIFFERENTLY on purpose.
#
# The flags line is one line and nothing else in that file may move, so it is pinned exactly. The traversal's
# half deletes a THIRTEEN-LINE PROSE BLOCK along with the four lines of code (the perl anchors span it, which
# is deliberate — docs/04 #5: the comments explaining the bound are left standing so that a self-check reading
# them would certify a shred with no bound). Pinning that number would pin a paragraph any live row may
# rewrite, which is the rot class this idiom exists to avoid — so the traversal half is guarded by ADDED lines
# plus the deletion post-checks above, and the flags half carries the exact -1/+1.
dg="$(git diff -U0 HEAD -- "$g")"
ag="$(printf '%s\n' "${dg}" | grep -c '^+[^+]' || true)"
rg="$(printf '%s\n' "${dg}" | grep -c '^-[^-]' || true)"
if [ "${rg}" != "1" ] || [ "${ag}" != "1" ]; then
    echo "mutant g-stg-h: the flags mutation's diff against HEAD is -${rg}/+${ag} lines; it must be exactly the" >&2
    echo "  one destructionOpenFlags line:" >&2
    printf '%s\n' "${dg}" >&2
    exit 1
fi
af="$(git diff -U0 HEAD -- "$f" | grep -c '^+[^+]' || true)"
if [ "${af}" != "2" ]; then
    echo "mutant g-stg-h: the staging_shred.go mutation ADDED ${af} lines, not the marker case and the" >&2
    echo "  pathname-resolved target (site 3):" >&2
    git diff -U0 HEAD -- "$f" >&2
    exit 1
fi

if ! buildout=$(go build ./services/knowledge/ 2>&1); then
    echo "mutant g-stg-h: the mutated tree DOES NOT COMPILE — a compile-fail RED certifies nothing." >&2
    echo "$buildout" >&2
    exit 1
fi
echo "mutant g-stg-h applied: the traversal classifies on !IsDir AND the destruction's open follows a link again"

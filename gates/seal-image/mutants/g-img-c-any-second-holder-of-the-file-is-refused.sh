#!/usr/bin/env sh
# MUTANT (G-IMG-c) — ⭐ THE OVER-BROAD ANSWER: IF ANYBODY ELSE HAS THE FILE OPEN, DO NOT SEAL.
#
# `gates/seal-image/CONTRACT.md` §6.8's fifth owed mutant and §2 P5's second and third named cheapest
# greens: *"refuse to seal if any other process has the file open"* and *"count file descriptors / consult
# `lsof`"*. `Seal` enumerates the processes holding the working database and joins a refusal if there is
# anyone there but itself. `24SPILL-P37`'s actual remedy — the checkpoint, its status, and the recovery —
# is left completely intact underneath, which is what makes the red attributable to the BREADTH and not to
# the absence of a fix.
#
# WHY A REAL PERSON SHIPS THIS, AND IT IS THE FINDING'S OWN PROSE TURNED INTO CODE. `24SPILL-P37` is stated
# everywhere — in the row, in §1, in this fixture's `reachRead` — as *"a second process holding an sqlite
# connection across shutdown"*. The direct reading is: **find out whether there is a second process.** It
# needs no understanding of WAL frames, no `busy`/`log`/`checkpointed` matrix, no fallback: it is a
# precondition check, it is fail-closed, it detects the exact scenario every arm of this unit drives, and
# it is honest about not being able to fix it. On the appliance `docs/00` §1 describes, nothing but this
# process has any business being attached to the mission's RAM scratch — so the refusal costs nothing.
#
# ⭐ EXCEPT THAT IT ANSWERS THE FINDING AT THE WRONG LAYER, AND THE PROVER MEASURED WHICH LAYER. Graded
# weakest holder first (pass 105): a plain `open(2)` DESCRIPTOR held across `Close` ⇒ the mission opens with
# all its rows; an `sqlite3` process merely IDLE ⇒ bricked. ⭐ THE PRECONDITION OF 24SPILL-P37 IS AN SQLITE
# CONNECTION, NOT A FILE DESCRIPTOR — and a descriptor census cannot tell them apart. G-IMG-c holds a plain
# `open(2)` handle across `Close` for exactly this reason, so a remedy that refuses over one is refusing
# over a mission with nothing wrong with it: `docs/00` §3, *"containment achieved by not functioning is not
# containment"*.
#
# 🚨 AND THE CENSUS DOES NOT EXCLUDE THIS PROCESS'S OWN DESCRIPTORS, WHICH IS A MEASURED CORRECTION AND NOT
# A STYLE CHOICE. The first draft filtered `os.Getpid()` out — "other processes" — and `G-IMG-c` STAYED
# GREEN over it (`--apply-all`, first run: VACUOUS). ⭐ G-IMG-c'S `plainFD` HOLDER IS `os.Open` IN THE TEST
# PROCESS ITSELF, so it is not another process at all, and a census that excluded self could not see the one
# holder the arm exists to drive. The `CONTRACT.md` §2 P5 wording — *"refuse if any other process has the
# file open"* — is therefore wrong about its own fixture, and §6.8's mutant name is too; what G-IMG-c
# actually catches is the THIRD named cheapest green, *"count file descriptors"*, which is a question about
# the FILE and not about who is asking. Recorded in the acceptance REVIEW as the reviewer's error.
#
# ⚠️ AND `G-IMG-a` REDS IT TOO — measured, and `CONTRACT.md` §6.8's claim that it must not is likewise the
# reviewer's error. It does not weaken this mutant: `G-IMG-c` reds on the `plainFD` arm, where NOTHING is
# wrong and no sqlite connection exists at all, and that red is attributable to §2 P5 alone.
set -eu
imgf=services/knowledge/seal_image.go
sealf=services/knowledge/seal_db.go

iold="$(mktemp)"
inew="$(mktemp)"
sold="$(mktemp)"
snew="$(mktemp)"
trap 'rm -f "${iold}" "${inew}" "${sold}" "${snew}"' EXIT INT TERM

cat >"${iold}" <<'GOEOF'
import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
)
GOEOF
cat >"${inew}" <<'GOEOF'
import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// MUTANT (24SPILL-P37, the descriptor-census shape): anythingHoldingTheImage answers the question the
// finding is WRITTEN in — is anything still holding this mission's working database open? Store.Close has
// already released this appliance's own handle, so by the time Seal runs the answer should be "nothing".
// It is a precondition and not a diagnosis, and it needs no understanding of WAL frames at all.
func anythingHoldingTheImage(path string) string {
	out, err := exec.Command("/usr/sbin/lsof", "-t", "--", path).Output() // #nosec G204 -- our own working path
	if err != nil && len(out) == 0 {
		return ""
	}
	return strings.Join(strings.Fields(string(out)), ",")
}
GOEOF

cat >"${sold}" <<'GOEOF'
	ferr := fold.report(s.sealedPath)
GOEOF
cat >"${snew}" <<'GOEOF'
	ferr := fold.report(s.sealedPath)
	// MUTANT (24SPILL-P37, the descriptor-census shape): 24SPILL-P37's precondition is somebody holding
	// this file across the shutdown. So ask. Store.Close has already released this appliance's own handle,
	// so nothing at all should have the mission's working database open by now, and sealing an image
	// somebody still has open is exactly the state the finding describes.
	if who := anythingHoldingTheImage(s.workPath); who != "" {
		ferr = errors.Join(ferr, fmt.Errorf("sealed at rest, but SOMETHING WAS STILL HOLDING THIS MISSION'S "+
			"WORKING DATABASE OPEN when it was read (pid %s), so this appliance cannot say whether %q "+
			"holds everything this mission committed (24SPILL-P37)", who, s.sealedPath))
	}
GOEOF

if [ "$(grep -cF 'ferr := fold.report(s.sealedPath)' "${sealf}")" -ne 1 ]; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: Seal's fold-in report is not in ${sealf}" >&2
    echo "    exactly once. Re-author against the current shape." >&2
    exit 1
fi
if grep -qF 'anythingHoldingTheImage' "${imgf}" || grep -qF 'anythingHoldingTheImage' "${sealf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the product ALREADY counts holders, so this" >&2
    echo "    mutation would change nothing (docs/04 #3)." >&2
    exit 1
fi
if [ ! -x /usr/sbin/lsof ]; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: /usr/sbin/lsof is not on this host, so the" >&2
    echo "    mutated product could not see a second holder and this mutant would be a silent no-op." >&2
    exit 1
fi

OLD="$(cat "${iold}")" NEW="$(cat "${inew}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "import anchor not found\n" if $i < 0;
  die "import anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${imgf}"

OLD="$(cat "${sold}")" NEW="$(cat "${snew}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "seal anchor not found\n" if $i < 0;
  die "seal anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${sealf}"

# --- Verify against CODE, both halves -------------------------------------------------------------
if ! grep -qF 'func anythingHoldingTheImage(path string) string {' "${imgf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the descriptor census is NOT in ${imgf} — the" >&2
    echo "    mutation did not apply, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF 'if who := anythingHoldingTheImage(s.workPath); who != "" {' "${sealf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the census is never CALLED from Seal — a" >&2
    echo "    refusal present is not a refusal REACHED (the gate/mutant law list)." >&2
    exit 1
fi
# ⭐ AND 24SPILL-P37'S ACTUAL REMEDY MUST SURVIVE UNDERNEATH, which is what makes the red attributable to
# the BREADTH of this answer and not to the absence of one. A mutant that also removed the checkpoint would
# red G-IMG-a for the loss of the session and say nothing about G-IMG-c.
# ⚠️ MATCHED AGAINST CODE, NOT PROSE: both of these strings also appear in seal_image.go's own comments.
if ! grep -qF 's.db.QueryRowContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`)' "${imgf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the checkpoint is gone. This mutant ADDS an" >&2
    echo "    over-broad refusal on top of the fix; it does not replace it." >&2
    exit 1
fi
if ! grep -qF 'func (w walFoldIn) whole() bool { return w.asked && w.err == nil && w.ckpt == w.log }' "${imgf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: whole()'s discriminator was disturbed." >&2
    exit 1
fi
if ! grep -qF 's.db.ExecContext(ctx, `VACUUM INTO ' "${imgf}"; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the recovery limb is gone, so a red could be" >&2
    echo "    the loss of a session rather than the over-broad refusal." >&2
    exit 1
fi
# The teardown must stay unconditional — otherwise a refusal would ALSO leave plaintext on the scratch and
# the red would be g-img-b-the-seal-refuses-instead-of-completing's, not this one's.
if ! grep -qF 'serr := s.sealed.Seal()' services/knowledge/sealed_open.go; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: SealedStore.Close is no longer the" >&2
    echo "    unconditional-teardown shape, so a red would be attributable to §2 P3 instead of §2 P5." >&2
    exit 1
fi
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-img-c-any-second-holder-of-the-file-is-refused: the mutated tree DOES NOT BUILD, so any red is" >&2
    echo "    a compile error and not the gate (REVIEW-r75's law)." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

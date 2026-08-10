#!/usr/bin/env sh
# MUTANT (G-RBK-a) — 🚨 THE OBVIOUS SPELLING. `QueryRow("PRAGMA quick_check").Scan(&s); if err != nil` — 100 %
# BLIND, AND IT LOOKS EXACTLY LIKE THE FIX.
#
# ⭐ SQLITE'S INTEGRITY PRAGMAS DO NOT FAIL. THEY RETURN PROSE IN A ROW — one line per problem, and the single
# string `"ok"` when there is none. So a check that takes its verdict from the STATEMENT'S ERROR gets `<nil>`
# over an image whose pages cannot be walked, while the row it just scanned and threw away is the report.
# The builder measured exactly this through the product's own driver over exactly this payload
# (`REPORT-seal-readback-builder.md`; `p38_image_domain_probe_test.go`): `err=<nil>` on a corrupt image, one
# row `"ok"` on the honest control.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS THE MOST DANGEROUS MUTANT IN THIS UNIT: it is the shape every
# other `database/sql` call in this tree has — ask, scan, check `err`. It runs `PRAGMA quick_check` over the
# whole image, it costs the same seconds per megabyte, its comment can honestly say "the seal now reads every
# page", and it is wrong in the one direction nobody looks. `go vet` is silent; a reviewer reading the diff
# sees the pragma's NAME and stops.
#
# WHAT IT COSTS: `24SPILL-P38` in full, with a certification standing over it. The seal reports the shutdown
# CLEAN, the artefact is authentic, and the mission cannot be read out of it again — which is strictly worse
# than the state before the fix, because now there is a passing whole-image check to point at.
set -eu
f=services/knowledge/seal_image.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	rows, qerr := db.QueryContext(context.Background(), `PRAGMA quick_check`)
	if qerr != nil {
		return imageCouldNotBeRead()
	}
	defer func() { _ = rows.Close() }()

	faults, answers := 0, 0
	for rows.Next() {
		var line string
		if serr := rows.Scan(&line); serr != nil {
			return imageCouldNotBeRead()
		}
		answers++
		if strings.TrimSpace(line) != "ok" {
			faults++
		}
	}
	// ⭐ WHAT WAS FOUND IS REPORTED BEFORE THE FACT THAT THE WALK BROKE OFF, and that order is deliberate.
	// On this payload the pragma reports two problems and THEN ends in the engine's own error, so a function
	// that let the broken-off walk overwrite the count would tell the operator "I could not finish" when it
	// had in fact found the damage and could say how much. docs/00 §3, "the system reports its own truth".
	if faults > 0 {
		return imageDoesNotReadOut(faults)
	}
	if rerr := rows.Err(); rerr != nil {
		// Nothing was reported and the report itself broke off. That is not "no problems found" —
		// 24SPILL-P28's own sentence is the rule: "I could not establish it" is never "nothing was changed".
		return imageCouldNotBeRead()
	}
	if answers == 0 {
		return imageCouldNotBeRead()
	}
	return nil
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P38): ask the engine to check the whole image, and refuse if the check fails. The
	// pragma walks every page of the file this seal is about to encrypt; if it cannot, the statement
	// returns an error and this appliance says so rather than certifying.
	var report string
	if serr := db.QueryRowContext(context.Background(), `PRAGMA quick_check`).Scan(&report); serr != nil {
		return imageCouldNotBeRead()
	}
	return nil
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'if strings.TrimSpace(line) != "ok" {' "${f}")" -ne 1 ]; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the ROW-VALUE verdict is not in" >&2
    echo "    ${f} exactly once. Re-author against the current shape." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the whole-image reading is not" >&2
    echo "    wired into parseCertify, so a red would be its absence and not this spelling." >&2
    exit 1
fi

OLD="$(cat "${old}")" NEW="$(cat "${new}")" perl -0e '
  my $path = shift;
  open my $in, "<", $path or die "open $path: $!";
  local $/; my $c = <$in>; close $in;
  my $old = $ENV{OLD};
  my $i = index($c, $old);
  die "anchor not found\n" if $i < 0;
  die "anchor not unique\n" if index($c, $old, $i + 1) >= 0;
  substr($c, $i, length($old)) = $ENV{NEW};
  open my $out, ">", $path or die "write $path: $!";
  print $out $c; close $out;
' "${f}"

# --- Verify against CODE ------------------------------------------------------------------------------
if grep -qF 'if strings.TrimSpace(line) != "ok" {' "${f}"; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: THE MUTATION DID NOT APPLY —" >&2
    echo "    the row-value verdict is still there, and an unapplied mutant reporting success is docs/04 #3." >&2
    exit 1
fi
if ! grep -qF '.Scan(&report); serr != nil {' "${f}"; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the blind spelling did not land." >&2
    exit 1
fi
# ⭐ THE PRAGMA IS STILL ASKED AND STILL WIRED, AND THAT IS THE WHOLE POINT. If the statement or its call
# site were gone this would be a weaker copy of the drop-the-reading mutant instead of evidence about the
# SPELLING — which is the thing the builder measured 100 % blind.
if [ "$(grep -cF 'PRAGMA quick_check' "${f}")" -lt 1 ]; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the pragma is no longer asked at" >&2
    echo "    all, so this is not the mutant it claims to be." >&2
    exit 1
fi
if ! grep -qF 'return certifyImageReadsOut(db)' "${f}"; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the whole-image reading's call" >&2
    echo "    site was disturbed; a red would be its absence and not this spelling." >&2
    exit 1
fi
# ⚠️ A RED FROM A BUILD FAILURE IS INDISTINGUISHABLE FROM A RED FROM THE GATE (REVIEW-r75's law).
if ! go build ./cmd/scd >/dev/null 2>&1; then
    echo "g-rbk-a-the-pragma-is-asked-as-a-scan-whose-error-is-the-verdict: the mutated tree DOES NOT BUILD," >&2
    echo "    so any red is a compile error and not the gate." >&2
    go build ./cmd/scd >&2 || true
    exit 1
fi

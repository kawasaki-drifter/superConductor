#!/usr/bin/env sh
# MUTANT (G-SXS-c, §2 Q3) — 🚨 A TABLE THE PRODUCT DECLARES STOPS BEING WRITTEN, AND EVERY PAGE SWEEP IN THE
# TREE STAYS GREEN OVER IT. `ensureKeyedGenesis` no longer writes the `record_keyed` marker, so the table is
# still in the schema, still empty, and owns no page any damage class can contain.
#
# ⭐ THIS IS `24SPILL-P47`'s OWN LAW, RUN BACKWARDS. The arm's law is *"a page only exists because a table put
# it there"* — so a page sweep is only as wide as the tables the fixture has ROWS in. This mutation removes
# the rows rather than the table, which is the version no schema check and no page enumeration can see: the
# image still declares `record_keyed`, `sqlite_master` still lists it, and it contributes NOTHING.
#
# WHY A REAL PERSON SHIPS THIS, AND WHY IT IS SILENT: `record_keyed` is `24REC-P3`'s marker. It is written
# ONCE, at the first keying, and it is read only when the anchor is ABSENT — to tell a genuinely cold
# appliance apart from one whose record and anchor were both dropped. So on every honest mission the marker
# is written and never consulted: `VerifyRecord` passes, the seal certifies, the citing path answers, the
# record reads, `SealedStore.Close` re-seals. NOTHING GOES RED. The defect surfaces only on the day someone
# wipes the record — which is the day the marker existed for, and by then it is not there to disambiguate.
# The `ON CONFLICT DO NOTHING` insert reads as belt-and-braces beside the genesis anchor written four lines
# below it, and deleting it as a redundant write is a plausible tidy-up.
#
# ⚠️ AND IT IS INVISIBLE TO `G-SXS-a`, WHICH IS THE POINT OF HAVING THIS ARM AT ALL. The sweep still finds
# twelve damageable pages instead of thirteen, still refuses on them, still renders this appliance's words —
# `24SPILL-P47`'s own property is completely unaffected. The only thing that changes is that ONE TABLE OF THE
# MISSION HAS SILENTLY LEFT THE DOMAIN, which is exactly how `gates/engine-words-seam`'s 24-page sweep and
# the builder's own 28-page census both concluded the boot was clean while it was leaking.
#
# WHAT IT COSTS: `24REC-P3`'s drop-both detection. A wiped keyed record reads as a cold appliance again.
set -eu
f=services/knowledge/record_chain.go

old="$(mktemp)"
new="$(mktemp)"
trap 'rm -f "${old}" "${new}"' EXIT INT TERM

cat >"${old}" <<'GOEOF'
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO record_keyed (id, mac) VALUES (0, ?) ON CONFLICT(id) DO NOTHING`, s.keyedMarkerMAC()); err != nil {
		return fmt.Errorf("keyed genesis: write marker: %w", err)
	}
GOEOF
cat >"${new}" <<'GOEOF'
	// MUTANT (24SPILL-P47 / CONTRACT §2 Q3): the keyed marker is no longer written. The table stays in the
	// schema and stays empty — a redundant write removed beside the genesis anchor below.
GOEOF

# --- Verify the anchor is the CODE this mutant is about -----------------------------------------------
if [ "$(grep -cF 'INSERT INTO record_keyed (id, mac) VALUES (0, ?) ON CONFLICT(id) DO NOTHING' "${f}")" -ne 1 ]; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: the record_keyed marker insert is not in ${f} exactly" >&2
    echo "    once. Re-author this mutant against the current shape." >&2
    exit 1
fi
if [ "$(grep -cF 'INSERT INTO record_anchor (id, count, tail_hash, mac) VALUES (0, 0, ?, ?) ON CONFLICT(id) DO NOTHING' "${f}")" -ne 1 ]; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: the genesis ANCHOR insert is not where this mutant" >&2
    echo "    expects it, so the claim that only the MARKER stops being written cannot be made." >&2
    exit 1
fi
if [ "$(grep -cF 'CREATE TABLE IF NOT EXISTS record_keyed (' services/knowledge/store.go)" -ne 1 ]; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: record_keyed is not declared by the schema in" >&2
    echo "    services/knowledge/store.go. The whole point of this mutation is a DECLARED table with no" >&2
    echo "    rows; if the table is gone the census would not see it at all." >&2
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
if grep -qF 'INSERT INTO record_keyed (id, mac) VALUES (0, ?) ON CONFLICT(id) DO NOTHING' "${f}"; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: THE MUTATION DID NOT APPLY — the marker insert is" >&2
    echo "    still in ${f} (docs/04 #3)." >&2
    exit 1
fi
if ! grep -qF 'MUTANT (24SPILL-P47 / CONTRACT §2 Q3): the keyed marker is no longer written' "${f}"; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: the replacement text is not in ${f}." >&2
    exit 1
fi
if [ "$(grep -cF 'INSERT INTO record_anchor (id, count, tail_hash, mac) VALUES (0, 0, ?, ?) ON CONFLICT(id) DO NOTHING' "${f}")" -ne 1 ]; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: the genesis anchor insert was disturbed. This mutant" >&2
    echo "    removes ONE write and its claim is that the honest mission still boots, verifies and seals." >&2
    exit 1
fi
if [ "$(grep -cF 'CREATE TABLE IF NOT EXISTS record_keyed (' services/knowledge/store.go)" -ne 1 ]; then
    echo "g-sxs-c-the-keyed-marker-is-never-written: the record_keyed TABLE was removed. It must remain" >&2
    echo "    declared and empty — a table that is gone is a different defect and a weaker one." >&2
    exit 1
fi

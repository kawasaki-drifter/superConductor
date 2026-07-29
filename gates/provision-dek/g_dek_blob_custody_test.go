//go:build gate

// G-DEK-a..f — OPEN-FINDINGS 24PROV-P4 and the builder's H-p3-atomic-write-unassigned: A READ ERROR MUST
// NEVER REACH A WRITE.
//
// REVIEWER-AUTHORED FIRST. `core/dekblob` does not exist when this file is written, so these gates do not
// compile — that is correct and it is the point (`docs/06`: a gate written after the code learns the
// code's shape). The frozen signatures and the full truth table are gates/provision-dek/CONTRACT.md, which
// also records WHY this is a package rather than three lines in cmd/scd: the branch fix is correct and
// unobservable on every host in the loop, and this build has learned what an unobserved fix is worth.
//
// THE DEFECT, MEASURED (prover pass 33). `cmd/scd/provision.go:46` selects reopen by "os.ReadFile
// succeeded". With an existing `.dek` at mode 0200, ReadFile returns permission-denied while WriteFile on
// the same path succeeds: the blob is replaced by one wrapping a freshly generated random DEK, nothing
// refuses (the SE key is unchanged), and the sealed store it protected is unreadable forever. The operator
// finds out when OpenSealed fails — after the destruction. docs/00 §3 allows no automatic wipe: "an
// unattended appliance that can destroy its own data on a misread signal is a worse failure."
//
// THE ANTI-VACUITY HALF IS G-DEK-c AND G-DEK-d, AND WITHOUT THEM THE REST IS THEATRE. Four of these six
// gates assert a REFUSAL. An implementation that refuses everything satisfies all four and provisions
// nothing — the appliance never boots a mission again, which is a loud failure but still a failure, and a
// gate set that cannot tell it from a working one is a gate set that has stopped observing. G-DEK-c (a
// genuine first provision IS recognised) and G-DEK-d (a real blob comes back whole) are the control.

package provisiondek

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"superconductor/core/dekblob"
)

// dekPaths returns (storePath, blobPath) inside a fresh temp dir, mirroring cmd/scd's naming: the blob
// lives beside the sealed store at `sealedPath + ".dek"` (provision.go:117).
func dekPaths(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	store := filepath.Join(dir, "store.db")
	return store, store + ".dek"
}

func writeFileOrFatal(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("setup: write %s: %v", path, err)
	}
}

// G-DEK-a — 24PROV-P4 proper. An existing but UNREADABLE blob is not an absence, and the bytes must still
// be there afterwards. The byte-identity half is the anti-vacuity: a version that errors AFTER overwriting
// passes an error-only assertion while having already destroyed the mission.
func TestGDekA_UnreadableBlobIsNeverAFirstProvision(t *testing.T) {
	store, blob := dekPaths(t)
	original := []byte("WRAPPED-DEK-FOR-A-REAL-MISSION")
	writeFileOrFatal(t, store, []byte("sealed store bytes"), 0o600)
	writeFileOrFatal(t, blob, original, 0o600)
	if err := os.Chmod(blob, 0o200); err != nil { // write-only: readable to root, to nobody else
		t.Fatalf("setup: chmod: %v", err)
	}

	// The fixture must actually be unreadable, or this gate is asserting nothing. Not a skip: a skip reads
	// as VACUOUS through the mutant runner (24RUN-P1) and as "unreachable" through the tripwire observer,
	// and both of those are claims about the appliance rather than about the account running the tests.
	if _, err := os.ReadFile(blob); err == nil {
		t.Fatal("G-DEK-a FIXTURE BROKEN: the 0200 blob is still readable by this process — these tests are " +
			"running as root, and the state 24PROV-P4 is about cannot be constructed. Run the gates as an " +
			"ordinary user.")
	}

	got, state, err := dekblob.Inspect(store, blob)
	if err == nil {
		t.Fatalf("G-DEK-a FAILED (24PROV-P4): Inspect returned NO ERROR for a blob it could not read "+
			"(state=%v, %d bytes).\n\n"+
			"This is the conflation the finding names: \"I could not read it\" answered as \"it is not "+
			"there\". At cmd/scd/provision.go:46 that answer routes to first-provision, which generates a "+
			"fresh random DEK and writes it over this file — an automatic, irreversible destruction of a "+
			"provisioned mission triggered by a read error, with no operator confirmation. docs/00 §3: the "+
			"only wipe is operator-initiated zeroize behind the confirm boundary, no automatic trigger.",
			state, len(got))
	}
	if state == dekblob.FirstProvision {
		t.Fatalf("G-DEK-a FAILED (24PROV-P4): Inspect refused (%v) but still reported FirstProvision. A "+
			"caller that logs the error and proceeds — or one that switches on the state first — mints a "+
			"new DEK over an existing mission. docs/04 #7: the control fired and the effect went past it.", err)
	}
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("G-DEK-a FAILED: Inspect reported the blob as NOT EXISTING (%v) when it exists and is "+
			"merely unreadable. fs.ErrNotExist is the one discriminator the caller is entitled to treat as "+
			"\"no mission yet\", so returning it here re-creates the defect one layer down.", err)
	}

	after, rerr := readAsOwner(t, blob)
	if rerr != nil {
		t.Fatalf("G-DEK-a: could not re-read the blob to check it survived: %v", rerr)
	}
	if !bytes.Equal(after, original) {
		t.Fatalf("G-DEK-a FAILED (24PROV-P4, the destructive half): the wrapped-DEK blob CHANGED during a "+
			"refused Inspect.\n  before = %q\n  after  = %q\n\n"+
			"The mission sealed under the old DEK is now unrecoverable. A refusal that has already "+
			"destroyed the thing it refused to touch is not fail-closed.", original, after)
	}
}

// readAsOwner restores read permission to inspect the bytes. The owner may always chmod, so this observes
// the file's CONTENT without weakening the fixture the assertion above ran against.
func readAsOwner(t *testing.T, path string) ([]byte, error) {
	t.Helper()
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// G-DEK-b — the builder's H-p3 half (REPORT-24SEAL-P4 §6), which is the same finding from the other side:
// once the blob is written atomically, a VANISHED blob becomes a state that can occur, and reading it as
// "this looks like a first provision" mints a new DEK against a store already sealed under the old one.
func TestGDekB_VanishedBlobWithLiveStoreIsNeverAFirstProvision(t *testing.T) {
	store, blob := dekPaths(t)
	writeFileOrFatal(t, store, []byte("sealed store bytes"), 0o600)
	// blob deliberately absent

	got, state, err := dekblob.Inspect(store, blob)
	if err == nil || state == dekblob.FirstProvision {
		t.Fatalf("G-DEK-b FAILED (H-p3): the sealed store EXISTS and its wrapped-DEK blob is GONE, and "+
			"Inspect answered (state=%v, err=%v, %d bytes).\n\n"+
			"A missing blob beside a live store is evidence of loss, not of newness. Answering it as a "+
			"first provision mints a fresh DEK for a store already sealed under the old one: the store is "+
			"then permanently unreadable AND the box reports a successful provision. A vanished blob must "+
			"be exactly as loud as a truncated one.", state, err, len(got))
	}
}

// G-DEK-c — THE CONTROL. Without it every refusal above is satisfied by a function that always fails.
func TestGDekC_GenuineFirstProvisionIsRecognised(t *testing.T) {
	store, blob := dekPaths(t)
	// neither exists — a box that has never been provisioned

	got, state, err := dekblob.Inspect(store, blob)
	if err != nil {
		t.Fatalf("G-DEK-c FAILED (anti-vacuity): Inspect REFUSED a genuine first provision (%v). Nothing "+
			"exists at either path; this is the one state in which minting a DEK is correct. An "+
			"implementation that refuses everything satisfies G-DEK-a, b, e and the Create refusal, and "+
			"provisions nothing — the appliance never boots a mission again.", err)
	}
	if state != dekblob.FirstProvision {
		t.Fatalf("G-DEK-c FAILED: Inspect returned state %v for an empty box, want FirstProvision.", state)
	}
	if len(got) != 0 {
		t.Fatalf("G-DEK-c FAILED: FirstProvision came back with %d bytes of blob (%x). There is no blob; "+
			"whatever those bytes are, a caller will try to unwrap them.", len(got), got)
	}
}

// G-DEK-d — the second control: a real blob comes back WHOLE and unmodified. "Returns Reopen" is not
// enough — a version that returns Reopen with truncated or empty bytes routes straight into the
// zero-length refusal at UnsealDEKPersistent and looks like tamper.
func TestGDekD_ReopenReturnsTheBlobWhole(t *testing.T) {
	store, blob := dekPaths(t)
	original := bytes.Repeat([]byte{0x5A}, 113) // the ECIES blob length services/seal produces
	writeFileOrFatal(t, store, []byte("sealed store bytes"), 0o600)
	writeFileOrFatal(t, blob, original, 0o600)

	got, state, err := dekblob.Inspect(store, blob)
	if err != nil {
		t.Fatalf("G-DEK-d FAILED (anti-vacuity): Inspect refused a perfectly good blob: %v", err)
	}
	if state != dekblob.Reopen {
		t.Fatalf("G-DEK-d FAILED: state %v for a present, readable blob, want Reopen. If this says "+
			"FirstProvision, the mission is about to be overwritten.", state)
	}
	if !bytes.Equal(got, original) {
		t.Fatalf("G-DEK-d FAILED: the blob came back different from the bytes on disk.\n  disk = %x\n  got  = %x\n"+
			"Every byte matters: this is ciphertext, and the unwrap fails closed on any change, so a "+
			"corrupted read is indistinguishable from tamper at the layer above.", original, got)
	}
}

// G-DEK-e — 24SEAL-P3's input, refused one layer earlier. A zero-length blob is what a crashed provision,
// a full disk or an interrupted copy leaves behind, and it must be neither a mission nor an absence.
func TestGDekE_ZeroLengthBlobIsNeitherMissionNorAbsence(t *testing.T) {
	store, blob := dekPaths(t)
	writeFileOrFatal(t, store, []byte("sealed store bytes"), 0o600)
	writeFileOrFatal(t, blob, nil, 0o600)

	got, state, err := dekblob.Inspect(store, blob)
	if state == dekblob.FirstProvision {
		t.Fatalf("G-DEK-e FAILED: a zero-length blob was read as a FIRST PROVISION (err=%v). That is the "+
			"24PROV-P4 destruction with a different trigger: the file exists, the mission exists, and the "+
			"next step writes a new DEK over it.", err)
	}
	if err == nil {
		t.Fatalf("G-DEK-e FAILED: a zero-length blob was accepted (state=%v, %d bytes) with no error. A file "+
			"that carries nothing is not a mission. UnsealDEKPersistent also refuses it (24SEAL-P3, gated by "+
			"G-L23m) and that refusal stays where it is — but the blob layer is where this can be said "+
			"legibly, and relying on the crypto layer to catch a filesystem fact is one refusal deep.",
			state, len(got))
	}
}

// G-DEK-h — the builder's H-dek-1 (REPORT-24SEAL-P5), ADDED AT ACCEPTANCE and it is the reviewer's gap,
// not the builder's: the truth table had a row for "blob absent, store present" and none for "blob absent,
// store UNEXAMINABLE". The builder refused, said so, and flagged that a reader would look for the row and
// not find it. Refusing is right — an unreadable store is not evidence of absence, and the opposite choice
// is 24PROV-P4 displaced from the blob onto the store — so the row exists now and this gate holds it.
//
// It is cheap to observe and was simply not thought of: a store inside a directory with no execute
// permission gives EACCES to os.Stat on this host, deterministically, as any ordinary user.
func TestGDekH_UnexaminableStoreIsNotAnAbsence(t *testing.T) {
	dir := t.TempDir()
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatalf("setup: mkdir: %v", err)
	}
	store := filepath.Join(locked, "store.db")
	blob := filepath.Join(dir, "store.db.dek") // blob genuinely absent, and its own directory is readable
	writeFileOrFatal(t, store, []byte("sealed store bytes"), 0o600)
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatalf("setup: chmod: %v", err)
	}
	// Restore before TempDir's cleanup, or the harness fails to remove the tree and the failure lands on
	// the next test instead of here.
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })

	// The fixture must actually be unexaminable, or this gate asserts nothing. Not a skip: a skip reads as
	// VACUOUS through the mutant runner (24RUN-P1) and as "unreachable" through the tripwire observer.
	if _, err := os.Stat(store); err == nil {
		t.Fatal("G-DEK-h FIXTURE BROKEN: the store under a 0000 directory is still stat-able — these tests " +
			"are running as root and the state cannot be constructed. Run the gates as an ordinary user.")
	}

	got, state, err := dekblob.Inspect(store, blob)
	if state == dekblob.FirstProvision || err == nil {
		t.Fatalf("G-DEK-h FAILED: the blob is absent and the sealed store COULD NOT BE EXAMINED, and Inspect "+
			"answered (state=%v, err=%v, %d bytes).\n\n"+
			"A store that cannot be stat'd is not a store that is known to be absent. Answering this as a "+
			"first provision is 24PROV-P4 displaced from the blob onto the store: a fresh DEK is minted "+
			"against a mission that may be sitting right there, and only positive evidence of absence may "+
			"mint a DEK (CONTRACT.md §3).", state, err, len(got))
	}
}

// G-DEK-g — OPEN-FINDINGS 24PROV-P5, prover pass 34, ADDED AT ACCEPTANCE. `Inspect`'s "absent" must be
// about the DIRECTORY ENTRY, not about what reading through it yields.
//
// MEASURED by the prover: with a DANGLING SYMLINK at blobPath and no store, `Inspect` returns
// `(nil, FirstProvision, nil)`. There IS an entry there; `os.ReadFile` follows the link and reports the
// TARGET's ENOENT, so the function cannot tell "no entry" from "entry pointing nowhere" — and its own doc
// comment, this file's header and CONTRACT.md §3 all promise FirstProvision "ONLY on positive evidence
// that there is no mission".
//
// WHY THIS GATE EXISTS AT ALL, given the box is not currently exploitable — and the answer is the
// reviewer's error, not the builder's. `Create` contains it: `os.Lstat` sees the link, `os.Link` refuses
// in the kernel, nothing is written through it, and the prover could not escape it. But CONTRACT.md §1
// names "a dangling symlink at sealedPath + \".dek\"" as one of the ways the 24PROV-P4 class is reached,
// and §2 argues the whole package into existence on the grounds that the DECISION is the thing worth
// making observable. The decision is wrong here; the containment lives in a different function under a
// different contract section, and the contract states as closed a case the read side does not close.
// The moment a second consumer reads Inspect's answer without going through Create — a provisioning
// preflight, a /v1/status "no mission" field, an installer check — that reader reports a provisioned-
// looking box as unprovisioned on the strength of an invariant the function states and does not hold.
//
// The refusal is also the honest answer on its own terms: an entry that cannot be resolved is neither a
// mission nor an absence, exactly like the zero-length blob (G-DEK-e) and the unexaminable store. It
// belongs with the other refusals, and then §3's truth table means what it says.
func TestGDekG_DanglingSymlinkIsNotAnAbsence(t *testing.T) {
	store, blob := dekPaths(t)
	// Neither the store nor the link's target exists. This is the "empty box" fixture of G-DEK-c with ONE
	// difference — a directory entry at blobPath — and the two gates must not agree about it.
	if err := os.Symlink(filepath.Join(filepath.Dir(store), "nowhere.dek"), blob); err != nil {
		t.Fatalf("setup: symlink: %v", err)
	}
	// The fixture must actually be the state the finding is about, or this gate asserts nothing: an entry
	// that Lstat sees and ReadFile cannot resolve.
	if _, err := os.Lstat(blob); err != nil {
		t.Fatalf("G-DEK-g FIXTURE BROKEN: nothing at %s to Lstat: %v", blob, err)
	}
	if _, err := os.ReadFile(blob); err == nil {
		t.Fatalf("G-DEK-g FIXTURE BROKEN: the symlink at %s resolves — it is not dangling, and the state "+
			"24PROV-P5 is about was not constructed.", blob)
	}

	got, state, err := dekblob.Inspect(store, blob)
	if state == dekblob.FirstProvision || err == nil {
		t.Fatalf("G-DEK-g FAILED (24PROV-P5): a DANGLING SYMLINK at the blob path was answered as "+
			"(state=%v, err=%v, %d bytes).\n\n"+
			"There is a directory entry at %s. os.ReadFile follows it and reports the TARGET's ENOENT, so "+
			"\"I cannot resolve this entry\" is being answered as \"there is no entry\" — 24PROV-P4's own "+
			"conflation, one indirection over. Inspect promises FirstProvision only on positive evidence "+
			"that there is no mission, and an unresolvable entry is not evidence of anything.\n\n"+
			"Fix (24PROV-P5): decide absence on the DIRECTORY ENTRY — the same os.Lstat-versus-os.ReadFile "+
			"distinction Create already makes — and put an entry that cannot be resolved with the other "+
			"refusals. Today the containment lives entirely in Create, which is a different function under "+
			"a different contract section; nothing is written through the link, but that is Create being "+
			"right rather than this decision being right.", state, err, len(got), blob)
	}
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("G-DEK-g FAILED: Inspect refused, but with an error satisfying fs.ErrNotExist (%v). That "+
			"sentinel is the ONE discriminator a caller is entitled to read as \"no mission yet\" "+
			"(CONTRACT.md §3), so a refusal carrying it routes straight back to the mint branch and the "+
			"refusal buys nothing.", err)
	}

	// CONTROL, and it is the whole reason this is a refusal rather than a repair: the entry must still be
	// there. docs/00 §3 permits no automatic wipe, and "clean up the broken link and carry on" is exactly
	// the well-meaning repair that turns a refusal into an unconfirmed destruction — CONTRACT.md §3
	// Forbidden #4: neither operation may make the state it dislikes go away.
	if _, lerr := os.Lstat(blob); lerr != nil {
		t.Fatalf("G-DEK-g FAILED (control): after a refused Inspect the entry at %s is GONE (%v). Inspect "+
			"deleted or repaired what it refused. Refusing is fail-closed; removing it is an automatic, "+
			"unconfirmed change to the mission's own custody path.", blob, lerr)
	}
}

// G-DEK-f — Create. Both halves of H-p3: it refuses an existing blob (byte-identity is the anti-vacuity,
// exactly as in G-DEK-a) and it leaves no litter behind when it succeeds.
func TestGDekF_CreateRefusesExistingAndLeavesNoLitter(t *testing.T) {
	t.Run("refuses an existing blob and does not touch it", func(t *testing.T) {
		_, blob := dekPaths(t)
		original := []byte("WRAPPED-DEK-FOR-A-REAL-MISSION")
		writeFileOrFatal(t, blob, original, 0o600)

		err := dekblob.Create(blob, []byte("A-FRESHLY-MINTED-DEK-OVERWRITING-IT"))
		if err == nil {
			t.Fatal("G-DEK-f FAILED (H-p3): Create OVERWROTE an existing wrapped-DEK blob. This is the last " +
				"defence: even if a read-side reasoning error routes here, the write must refuse. " +
				"provision.go:67 is os.WriteFile — truncate-then-write — and it is the syscall that " +
				"destroys the mission.")
		}
		if !errors.Is(err, fs.ErrExist) {
			t.Fatalf("G-DEK-f FAILED: Create refused with %v, want an error satisfying errors.Is(err, "+
				"fs.ErrExist). The caller distinguishes \"a mission is already here\" from an operational "+
				"fault, and a bespoke error routes a fail-closed refusal down the wrong branch.", err)
		}
		after, rerr := os.ReadFile(blob)
		if rerr != nil {
			t.Fatalf("G-DEK-f: re-read: %v", rerr)
		}
		if !bytes.Equal(after, original) {
			t.Fatalf("G-DEK-f FAILED: Create refused (%v) but the blob on disk CHANGED.\n  before = %q\n  "+
				"after  = %q\nA refusal issued after the truncate is not a refusal.", err, original, after)
		}
	})

	t.Run("writes the blob whole and leaves nothing else behind", func(t *testing.T) {
		_, blob := dekPaths(t)
		want := bytes.Repeat([]byte{0xC3}, 113)

		if err := dekblob.Create(blob, want); err != nil {
			t.Fatalf("G-DEK-f FAILED (anti-vacuity): Create refused a genuine first provision: %v", err)
		}
		got, err := os.ReadFile(blob)
		if err != nil {
			t.Fatalf("G-DEK-f FAILED: nothing readable at %s after a successful Create: %v", blob, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("G-DEK-f FAILED: Create wrote different bytes.\n  want = %x\n  got  = %x", want, got)
		}
		info, serr := os.Stat(blob)
		if serr != nil {
			t.Fatalf("G-DEK-f: stat: %v", serr)
		}
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("G-DEK-f FAILED: the wrapped-DEK blob is mode %04o, want 0600. It is key material at "+
				"rest; a temp file created 0644 and renamed into place carries its mode with it.", perm)
		}

		// The litter check is what an atomic implementation has to get right: temp + rename/link in the
		// SAME directory (a temp elsewhere is a cross-device rename that is not atomic), and the temp
		// removed afterwards. A leftover temp holding the wrapped DEK is a second copy of the object this
		// whole unit exists to protect.
		entries, derr := os.ReadDir(filepath.Dir(blob))
		if derr != nil {
			t.Fatalf("G-DEK-f: readdir: %v", derr)
		}
		if len(entries) != 1 || entries[0].Name() != filepath.Base(blob) {
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			t.Fatalf("G-DEK-f FAILED: after a successful Create the directory holds %v, want exactly [%s]. "+
				"A leftover temporary is a second copy of the wrapped DEK at rest, outside the path the "+
				"zeroize removes (provision.go:130 removes wrappedPath and nothing else) — so an operator "+
				"who crypto-shreds still leaves it on disk.", names, filepath.Base(blob))
		}
	})
}

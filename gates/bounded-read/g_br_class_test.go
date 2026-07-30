//go:build gate

// G-BR-a/d — A WHOLE-FILE READ OF AN ARTEFACT THIS PROCESS DID NOT CREATE IS BOUNDED BEFORE IT IS
// ATTEMPTED, AND ITS REFUSAL IS A RETURN. Reviewer-authored 2026-07-30 against OPEN-FINDINGS `24COST-P2`
// (MED, prover pass 44), BEFORE any fix exists. See CONTRACT.md; this file does not restate it.
//
// THESE GATES ARE RED AT HEAD AND THEY COMPILE AT HEAD — the functions they drive all exist and are all
// exported. That is the difference between this unit and `gates/verb-cite`: nothing has to be given a home
// before the property can be observed, only bounded.
//
// THE LEVER IS THE ROUND'S OWN, FIRED AT THE SIBLINGS THE FIX DID NOT VISIT. `24COST-P1` was gated, built
// and accepted at `sealed_open.go`; the identical 1 PiB-apparent / one-block artefact was then measured
// panicking out of `OpenSealedDB` and `LoadManifest` in the very commit that closed it. What this file
// tests is not three functions, it is the CLASS — which is why the cases are a table and why adding the
// next one is a table row rather than a new gate.
package boundedread

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/core/dekblob"
	"superconductor/services/inference"
)

// brSparseApparentBytes is 1 PiB — above Go's maxAlloc on every 64-bit platform, so an attempted read fails
// IMMEDIATELY and commits nothing. It is the prover's own lever, unchanged, and it is what makes this gate
// cheap: the fixture costs one block and the defect costs one panic.
const brSparseApparentBytes = 1 << 50

// brPlantSparse writes real bytes into block 0 and then extends the artefact to an apparent size no
// allocator will serve. It ASSERTS its own sparseness: a 1 PiB file that is really 1 PiB is not a lever, it
// is a full disk.
func brPlantSparse(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("G-BR SETUP: %v", err)
	}
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("G-BR SETUP: %v", err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0o600)
	if err != nil {
		t.Fatalf("G-BR SETUP: %v", err)
	}
	if terr := f.Truncate(brSparseApparentBytes); terr != nil {
		_ = f.Close()
		t.Skipf("G-BR: this filesystem will not extend a file to %d bytes (%v) — the property is real; the "+
			"host cannot express it.", int64(brSparseApparentBytes), terr)
	}
	if cerr := f.Close(); cerr != nil {
		t.Fatalf("G-BR SETUP: %v", cerr)
	}

	fi, serr := os.Lstat(path)
	if serr != nil {
		t.Fatalf("G-BR SETUP: %v", serr)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		t.Skip("G-BR: allocated size is not readable on this platform, so the fixture cannot assert that it " +
			"is SPARSE — and a fixture that might really be 1 PiB would fill the operator's disk.")
	}
	if allocated := int64(st.Blocks) * 512; allocated > 1<<20 {
		t.Fatalf("G-BR FIXTURE FAILED: %s occupies %d bytes — it is NOT sparse, so it is not the lever the "+
			"finding uses (and it would fill this disk).", path, allocated)
	}
	if fi.Size() != int64(brSparseApparentBytes) {
		t.Fatalf("G-BR FIXTURE FAILED: %s claims %d bytes, expected %d", path, fi.Size(), int64(brSparseApparentBytes))
	}
}

// brOllamaManifestPath is where (*OllamaStore).Resolve looks for tag `name:version`. The layout is
// reproduced here rather than asked of the product because manifestPath is unexported — and because a gate
// that asked the product where to plant its own fixture would be satisfied by a product that looked
// nowhere.
func brOllamaManifestPath(root, name, version string) string {
	return filepath.Join(root, "manifests", "registry.ollama.ai", "library", name, version)
}

// brCall runs one reader and reports what came back AND what escaped. `escaped` non-nil IS the finding: at
// HEAD these functions do not return at all.
func brCall(fn func() error) (err error, escaped any) {
	defer func() {
		if r := recover(); r != nil {
			escaped = r
		}
	}()
	return fn(), nil
}

func TestG_BR_a_ASizeTamperedArtefactIsRefusedAndNotRead(t *testing.T) {
	base := t.TempDir()

	loadoutPath := filepath.Join(base, "loadout.json")
	blobPath := filepath.Join(base, "mission", "dek.blob")
	ollamaRoot := filepath.Join(base, "models")
	ollamaPath := brOllamaManifestPath(ollamaRoot, "olmo3-instruct", "7b")

	// Real content in block 0 in every case, so that "it could not be parsed" and "it was never read" stay
	// different statements: each artefact's first bytes are a VALID artefact of its kind.
	brPlantSparse(t, loadoutPath, []byte(`{"entries":[{"name":"reason-model","ollama_tag":"olmo3-instruct:7b"}]}`))
	brPlantSparse(t, blobPath, []byte("wrapped-dek-bytes-that-are-a-real-blob"))
	brPlantSparse(t, ollamaPath, []byte(`{"config":{"digest":"sha256:aa"},"layers":[{"digest":"sha256:bb"}]}`))

	store, serr := inference.NewOllamaStore(ollamaRoot)
	if serr != nil {
		t.Fatalf("G-BR-a SETUP: %v", serr)
	}

	cases := []struct {
		what string
		path string
		boot bool
		site string
		call func() error
	}{
		{
			what: "the loadout manifest", path: loadoutPath, boot: true,
			site: "services/inference/loadout.go:53 (LoadManifest)",
			call: func() error { _, err := inference.LoadManifest(loadoutPath); return err },
		},
		{
			what: "the wrapped-DEK blob", path: blobPath,
			site: "core/dekblob/dekblob.go:127 (Inspect)",
			call: func() error {
				_, _, err := dekblob.Inspect(filepath.Join(base, "corpus.sealed"), blobPath)
				return err
			},
		},
		{
			what: "the Ollama manifest", path: ollamaPath,
			site: "services/inference/ollama_store.go:120 (loadManifest, via Resolve)",
			call: func() error { _, err := store.Resolve("olmo3-instruct:7b"); return err },
		},
	}

	for _, c := range cases {
		t.Run(strings.ReplaceAll(c.what, " ", "_"), func(t *testing.T) {
			err, escaped := brCall(c.call)

			if escaped != nil {
				bootNote := ""
				if c.boot {
					bootNote = "\n\nAND THIS ONE IS ON THE BOOT PATH, under superd/launchd KeepAlive: the artefact " +
						"that kills the process is the one it must read to stop. That is the self-sustaining " +
						"crash loop pass 40 measured on the destruction side, same character, and it needs no " +
						"adversary — a truncated write or a stray .sparseimage does it."
				}
				t.Errorf("G-BR-a FAILED (24COST-P2): reading %s at %s PANICKED — %v.\n\n"+
					"SITE: %s.\n\n"+
					"`os.ReadFile` sizes its buffer from the artefact's APPARENT size, so an artefact that cost "+
					"its author ONE BLOCK costs the appliance its address space. The read must be BOUNDED BEFORE "+
					"IT IS ATTEMPTED, from a stat — which is the question `readInfeasible` already answers at "+
					"`services/knowledge/staged_read.go`, asked here (BR-1, BR-3). The product already knows the "+
					"idiom: `cmd/scd/provision_refresh_dark.go:28` reads the HTTP body as "+
					"`io.ReadAll(io.LimitReader(r.Body, 1<<20))` under the comment \"1 MiB cap — a loadout "+
					"manifest is small\", and then reads the loadout FILE fifty lines later with no cap.\n\n"+
					"AND A REFUSAL IS A RETURN, NOT AN UNWIND (BR-2): a size-tampered artefact must produce the "+
					"legible refusal its CONTENT-tampered sibling already produces. Per docs/00 §5 the "+
					"operator's diagnosis here is a Go panic trace in a launchd log — \"not as a stack trace "+
					"leaking through a failure path\".%s",
					c.what, c.path, escaped, c.site, bootNote)
				return
			}

			if err == nil {
				t.Errorf("G-BR-a FAILED: reading %s at %s returned NO ERROR over an artefact claiming %d bytes "+
					"and occupying one block. Whatever it did, an artefact this box cannot hold is not one it "+
					"may report having read.", c.what, c.path, int64(brSparseApparentBytes))
				return
			}
			if !strings.Contains(err.Error(), c.path) {
				t.Errorf("G-BR-a FAILED (the honesty half): reading %s was refused and the refusal never names "+
					"the artefact: %v.\n\nThe operator cannot remove what they are not told about, and this is "+
					"the same rule 24STAGE-P5's refusal follows: a bound that fires names the path, the size "+
					"claimed and what to do about it.", c.what, err)
			}
		})
	}
}

// G-BR-d — ANTI-VACUITY, and on three of the eight sites it is boot.
//
// A bound that refuses real artefacts is 24STAGE-P4's refusal-used-as-an-excuse. On the sealed store, the
// operator pubkey and the mission key it does not degrade the appliance, it BRICKS it: those reads are how
// the daemon comes up at all.
func TestG_BR_d_GenuineArtefactsStillLoad(t *testing.T) {
	base := t.TempDir()

	t.Run("a_genuine_loadout_still_loads", func(t *testing.T) {
		path := filepath.Join(base, "loadout.json")
		lo := map[string]any{"entries": []map[string]any{{
			"name": "reason-model", "ollama_tag": "olmo3-instruct:7b", "capability": "reason",
			"tier": "local", "origin": "provisioned", "license": "apache-2.0",
			"digest": "0123456789abcdef", "engine": "gguf", "priority": 1,
		}}}
		raw, merr := json.Marshal(lo)
		if merr != nil {
			t.Fatalf("G-BR-d SETUP: %v", merr)
		}
		if werr := os.WriteFile(path, raw, 0o600); werr != nil {
			t.Fatalf("G-BR-d SETUP: %v", werr)
		}
		m, err := inference.LoadManifest(path)
		if err != nil {
			t.Errorf("G-BR-d FAILED (anti-vacuity CONTROL): a genuine %d-byte loadout was REFUSED: %v.\n\n"+
				"This read is on the BOOT PATH. A bound achieved by refusing real artefacts does not degrade "+
				"the appliance, it stops it coming up — and `loadout.go`'s own comment says a missing or "+
				"garbage loadout must fail loudly at boot, which is a statement about a REFUSAL, not about a "+
				"bound.", len(raw), err)
			return
		}
		if len(m.Entries) != 1 {
			t.Errorf("G-BR-d FAILED (anti-vacuity CONTROL): the genuine loadout loaded with %d entries, "+
				"expected 1 — the read was bounded into a truncation, which is worse than the unbounded read.",
				len(m.Entries))
		}
	})

	t.Run("a_genuine_dek_blob_is_still_inspected", func(t *testing.T) {
		blobPath := filepath.Join(base, "dek.blob")
		want := []byte("a wrapped DEK the operator's provisioning wrote")
		if err := dekblob.Create(blobPath, want); err != nil {
			t.Fatalf("G-BR-d SETUP: %v", err)
		}
		got, _, err := dekblob.Inspect(filepath.Join(base, "corpus.sealed"), blobPath)
		if err != nil {
			t.Errorf("G-BR-d FAILED (anti-vacuity CONTROL): a genuine %d-byte DEK blob was REFUSED: %v.\n\n"+
				"Refusing to READ a blob that is demonstrably there is one step from answering \"there is no "+
				"mission\", which mints a new DEK over a provisioned one and makes the store sealed under the "+
				"old one unrecoverable — 24PROV-P4, from the other side.", len(want), err)
			return
		}
		if string(got) != string(want) {
			t.Errorf("G-BR-d FAILED (anti-vacuity CONTROL): the blob came back as %d bytes, not the %d written "+
				"— a bound that TRUNCATES key material is worse than one that refuses it.", len(got), len(want))
		}
	})
}

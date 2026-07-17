//go:build gate

// Gate L2.2 — the two stores.  docs/02-DELIVERABLES.md L2.2 · docs/01-ARCHITECTURE.md §7.0
//
// Most of these observe what the running system CANNOT do. That is deliberate: the corpus
// being read-only at runtime is what gives the sandbox's "read-only is non-negotiable" any
// teeth at all (docs/01 §8). A rule the code could break and merely doesn't is not a rule.
package l22

import (
	"context"
	"testing"
	"time"

	"superconductor/api/envelope"
	"superconductor/services/knowledge"
)

// G2.2a — the record is APPEND-ONLY, structurally.
//
// Not "we don't call Update" — there IS no Update. An audit trail you can edit is a diary.
func TestG22a_RecordIsAppendOnly(t *testing.T) {
	forbidden := `func\s+\(\w+\s+\*Store\)\s+(Update|Delete|Set|Remove|Overwrite|Truncate)\w*\(`
	if hits := scanPkg(t, "services/knowledge", forbidden); len(hits) > 0 {
		t.Fatalf("G2.2a FAILED — a record-mutation path exists at:\n  %s\n"+
			"The record is the audit trail. Append-only or it is a diary.", join(hits))
	}
}

// G2.2b — the running system has NO corpus write path.
//
// This is the structural half of the sandbox's read-only guarantee. Ingestion is a separate,
// provisioning-time program that writes the file while the system is not serving
// (docs/05-REPO.md §2). If Store cannot write the corpus, generated code cannot reach a path
// that does — and generated code writing the evidentiary record is the failure that makes the
// whole COMPUTE verb untrustworthy.
func TestG22b_NoCorpusWritePathAtRuntime(t *testing.T) {
	forbidden := `func\s+\(\w+\s+\*Store\)\s+\w*(Ingest|IndexDoc|AddChunk|WriteCorpus|UpsertChunk|Embed\w*Doc)\w*\(`
	if hits := scanPkg(t, "services/knowledge", forbidden); len(hits) > 0 {
		t.Fatalf("G2.2b FAILED — the serving process can write the corpus at:\n  %s\n"+
			"docs/01 §8: read-only on the store is non-negotiable, because analysis code must never write "+
			"or generated code becomes a path to inject fabricated data into the evidentiary record.\n"+
			"Ingestion is provisioning-time and separate. The serving process has no such door.", join(hits))
	}
}

// G2.2c — every query is BOUNDED.
//
// A previous build shipped a picture endpoint with no limit cap, and a purge that accepted an
// unbounded future cutoff — which wipes everything — on an unauthenticated socket.
func TestG22c_QueriesAreBounded(t *testing.T) {
	s := open(t)
	ctx := context.Background()

	if _, err := s.Query(ctx, knowledge.Query{Limit: 0}); err == nil {
		t.Fatal("G2.2c FAILED: Query accepted Limit: 0. Bounded means the bound is REQUIRED, not defaulted " +
			"— a default is a number someone raises later.")
	}
	if _, err := s.Query(ctx, knowledge.Query{Limit: -1}); err == nil {
		t.Fatal("G2.2c FAILED: Query accepted a negative Limit.")
	}
	if _, err := s.Query(ctx, knowledge.Query{Limit: knowledge.MaxLimit + 1}); err == nil {
		t.Fatalf("G2.2c FAILED: Query accepted Limit > MaxLimit (%d). The cap must be enforced, not "+
			"advisory.", knowledge.MaxLimit)
	}
	if _, err := s.Retrieve(ctx, knowledge.RetrieveQuery{Text: "x", TopK: 0}); err == nil {
		t.Fatal("G2.2c FAILED: Retrieve accepted TopK: 0.")
	}

	if hits := scanPkg(t, "services/knowledge", `func\s+\(\w+\s+\*Store\)\s+\w*All\(`); len(hits) > 0 {
		t.Fatalf("G2.2c FAILED — an unbounded query exists at %s.", join(hits))
	}
}

// G2.2d — Append REFUSES an invalid envelope.
//
// The store is where envelope.Validate() is enforced on the way in. A store that accepts an
// envelope with no provenance class has silently created something citable as anything.
func TestG22d_AppendRefusesInvalid(t *testing.T) {
	s := open(t)
	if err := s.Append(context.Background(), envelope.Envelope{}); err == nil {
		t.Fatal("G2.2d FAILED: Append accepted the zero-value Envelope — no kind, no class, no time. " +
			"docs/00 §3: provenance classes never launder, and an entry with no class launders by default.")
	}
}

// G2.2e — a Chunk without provenance never leaves Retrieve.
//
// "Mandatory provenance metadata (citation is a requirement, not a nicety)" — docs/01 §7.
// An uncitable chunk reaching the model is how an answer gets a source it cannot name.
func TestG22e_NoChunkWithoutProvenance(t *testing.T) {
	s := seeded(t)
	chunks, err := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: "anything", TopK: 5})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if len(chunks) == 0 {
		t.Fatal("setup: the seeded corpus returned nothing — this gate cannot observe its effect")
	}
	for _, c := range chunks {
		if c.Provenance == "" {
			t.Fatalf("G2.2e FAILED: chunk %q left Retrieve with empty Provenance. Citation is a "+
				"requirement, not a nicety — an uncitable chunk is how an answer gets a source it cannot name.", c.ID)
		}
	}
}

// G2.2f — ONE FILE.
//
// The appliance principle (docs/01 §7): one thing the disk governor watches, one thing to
// re-provision if it corrupts, one thing that can corrupt. A second storage engine for a
// marginal win is how that becomes two things that can corrupt independently.
func TestG22f_OneFile(t *testing.T) {
	dir := t.TempDir()
	s := openAt(t, dir+"/store.db")
	if err := s.Append(context.Background(), valid(t)); err != nil {
		t.Fatalf("setup: %v", err)
	}
	if _, err := s.Retrieve(context.Background(), knowledge.RetrieveQuery{Text: "x", TopK: 1}); err != nil {
		_ = err // a cold corpus may legitimately return nothing; we only care about files here
	}

	if extra := unexpectedFiles(t, dir, "store.db"); len(extra) > 0 {
		t.Fatalf("G2.2f FAILED: the store created files beyond the one: %v.\n"+
			"sqlite journal/WAL siblings are expected and fine; a SECOND STORAGE ENGINE is not. One file "+
			"is the appliance principle.", extra)
	}
}

func valid(t *testing.T) envelope.Envelope {
	t.Helper()
	e, err := envelope.New("e1", time.Now(), envelope.Answer, envelope.Measured,
		envelope.Producer{Model: "m", Tier: "T1", PromptVersion: "v1"}, []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"superconductor/core/opaque"
	"superconductor/services/inference"
	"superconductor/services/knowledge"
)

// provisionIngestReq is the wire shape of a provision/ingest request: the corpus directory to ingest.
type provisionIngestReq struct {
	CorpusDir string `json:"corpus_dir"`
}

// handleProvisionIngest is the Phase-4 provision/ingest wiring (docs/07 §3, docs/02 L5.5). It is
// token-gated (s.product ran before this) and mutates only the STAGING corpus, never the served store.
// The running Go process has NO in-process corpus write path (G2.2b): it SHELLS OUT to the separate
// ingestion program (scripts/ingest.sh → python -m ingestion.ingest, the sanctioned Go-free seam,
// docs/05 §2), which writes the staging corpus. The pipeline is fail-closed — a corpus it cannot fully
// provenance exits non-zero and writes nothing; that exit propagates here as a 4xx, so a half-provenanced
// corpus is never left behind. The staged corpus goes live on the next provisioning boot ("provision
// while briefly online, then run dark", docs/01 §4) — this endpoint does not hot-swap the served store.
func (s *server) handleProvisionIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.provisionStagingDir == "" {
		// No staging dir configured — provision is not armed on this box.
		http.Error(w, "provision not configured (no staging dir)", http.StatusNotImplemented)
		return
	}
	var req provisionIngestReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.CorpusDir == "" {
		http.Error(w, "malformed request: corpus_dir required", http.StatusBadRequest)
		return
	}
	// The corpus dir must exist; a missing dir is an operator error, refused legibly (not a 500).
	if fi, err := os.Stat(req.CorpusDir); err != nil || !fi.IsDir() {
		http.Error(w, "corpus_dir does not exist or is not a directory", http.StatusBadRequest)
		return
	}

	// 24INGEST-P6. A PDF in the corpus needs Docling, and Docling needs its digest-pinned payload verified
	// BEFORE the ingestor ever imports it — refused here, at the same gate every other precondition in this
	// handler is checked at, rather than discovered mid-pipeline as an opaque-wrapped Python traceback.
	// THERE IS NO FALLBACK EXTRACTOR (docs/00 §6, 2026-08-25): pypdf was retired because the same PDF
	// extracted two ways yields two different chunk shapes — a correctness surface, not a performance
	// option — so an unverified or absent payload REFUSES the whole ingest, it does not silently degrade.
	hasPDF, perr := corpusHasPDF(req.CorpusDir)
	if perr != nil {
		http.Error(w, "ingest refused: could not scan corpus_dir: "+perr.Error(), http.StatusBadRequest)
		return
	}
	var doclingPython, doclingArtifacts string
	if hasPDF {
		loadoutPath := os.Getenv("SC_LOADOUT")
		if loadoutPath == "" {
			log.Printf("scd: provision/ingest REFUSED (24INGEST-P6) — corpus has a PDF but no SC_LOADOUT is set")
			http.Error(w, "ingest refused: the corpus contains a PDF but this box has no signed loadout "+
				"(SC_LOADOUT unset) — PDF ingestion requires a loadout carrying a verified pdf_extraction "+
				"payload (scripts/provision-docling.sh); there is no fallback extractor", http.StatusUnprocessableEntity)
			return
		}
		pdfx, lerr := inference.LoadPDFExtraction(loadoutPath)
		if lerr != nil {
			log.Printf("scd: provision/ingest REFUSED (24INGEST-P6) — loadout pdf_extraction block unusable: %v", lerr)
			http.Error(w, "ingest refused: the signed loadout's pdf_extraction block is unusable: "+lerr.Error(),
				http.StatusUnprocessableEntity)
			return
		}
		if pdfx == nil {
			log.Printf("scd: provision/ingest REFUSED (24INGEST-P6) — corpus has a PDF but the loadout carries no pdf_extraction block")
			http.Error(w, "ingest refused: the corpus contains a PDF but the signed loadout carries no "+
				"pdf_extraction payload — provision one with scripts/provision-docling.sh; there is no "+
				"fallback extractor", http.StatusUnprocessableEntity)
			return
		}
		if verr := verifyPDFExtractionPayload(pdfx.Path, pdfx.ManifestSHA256); verr != nil {
			log.Printf("scd: provision/ingest REFUSED (24INGEST-P6) — Docling payload failed verification: %v", verr)
			http.Error(w, "ingest refused: the Docling PDF-extraction payload failed digest verification "+
				"against the signed loadout — refusing rather than proceeding unverified: "+verr.Error(),
				http.StatusUnprocessableEntity)
			return
		}
		doclingPython = filepath.Join(pdfx.Path, "venv", "bin", "python3.11")
		doclingArtifacts = filepath.Join(pdfx.Path, "models")
		if _, serr := os.Stat(doclingPython); serr != nil {
			log.Printf("scd: provision/ingest REFUSED (24INGEST-P6) — verified payload has no interpreter at %s: %v", doclingPython, serr)
			http.Error(w, "ingest refused: the verified Docling payload has no interpreter at the expected path: "+serr.Error(),
				http.StatusInternalServerError)
			return
		}
		log.Printf("scd: provision/ingest — corpus has a PDF; Docling payload at %s verified against the signed loadout", pdfx.Path)
	}

	// Spawn the SEPARATE ingestion program. scripts/ingest.sh <corpus_dir> <store_path>. We resolve it
	// relative to the working directory (the repo root under `just run`); the staging corpus is
	// <staging>/corpus.db, the schema the serving store reads.
	// ⭐ A FRESH FILENAME PER INGEST, AND IT IS A CORRECTNESS REQUIREMENT RATHER THAN HYGIENE. This was
	// `corpus.db`, fixed, for every ingest — so the SECOND ingest renamed a new corpus over the very path
	// the store serving the FIRST one still had open, and both stores then shared one set of SQLite
	// sidecars. A rename is atomic for ONE file and a SQLite database is THREE: `-wal` and `-shm` do not
	// move with it. The old store's Close then checkpointed and deleted a `-wal` that by then belonged to
	// the NEW database, discarding the schema and the carried record that had just been written into it —
	// the served store came up with no `record` table at all, unattested, and every verb plus
	// /v1/transparency and /v1/worthalook refused until a repair AND a restart.
	//
	// MEASURED, deterministic, only the ingest COUNT varied: 1 ingest attested and /v1/ask answered 200; the
	// 2nd, 3rd and 5th left it at 503 with `no such table: record` and the staging `-wal` at 0 bytes. It is
	// the wiped==cold failure 24PROV-P2's record carry was BUILT to prevent, reached through the product's
	// own reopen route on its second use.
	//
	// A UNIQUE NAME IS THE FIX THAT KEEPS FAIL-CLOSED INTACT. The alternatives — closing the old store
	// before opening the new, or carrying the record earlier — both require the prior store to be gone
	// before the replacement is known to be good, which is exactly the property ReopenUnsealed promises to
	// preserve ("on any failure the caller keeps serving the prior store"). With distinct paths the two
	// stores never share a sidecar, so the old one stays open, valid and serving until the new one is fully
	// built. The superseded file is destroyed below, after the swap, because it holds mission plaintext.
	stagePath := s.newStagePath()
	// Ingest is atomic per corpus.write (commit-only-on-full-success); to keep a REFUSED ingest from
	// leaving a partial file, write to a temp path and only promote it on success.
	tmpPath := stagePath + ".staging"
	// OPEN-FINDINGS 24STAGE-P2. What stood here — at this call site and the two below — was
	// `_ = os.Remove(tmpPath)`: three defects in one character. os.Remove names no SIDECAR, so the
	// `-wal` survives, and the WAL is not debris beside the plaintext, it IS the plaintext (measured:
	// corpus.db.staging-wal, 1330792 bytes, canary_hits=476, mode -rw-r--r--, on DURABLE storage, with
	// the mission's paragraphs recoverable by `strings`). It performs no OVERWRITE, so the bytes of the
	// main file outlive the unlink. And the `_ =` discards the error, so a total failure is silent.
	//
	// WHY THE 24ZERO-P3 SWEEP DID NOT REACH IT, which is the part worth keeping: that round's rule was
	// "find the destructions that return void and give them an error". os.Remove ALREADY returns one. It
	// passes a shape test looking for void returns while discarding the value at the call site — and A04,
	// this project's own swallowed-error detector, greps only justfile/.pre-commit-config.yaml/scripts,
	// so the identical antipattern written in Go is outside its scan domain entirely.
	//
	// ShredCorpusFile is the one function that overwrites, covers the sidecars and reports, and it was
	// exported for precisely this caller (services/knowledge/seal_db.go).
	//
	// FAIL-CLOSED HERE, and it is the strictest of the three: a leftover this endpoint cannot destroy is a
	// PRIOR mission's plaintext, and the next line spawns a writer aimed at that same path. Ingesting over
	// it would bury the evidence that it survived.
	if serr := knowledge.ShredCorpusFile(tmpPath); serr != nil {
		log.Printf("scd: provision/ingest REFUSED (24STAGE-P2) — a previous run's plaintext temp corpus could not be destroyed: %v", serr)
		http.Error(w, "ingest refused: a previous run's plaintext corpus could not be destroyed at the staging path: "+serr.Error(), http.StatusInternalServerError)
		return
	}

	// OPEN-FINDINGS 24PROV-P6 (HIGH), gates/provision-owns-its-ingestor. WHAT STOOD HERE was
	// `filepath.Join("scripts", "ingest.sh")` — a RELATIVE path, resolved against the process CWD. Under
	// `just run` the CWD is the repo root, so it resolved; but a launchd-spawned field box has CWD=/
	// (measured, prover pass 125), so the box docs/00 §1 says provisions itself could not find its own
	// provisioner (`/bin/bash: scripts/ingest.sh: No such file or directory`, exit 127) — nor perform the
	// re-provision remedy it names to an operator with no terminal (docs/00 §5). The seam is not a file the
	// appliance happens to be standing next to; it is a thing the appliance OWNS. So it travels inside this
	// binary (embedded_ingestor.go) and is materialised, per ingest, into a private dir this process owns —
	// resolution no longer depends on where the daemon stands or from what install location it runs.
	ingestorRoot, cleanupIngestor, err := extractBundledIngestor()
	if err != nil {
		log.Printf("scd: provision/ingest REFUSED — the appliance could not materialise its own embedded ingestion program: %v", err)
		http.Error(w, "ingest refused: the appliance could not materialise its embedded ingestion program: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer cleanupIngestor()
	ingestSh := filepath.Join(ingestorRoot, "scripts", "ingest.sh")
	cmd := exec.Command("/bin/bash", ingestSh, req.CorpusDir, tmpPath) // #nosec G204 -- fixed script, operator-supplied corpus dir validated above
	// OPEN-FINDINGS 24SPILL-P14 (2). WHAT STOOD HERE SET NO cmd.Env AT ALL, so the child inherited this
	// process's environment whole — and the pipeline it spawns is the appliance's THIRD outbound HTTP
	// client, which read its destination from OLLAMA_HOST while this half read SC_OLLAMA_ENDPOINT. Two
	// halves of one appliance, two unlinked knobs, and the mission corpus went wherever the ambient
	// environment said: measured end to end with exit 0 and "wrote 2 chunk(s)", NO ADVERSARY ANYWHERE.
	//
	// So the spawn site hands the seam THE APPLIANCE'S OWN RESOLVED ENDPOINT (endpoint.go — the same
	// function the verbs use, which is what makes "one endpoint, spelt the same way on both sides of the
	// language boundary" a fact rather than a convention), and REMOVES the alias from the child's
	// environment so nothing downstream of here can be steered by it. ingestion/embed.py reads
	// SC_OLLAMA_ENDPOINT and nothing else; stripping OLLAMA_HOST is the same rule stated at the seam,
	// where it also covers whatever is added under ingestion/ next.
	//
	// EVERYTHING ELSE IS INHERITED, DELIBERATELY. A curated allow-list here would be a second place that
	// has to be right about every variable the interpreter, the sqlite driver and the operator's box need
	// — a mechanism that fails CLOSED in the worst way (an unrunnable pipeline) on every name its author
	// did not think of, which is 24SPILL-P12's law pointed at an environment instead of a syntax.
	childEnv := make([]string, 0, len(os.Environ())+1)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "SC_OLLAMA_ENDPOINT=") || strings.HasPrefix(kv, "OLLAMA_HOST=") {
			continue
		}
		childEnv = append(childEnv, kv)
	}
	cmd.Env = append(childEnv, "SC_OLLAMA_ENDPOINT="+applianceEndpoint())

	// OPEN-FINDINGS 24PROV-P7 (MED), gates/provision-owns-its-interpreter. 24PROV-P6/G-POI made the appliance
	// own its ingestion SCRIPT and PACKAGE (embedded, CWD-independent). But the extracted ingest.sh still
	// resolves the INTERPRETER by `${SCD_PYTHON:-python3}` (ingest.sh:27) — a PATH lookup — and the appliance's
	// committed config pins neither PATH nor SCD_PYTHON for the launchd daemon domain (the plist
	// EnvironmentVariables + Anchors.swift's two launchctl setenv calls carry neither). On a box whose
	// launchd-domain PATH has no working python3 and where SCD_PYTHON is not injected — a Homebrew-only box
	// (python under /opt/homebrew/bin, off the launchd default PATH) or a no-CLT box (the /usr/bin/python3 stub
	// that exits non-zero non-interactively) — the child died on a bare `exec: python3: not found`, exit 127,
	// surfaced as a 422 whose only content was the raw shell error. The box docs/00 §1 says provisions itself
	// could not ingest, and the terminal-less operator (docs/00 §5) was handed `python3: not found` with no
	// named remedy — even though SCD_PYTHON is the documented escape hatch (ingest.sh:14).
	//
	// So we PREFLIGHT the interpreter here, before spawning the ingestor, resolving it EXACTLY as ingest.sh:27
	// does (`${SCD_PYTHON:-python3}`, against the same PATH the child inherits via cmd.Env) and RUNNING it — not
	// merely LookPath — so a stub that resolves but cannot execute (the no-CLT case) is caught as well as an
	// absent interpreter. If it is not usable, we refuse with a message that NAMES the remedy (SCD_PYTHON), the
	// one actionable escape hatch a terminal-less operator can be told about, instead of a bare 127. This is the
	// finding's P2 (config-differential) half; the P1 launchd interpreter-pin (Anchors.swift injecting
	// SCD_PYTHON into the user domain) is a packaging/Swift property beyond this Go seam.
	// 24PROV-P8: resolve the interpreter from the CHILD env (cmd.Env), not the ambient process env, and
	// to an ABSOLUTE path used for BOTH the probe and the child — one source of truth. exec.LookPath
	// resolves a bare name against the AMBIENT PATH regardless of probe.Env, so probing "python3" here
	// while the child resolves ${SCD_PYTHON:-python3} against cmd.Env agreed ONLY by the coincidence that
	// cmd.Env's PATH/SCD_PYTHON equal the ambient ones today; one pinned var and the preflight would
	// validate a DIFFERENT interpreter than the child runs. Resolving once, from cmd.Env, removes it.
	python := envValue(cmd.Env, "SCD_PYTHON")
	if python == "" {
		python = "python3"
	}
	if hasPDF {
		// The verified Docling payload's OWN interpreter, not whatever SCD_PYTHON/python3 resolves to on
		// this box — the operator's system python has no docling/torch installed, and a payload verified
		// by content is meaningless if a DIFFERENT interpreter is the one that runs. Last SCD_PYTHON wins
		// (envValue reads the last match), so this overrides any ambient/plist-injected value.
		python = doclingPython
		cmd.Env = append(cmd.Env,
			"SCD_PYTHON="+doclingPython,
			"SC_DOCLING_ARTIFACTS="+doclingArtifacts,
			// Defense in depth, not the load-bearing control: verifyPDFExtractionPayload already proved
			// every byte docling/torch/rapidocr will read comes from the pinned payload, and artifacts_path
			// (ingestion/ingest.py) already keeps docling from ever calling huggingface_hub's resolver. These
			// three additionally make an accidental network path refuse fast and loud instead of hanging.
			"HF_HUB_OFFLINE=1",
			"TRANSFORMERS_OFFLINE=1",
			// A payload verified by content must not be mutated by the interpreter that reads it: a stray
			// .pyc written into site-packages on first import would make the NEXT ingest's manifest walk see
			// a file the signed loadout never attested, and fail closed for a reason that is not tampering.
			"PYTHONDONTWRITEBYTECODE=1",
		)
	}
	pythonPath, rerr := lookPathIn(python, envValue(cmd.Env, "PATH"))
	if rerr != nil {
		log.Printf("scd: provision/ingest REFUSED (24PROV-P7/P8) — no usable python interpreter (%q) in the child PATH: %v", python, rerr)
		http.Error(w, "ingest refused: no usable python3 interpreter on this box (tried "+python+": "+rerr.Error()+
			") — set SCD_PYTHON to the path of your box's python3 and re-provision", http.StatusInternalServerError)
		return
	}
	// Pin the resolved absolute interpreter for the child too, so ingest.sh's ${SCD_PYTHON:-python3}
	// runs EXACTLY what the probe validated (the last SCD_PYTHON in the env wins).
	cmd.Env = append(cmd.Env, "SCD_PYTHON="+pythonPath)
	// import sqlite3, not a bare "pass": the preflight otherwise proves the interpreter EXISTS and RUNS,
	// never that it can import what the ingestor unconditionally needs (corpus.py writes via sqlite3).
	// Deliberately NOT "import pypdf" — a text-only corpus on a box without pypdf must still ingest, and a
	// preflight that demanded pypdf would refuse it (24INGEST-P4 B3).
	probe := exec.Command(pythonPath, "-c", "import sqlite3") // #nosec G204 -- absolute interpreter path resolved from cmd.Env
	probe.Env = cmd.Env
	if perr := probe.Run(); perr != nil {
		log.Printf("scd: provision/ingest REFUSED (24PROV-P7) — the resolved python interpreter (%q) is not usable on this box: %v", pythonPath, perr)
		http.Error(w, "ingest refused: no usable python3 interpreter on this box (tried "+pythonPath+": "+perr.Error()+
			") — set SCD_PYTHON to the path of your box's python3 and re-provision", http.StatusInternalServerError)
		return
	}

	// 24INGEST-P6. The ingest can run for tens of minutes (Docling: ~50s/PDF measured) and the operator
	// needs per-document progress — but THIS response's wire contract is frozen by gates/provision G-PROV-a
	// (a refused corpus must be a non-2xx STATUS CODE, checked without reading the body): switching this
	// endpoint to a streamed 200-then-events shape, tried first, silently turns every refusal into a 200
	// and races the caller that checks the staging corpus the moment headers arrive, before the pipeline
	// has run at all — measured against gates/provision itself. So this endpoint stays exactly what it was
	// (one blocking call, one terminal status code), and progress is published to s.ingestProgress as a
	// SIDE EFFECT while it runs, for GET /v1/provision/progress (cmd/scd/provision_progress.go) to poll —
	// an ADDITIVE surface nothing here depends on for correctness.
	out, err := runIngestWithProgress(cmd, s)
	if err != nil {
		// Fail-closed: the pipeline refused (unprovenanceable, empty, etc.). Nothing is promoted.
		//
		// THIS IS THE CALL SITE 24STAGE-P2 WAS MEASURED ON. The refusal path is where the ingestion writer
		// is most likely to have died mid-transaction, so it is where the sidecars are most likely to be
		// carrying committed mission content — the prover SIGKILLed a writer in ingestion/corpus.py's exact
		// shape and read the mission's document text back out of the surviving -wal.
		serr := knowledge.ShredCorpusFile(tmpPath)

		// OPEN-FINDINGS 24SPILL-P1 (HIGH). WHAT STOOD HERE PRINTED `out` — the pipeline's ENTIRE
		// CombinedOutput — onto this process's log, which superd hands to the child as fd 1 and fd 2
		// (cmd/superd/main.go). That comes to rest in runDir/target.log: plaintext, mode 0644, on the volume
		// carrying the sealed store and OUTSIDE it. The prover measured a classified document's full path
		// there after this exact refusal — the DEFAULT provisioning path on a PDF corpus, no adversary — and
		// no destruction the product has can reach it: crypto-shred destroys what is ENCRYPTED under the DEK,
		// and services/operator/operator.go's shred enumerates three halves, none of them superd's run dir.
		// A completed, honest zeroize leaves it byte-intact.
		//
		// `out` IS MISSION-DERIVED BY CONSTRUCTION, which is why it is withheld whole rather than scrubbed.
		// It is the output of a program (scripts/ingest.sh -> ingestion/ingest.py) whose only input is the
		// operator's corpus; a filter over it would be a scanner that has to be right about every future
		// message the pipeline learns to print, and a scanner that misses reports success (docs/04 #3).
		// Today it is ingest.py:193's text-only refusal carrying the document path; tomorrow it is a
		// traceback. The type carries the decision (core/opaque): there is no format verb that prints it.
		//
		// THE OPERATOR STILL LEARNS WHICH DOCUMENT FAILED, and the two channels are correlated by handle.
		// 24SPILL-P1's second resolution is "the operator gets a count and an opaque handle" on the
		// diagnostic channel while the identity goes somewhere they can actually read — and docs/00 §5
		// ("no terminal, ever") means target.log was never that place. The HTTP response below is: it is
		// the UI's channel, it is not durable storage, and it is unchanged apart from the handle.
		pipeline := opaque.Wrap(string(out))
		log.Printf("scd: provision/ingest REFUSED (fail-closed): %v — the pipeline's own diagnostics are "+
			"mission-derived and are NOT written to this channel (24SPILL-P1); the operator's copy is in the "+
			"HTTP response: %v", err, pipeline)
		if serr != nil {
			// The refusal is the operator's news, but a REFUSED ingest that left mission plaintext behind is
			// the more serious of the two and it must not be reported as a clean fail-closed 422 — that is
			// the "refused, nothing written" claim the row proves false. Both are said, and the status is
			// the one that means "this box is in a state you need to act on".
			//
			// serr is NOT withheld: ShredCorpusFile was pointed at tmpPath, which is
			// <staging>/corpus.db.staging — a path this daemon composed from its own flags, identical on a
			// blank box, and mission-derived in no sense. Withholding it would cost the operator the one
			// sentence that says which destruction failed and buy nothing.
			log.Printf("scd: provision/ingest REFUSED **AND** the partially-written plaintext corpus SURVIVED (24STAGE-P2): %v", serr)
			http.Error(w, "ingest refused (fail-closed) ["+pipeline.Handle()+"]: "+lastLine(pipeline.Reveal())+
				" — AND the partially-written plaintext corpus survived its destruction, so mission content is "+
				"readable on durable storage: "+serr.Error(), http.StatusInternalServerError)
			return
		}
		http.Error(w, "ingest refused (fail-closed) ["+pipeline.Handle()+"]: "+lastLine(pipeline.Reveal()),
			http.StatusUnprocessableEntity)
		return
	}
	// Success: promote the temp corpus to the live staging path atomically.
	if err := os.Rename(tmpPath, stagePath); err != nil {
		// The promote failed, so tmpPath still holds a COMPLETE, successfully-ingested mission corpus in the
		// clear — the worst of the three leftovers, not the least. Its destruction is reported for the same
		// reason (24STAGE-P2).
		if serr := knowledge.ShredCorpusFile(tmpPath); serr != nil {
			log.Printf("scd: provision/ingest could not promote the staging corpus AND the ingested plaintext SURVIVED (24STAGE-P2): %v / %v", err, serr)
			http.Error(w, "ingest wrote but could not promote the staging corpus, and the ingested plaintext corpus "+
				"survived its destruction — mission content is readable on durable storage: "+serr.Error(),
				http.StatusInternalServerError)
			return
		}
		http.Error(w, "ingest wrote but could not promote the staging corpus", http.StatusInternalServerError)
		return
	}
	// Q2 (24PROV-P1): the ingest is not complete until the SERVED store is REOPENED in this process — else
	// "ingested" is true only next boot (a docs/04 timestamp-lie). Swap the served store to one over the
	// just-ingested corpus so GET /v1/library reflects it with NO restart. The reopen OPENS the file the
	// SEPARATE ingestion program wrote — the serving process never gains an in-process corpus write path
	// (G2.2b). A SEALED mission reopens SEALED (the corpus is sealed at rest and the plaintext staging is
	// shredded); an unsealed mission serves the corpus file directly. Fail-closed: a reopen error leaves
	// the served store unchanged and is a legible 500 (the staging corpus is already promoted and durable).
	if s.reopenStore != nil {
		newStore, rerr := s.reopenStore(stagePath)
		// A NON-NIL STORE MEANS THE SWAP COMMITTED, whatever else went wrong, and it is published before
		// anything else: the reopen has already closed the store that was serving, so dropping the new
		// pointer here would leave /v1/library reading a closed handle. The two outcomes are genuinely
		// different and are reported differently below (OPEN-FINDINGS 24ZERO-P3 — the sealed reopen's
		// shred of the plaintext staging corpus can now FAIL AND SAY SO, and that failure happens AFTER
		// the swap has committed).
		if newStore != nil {
			// Atomic pointer swap: an in-flight /v1/library read keeps the store snapshot it Loaded.
			// MISSION-ONLY (self-knowledge corpus arc, step 2): provisioning only ever mutates the
			// mission store. The self-knowledge store is pre-built at package time and is never
			// provisioned into, so it has no reopen/swap path at all — see cmd/scd/self_knowledge.go.
			s.store.Store(newStore)
			// 24REC-P5: the verdict swaps WITH the store. An unsealed reopen CARRIES the record across
			// (carryRecord, 24PROV-P2) and a sealed one re-seals it, so the store now serving has a record
			// this process has never verified — and a boot-time-only attestation would leave it unchecked
			// for the rest of the run. Re-asked here, at the only other seam where the pointer moves.
			s.attestRecord(r.Context(), newStore)
			// 24SPILL-P30: and the citing path's index verdict swaps with the store too. The promotion took
			// custody of the search index that arrived inside the SEPARATE ingestion program's artefact; if
			// that index did not agree with the corpus it indexes, it was rebuilt and the operator hears so
			// here. A boot-time-only report would never see this seam at all, and this is the seam where a
			// corpus this process did not write arrives.
			s.reportCorpusIndex(newStore)
			// A2-fix-3b STEP 2: the twin census swaps WITH the store, at the only other seam where the
			// pointer moves — see primeLowercaseCensus's own doc comment (main.go).
			s.primeLowercaseCensus(r.Context(), newStore)
		}
		if rerr != nil {
			if newStore == nil {
				log.Printf("scd: provision/ingest reopen FAILED (fail-closed, served store unchanged): %v", rerr)
				http.Error(w, "ingest staged but the served store could not be reopened: "+rerr.Error(), http.StatusInternalServerError)
				return
			}
			// The corpus IS serving; what failed is a destruction of mission plaintext on the irreversible
			// path. Saying "reopen failed" here would be false, and saying nothing would be the 24ZERO-P3
			// shape itself: an operator told {"ingested":true} while their mission sits readable at rest.
			log.Printf("scd: provision/ingest reopen COMMITTED but mission plaintext SURVIVED: %v", rerr)
			http.Error(w, "ingest staged and the served store was reopened, but mission plaintext survived the swap: "+rerr.Error(), http.StatusInternalServerError)
			return
		}
	}
	// THE SUPERSEDED STAGING CORPUS IS MISSION PLAINTEXT AND IS DESTROYED HERE (24STAGE-P1's concern, and
	// the reason the fixed filename could not simply be dropped without this). The previous ingest's file is
	// unreferenced the moment the swap commits — ReopenUnsealed closes the store that was reading it — so
	// this is the first point at which destroying it is safe, and the last at which anything knows its name.
	// A shred failure is REPORTED, never dropped: an operator told {"ingested":true} while a prior mission's
	// corpus sits readable at rest is the 24ZERO-P3 shape. It is not fatal to the ingest, which has already
	// committed. ShredCorpusFile covers the `-wal`/`-shm` sidecars and silently skips a file already gone —
	// which is the SEALED path's normal state, since its reopen shreds each staging corpus immediately.
	if prev := s.prevStagePath.Swap(&stagePath); prev != nil && *prev != stagePath {
		if serr := knowledge.ShredCorpusFile(*prev); serr != nil {
			log.Printf("scd: provision/ingest OK but the SUPERSEDED staging corpus survived its shred — a "+
				"prior mission's content is readable at rest (24STAGE-P1): %v", serr)
			http.Error(w, "ingest staged and the served store was reopened, but the superseded staging corpus "+
				"survived its destruction — prior mission content is readable on durable storage: "+serr.Error(),
				http.StatusInternalServerError)
			return
		}
	}
	log.Printf("scd: provision/ingest OK — staging corpus written at %s and served store reopened", stagePath)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"ingested": true, "staging": stagePath})
}

// corpusHasPDF reports whether corpusDir's TOP LEVEL (not recursive — ingestion/ingest.py's own
// `_read_corpus` is `os.listdir`, not `os.walk`, so this mirrors exactly what the ingestor will see)
// contains at least one file whose extension is `.pdf`. Dotfiles are skipped, the same as the ingestor's
// own `.DS_Store`/AppleDouble handling — a stray dotfile is never what decides whether Docling is required.
func corpusHasPDF(corpusDir string) (bool, error) {
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if strings.EqualFold(filepath.Ext(e.Name()), ".pdf") {
			return true, nil
		}
	}
	return false, nil
}

// lastLine returns the last non-empty line of s (the pipeline's fail-closed reason), for a legible refusal.
func lastLine(s string) string {
	last := ""
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			if line := s[start:i]; len(line) > 0 {
				last = line
			}
			start = i + 1
		}
	}
	if tail := s[start:]; len(tail) > 0 {
		last = tail
	}
	if last == "" {
		return "no output"
	}
	return last
}

// newStagePath names the staging corpus for ONE ingest. It is a function, and separate from the handler,
// so the property the fix rests on — that two ingests never name the same file — is reachable by a test
// without standing up the ingestion program, the embedder and a model.
func (s *server) newStagePath() string {
	return filepath.Join(s.provisionStagingDir, "corpus-"+genID()+".db")
}

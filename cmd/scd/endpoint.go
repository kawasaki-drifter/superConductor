package main

import (
	"log"
	"os"
	"strings"
)

// defaultOllamaEndpoint is the APPLIANCE'S OWN Ollama instance on loopback (docs/01 §3;
// gates/model-server-isolation/CONTRACT.md §1), never the host-shared default (`11434`) a foreign job on
// the box can wedge (`24SERVE-P2`). Overridable via SC_OLLAMA_ENDPOINT for a non-default host/port;
// loopback-only by default (docs/05 §4).
const defaultOllamaEndpoint = "http://127.0.0.1:41434/v1"

// applianceEndpoint is THE APPLIANCE'S ONE ENGINE ENDPOINT, resolved ONCE, for every half of it.
//
// OPEN-FINDINGS `24SPILL-P14` (2) (HIGH, prover pass 86), `gates/remote-host/CONTRACT.md` §4c.
//
// THE FINDING, IN ONE SENTENCE. The two halves of this appliance resolved the same engine through two
// unlinked knobs: the Go half read `SC_OLLAMA_ENDPOINT` (here, and pinned and exported by
// `scripts/run.sh:149`), and the Python half — `ingestion/embed.py`, the appliance's THIRD outbound HTTP
// client, reached by the shipped `POST /v1/provision/ingest` — read **`OLLAMA_HOST`**, Ollama's own
// standard client variable, which nothing in this tree set, pinned, detected or recorded, and which
// `provision_ingest.go` inherited straight through because it composed no environment for the child. So an
// operator who pinned the appliance had pinned half of it, and the mission corpus went wherever the
// ambient environment said — measured end to end, exit 0, "wrote 2 chunk(s)", NO ADVERSARY ANYWHERE.
//
// THE FIX IS THAT THERE IS ONE RESOLUTION AND EVERY HALF OBEYS IT. This function is it: the verbs, the
// compute verb and the spawned ingestion seam all take their endpoint from here, and the seam takes it as
// the SAME VARIABLE NAME (`provision_ingest.go` hands it down and strips the alias). The row's fix shape
// is *one endpoint, spelt the same way on both sides of the language boundary*, and the way to be sure of
// that is to have exactly one place that decides.
//
// WHY `OLLAMA_HOST` IS STILL READ HERE, WHICH IS THE PART THAT DESERVES AN ARGUMENT. Deleting it outright
// is tighter and it is what the row's fix shape reads as. What it would mean in practice is that a box
// whose Ollama is not on the default port — the case Ollama's own variable exists for — silently stops
// being ingestible, with the two halves DISAGREEING again in the other direction. So the variable is
// adopted rather than ignored, at the ONE place that decides, BELOW the appliance's own pin, and LOGGED —
// the row's complaint is that nothing "sets, pins, detects or records it", and this records it. It is no
// longer a second SPELLING of the endpoint; it is a last-resort INPUT to the single resolution, and after
// it the halves agree under every environment.
//
// IT IS NOT A WIDENING OF THE TRUST MODEL. Anyone who can export `OLLAMA_HOST` into this appliance's
// launch environment can export `SC_OLLAMA_ENDPOINT`, which the Go half has obeyed since it shipped. What
// changes is that a pre-existing `OLLAMA_HOST` now moves the appliance VISIBLY AND WHOLE instead of
// silently splitting it in two — and `gates/remote-host` `G-RH-f` arm 4 is what holds the pin above it.
func applianceEndpoint() string {
	if ep := strings.TrimSpace(os.Getenv("SC_OLLAMA_ENDPOINT")); ep != "" {
		return ep
	}
	// The alias, normalised into the appliance's own spelling. `OLLAMA_HOST` names the native root and may
	// omit the scheme (Ollama's own convention accepts `host:port`), where SC_OLLAMA_ENDPOINT names the
	// OpenAI-compatible base — `scripts/run.sh:36` is the same derivation in the other direction.
	if host := strings.TrimSpace(os.Getenv("OLLAMA_HOST")); host != "" {
		base := strings.TrimSuffix(host, "/")
		if !strings.Contains(base, "://") {
			base = "http://" + base
		}
		if !strings.HasSuffix(base, "/v1") {
			base += "/v1"
		}
		log.Printf("scd: engine endpoint adopted from the ambient OLLAMA_HOST (%s); SC_OLLAMA_ENDPOINT is "+
			"unset, so this is the appliance's endpoint for EVERY half of it (24SPILL-P14)", base)
		return base
	}
	return defaultOllamaEndpoint
}

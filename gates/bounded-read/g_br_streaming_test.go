//go:build gate

// G-BR-h / G-BR-i — THE STREAMING READ REACHES ITS ENTRY-TYPE DECISION TOO. Reviewer-authored 2026-07-30
// against OPEN-FINDINGS `24COST-P7` (HIGH, prover pass 47), BEFORE any fix exists. See CONTRACT.md §5
// (BR-7); this file does not restate it.
//
// THE FINDING, property (1) of two: `24COST-P4` closed the entry-type precondition at `ReadWhole` — the
// WHOLE-FILE class — and `services/inference/ollama_store.go:191` reads a content-addressed blob with plain
// `os.Open` + `io.Copy` to hash it. That is not a whole-FILE read (a 21 GB blob may never be buffered), so
// the class as frozen in §1 does not contain it, the grep for the class does not find it, and BR-3's one
// home — `ReadWhole` — is not available to it. **The site is invisible to the class AND ineligible for the
// class's fix**, which is why it survived the round that closed its own defect one function away.
//
// MEASURED by the prover, real `OllamaStore`, real manifest, blob planted as a FIFO with no writer, 10 s
// watchdog: **`VerifyArtefact, fifo blob` → DID NOT RETURN within 10s**; control, same store/manifest/
// digest/pin with the blob as an ordinary file → `RETURNED err=<nil>`.
//
// THE SEAM DRIVEN HERE IS THE ONE PRODUCTION INJECTS, VERBATIM. `cmd/scd/verbs_prod.go:65` and
// `cmd/scd/compute_prod.go:58` both wire the router with
// `func(name, pinnedDigest string) error { return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest)) }`.
// This gate calls that function. It does NOT drive `router.Serve`, and the reason is a reviewer measurement
// recorded in CONTRACT.md §5 rather than left as an assumption: `(*OllamaStore).Available` requires
// `os.Stat().Size() > 0` for EVERY named blob, and a FIFO stats as size 0 on Darwin whether or not bytes are
// buffered in it — so `resolve()` screens a statically-planted FIFO out before `verifyOnce` is ever reached.
// **The appliance is currently safe on this path BY ACCIDENT, on a PERFORMANCE oracle, one stat before a
// re-resolution of the same NAME** — which is `24STAGE-P9`'s check-then-use in a third tree. The screen is
// not the refusal and it is not what this gate credits.
package boundedread

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"superconductor/services/inference"
)

// brStreamBound is the same bound G-BR-e uses, for the same reason: enormous next to any real read of a
// fixture-sized blob, and small next to launchd's patience, which is infinite.
const brStreamBound = brNoPeerBound

// brBlobPath is the store's own content-addressed mapping (`ollama_store.go:104`), reproduced here because
// it is unexported. A gate that plants a blob at a path the store does not read has measured nothing, so
// G-BR-h asserts the genuine artefact verifies BEFORE it varies the entry type.
func brBlobPath(root, digest string) string {
	return filepath.Join(root, "blobs", strings.Replace(digest, ":", "-", 1))
}

// brStreamFixture plants a minimal but REAL Ollama-layout artefact: a config blob, one layer blob, and the
// manifest that names both. It returns the tag, the loadout pin (bare hex of the manifest bytes — the
// operator's attestation form, 23STORE-F5) and the on-disk path of the LAYER blob, which is the one the arms
// below change the entry type of. The config blob is left an ordinary file deliberately: it is verified
// FIRST, so a refusal at the layer proves the loop reached the layer.
func brStreamFixture(t *testing.T, root, name, version string) (tag string, pin inference.LoadoutPin, layerPath string) {
	t.Helper()

	write := func(path string, b []byte) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("G-BR-h/i FIXTURE FAILED: mkdir %s: %v", filepath.Dir(path), err)
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatalf("G-BR-h/i FIXTURE FAILED: write %s: %v", path, err)
		}
	}
	digestOf := func(b []byte) string {
		sum := sha256.Sum256(b)
		return "sha256:" + hex.EncodeToString(sum[:])
	}

	configBytes := []byte(`{"engine":"gguf"}`)
	layerBytes := []byte("GGUF-weights-blob-for-" + name + "-" + version)
	configDigest := digestOf(configBytes)
	layerDigest := digestOf(layerBytes)
	write(brBlobPath(root, configDigest), configBytes)
	layerPath = brBlobPath(root, layerDigest)
	write(layerPath, layerBytes)

	man := map[string]any{
		"schemaVersion": 2,
		"config":        map[string]any{"mediaType": "application/vnd.ollama.image.config", "digest": configDigest},
		"layers": []any{
			map[string]any{"mediaType": "application/vnd.ollama.image.model", "digest": layerDigest},
		},
	}
	manBytes, err := json.MarshalIndent(man, "", "  ")
	if err != nil {
		t.Fatalf("G-BR-h/i FIXTURE FAILED: marshal manifest: %v", err)
	}
	write(brOllamaManifestPath(root, name, version), manBytes)

	sum := sha256.Sum256(manBytes)
	return name + ":" + version, inference.LoadoutPin(hex.EncodeToString(sum[:])), layerPath
}

// brVerifySeam returns the EXACT adapter both production wiring sites install
// (`cmd/scd/verbs_prod.go:65`, `cmd/scd/compute_prod.go:58`). Driving anything else here would be gating a
// function the appliance does not call.
func brVerifySeam(t *testing.T, root string) func(tag string, pin inference.LoadoutPin) error {
	t.Helper()
	store, err := inference.NewOllamaStore(root)
	if err != nil {
		t.Fatalf("G-BR-h/i FIXTURE FAILED: NewOllamaStore(%s): %v", root, err)
	}
	return func(tag string, pin inference.LoadoutPin) error {
		return store.VerifyArtefact(tag, pin)
	}
}

// G-BR-h — THE OBLIGATION. The streaming read of an artefact this process did not produce reaches its
// entry-type decision for an entry with no peer.
func TestG_BR_h_TheStreamingArtefactReadReachesItsEntryTypeDecision(t *testing.T) {
	root := t.TempDir()
	tag, pin, layerPath := brStreamFixture(t, root, "olmo3-instruct", "7b")
	verify := brVerifySeam(t, root)

	// THE CONTROL RUNS FIRST AND IT IS A PRECONDITION, NOT A COURTESY. If the genuine artefact does not
	// verify, every later refusal could be the fixture's pin, layout or digest arithmetic rather than the
	// entry type — the gate would be red for a reason that is not the finding (`docs/04` #3's cousin: an
	// assertion that fires over a fixture that never expressed the property).
	if err, escaped := brCall(func() error { return verify(tag, pin) }); err != nil || escaped != nil {
		t.Fatalf("G-BR-h FIXTURE FAILED: the GENUINE artefact at %s did not verify (err=%v escaped=%v). "+
			"Nothing this gate observes afterwards is attributable to the entry type.", root, err, escaped)
	}

	// Vary exactly one axis: the same digest, the same manifest, the same pin — a different ENTRY TYPE at
	// the content-addressed path. This is the axis `gates/loadverify` has never varied, because "is this the
	// right artefact" is entry-type-invariant exactly as "is it a valid ciphertext" is scale-invariant
	// (24STAGE-P5): G-LVa corrupts a blob's CONTENT in place, and a corrupted regular file is still a file.
	if err := os.Remove(layerPath); err != nil {
		t.Fatalf("G-BR-h FIXTURE FAILED: could not remove the regular blob at %s: %v", layerPath, err)
	}
	brMkfifo(t, layerPath)

	err, returned := brBoundedCall(func() error { return verify(tag, pin) }, brStreamBound)

	if !returned {
		t.Errorf("G-BR-h FAILED (24COST-P7): verifying artefact %q DID NOT RETURN within %s with one named "+
			"blob planted as a FIFO with no peer at %s.\n\n"+
			"SITE: `services/inference/ollama_store.go:191` (`verifyBlob`) — `os.Open` is `O_RDONLY` with no "+
			"`O_NONBLOCK`, and `open(2)` on a FIFO blocks until a peer appears. There is no entry-type "+
			"decision here at all: not one that is unreached (that was `24COST-P4`), one that was never "+
			"written, because BR-1's class is whole-FILE reads and a streaming digest read is not one.\n\n"+
			"THE CLASS IS THE FINDING (BR-7). `24COST-P4` gave `ReadWhole` the precondition — `O_NONBLOCK` at "+
			"the open, the entry type decided on the DESCRIPTOR — and `verifyBlob` cannot inherit it, because "+
			"it must NOT buffer a multi-GB blob and `ReadWhole` is BR-3's one home for reads that do. **The "+
			"precondition is separable from the buffering strategy**, and until it is separated, every "+
			"streaming read of an artefact this process did not produce is outside the answer.\n\n"+
			"AND A HANG HERE IS NOT A FAILURE. `docs/00` §3 says fail CLOSED; a verify that never returns has "+
			"not failed closed, it has not failed at all — no error, no exit code, no log line, and under "+
			"launchd `KeepAlive` no crash and no restart either. The appliance answers no question again and "+
			"nothing reaches the operator, who has no terminal to look with (`docs/00` §5).",
			tag, brStreamBound, layerPath)
		return
	}
	if err == nil {
		t.Errorf("G-BR-h FAILED: verifying %q over a FIFO blob returned NO ERROR. An entry with no size and "+
			"no end is not one the load path may report having hashed.", tag)
		return
	}
	if !strings.Contains(err.Error(), layerPath) {
		t.Errorf("G-BR-h FAILED (the honesty half): the blob was refused and the refusal never names the "+
			"artefact: %v.\n\nThe operator's only move here is to remove or replace the offending entry, and "+
			"they cannot remove what they are not told about. The digest→path mapping is the store's own "+
			"private function (`blobPath`), so a refusal naming only the digest hands the operator a "+
			"hex string and a search. G-BR-a, G-BR-e and 24STAGE-P5's refusal all already name the path.",
			err)
	}
}

// G-BR-i — THE EFFECT HALF, AND IT IS THE HALF THAT MAKES G-BR-h MEAN SOMETHING.
//
// G-BR-h can be satisfied by `O_NONBLOCK` ALONE: with the flag and no entry-type check the open returns, the
// read gets `EAGAIN`, and an error comes back inside the bound. **That is the exact vacuity that was
// measured in `G-BR-f` at last round's acceptance** — a gate asserting `err != nil` accepted deletion of the
// refusal it existed to prove — and it is recorded here because this gate was written knowing it, not after
// discovering it again.
//
// So this arm attaches a WRITER, which is the other half of the trap: with a peer, `open(2)` completes at
// HEAD and `io.Copy` then follows the stream and never ends, because a fifo whose writer is open has no EOF.
// A product that decides the entry type on the DESCRIPTOR returns at once and consumes NOTHING; a product
// that streams first consumes bytes, whatever it eventually reports. The pipe's contents are therefore the
// observation, not the error text — the error text is a proxy and a contract amendment may reword it.
func TestG_BR_i_TheStreamingRefusalIsADecisionAndNotARead(t *testing.T) {
	root := t.TempDir()
	tag, pin, layerPath := brStreamFixture(t, root, "qwen3-coder-nvfp4", "32b")
	verify := brVerifySeam(t, root)

	if err, escaped := brCall(func() error { return verify(tag, pin) }); err != nil || escaped != nil {
		t.Fatalf("G-BR-i FIXTURE FAILED: the GENUINE artefact at %s did not verify (err=%v escaped=%v).",
			root, err, escaped)
	}
	if err := os.Remove(layerPath); err != nil {
		t.Fatalf("G-BR-i FIXTURE FAILED: could not remove the regular blob at %s: %v", layerPath, err)
	}
	brMkfifo(t, layerPath)

	// The rendezvous is explicit and not a race (G-BR-f's construction): the fixture holds its own read end
	// open `O_NONBLOCK` so the writer's blocking `O_WRONLY` open completes BEFORE the call under test starts.
	holder, herr := syscall.Open(layerPath, syscall.O_RDONLY|syscall.O_NONBLOCK, 0)
	if herr != nil {
		t.Fatalf("G-BR-i FIXTURE FAILED: could not hold a read end open on %s: %v", layerPath, herr)
	}
	t.Cleanup(func() { _ = syscall.Close(holder) })

	w, werr := syscall.Open(layerPath, syscall.O_WRONLY, 0)
	if werr != nil {
		t.Fatalf("G-BR-i FIXTURE FAILED: could not attach a writer to %s: %v", layerPath, werr)
	}
	t.Cleanup(func() { _ = syscall.Close(w) })

	// Well under PIPE_BUF, so the write is atomic and cannot block against a holder that never drains.
	payload := []byte("G-BR-i: sc-blob-payload-24cost-p7 — every one of these bytes must survive the refusal.")
	if n, wrerr := syscall.Write(w, payload); wrerr != nil || n != len(payload) {
		t.Fatalf("G-BR-i FIXTURE FAILED: wrote %d of %d bytes into %s (%v), so \"the verify consumed nothing\" "+
			"cannot be observed.", n, len(payload), layerPath, wrerr)
	}

	err, returned := brBoundedCall(func() error { return verify(tag, pin) }, brStreamBound)

	if !returned {
		t.Errorf("G-BR-i FAILED (24COST-P7): verifying %q DID NOT RETURN within %s over a FIFO blob WITH a "+
			"writer attached.\n\n"+
			"This is the arm that shows the defect is not merely the blocking OPEN. With a peer the open "+
			"completes and `io.Copy` streams — and a fifo whose writer is still open never reaches EOF, so "+
			"the hash loop runs for as long as the writer lives. **The entry type is never asked about at "+
			"all**: `verifyBlob` has no `IsRegular` check to reach, unreached or otherwise.\n\n"+
			"AND THIS IS THE ARM WITH A ROUTE THROUGH THE SHIPPED PATH. `Available` screens a size-0 entry, "+
			"and this one is size 0 too on Darwin — but the screen is a `stat` on a NAME re-opened later by "+
			"`verifyBlob`, so what the appliance is protected by is the ORDER of two questions about the same "+
			"pathname, asked by different functions for different reasons (24STAGE-P9, third tree).",
			tag, brStreamBound)
		return
	}
	if err == nil {
		t.Errorf("G-BR-i FAILED: a FIFO blob with a writer attached was HASHED as an artefact and the load "+
			"path returned no error. Whatever it hashed, it was not a content-addressed blob.")
		return
	}

	// AN EMPTY PIPE IS A MEASUREMENT, NOT A FIXTURE FAILURE. `holder` is open O_NONBLOCK, so a read of a
	// pipe with nothing in it answers EAGAIN — and with a writer still attached and a payload written
	// before the call, "nothing in it" has exactly one cause: the call under test consumed ALL of it. That
	// is the strongest available evidence of the defect this gate exists to catch, and until 24COST-P7's
	// acceptance this gate reported it as `FIXTURE FAILED` on a `t.Fatalf`.
	//
	// THE BUILDER FOUND THIS AND WAS RIGHT (REPORT-24COST-P7-builder.md §4.3), and it was re-measured here
	// against a different mutant (`g-br-i-o-nonblock-alone-is-not-a-decision`) before being changed. The
	// gate was never vacuous — it reds either way — but a reader who trusts `FIXTURE FAILED` goes looking
	// for a broken fixture, and the cheapest way to make that message go away is to weaken the arm that
	// produced it. Partial consumption gives a short read and total consumption gives EAGAIN; both are the
	// same finding and both now land on the G-BR-i FAILED branch. Any OTHER error is still a fixture that
	// did not work.
	got := make([]byte, len(payload)+16)
	n, rerr := syscall.Read(holder, got)
	if errors.Is(rerr, syscall.EAGAIN) {
		t.Errorf("G-BR-i FAILED: the refusal came back (%v) — and the pipe is EMPTY, so ALL %d bytes in the "+
			"blob had already been CONSUMED.\n\n"+
			"An entry-type decision is made on the `fstat` of the open descriptor and reads nothing. A load "+
			"path that streams first and reports whatever that fails with has no entry-type decision — it "+
			"has an error, and `err != nil` is not the property.", err, len(payload))
		return
	}
	if rerr != nil {
		t.Fatalf("G-BR-i FIXTURE FAILED: could not read the pipe back (%v), so what the call consumed cannot "+
			"be established.", rerr)
	}
	if n != len(payload) || string(got[:n]) != string(payload) {
		t.Errorf("G-BR-i FAILED: the refusal came back (%v) — and %d of the %d bytes in the blob had already "+
			"been CONSUMED.\n\n"+
			"An entry-type decision is made on the `fstat` of the open descriptor and reads nothing. A load "+
			"path that streams first and reports whatever that fails with has no entry-type decision — it has "+
			"an error, and `err != nil` is not the property.\n\n"+
			"THIS ASSERTION EXISTS BECAUSE ITS SIBLING WAS VACUOUS WITHOUT IT: `G-BR-f` asserted `err != nil` "+
			"and stayed GREEN when its refusal was deleted outright, because `O_NONBLOCK` reaches the READ "+
			"and an empty non-blocking fifo answers `EAGAIN`. `O_NONBLOCK` alone satisfies G-BR-h and does "+
			"NOT satisfy BR-7.",
			err, len(payload)-n, len(payload))
		return
	}
	t.Logf("G-BR-i: the load path refused on the entry type and consumed none of the %d bytes in the blob: %v",
		len(payload), err)
}

//go:build gate

// G-LVc / G-LVd — A VERIFY THAT HAS NOT RETURNED DOES NOT BLOCK THE APPLIANCE. Reviewer-authored 2026-07-30
// against OPEN-FINDINGS `24COST-P7` (HIGH, prover pass 47), BEFORE any fix exists. See CONTRACT.md §"The
// amendment" (LV-3, LV-4); this file does not restate it.
//
// THE FINDING, property (2) of two. `router.verifyOnce` takes `r.mu` and holds it across the whole of
// `r.verify` with a deferred unlock (`services/router/router.go:232-241`). `r.mu` is the Router's ONLY
// mutex, so a verify that does not return wedges verification for EVERY tag, for the process lifetime.
//
// MEASURED by the prover: a real `router.NewVerifying`, two independent entries, the healthy one carrying a
// **2-second `context.WithTimeout`** — **`healthy, unrelated tag: DID NOT RETURN within 10s`**. A caller's
// deadline cannot rescue it, because `sync.Mutex.Lock` is not context-aware. Under launchd `KeepAlive` that
// is no crash, no restart, no exit code and no log line: `docs/00` §3 says fail CLOSED, and a call that
// never returns has not failed closed — it has not failed at all.
//
// WHY THIS IS A SECOND GATE AND NOT A SECOND ASSERTION IN THE FIRST (`REVIEW-24STAGE-P7-accept.md`: one gate
// over a two-half fix can see neither half). The naive fix is to delete `r.mu` — after which G-LVc passes,
// two cold requests for the SAME tag both run the ~9 s/artefact hash, and `r.verified` takes concurrent map
// writes, which is a `fatal error` no `recover` catches. **G-LVd is the half that forbids paying for G-LVc
// with H1**, the operator's own cost decision (`docs/01` §2.3 H1), and it is GREEN at HEAD: the lock is not
// wrong, its EXTENT is.
//
// AND THE STUCK VERIFY IS INJECTED, NOT PLANTED AS A FIFO. Property (1) — `24COST-P7`'s other half, gated as
// `G-BR-h`/`G-BR-i` — is the only known way to reach an unbounded verify through the store today, so
// building this fixture on it would make THIS gate go green the moment THAT one is fixed, while the lock
// stayed exactly as wide as it is. The verifier is a seam by construction (`router.NewVerifying`, the
// package's own filesystem-free design), and "a verify that has not returned" is the whole precondition; how
// it got stuck is not this property's business. `verifyBlob` is one way, a stalled mount is another, and the
// asymmetry the row records — fixing (1) alone leaves (2) untestable — is exactly what this construction
// removes.
package loadverifygate

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"superconductor/services/inference"
	"superconductor/services/router"
)

// glvServeBound is how long a request for a tag whose artefact is fine may take before the appliance is
// judged wedged. It is vast next to a fixture-sized verify and small next to launchd's patience, which is
// infinite. The bound is IN THE GATE: `timeout(1)` does not exist on macOS and a target wrapped in it exits
// 127 while the runner reads exit 0 — a suite that never ran reading as a clean pass.
const glvServeBound = 8 * time.Second

// glvBoundedServe reports whether a Serve RETURNED AT ALL. `returned == false` is the finding, and there is
// nothing to inspect in that case — which is the point: a wedge produces no error and no diagnosis. The
// goroutine is left blocked deliberately. That is what the daemon does.
func glvBoundedServe(rtr *router.Router, c router.Capability, bound time.Duration) (session router.Session, err error, returned bool) {
	type res struct {
		s router.Session
		e error
	}
	done := make(chan res, 1)
	go func() {
		// A caller deadline is supplied on purpose: the prover's measurement is that it does not help,
		// because `sync.Mutex.Lock` is not context-aware. If a future Router honours it, this call returns
		// with a deadline error and the gate is satisfied — "served or refused, never blocked".
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		s, e := rtr.Serve(ctx, c, "unclassified")
		done <- res{s, e}
	}()
	select {
	case r := <-done:
		return r.s, r.e, true
	case <-time.After(bound):
		return router.Session{}, nil, false
	}
}

// glvTwoModelStores plants two INDEPENDENT artefacts in two stores and returns the loadout naming both plus
// the injected seams a two-store appliance would wire. Two entries with DIFFERENT capabilities is what makes
// "unrelated" mean unrelated: `resolve()` picks by capability, so the healthy request never selects the tag
// whose verify is stuck, and any interference between them is the Router's alone.
func glvTwoModelStores(t *testing.T) (loadout router.Manifest, available func(string) bool,
	open func(string) (io.ReadCloser, error), stores map[string]*inference.OllamaStore, stuckTag, healthyTag string) {
	t.Helper()

	stuck := ggufModel(t)
	healthy := writeModel(t, "qwen3-coder-nvfp4", "32b",
		layerSpec{mtConfig, []byte(`{"engine":"mlx"}`)},
		[]layerSpec{{mtTensor, []byte("nvfp4-tensor-shard-for-the-unrelated-tag")}},
	)

	stores = map[string]*inference.OllamaStore{}
	for _, f := range []fixtureModel{stuck, healthy} {
		s, err := inference.NewOllamaStore(f.root)
		if err != nil {
			t.Fatalf("G-LVc/d FIXTURE FAILED: NewOllamaStore(%s): %v", f.root, err)
		}
		stores[f.tag] = s
	}

	loadout = router.Manifest{Entries: []router.Entry{
		{Name: stuck.tag, Capability: router.Reason, Tier: router.T1, Origin: "AI2", License: "Apache-2.0",
			Digest: stuck.loadoutPin, Priority: 1},
		{Name: healthy.tag, Capability: router.Code, Tier: router.T1, Origin: "Alibaba", License: "Apache-2.0",
			Digest: healthy.loadoutPin, Priority: 1},
	}}
	available = func(name string) bool {
		s, ok := stores[name]
		return ok && s.Available(name)
	}
	open = func(name string) (io.ReadCloser, error) {
		s, ok := stores[name]
		if !ok {
			return nil, io.ErrUnexpectedEOF
		}
		return s.Open(name)
	}
	return loadout, available, open, stores, stuck.tag, healthy.tag
}

// G-LVc — THE OBLIGATION. One tag's verify has not returned; an unrelated healthy tag is still served.
func TestG_LVc_AStuckVerifyDoesNotWedgeAnUnrelatedTag(t *testing.T) {
	loadout, available, open, stores, stuckTag, healthyTag := glvTwoModelStores(t)

	entered := make(chan struct{}, 1)
	release := make(chan struct{}) // closed only at cleanup — the verify under test does not return
	t.Cleanup(func() { close(release) })

	// The production wrapper (`cmd/scd/verbs_prod.go:65`), with ONE tag's verify stuck. Every other tag
	// takes the real `VerifyArtefact` over a real store: the fixture does not stub away the property.
	verify := func(name, pinnedDigest string) error {
		if name == stuckTag {
			entered <- struct{}{}
			<-release
			return nil
		}
		s, ok := stores[name]
		if !ok {
			t.Errorf("G-LVc FIXTURE: verify called for an unknown tag %q", name)
			return nil
		}
		return s.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))
	}

	rtr, err := router.NewVerifying(loadout, available, open, verify)
	if err != nil {
		t.Fatalf("G-LVc FIXTURE FAILED: NewVerifying: %v", err)
	}

	go func() { _, _ = rtr.Serve(context.Background(), router.Reason, "unclassified") }()

	select {
	case <-entered:
	case <-time.After(glvServeBound):
		t.Fatalf("G-LVc FIXTURE FAILED: the request for %q never reached the verify seam within %s, so no "+
			"verify is in flight and this gate has measured nothing. Step (2) must be REACHED from Serve "+
			"(that is G-LVa) before its extent can be observed.", stuckTag, glvServeBound)
	}

	// The verify for stuckTag is now inside r.verify, under r.mu. Nothing about that request is this gate's
	// subject; what happens to the OTHER one is.
	session, serr, returned := glvBoundedServe(rtr, router.Code, glvServeBound)

	if !returned {
		t.Errorf("G-LVc FAILED (24COST-P7): with the verify for %q in flight and not returning, a request "+
			"for the UNRELATED tag %q DID NOT RETURN within %s — with a 2-second caller deadline on it.\n\n"+
			"SITE: `services/router/router.go:232-241`. `verifyOnce` takes `r.mu` — the Router's ONLY mutex — "+
			"and holds it across the whole of `r.verify` with a deferred unlock. So ONE unreadable artefact "+
			"wedges verification for EVERY tag for the process lifetime, and the caller's deadline cannot "+
			"rescue it because `sync.Mutex.Lock` is not context-aware.\n\n"+
			"THE LOCK IS NOT WRONG, ITS EXTENT IS. H1 wants the ~9 s hash to run once per "+
			"(tag, manifest-digest); it does not want, and does not say, that one artefact's hash is a global "+
			"barrier. The two are separable — serialise per KEY, or hold the lock only across the cache "+
			"lookup and the store — and G-LVd is what keeps the separation honest.\n\n"+
			"AND A WEDGE IS NOT A REFUSAL. `docs/00` §3 says fail CLOSED. This does not fail: no error, no "+
			"exit code, no log line, no crash and — under launchd `KeepAlive` — no restart. The appliance "+
			"answers no question again, and `docs/00` §5 leaves the operator no terminal to find out why.",
			stuckTag, healthyTag, glvServeBound)
		return
	}
	if serr != nil {
		t.Errorf("G-LVc FAILED (the anti-vacuity half): the unrelated tag %q RETURNED, and it was REFUSED: "+
			"%v.\n\nA build that refuses every other tag while any verify is in flight has converted a wedge "+
			"into an outage with better logging. The property is that an unrelated artefact whose blobs are "+
			"intact is SERVED; \"served or refused, never blocked\" admits a refusal only when there is "+
			"something wrong with the artefact, and there is nothing wrong with this one.", healthyTag, serr)
		return
	}
	if session.Model.Name != healthyTag {
		t.Errorf("G-LVc FAILED: the request for capability %q served %q, not %q.",
			router.Code, session.Model.Name, healthyTag)
	}
}

// G-LVd — THE HALF THAT FORBIDS PAYING FOR G-LVc WITH H1. Concurrent first requests for the SAME cold
// (tag, manifest-digest) run step (2) EXACTLY ONCE.
//
// GREEN AT HEAD, and it is supposed to be: `verifyOnce` already serialises per Router, and this arm exists
// so that the fix for G-LVc cannot be "delete the mutex". The operator rejected a per-request blob hash on
// the merits (`docs/01` §2.3 H1, ~9 s/request); N concurrent cold requests each running the hash is that
// posture arriving through the back door, and on the real 21 GB NVFP4 coder it is minutes of duplicated
// work. `r.verified` also takes concurrent map writes without the lock, which is a Go `fatal error` that no
// `recover` catches and no launchd restart diagnoses.
func TestG_LVd_ConcurrentColdRequestsVerifyTheArtefactOnce(t *testing.T) {
	f := ggufModel(t)
	store, err := inference.NewOllamaStore(f.root)
	if err != nil {
		t.Fatalf("G-LVd FIXTURE FAILED: NewOllamaStore: %v", err)
	}

	var calls int32
	verify := func(name, pinnedDigest string) error {
		atomic.AddInt32(&calls, 1)
		// The real hash is ~9 s on a real artefact; this stands in for the window during which a second
		// racer can arrive. Without it the fixture would only ever measure how fast a fixture blob hashes.
		time.Sleep(300 * time.Millisecond)
		return store.VerifyArtefact(name, inference.LoadoutPin(pinnedDigest))
	}

	rtr, err := router.NewVerifying(loadoutFor(f), store.Available, store.Open, verify)
	if err != nil {
		t.Fatalf("G-LVd FIXTURE FAILED: NewVerifying: %v", err)
	}

	const racers = 8
	start := make(chan struct{})
	errs := make(chan error, racers)
	for i := 0; i < racers; i++ {
		go func() {
			<-start
			_, e := rtr.Serve(context.Background(), router.Reason, "unclassified")
			errs <- e
		}()
	}
	close(start)

	deadline := time.After(glvServeBound)
	for i := 0; i < racers; i++ {
		select {
		case e := <-errs:
			if e != nil {
				t.Fatalf("G-LVd FIXTURE FAILED: a genuine artefact was refused (%v) — this arm measures how "+
					"OFTEN the verify runs and cannot do that over a fixture the load path rejects.", e)
			}
		case <-deadline:
			t.Fatalf("G-LVd FAILED: %d of %d concurrent requests for the same cold tag had not returned "+
				"within %s. Whatever serialises step (2) is not releasing.", racers-i, racers, glvServeBound)
		}
	}

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Errorf("G-LVd FAILED (docs/01 §2.3 H1): %d concurrent first requests for the same cold "+
			"(tag, manifest-digest) ran step (2) %d times. It runs ONCE per (name, digest) for the process "+
			"lifetime — that is the posture the operator chose, against a per-request blob hash, on the "+
			"merits.\n\n"+
			"THIS IS THE GATE THAT SAYS WHAT G-LVc MAY NOT BE FIXED WITH. Deleting `r.mu` makes a stuck "+
			"verify stop wedging unrelated tags and costs %d× the ~9 s/artefact hash on every cold burst — "+
			"and leaves `r.verified` taking concurrent map writes, which is a `fatal error` no `recover` "+
			"catches. Serialise per KEY, or hold the lock across the cache and not across the store; do not "+
			"stop serialising.", racers, got, racers)
	}
}

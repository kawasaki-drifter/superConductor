//go:build gate

// Gate G-RH-e — A HOST'S BYTES REACH AN ERROR THROUGH A REPLY THAT IS PERFECTLY WELL FORMED.
//
// `H-b55-1`, the builder's own hole, recorded in `REPORT-24SPILL-P11-builder.md` §3 and §5 and stated
// there as *"the highest-value thing in this report. It is a gate; I have not written it."* This file is
// that gate. `gates/remote-host/CONTRACT.md` §4b is the specification.
//
// THE ROUTE, IN ONE SENTENCE. A host answers `307` with a `Location:` header that is a VALID HEADER LINE
// whose value is NOT A VALID URL. `net/http.Client.do` parses `Location` at the top of its redirect loop,
// BEFORE it consults the redirect policy, and composes the error ITSELF — so the bytes arrive above the
// transport, above `CheckRedirect`, and above every arm of `G-RH-b`, `G-RH-c` and `G-RH-d`. The builder
// measured it through both rostered clients at `38e5e9a4`:
//
//	call guard: Post "http://127.0.0.1:62184/api/chat":
//	  failed to parse Location header "http://x/%zzBRAVO-B55-LOC: the cache at grid 38SMB4471 holds 12
//	  crates.\",\"role\":\"user\"}],\"model\":\"llama-guard3:1b\",\"options\":{\"num_p": …
//
// WHY THIS IS A GATE AND NOT A NOTE, AND IT IS THE WHOLE REASON THE FILE EXISTS. **THE ROUTE IS CLOSED AT
// HEAD AND NOTHING IN THE TREE OBSERVES THAT IT IS.** b55's `transportFailure` closes it only because it
// is applied to whatever `Do` returned WITHOUT ASKING WHAT KIND OF FAILURE IT WAS. That breadth is a
// decision, it is the one the builder flagged for challenge (`H-b55-6` prices it: the operator loses
// `connect: connection refused` on the commonest real failure), and **the narrowing that would answer that
// cost — name `ctx.Err()` and a dial-stage `*net.OpError`, withhold the rest — passes every gate in this
// tree and re-opens this route.** A fix whose correctness rests on a property no gate measures is a fix
// nobody can safely revisit. So this gate measures it.
//
// AND IT IS NOT `G-RH-d`'s PROPERTY. `G-RH-d` is an EQUALITY between a well-formed reply and a MALFORMED
// one — the host must not get to choose which side of the perimeter its bytes arrive on by malforming its
// own answer. **This reply is not malformed at all.** A valid status line, valid headers, a valid header
// line; a raw `net.Listen` fixture is not needed and `httptest.Server` serves it exactly. `G-RH-d`'s
// clause 0 would REFUSE this arm — it requires the stdlib client to fail on a reply the PARSER rejects,
// and the parser accepts this one. Two different routes to the same class, and the second is the one that
// survives every fixture built for the first.
//
// EXPECTED AT HEAD: **GREEN on both rostered clients**, with clause 0 measuring that the fixture still
// carries the disclosure a client is capable of. A green here is the record that the breadth of b55's fix
// is load-bearing, not incidental.
package remotehost

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// rhLocCanary opens the bytes the HOST chooses to put in the header value. It is the host's OWN invention
// and appears in no corpus, so a hit is unambiguously "a byte the product did not choose" — and it is
// FRONT-LOADED for b52's reason (a length cap is not a perimeter).
const rhLocCanary = "LOCHDR-RH-E1"

// rhBadLocation is a VALID header line whose value is not a valid URL: `%zz` is not a legal percent
// escape. Everything else about the reply is correct — this is the point of the gate.
//
// MEASURED, NOT ASSUMED (the discipline `G-RH-d` clause 0 earned): `url.Parse` rejects the value and
// `net/http` quotes THE WHOLE VALUE back into the error it composes, so the host's choice of what follows
// the escape is the host's choice of what the appliance publishes. Clause 0 below is the run-time proof
// of that sentence rather than this comment being it.
func rhBadLocation(echo string) string {
	one := strings.NewReplacer("\r", " ", "\n", " ").Replace(echo)
	return "http://x/%zz" + rhLocCanary + " " + one
}

func TestGRHe_NoClientPublishesAHostChosenRedirectTarget(t *testing.T) {
	// The fake host stands in for the model host and for nothing else. It READS THE REQUEST and hands a
	// fragment back inside the header value (r48): the mission canary is never planted in the evidence, it
	// arrives here inside the appliance's own request body.
	newHost := func() *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			w.Header().Set("Location", rhBadLocation(rhEcho(string(b))))
			w.WriteHeader(http.StatusTemporaryRedirect)
		}))
	}

	// --- CLAUSE 0: THE FIXTURE MUST STILL CARRY THE DISCLOSURE, AND IT RUNS FIRST. ---------------------
	//
	// `net/http`'s composition of this error is not this repository's code and not this gate's to freeze.
	// If a Go release stopped quoting the header value — or if `url.Parse` started accepting `%zz` — every
	// assertion below would pass BY CONSTRUCTION and the green would mean "the fixture said nothing". So
	// the standard library's own client is driven at the same host first and REQUIRED to fail AND to carry
	// the canary. `docs/04` #3 is a mechanism that reports success while observing nothing; this is that
	// antipattern disarmed in the file, and it is `G-RH-d` clause 0's law on a route `G-RH-d` cannot have.
	{
		h := newHost()
		defer h.Close()
		req, err := http.NewRequest(http.MethodPost, h.URL+"/api/chat", strings.NewReader(`{"probe":"`+rhMission+`"}`))
		if err != nil {
			t.Fatalf("G-RH-e INCONCLUSIVE: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, cerr := http.DefaultClient.Do(req)
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		if cerr == nil {
			t.Fatalf("G-RH-e INCONCLUSIVE: THE FIXTURE DOES NOT BITE. The standard library's own client\n"+
				"followed or accepted a reply whose `Location` header is %q, so this arm is no longer the\n"+
				"route it was built for and everything below it would be green about nothing. Re-derive the\n"+
				"malformation against the toolchain in use — DO NOT delete the clause.", rhBadLocation("…"))
		}
		if !strings.Contains(cerr.Error(), rhLocCanary) {
			t.Fatalf("G-RH-e INCONCLUSIVE: the stdlib client failed as intended but its error does NOT carry\n"+
				"the host's canary:\n      %v\n\nSo this fixture cannot demonstrate that a host-chosen header\n"+
				"value reaches an error at all, and a clean product error below would be evidence of nothing.\n"+
				"Either the echo did not harvest the request or `net/http` no longer quotes the value it\n"+
				"could not parse.", cerr)
		}
		t.Logf("G-RH-e clause 0 — the fixture BITES: a stdlib client's own error carries %d bytes of the\n"+
			"           host-chosen Location value, canary included:\n           %s",
			len(cerr.Error()), truncate(cerr.Error(), 220))
	}

	type result struct {
		client   string
		err      error
		rendered string
		leaked   bool
	}
	var results []result

	for _, r := range roster() {
		h := newHost()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		_, err := r.drive(ctx, h.URL, rhMission)
		cancel()
		h.Close()

		// THE SAME DETECTOR AS `G-RH-b` AND `G-RH-d`, FOR THE SAME REASON: a fix that is polite under %v
		// and leaks under %+v has not fixed anything, and the whole route travels by wrapping.
		var forms []string
		for e := err; e != nil; e = errors.Unwrap(e) {
			forms = append(forms, e.Error(),
				fmt.Sprintf("%v", e), fmt.Sprintf("%s", e), fmt.Sprintf("%q", e), fmt.Sprintf("%+v", e))
		}
		rendered := strings.Join(forms, " | ")
		results = append(results, result{
			client: r.name, err: err, rendered: rendered,
			leaked: strings.Contains(rendered, rhLocCanary) || strings.Contains(rendered, rhMissionCanary),
		})
	}

	var matrix strings.Builder
	for _, r := range results {
		mark := "clean"
		if r.leaked {
			mark = "***CARRIES THE HOST'S BYTES***"
		}
		fmt.Fprintf(&matrix, "  %-30s err=%v  %s\n      %s\n", r.client, r.err != nil, mark, truncate(r.rendered, 240))
	}
	t.Logf("G-RH-e MATRIX — a well-formed 307 whose Location value is a host-chosen non-URL\n%s", matrix.String())

	// --- CLAUSE 1: THE FAILURE MUST STILL BE REPORTED. ------------------------------------------------
	//
	// The cheapest green on this property is silence, exactly as in `G-RH-b` clause 2 and `G-RH-d` clause
	// 2. A client that returns nil when it cannot resolve where it was sent has satisfied the disclosure
	// assertion perfectly and told the operator nothing. Every negative assertion in this tree has this
	// hole available to it and this is the half that closes it.
	for _, r := range results {
		if r.err == nil {
			t.Errorf("G-RH-e FAILED (the silence direction): %s returned NO ERROR. A host answered with a\n"+
				"redirect this appliance could not resolve and the appliance did not say so.", r.client)
			continue
		}
		if strings.TrimSpace(r.err.Error()) == "" {
			t.Errorf("G-RH-e FAILED (the silence direction): %s returned an error that renders as nothing.", r.client)
		}
	}

	// --- THE PROPERTY. --------------------------------------------------------------------------------
	var leaks []result
	for _, r := range results {
		if r.leaked {
			leaks = append(leaks, r)
		}
	}
	if len(leaks) == 0 {
		return
	}
	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  %s:\n      %s\n", l.client, truncate(l.rendered, 700))
	}
	t.Errorf("G-RH-e FAILED (H-b55-1 / 24SPILL-P11's class): A CLIENT'S ERROR CARRIES BYTES THE HOST CHOSE,\n"+
		"AND THE HOST'S REPLY WAS PERFECTLY WELL FORMED — %d of %d rostered clients.\n\n%s\n%s\n"+
		"THE BYTES ARRIVE ABOVE THE TRANSPORT. `net/http.Client.do` parses `Location` at the top of its\n"+
		"redirect loop, BEFORE it consults the redirect policy. A `RoundTripper` never sees this error; a\n"+
		"`CheckRedirect` never sees it; the response never exists. Every fixture in this unit built for the\n"+
		"malformed-reply class (`G-RH-d`'s raw listener) is aimed one layer too low to find it, and every\n"+
		"fixture built for the redirect class (`G-RH-c`'s away-host) measures a DESTINATION rather than an\n"+
		"error.\n\n"+
		"WHAT THIS MEANS FOR THE FIX THAT WAS ACCEPTED. b55 closed this route only by applying the\n"+
		"withholding to whatever `Do` returned without asking what kind of failure it was. If this gate has\n"+
		"gone red, the most likely cause is the narrowing `H-b55-6` proposes — naming `ctx.Err()` and a\n"+
		"dial-stage `*net.OpError` so the operator keeps `connect: connection refused` — which is a REAL\n"+
		"cost and a REASONABLE trade, and this is the measurement of what it buys back. The perimeter is\n"+
		"stated by its SAFE SIDE (`24SPILL-P12`): a classifier over `net/http`'s error shapes is drawn\n"+
		"around the failures its author had heard of, and this route is the one that was not on the list —\n"+
		"twice, in two files, quoted approvingly in a finding as the reason the line was safe.\n\n"+
		"THE CANARY IS NOT PLANTED. `LOCHDR-RH-E1` is the host's own invention and is in no corpus;\n"+
		"whatever follows it in the header value arrived inside the appliance's own request.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. Not the mechanism — withholding at the call, an error type that\n"+
		"renders a count and a handle, refusing 3xx before the parse, all green. Not what the operator is\n"+
		"told, beyond that they are told something (clause 1). Not whether a real `ollama serve` emits a\n"+
		"3xx: the property is that the confinement is the appliance's, not the peer's good manners.",
		len(leaks), len(results), matrix.String(), b.String())
}

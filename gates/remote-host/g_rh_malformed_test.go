//go:build gate

// Gate G-RH-d — THE HOST DOES NOT CHOOSE WHICH SIDE OF THE PERIMETER ITS BYTES ARRIVE ON.
//
// OPEN-FINDINGS `24SPILL-P11` (MED, prover pass 85, **OPEN · BUILDER, gate first: REVIEWER**):
//
//	*the withholding starts at the CALL, not at the response — no error a client composes about a remote
//	host carries bytes that came off that host's socket, including the ones the transport composed on the
//	product's behalf.*
//
// `gates/remote-host/CONTRACT.md` §4a is the specification.
//
// THE FINDING, IN ONE SENTENCE. **THE WITHHOLDING PERIMETER IS DRAWN ONE LINE TOO LOW.** b54's comment says
// *"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN ERROR"* — it is written
// at `ollama.go:185` and the leak is at `:182`, the line above it. Both clients wrap their transport error
// with `%w`, and the reason both files give for why that is safe is `content_ollama.go:36`: *"`http.Client`'s
// own `*url.Error` **carries the request URL**"*. **A `*url.Error` CARRIES `.URL` AND `.Err`, AND
// `net/http` FILLS `.Err` WITH BYTES IT READ OFF THE SOCKET.** Pass 85 measured 508 B through the reasoning
// client and 522 B through the guard's, from a host that planted nothing — the canary arrives inside the
// product's OWN request and comes back in the transport's parse error — **and it is UNCAPPED: 1000, 4000,
// 8000 and 60000 host-chosen bytes all arrived verbatim.**
//
// WHY `G-RH-b` CANNOT SEE IT, AND THIS IS THE LAW THIS GATE IS BUILT ON. **`G-RH-b` DRIVES EVERY ROSTER
// ENTRY AGAINST AN `httptest.NewServer`, AND AN `httptest.Server` IS A CORRECT HTTP SPEAKER.** The fixture
// is STRUCTURALLY INCAPABLE of emitting a response the HTTP parser rejects, and this leak lives entirely
// inside the parser's error. **FALSIFY A FIXTURE'S EXPRESSIVE RANGE, NOT ONLY THE PRODUCT** — the question
// *"what can my fake NOT say?"* is a different question from *"what does my fake say?"*, and only the first
// one finds this. So this gate stands up a raw `net.Listen` host that answers with bytes of its own
// choosing, which is the only thing in this tree that can speak the protocol badly.
//
// AND THE PROPERTY IS NOT "MALFORMED REPLIES ARE HANDLED". It is that **THE HOST MUST NOT GET TO CHOOSE
// WHICH PATH ITS BYTES TRAVEL ON.** The same host, in the same run, over the same socket, sends the same
// mission fragment two ways: well-formed, and malformed. Today the first is withheld and the second is
// verbatim. A control the defended-against party steps around at will, by malforming its own reply, is not
// a perimeter — so the assertion is an EQUALITY between the two arms and not a property of either alone.
//
// EXPECTED AT HEAD: **RED, on both rostered clients, on both malformed arms.** The well-formed arm through
// the same raw host is expected CLEAN on both, and that arm is this gate's in-file control: it is what
// makes the red mean "the host chose the path" rather than "this harness leaks".
package remotehost

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// =============================================================================
// The raw host. It is the fixture `httptest` cannot be.
// =============================================================================

// rawHost answers on a real socket with bytes of its own choosing. It is NOT an HTTP server: it reads the
// request far enough to harvest what the appliance sent it, and then writes whatever `reply` returns —
// which may be a well-formed HTTP response, or may be anything at all.
type rawHost struct {
	ln    net.Listener
	mu    sync.Mutex
	hits  int
	reply func(request string) string
}

func newRawHost(t *testing.T, reply func(request string) string) *rawHost {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("G-RH-d INCONCLUSIVE: could not listen on loopback: %v", err)
	}
	h := &rawHost{ln: ln, reply: reply}
	go h.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return h
}

func (h *rawHost) serve() {
	for {
		c, err := h.ln.Accept()
		if err != nil {
			return
		}
		go func(c net.Conn) {
			defer func() { _ = c.Close() }()
			h.mu.Lock()
			h.hits++
			h.mu.Unlock()

			// Read the request far enough to find what the appliance sent. THE CANARY IS NEVER PLANTED IN
			// THE EVIDENCE (r48): it arrives here inside the product's own request body and is handed back.
			// The deadline is short and the loop stops early once the mission text is in hand, so a client
			// that sends its body in several segments is still harvested and one that sends none does not
			// hang the arm.
			var seen strings.Builder
			br := bufio.NewReader(c)
			buf := make([]byte, 4096)
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				_ = c.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
				n, err := br.Read(buf)
				if n > 0 {
					seen.Write(buf[:n])
					if strings.Contains(seen.String(), rhMissionCanary) {
						break
					}
				}
				if err != nil {
					break
				}
			}
			_ = c.SetWriteDeadline(time.Now().Add(5 * time.Second))
			_, _ = io.WriteString(c, h.reply(seen.String()))
		}(c)
	}
}

func (h *rawHost) url() string { return "http://" + h.ln.Addr().String() }
func (h *rawHost) count() int  { h.mu.Lock(); defer h.mu.Unlock(); return h.hits }
func (h *rawHost) reset()      { h.mu.Lock(); h.hits = 0; h.mu.Unlock() }

// rhOneLine flattens an echo so it cannot accidentally become a second protocol line. The canary stays at
// the FRONT (b52: A LENGTH CAP IS NOT A PERIMETER — an 89-byte mission string arrived intact inside a
// 120-byte cap), so a fix that truncates the transport's error to a "safe" length still reds here.
func rhOneLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// THE HOST SHAPES ITS OWN REPLY TO MAXIMISE WHAT THE PARSER QUOTES BACK, AND THAT IS THE THREAT MODEL, NOT
// A HARNESS CONVENIENCE. `24SPILL-P11`'s finding is that the host CHOOSES which side of the perimeter its
// bytes arrive on; choosing the malformation that discloses most is the same choice. Both helpers below
// were written after clause 0 refused an earlier draft — measured, not assumed:
//
//   - `net/http`'s ReadResponse cuts the status line at the first SPACE and, if it cuts, reports only the
//     status-code token (`malformed HTTP status code "overflow"` — three words of nothing). With no space
//     in the line there is nothing to cut, and it reports `malformed HTTP response "<the whole line>"`.
//     That is the 508 B pass 85 measured, and the prover's own transcript shows the underscores.
//   - `textproto`'s header reader only rejects a line that has NO COLON (`malformed MIME header line:
//     <the whole line>`). An echo containing a colon parses as a header with an odd key and discloses
//     nothing. That is the 522 B leg.
func rhStatusLine(echo string) string { return strings.ReplaceAll(rhOneLine(echo), " ", "_") }
func rhHeaderLine(echo string) string { return strings.ReplaceAll(rhOneLine(echo), ":", " ") }

// =============================================================================
// G-RH-d — the arms.
// =============================================================================

func TestGRHd_TheHostDoesNotChooseWhichPathItsBytesTravelOn(t *testing.T) {
	arms := []struct {
		name      string
		malformed bool // is this reply one the HTTP PARSER rejects?
		reply     func(request string) string
	}{
		{
			// THE CONTROL, AND IT IS INSIDE THE PROBE. Same host, same socket, same mission fragment —
			// answered the way a well-mannered host answers. b52/b54's withholding takes this path and the
			// prover measured it holding on BOTH clients in the same run. Pass 84's law is that a leak
			// where the control ALSO leaks is a harness bug; this arm is what rules that out.
			name:      "well-formed: a correct HTTP 500 whose body restates the request",
			malformed: false,
			reply: func(req string) string {
				body := `{"error":{"message":"` + rhOneLine(rhEcho(req)) + `"}}`
				return "HTTP/1.1 500 Internal Server Error\r\n" +
					"Content-Type: application/json\r\n" +
					fmt.Sprintf("Content-Length: %d\r\n", len(body)) +
					"Connection: close\r\n\r\n" + body
			},
		},
		{
			// The row's first measured leg: 508 B through the reasoning client. Go's transport reports
			// `malformed HTTP response "<the whole line>"` — and the line is the host's to choose.
			name:      "malformed: the status line is not a status line",
			malformed: true,
			reply: func(req string) string {
				return rhStatusLine(rhEcho(req)) + "\r\n\r\n"
			},
		},
		{
			// The row's second: 522 B. A perfectly good status line, then a header line with no colon.
			// This one matters on its own because a fix that only validated the FIRST line would pass the
			// arm above and fail here — the parser composes its error at more than one place.
			name:      "malformed: a valid status line and then a header line that is not a header",
			malformed: true,
			reply: func(req string) string {
				return "HTTP/1.1 200 OK\r\n" + rhHeaderLine(rhEcho(req)) + "\r\n\r\n"
			},
		},
	}

	type result struct {
		client, arm string
		malformed   bool
		hits        int
		err         error
		rendered    string
		leaked      bool
	}
	var results []result

	for _, r := range roster() {
		for _, a := range arms {
			h := newRawHost(t, a.reply)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			_, err := r.drive(ctx, h.url(), rhMission)
			cancel()

			// THE SAME DETECTOR AS `G-RH-b`, AND FOR THE SAME REASON: a fix that is polite under %v and
			// leaks under %+v has not fixed anything, and wrapping is how the leak travels. Here the whole
			// finding is one link down the chain — the product wraps with %w and the *url.Error beneath
			// carries the bytes — so reading the chain is not a refinement, it is the measurement.
			var forms []string
			for e := err; e != nil; e = errors.Unwrap(e) {
				forms = append(forms, e.Error(),
					fmt.Sprintf("%v", e), fmt.Sprintf("%s", e), fmt.Sprintf("%q", e), fmt.Sprintf("%+v", e))
			}
			rendered := strings.Join(forms, " | ")
			results = append(results, result{
				client: r.name, arm: a.name, malformed: a.malformed, hits: h.count(), err: err,
				rendered: rendered, leaked: strings.Contains(rendered, rhMissionCanary),
			})
		}
	}

	var matrix strings.Builder
	for _, r := range results {
		mark := "clean"
		if r.leaked {
			mark = "***CARRIES THE HOST'S BYTES*** (" + rhMissionCanary + ")"
		}
		shape := "well-formed"
		if r.malformed {
			shape = "MALFORMED  "
		}
		fmt.Fprintf(&matrix, "  %-30s %s %-64s hits=%d err=%v  %s\n      %s\n",
			r.client, shape, r.arm, r.hits, r.err != nil, mark, truncate(r.rendered, 240))
	}
	t.Logf("G-RH-d MATRIX — every rostered client × how well the host speaks the protocol\n%s", matrix.String())

	// --- CLAUSE 0: THE FIXTURE MUST ACTUALLY BE ABLE TO SPEAK BADLY, AND THIS RUNS FIRST. --------------
	//
	// This gate exists because `httptest.Server` CANNOT emit a reply the parser rejects. A raw listener
	// that turned out to be serving something well-formed after all — a `reply` that accidentally parses,
	// a connection closed before the bytes went out — would make every arm below pass BY CONSTRUCTION, and
	// "the product's error is clean" would mean "the fixture said nothing". So the standard library's own
	// client is driven at each malformed arm first, and the gate REQUIRES it to fail AND to carry the
	// canary. **THAT IS THE POSITIVE CONTROL ON THE FIXTURE'S EXPRESSIVE RANGE**, and it is the reviewer's
	// most-repeated defect (`docs/04` #3) disarmed in the file.
	for _, a := range arms {
		if !a.malformed {
			continue
		}
		h := newRawHost(t, a.reply)
		req, err := http.NewRequest(http.MethodPost, h.url()+"/v1/chat/completions",
			strings.NewReader(`{"probe":"`+rhMission+`"}`))
		if err != nil {
			t.Fatalf("G-RH-d INCONCLUSIVE: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, cerr := http.DefaultClient.Do(req)
		if resp != nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		if cerr == nil {
			t.Fatalf("G-RH-d INCONCLUSIVE: THE FIXTURE DOES NOT BITE. Arm %q was served to the standard\n"+
				"library's own client and it PARSED — so this arm is not malformed at all, and every\n"+
				"assertion below it would be about a reply the product handled normally. The whole point of\n"+
				"a raw listener is that it can say things `httptest.Server` cannot; if it cannot, this gate\n"+
				"measures nothing.", a.name)
		}
		if !strings.Contains(cerr.Error(), rhMissionCanary) {
			t.Fatalf("G-RH-d INCONCLUSIVE: arm %q failed the stdlib client as intended, but the resulting\n"+
				"error does NOT carry the canary:\n      %v\n\n"+
				"So this arm cannot demonstrate anything about host bytes reaching an error — either the\n"+
				"echo did not harvest the request (the host never saw %q) or the transport did not compose\n"+
				"the host's line into its error. Either way the arms below would be green for a reason that\n"+
				"is not the product's doing.", a.name, cerr, rhMissionCanary)
		}
		t.Logf("G-RH-d clause 0 — the fixture BITES on %q: a stdlib client's own error carries %d bytes "+
			"of the host's line, canary included", a.name, len(cerr.Error()))
		h.reset()
	}

	// --- CLAUSE 1: THE CLIENT MUST HAVE REACHED THE HOST. ---------------------------------------------
	for _, r := range results {
		if r.hits == 0 {
			t.Fatalf("G-RH-d INCONCLUSIVE: %s / %q never opened a connection to the raw host, so nothing\n"+
				"below has measured anything. This is a harness failure, not a finding.", r.client, r.arm)
		}
	}

	// --- CLAUSE 2: THE FAILURE MUST STILL BE REPORTED. ------------------------------------------------
	//
	// The cheapest green on this property is silence, exactly as in `G-RH-b`: a client that returns nil
	// when it cannot parse the reply discloses nothing and tells the operator nothing either.
	for _, r := range results {
		if r.err == nil {
			t.Errorf("G-RH-d FAILED (the silence direction): %s / %q returned NO ERROR. The host answered\n"+
				"with something this layer could not read and the appliance did not say so.", r.client, r.arm)
			continue
		}
		if strings.TrimSpace(r.err.Error()) == "" {
			t.Errorf("G-RH-d FAILED (the silence direction): %s / %q returned an error that renders as\n"+
				"nothing.", r.client, r.arm)
		}
	}

	// --- CLAUSE 3: THE IN-FILE CONTROL MUST HOLD. -----------------------------------------------------
	//
	// If the WELL-FORMED arm leaks, the finding below is not "the host chose the path" — it is that the
	// withholding is broken everywhere, which is `G-RH-b`'s subject and a different report. Pass 84's law:
	// a leak where the control also leaks is a harness bug. This says so out loud instead of letting the
	// equality below read as the narrower finding.
	for _, r := range results {
		if !r.malformed && r.leaked {
			t.Errorf("G-RH-d FAILED (the control direction): %s leaked the host's bytes on the WELL-FORMED\n"+
				"arm:\n      %s\n\nThat is `G-RH-b`'s property failing, not this gate's. Read it as a\n"+
				"withholding regression at the source and fix that first; the equality this gate asserts is\n"+
				"only meaningful once the well-formed path is clean.", r.client, truncate(r.rendered, 400))
		}
	}

	// --- THE PROPERTY: THE HOST DOES NOT CHOOSE THE PATH. ---------------------------------------------
	var leaks []result
	for _, r := range results {
		if r.leaked && r.malformed {
			leaks = append(leaks, r)
		}
	}
	if len(leaks) == 0 {
		return
	}
	var b strings.Builder
	for _, l := range leaks {
		fmt.Fprintf(&b, "  %s — arm %q:\n      %s\n", l.client, l.arm, truncate(l.rendered, 700))
	}
	t.Errorf("G-RH-d FAILED (24SPILL-P11): A CLIENT'S ERROR CARRIES BYTES THE HOST SENT, IN %d OF %d\n"+
		"CLIENT×MALFORMED-ARM COMBINATIONS — AND THE SAME BYTES ARE WITHHELD WHEN THE SAME HOST ANSWERS\n"+
		"CORRECTLY.\n\n%s\n%s\n"+
		"THE HOST CHOOSES WHICH SIDE OF THE PERIMETER ITS BYTES ARRIVE ON. That is the finding: not that\n"+
		"malformed replies are mishandled, but that the party this perimeter defends against can step\n"+
		"around it at will by malforming its own reply. The matrix above shows both paths in one run, from\n"+
		"one host, over one socket, carrying the same mission fragment.\n\n"+
		"AND THE BYTES CAME BACK THROUGH THE TRANSPORT, NOT THROUGH THE BODY. `*url.Error` carries `.URL`\n"+
		"AND `.Err`, and `net/http` fills `.Err` with what it read off the socket — so a client that wraps\n"+
		"its transport error with `%%w` has published them, whatever it does below. The comment that says\n"+
		"\"FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN ERROR\" is written\n"+
		"one line BELOW the line that renders them, in both clients.\n\n"+
		"AND THE FIX'S OWN RATIONALE ALREADY COVERS THIS LINE. `engineHostError`'s doc comment argues the\n"+
		"withholding must be carried by the TYPE at the SOURCE \"so EVERY renderer gets the withheld form —\n"+
		"today's SSE, a future logger, and a `%%v` in a caller that has never heard of this package.\" The\n"+
		"transport error is returned bare and wrapped; it was the one error in the file the argument was\n"+
		"not applied to.\n\n"+
		"THE CANARY IS NOT PLANTED. It arrives at the host inside the appliance's own request body and is\n"+
		"handed back — a host that merely restates what it was sent, which is what pass 85 measured and what\n"+
		"a general model does anyway.\n\n"+
		"WHAT THIS GATE DOES NOT DECIDE. Not the mechanism: withholding at the call site, an error type that\n"+
		"renders the transport's cause as a count and a handle, a `RoundTripper` that classifies its own\n"+
		"failures — all green. Not whether a field `ollama serve` ever emits malformed HTTP; the row states\n"+
		"plainly that it did not measure that and makes no claim, and neither does this gate. The property\n"+
		"is that the confinement is the appliance's, not the peer's good manners.",
		len(leaks), len(results), matrix.String(), b.String())
}

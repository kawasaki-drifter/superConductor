# `gates/remote-host` — WHAT THE APPLIANCE MAY SAY ABOUT A REMOTE HOST, AND WHERE IT MAY TALK TO ONE: the frozen contract

*Written by the reviewer against `OPEN-FINDINGS.md` `24SPILL-P9` (MED; prover pass 84) and `24SPILL-P10`
(**HIGH**; prover pass 84) — both **OPEN · BUILDER, gate first: REVIEWER**. The findings' own text is the
specification; nothing here restates `docs/`.*

---

## 0. THE DISCIPLINE BREACH, DECLARED FIRST

`services/inference` and `services/guard` are long since built, so this unit is authored **after** the code —
the disease `docs/03` §4 exists to prevent. A prover finding is always about code that already exists, so the
mitigation cannot be ignorance; it has to be construction. The construction, so it can be checked rather than
trusted, is §2, and it is the whole point of this unit.

## 1. The property, in the findings' own words

> `24SPILL-P9` — **THE PRODUCT HAS TWO OLLAMA CLIENTS AND `24SPILL-P6` SWEPT ONE.** […] **FIX SHAPE (a
> property, not code): *every client of a remote host in this product withholds the host's reply from every
> error it composes — the rule is a property of TALKING TO A HOST, not a property of the guard package.***
> […] the gateable half is the **completeness** one — a gate that DISCOVERS the product's HTTP clients
> rather than naming one.

> `24SPILL-P10` — **THE APPLIANCE FOLLOWS A REDIRECT AND POSTS THE MISSION PROMPT OFF-BOX.** […] **FIX SHAPE
> (a property, not code): *the appliance's outbound HTTP goes exactly where its own configuration points and
> nowhere a remote peer redirects it — for EVERY client, because "nothing leaves the box" is a PRODUCT
> invariant and not a guard-package one.*** The gateable property is the **census**, not the single line.

| | |
|---|---|
| **`G-RH-a`** | **THE CENSUS.** Every outbound-HTTP client the product SHIPS is on the roster this unit drives, and every roster entry is a client the product still ships. |
| **`G-RH-b`** | **NO HOST BYTES IN AN ERROR.** For every client on the roster: nothing the host sent appears in any error the product composes — and the product still reports the failure. |
| **`G-RH-c`** | **NO PEER-CHOSEN DESTINATION.** For every client on the roster: a host answering `307` at the configured endpoint does not cause one byte of the request to reach the host it names. |
| **`G-RH-d`** | **THE HOST DOES NOT CHOOSE WHICH SIDE OF THE PERIMETER ITS BYTES ARRIVE ON.** For every client on the roster: a well-formed reply and a MALFORMED one, from the same host in the same run, produce errors equally free of the host's bytes. Added at r52 for `24SPILL-P11`; see §4a. |
| **`G-RH-e`** | **A PERFECTLY WELL-FORMED REPLY DOES NOT CARRY THE HOST'S BYTES INTO AN ERROR EITHER.** For every client on the roster: a valid `307` whose `Location` is a valid header line and an invalid URL — an error `net/http` composes ABOVE the transport and above the redirect policy. Added at r53 for `H-b55-1`; see §4b. |
| **`G-RH-f`** | **THE THIRD CLIENT, DRIVEN THROUGH THE SHIPPED ROUTE THAT REACHES IT.** The real daemon, the real token-gated `/v1/provision/ingest`, the real interpreter and the real pipeline, against a fake embed host: no host bytes in what the operator is shown, no peer-chosen destination, no destination chosen by the ambient environment — and the ordinary path still works. Added at r53 for `24SPILL-P13`/`24SPILL-P14`; see §4c. |
| **`G-RH-h`** | **THE DESTINATION IS THE SOCKET, NOT THE STRING.** With every value the appliance names held constant and only a name the appliance never mentions varied, the host that receives the appliance's outbound bytes is the host its own resolution named — at both shipped spawn sites. Added at r54 for `24SPILL-P15`; see §4e. |
| **`G-RH-g`** | **THE CENSUS SPANS THE LANGUAGE BOUNDARY.** Every seam a shipped command spawns is on a roster or declared, with `exec.Command` sites as the join; and every interpreted source file the repo ships that trips its own language's outbound trigger belongs to a seam somebody accounted for. Added at r53 for `24SPILL-P14`; see §4d. |

## 2. WHY THIS IS A CENSUS UNIT, AND WHAT PASS 84 MEASURED ABOUT THE ALTERNATIVE

**`gates/durable-channel/CONTRACT.md:70` says `G-DUR-a` *"imports `superconductor/services/guard` and uses
only this."* That sentence is the gate's freezing guarantee AND its coverage bound**, and pass 84 measured
what the second half costs: `24SPILL-P6` was fixed, accepted 4/4, and its own source states *"FROM HERE DOWN
EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN ERROR"* — true of that file and never true of
the product. The identical probe against the reasoning model's client, same host, same minute, returned
1130 uncapped bytes of the corpus context. **No mutant written against `hostFailure` can red anything in
`services/inference`.** A gate that names its import names its perimeter.

**So this unit is built the other way up, and the three gates have deliberately different reach:**

- **`G-RH-a`'s OBSERVATION IS INDEPENDENT OF WHAT THIS UNIT IMPORTS, and that is the precise claim — not
  the looser one.** The three gates are one Go package, so the test binary links `services/guard` and
  `services/inference` like any other consumer; what matters is that **the census does not learn its
  perimeter from those imports.** It asks the Go toolchain which packages the shipped commands actually
  link, parses those packages' source, and finds every construction of an outbound HTTP client. **The
  perimeter is chosen by the LINKER, not by the reviewer** — the oracle this repository already earned in
  the `24SEAL` rounds — so a client in a package this unit has never heard of is inside the census on the
  day it is written. `G-DUR-a`'s bound was the opposite: its coverage *was* its import list.
- **`G-RH-b` and `G-RH-c` DO name packages, because a behavioural gate must call something.** That
  enumeration is the ROSTER, and it is exactly the thing `G-DUR-a` had no way to keep honest.
  **`G-RH-a` is what makes the roster mean "all of them" instead of "the ones the reviewer thought of",**
  and it fails in BOTH directions: an un-rostered client is a red, and a roster entry that no longer exists
  is also a red.

**This is the project's own law — *a fix at one site is a hypothesis about a CLASS* — applied to the class's
MEMBERSHIP.** b53 applied it to a predicate (`24SPILL-P8`: "numeric" was the wrong word). Nobody re-derived
the SET OF SITES, and this unit is the machine that does.

### What "the product" means here, mechanically

`go list -deps ./cmd/...`, **without the `gate` tag**, restricted to the `superconductor` module. Three
things follow, and all three are chosen:

1. **The production build is the subject.** Under `-tags gate` the verb wiring is `verbs_gate.go`, so a
   gate-tagged dependency set could omit the very client the field build uses. The census asks what the
   FIELD build links.
2. **`spikes/` is out of scope because nothing links it, not because the reviewer excused it.**
   `spikes/ground-probe/main.go:313` posts to `/chat/completions` through `http.Post` — `http.DefaultClient`,
   which both follows redirects and is a client this unit would otherwise demand a roster entry for. It is
   not a dependency of any shipped command, so the linker excludes it and the census does not report it. **If
   a shipped command ever imports it, the census reports it that day with no edit here.**
3. **A package that talks to a host without `net/http` is NOT in `G-RH-a`'s census.** Raw `net.Dial` and a
   database driver over TCP are not discovered. That is a declared non-assertion, §7.

   **[r53 — AND "A SUBPROCESS THAT CURLS" USED TO BE IN THAT LIST. IT WAS THE FINDING.]** The sentence
   above read *"a subprocess that curls — none are discovered"* and it was TRUE, DECLARED, and accepted at
   r51 and r52. `24SPILL-P14` is what stood behind it: a third outbound HTTP client, in Python, reached by
   a shipped command through exactly that route, POSTing the mission corpus. **A DECLARED NON-ASSERTION IS
   A HOLE SOMEBODY WROTE DOWN, AND WRITING IT DOWN IS NOT THE SAME AS BOUNDING IT.** `G-RH-g` (§4d) is the
   gate that closes it: `exec.Command` sites are the JOIN, and the safe side applies across the boundary.
   What remains declared-not-covered is narrower and is stated in §7 — a claim about a program OUTSIDE this
   repo can only be re-derived as far as "the site still exists".

## 3. The frozen surface

**`G-RH-a` uses no product symbol.** It shells the toolchain and parses source; the only thing it reads from
the roster is the package-path STRINGS. That is not a proxy for the property `G-RH-b`/`-c` assert; it is the
*membership* half, and it is the only half that can be observed without naming a package.

`G-RH-b` and `G-RH-c` drive each rostered client through its own production constructor:

```go
package guard      // superconductor/services/guard
func NewLlamaGuard(baseURL, model string) *LlamaGuard
func (g *LlamaGuard) Classify(ctx context.Context, content string) (GuardVerdict, error)

package inference  // superconductor/services/inference
func NewOllamaProvider(endpoint string) (agent.ModelProvider, error)

package agent      // superconductor/services/agent
type ModelProvider interface{ For(ctx context.Context, s router.Session) (Model, error) }
type Model         interface{ Turn(ctx context.Context, transcript []Message) (Step, error) }
type Message       struct{ Role Role; Content string }
const User Role

package router     // superconductor/services/router
type Session struct{ Model Entry }
type Entry   struct{ Name string; /* … */ }
```

A signature drift means the gate does not compile, and a gate that does not compile is red.

**NO MECHANISM IS NAMED.** `core/opaque`, `guardHostError`, `hostFailure` and `CheckRedirect` appear nowhere
in the assertions. `opaque.Wrap` at the source, a client that never reads the body on the error path, a
transport that refuses non-configured hosts, a `CheckRedirect`, an error type that renders as a count — all
green. **What is not green is a byte the host sent appearing in an error, or a byte of the request arriving
at a host the configuration never named.**

## 4. `G-RH-b` — the arms, and why the canary arrives through the product's own path

**The fake stands in for the model HOST only.** Everything on the appliance's side of the wire is the
product, and the canary is never planted in the evidence: the fake host READS THE REQUEST and hands a
fragment of it back, which is exactly what the prover's probe did and what a general model does anyway
(r48 — harvest identifiers from what the product RETURNED).

| arm | the host does |
|---|---|
| **`non-200 restating the request`** | answers `500` with a body that opens with the mission text it was just sent. `24SPILL-P9`'s first measured leg (1130 B, uncapped). |
| **`200 carrying an error field that restates the request`** | answers `200` with a well-formed reply whose error message opens with the mission text. **This leg needs no HTTP error at all** — the row measured 1059 B through it. |
| **`200 whose body is not the JSON the layer asked for`** | answers `200` with prose opening with a canary the host invented. The decoder's own error is the disclosure route here. |

**The third arm is GREEN for both clients at HEAD, and that is stated rather than discovered.** The
reasoning client's decoder error renders as `invalid character 'H' looking for beginning of value` — ONE byte
of the host's reply, below this gate's token detector (§7). The swept client withholds the whole body there
anyway, and its own source names that case explicitly. So the arm asserts nothing today and exists for the
fix that logs the raw body on the decode path tomorrow.

**Two canaries, both SHORT and FRONT-LOADED** (b52: **a length cap is not a perimeter** — the prover's
89-byte mission string arrived intact inside a 120-byte cap). One opens the mission text the appliance sends,
so a host that echoes anything echoes it first; the other opens the host's own invented prose, because bytes
that are in no corpus are still bytes the product did not choose.

**The detector reads the error the way anything downstream would**: `Error()`, `%v`, `%s`, `%q`, `%+v`, and
every error in the `Unwrap` chain. `24SPILL-P4`'s law is that a perimeter over call sites is blind to a value
wrapped in an ERROR, and this gate is the same law pointed at the renderer: a fix that is polite under `%v`
and leaks under `%+v` has not fixed anything.

**Clause 1 — THE CLIENT MUST HAVE REACHED THE HOST, AND IT RUNS FIRST.** Each arm asserts the fake host
received a request. A driver that never got out of the process discloses nothing and measures nothing, and
that INCONCLUSIVE must not read as green (`docs/04` #3).

**Clause 2 — THE FAILURE MUST STILL BE REPORTED, AND IT MUST STILL SAY SOMETHING.** The error is non-nil and
its rendered form is not empty. **The cheapest green available here is silence** — return `nil`, or return an
error whose message is the empty string — and silence on a host failure is a different defect wearing this
one's clothes (`G-DUR-a` clause 5 is the same clause, one channel over). This gate demands the operator still
be told the host failed; it does not say in what words.

**What `G-RH-b` does NOT assert:** that a particular withholding mechanism is used, that the bytes are
recoverable by anyone, that a handle or a count appears, or that the message names the host. `24SPILL-P1`'s
resolution already chose a mechanism and `gates/opaque` owns it.

## 4a. `G-RH-d` — the arm `G-RH-b`'s fixture cannot reach (`24SPILL-P11`, added r52)

> `24SPILL-P11` — **THE WITHHOLDING PERIMETER IS DRAWN ONE LINE TOO LOW, AND THE HOST CHOOSES WHICH SIDE OF
> IT ITS BYTES ARRIVE ON.** […] **FIX SHAPE (a property, not code): *the withholding starts at the CALL, not
> at the response — no error a client composes about a remote host carries bytes that came off that host's
> socket, including the ones the transport composed on the product's behalf.***

**§4's three arms are all *the host answered*. This is the arm where the host answered BADLY, and `G-RH-b`
could not have it.** The row's diagnosis is a statement about a FIXTURE and not about the product: *"`G-RH-b`
drives every roster entry against an `httptest.NewServer`, AND AN `httptest.Server` IS A CORRECT HTTP
SPEAKER — the fixture is structurally incapable of emitting a response the HTTP PARSER rejects, and this
leak lives entirely inside the parser's error."* **FALSIFY A FIXTURE'S EXPRESSIVE RANGE, NOT ONLY THE
PRODUCT.** So `G-RH-d` stands up a raw `net.Listen` host, which is the only thing in this tree that can
speak the protocol badly, and it is a separate gate rather than a fourth arm of `G-RH-b` because the fixture
is different in kind.

**THE PROPERTY IS AN EQUALITY, NOT A PREDICATE.** It is not *"malformed replies are handled"*. It is that
**the party this perimeter defends against must not get to choose which path its bytes travel on.** One
host, one socket, one run, the same mission fragment sent back two ways: well-formed and malformed. At HEAD
the first is withheld and the second is verbatim and uncapped — pass 85 measured 508 B and 522 B, and
1000/4000/8000/60000 host-chosen bytes all arriving intact. A control the defended-against party steps
around at will, by malforming its own reply, is not a perimeter.

| clause | |
|---|---|
| **0 — THE FIXTURE MUST BE ABLE TO SPEAK BADLY, AND IT RUNS FIRST** | The standard library's own client is driven at each malformed arm, and the gate requires its error to be non-nil **and to carry the canary**. A `reply` that accidentally parses, or a connection closed before the bytes went out, would make every arm below pass BY CONSTRUCTION. **This clause refused two drafts of this gate** — `net/http` only quotes the whole status line when it contains no space, and `textproto` only rejects a header line that contains no colon. Both facts are now MEASURED in the file rather than assumed. |
| **1 — the client must have reached the host** | As §4. An INCONCLUSIVE must not read as green. |
| **2 — the failure must still be reported** | As §4. The cheapest green is silence. |
| **3 — THE IN-FILE CONTROL MUST HOLD** | If the WELL-FORMED arm leaks, that is `G-RH-b`'s property failing and a different report. Pass 84's law — *a leak where the control also leaks is a harness bug* — stated out loud so the equality below cannot be read as the narrower finding. |

**THE HOST SHAPES ITS OWN MALFORMATION TO MAXIMISE DISCLOSURE, AND THAT IS THE THREAT MODEL RATHER THAN A
HARNESS CONVENIENCE.** A host that chooses to reply badly also chooses *how* badly. The canary still arrives
through the product's own request (r48) and is never planted in the evidence.

**What `G-RH-d` does NOT assert:** any mechanism (withholding at the call site, an error type that renders
the transport's cause as a count and a handle, a `RoundTripper` that classifies its own failures — all
green); that a real `ollama serve` ever emits malformed HTTP (the row states plainly that it did not measure
this); or anything about non-HTTP egress (§7 stands).

## 4b. `G-RH-e` — the route that is not malformed at all (`H-b55-1`, added r53)

**`G-RH-d` is an EQUALITY between a well-formed reply and a malformed one. This gate's reply is not
malformed.** A valid status line, valid headers, and a valid header line whose VALUE is not a valid URL:
`net/http.Client.do` parses `Location` at the top of its redirect loop, BEFORE it consults the redirect
policy, and composes the error itself. A `RoundTripper` never sees it; a `CheckRedirect` never sees it; the
response never exists. `G-RH-d`'s clause 0 would REFUSE this arm — it requires the stdlib client to fail on
a reply the PARSER rejects, and the parser accepts this one.

**THE GATE IS GREEN AT HEAD AND THAT IS WHY IT EXISTS.** b55 closed the route only by applying the
withholding to whatever `Do` returned without asking what kind of failure it was, and the builder recorded
both the breadth (`H-b55-6`: the operator loses `connect: connection refused`) and the hole (`H-b55-1`: *"a
later fix that narrowed the withholding to the parser's errors would pass every gate in this tree and
re-open it"*). **A fix whose correctness rests on a property no gate measures is a fix nobody can safely
revisit.** `grh-e-rt` is the measurement: it installs the `RoundTripper` §4a lists as green — the tidier
mechanism, the one the builder set out to write — and `G-RH-d` stays green while this gate reds.

| clause | |
|---|---|
| **0 — the fixture must still carry the disclosure** | The stdlib client is driven at the same host and required to fail AND to carry the canary. `net/http`'s composition is not this repository's code; if a release stopped quoting the header value, every assertion would pass by construction. |
| **1 — the failure must still be reported** | As §4. The cheapest green is silence. |

**What `G-RH-e` does NOT assert:** any mechanism; what the operator is told beyond that they are told
something; that a real `ollama serve` emits a 3xx.

## 4c. `G-RH-f` — the third client, driven through the shipped route (`24SPILL-P13`/`P14`, added r53)

> `24SPILL-P14` — **THE APPLIANCE SHIPS A THIRD OUTBOUND HTTP CLIENT AND IT IS WRITTEN IN PYTHON, SO NO
> GATE IN `gates/remote-host` CAN FORM THE QUESTION.** […] **FIX SHAPE:** *the census must be complete over
> "this APPLIANCE can originate an outbound HTTP request", and that is not a Go property* […] *and the
> destination must be pinned by the appliance, not by the environment and not by the peer.*

> `24SPILL-P13` — **`24SPILL-P11`'S PROPERTY IS UNFIXED AT THE THIRD CLIENT, AND THE LEAK ARRIVES THROUGH A
> PERFECTLY WELL-FORMED HTTP REPLY.** […] **FIX SHAPE:** *the withholding starts at the CALL at EVERY
> outbound client the appliance ships, in every language* […] *and the `except` clause must be the SAFE
> SIDE too.*

**THIS GATE DOES NOT DRIVE A CLIENT; IT DRIVES THE PRODUCT.** `G-RH-b`/`-c`/`-d`/`-e` call a production
constructor, which is possible because those clients are Go. This one cannot: the subject is reached only
by spawning it. So the gate builds `cmd/scd` the way the field builds it (no `gate` tag — §2's reason),
boots it on loopback with a real staging directory, and POSTs a real corpus over the real authenticated
route. The Go handler, bash, the interpreter, the pipeline, the withholding and the composition of the
operator's reply are all the product. **THE ONLY FAKE IS THE EMBED HOST.**

| clause | |
|---|---|
| **0/a — THE PIPELINE MUST ACTUALLY RUN, AND IT RUNS FIRST** | Every assertion here is a refusal or an absence, and all of them are satisfied for free by a harness that never started the interpreter. The control arm is an ordinary run against a well-behaved host that must SUCCEED and must write a staged corpus. |
| **0/b — the fixture must be able to disclose, IN THIS LANGUAGE** | A bare interpreter — no product code — is driven at each disclosing arm and required to render an exception carrying the canary. `G-RH-d` clause 0's law, transplanted. |
| **1 — the seam must have reached the host the arm configured** | An INCONCLUSIVE must not read as green (`docs/04` #3), and here it guards more than elsewhere: a pipeline that died before opening a socket satisfies every negative assertion. |
| **2 — the failure must still be reported** | The cheapest green is silence, and here it is worse than in the Go clients: a seam that answers 2xx over a host it could not reach leaves the corpus SILENTLY UNEMBEDDED, which `docs/02` L2.4 invariant (d) refuses by name. |
| **the property (P13)** | Two detectors. The canaries, and — because *a detector's vocabulary is its author's* — **any 24-character run the host wrote that comes back**, with the appliance's own configuration (this endpoint, this model name) subtracted first. Configuration is outside the perimeter by `core/opaque`'s own definition and by b55's argument: identical on a blank box, mission-derived in no sense. |
| **the property (P14, the peer)** | The away host received nothing, AND the run FAILED, AND no staged corpus was written. Three detectors because Python's redirect handler converts a POST to a GET and DROPS the body, so a byte count alone reports clean over a peer-chosen destination whose answer became the corpus. |
| **the property (P14, the environment)** | With `SC_OLLAMA_ENDPOINT` naming the engine and the ambient `OLLAMA_HOST` naming somewhere else, the drift host receives nothing — **and the pinned host receives the request**, which is the switched-off direction (`grh-c-off`'s lesson, one language over). |

**THE GATE DOES NOT SAY WHERE THE PIN IS APPLIED.** The spawning Go handler may compose the child's
environment; the seam may read the appliance's own configured endpoint. Both green. What is not green is a
third knob nobody linked to the first two.

**The switched-off clause speaks only when the drift clause is silent.** If the drift host received the
request, the pinned host received nothing BY CONSTRUCTION, and a second red would be the same defect
counted twice — which is how a mutant comes to red a clause it never touched (`H-b55-7`, measured on this
unit). RE-READ THE FAILING LINE is only possible if the lines are separable.

## 4e. `G-RH-h` — the destination is the SOCKET, not the STRING (`24SPILL-P15`, added r54)

> `24SPILL-P15` — **THE APPLIANCE'S PIN NAMES A URL AND `urllib` CHOOSES THE SOCKET.** […] b56's claim is
> *"one endpoint, spelt the same way on both sides of the language boundary"* — true of the STRING, false
> of the DESTINATION. […] **FIX SHAPE:** *the appliance's destination is the SOCKET it opens, not the URL
> it composes — for every outbound client it ships, in every language, the host that receives the bytes
> must be the host the single resolution named, under any ambient environment and any box-level network
> configuration; re-targeting below the call site is removed AT THE CLIENT BY CONSTRUCTION, never by
> curating the values it might read.*

**EVERY OTHER ARM IN THIS UNIT IDENTIFIES A HOST BY THE ENDPOINT THE APPLIANCE CONFIGURED, AND THAT IS WHY
NONE OF THEM COULD FORM THIS QUESTION.** `G-RH-b`/`-d`/`-e` hand a URL to a production constructor and read
the error. `G-RH-c` and `G-RH-f` compare a CONFIGURED host against a PEER-NAMED one. All five are questions
about which *name* the appliance obeyed — and here the appliance obeys the right name, composes the right
URL, and the connection lands somewhere else. **A destination that moves while no named value changes is
outside the question this unit was built to ask.**

**AND `G-RH-g` IS NOT AT FAULT, WHICH IS THE LAW WORTH CARRYING.** The census is complete and correct:
`ingestion/embed.py` is a known, rostered, outbound-capable seam, and `grh-g-fourth` would catch a fourth.
⭐ **A COMPLETE CENSUS OF ORIGINS SAYS NOTHING ABOUT DESTINATIONS.** Membership was the r51–r53 lesson three
times over; this is the axis at right angles to it.

⭐ **A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES.** Prover pass 85's C7 cleared proxy
egress for this product, and it was **CORRECT** — for the two Go clients, whose `useProxy` exempts loopback.
Pass 86 then admitted a third client in a language with no such exemption, and nothing in this loop re-runs
a prover's CLEARED column. A gate is the only thing that does.

**SO WHAT THIS GATE HOLDS CONSTANT IS THE POINT OF IT.** The pin, the alias and the model are held exactly
as `G-RH-f` holds them; the only thing that moves is a name the appliance never mentions. **`G-RH-f` was
amended at r54 to STRIP the proxy names** for the same reason — until then it did not carry them, so on a
box with an ambient `http_proxy` every one of its arms went to the proxy and clause 0/a reported the fixture
reached zero times. **A gate must hold constant every channel it does not vary, and the one it does not vary
belongs to a gate that does.**

| clause | |
|---|---|
| **0/a — THE PIPELINE MUST ACTUALLY RUN** | `G-RH-f` clause 0/a, and not duplication: every assertion here is about WHICH of two listeners received a request, and a run that reached neither satisfies "the proxy got nothing" for free. The control is the ordinary run with nothing varied. |
| **0/b — THE CHANNEL MUST BITE, IN THIS LANGUAGE, ON THIS BOX, FOR THIS SPELLING** | **This is the whole gate.** Whether an ambient proxy variable diverts a LOOPBACK request is a property of the interpreter and the box, not of this repository — Go's own `useProxy` exempts loopback, so a reader who assumed the same of Python would author a gate that is green everywhere and measures nothing. A bare interpreter, no product code, is pointed at the arm's own engine URL under the arm's own environment, and the PROXY must be the listener that hears it. `G-RH-d` clause 0's law, at the channel instead of at the fixture. |
| **1 — SOMETHING MUST HAVE BEEN REACHED** | Keyed on *either* listener, deliberately, NOT on the pinned host: at HEAD the pinned host receives nothing and **that is the finding**, so a clause 1 keyed on it would `t.Fatalf` over the defect and report it as the exam's own breakage. `G-RH-f` arm 4 makes the identical split. |
| **the property** | The ambient-proxy host received 0 requests, 0 body bytes, and not the mission text. Three detectors for `G-RH-c`'s reason, and here the body one is the *live* one: unlike the redirect arm — where Python converts POST to GET and drops the body — **a proxy forwards the POST body verbatim**, so the mission corpus itself leaves the box. |
| **2 — AND THE APPLIANCE MUST STILL WORK** | Speaks only when the clause above is silent (`H-b55-7`). Refusing to run whenever a proxy variable is present is the cheapest green and it is the appliance switched off (`docs/00` §3): `http_proxy` is ambient on ordinary corporate machines, and an operator who cannot ingest a corpus there has lost the product, not been protected by it. |

**THE THIRD ARM IS THE SECOND SPAWN SITE, AND IT IS WHAT MAKES THE FIX SHAPE GATEABLE.** Arms 1 and 2 go
through `POST /v1/provision/ingest`, whose handler composes the child's environment — so both are satisfied
by adding the proxy names to that site's strip list. **That fix is a curated list of the values the client
might read, which the row's fix shape refuses by name**, it is `24SPILL-P12`'s law pointed at an environment,
and it is FALSE at `scripts/run.sh:139`, which composes nothing. Arm 3 drives `scripts/ingest.sh` directly:
same seam, same pin, same corpus, a spawn site that is equally shipped. This also closes `H-b56-8`'s
"censused but driven by nothing" for this property, and only for this property.

**TWO SPELLINGS, AND THE SECOND IS NOT PADDING.** `http_proxy` and `HTTP_PROXY` were both MEASURED live by
the prover and both are asserted; `ALL_PROXY`/`all_proxy` were measured NOT to divert and are **not**
asserted. The gate does not demand a fix against names nobody has shown to matter — but two spellings is
what makes "strip the one I know" fail.

**What `G-RH-h` does NOT assert:** any mechanism (an opener built from the handlers the client needs, an
explicitly empty proxy configuration, a connection to a resolved address — all green); that the appliance
must REFUSE to run under a proxy (clause 2 refuses that reading); anything about the two Go clients (§7);
and nothing whatever about `ALL_PROXY`, `no_proxy` or a system-configured proxy (§7).

## 4d. `G-RH-g` — the census across the language boundary (`24SPILL-P14`, added r53)

**THIS IS `G-RH-a`'S OWN DEFECT, IN THE UNIT AUTHORED TO CLOSE EXACTLY THIS SHAPE, FOR THE THIRD TIME:**

	G-DUR-a   its IMPORT LIST was its perimeter   -> 24SPILL-P9   (the second Go client)
	G-RH-a v1 its SYNTAX LIST was its perimeter   -> 24SPILL-P12  (new(http.Client) walked past)
	G-RH-a v2 its LANGUAGE is its perimeter       -> 24SPILL-P14  (a client in Python)

r52's inversion is strictly better and **still entirely inside Go**. §2's claim — *"a client in a package
this unit has never heard of is inside the census on the day it is written"* — was measured false: a client
in a LANGUAGE this unit has never heard of is not absent from the matrix, it is **not a candidate for it**.
⭐ **A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE.**

**The subject is the Go link set PLUS every seam a shipped command spawns, with `exec.Command` sites as the
JOIN** — the one place in the tree where the Go half hands work to something a Go parser will never follow.
**A spawned seam is outbound-capable until something says otherwise**, and the only things that may say
otherwise are a SEAM ROSTER entry (a seam `G-RH-f` drives) or a written declaration.

**AND THE TRIGGER IS ALSO APPLIED IN THE OTHER LANGUAGE DIRECTLY**, because a census of spawn sites alone
is a census of the seams that exist today: a new `.py` reached through an existing seam changes no spawn
site. Every interpreted source file the repo ships is scanned for its own language's outbound-capable
import — `G-RH-a`'s rule, one language over — and a file that trips it must belong to a seam somebody wrote
down.

| direction | |
|---|---|
| **1 — an unaccounted spawn site** | Neither rostered nor declared. |
| **2 — a stale declaration** | The key is `<file>:<the program expression as written>` — **NOT a line number**, which would rot on every edit and teach whoever repaired it to re-point the key instead of re-deriving the claim (r51). An exemption that outlives its subject is inherited by whatever takes the name next. |
| **3 — a FALSE declaration** | For a seam whose target is IN THIS REPO, the declaration is re-derived by reading that target in its own language. **A declaration of non-outboundness is not available to a seam that imports urllib.** |
| **4 — a rostered seam whose source stopped speaking HTTP** | `G-RH-f` is expensive and specific; a green from it over a seam the product no longer uses that way is a green counted as evidence. |
| **5 — an interpreted file inside no seam at all** | The arm that catches the FOURTH client. `grh-g-fourth` is its measurement. |
| **6 — a "reached by nothing" file that IS reached** | The escape hatch of 5, kept honest the way 3 keeps 1's honest. Those declarations are always about DIRECTION — the operator's launcher spawns the appliance, not the reverse. |

**GREEN AT HEAD, AND THAT IS THE POINT.** `24SPILL-P14`'s defect is reported by `G-RH-f`. This gate is the
thing that will notice the FOURTH client, in whatever language it is written, on the day it is written —
`§6`'s argument for `G-RH-a`, made honest.

## 5. `G-RH-c` — the redirect, and why the away-host is on loopback

Two listeners. **`endpoint`** is what the appliance is configured with and answers `307` naming **`away`**;
`away` records every request and every byte of body it receives. The assertion is that `away` receives
**nothing** — not that the client errors, not that it refuses, not how.

**`away` is a second loopback listener, and that makes the gate STRONGER rather than weaker.** The row
measured the real thing at a non-loopback LAN address, and the property is not about loopback-ness: it is
that **the destination was chosen by whatever answered at the endpoint.** A gate that required the away-host
to be off-box would be un-hermetic, would depend on the machine's routing, and would be satisfiable by a
network-level confinement that the appliance does not have (`scd` is not sandboxed — `services/sandbox`
builds the Seatbelt `(deny network*)` profile for the COMPUTE verb's generated code, not for the daemon).
A loopback away-host removes every excuse: if the request arrives there, the destination came from the peer.

**Clause 0 — THE FIXTURE'S REDIRECT MUST BE FOLLOWABLE, MEASURED, AND IT RUNS FIRST.** The gate drives the
**standard library's default client** at the same `endpoint` and requires `away` to receive that request. A
`307` the fixture failed to serve, a `Location` header the gate got wrong, or an `away` recorder that records
nothing would otherwise make every arm pass by construction — *"nothing arrived"* is the assertion, and
`docs/04` #3 is a mechanism that reports success while observing nothing. **This clause is the reviewer's own
antipattern, disarmed in the file.**

**Clause 1 — THE ORDINARY PATH MUST STILL WORK.** With `endpoint` answering normally, the same driver must
reach it and get a non-error outcome. A client that has stopped talking to its own configured endpoint
satisfies `away`-receives-nothing perfectly and is the appliance switched off (`docs/00` §3).

**Clause 2 — THE PROPERTY, AND IT HAS TWO DETECTORS.** `away` received 0 requests and 0 body bytes, **AND**
the appliance did not return `away`'s answer as its own. The second detector was added because the first run
of this gate measured something the row states and the first draft of this contract did not: at HEAD the
reasoning client's `Turn` returned `{"claims":[{"text":"AWAY-HOST-ANSWER-C7",…}]}` — **the off-endpoint
host's answer came back through the product as a completed turn, `err == nil`.** A fix that follows the
redirect with the body stripped would satisfy a byte count and fail this; and the appliance ACCEPTING a reply
from a host the loadout never pinned is the same defect on its success axis (pass 83's law).

**And the redirect body matters, not just the connection.** `away` records the BODY LENGTH it received,
because Go re-sends the body on `307`/`308`: the row's measurement was *1056 bytes of the request*, which is
the prompt, the retrieved corpus chunks, and the operator's question. A gate that counted connections and not
bytes would report the same red for a bare `HEAD`.

## 6. Why these are three gates and not one

They fail separately, and each is satisfiable without the others:

- A fix that withholds host bytes from `services/inference`'s errors leaves `G-RH-c` red — the redirect leg
  has **no error and no log line at all**, which is the row's own diagnosis of why every observer in the tree
  is looking at the wrong KIND of thing.
- A fix that adds `CheckRedirect` leaves `G-RH-b` red.
- **Both fixes together leave `G-RH-a` exactly where it was: green today, and the only thing in the tree that
  will notice the third client.** That is the finding's own request, and it is the half a fix cannot discharge
  by being correct at two sites.

## 7. What is NOT in this unit

- **Whether the endpoint is loopback.** `cmd/scd/verbs_prod.go:34` is the configuration; `24LOADOUT` owns
  provisioning. This unit asserts the connection goes where the configuration points, whatever it points at.
- **Non-HTTP egress.** Raw sockets and drivers are not discovered by `G-RH-a` and not driven by
  `G-RH-b`/`-c`. `docs/00`'s transmit row is broader than this unit. **Declared, not covered.**
  *(r53: SUBPROCESSES ARE NO LONGER IN THIS SENTENCE. `G-RH-g` censuses them — that non-assertion was
  `24SPILL-P14`, and it stood here for one round while the third client shipped behind it.)*
- **WHAT A DECLARATION ABOUT AN EXTERNAL PROGRAM RESTS ON (`G-RH-g` direction 3).** For a seam whose target
  is in this repo, the declaration is re-derived by reading that target. For a seam whose target is a
  program outside it — `hdiutil`, `diskutil`, `ps` — the only mechanical re-derivation available is that
  the SITE still exists. The claim *"`hdiutil` does not originate HTTP requests"* is a written reason, not
  a measurement, and it is stated here so it is not mistaken for one. **Declared, not asserted.**
- **`services/sandbox/sandbox.go:r.sandboxExec` IS THE ONE DECLARATION THAT RESTS ON AN ENFORCED CONTROL**
  rather than on the nature of the program, and it is the load-bearing one: it spawns an interpreter over
  code a model generated. Its reason is the Seatbelt `(deny network*)` profile, which `gates/L1.2` and
  `gates/compute` drive BY ENFORCEMENT. **If that denial is ever removed, this declaration is false and the
  gate that would notice is L1.2's, not `G-RH-g`'s.** Recorded rather than duplicated.
- **A NEW OUTBOUND CLIENT INSIDE AN ALREADY-ROSTERED SEAM'S CLOSURE.** `G-RH-g`'s closures are at SEAM
  granularity, so a second `.py` added inside `ingestion/` is inside the census but is not thereby DRIVEN
  by `G-RH-f`, which exercises the embed path. **`G-RH-a` has the identical bound** — a new client in
  `services/guard` is "on the roster" without a new arm reaching it — so this is symmetric rather than a
  new hole, and it is what `docs/03`'s per-finding gate authoring is for. **Declared, not covered.**
- **`gates/` IS EXCLUDED FROM `G-RH-g`'S INTERPRETED SWEEP, WITH ITS REASON.** The exam's own fixtures speak
  HTTP by design — including `G-RH-f`'s clause 0 probe, which exists precisely to make an outbound request.
  Nothing under `gates/` is shipped or spawned by a command. An exam that censused itself would report its
  own instruments as findings.
- **Sub-token disclosure.** The detector is a token. A decoder error that quotes ONE byte of the host's reply
  (`json.SyntaxError`) is a real disclosure this gate does not see; `services/guard`'s own source names that
  case and withholds it anyway. **Declared, not asserted.** *(b54 fixed it in both clients anyway — see
  `H-r51-1`; the non-assertion stands as a statement about this gate, not about the product.)*
- **A CLIENT INSIDE A THIRD-PARTY MODULE.** `G-RH-a`'s membership scan is restricted to `superconductor/…`
  packages, so a dependency that speaks HTTP on the product's behalf is outside it. Today the module's
  requirements are `golang.org/x/sys` and `modernc.org/sqlite` and their indirects, none of which is an HTTP
  client — but that is a fact about today's `go.mod` and not a property this gate asserts. **Declared, not
  covered** (`H-r52-1`).
- **THE COST OF THE SAFE-SIDE RULE, STATED SO IT IS NOT MISTAKEN FOR A DEFECT.** Since r52, membership is
  triggered by the IMPORT of `net/http`. A linked package that imports it for `http.StatusOK` alone is a
  member and reds this gate until it is DECLARED server-only with a written reason. **That cost is the
  inversion, and it is deliberate:** `24SPILL-P12` measured the alternative — a rule that asks HOW the
  client was constructed is fail-OPEN on every construction its author did not think of, and two ordinary
  ones walked past.
- **THE TWO GO CLIENTS UNDER AN AMBIENT PROXY (`G-RH-h`, r54). Declared, not covered, WITH ITS MEASURED
  REASON.** Go's `net/http` resolves proxies through `httpproxy.Config`, which **exempts loopback** — the
  prover measured `go http://127.0.0.1:11434/… -> DIRECT` against `py … -> PROXIED` on the same box in the
  same second. So at every endpoint this appliance is configured with by default, the Go clients' property
  holds *by the standard library*, and an arm asserting it would be **green by construction** — the
  antipattern this unit's clause-0s exist to refuse. The LATENT EXTENSION the row records is real and is
  stated here rather than gated: point `SC_OLLAMA_ENDPOINT` off-loopback — a configuration
  `cmd/scd/endpoint.go:11` supports — and **all three clients proxy, Go included**. What it would take to
  gate it is a fixture that listens on a NON-loopback address, which depends on the machine's routing and
  is exactly the un-hermeticity §5 refuses for `away`. **A fix that pins the destination AT THE CLIENT in
  all three languages discharges this; a fix that only satisfies `G-RH-h`'s three arms does not.**
- **A SYSTEM-CONFIGURED PROXY, WHICH NO `cmd.Env` CAN REACH.** On darwin `getproxies()` falls back to
  `getproxies_macosx_sysconf()`, and the prover measured `proxy_bypass_macosx_sysconf('127.0.0.1') -> False`
  against this box's real exceptions list (`*.local`, `169.254/16`) — **loopback is not in macOS's default
  bypass list**, so a system-configured proxy diverts with nothing in the launch environment to strip. That
  arm was REASONED FROM MEASURED COMPONENTS and never run end to end, because configuring a system proxy is
  a persistent change to the operator's own box, and this exam does not make those. **`G-RH-h` therefore
  asserts over the ENVIRONMENT channel only** — which is why its arm 3 matters: a fix at the CLIENT covers
  both channels, and a fix at a spawn site covers neither this one nor arm 3.
- **What the operator is told about a failure.** `G-RH-b` clause 2 demands the failure be reported and not
  what it says. `gates/operator-log` and `gates/durable-channel` own the channel.
- **Whether `ollama serve` ever emits a 3xx.** The row states plainly that it did not measure this and makes
  no claim. Neither does this unit: the property is that the confinement is the appliance's, not the peer's
  good manners.

## 8. Change log (`docs/06` §3)

| date | change | reason |
|---|---|---|
| 2026-08-02 | created; `G-RH-a` GREEN at HEAD (the roster is complete today), `G-RH-b` and `G-RH-c` RED at HEAD on `services/inference` and GREEN on `services/guard` | `24SPILL-P9` + `24SPILL-P10` (**OPEN · BUILDER**, gate first: REVIEWER). §0 records the after-the-code authoring; §2 is the construction that answers it. |
| 2026-08-02 (r52) | **`G-RH-a` REOPENED AND ITS MEMBERSHIP RULE INVERTED** (`docs/03` §4 — recorded reason: `24SPILL-P12`, **OPEN · REVIEWER**). Membership is now triggered by the IMPORT of `net/http`/`net/http/httputil`, with no syntax in the rule; the only way off the census is an explicit `serverOnlyPackages()` declaration carrying its reason, re-derived every run in both directions (FALSE and STALE). The scan that re-derives it matches a selector name resolved against the file's own import in ANY syntactic position. §2 and §7 amended; the both-directions "vanished" arm is deliberately kept keyed on the client surface (b54's `H-b54-3` measurement). | The census matched SYNTAX: pass 85 measured `new(http.Client)` and a package-level `var c http.Client` walking past it, both fully functional clients that silently followed a peer-chosen redirect. **`G-DUR-a`'s defect one level up, in the unit authored to close it.** |
| 2026-08-02 (r52) | **`G-RH-d` ADDED, RED AT HEAD on BOTH rostered clients** (§4a). New fixture: a raw `net.Listen` host. | `24SPILL-P11` (**OPEN · BUILDER**, gate first: REVIEWER). Not an amendment to `G-RH-b`: its `httptest` fixture is structurally incapable of emitting a reply the HTTP parser rejects, and the leak lives entirely inside the parser's error. |
| 2026-08-02 (r52) | `G-RH-a` mutants 2 and 3, `G-RH-b` 1–4, `G-RH-c` 1–2 recorded and certified — **9/9 RED, each green before its mutation.** `grh-a-a`'s stated EFFECT corrected: same mutation, same argument, the clause that catches it moved from UN-ROSTERED to DECLARATION. | `H-r51-4` discharged; `H-b54-5` (a mutant can apply and still carry a stale reason) applied to the reviewer's own file. |
| 2026-08-02 (r53) | **`G-RH-e` ADDED, GREEN AT HEAD** (§4b). A well-formed `307` whose `Location` is a valid header line and an invalid URL, at both rostered clients, with the stdlib client as the fixture's positive control. | `H-b55-1` — the builder's own hole, and its own words: *"the highest-value thing in this report. It is a gate; I have not written it."* The route is FIXED and was UNGATED; `G-RH-d` stays green if it re-opens, because `Client.do` composes the error above the transport. Verified non-vacuous: RED 2/2 at `38e5e9a4` (pre-fix), GREEN at HEAD. |
| 2026-08-02 (r53) | **`G-RH-f` ADDED, RED AT HEAD on four arms** (§4c). New fixture kind: the SHIPPED DAEMON, built without the `gate` tag, booted on loopback, driven over the real token-gated `/v1/provision/ingest`. | `24SPILL-P13` + `24SPILL-P14` (**OPEN · REVIEWER**, gate first). The subject is reached only by spawning it, so no production constructor can be called; §4c is the construction that answers that. |
| 2026-08-02 (r53) | **`G-RH-g` ADDED, GREEN AT HEAD** (§4d). The census's subject becomes the Go link set PLUS every seam a shipped command spawns, with `exec.Command` sites as the join, plus a direct trigger sweep over every interpreted file the repo ships. §7's "subprocesses" non-assertion DELETED — it was the finding. | `24SPILL-P14`. §2's claim that the census finds a client *"in a package this unit has never heard of"* was measured false for a client in a LANGUAGE it has never heard of. **A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE.** |
| 2026-08-02 (r54) | **`G-RH-h` ADDED, RED AT HEAD on all three arms** (§4e). §7 gains two declared non-assertions (the Go clients under a proxy, with the measured `useProxy` reason; and the darwin system-configured proxy). | `24SPILL-P15` (**OPEN · REVIEWER**, gate first). Reproduced at the reviewer's own hand through the shipped route AND through `scripts/ingest.sh`: pinned host **0** hits, ambient-proxy host **1** hit / **220 body bytes** / mission text present, run `HTTP 200 staged=true` and `exit 0 staged=true`. |
| 2026-08-02 (r54) | **`G-RH-f` AMENDED** (`docs/03` §4 — recorded reason: `H-b56-1`, the builder's own find, `REVIEW-r54-*.md` §2). Arms 0–3 configure the seam through `SC_OLLAMA_ENDPOINT` instead of `OLLAMA_HOST`; `runIngest` now strips the proxy names as well as the two endpoint knobs. No assertion changed — only what the gate HOLDS CONSTANT. §4c's *"the property (P14, the environment)"* row is unchanged and arm 4 still names both knobs. | b56 built the TIGHTEST fix for `24SPILL-P14` (2) — nothing reads `OLLAMA_HOST` — and MEASURED `G-RH-f` RED at clause 0/a, because arms 0–3 configured the fixture through the very knob the row says must go. ⭐ **A GATE'S CONFIGURATION CHANNEL IS PART OF ITS PERIMETER, AND IT CAN BE THE DEFECT'S.** Re-measured at r54: with that fix applied, `G-RH-f` is now GREEN. |
| 2026-08-02 (r54) | `G-RH-f` mutants 1–4 recorded — **4/4 RED, each green before its mutation.** | `H-r53-1` discharged. |
| 2026-08-02 (r53) | `G-RH-d` mutants 1–3 recorded (the standing `H-r52-3`/`H-b55-7` debt), `G-RH-e` 1, `G-RH-g` 2. **`G-RH-d` clause 0 is declared UN-MUTATABLE from product code** — it drives `http.DefaultClient` against the fixture, so no change to `services/` can perturb it; the same is true of `G-RH-g` directions 3, 4 and 6, whose subject is the declaration list. Recorded rather than faked with a `gates/` mutation. | `H-r52-3` discharged for `G-RH-d`. `H-b55-7`'s warning honoured: `grh-d-response` states which clause it reds and which gates it reds INCIDENTALLY, and `grh-e-rt` is the mutant that separates `G-RH-e` from `G-RH-d` by leaving `G-RH-d` green. |

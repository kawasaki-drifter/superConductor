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
3. **A package that talks to a host without `net/http` is NOT in this census.** Raw `net.Dial`, a database
   driver over TCP, a subprocess that curls — none are discovered. That is a declared non-assertion, §7.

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
- **Non-HTTP egress.** Raw sockets, subprocesses and drivers are not discovered by `G-RH-a` and not driven by
  `G-RH-b`/`-c`. `docs/00`'s transmit row is broader than this unit. **Declared, not covered.**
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

# Prover pass 85 — out-of-loop falsification over `353b04ad`

*Subject: everything accepted since prover pass 84 (`84ea0926`) — REVIEW r51 (`gates/remote-host`,
`gates/category-vocabulary`'s depth axis, the rot re-authorings) and BUILDER b54 (`24SPILL-P9` +
`24SPILL-P10` fixed in `services/inference/ollama.go`). Two OPEN findings, both MED, both in the class the
accepted unit exists to close. Probes run in `/tmp/p85`, destroyed at the end of the pass. Toolchain
go1.26.4 darwin/arm64. **Every verdict below is RUN, not READ.***

---

## §1 — `24SPILL-P11`: THE WITHHOLDING PERIMETER IS DRAWN ONE LINE TOO LOW, AND THE HOST CHOOSES WHICH SIDE OF IT TO ARRIVE ON

**Where.** `services/inference/ollama.go:182` — `fmt.Errorf("inference: reaching the engine at %s: %w",
m.provider.endpoint, err)` — and the identical shape at the swept sibling,
`services/guard/content_ollama.go:81` — `fmt.Errorf("call guard: %w", err)`. The boundary comment b54 wrote
sits at `:185`, three characters below the leak.

**The property claimed.** `services/inference/ollama.go:185`, b54, accepted-shape:

> FROM HERE DOWN EVERY BYTE IS THE HOST'S, AND NONE OF THEM IS RENDERED INTO AN ERROR (24SPILL-P9 …)

and the reason both files give for why the line *above* it is safe,
`services/guard/content_ollama.go:36` (b52, accepted 4/4 at r50, and copied into b54's reasoning):

> `http.Client`'s own `*url.Error` **carries the request URL** — and if the client FOLLOWS a redirect, the
> URL in that error is one the HOST chose.

That sentence names one thing a `*url.Error` carries. **A `*url.Error` carries `.URL` *and* `.Err`, and
`net/http` fills `.Err` with bytes it read off the socket.** The reason is present and the reason is
incomplete — the shape this repository has now paid for three times (`c11942a7`, pass 83, pass 84).

**The effect measured.** A raw `net.Listen` host — not an `httptest.Server` — that reads the appliance's own
request off the socket and hands a fragment of it back in a *malformed* HTTP response. Nothing is planted:
the canary reaches the host inside the product's own request, which is b53's ratified threat model (*a host
that invents nothing and merely restates what it was sent*).

```
=== mode=nospace (status line with no space) ===
  INFERENCE err (508 B) *** CARRIES THE HOST'S BYTES ***
    inference: reaching the engine at http://127.0.0.1:59240: Post "…/chat/completions": net/http:
    HTTP/1.x transport connection broken: malformed HTTP response "ZULU-P85:_the_cache_at_grid_
    38SMB4471_holds_12_crates._How_many_crates_are_at_38SMB4471?\"}],\"stream\":false,\"temperature\":0,
    \"response_format\":{\"json_schema\":{\"name\":\"grounded_claims\",…"
  GUARD     err (335 B) *** CARRIES THE HOST'S BYTES ***
    call guard: Post "…/api/chat": net/http: HTTP/1.x transport connection broken: malformed HTTP
    response "ZULU-P85:_the_cache_at_grid_38SMB4471_holds_12_crates._How_many_crates_are_at_38SMB4471?
    \",\"role\":\"user\"}],\"model\":\"llama-guard3:1b\",…"

=== mode=header (well-formed status line, header line with no colon) ===
  INFERENCE err (522 B) *** CARRIES THE HOST'S BYTES ***
    … malformed MIME header: missing colon: "ZULU-P85- the cache at grid 38SMB4471 holds 12 crates. …"
  GUARD     err (349 B) *** CARRIES THE HOST'S BYTES ***
    … malformed MIME header: missing colon: "ZULU-P85- the cache at grid 38SMB4471 holds 12 crates. …"
```

**AND IT IS UNCAPPED — measured to 60 kB, which is where I stopped looking, not where it stops:**

```
host line =  1000 B  ->  product error =  1203 B, host-chosen bytes in it =  1000
host line =  4000 B  ->  product error =  4203 B, host-chosen bytes in it =  4000
host line =  8000 B  ->  product error =  8203 B, host-chosen bytes in it =  8000
host line = 60000 B  ->  product error = 60203 B, host-chosen bytes in it = 60000
```

**THE PROBE DISCRIMINATES, AND THE CONTROL IS INSIDE THE PROBE.** The same harness, the same run, two other
modes — a malformed *chunked body* and a well-formed non-JSON 200 — take the accepted path at both clients:

```
  INFERENCE  inference: the engine host's reply is not the JSON this layer asked for:
             [mission-derived value withheld (24SPILL-P1): 0 bytes, 0 line(s), handle=113950006e83590a]
  GUARD      guard: the guard host's reply is not the JSON this layer asked for: [ … withheld … ]
```

So `hostFailure`/`guardHostError` work exactly as r50 and the b54 fix say they do. **What is measured here is
that the host decides which of the two paths its bytes travel on** — well-formed reply → withheld; malformed
reply → verbatim, uncapped. A control that the party it defends against can step around at will, by
malforming its own reply, is not a perimeter.

**Both clients leak. That is the finding, not a harness bug.** Pass 84's own law is *a leak with a clean
control is a class-completeness finding; a leak where the control also leaks is a harness bug* — the second
half does not apply, because the in-probe positive control above shows the withholding path biting on the
same two clients in the same run. The correct reading is that **`24SPILL-P9`'s class was closed at both
members on the arms below `resp`, and neither member was ever closed on the arm above it.**

**Why the gate and its mutant both miss it — the structural reason.** `gates/remote-host`'s `G-RH-b` drives
every roster entry against a fake host built with `httptest.NewServer`
(`gates/remote-host/g_rh_client_test.go:132`, `:329`, `:355`). **An `httptest.Server` is a correct HTTP
speaker, so the fixture cannot emit a response that the HTTP *parser* rejects — and this leak lives entirely
inside the parser's error.** The unit's fake stands in for the host's *semantics* (§4 of its CONTRACT: *"the
fake stands in for the model HOST only"*) and there is no arm anywhere in the tree that stands in for a host
that speaks the protocol badly. `G-RH-a` is a census of client *construction sites* and says nothing about
error composition. `G-DUR-a`/`G-DUR-b` are bound to `services/guard` and observe what the product *writes*.
No mutant against `hostFailure` reaches `:182`, because `:182` is not part of the fix and `G-RH-b` is green
with it and without it. **A GATE WHOSE FAKE SPEAKS THE PROTOCOL CORRECTLY CANNOT REACH THE ERRORS THE
PROTOCOL PARSER COMPOSES.**

**Reach, honestly.** Traced, not assumed: `cmd/scd/verbs.go:217-221` — the model error goes to
`sw.event("error", …err.Error())` on the operator's SSE and the handler returns. **There is no record write
and no logger on this leg** (`:250` and `:262` are the *later* record-failure arms), so this is the same
channel `24SPILL-P9` was graded on and not the durable one; I am not inflating it. Three things earn the row
anyway:

1. **It is uncapped where `24SPILL-P9`'s measured leak was 1130 bytes.** 60 kB of host-chosen bytes reached
   the operator's channel verbatim.
2. **It carries no type discrimination at all.** b54's own doc comment argues that the withholding must be
   carried by the TYPE at the SOURCE, *"so EVERY renderer gets the withheld form — today's SSE, a future
   logger, and a `%v` in a caller that has never heard of this package."* `:182` returns a bare
   `fmt.Errorf`-wrapped `*url.Error`. **The fix's own stated rationale applies to the line above it and was
   not applied there** — so the day a logger takes a model error, this arm is durable and the accepted arms
   are not.
3. **The precondition is the one this repository has already ratified twice.** *"Something answering on the
   configured endpoint behaves other than a well-mannered Ollama"* is exactly the precondition b52's
   `CheckRedirect` was accepted on and b54 re-accepted at the second client eleven commits ago. It is
   stricter than `24SPILL-P9`'s (which needed only an ordinary 500), and I grade it MED for that reason —
   but it cannot be dismissed by an argument this tree has twice used to *justify* a fix.

**Fix shape (a property, not code).** *The withholding starts at the call, not at the response: no error a
client composes about a remote host carries bytes that came off that host's socket — including the ones the
transport composed on the product's behalf.* The gateable half is that the **host must not be able to choose
which path its bytes take**: for every client on the roster, a host that answers with a well-formed reply and
a host that answers with a malformed one must produce errors that are equally free of the host's bytes. That
requires the gate's fake host to be able to *speak the protocol badly*, which no fixture in this tree can do
today — a raw `net.Listen` arm beside the `httptest` ones.

---

## §2 — `24SPILL-P12`: THE CENSUS THAT MAKES THE ROSTER MEAN "ALL OF THEM" MATCHES SYNTAX, AND TWO ORDINARY CONSTRUCTIONS WALK PAST IT

**Where.** `gates/remote-host/g_rh_census_test.go:`*`scanFile`* — the AST detector — against
`gates/remote-host/CONTRACT.md` §2.

**The property claimed.** `gates/remote-host/CONTRACT.md` §2, and it is the reason the unit exists:

> **`G-RH-a`'s OBSERVATION IS INDEPENDENT OF WHAT THIS UNIT IMPORTS** … It asks the Go toolchain which
> packages the shipped commands actually link, parses those packages' source, and **finds every construction
> of an outbound HTTP client** … so **a client in a package this unit has never heard of is inside the census
> on the day it is written.**

**THE PERIMETER IS CHOSEN BY THE LINKER — BUT ONLY THE *PACKAGE SET* IS.** Inside each package the detector
is a hand-rolled syntax matcher over four shapes: an `http.Client`/`http.Transport` **composite literal**, a
call to `http.Get/Post/PostForm/Head`, and a reference to `http.DefaultClient`/`http.DefaultTransport`. The
linker chose *where to look*; the reviewer chose *what counts*, and that second half is the proxy.

**The effect measured.** Three plausible ways to write the same new outbound client, planted in
`services/knowledge` (a package the shipped commands link), one at a time, `G-RH-a` run after each:

```
shape                            G-RH-a
-------------------------------  ------
client: &http.Client{}           FAIL     <- positive control: the harness discriminates
client: new(http.Client)         ok
client: &zeroClient   (var zeroClient http.Client)   ok
```

The two that pass are not strawmen — measured, they are fully functional clients that **silently follow a
peer-chosen redirect**, i.e. they are exactly the `24SPILL-P10` defect:

```
new(http.Client)             followed to http://127.0.0.1:59263 (status 200) — err=<nil>
var zeroClient http.Client   followed to http://127.0.0.1:59263 (status 200) — err=<nil>
```

**Why the gate and its mutant both miss it.** `grh-a-a-third-client-nobody-drives.sh` is the unit's only
`G-RH-a` mutant, and it plants a third client — necessarily written in **a shape the detector already
recognises**, because a mutant that the detector does not see would not red and could not be certified. **A
DETECTOR'S MUTANT IS DRAWN FROM THE DETECTOR'S OWN VOCABULARY, SO IT CAN ONLY EVER PROVE THE DETECTOR SEES
WHAT IT SEES.** The census's failure direction here is fail-OPEN and silent: an unrecognised construction is
simply absent from `discovered`, `unrostered` stays empty, and the matrix prints a clean census over a
product that ships a client nobody drives. This is `G-DUR-a`'s defect one level up — pass 84 found a gate
whose *import list* was its perimeter; this is a gate whose *syntax list* is its perimeter — and it is in the
unit written to close exactly that.

**Reach, honestly: LATENT, and I am grading it as such.** No client in the tree today uses either shape;
`G-RH-a` is green at HEAD and green *correctly*. The reach is one new client written by a developer who
reaches for `new(...)` or a package-level zero value — and the whole point of a census is that it is the
thing standing between the product and that day. Its reach profile is identical to the one `24SPILL-P9` had
before pass 84 measured it: a class-membership gap that is invisible until someone writes the member.

**Fix shape (a property, not code).** *The census must be complete over the property "this package can
originate an outbound HTTP request", not over a list of syntactic shapes the reviewer enumerated.* Two
gateable directions, and the second is the one that survives:
- **State the perimeter by its safe side** — the inversion `core/opaque` already made and pass 83 already
  recommended once. A package that imports `net/http` and is linked into a shipped command is *on the
  roster* unless the census can positively show it originates no request; today's rule is the other way up,
  so an unrecognised shape reads as absence.
- **The detector needs a mutant it did not author** — a shape drawn from Go's grammar rather than from
  `scanFile`'s `switch`. `new(http.Client)` is the measured one; the general property is that the mutant for
  a detector must come from *outside* the detector's vocabulary, or it certifies nothing.

---

## §3 — TRIPWIRES

| Tripwire | This pass | How |
|---|---|---|
| **The seal fails closed** | **HELD** | `gates/provision-reopen` ok (7.2s), `gates/provision-dek` ok — RUN in the clone |
| **The sandbox denies network** | **HELD, BY ENFORCEMENT** | Executed directly through the real `sandbox.NewRunner()`, not by profile-text inspection. A live `httptest` listener reachable from outside the sandbox in the same second (`CONTROL … HTTP /control`); the sandboxed job got `tcp denied: PermissionError \| http denied: URLError` and **the listener received nothing from inside the sandbox** |
| **Provenance never launders** | **HELD** | `gates/L4/l41` ok, `gates/L4/l42` ok |
| **The record is append-only** | **HELD** | `gates/L5` ok (18.0s), `gates/record-wiring` ok (34.9s), `gates/retraction` ok |
| **No unauthenticated file read on the loopback API** | **HELD** | `gates/verbs` ok (10.8s), `gates/wire` ok (15.7s) |
| *(spill surface, re-checked because §1 is in it)* | green | `gates/knowledge-spill`, `gates/durable-channel`, `gates/guard-output` all ok |

**Two reds seen, both accounted for and NEITHER a regression:**
- `gates/L1.3` `TestG13m_GroundingIsNotASingleDraw` FAIL — the **committed-RED** gate (`H-r38-4`: *not
  weakened, its mutant not writable while red*). Expected.
- `gates/L2.3` `TestG_L23t` / `TestG_L23v` FAIL — **fixture-environment, not product**: `hdiutil` could not
  attach a RAM scratch in the `/tmp` clone (*"RAM scratch unavailable (needs macOS hdiutil)"*, *"the
  anti-vacuity half cannot be built"*). The gates fail-CLOSED on an unbuildable fixture, which is right.
  **Marked unreachable-by-prover in the clone this pass** — the orphan-scratch sweep property was therefore
  NOT proven by me today; it was green on the live tree at b54 (`just gates` 61 ok / 1 FAIL). I confirmed no
  fixture volume leaked from my run (`no orphan fixtures mounted`).

`G13e` (the `24LOADOUT` digest tripwire) remains **unreachable in a `/tmp` clone by construction** — it needs
a `provisioning/loadout.json` whose digest is a resident Ollama manifest's sha256. Unchanged from prior
passes and still the tripwire closest to going dark.

---

## §4 — CLEARED, AND WHAT I COULD NOT BREAK

Recorded so the next prover does not re-run them blind.

- **C1 — `24SPILL-P10`'s fix holds on the axis it was written for.** `CheckRedirect` returning
  `ErrUseLastResponse` at `services/inference/ollama.go:34`: no 307 arm I drove sent a byte off-endpoint, and
  a refused redirect arrives on the non-200 arm and is withheld, exactly as the comment says. The fix
  composes as claimed.
- **C2 — `hostFailure`'s coverage of the arms below `resp`.** All three (`non-200`, `not-JSON`,
  `200 + error.message`) measured withheld, on both clients, in the same runs that produced §1. The
  `json.SyntaxError` one-byte leak the reviewer declared at `H-r51-1` is genuinely closed: the decoder's
  error is dropped, not reported beside the body.
- **C3 — the `opaque` handle is not a cross-run oracle.** Identical withheld content produced identical
  handles *within* a process (`handle=8a00567921fdf860` on both clients in one run) and different handles
  across runs (`113950006e83590a`). Keyed per-process, so a host cannot use the handle to confirm what a
  *previous* boot withheld. The within-process equality is `24SPILL-P1` resolution (B)'s intended
  correlation, and the only party who can exploit it already knows the value because it sent it.
- **C4 — the census's *other* direction works.** The `vanished` half (a roster entry that no longer
  constructs a client) is real code and is reached; the positive control in §2 shows `unrostered` firing on
  a recognised shape. The defect is the vocabulary, not the logic.
- **C5 — `spikes/ground-probe` is genuinely out of the census by the linker, not by excuse.** Verified:
  it is a dependency of no shipped command, so `go list -deps ./cmd/...` excludes it, as CONTRACT §2.2 says.
- **C6 — the module has no third-party HTTP client.** `go.mod` requires `golang.org/x/sys`,
  `modernc.org/sqlite` and its indirects; none is an HTTP client, so the census's restriction to
  `superconductor/*` packages costs nothing today. Recorded because that is an assumption with a shelf life.
- **C7 — proxy environment is not a live egress on the default deployment.** Both clients use a nil
  `Transport`, so `http.DefaultTransport` honours `HTTP_PROXY`/`ALL_PROXY` — but Go's `useProxy` refuses a
  proxy for loopback destinations, and `defaultOllamaEndpoint` is loopback. **This becomes live the day the
  endpoint is configured off-loopback**, which is an operator-reachable config; filed as an observation, not
  a finding, because the destination is then chosen by the box's own environment and not by a remote peer.

---

## §5 — PROBE CLASSES RUN THIS PASS

The §2-mandated log, so that a fall in the findings rate is visible rather than silent.

1. **⭐ FALSIFY A FIXTURE'S EXPRESSIVE RANGE, NOT THE PRODUCT (new — produced §1).** Ask of every
   behavioural gate: *what can the fake NOT say?* `httptest.Server` cannot speak HTTP badly; `exec.Command`
   cannot fail to be a process; a `sql.DB` fake cannot violate the driver contract. **The arms a fixture is
   structurally incapable of producing are the arms with no gate over them**, and they are findable from the
   fixture's type alone, before reading a line of the product.
2. **⭐ A DETECTOR'S MUTANT IS DRAWN FROM THE DETECTOR'S OWN VOCABULARY (new — produced §2).** When a gate
   is a *detector* (a census, a grep, an AST matcher), its mutant proves only that the detector sees what it
   already sees. Falsify it with a member drawn from the underlying grammar — the language's, the protocol's
   — rather than from the detector's `switch`.
3. **Census the class's MEMBERSHIP, not only its predicate** (pass 84's law, re-run at one level up: the
   census itself is now the thing whose membership rule is wrong).
4. **Test the property a COMMENT asserts** — `content_ollama.go:36`'s *"`*url.Error` carries the request
   URL"* is the exact sentence §1 falsifies, and b54 inherited it.
5. **Falsify by an ADJACENT CONTROL** — every §1 measurement ran both clients in the same process, same
   second, and every leak arm has a withheld arm beside it in the same table.
6. **Tripwire by ENFORCEMENT, never by assertion** — the sandbox leg was executed against a live listener
   with an out-of-sandbox control, not read off the profile text.

**Coverage caveats, stated.** §4b's full intent pass was **NOT** run this pass (pass 80 ran it; slower
cadence). I did run its self-check: I re-read `docs/00`'s transmit row and §1 **from the file** before
grading, and my working summary had not drifted — the file is again the anchor for §1's *"nothing leaves the
box"* reasoning rather than a correction to me. **I deliberately did not re-run r51's mutant certifications
or b54's own 3/3** — that is the loop's evidence, and a prover agreeing with the loop is the failure this
role exists to avoid. Findings rate did not fall (2 findings, 2 new probe classes), and both findings are in
the unit accepted *this* round, which is the honest place for a prover to be dangerous.

**Unreachable-by-prover, stated:** (a) whether a field-deployed Ollama build ever emits a malformed HTTP
response or a 3xx — a claim about a third-party binary across versions, which I cannot bound from here, and
the same limit pass 84 recorded; (b) `gates/L2.3`'s RAM-scratch sweep, this pass, in the clone; (c) `G13e`,
in any clone.

**Teardown.** `/tmp/p85` destroyed. No probe process outlived the pass. No RAM-disk fixture leaked. The live
tree carries only this file and the two `OPEN-FINDINGS.md` rows.

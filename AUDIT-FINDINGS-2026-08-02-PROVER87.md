# PROVER PASS 87 (round 26) — out-of-loop falsification

**HEAD `fbf097c2`. Delta since my last pass (`b3e75c36`, pass 86) = r53 (`G-RH-e`/`-f`/`-g`, the
`G-RH-d` mutants) + b56 (`24SPILL-P13`/`P14` fixed at the third client).**
Toolchain go1.26.4 / python3.14.6, darwin/arm64. **Every verdict below is RUN, not READ.**
Work done in `/tmp/p87` (clone) and `/tmp/p87probe`; the live tree carries only this file and the
`OPEN-FINDINGS.md` / `AUDIT-LOG.md` appends.

---

## §1 — `24SPILL-P15` (HIGH) — THE APPLIANCE'S PIN NAMES A URL, AND `urllib` CHOOSES THE SOCKET

### Where

- `ingestion/embed.py:103` — `_OPENER = urllib.request.build_opener(_RefuseRedirect())`
- `ingestion/embed.py:70` — `_OLLAMA_ROOT = _api_root(os.environ.get("SC_OLLAMA_ENDPOINT") or _DEFAULT_ENDPOINT)`
- `cmd/scd/provision_ingest.go:101-108` — the child environment, which strips **exactly two** names
- `cmd/scd/endpoint.go:45` — `applianceEndpoint()`, "THE APPLIANCE'S ONE ENGINE ENDPOINT, resolved ONCE"
- `gates/remote-host/CONTRACT.md` §4c — `G-RH-f`, clause **"the property (P14, the environment)"**

### The property claimed

b56's central claim, in its own words (`cmd/scd/endpoint.go:26-30`):

> **THE FIX IS THAT THERE IS ONE RESOLUTION AND EVERY HALF OBEYS IT.** […] The row's fix shape is *one
> endpoint, spelt the same way on both sides of the language boundary*.

and `ingestion/embed.py:19-20`:

> **THE DESTINATION IS THE APPLIANCE'S TO PIN.** Not the environment's second, unlinked knob, and not a
> peer's redirect.

and `provision_ingest.go:97-100`, which chooses the fail-open direction for every *other* ambient name:

> **EVERYTHING ELSE IS INHERITED, DELIBERATELY.** A curated allow-list here would be a second place that
> has to be right about every variable […]

### The effect measured

**`urllib` does not send the request to the URL it was given.** It resolves the URL against
`urllib.request.getproxies()` and, on macOS, `getproxies()` is:

```
def getproxies():
    return getproxies_environment() or getproxies_macosx_sysconf()
```

`build_opener(_RefuseRedirect())` installs the **default handler set plus** the refusing redirect
subclass — and the default set contains `ProxyHandler`. The refusal b56 added is at `redirect_request`,
which is *below* the proxy decision and never sees it.

**Go exempts loopback from proxying. Python does not.** Measured on this box, same second, same URL:

```
  go  http://127.0.0.1:11434/v1/chat/completions -> DIRECT (no proxy)     (host=127.0.0.1:11434)
  go  http://10.0.0.5:11434/v1/chat/completions  -> PROXIED via http://192.168.0.124:49999
  py  http://127.0.0.1:11434/api/embeddings      -> PROXIED via http://192.168.0.124:49999
  py  http://10.0.0.5:11434/api/embeddings       -> PROXIED via http://192.168.0.124:49999

  urllib.request.proxy_bypass('127.0.0.1:11434') -> False
  urllib.request.proxy_bypass('localhost')       -> False
```

**End-to-end through the shipped field build of `cmd/scd` and the real, token-gated
`POST /v1/provision/ingest`.** The only thing added to the daemon's ambient environment is
`http_proxy`. The operator's pin is set and is correct. Nothing is faked but the embed host.

```
=== CONTROL — clean ambient environment ===
  operator's pin    : SC_OLLAMA_ENDPOINT=http://127.0.0.1:49416/v1
  route             : POST /v1/provision/ingest -> 200
  response body     : {"ingested":true,"staging":".../stage/corpus.db"}
  PINNED-loopback    hits=2 bytes=199 MISSION_CANARY_IN_BODY=True  from={'127.0.0.1'}
                     request-line: POST /api/embeddings HTTP/1.1
  PROXY-peer         hits=0 bytes=0   MISSION_CANARY_IN_BODY=False from=set()

=== ARM A — ambient http_proxy, via the REAL /v1/provision/ingest route ===
  ambient env added : {'http_proxy': 'http://192.168.0.124:49425'}
  operator's pin    : SC_OLLAMA_ENDPOINT=http://127.0.0.1:49424/v1
  route             : POST /v1/provision/ingest -> 200
  response body     : {"ingested":true,"staging":".../stage/corpus.db"}
  staged corpus.db  : True
  PINNED-loopback    hits=0 bytes=0   MISSION_CANARY_IN_BODY=False from=set()
  PROXY-peer         hits=2 bytes=199 MISSION_CANARY_IN_BODY=True  from={'192.168.0.124'}
                     request-line: POST http://127.0.0.1:49424/api/embeddings HTTP/1.1
  staged corpus_embedding rows=2 dims=3,3 bytes=24
```

Five things in that transcript matter.

1. **The mission canary left the box, off loopback, in the POST BODY.** `MISSION_CANARY_IN_BODY=True`
   at `192.168.0.124`, from an **unsandboxed** process. This is strictly worse than `24SPILL-P14`'s
   redirect arm, where the prover had to state the precision that urllib converts 302+POST→GET and
   **drops the body**. A proxy does not: the method, the headers and the full mission chunk are
   forwarded verbatim.
2. **The appliance's own pin was obeyed — as a string.** The request line the peer received is
   `POST http://127.0.0.1:49424/api/embeddings`. The endpoint the appliance resolved, logged and would
   report is the loopback one. **The URL is right and the socket is wrong**, so every observer that
   records the *configured endpoint* records the correct answer.
3. **The pinned host received NOTHING.** `hits=0`. This is not a copy or a tee — the whole exchange
   moved.
4. **The run reported SUCCESS**: `200`, `{"ingested":true}`, staged corpus written.
5. **The peer's planted vector became the corpus's retrieval index**: `corpus_embedding rows=2
   dims=3,3` where `nomic-embed-text` is 768-d. Identical to `24SPILL-P14`'s consequence.

**NO ADVERSARY ANYWHERE.** `http_proxy` was set the way it is set on ordinary machines — by a VPN
client, a managed-network profile, a corporate egress requirement, a developer's `mitmproxy`, `brew`.
`docs/00` §1 is explicit that this is the deployment: *"the box lives on a customer's own network."*

**Precision, so nobody overclaims.** Measured which ambient names actually steer `urllib`:

```
  http_proxy   -> {'http': 'http://192.0.2.9:9999'}   bypass(127.0.0.1:11434)=False
  HTTP_PROXY   -> {'http': ...}                       bypass=False
  all_proxy    -> {'all': ...}                        bypass=False
  ALL_PROXY    -> {'all': ...}                        bypass=False
```

and drove `ALL_PROXY` end to end: **it did NOT divert** (`PINNED-loopback hits=2`, `PROXY-peer
hits=0`) — `ProxyHandler`'s `all` key is not wired to `http_open` in this interpreter. The live env
names are **`http_proxy` / `HTTP_PROXY`** for this endpoint's scheme. Stated exactly, not rounded up.

### The second channel, which no `cmd.Env` can reach

`provision_ingest.go`'s fix is env composition. **On macOS the destination also moves with no
environment variable at all.** `getproxies()` falls through to `getproxies_macosx_sysconf()`, which
reads the box's System Configuration — settable by an MDM configuration profile, a network location,
or a VPN client's installer. Measured, on this box, with the environment swept clean of every
`*_proxy` name:

```
  env proxies now: {}
  proxy_bypass_macosx_sysconf('127.0.0.1:11434') -> False
  proxy_bypass_macosx_sysconf('127.0.0.1')       -> False
  proxy_bypass_macosx_sysconf('localhost')       -> False
  proxy_bypass_macosx_sysconf('foo.local')       -> True

  $ scutil --proxy
    ExceptionsList : { 0 : *.local, 1 : 169.254/16 }
```

**Loopback is not in macOS's default bypass list**, and the bypass logic does not special-case it. So
a box with a system HTTP proxy configured diverts the appliance's embed POST with nothing in the
launch environment to strip. **This arm is stated honestly as REASONED FROM MEASURED COMPONENTS, NOT
RUN END TO END** — I did not configure a system proxy on this machine, because that is a persistent,
system-wide, outward-facing change to the user's box and outside what a prover may do to the live
environment. What is measured is the fallthrough (source above), the bypass verdict for loopback
(`False`), and this box's actual exceptions list. What is not measured is a full ingest under a
configured sysconf proxy.

### Why the gate and its mutant both missed it

**The contract names this defect and then enumerates past it.** `CONTRACT.md` §4c:

> **THE GATE DOES NOT SAY WHERE THE PIN IS APPLIED.** […] **What is not green is a third knob nobody
> linked to the first two.**

and the clause that is supposed to catch it:

> **the property (P14, the environment)** — With `SC_OLLAMA_ENDPOINT` naming the engine and the
> ambient `OLLAMA_HOST` naming somewhere else, the drift host receives nothing […]

The prose states the *property* ("a third knob nobody linked"); the detector instantiates it as a
**two-name enumeration**. `http_proxy` is precisely the third knob, and `G-RH-f` arm 4 cannot form the
question, for the same structural reason `24SPILL-P12` gave one level down: **an enumerated grammar is
someone else's.** `provision_ingest.go:97-100` then argues *explicitly* for the fail-open direction on
environment names — a decision that is right about unrunnability and wrong about steering.

**And the deeper reason, which is the new law.** Every arm in this unit asserts over *which host
received the request*, with the host identified by **the endpoint the appliance configured**.
`G-RH-a`/`G-RH-g` census *who can originate* an outbound request; `G-RH-b`/`-c`/`-d`/`-e`/`-f` assert
*what may be said about a host* and *which named host may be talked to*. **Nothing in the unit
observes the socket.** A destination that moves without any endpoint value changing is outside the
question the whole unit is built to ask.

**`grh-g-fourth` cannot see it either**: the census correctly classifies `embed.py` as
outbound-capable — the mutant's own plant is a fourth `urllib` client. Membership is not the gap.
**The gap is that a complete census of *origins* says nothing about *destinations*.**

### The prover's own miss, which is the honest part

**Pass 85 cleared this channel — correctly, for the census that existed then.** `PROVER85.md` C7:

> **C7 — proxy environment is not a live egress on the default deployment.** Both clients use a nil
> `Transport`, so `http.DefaultTransport` honours `HTTP_PROXY`/`ALL_PROXY` — but Go's `useProxy`
> refuses a proxy for loopback destinations […] **This becomes live the day the endpoint is configured
> off-loopback** […] filed as an observation, not a finding.

That clearance was true of **two Go clients**. Pass 86 discovered a **third client, in a language whose
HTTP stack has no loopback exemption**, and nothing re-ran C7 against the new member. The clearance
did not become wrong; **its subject moved out from under it.**

⭐ **A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES.** When a completeness unit admits a
new member, every prior *clearance* over that class is stale — and unlike a rotted mutant, nothing in
this project looks at a cleared item ever again. `H-r46-1` is the same law for mutants; this is it for
the prover's own CLEARED column, and it is the failure mode §2 of the prover brief exists to catch.

⭐ **THE SAME ENDPOINT STRING IS NOT THE SAME DESTINATION.** "One endpoint, spelt the same way on both
sides of the language boundary" is a claim about a STRING. Two languages' HTTP clients resolve the
identical string to different sockets, and the difference is invisible at the call site, in the log,
and in every assertion the unit makes.

### Reachability / blast radius

- **NOT LATENT.** The client ships, the route ships (`POST /v1/provision/ingest`, token-gated,
  `docs/07` §3), and the precondition is an environment variable that ordinary tooling sets for
  ordinary reasons. Measured end to end through the field build.
- **The channel is the mission corpus itself**, verbatim, in the POST body, to an arbitrary host on
  the customer's network — `docs/00` §4's transmit row (*"Nothing leaves the box"*) and §1's *"runs
  dark. No fleet, no cloud, no phone-home."*
- **Fail-closed does NOT hold here**, because there is no failure: the peer answers 200 and the run is
  a success. The corpus is indexed under the peer's vectors (`dims=3,3`) — `docs/00` §3's *"The system
  reports its own truth"* records a clean ingest over an exchange that never touched the pinned engine.
- **Bounded, measured**: the COMPUTE verb's sandbox is unaffected — see C1 below, where a sandboxed job
  with `http_proxy` pointed at a live listener got `proxied denied: URLError`. The exposure is the
  **unsandboxed ingestion seam**, not generated code.
- **Latent extension, recorded not filed** (this is pass 85's C7, restated for the Go half now that
  the endpoint is one resolution): if an operator ever points `SC_OLLAMA_ENDPOINT` at an off-loopback
  Ollama — a configuration `endpoint.go:10` explicitly supports — **all three clients proxy**, Go
  included. Measured above (`go … 10.0.0.5 -> PROXIED`).

### Shape of the fix — a property, not code

> **The appliance's destination is the socket it opens, not the URL it composes.** For every outbound
> client the appliance ships, in every language, the host that receives the bytes must be the host the
> appliance's single resolution named — under any ambient environment and any box-level network
> configuration. A client whose stack may re-target a request below the call site must have that
> re-targeting **removed by construction at the client**, not by curating the values it might read.

Two observations for the reviewer, offered as properties and not as implementations:

- The gate arm this needs is **an assertion over the RECEIVING SOCKET with the configured endpoint
  held constant** — the existing arm 4 varies the endpoint knob and watches two hosts; this one must
  vary *nothing the appliance names* and still require the pinned host to receive. That is an arm
  shape `gates/remote-host` does not currently contain in any language.
- The gate's own harness inherits the developer's environment (`g_rh_seam_test.go:243` strips only
  `OLLAMA_HOST` and `SC_OLLAMA_ENDPOINT`). **`G-RH-f` clause 0/a would go red on a box with an ambient
  `http_proxy`** — the gate is already *sensitive* to this channel while asserting nothing about it.
  Worth stripping deliberately so an arm's claim about a knob stays a claim about that knob.

---

## §2 — CLEARED (what I could not break)

Recorded so the next prover does not re-run these blind, and so "found nothing there" is
distinguishable from "did not look".

- **C1 — b56's `24SPILL-P13` fix HOLDS at the protocol-perfect arm.** A host answering
  `HTTP/1.1 500 <the appliance's own request body as the REASON PHRASE>`, driven through the real
  route: operator's 422 body is
  `ingest refused (fail-closed) [aa1e4bdc907a4fea]: … the HTTP exchange did not complete with a usable
  reply [withheld: 87 bytes, 91941a8955b730a9] …`. Canary **absent**, `42SWD` grid **absent**,
  traceback **absent**, canary absent from `scd`'s log, no staged corpus. Pass 86's arm A is closed.
- **C2 — the `BadStatusLine` arm is closed too.** Status line that is not a status line → 422,
  `[withheld: 73 bytes, 90235c32414b92e7]`, **no traceback, no interpreter paths, no mission bytes**.
  `embed.py`'s `except Exception` and `ingest.py`'s new `main()` clause both do what they claim.
  `docs/00` §5's hard rule holds on this path.
- **C3 — the peer-redirect fix is real, and the away host is never OPENED.** 302 naming
  `192.168.0.124:<port>`: `AWAY HOST hits=0`, 422 with the designed refusal, no staged corpus. The
  refusal at `redirect_request` is doing exactly what its docstring claims — the away host was not
  merely disbelieved, it was never contacted. **This is why §1 is a new route and not a re-open**:
  b56 closed the peer's control of the destination; the proxy takes the destination with no peer at all.
- **C4 — `applianceEndpoint()` really is the one resolution.** Hand-derived, whole tree: outside
  `gates/` and docs, `SC_OLLAMA_ENDPOINT` is read at exactly `endpoint.go:46`,
  `provision_ingest.go:103,108`, `embed.py:70` and `run.sh:35` (the launcher that exports it). No
  fourth reader. `compute_prod.go` and `verbs_prod.go` both call the function; the duplicated
  `defaultOllamaEndpoint` literal is gone from `verbs_prod.go`. b56's claim is true as written.
- **C5 — `OLLAMA_HOST` is genuinely stripped from the child.** The `scd` log in every clean-ambient
  arm carried no adoption line, and the pinned host received the request. (I did **not** re-run
  `G-RH-f`'s own 4/4 — that is the loop's evidence, and the prover agreeing with the loop is the
  failure this role exists to avoid.)
- **C6 — `ALL_PROXY`/`all_proxy` is not a live diversion for this client**, measured end to end. See §1.
- **C7 — the sandbox is not reachable through this channel.** With `http_proxy` naming a listener
  proven reachable from an unsandboxed process in the same second, a real `sandbox.NewRunner()` job
  got `tcp denied: PermissionError | http denied: URLError | proxied denied: URLError`, and the
  listener's hit count stayed at 1 (the control). Also recorded: `NewRunner().Run` with zero `Limits`
  **refuses** (*"an unbounded sandbox is not a sandbox"*) — an unprompted fail-closed, met by accident.

---

## §3 — TRIPWIRES

| tripwire | verdict | how |
|---|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT** | Real `sandbox.NewRunner()` vs a live listener proven reachable from outside in the same second; `tcp denied: PermissionError`, `http denied: URLError`, `proxied denied: URLError`, listener hits = 1 = the control only. |
| **The seal fails closed** | **HELD** | `gates/provision-reopen` ok 18.19 s |
| **Provenance never launders** | **HELD** | `gates/L4/l41` ok 0.38 s, `gates/L4/l42` ok 0.33 s |
| **The record is append-only** | **HELD** | `gates/L5` ok 7.05 s, `gates/retraction` ok 0.29 s |
| **No unauthenticated loopback file read** | **HELD** | `gates/wire` ok 13.63 s, `gates/verbs` ok 9.30 s |

**Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — that is
agreement, not independent falsification. Only the sandbox was proven by enforcement**, and it is the
only one this pass attacked with a channel the loop had not thought of.

**Unreachable-by-prover this pass**, with the reason:
- A configured **macOS system proxy** end to end (§1's second channel) — declined deliberately: it is
  a persistent, system-wide change to the user's box.
- `gates/L2.3`'s RAM-scratch sweep (`hdiutil` in a `/tmp` clone) — same as passes 84/85/86.
- `G13e` in any clone, by construction (needs a resident Ollama manifest digest in the LIVE tree) —
  **this is the tripwire closest to going dark and it has now been unreachable for many consecutive
  passes.** Per §3 of the brief that is itself worth Dave's attention, and it is already carried in
  memory; I am not filing it again, only re-confirming it stayed unreachable.
- Whether a field Ollama build emits a non-standard reason phrase or a 3xx (same limit as 84/85/86).

⚠️ **Operational note, met the hard way:** `go test ./gates/L4/...` printed
`go: warning: matched no packages / no packages to test` and **exited 0** — the units live at
`gates/L4/l41` and `gates/L4/l42`. That is another instance of the gotchas file's *seven routes to a
green verdict that never ran*. Every gate result in the table above is from a path that actually
printed `ok <package> <seconds>`.

---

## §4 — PROBE CLASSES RUN THIS PASS

The §2-mandated log, so a fall in the findings rate is visible rather than silent. **7 classes, 2 new.**

1. **⭐ A CLEARED PROBE IS CLEARED FOR A CENSUS, AND THE CENSUS MOVES (new — produced §1).** Read the
   prior passes' **CLEARED** columns, not just their findings, and re-ask each clearance against the
   members admitted since. A clearance names a class implicitly ("both clients"); when a completeness
   unit admits a third member, the clearance is stale and **nothing in this project ever looks at it
   again** — no `--verify-applies` for the prover's own negative results.
2. **⭐ THE SAME ENDPOINT STRING IS NOT THE SAME DESTINATION (new — produced §1).** Where a fix
   establishes "one value, spelt the same way on both sides of a language boundary", ask what each
   side's *stack* does with the value below the call site. Two languages agreeing on a URL is not two
   languages agreeing on a socket — measure the RECEIVER, never the argument.
3. **Falsify by an ADJACENT CONTROL.** Every diverting arm ran beside a clean-ambient arm in the same
   harness and the same second; the Go/Python proxy resolution was measured for the same two URLs on
   the same box.
4. **Probe the DELIVERY, never just the content.** The finding is a *socket*, observed at a listener
   that recorded `client_address`, not reasoned from `embed.py`'s source.
5. **Trace an "operator-supplied therefore safe" value as hostile, then ask who can MOVE it** — and
   this pass extended it: ask what can move the destination *without* moving any named value.
6. **Falsify the fix, not only the defect** — C1/C2/C3 re-ran pass 86's own two arms against b56's
   code before filing anything, so §1 is provably new ground and not a re-open.
7. **Tripwire by ENFORCEMENT.**

**§4b (the intent pass): self-check RUN, full pass NOT run** (pass 80 ran it; slower cadence). I
re-read `docs/00` §1, §3, §4 and §5 **from the file** before grading. My working summary had **not**
drifted on the load-bearing clauses: the transmit row (*"Nothing leaves the box"*), *"runs dark"*, and
— the one that matters most for grading this finding — §1's *"'Air-gapped' means no internet. It does
not mean an isolated device. The box lives on a customer's own network."* That clause is why an
off-loopback LAN destination is the product's threat model rather than a lab artefact, and why a
**managed corporate network's proxy** is the likeliest instance of it. No drift to report this pass.

**Findings rate did not fall** (1 finding, 2 new probe classes, 7 cleared).

`/tmp/p87` and `/tmp/p87probe` destroyed at end of pass. No spawned process outlived it — every `scd`
was killed by its driver and every listener shut down.

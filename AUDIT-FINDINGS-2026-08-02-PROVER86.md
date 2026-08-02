# PROVER PASS 86 (round 25) — the census's perimeter is a *Go* linker, and the appliance's third outbound HTTP client is written in Python

**HEAD audited:** `78f1db3d` (b55 REPORT: `24SPILL-P11` fixed at both clients, `G-RH-d` green 6/6).
**Delta since pass 85 (`891219f6`):** r52 (the `gates/remote-host` CONTRACT §4a / `G-RH-d` / the `24SPILL-P12`
inversion) and b55 (`transportFailure` at both roster clients).
**Toolchain:** go1.26.4, python3.14.6, darwin/arm64. **Every verdict below is RUN, not READ.**
Probe tree `/tmp/p86` (disposable clone), probe harness `/tmp/p86probe`, both destroyed at end of pass; no
spawned process outlived it.

---

## §0. THE ONE SENTENCE

`24SPILL-P11` was fixed at two clients and `24SPILL-P12` restated the census's perimeter by its safe side —
**and the appliance ships a THIRD outbound HTTP client, `ingestion/embed.py`, which no gate in
`gates/remote-host` can see, at which `G-RH-c`'s destination property and `24SPILL-P11`'s withholding property
are BOTH broken, measured, end-to-end through the real `scd` binary and the real `/v1/provision/ingest`
route.** It is not latent. It ships, it is reached by a shipped command, it POSTs the mission corpus verbatim,
and it is invisible to the census because **the census's membership is computed by `go list -deps ./cmd/...`
and a Go AST parser, and this client is not written in Go.**

r51's law was *THE PERIMETER COMES FROM THE LINKER, NOT THE IMPORT LIST.* This pass's correction:
**⭐ A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE.**

---

## §1. `24SPILL-P14` (HIGH) — the destination of the third client is peer-chosen and unpinned, and the appliance writes the peer's answer into the provisioned corpus reporting success

### Where

- `ingestion/embed.py:25` — `_OLLAMA_HOST = os.environ.get("OLLAMA_HOST", "http://localhost:11434")`
- `ingestion/embed.py:36-43` — `urllib.request.Request(...)` / `urllib.request.urlopen(req, timeout=120)`
- `cmd/scd/provision_ingest.go:82` — `exec.Command("/bin/bash", ingestSh, ...)`, **no `cmd.Env`**, so the
  daemon's whole environment is inherited by the pipeline
- against `gates/remote-host/CONTRACT.md` §2 and `G-RH-c` (r51: *"the appliance taking the off-endpoint host's
  ANSWER as its own"*)

### The property claimed

`gates/remote-host/CONTRACT.md` §2: the census *"parses those packages' source, and **finds every construction
of an outbound HTTP client** … so a client in a package this unit has never heard of is inside the census on
the day it is written."* `G-RH-c` then holds, for every client on the roster, that a peer cannot choose the
destination and the appliance never takes an off-endpoint host's answer as its own. `24SPILL-P10` is the row
that put `CheckRedirect: http.ErrUseLastResponse` on both Go clients.

### The effect measured

A raw `socket` host on `127.0.0.1:59873` that answers the appliance's own embed request with a well-formed
`302 Found` / `Location: http://127.0.0.1:59874/stolen`, and a second listener on `59874` playing the host the
loadout never pinned. Real seam, real pipeline: `bash scripts/ingest.sh /tmp/p86probe/corpus <out.db>`.

```
======== ARM: redirect (port 59873) ========
exit=0  stderr_bytes=59
ingestion: wrote 2 chunk(s) to /tmp/p86probe/o-redirect.db

=== PEER (a host the loadout never pinned) received: ===
PEER RECEIVED: b'GET /stolen HTTP/1.1\r\nAccept-Encoding: identity\r\nHost: 127.0.0.1:59874\r\n...'
PEER RECEIVED: b'GET /stolen HTTP/1.1\r\nAccept-Encoding: identity\r\nHost: 127.0.0.1:59874\r\n...'
```

**The ingest REPORTED SUCCESS.** And the vectors it wrote are the peer's:

```
corpus_embedding rows: [(2,)]
  dim=3 vec=(0.10000000149011612, 0.20000000298023224, 0.30000001192092896)  chunk=8ad8b696df392b89
  dim=3 vec=(0.10000000149011612, 0.20000000298023224, 0.30000001192092896)  chunk=8cd6ad299badd80e
```

`nomic-embed-text` is 768-dimensional. **A 3-dimensional vector planted by a redirect target became the
retrieval index of the provisioned corpus, and nothing refused it** — `embed.py:51-53` checks only
`isinstance(vec, list) and vec`, so there is no dimension pin either.

**It is not loopback-confined.** Repeated with the redirect pointed at this machine's non-loopback address:

```
non-loopback local address: 192.168.0.124
OFF-LOOPBACK PEER RECEIVED from ('192.168.0.124', 62922) : b'GET /offbox HTTP/1.1\r\n...Host: 192.168.0.124:59876\r\n...'
OFF-LOOPBACK PEER RECEIVED from ('192.168.0.124', 62924) : b'GET /offbox HTTP/1.1\r\n...'
ingestion: wrote 2 chunk(s) to /tmp/p86probe/o-offbox.db
```

**PRECISION, SO NOBODY OVERCLAIMS THIS.** Python's `HTTPRedirectHandler` converts a `302` on a `POST` to a
`GET` and **drops the body** — so the mission text is *not* forwarded to the redirect target. What is measured
is (a) an outbound request to a **peer-chosen, non-loopback** host from an **unsandboxed** process, and (b)
the appliance **accepting that host's answer as its own** and committing it. (b) is exactly `G-RH-c`'s
property; (a) is a destination the loadout never pinned.

**And the destination moves without any adversary at all.** The two halves of the appliance resolve the same
engine through two different, unlinked knobs:

| | Go clients | `ingestion/embed.py` |
|---|---|---|
| env var | `SC_OLLAMA_ENDPOINT` | **`OLLAMA_HOST`** |
| default | `http://127.0.0.1:11434/v1` | `http://localhost:11434` (a *name*, not a literal) |
| pinned by `scripts/run.sh` | **yes** (`:149`, exported to `scd`) | **no — nothing in the tree sets it** |

`OLLAMA_HOST` is Ollama's own standard client variable, commonly exported in a developer or operator shell,
and `cmd/scd/provision_ingest.go:82` sets no `cmd.Env`, so it is inherited straight through. Measured
end-to-end through the real daemon — `scd` booted with `OLLAMA_HOST=http://127.0.0.1:59872` and the real
authenticated route driven — the pipeline went to `59872`, a host the loadout has never heard of:

```
POST /v1/provision/ingest  →  [HTTP 422]
ingest refused (fail-closed) [06e29c43df497485]: ingestion: FAILED (fail-closed, nothing written): embed via
nomic-embed-text at http://127.0.0.1:59872 failed: ...
```

### Why the gate and its mutant both missed it

**THE CENSUS'S MEMBERSHIP IS COMPUTED BY A GO TOOLCHAIN.** `G-RH-a` takes its perimeter from
`go list -deps ./cmd/...` and then parses each package's `.go` files with `go/ast`. r52's inversion — *a linked
package that imports `net/http` is on the roster unless declared server-only* — moved the trigger off syntax
and onto the import, which is strictly better **and still entirely inside Go.** `ingestion/embed.py` is not in
any package `go list` returns, has no import graph a Go parser can walk, and is therefore not absent from the
matrix — **it is not a candidate for the matrix.** The failure direction is fail-open and silent: the census
prints a clean two-client roster over a product shipping three clients.

**And no mutant in the unit's vocabulary can catch it.** `24SPILL-P12` established that a detector's mutant is
drawn from the detector's own vocabulary. That vocabulary is Go source. A mutant that planted a fourth *Python*
client would not red `G-RH-a` — not because the gate tolerates it, but because the gate cannot form the
question. This is `24SPILL-P12` one further level up: **P12 said the census matches SYNTAX; this says the
census matches a LANGUAGE.** Unlike P12 it is **not latent** — the member exists, ships, and is reached.

Worth recording, because it is the same blind spot written down in the fix itself: b55's `transportFailure`
doc comment states that *"`grep -rn 'func transportFailure' services/` returns the membership of the class."*
It returns **two**. The class has **three** members, and the third is neither in `services/` nor in Go.

### Reachability / blast radius

`/v1/provision/ingest` is a shipped, app-token-gated route (docs/07 §3); `--provision-staging-dir` is a shipped
flag; `scripts/ingest.sh` is the frozen L2.4 seam. Measured reachable through the real `scd` binary over the
real HTTP route. The affected artefact is the **provisioned corpus's vector index** — the thing every future
grounded answer retrieves against. Precondition for the redirect arm: the host at `OLLAMA_HOST` is not a
well-mannered Ollama (the same precondition `24SPILL-P10`/`-P11` were accepted on). Precondition for the
destination arm: **none** — an exported `OLLAMA_HOST`, which no part of the appliance pins, detects or records.

**HONEST BOUND — what I did NOT measure.** Whether the packaged `superConductor.app` carries `scripts/` and
`ingestion/` at the relative path `provision_ingest.go:82` resolves against. If it does not, this route is dead
in the bundle — which would be its own finding, and is not one I am filing on unmeasured ground.

### Fix shape (a property, not code)

*The census must be complete over the property "this appliance can originate an outbound HTTP request", and
that property is not a Go property.* Two halves, and both are needed:

1. **The perimeter must be stated over what the appliance EXECUTES, not over what one linker links.** The
   product's outbound surface is the Go link set **plus every interpreter, script and seam a shipped command
   spawns** — `exec.Command` sites are the join, and `cmd/scd/provision_ingest.go:82` is the one that exists
   today. Safe side again: a spawned seam is outbound-capable unless the census can positively show otherwise.
2. **The destination must be pinned by the appliance, not by the environment and not by the peer.** One
   configured endpoint, resolved once, spelt the same way on both sides of the language boundary; a peer's
   redirect refused rather than followed; and an answer from any host other than the pinned one is not an
   answer. `G-RH-c`'s property, at a client `G-RH-c` cannot currently name.

The gateable observation: **drive the real ingest seam against a host that redirects, and require that the run
FAILS — the appliance must not commit a vector it did not get from the endpoint it pinned.** A fixture that is
a correct HTTP speaker suffices for this one; the redirect is well-formed.

---

## §2. `24SPILL-P13` (MED) — `24SPILL-P11`'s property is unfixed at the third client, and the leak needs no malformed HTTP at all

### Where

- `ingestion/embed.py:45-48` — `except (urllib.error.URLError, OSError, ValueError) as e: raise EmbedError(f"embed via … failed: {e}. …")`
- `ingestion/ingest.py:192-194` — the refusal written to stderr as the **last** line
- `cmd/scd/provision_ingest.go:129,134` — `lastLine(pipeline.Reveal())` into the HTTP response body
- against `docs/00` §5 (*"no terminal, ever … not as a stack trace leaking through a failure path"*) and
  `24SPILL-P11`'s property as b55 states it

### The property claimed

b55, at both Go clients: *"the withholding starts at the CALL, not at the response — no error a client
composes about a remote host carries bytes that came off that host's socket."* And `docs/00` §5, a **hard
rule**: *"no terminal, ever. Not in the recovery UI, not in an error message, not as a stack trace leaking
through a failure path."*

### The effect measured

**ARM A — a WELL-FORMED HTTP response. This is the one that matters.** A host returning
`HTTP/1.1 500 <the appliance's own request body as the reason phrase>` — protocol-perfect, nothing malformed.
`urllib` raises `HTTPError` (a `URLError` subclass), so the **caught, designed, fail-closed refusal path** runs
and composes the product's own message. Driven end-to-end through the real daemon:

```
POST /v1/provision/ingest  →  [HTTP 422]
ingest refused (fail-closed) [06e29c43df497485]: ingestion: FAILED (fail-closed, nothing written): embed via
nomic-embed-text at http://127.0.0.1:59872 failed: HTTP Error 500: {"model": "nomic-embed-text", "prompt":
"ZULU-P86-CANARY: the cache at grid 38SMB4471 holds 12 crates of 7.62mm and two SPG-9 tubes, guarded by four
men on rotation from the 3rd Bn."}. The resident embed model must be present and serving …
```

The whole classified chunk, verbatim, inside the product's *intended* refusal string. **Pass 85's law — a gate
whose fake speaks the protocol correctly cannot reach the errors the parser composes — does not even apply
here. This fake speaks the protocol perfectly.** The host chose its reason phrase; the reason phrase is
host-controlled text of arbitrary length up to the status-line limit; `{e}` renders it.

**ARM B — a malformed status line.** Same route, daemon booted at the malformed host:

```
POST /v1/provision/ingest  →  [HTTP 422]
ingest refused (fail-closed) [e60e58ca5726b816]: http.client.BadStatusLine: ZULU-P86:{"model":
"nomic-embed-text", "prompt": "ZULU-P86-CANARY: the cache at grid 38SMB4471 holds 12 crates of 7.62mm and two
SPG-9 tubes, guarded by four men on rotation from the 3rd Bn."}
```

Two things here, and the second is a separate defect in the same file:

1. **`http.client.BadStatusLine:` — a Python exception class name, from a 2843-byte / 38-line raw traceback
   carrying absolute interpreter paths — is what the operator is shown.** That is `docs/00` §5's stack-trace
   clause, literally, on the channel `24SPILL-P1` deliberately routes to the operator's UI.
2. **The designed refusal was never reached.** `http.client.BadStatusLine` derives from `HTTPException`, which
   derives from `Exception` — **not** from `OSError`, `URLError` or `ValueError`. So `embed.py:45`'s except
   clause does not catch it, `EmbedError` is never raised, `ingest.py:192`'s `except (IngestError,
   embed.EmbedError)` never fires, and the pipeline dies on an unhandled exception. Fail-closed by *exit code*
   still holds (Python exits 1; nothing was promoted; the staging dir was clean) — but this is
   the exam's own law: **a refusal present is not a refusal REACHED.**

**THE CONTROL IS INSIDE THE PROBE AND IT BITES.** Same harness, same corpus, same run: a host answering
correctly → `exit=0, ingestion: wrote 2 chunk(s)`. And the durable channel held on both leak arms — see §3.

### Why the gate and its mutant both missed it

Same structural reason as §1 — **the client is outside every `gates/remote-host` gate's ability to name it.**
`G-RH-b`/`G-RH-d` drive *roster packages*; the roster is Go. `G-RH-d`'s raw `net.Listen` fixture, which r52
built precisely because an `httptest.Server` cannot speak HTTP badly, is pointed at the two Go clients. And
`G-DUR-a`/`-b` observe what the product WRITES to durable storage — which, on this path, is correctly withheld,
so they are green and green *honestly*. Nothing in the tree observes the operator's HTTP response body.

### Reachability / blast radius

**Bounded, and I am not inflating it.** The leak reaches exactly one channel: the `/v1/provision/ingest` HTTP
response to the authenticated operator. `24SPILL-P1` chose that channel deliberately — *"it is the UI's
channel, it is not durable storage."* The mission text on it is the operator's own corpus, which the operator
is entitled to see. **What is NOT within that decision** is that (a) the bytes on that line are chosen by a
remote host rather than composed by the pipeline — `24SPILL-P1`'s rationale for revealing the last line is
explicitly *"the pipeline's own diagnostics … whose only input is the operator's corpus"*, and here a host
writes the operator's refusal message for them; and (b) `docs/00` §5's stack-trace clause is a hard rule with
no channel exemption in it.

### Fix shape (a property, not code)

*The withholding starts at the CALL at **every** outbound client the appliance ships, in every language* —
b55's own rule, applied to the third member of the class. Concretely, as a property: an embed failure must
render a message composed from **this appliance's own state** (which endpoint, which model, that the exchange
did not complete), and **no substring of it may originate from the socket**, whether the reply was well-formed
or not. The `except` clause must be the *safe side* too — catch the failure of the exchange, not an enumerated
list of the exception types this author had heard of, because that list is someone else's grammar
(`24SPILL-P12`'s law, in Python). And `docs/00` §5 forbids the interpreter's own exception text reaching the
operator by any path.

The gateable observation: **drive the real ingest seam against a host that answers WELL-FORMEDLY with a
host-chosen reason phrase containing a canary, and require the canary absent from the HTTP response body** —
with the correct-host arm beside it, green, so the assertion is not vacuous.

---

## §3. CLEARED — what I could NOT break (5)

1. **`24SPILL-P1`'s durable containment HOLDS, and it is this pass's in-probe positive control.** On both leak
   arms the canary was withheld from `scd`'s log while the same bytes went out on the HTTP response:
   `[mission-derived value withheld (24SPILL-P1): 449 bytes, 1 line(s), handle=06e29c43df497485]` and
   `[… 2843 bytes, 38 line(s), handle=e60e58ca5726b816]`. `grep -rl 'ZULU-P86-CANARY\|38SMB4471'` over the
   whole run dir, the staging dir and the log returned **nothing**.
2. **b55's `transportFailure` on its own axis.** Source census of every render site at both roster clients:
   neither `engineHostError` nor `guardHostError` declares `Unwrap`, and the only surviving `%w` are
   `ollama.go:180` (`json.Marshal` of our own request) and `:185` (`http.NewRequestWithContext` on our own
   URL) — both pre-socket and appliance-composed. **I deliberately did NOT re-run `G-RH-d` or b55's 6/6** —
   that is the loop's evidence, and the prover agreeing with the loop is the failure this role exists to avoid.
3. **`cmd/scd`'s server-only declaration is TRUE**, re-derived by hand rather than taken from the gate: every
   `http.` reference across the six `net/http`-importing files in `cmd/scd` is `ResponseWriter`, `Request`,
   `http.Error`, `MethodPost`/`MethodGet` or a status constant. A server that receives, not a client that
   originates.
4. **Ingest fail-closed survives every arm.** Non-zero exit on both leak arms, nothing promoted, staging dir
   free of the canary.
5. **Reason-phrase and header leaks at the two GO clients.** Both render `resp.StatusCode` (an `int`), never
   `resp.Status` (which carries the host-chosen reason phrase) and never a response header value. The
   §2 Arm-A route does **not** exist on the Go side. Cleared by source census across `services`, `core`,
   `cmd`, `internal`: the only `Header.Get` in non-test product code is `cmd/scd/main.go:588`, server-side.

## §4. TRIPWIRES

| Tripwire | Verdict | How |
|---|---|---|
| **The sandbox denies network** | **HELD BY ENFORCEMENT** | Through the real `sandbox.NewRunner()` against a live listener proven reachable from outside the sandbox in the same second. Job got `tcp denied: PermissionError` / `http denied: URLError`; the listener received nothing. |
| **The seal fails closed** | **HELD** | `gates/provision-reopen` ok (7.75 s), `gates/provision-dek` ok — the loop's gates, not an independent proof. |
| **Provenance never launders** | **HELD** | `gates/L4/l41`, `gates/L4/l42` ok. |
| **The record is append-only** | **HELD** | `gates/L5` ok (7.26 s), `gates/record-wiring` ok (22.49 s), `gates/retraction` ok. |
| **No unauthenticated loopback file read** | **HELD** | `gates/verbs` ok (9.36 s), `gates/wire` ok (13.40 s). |

**Stated honestly:** four of the five were re-proven *by running the loop's own gates*, which is agreement, not
independent falsification. Only the sandbox tripwire was proven by enforcement this pass. **And §1 is adjacent
to a tripwire without being one:** the compute sandbox denies network by enforcement, while the *provisioning*
path — which is not in the sandbox and never claimed to be — made a peer-chosen **off-loopback** request in
this same pass. `G13e` remains unreachable in any `/tmp` clone by construction; `L2.3`'s RAM-scratch sweep was
not attempted this pass (`hdiutil`, unreachable in a clone — same as passes 84 and 85).

## §5. PROBE CLASSES RUN (6)

- **⭐ A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE LANGUAGE (new — produced §1 and §2).** Of any
  completeness gate, ask: *what TOOL computes its membership, and what can that tool not parse?* `go list` and
  `go/ast` cannot see a `.py`, a `.sh`, or anything on the far side of an `exec.Command`. The join between a
  Go product and its spawned seams is owned by neither and gated by neither — §1's richest ground.
- **⭐ FALSIFY THE FIXTURE THAT SPEAKS THE PROTOCOL PERFECTLY (new — produced §2 Arm A).** Pass 85's law was
  that a correct-speaking fake cannot reach the errors the parser composes. The inverse is also true and
  cheaper to exploit: a **well-formed** reply whose *host-chosen fields* (the reason phrase, a header value)
  are echoed into an error reaches the product's **designed** refusal path. Do not assume a disclosure needs a
  malformed reply just because the last one did.
- **Probe the DELIVERY, never just the content** — the leak was traced to the actual HTTP response body
  through the real `scd` binary and the real authenticated route, not reasoned from `lastLine`'s source.
- **Falsify by an ADJACENT CONTROL** — every leak arm ran beside a correct-host arm in the same harness, and
  the withheld log line sat beside the revealed HTTP line in the same second.
- **Trace an "operator-supplied, therefore safe" value as hostile** — `OLLAMA_HOST`, and then the further
  question of who can *move* it (§1's table).
- **Tripwire by ENFORCEMENT, never by assertion** (sandbox).

**⚠️ Coverage, honestly.** §4b's full intent pass was **not** run (pass 80 ran it; slower cadence) — but its
self-check was, re-reading `docs/00` **from the file** before grading. Result, and it is worth recording
because §4b says the prover noticing its own compression is the most valuable thing it produces: **my working
summary carried §5's "no terminal, ever" but NOT its explicit sub-clause "not as a stack trace leaking through
a failure path" — and that sub-clause is precisely what makes §2 Arm B a `docs/00` hard-rule violation rather
than a judgement call.** A partial drift, caught by the file, and it changed the grading of a finding.
Findings rate did not fall (2 findings, 2 new probe classes).

**Unreachable-by-prover, stated:** whether the packaged `.app` carries `scripts/`+`ingestion/` at the relative
path `provision_ingest.go:82` resolves (§1's honest bound); whether a field Ollama build ever emits a
non-standard reason phrase or a 3xx (the same limit as passes 84 and 85); `L2.3`'s RAM scratch; `G13e` in any
clone.

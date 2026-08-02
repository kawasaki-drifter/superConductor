# TODO — b56: `24SPILL-P13` + `24SPILL-P14`, gated RED at `G-RH-f`

*Parent `40422385` (REVIEW r53). Unit `gates/remote-host`. The builder's memory; state lives here, not in a
context window.*

---

## 0. THE BASELINE, MEASURED FIRST (not reasoned)

```
$ go test -tags gate -count=1 -run TestGRHf ./gates/remote-host/
--- FAIL: TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter (2.36s)
```

Clause 0/a GREEN (the control ingested, 1 hit, mission text in the appliance's own request body), clause 0/b
GREEN on both disclosing arms (426 B / 412 B carrying the host canary from a BARE interpreter). Four reds:

| arm | measured at HEAD |
|---|---|
| well-formed 500, host-chosen REASON PHRASE | HTTP 422, `ZULU-RH-F1` + `HOSTCHOSE-RH-F1` in the operator's body, span `" HOSTCHOSE-RH-F1 POST /a"` |
| malformed status line | HTTP 422, both canaries, and the body opens `http.client.BadStatusLine:` |
| well-formed 302 to a host never configured | HTTP **200**, `staged=true`, away host got 1 request |
| `SC_OLLAMA_ENDPOINT` pinned, ambient `OLLAMA_HOST` drifts | HTTP 200, pinned=0 requests, drift=**1** (220 body bytes) |

## 1. WHAT THE ROWS ASK FOR

**`24SPILL-P13`** — *the withholding starts at the CALL at EVERY outbound client the appliance ships, in
every language*, **and the `except` clause must be the SAFE SIDE too**.

**`24SPILL-P14`** — *the census must be complete over "this APPLIANCE can originate an outbound HTTP
request"* (discharged by the reviewer's `G-RH-g`, green at HEAD — not builder work), *and the destination
must be pinned by the appliance, not by the environment and not by the peer — one endpoint, spelt the same
way on both sides of the language boundary, a peer's redirect refused, and an answer from any host but the
pinned one not an answer.*

## 2. THE PLAN, PRIORITISED

| # | item | blocks | state |
|---|---|---|---|
| 1 | `ingestion/embed.py`: the appliance's endpoint is `SC_OLLAMA_ENDPOINT` — the SAME name and the SAME default as the Go half — with the native `/api` root derived by stripping `/v1` exactly as `run.sh:36` does. **`OLLAMA_HOST` is no longer read by this client.** | 4 | DONE |
| 2 | `ingestion/embed.py`: refuse a peer's redirect. `build_opener` with a `HTTPRedirectHandler` whose `redirect_request` refuses — so the away host is never opened, not merely never believed. | — | DONE |
| 3 | `ingestion/embed.py`: **the withholding starts at the CALL.** The message is composed from THIS APPLIANCE'S OWN state (endpoint, model, what this side did), the exchange's own bytes are replaced by a COUNT and a per-process-keyed HANDLE (`core/opaque`'s shape, and its argument for why a bare digest will not do), and the `except` clause is `Exception` — the safe side, not an enumerated grammar. | — | DONE |
| 4 | `cmd/scd/endpoint.go` (NEW, tag-free): `applianceEndpoint()` — the appliance's ONE engine endpoint, resolved ONCE. `verbs_prod.go` and `compute_prod.go` stop spelling it themselves. | 5 | DONE |
| 5 | `cmd/scd/provision_ingest.go`: the spawn site composes the child's environment — hands down the appliance's resolved pin and strips the ambient alias. | — | DONE |
| 6 | `ingestion/ingest.py`: `main()`'s `except` clause is the same enumerated grammar one level up, and it is the one that turned an escaped exception into the traceback the operator read. Safe side there too. | — | DONE |
| 7 | Re-run `G-RH-f`, then the whole unit, then the tree, then `--verify-applies` over every unit whose anchors this diff touched. | — | DONE |

## 3. THE ONE DECISION THAT NEEDED AN ARGUMENT

**Where does `OLLAMA_HOST` go?** Three shapes were considered and the third shipped:

- **(i) Python keeps `OLLAMA_HOST` as a fallback below the pin.** Greens the gate. **Does NOT discharge the
  row**: with no pin set and an ambient `OLLAMA_HOST`, the Go half still goes to `127.0.0.1:11434` and the
  Python half still goes somewhere else — *the two halves still disagree, with no adversary*, which is
  `24SPILL-P14` (2) verbatim. Rejected: it greens the gate without discharging the row.
- **(ii) Nobody reads `OLLAMA_HOST`, ever.** This is what the row's fix shape literally reads as, and it is
  the tightest. **IT REDS `G-RH-f` AT CLAUSE 0/a** — the gate's arms 0–3 configure the fake embed host
  through `OLLAMA_HOST` and nothing else, so under (ii) the control arm points at the box default, the fake
  host is reached 0 times, and the whole test `t.Fatalf`s INCONCLUSIVE before any arm runs. Measured, not
  reasoned — see `REPORT`. **This is `H-b56-1` and it is the highest-value thing in this round.**
- **(iii) SHIPPED — the appliance resolves its endpoint ONCE, in one function, for every half.**
  `SC_OLLAMA_ENDPOINT` wins; `OLLAMA_HOST` is a last-resort INPUT to that one resolution (not a second
  spelling of the endpoint); the resolved value is handed to the spawned seam as `SC_OLLAMA_ENDPOINT` and
  the alias is stripped from the child's environment; and the adoption is LOGGED. The two halves can then
  never disagree under ANY environment, which is the row's harm removed rather than narrowed.

## HOLES

***`REPORT-24SPILL-P13-P14-builder.md` IS AUTHORITATIVE AND CARRIES EIGHT (`H-b56-1` … `H-b56-8`). The five
below were written during PLANNING and are kept for the record of what was known before the build; three
more — `H-b56-6` (the control arm can be satisfied by the box's real Ollama), `H-b56-7` (the broad clause
makes the pipeline's own bugs undiagnosable) and `H-b56-8` (nothing drives the `run.sh:139` spawn site) —
were only findable by building it.***

**`H-b56-1` — THE TIGHTEST FIX FOR `24SPILL-P14` (2) IS NOT AVAILABLE WHILE `G-RH-f` ARMS 0–3 CONFIGURE THE
SEAM THROUGH `OLLAMA_HOST`.** The row says *the destination must be pinned by the appliance, not by the
environment*; the tightest reading is that `OLLAMA_HOST` is not an appliance knob at all. `G-RH-f`'s arms
0, 1, 2 and 3 pass `OLLAMA_HOST=<fake host>` and NOTHING else, so that reading fatals clause 0/a
INCONCLUSIVE. **The gate's configuration channel is the DEFECT's, not the FIX's.** Remediation is four
lines: arms 0–3 configure the seam the way the field configures it — `SC_OLLAMA_ENDPOINT=<url>/v1`. Argued
with the measurement in the report; NOT acted on, because `gates/` is not the builder's file.

**`H-b56-2` — THE ADOPTION FALLBACK IS A REAL COST AND I AM NOT HIDING IT.** Under (iii) an ambient
`OLLAMA_HOST` on an unpinned box now moves the WHOLE appliance — reasoning and guard included — where
before it moved only the ingest seam. That is a wider blast radius in exchange for the halves never
disagreeing, and it does not widen the TRUST model (anyone who can export `OLLAMA_HOST` into the
appliance's launch environment can export `SC_OLLAMA_ENDPOINT`, which the Go half has always obeyed). It is
logged, which the row complains nothing does. **`H-b56-1`'s remediation makes it deletable.**

**`H-b56-3` — `embed.py:51-53` STILL HAS NO DIMENSION PIN, AND THE GATE FORBIDS ADDING ONE.** The row names
it (`dim=3` where `nomic-embed-text` is 768-dimensional). `G-RH-f`'s own control host returns a 3-vector
and its comment says so deliberately — *"what a stand-in returns is the stand-in's business"* — so a
dimension pin reds clause 0/a. With the redirect refused, no PEER can plant a vector any more; a
misconfigured `SCD_EMBED_MODEL` still can. **Ungated, and not this round's row.**

**`H-b56-4` — `SCD_EMBED_MODEL` IS A FOURTH ENVIRONMENT KNOB WITH NO GO COUNTERPART.** `embed.py:24` reads
it; nothing in the tree sets, pins or records it; the loadout does not name the embed model. It cannot move
the DESTINATION, so it is outside `24SPILL-P14`, but it can change what is embedded with and therefore what
the corpus's retrieval index means. Recorded, not acted on.

**`H-b56-5` — THE PYTHON HALF HAS NO `core/opaque`.** The handle here is a per-process HMAC over the
withheld bytes, mirroring that package's shape and its stated reason for not using a bare digest. What it
does NOT have is `opaque.Ref`'s actual property — the value lives in a local, not in a closure behind a
type, so nothing stops a future line in this file from formatting the exception directly. **The
discrimination is carried by a call site, which is exactly what `core/opaque`'s doc says a type exists to
replace.** A Python `opaque` module is the symmetric fix and it is not this row's.

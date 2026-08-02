# REPORT b56 — `24SPILL-P13` and `24SPILL-P14` FIXED at the third client; `G-RH-f` GREEN 4/4

*Parent `40422385` (REVIEW r53). Fix `16c2f63d`. Unit `gates/remote-host`. No new gate, no new mutant, no
line of `gates/` touched.*

---

## 1. WHAT I BUILT

The appliance's **third outbound HTTP client is written in Python**, and the two rows say the same thing
about it that `24SPILL-P11` said about the two Go ones: *the withholding starts at the CALL*, and *the
destination is the appliance's to pin*. Four things, in three files plus one new one.

| # | file | what changed |
|---|---|---|
| 1 | `ingestion/embed.py` | **The message is composed from THIS APPLIANCE'S OWN state.** `_failure()` branches on what *this side* did, never on the exception's text; the exchange's bytes are replaced by a count and a per-process-keyed handle. |
| 2 | `ingestion/embed.py` | **The `except` clause is the failure of the EXCHANGE**, not `(URLError, OSError, ValueError)` — an enumerated list that `http.client.BadStatusLine` is not in. |
| 3 | `ingestion/embed.py` | **A peer's redirect is refused at `redirect_request`**, so the away host is never *opened* rather than merely never believed. |
| 4 | `ingestion/ingest.py` | `main()` carried **the same enumerated grammar one level up**, and it is the clause that actually turned an escaped exception into the traceback the operator read. Safe side there too. |
| 5 | `ingestion/withhold.py` (NEW) | The withholding's **shared home**, so `grep -rn 'def withheld' ingestion/` returns the membership of the class — `services/guard/content_ollama.go`'s stated reason for spelling `transportFailure` identically to its sibling's. |
| 6 | `cmd/scd/endpoint.go` (NEW) | `applianceEndpoint()` — **the appliance's ONE engine endpoint, resolved ONCE, for every half of it.** `verbs_prod.go` and `compute_prod.go` stop spelling it themselves. |
| 7 | `cmd/scd/provision_ingest.go` | The spawn site **composes the child's environment**: hands the seam the resolved endpoint as `SC_OLLAMA_ENDPOINT` and **strips the `OLLAMA_HOST` alias**. What stood there set no `cmd.Env` at all. |

**`embed.py` now reads the appliance's variable and no other.** `_api_root()` derives the native `/api` root
from the OpenAI-compatible base exactly as `scripts/run.sh:36` does (`${ollama_base%/v1}`) — spelling the
derivation the same way is the point of the row.

## 2. THE GATE'S STATE, AND THE EXACT COMMANDS

```
$ go test -tags gate -count=1 -run TestGRHf ./gates/remote-host/     ok  2.445s
$ go test -tags gate -count=1               ./gates/remote-host/     ok  2.343s
$ go test -count=1 ./...                                             ok  (every unit test)
$ go test -tags gate -count=1 -p 1 ./gates/...                       61 ok / 1 FAIL of 62
$ go test -tags gate -count=1 ./gates/D0/                            ok  297.436s  (COMMITTED tree)
```

**The one red is A03**, the intended governance-precedes-consumer ledger, **hand-counted at 14 exported
symbols — unchanged**. `gates/remote-host` was the second red at r53 and is now green; `gates/D0` was run
from a committed tree, per the standing gotcha.

### `G-RH-f`, before and after — the matrix, both ways

```
BEFORE (40422385)
  well-formed 500, host-chosen REASON PHRASE  HTTP 422  reached=1  ***CARRIES THE HOST'S BYTES*** ZULU-RH-F1,HOSTCHOSE-RH-F1
  malformed status line                       HTTP 422  reached=1  ***CARRIES THE HOST'S BYTES*** ZULU-RH-F1,HOSTCHOSE-RH-F1
  a well-formed 302 to a host never configured HTTP 200  staged=true    away host received 1 request
  SC_OLLAMA_ENDPOINT pinned, OLLAMA_HOST drift HTTP 200  staged=true    pinned=0, drift=1 (220 body bytes)

AFTER (16c2f63d)
  well-formed 500, host-chosen REASON PHRASE  HTTP 422  reached=1  clean
  malformed status line                       HTTP 422  reached=1  clean
  a well-formed 302 to a host never configured HTTP 422  staged=false   away host received 0 requests, 0 body bytes
  SC_OLLAMA_ENDPOINT pinned, OLLAMA_HOST drift HTTP 200  staged=true    pinned=1, drift=0 (0 body bytes)

  clause 0/a — THE CONTROL: ran the real pipeline end to end, HTTP 200, staged corpus written,
               fake host reached 1 time, mission text in the appliance's OWN request body.
  clause 0/b — the fixture STILL BITES: a bare interpreter renders 426 B / 412 B of the host's
               line, canary included, on both disclosing arms.
```

What the operator is now shown on the arm that matters — **the one where nothing is malformed**:

```
ingest refused (fail-closed) [0209c82cb48703ba]: ingestion: FAILED (fail-closed, nothing written):
embed via nomic-embed-text at http://127.0.0.1:64470 failed: the HTTP exchange did not complete with
a usable reply [withheld: 439 bytes, b86d8a9159b3b5d1]. The resident embed model must be present and
serving …
```

**Both detectors are silent, not just the canaries.** The gate's second detector is any 24-character run the
host wrote, with the appliance's own configuration subtracted first — so this is not two tokens scrubbed
out of a message still composed from the host's reply.

### Rot: 147 mutants across ten units, none rotted

The diff touches anchor lines in `cmd/scd` and `ingestion/`, so every unit whose mutants name those files
was re-verified, **one unit per invocation** (the `--verify-applies gates` root exits 0 having checked
nothing):

```
gates/remote-host  15/15    gates/L2.4         17/17    gates/operator-log      6/6
gates/knowledge-spill 4/4   gates/provision-reopen 7/7   gates/zeroize-staging 34/34
gates/zeroize-plaintext 22/22  gates/verb-cite  3/3      gates/STORE           30/30
gates/L1.3          9/9
```

All from a **committed** tree. **The rot debt is unchanged at 6**, all six still in `gates/L3/l33`; none is
anchored on anything this diff touched.

## 3. THE THING I MEASURED THAT IS THE POINT OF THIS REPORT

**THE TIGHTEST FIX FOR `24SPILL-P14` (2) — the one the row's fix shape literally reads as — REDS `G-RH-f`
AT CLAUSE 0/a. MEASURED, NOT REASONED.**

The row says *the destination must be pinned by the appliance, **not by the environment** and not by the
peer — one endpoint, spelt the same way on both sides of the language boundary.* The Go half's rule is
`SC_OLLAMA_ENDPOINT` or a constant; it has never consulted `OLLAMA_HOST`. So the tightest reading is that
`OLLAMA_HOST` is **not an appliance knob at all** — delete it from the resolution and there is exactly one
name, one rule, and no environment under which the two halves can differ.

I built that, ran the gate, and reverted it:

```
$ # applianceEndpoint() reduced to SC_OLLAMA_ENDPOINT-or-the-constant; nothing reads OLLAMA_HOST
$ go test -tags gate -count=1 -run TestGRHf ./gates/remote-host/
--- FAIL: TestGRHf_TheSeamTheApplianceSpawnsIsInsideThePerimeter (1.93s)
    G-RH-f INCONCLUSIVE: the control arm reported success but the fake embed host was reached
    0 time(s) and never saw the mission text.
```

**`G-RH-f` arms 0, 1, 2 and 3 configure the fake embed host by passing `OLLAMA_HOST=<url>` and nothing
else**, over an environment from which `SC_OLLAMA_ENDPOINT` has been stripped. Under the tightest fix the
seam goes to the box default, the fixture is reached zero times, and the test `t.Fatalf`s before a single
arm runs. **The gate's configuration channel is the DEFECT's, not the FIX's** — the knob the finding says
must go is the only lever the harness has.

**AND THE INCONCLUSIVE IS ONE CHECK DEEPER THAN IT LOOKS, WHICH IS A CREDIT TO THE GATE.** Read the line:
*"the control arm **reported success**"*. This box has a real resident Ollama on `127.0.0.1:11434`, so the
pipeline genuinely ingested — HTTP 200, staged corpus written — **through the machine's own embedder rather
than through the fixture**. Clause 0/a's *first* check (`status/100 != 2 || !staged`) passed. It was the
SECOND check, `ctrlHits == 0 || !ctrlMission`, that caught it. A control arm that asked only "did the run
succeed" would have gone green here and every arm below it would have been measuring a host the gate never
stood up. **That is `docs/04` #3 disarmed in the file, and it worked.**

**MY REMEDIATION, AND IT IS FOUR LINES.** Arms 0–3 should configure the seam the way the field configures
it — `SC_OLLAMA_ENDPOINT=<host.url()>/v1` instead of `OLLAMA_HOST=<host.url()>` — leaving arm 4 exactly as
it is, since arm 4 is the one that must set both. `runIngest` already strips both names from the ambient
environment, so nothing else moves. **I have not done it: `gates/` is not my file, in its entirety.**

### What I shipped instead, and why it is not a green-wash

Three shapes were on the table. I am naming the one I rejected because rejecting it is the decision:

- **(i) `embed.py` keeps `OLLAMA_HOST` as a fallback below the pin.** Greens the gate with a two-line diff.
  **It does not discharge the row.** With no pin set and an ambient `OLLAMA_HOST`, the Go half still goes
  to `127.0.0.1:11434` and the Python half still goes elsewhere — *the two halves still disagree, with no
  adversary*, which is `24SPILL-P14` (2) verbatim. This is the narrow fix that greens the gate and leaves
  the finding alive, and `H-b55-1` is the record of what that costs.
- **(ii) Nobody reads `OLLAMA_HOST`, ever.** Tightest; blocked as measured above.
- **(iii) SHIPPED.** The appliance resolves its endpoint **once**, in one function, **for every half**.
  `SC_OLLAMA_ENDPOINT` wins. `OLLAMA_HOST` is a last-resort *input to that one resolution* — not a second
  spelling of the endpoint — it is **logged** when adopted, and the resolved value is handed to the spawned
  seam under the appliance's own name with the alias stripped from the child's environment. **After it, the
  two halves cannot disagree under any environment**, which is the row's harm removed rather than narrowed.

(iii) is not a widening of the trust model: anyone who can export `OLLAMA_HOST` into this appliance's launch
environment can export `SC_OLLAMA_ENDPOINT`, which the Go half has obeyed since it shipped. What changes is
that a pre-existing `OLLAMA_HOST` now moves the appliance **visibly and whole** instead of silently
splitting it in two. **The cost is real and it is `H-b56-2`.** With `H-b56-1`'s remediation landed, the
fallback becomes deletable and (ii) becomes available — that is the shape I would rather ship.

## 4. WHAT I DID *NOT* DO, SAID OUT LOUD

- **No dimension pin on the embedding vector.** The row names it (`dim=3` where `nomic-embed-text` is
  768-dimensional). `G-RH-f`'s own control host returns a 3-vector *deliberately* — its comment says *"what
  a stand-in returns is the stand-in's business"* — so a dimension pin reds clause 0/a. With the redirect
  refused, no PEER can plant a vector any more. `H-b56-3`.
- **No curated environment allow-list for the child.** Everything but the two endpoint names is inherited.
  A hand-written list of the variables the interpreter, the sqlite driver and the operator's box need would
  fail closed in the worst way — an unrunnable pipeline — on every name its author did not think of, which
  is `24SPILL-P12`'s law pointed at an environment instead of a syntax.
- **No change to `scripts/run.sh`.** Its direct pre-launch ingest already inherits whatever
  `SC_OLLAMA_ENDPOINT` the operator set, and `run.sh:35`'s default is the same literal. Guard the diff.
- **No gofmt sweep.** `cmd/scd/verbs_prod.go` is not gofmt-clean **and was not at `40422385` either** —
  measured, because `gofmt -l` exits 0 either way (standing gotcha): `git show HEAD~1:cmd/scd/verbs_prod.go
  > /tmp/vp_parent.go && gofmt -l -e /tmp/vp_parent.go` **names the file**. One of the 40 pre-existing.
  `gofmt -d` shows the only complaint is an import ordering my diff does not touch.

## 5. WHERE I THINK THE CONTRACT OR THE GATE IS WRONG

**`CONTRACT.md` §4c's property row for P14 (the environment) is narrower than the row it gates, and the
gate is narrower still.** The frozen property is *"With `SC_OLLAMA_ENDPOINT` naming the engine and the
ambient `OLLAMA_HOST` naming somewhere else, the drift host receives nothing — and the pinned host receives
the request."* That is **precedence**. The row's fix shape is **pinning**. A product in which `OLLAMA_HOST`
steers the Python half whenever no pin is set satisfies the contract completely and leaves
`24SPILL-P14` (2) alive on every unpinned box — and `scd` launched by launchd rather than by
`scripts/run.sh` is unpinned. **I am not asking for the property to be widened without a way to measure it:
the four-line arms 0–3 change in §3 is what makes the wider property gateable, and the contract row can
then say `OLLAMA_HOST` moves nothing.** Recorded here with the argument; the reviewer lands the row.

**And one thing the contract says that I want to agree with in writing.** §4c: *"THE GATE DOES NOT SAY WHERE
THE PIN IS APPLIED. The spawning Go handler may compose the child's environment; the seam may read the
appliance's own configured endpoint. Both green."* I did **both**, and not for belt-and-braces: they are
different obligations. The handler composing the environment is what makes the *appliance's* decision reach
the child; the seam reading only `SC_OLLAMA_ENDPOINT` is what makes that decision the *only* one available
to it. Either alone leaves a hole — the first leaves `embed.py` steerable by anything else that spawns it
(`scripts/run.sh:139` does), the second leaves the daemon's own resolution unconnected to the seam.

## HOLES

**`H-b56-1` — THE TIGHTEST FIX FOR `24SPILL-P14` (2) IS NOT AVAILABLE WHILE `G-RH-f` ARMS 0–3 CONFIGURE THE
SEAM THROUGH `OLLAMA_HOST`.** §3, with the measurement and the four-line remediation. **This is the
highest-value item in this report**, and it is the same shape as `H-b55-1` pointed the other way: there,
the gate did not measure a property the fix needed; here, the gate's *fixture* depends on the very knob the
fix must remove. **A GATE'S CONFIGURATION CHANNEL IS PART OF ITS PERIMETER, AND IT CAN BE THE DEFECT'S.**

**`H-b56-2` — THE ADOPTION FALLBACK IS A REAL COST AND I AM NOT HIDING IT.** Under the shipped shape an
ambient `OLLAMA_HOST` on an unpinned box now moves the WHOLE appliance — reasoning and guard included —
where before it moved only the ingest seam. Wider blast radius, in exchange for the halves never
disagreeing and for the adoption being logged (the row's complaint is that nothing *"sets, pins, detects or
records it"*). It does not widen the trust model. `H-b56-1`'s remediation makes it deletable, and I would
delete it.

**`H-b56-3` — `embed.py`'s VECTOR CHECK IS STILL `isinstance(vec, list) and vec`, AND THE GATE FORBIDS
TIGHTENING IT.** §4. A misconfigured `SCD_EMBED_MODEL` or a wrong-model endpoint still yields a corpus
whose retrieval index is a vector of the wrong dimension, committed with no complaint. **Ungated.**

**`H-b56-4` — `SCD_EMBED_MODEL` IS A FOURTH ENVIRONMENT KNOB WITH NO GO COUNTERPART.** `embed.py:34` reads
it; nothing in this tree sets, pins, detects or records it; the signed loadout names the reason and guard
models and **not the embed model**. It cannot move the destination, so it is outside `24SPILL-P14` — but it
decides what the corpus's retrieval index *means*, and `provision_ingest.go` now composes the child's
environment, which is exactly where a pin for it would go. **The census `G-RH-g` performs over destinations
has no counterpart over MODELS.**

**`H-b56-5` — THE PYTHON HALF HAS NO `core/opaque`, AND `ingestion/withhold.py` IS NOT ONE.** That package's
whole argument is that the discrimination must be carried by a **TYPE** — the value in a closure, `reflect`
seeing a code pointer, every renderer that has never heard of it getting the same nothing — *because a rule
in a comment does not stop the defect*; `24SPILL-P1` was written by a builder who had just read the
contract, and `24SPILL-P5` measured 128 of 246 cells disclosing through a wall one method wide. Here the
discrimination is carried by the **CALL SITE**: nothing stops a future line in `embed.py` from formatting
the exception directly, and no gate would see it — `G-RH-f` drives the two malformations it knows. **The
symmetric fix is a Python `opaque` whose value is unreachable, and a gate over `ingestion/`'s message
composition rather than over two fixtures.**

**`H-b56-6` — `G-RH-f`'s CONTROL ARM CAN BE SATISFIED BY THE BOX'S REAL OLLAMA, AND ONLY ITS SECOND CHECK
NOTICES.** Measured in §3: under a seam pointed at the default, the control arm's `status/100 == 2 &&
staged` check passed because this machine has a resident embedder. `ctrlHits == 0` caught it. **This is a
credit, not a defect** — but it means the gate's first check is not load-bearing on a provisioned box, and
if a future edit ever relaxes the hit/mission check to keep an arm working, clause 0/a becomes decorative
on exactly the machines where the exam is run. Recorded so nobody relaxes it without knowing.

**`H-b56-7` — `ingest.py`'s BROAD CLAUSE MAKES THE PIPELINE'S OWN BUGS UNDIAGNOSABLE FROM THE OPERATOR'S
CHANNEL, AND THAT IS THE RIGHT TRADE ONLY BECAUSE OF WHERE THE OTHER CHANNEL GOES.** A genuine defect in
`corpus.py` or `screen.py` now reaches the operator as *"stopped on a failure it does not classify
[withheld: N bytes, <handle>]"*. The detail is on stderr, which `provision_ingest.go:114` wraps in
`opaque.Wrap` — so it is withheld from the durable log too, and only `lastLine(Reveal())` is published.
**Net: that detail is now written nowhere a developer can read it.** `24SPILL-P1` routed the disclosure
choice to the operator and this is a consequence of the resolution they took; I am recording it rather than
quietly reinstating a diagnostic channel the row closed.

**`H-b56-8` — NOTHING DRIVES THE `scripts/run.sh:139` SPAWN SITE.** `G-RH-g` censuses it — `scripts/run.sh`
is declared in `declaredUnspawnedInterpreted()` as the operator's launcher — and `G-RH-f` drives the OTHER
spawn site, `provision_ingest.go`. So the pre-launch ingest path is *inside the census* and *not driven*,
which is `H-r53-3` at a site the contract's §7 sentence about seam-granularity does not obviously cover
(this is a second SPAWN SITE, not a second file inside one closure's directory). The pin reaches it via
inheritance rather than via composed environment, so the two paths are pinned by **different mechanisms**
and only one of them has a gate.

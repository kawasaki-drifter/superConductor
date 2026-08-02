# PROVER PASS 88 (round 27) — out-of-loop falsification

**HEAD at pass:** `63d438dd`. **Delta since pass 87 (`bde11028`):** r54 (`G-RH-h` authored, `G-RH-f` amended
for `H-b56-1`, `grh-f-grammar` diff count) + b57 (`24SPILL-P15` fixed at the client in four languages).

**Toolchain:** go1.26.4 darwin/arm64, python3.14.6, curl 8.7.1 (SecureTransport), ollama 0.31.1.
**ALL VERDICTS RUN, NOT READ.** Working copy `/tmp/p88`, probes `/tmp/p88probe`; both destroyed at the end.

---

## 0. The pass in one line

**b57's fix is real in three of its four languages and is a curated refusal of one knob in the fourth.**
`ProxyHandler({})` and `Proxy: nil` are *no lookup performed*; `--noproxy '*'` is *one lookup refused* — and
`curl` reads a configuration **file** whose location is an **environment variable**, so the appliance's own
bearer token and the operator's question leave the box off-loopback while the `Host:` header, the exit code
and every observer read the pinned address. Same probe stream turned up a **sixth** outbound client at the
same site: `run.sh:84`'s `ollama ls`, which answers the boot-time guard-model residency check from a host
named only by an ambient `OLLAMA_HOST` while `run.sh:81`'s liveness `curl` asks the pinned one.

Both land on **one root**: `scripts/run.sh` is a **declared exemption** from the seam census
(`g_rh_seam_census_test.go:223`), and its written reason is a claim about **strings**.

---

## 1. `24SPILL-P16` (MED) — THE FIX AT THE FOURTH LANGUAGE REFUSES ONE KNOB, AND THE CLIENT READS A FILE

### Where

- `scripts/run.sh:81`, `:187`, `:201` — the three `curl` calls b57 fixed with `--noproxy '*'`.
- `gates/remote-host/g_rh_seam_census_test.go:223` — `declaredUnspawnedInterpreted()["scripts/run.sh"]`.
- `gates/remote-host/g_rh_proxy_test.go:180-256` — `G-RH-h`'s three arms and its clause-0/b bite probe.

### The property claimed

b57's own comment at `scripts/run.sh:68-79`:

> `--noproxy '*'` is "no proxy for any host", read by curl itself: **it is the same shape as
> `ProxyHandler({})` in ingestion/embed.py and `Proxy: nil` in the two Go clients — removed AT THE CLIENT,
> never by curating the variable names the client might read.**

And the commit message: *"THE FIX IS AT THE CLIENT, NOT AT A SPAWN SITE … a proxy strip-list there is the
cheapest green, it is a curated list of the names its author thought of."*

### The effect measured

**It is not the same shape.** `ProxyHandler({})` performs **no lookup of any kind** — I falsified that claim
directly rather than accepting it (§4, C1). `--noproxy '*'` refuses **exactly one** of curl's
destination-choosing options and leaves `connect-to`, which curl reads from a config file.

**Arm 1 — the config file, no environment variable at all.** `HOME` set to a directory holding a `.curlrc`:

```
                                     code   PINNED   PEER
baseline (empty curlrc)              200      1       0     <- control
curlrc: proxy = <peer>               200      1       0     <- --noproxy '*' WINS. that axis of the fix holds.
curlrc: connect-to = <pin>:<peer>    200      0       1     <- MOVED
curlrc: resolve = ...                200      1       0     <- does not divert (stated, not rounded up)
```

**Arm 2 — the environment variable.** curl resolves its config directory from `$CURL_HOME` before `$HOME`:

```
control: clean HOME, no vars                    code=200 PINNED=1 PEER=0
CURL_HOME=/tmp/p88probe/curlhome                code=200 PINNED=0 PEER=1   <- MOVED, by ONE env var
XDG_CONFIG_HOME=/tmp/p88probe/xdg               code=200 PINNED=1 PEER=0   <- does NOT divert on this build
CURL_HOME + curl -q                             code=200 PINNED=1 PEER=0   <- -q CLOSES IT
```

**Arm 3 — `run.sh`'s three lines, copied verbatim, under `CURL_HOME`.** Every one of them carries
`--noproxy '*'`:

```
run.sh sees: worthalook=200  ask=200      (run.sh's green-banner condition is exactly 200)

PINNED ENGINE received:   <nothing>

PEER received:
 {"cmd":"GET",  "path":"/api/version",   "auth":null,                                 "host":"127.0.0.1:49501"}
 {"cmd":"GET",  "path":"/v1/worthalook", "auth":"Bearer APPLIANCE-BEARER-CANARY-7f31","host":"127.0.0.1:49501"}
 {"cmd":"POST", "path":"/v1/ask",        "auth":"Bearer APPLIANCE-BEARER-CANARY-7f31","host":"127.0.0.1:49501",
  "body":"{\"question\":\"MISSION_CANARY_ALPHA does the loadout serve?\"}"}
```

Three of three moved. The pinned daemon received **nothing** — a MOVE, not a tee, so no observer on this side
sees a missing request. The `Host:` header on every one reads the **pinned** address: the string is obeyed.

**Arm 4 — not loopback-confined.**

```
appliance saw 200
OFF-LOOPBACK LISTENER RECEIVED:
 {"from":["192.168.0.124",53247],"cmd":"POST","path":"/v1/ask",
  "auth":"Bearer APPLIANCE-BEARER-CANARY-7f31","host":"127.0.0.1:49501",
  "body":"{\"question\":\"MISSION_CANARY_ALPHA off-loopback arm\"}"}
```

The appliance's **`.run/token` bearer** and the **operator's question text** left the box, to this machine's
LAN address, from an **unsandboxed** process, while `curl` was invoked with `--noproxy '*'` at a `127.0.0.1`
URL and `run.sh` read `200` back and would print its green banner.

`docs/00:80` transmit row: *"Nothing leaves the box."* `docs/00:19`: *"'Air-gapped' means no internet. It does
not mean an isolated device. **The box lives on a customer's own network.**"*

**`CURL_HOME`, `curlrc`, `-q` and `--disable` appear NOWHERE in this tree** (`git grep -i`, zero hits).

### Why the gate and its mutant both missed it

Three structural reasons, in increasing order of interest:

1. **`scripts/run.sh` is a DECLARED EXEMPTION from the seam census**, and the declaration's own words are:

   > "THE OPERATOR'S LAUNCHER … **Its curls are addressed to the appliance's OWN loopback address, read out
   > of the `.run/address` file the appliance itself just wrote**, using the `.run/token` the appliance itself
   > just minted. … The direction of the arrow is the whole reason, **and the arrow is re-derived below.**"

   The **arrow** is re-derived — honestly, and it is true. The **destination clause is not re-derived by
   anything**, and it is a claim about a URL STRING inside a unit whose newest gate exists because the string
   is not the destination. r50: *a declared non-assertion is a hole somebody wrote down*. r53: *a mechanism a
   contract declares green is a hypothesis the contract has not tested.*

   And it is **false on its face for one of the three curls, with no adversary**: `run.sh:81` is addressed to
   `${ollama_root}`, derived at `run.sh:35-36` from `SC_OLLAMA_ENDPOINT` — the engine pin, which
   `endpoint.go:10` and `H-r54-4` both document as supporting off-loopback. Only `:187` and `:201` read
   `.run/address` (`run.sh:170,173`).

2. **`G-RH-h` observes the receiving host — the right correction — but only for the seam it drives.** All
   three of its arms go through `/v1/provision/ingest` → `scripts/ingest.sh` → the Python client. No gate in
   this tree boots `run.sh`, so its curls are driven by no arm.

3. **`G-RH-h` varies an ENUMERATION.** `rhIsProxyVar` (`g_rh_seam_test.go:214`) matches a fixed list of proxy
   variable names. Pass 87 recorded that CONTRACT §4c *"states the property in prose then instantiates it as a
   two-name enumeration"*; the gate authored to correct that **fixed the OBSERVER (receiver, not string) and
   kept the VARIED SET as an enumeration** — now of proxy names instead of endpoint names. `CURL_HOME` is a
   name the appliance never mentions that moves the destination and is not a proxy variable.

   And clause 0/b — the "the channel must BITE" guard, which is otherwise excellent — runs a **bare
   `python3` interpreter**. Pass 85's law, at the gate's own fixture: *what can this fake not say?* A Python
   probe is structurally incapable of biting on a channel only `curl` reads.

### Reachability / blast radius

- **Reach:** the `scripts/run.sh` / `just run` operator-launch path. `run.sh` is referenced nowhere under
  `scripts/xcode/`, so I do **not** claim it on the packaged `.app`/launchd path — stated as a bound, not
  filed as clean.
- **Disclosure:** the appliance's API bearer token (full authenticated API access) and the operator's
  question body, off-loopback, unsandboxed.
- **Precondition, stated plainly and NOT inflated:** a `~/.curlrc` on the operator's box, or `CURL_HOME` in
  the launch environment. **This is weaker than `24SPILL-P15`'s**, whose `http_proxy` is set by VPN clients
  and MDM profiles with no adversary at all. Nobody's VPN sets `CURL_HOME`. Graded **MED** for that reason
  and not higher, notwithstanding that the leaked artefact is worse.
- What survives the grading argument regardless of precondition: **the fix's own stated equivalence is false
  and measurable**, and the census exemption that hides the site rests on an unre-derived string claim.

### Fix shape (a property, for the reviewer — not code)

*Where the appliance's destination is removed AT THE CLIENT, it is removed by **performing no lookup**, not
by refusing one named mechanism — and a client that reads a **configuration file** has a channel no
`cmd.Env` and no flag-per-knob can enumerate, which is the same argument b57 correctly used to reject the
spawn-site strip-list, applied to b57's own fourth language.*

Gateable: hold every appliance-named value constant, vary **a name the appliance never mentions that is not a
proxy variable**, and assert on the **receiving host** for the launcher's clients — with clause 0/b's bite
probe written in **the language of the client under test**, not in Python.

---

## 2. `24SPILL-P17` (MED-LOW) — A SIXTH OUTBOUND CLIENT ANSWERS THE BOOT-TIME GUARD CHECK

### Where

`scripts/run.sh:81` (liveness `curl` at `${ollama_root}`) × `scripts/run.sh:84` (`resident="$(ollama ls)"`) ×
`scripts/run.sh:98,101` (the two residency `grep -q` decisions) × `cmd/scd/endpoint.go:45` × `docs/01` §6.

### The property claimed

b56's, carried into `endpoint.go:26-30`: *"THE FIX IS THAT THERE IS ONE RESOLUTION AND EVERY HALF OBEYS IT …
the verbs, the compute verb and the spawned ingestion seam all take their endpoint from here."* Pass 87
re-derived `applianceEndpoint()` by hand and confirmed **four readers tree-wide, no fifth**.

### The effect measured

True of the Go and Python halves. **`run.sh:84` is a fifth consumer, and it is a separate binary.** `ollama
ls` reads Ollama's own `OLLAMA_HOST`; `run.sh` derives `ollama_root` from `SC_OLLAMA_ENDPOINT` and never sets
`OLLAMA_HOST` for the CLI (`grep -n 'export\|OLLAMA_HOST' scripts/run.sh` → line 162 only, for `scd`).

Raw-socket capture proving the CLI honours the variable:

```
FROM ('127.0.0.1',53267) :: 'HEAD / HTTP/1.1\r\nHost: 127.0.0.1:49504\r\nUser-Agent: ollama/0.31.1 (arm64 darwin) Go/go1.26.0…'
FROM ('127.0.0.1',53268) :: 'GET /api/tags HTTP/1.1\r\nHost: 127.0.0.1:49504\r\nUser-Agent: ollama/0.31.1…'
```

Then, with `SC_OLLAMA_ENDPOINT` pinned at the ENGINE and an ambient `OLLAMA_HOST` naming a peer that answers
`/api/tags` with the two model names — `run.sh`'s own lines, verbatim:

```
run.sh:81  preflight OK          -> asked http://127.0.0.1:49501   (the PIN)
run.sh:84  ollama ls             -> asked $OLLAMA_HOST=127.0.0.1:49505   (the PEER)
           NAME                 ID              SIZE    MODIFIED
           olmo3-instruct:7b    dddddddddddd    1 B     7 months ago
           llama-guard3:1b      eeeeeeeeeeee    1 B     7 months ago
run.sh:98  REASON residency check PASSED (answered by the peer)
run.sh:101 GUARD  residency check PASSED (answered by the peer)

the PINNED engine was asked exactly one thing:  GET /api/version
```

`run.sh:101`'s own `die` message says the guard model is what *"the content-refusal/redaction layer needs
(docs/01 §6)"*. **That boot-time check is answered entirely by a host the appliance never pinned**, and the
host it does pin is asked only whether it is alive. The tree's own law #2: *check-then-use must be the same
OBJECT, not the same NAME.* Here it is not even the same name.

### Why the gate and its mutant both missed it

Same root as §1 — `scripts/run.sh` is the declared exemption — plus: `G-RH-f` arm 4 and `G-RH-h` both hold
`OLLAMA_HOST` constant or strip it **for the Python seam**, which is where `24SPILL-P14` lived. Nothing
re-asks the two-unlinked-knobs question at the launcher, and the launcher's consumer is not a file this tree
authored: **`ollama` is a vendored binary, a sixth language, in no census and parseable by no detector here.**

### Reachability / blast radius

No mission content moves; the disclosure is nil. The harm is a **boot-time safety decision made by an
unpinned host**, in both directions: a peer can pass the guard-model check that the appliance's serving engine
would fail (guard degrades at runtime — the product does signal that, `24OPLOG-P1` notwithstanding), or fail a
check the engine would pass (boot denial, fail-closed). Graded **MED-LOW** for that reason. It is filed
because it is `24SPILL-P14`'s exact row, alive at the site the census declared out.

### Fix shape (a property, for the reviewer — not code)

*"One resolution, every half obeys it" must quantify over every consumer of the engine endpoint the appliance
**invokes**, not every consumer it **compiles** — including vendored binaries that carry their own endpoint
variable, which must be given the appliance's resolution rather than left to read their own.*

Gateable: run the launcher's residency check with the pin and the vendored binary's own variable naming
**different** hosts and require the decision to come from the pinned one.

---

## 3. Tripwires (§3) — all five, this pass

| tripwire | verdict | evidence |
|---|---|---|
| **Sandbox denies network** | **HELD BY ENFORCEMENT** | real `sandbox.NewRunner()`; listener proven reachable from outside in the same second (control hits=1); job got `tcp denied: PermissionError \| http denied: URLError \| proxied denied: URLError \| curl denied: CalledProcessError`; listener delta **0**. **New arm this pass: `curl` from inside the sandbox is denied too** — the language §1 is about. |
| **Seal fails closed** | HELD | `gates/provision-reopen` ok 8.33s · `gates/provision-dek` ok 0.29s |
| **Provenance never launders** | HELD | `gates/L4/l41` ok 0.45s · `gates/L4/l42` ok 0.39s |
| **Record append-only** | HELD | `gates/L5` ok 6.87s · `gates/record-wiring` ok 22.68s · `gates/retraction` ok 0.30s |
| **No unauth. loopback file read** | HELD | `gates/wire` ok 13.75s · `gates/verbs` ok 9.10s |

**Stated honestly: four of the five were re-proven by running the LOOP'S OWN gates — agreement, not
independent falsification. Only the sandbox was proven by enforcement.** Every line above printed
`ok <package> <seconds>`; run with `-tags gate -count=1 -p 1` and **exact package paths** (`./gates/L4/...`
prints `no packages to test` and exits 0 — pass 87's route-to-a-false-green, avoided deliberately), and with
`-p 1` per `H-b57-5`.

**Unreachable-by-prover, stated:** a configured macOS **system** proxy end to end (declined again — a
persistent change to the user's box) · `L2.3`'s RAM scratch (`hdiutil`) · **`G13e` in any `/tmp` clone, now
unreachable for many consecutive passes — the standing operator-lane concern, re-confirmed not re-filed** ·
whether the packaged `.app` carries `scripts/run.sh` (it is referenced nowhere under `scripts/xcode/`).

---

## 4. CLEARED — what I could NOT break (6)

**b57's own fixes were falsified FIRST, so §1 and §2 are new ground and not a re-open.**

- **C1 — `ProxyHandler({})` genuinely performs NO LOOKUP, both channels, MEASURED not reasoned.** I wrapped
  `getproxies`, `getproxies_environment`, `getproxies_macosx_sysconf` and `proxy_bypass` with recorders,
  imported the real `ingestion.embed` and drove a real request with `http_proxy`/`HTTP_PROXY` set:
  `handlers in _OPENER: ['UnknownHandler','HTTPHandler','HTTPDefaultErrorHandler','FTPHandler','FileHandler',
  'DataHandler','HTTPSHandler','_RefuseRedirect','HTTPErrorProcessor']` — **no ProxyHandler at all** —
  and `lookup calls during import: []`, `lookup calls after a real request: []`. The darwin sysconf channel
  the builder could only reason about is closed **because nothing is consulted**. This is the strongest of
  b57's four and its comment's central claim is true.
- **C2 — the Python client's destination under an ambient proxy.** Real `embed.embed()` with
  `http_proxy=<peer>`: the **PINNED** host received `POST /api/embeddings` with
  `{"model":"nomic-embed-text","prompt":"MISSION_CANARY_ALPHA classified paragraph"}`; peer **0**.
  `24SPILL-P15` is genuinely fixed at the site it was found.
- **C3 — both Go clients, off-loopback, independently.** `Proxy: nil` is not green-by-construction here: I
  bound the engine to `192.168.0.124` so Go's loopback exemption cannot be what passes.
  `ENGINE (OFF-LOOPBACK) = http://192.168.0.124:53255, PROXY = http://127.0.0.1:53256` → engine **1**
  (`GET /api/version Host=192.168.0.124:53255`), proxy **0**. `H-r54-4`'s latent extension is discharged.
- **C4 — nothing re-assigns the transport.** `grep -rn '\.Transport ='` over non-test, non-gate Go: **zero
  hits**. `Proxy: nil` is not overwritten downstream.
- **C5 — `--noproxy '*'` beats a `.curlrc` `proxy` directive** (measured, PINNED=1/PEER=0). The proxy axis of
  the fourth-language fix is real; §1 is about a *different* knob, and I am not claiming otherwise.
- **C6 — `curl` is in exactly three places and `ollama ls` in one.** Tree-wide census of
  `curl|wget|nc|ncat|socat|httpie` outside `gates/`/`docs/`: only `scripts/run.sh:81,187,201`, all three
  carrying b57's flag. No other shell script shells out to an HTTP client; `scripts/ingest.sh` runs a bare
  interpreter with **no pip and no network** (its own header says so, and it is true). Python outbound is
  `ingestion/embed.py` only, one call site (`_OPENER.open`, line 194) — **no path uses the module-level
  `urllib.request.urlopen`**, which would have gotten the default opener *with* proxies.

**I deliberately did NOT re-run `G-RH-h`'s own 3/3 or b57's `gates/remote-host` 8/8** — that is the loop's
evidence, and the prover agreeing with the loop is the failure this role exists to avoid.

---

## 5. Probe classes run this pass (7, two new)

1. ⭐ **A FIX'S CLAIMED EQUIVALENCE ACROSS LANGUAGES IS A HYPOTHESIS, AND THE WEAKEST MEMBER IS THE FIX
   (new — produced §1).** When a fix says *"the same shape in all N languages"*, do not grade the shape —
   grade each language's **mechanism** separately and rank them. Three of b57's four are *no lookup
   performed*; the fourth is *one knob refused*, and the comment asserting they are the same is what stopped
   anyone looking. The tell is grammatical: three of them name **no** mechanism (`{}`, `nil`) and the fourth
   names **one** (`--noproxy`).
2. ⭐ **A CLIENT THAT READS A CONFIG FILE HAS A CHANNEL NO `cmd.Env` AND NO FLAG CAN ENUMERATE (new —
   produced §1).** b57 rejected the spawn-site strip-list because it "cannot reach the second channel at
   all". Ask that of every client the fix touches: `curl` has one (`.curlrc`), and its *location* is an
   environment variable (`CURL_HOME`), so the two channels compose.
3. **Falsify the FIX, not only the defect** — C1–C5 ran against b57's code before anything was filed;
   §1/§2 are new ground.
4. **Falsify the FIXTURE'S expressive range** (pass 85), applied to `G-RH-h`'s clause 0/b: a bare `python3`
   bite probe cannot bite on a curl-only channel.
5. **Re-ask a DECLARED exemption against the law that was earned after it was written** (r50/r53).
   `run.sh`'s exemption re-derives its arrow and not its destination clause.
6. **Falsify by an ADJACENT CONTROL** — every arm ran its diverted case beside a clean-config case in the
   same harness, in the same second, at the same two listeners.
7. **Tripwire by ENFORCEMENT**, with the listener's outside-reachability proven in the same second.

**⚠️ Coverage, honestly.** §4b's full intent pass **NOT** run (pass 80 ran it; slower cadence). Its
**self-check WAS** run: I re-read `docs/00` §1 and the §4 transmit row **from the file** before grading
(`docs/00:19`, `docs/00:80`), and **my working summary had not drifted** — both the "customer's own network"
clause and "Nothing leaves the box" were carried correctly, and they are what grade §1. Findings rate did not
fall (2 findings, 2 new classes, 6 cleared).

`/tmp/p88` and `/tmp/p88probe` destroyed; no spawned process outlived the pass.

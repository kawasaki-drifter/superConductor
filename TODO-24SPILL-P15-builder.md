# TODO — `24SPILL-P15` (builder, b57)

*Unit `gates/remote-host`. Gate `G-RH-h` (`g_rh_proxy_test.go`), contract §4e. Parent `0568c808` (REVIEW r54).*

**THE ROW.** *THE APPLIANCE'S PIN NAMES A URL AND `urllib` CHOOSES THE SOCKET.* `ingestion/embed.py:103`
builds its opener with `build_opener(_RefuseRedirect())`, which KEEPS the default handler set, and the
default set contains `ProxyHandler`. `ProxyHandler()` with no argument calls `getproxies()`, which on darwin
is `getproxies_environment() or getproxies_macosx_sysconf()`. The redirect refusal sits BELOW the proxy
decision and never sees it. **Go's `useProxy` exempts loopback; Python's `proxy_bypass` does not.**

**FIX SHAPE (the row's own words, and the gate repeats it):** *the appliance's destination is the SOCKET it
opens, not the URL it composes — for every outbound client it ships, in every language, the host that
receives the bytes must be the host the single resolution named, under any ambient environment and any
box-level network configuration; re-targeting below the call site is removed **AT THE CLIENT BY
CONSTRUCTION**, never by curating the values it might read.*

**MEASURED RED AT HEAD, ALL THREE ARMS**, before a line was written:

```
$ go test -tags gate -count=1 -run TestGRHh ./gates/remote-host/     FAIL 2.155s
  arm 3 (scripts/ingest.sh): PINNED host 0 request(s); ambient-proxy host 1 request(s), 220 body byte(s),
  mission text present: true; the run reported exit 0, staged=true
```

---

## THE CLASS, CENSUSED BEFORE THE FIX (⭐ a fix at one site is a hypothesis about a CLASS)

The row says *every outbound client it ships, in every language*. So the first act is the census, not the
edit. What this tree ships that originates an outbound HTTP request:

| # | client | language | proxy mechanism | exempts loopback? |
|---|---|---|---|---|
| 1 | `ingestion/embed.py` | Python | `urllib` default `ProxyHandler` → `getproxies()` | **NO** — the finding |
| 2 | `services/inference/ollama.go` | Go | `http.DefaultTransport.Proxy = ProxyFromEnvironment` | yes, today, **only while the endpoint is loopback** |
| 3 | `services/guard/content_ollama.go` | Go | same | same |
| 4 | `scripts/run.sh` `curl` ×3 | shell | curl reads `http_proxy`/`HTTP_PROXY` | **NO** |

(1) is the gate's subject. (2)/(3) are `H-r54-4`: *declared, not covered* — green by the standard library
at a loopback endpoint, and the row's LATENT EXTENSION is that `SC_OLLAMA_ENDPOINT` off-loopback makes all
three proxy, Go included. **The reviewer wrote the discharge condition down: *"a fix at the CLIENT in all
three languages discharges this; a fix that satisfies `G-RH-h`'s three arms does not."*** (4) is mine — the
census turned it up and no row names it; `run.sh:174`/`:188` carry the appliance's **bearer token** in a
header and `run.sh:68` probes the engine, all through `curl`, which honours `http_proxy` with no loopback
exemption.

## WHAT IS EXPLICITLY **NOT** THE FIX

**A proxy strip-list at `cmd/scd/provision_ingest.go`.** It is the cheapest green on arms 1–2 and the gate
names it as not-green three separate times; `H-r54-2` says the reviewer will write it as a MUTANT. It is a
curated list of the names its author thought of (`24SPILL-P12`'s law at an environment), it is fail-OPEN on
every other, it does not run at all at `scripts/run.sh:139` (arm 3), and no `cmd.Env` can reach darwin's
system-configured proxy (`H-r54-5`). **`provision_ingest.go`'s env composition is not touched by this pass.**

---

## THE WORK, IN ORDER

**ALL NINE DONE — `22e96c8b` + `a9e73c9c`. `G-RH-h` GREEN 3/3, unit 8/8, tree 61 ok / 1 FAIL (A03=14).
See `REPORT-24SPILL-P15-builder.md`; its eight HOLES are the output that matters. FOUR MUTANTS ROTTED
(`grh-e-rt`, `grh-f-render`, `grh-f-grammar`, `grh-f-opener`) — all in this unit, all reported, none
repaired: they are the reviewer's file. Rot debt 6 → 10.**

- [x] **1. `ingestion/embed.py` — install an explicitly EMPTY proxy configuration in the opener.**
      `build_opener(urllib.request.ProxyHandler({}), _RefuseRedirect())`. `build_opener` skips a default
      class when an instance of it is passed, so the inherited `ProxyHandler` is REPLACED, not supplemented.
      `ProxyHandler.__init__` only calls `getproxies()` when `proxies is None`; `{}` is not `None`, so
      **neither the environment nor `getproxies_macosx_sysconf()` is ever consulted** — one edit covering
      both channels, which is why it is at the client and not at a spawn site. *Blocks: the gate.*
- [x] **2. `services/inference/ollama.go` — an explicit `Transport` with `Proxy: nil`.**
      `http.DefaultTransport.(*http.Transport).Clone()` keeps the pool/dial defaults; `Proxy = nil` is
      "never proxy", by construction, at the client. Discharges half of `H-r54-4`.
- [x] **3. `services/guard/content_ollama.go` — the same, stated the same way.** Two files deliberately,
      not a shared helper: b54 measured that ⭐ **a shared home for a class can red the very census that
      defines the class**, and `G-RH-a`'s perimeter is *packages that import an outbound-capable package*.
      b55 set the precedent (`transportFailure` at both call sites); b56 duplicated the endpoint literal
      for the same reason.
- [x] **4. `scripts/run.sh` — `--noproxy '*'` on all three `curl` calls.** Same property, fourth language.
- [x] **5. RUN THE GATE.** `go test -tags gate -count=1 -run TestGRHh ./gates/remote-host/`
- [x] **6. FALSIFY EACH HALF ALONE** before believing the green (⭐ *falsify the narrow fix before you
      write the wide one*, b55): revert item 1 only and confirm the gate goes RED again, so the green is
      attributable to the edit and not to the box.
- [x] **7. Prove items 2–4 bite on a real violation.** The gate does not cover them (`H-r54-4`, §7). A
      green I cannot demonstrate is a claim, and a claim is not evidence — measure them with my own probe
      at an OFF-LOOPBACK endpoint, before and after, and put the transcript in the report.
- [x] **8. THE WHOLE UNIT, then the tree.** `go test -tags gate -count=1 ./gates/remote-host/` ·
      `go build ./...` · `go test -count=1 ./...`. `G-RH-f` clause 0/a is the one most likely to move.
- [x] **9. `REPORT-24SPILL-P15-builder.md`** with `## HOLES`, and commit `TODO`/`REPORT` explicitly by path
      (`git add -A` has swept the reviewer's untracked gates in twice).

---

## HOLES

*(filled as they are found; the reviewer cannot get this signal any other way)*

- **`H-b57-?`** — `run.sh`'s `curl` calls were found by MY census, not by any gate or row. `G-RH-a`/`G-RH-g`
  compute the perimeter from `go list -deps` + `go/ast` + the Python roster; **a shell script is a fifth
  language and it is in nobody's census.** Fixing it is not the same as gating it.

- **`H-b57-1`** — CONFIRMED and fixed: `scripts/run.sh`'s three `curl` calls, two carrying the bearer token.
- **`H-b57-2`** — a mutant's `grep -qF` precondition matched my COMMENT quoting its anchor. Measured.
- **`H-b57-3`** — `grh-e-rt`'s rot was unavoidable; the shape that avoided it silently no-ops the mutant.
- **`H-b57-4`** — the two Go clients' fix is graded by nothing; `Proxy: nil` is deletable, exam unchanged.
- **`H-b57-5`** — the parallel `./gates/...` sweep gave two different answers over one committed tree.
- **`H-b57-6`/`-7`/`-8`** — the fix is wider than the gate; `file://` handlers left; `exercised` N/A here.

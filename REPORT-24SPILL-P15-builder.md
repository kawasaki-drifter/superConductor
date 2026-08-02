# REPORT b57 — `24SPILL-P15` FIXED AT THE CLIENT IN FOUR LANGUAGES; `G-RH-h` GREEN 3/3

*Parent `0568c808` (REVIEW r54). Commits `22e96c8b`, `a9e73c9c`. Unit `gates/remote-host`. No file under
`gates/` was written, deleted or amended by this pass — `git diff 0568c808..HEAD --stat -- gates/` is empty.*

---

## 1. THE ROW, AND WHY THE FIX IS WHERE IT IS

**`24SPILL-P15` (HIGH): the appliance's pin names a URL and `urllib` chooses the socket.**
`ingestion/embed.py`'s opener was built from the DEFAULT handler set plus a refusing redirect subclass, and
the default set contains `ProxyHandler`. `ProxyHandler()` with no argument calls `getproxies()`; the
redirect refusal sits BELOW the proxy decision and never sees it. **Go's `useProxy` exempts loopback and
Python's `proxy_bypass` does not.**

The row's fix shape, which I took literally: *the appliance's destination is the SOCKET it opens, not the
URL it composes — **for every outbound client it ships, in every language** — removed **AT THE CLIENT BY
CONSTRUCTION**, never by curating the values it might read.*

**SO THE FIRST ACT WAS THE CENSUS, NOT THE EDIT** (⭐ *a fix at one site is a hypothesis about a CLASS*):

| # | client | language | its proxy mechanism | exempts loopback? | fixed |
|---|---|---|---|---|---|
| 1 | `ingestion/embed.py` | Python | `urllib` default `ProxyHandler` → `getproxies()` | **NO — the finding** | `ProxyHandler({})` |
| 2 | `services/inference/ollama.go` | Go | `DefaultTransport.Proxy = ProxyFromEnvironment` | yes, *only while the endpoint is loopback* | `Proxy: nil` |
| 3 | `services/guard/content_ollama.go` | Go | same | same | `Proxy: nil` |
| 4 | `scripts/run.sh` — three `curl` calls | shell | curl reads `http_proxy`/`HTTP_PROXY` | **NO** | `--noproxy '*'` |

(2) and (3) are `H-r54-4`, and the reviewer wrote the discharge condition down: *"a fix at the CLIENT in
all three languages discharges this; a fix that satisfies `G-RH-h`'s three arms does not."* **(4) is not in
any row and is not in any census — I found it by looking**, and two of its three calls carry the
appliance's own bearer token in a header (`H-b57-1`).

## 2. WHAT I DID **NOT** DO, AND THIS IS THE LOAD-BEARING HALF

**`cmd/scd/provision_ingest.go`'s child-environment composition is byte-untouched.** A proxy strip-list
there is the cheapest green on arms 1–2 and it is wrong four ways, each of which the gate or the row says
out loud: it is a curated list of the names its author thought of (`24SPILL-P12`'s law pointed at an
environment); it is fail-OPEN on every other name; **it does not run at all at `scripts/run.sh:139`**,
which composes no environment (arm 3 exists to say exactly this); and no `cmd.Env` can reach darwin's
system-configured proxy (`H-r54-5`). `H-r54-2` reserves it as a MUTANT, and it should stay reserved.

`ProxyHandler({})` closes both channels with one edit **because it performs no lookup at all** —
`ProxyHandler.__init__` consults `getproxies()` only when its argument is `None`, and an empty mapping is
not `None`. That is the difference between refusing a list of names and never asking.

## 3. THE MEASUREMENTS — EVERY ONE RUN, NONE REASONED

**a. The gate, both directions.** RED at HEAD before a line was written, GREEN after, and RED again with
the single `ProxyHandler({})` argument reverted and nothing else — so the green is attributable to the
edit and not to the box (⭐ *falsify the narrow fix before you believe the wide one*).

```
$ go test -tags gate -count=1 -run TestGRHh ./gates/remote-host/
  at 0568c808 ......................................... FAIL  (all three arms)
  after the four edits ................................ ok    2.258s
  with ProxyHandler({}) alone reverted ................ FAIL  (all three arms again)
```

Verbose, so the green is a green that RAN — clause 0/a's control ingested, clause 0/b's bare-interpreter
probe bit on all three arms, and the matrix printed:

```
--- PASS: TestGRHh_TheApplianceTalksToTheHostItsOwnResolutionNamed (1.79s)
  clause 0/b — the channel BITES on "the shipped route, ambient http_proxy"        [×3 arms]
  MATRIX: the appliance's PINNED host: 1 hit(s)     [×3 arms; the ambient-proxy host: 0]
```

and, at HEAD, the same three lines read `PINNED host: 0 · ambient-proxy host: 1, 220 body byte(s),
mission text present: true · exit 0, staged=true`.

**b. `H-r54-4`'s LATENT EXTENSION IS NOW MEASURED RATHER THAN REASONED.** The gate cannot see the two Go
clients (§7 declares them out, correctly — at a loopback endpoint the standard library holds the property
up and an arm would be green by construction). So I drove **the production constructors themselves** —
`guard.NewLlamaGuard(...).Alive/.Classify` and `inference.NewOllamaProvider(...).For(...).Turn(...)` — at
an **off-loopback** endpoint with an ambient `http_proxy`, and counted which listener received the bytes:

```
  engine (OFF-LOOPBACK) = http://192.168.0.124:51188      http_proxy = http://[::]:51189

  WITHOUT Proxy: nil        [PROXY ] GET  http://192.168.0.124:51188/api/version
                            [PROXY ] POST http://192.168.0.124:51188/api/chat
                            [PROXY ] POST http://192.168.0.124:51188/v1/chat/completions
                            guard: ENGINE +0 / PROXY +2      inference: ENGINE +0 / PROXY +1

  WITH Proxy: nil           [ENGINE] GET /api/version · POST /api/chat · POST /v1/chat/completions
                            guard: ENGINE +2 / PROXY +0      inference: ENGINE +1 / PROXY +0
```

The `POST /api/chat` is the content being classified and the `POST /v1/chat/completions` is the prompt plus
the retrieved corpus chunks. **`H-r54-4` is discharged at the client in all three languages.** The probe
program was mine, lived at `b57probe/`, and was deleted before the commit — it is not in the tree.

**c. curl does not exempt loopback either**, so the fourth-language fix is not decorative:

```
  without --noproxy '*'     [PROXY ] GET http://127.0.0.1:51198/api/version   <- absolute-form request line
  with    --noproxy '*'     [ENGINE] GET /api/version
```

**d. The unit and the tree.**

```
$ go test -tags gate -count=1 -v ./gates/remote-host/    ok 4.13s — 8/8 PASS
      G-RH-a  G-RH-b  G-RH-c  G-RH-d  G-RH-e  G-RH-f  G-RH-g  G-RH-h      all PASS
$ go build ./...                                          ok
$ go test -count=1 ./...                                  ok (11 packages, 0 fail)
$ gofmt -e -l  <the two Go files>                         clean
$ sh scripts/mutants.sh --exam-residue                    clean (rc 0)
```

**Tree: 61 ok / 1 FAIL of 62 — A03 only, at its expected 14.** `remote-host` was one of r54's two FAILs
and is now green; A03's fourteen entries are unchanged by this pass (I listed them and diffed the set).

## 4. THE MUTANT ROT — FOUR, ALL MINE, ALL IN `gates/remote-host`, REPORTED AND NOT REPAIRED

⭐ *EVERY FIX IS A CANDIDATE ROT EVENT FOR EVERY MUTANT IN THE TREE, AND NOTHING IN THE LOOP NOTICES.* So I
ran `--verify-applies` **over all 64 units with mutants, one unit per invocation** (the root form checks
nothing and exits 0), from a committed tree:

```
  64 units swept.  2 units with ROT.
    gates/L3/l33      6 rotted   — PRE-EXISTING (the r46/r52 rot debt, all on ResolveCitation's
                                   resolutionCandidates). None of them reference any file this pass
                                   touched. Unchanged at 6.
    gates/remote-host 4 rotted   — MINE, all four.
```

**Rot debt goes 6 → 10.** `--verify-coverage gates/remote-host` now reports **MISSING for `G-RH-e`,
`G-RH-f` and `G-RH-h`**. `G-RH-h`'s was always expected (`H-r54-2`, a mutant cannot be written against a
red gate); the other two are this pass's cost. **These are the reviewer's file and I have not touched
them** — the diagnosis, for each, with what the repair must MEASURE rather than re-point:

| mutant | why it rotted | what re-authoring must preserve |
|---|---|---|
| `grh-e-rt` | it INSERTS `Transport: &withholdingTransport{…}` after `Timeout:` in the guard client's literal, which now already has a `Transport:` key ⇒ **duplicate field, the tree does not compile**. It failed at its own `go build` guard, so it produced no false RED. | The mutation is still exactly expressible and still means what it meant: it must **replace** `Transport: noProxyTransport()` with `Transport: &withholdingTransport{base: noProxyTransport()}`, not add a second key. Wrapping the no-proxy transport rather than `http.DefaultTransport` also keeps `G-RH-h` out of the RED, so the mutant still isolates `G-RH-e`. |
| `grh-f-render` | its **survival** check `grep -qF 'build_opener(_RefuseRedirect())'` — "the redirect refusal is still installed" — is a literal argument list, and the call now takes two arguments. | The property is *the refusal is installed in the opener*, not *the call has one argument*. Re-derive it against the installation, e.g. `_RefuseRedirect()` appearing as an argument to the opener-constructing call. |
| `grh-f-grammar` | the same survival check, same reason. Note this one is **two files** by design (`r54` §4) and neither half is the cause. | as above |
| `grh-f-opener` | its **mutation target** is the old assignment. This is the honest, expected rot: the line it edits no longer exists. Its own header says DO NOT re-point the grep. | The mutation *"the refusal is written and not wired"* is still writable — drop `_RefuseRedirect()` from the two-argument call and leave the class, docstring and `except` arm standing. **And its sibling now exists**: dropping `ProxyHandler({})` instead is the same defect for `24SPILL-P15`, and it is the mutant `H-r54-2` asks for. |

**THE THING THAT NEARLY WENT WRONG HERE IS THE MOST IMPORTANT SENTENCE IN THIS REPORT — see `H-b57-2`.**

## 5. `GATES.md`/`CONTRACT.md` — NOTHING I THINK IS WRONG

§4e specifies the property mechanism-free, names three green mechanisms and one that is not green, and
`G-RH-h` implements exactly that. Clause 0/b in particular is what made this gate worth having: it is the
only reason a reader can tell "the proxy got nothing" from "the channel never bit". I have no correction
to propose, and I did not touch the file.

---

## HOLES

**`H-b57-1` — A FIFTH LANGUAGE, IN NOBODY'S CENSUS: `scripts/run.sh` SHELLS OUT TO `curl` THREE TIMES, AND
TWO OF THOSE CALLS CARRY THE APPLIANCE'S BEARER TOKEN.** `G-RH-a`'s perimeter is `go list -deps` + `go/ast`;
`G-RH-g` extends the census across the Go/Python boundary by rostering the seams a shipped command spawns.
**A shell script that invokes `curl` is outside both**, and curl honours `http_proxy` with no loopback
exemption (measured, §3c). `run.sh:174` and `run.sh:188` send `Authorization: Bearer ${tok}` — the per-run
token read from `.run/token` — so before this pass, on a box with an ambient `http_proxy`, an operator's
`just run` handed that token to a host nothing in this tree named. **I fixed it; nothing gates it**, and a
future `curl` added to any script is invisible again. ⭐ **A CENSUS COMPUTED FROM A LINKER AND AN AST IS A
CENSUS OF THE LANGUAGES THAT HAVE ONE** — pass 86 earned the two-language version of this sentence; this is
the same sentence at a language with neither. Reviewer- or prover-shaped, and it is a real membership hole,
not a style point.

**`H-b57-2` — A MUTANT PRECONDITION THAT IS A SUBSTRING MATCH BINDS TO A COMMENT THAT QUOTES THE LINE IT
TARGETS, AND I MEASURED IT HAPPENING.** This tree's house style is *"what stood here was …"* followed by
the old code, verbatim. I wrote the fix that way. On the first `--verify-applies`, **`grh-f-opener`'s first
precondition PASSED — on my prose** (`grep -qF` is a substring match and my comment contained its anchor
exactly), and its `perl -0777 s///` replaces the FIRST occurrence, which was the COMMENT. It was stopped
only by a *downstream* count check, which reported an unrelated and misleading reason. **In that window the
mutation would have edited a comment, left the code intact, passed its own marker check, and reported
success — `docs/04` #3, a no-op mutant that says it applied.** Two more (`grh-f-render`, `grh-f-grammar`)
were simultaneously being kept **falsely un-rotted** by that same comment: removing it is what exposed
them. I removed the verbatim quote and now spell the constructor without its opening parenthesis, so the
anchor appears 0 times and `build_opener(` exactly once, at the code (`a9e73c9c`). ⭐ **COMMENTS ARE NOT
EVIDENCE — AND A COMMENT THAT QUOTES A MUTANT'S ANCHOR IS WORSE THAN NOT EVIDENCE, IT IS BAIT.** This is a
standing hazard for the whole tree, not a fact about this file: every mutant in `gates/` whose precondition
or survival check is `grep -qF` on a code line can be satisfied by any comment anywhere in that file that
quotes it, and **`--verify-applies` cannot see the difference.** The systematic repair is anchored matching
(`grep -qxF`, as `grh-e-rt` already uses for its call site) rather than substring matching. Reviewer-shaped.

**`H-b57-3` — I COULD NOT AVOID ROTTING `grh-e-rt`, AND THE SHAPE THAT WOULD HAVE AVOIDED IT IS WORSE.**
Assigning `client.Transport = noProxyTransport()` after the literal instead of inside it would have kept
the mutant applying — and would have **silently overwritten the mutant's own transport**, turning
`grh-e-rt` into a no-op that reports success while `G-RH-e`'s certification quietly evaporated. I took the
loud, fail-closed rot instead. Recording it because the choice is not obvious and the wrong one is the
tidier-looking code: **when a fix and a mutant collide, prefer the collision that does not compile.**

**`H-b57-4` — `G-RH-h` CANNOT SEE THREE OF THE FOUR THINGS I FIXED, AND THE TWO GO CLIENTS ARE NOW GREEN BY
A MECHANISM NOTHING RE-DERIVES.** The gate drives the Python seam only. My §3b probe is a builder's test,
so by this project's own rule it counts for nothing — `Proxy: nil` can be deleted from either Go client, or
from both, and the entire 62-unit exam stays exactly as it is now. That is `H-r54-4`'s *declared, not
covered* restated after the fix rather than before it, and it has not improved: the gap needed is a
non-loopback listener, which §5 refuses for hermeticity. **A cheap partial that would bite today:** the
census (`G-RH-a`) already walks every client site with `go/ast` and already knows the `Transport`/
`ProxyFromEnvironment` identifiers — an assertion that every rostered client's `http.Client` names a
`Transport` whose `Proxy` is nil is a source-shape check, which is weaker than an effect check and which
`docs/03` rightly distrusts, **but it is not nothing and it is strictly more than zero.** I am not writing
it; I am naming the hole and what I think its cheapest honest cover is.

**`H-b57-5` — THE `./gates/...` SWEEP IS NOT A RELIABLE TREE MEASUREMENT, AND TWO CONSECUTIVE RUNS
DISAGREED WITH EACH OTHER.** Over the same committed tree: run 1 = `60 ok / 2 FAIL` (`L2.3`, `antipattern`),
run 2 = `59 ok / 3 FAIL` (`L2.3`, `antipattern`, `record-wiring`). Run individually, **`L2.3` and
`record-wiring` are both `ok`** — twice each, at HEAD and at the parent file state. The failures are
`hdiutil` contention (`detach failed - No such file or directory`, `couldn't unmount "(null)"`,
device-number reuse) between packages `go test` runs in parallel, each standing up RAM scratch devices.
**Nothing distinguishes this from a real red at a glance** — `L2.3`'s messages are product-shaped
("the free space on the mission's working volume could not be read") and I initially read them as mine. It
is a **tenth route to a verdict that never ran**, and it points at a FALSE RED like r54's own §7.2 rather
than at a false green. The honest tree number needs per-unit runs, or `-p 1`. Belongs in the operational
gotchas.

**`H-b57-6` — `ALL_PROXY` AND `no_proxy` ARE MOOT AT THE PYTHON CLIENT NOW, AND THAT IS AN ACCIDENT WORTH
STATING.** The gate deliberately asserts only the two spellings the prover measured diverting, and §7
excludes the rest. `ProxyHandler({})` happens to cover **every** name and the system configuration too,
because it performs no lookup — so the shipped fix is wider than the gate that grades it. **That is the
right direction, but nobody should read the gate's green as evidence of the wider claim**, and if a future
change narrows the fix to the two asserted names, the gate will not notice.

**`H-b57-7` — THE `file://`/`ftp://` HANDLERS ARE STILL IN THE PYTHON OPENER AND I LEFT THEM.** The opener
retains `FileHandler`, `FTPHandler` and `DataHandler` from the default set. `SC_OLLAMA_ENDPOINT=file:///…`
is the appliance's OWN pin naming its own destination, so it is outside `24SPILL-P15` (which is about a
destination moving while every appliance-named value is held constant) — but the gate's own first green
mechanism is *"a handler set built from the handlers this client actually needs"*, and this client needs
HTTP and HTTPS. I did not narrow it, because doing so changes error behaviour on paths `G-RH-f` grades and
the row does not ask for it. Named, not acted on.

**`H-b57-8` — `/v1/status`'s `exercised` CRITERION DOES NOT APPLY TO THIS PASS AND I AM NOT CLAIMING IT.**
That surface reports capability-name → `never-fired|exercised` for VERBS (`api/wire/wire.go:75`). This pass
added no capability; it changed how four existing clients open a socket. What I can state factually is that
`G-RH-h`'s control arm drove the real token-gated `POST /v1/provision/ingest` end to end to `200
{"ingested":true}` with a staged corpus, and arm 3 drove `scripts/ingest.sh` to exit 0 — both through the
FIELD build of `cmd/scd`, on every run reported above.

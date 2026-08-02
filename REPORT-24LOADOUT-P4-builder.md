# REPORT — `24LOADOUT-P4` (builder b59) — `gates/artefact-binding` GREEN 2/2

*Parent `895622cb` (REVIEW r56). Commits `b5dcb4fe`, `a5d83b1d`, `d71572dd`, `68ac4968`.*
***`git diff --name-only 895622cb..HEAD | grep -c '^gates/'` → `0`. No gate file, contract, change-log row,
test or comment under `gates/` was written this round.***

---

## 1. WHAT I BUILT

**THE APPLIANCE NOW ESTABLISHES THAT THE ARTEFACT IT HASHED IS THE ARTEFACT THAT ANSWERS, AND SAYS WHICH
STORE IT HASHED.**

| | |
|---|---|
| **AB-1/AB-2** | `services/inference/artefact_binding.go` — `BindStoreToEngine(store, endpoint)` returns the router's §2.3 step-(2) seam with the binding attached. **`G-AB-a` GREEN.** |
| **AB-3** | `inference.ResolveStoreRoot()` (ONE home for the derivation) + `cmd/scd/store.go` (`applianceStoreRoot`, resolved ONCE per process, **logged**, handed to both `NewOllamaStore` call sites). **`G-AB-b` GREEN.** |
| **the false comment** | `ollamaProvider.For`'s claim that *"the client drives exactly the artefact the router verified — no name-to-name indirection where a swap could hide"* is **STRUCK IN PLACE**, with the measurement that refuted it, rather than quietly deleted. |

### 1.1 The mechanism, and why it is at the router's seam

`router.Serve` refuses on a non-nil `verify` **before it returns a `Session`**, and `cmd/scd` calls `Serve`
before the SSE stream opens (`verbs.go` `bind`, `compute.go`). So a divergence is a non-200 with **zero
generations** — AB-1's ordering clause, structurally, with no new ordering to get right — and
`router.verifyOnce` caches per `(name, pinnedDigest)`, so the engine is asked once per artefact per boot.

Order inside the seam is load-bearing: **§2.3 step (2) first**, so a corrupt local store is reported as a
corrupt local store and never causes an outbound call at all (`TestBindingRunsTheStoreCheckFirst` counts it
at zero).

**It is NOT in `ollamaProvider.For`, which is the prettier seam and holds both ends already.**
`gates/remote-host/g_rh_client_test.go:88` drives `For` with `router.Entry{Name: "qwen3:8b"}` — **a zero
Digest** — against four hostile fixture hosts and then asserts on what `Turn` returned. A `For` that
consulted the engine and failed closed would return before `Turn` ran and would **silently gut a frozen,
25/25-mutant-certified unit**; a `For` that skipped the check on an empty Digest would be fail-open on the
one input a wrong composition produces. Neither is acceptable, so `For` is untouched and only its false
sentence is struck. `gates/remote-host` is `ok` at HEAD.

### 1.2 THE TWO THINGS I MEASURED RATHER THAN REASONED, AND THE SECOND ONE WAS A DEFECT

**(1) That the two ends speak the same identity at all.** The whole fix rests on `/api/tags`.`digest` being
`sha256(manifest file bytes)` — the value `provision-loadout.sh`'s `hexdigest()` pins. If it were anything
else, this appliance would refuse on every good box **and `gates/artefact-binding` would still be green**,
because its fixture engine is told what to say. Measured against the resident vendor (ollama 0.31.1), over
every artefact on the box, hashing each manifest file independently:

```
  olmo3-instruct:7b … llama-guard3:1b … nomic-embed-text:latest … qwen3:14b …
                                    SAME=7   DIFFERENT=0   MANIFEST-MISSING=0
```

Two of those are this appliance's own reasoning and guard models. The vendor emits it BARE; the `sha256:`
prefix is tolerated anyway.

**(2) THE NEAR-MISS, AND IT WAS LIVE IN A COMMIT I HAD ALREADY MADE.** The engine lookup compared tag
**strings**. `parseTag` defaults a colon-less tag to `:latest` (matching `ollama run name`), so a loadout
entry of `nomic-embed-text` resolves on disk to `…/library/nomic-embed-text/latest` and hash-verifies
perfectly — **and the engine always spells the version out.** Measured:

```
  name=nomic-embed-text:latest        <- pulled WITHOUT a version
  name=olmo3-instruct:7b   name=llama-guard3:1b   name=qwen3:14b   …
```

So `m.Name != tag` would have found **no entry for a tag the store had just verified**, and this appliance
would have refused to serve, fail-closed and loud, on a correct configuration — **with `G-AB-a` and `G-AB-b`
green throughout**, because the gate's fixture plants and asks for the same fully-spelt tag on both sides.
Fixed at `68ac4968`: `sameTag` compares **structurally through `parseTag`, the store's own single
tag→path derivation**, so both ends default identically and registry/namespace defaulting comes free. Proven
to bite — restoring `a == b` fails the new test.

### 1.3 The disclosure discipline, at a client no roster entry drives

No engine byte reaches a refusal (`24SPILL-P9`/`P11`). Every failure composes product-fixed prose plus the
endpoint (configuration, identical on a blank box) and hands the host's own bytes to `hostFailure`. **The
one host-chosen value this code ever renders is a 64-character lowercase hex field** — the perimeter stated
by its safe side: a fixed-width, fixed-alphabet value is not a channel, and a 4 KB "digest" is withheld and
named as malformed. The client carries `Proxy: nil` and `CheckRedirect: ErrUseLastResponse`, spelt out at
this member per the standing rule.

**Proven to bite, not merely to pass.** Removing the withholding at the digest arm and re-running:
`the engine's own bytes reached a product error: … (ZULU-AB-CANARY-38SMB4471)`, on all five renderings
(`Error()`, `%v`, `%s`, `%q`, `%+v`), plus the 4 KB case. Restored, green.

---

## 2. THE GATES' STATE, AND THE EXACT COMMANDS

```
BASELINE, taken before a line was written (b5dcb4fe):
$ go test -tags gate -count=1 ./gates/artefact-binding/                       FAIL  2.978s
    G-AB-a: all four cells HTTP 200; both divergent cells answered ARTEFACT-B
    G-AB-b: both arms served; the root named on NEITHER surface

AT HEAD:
$ go test -tags gate -count=1 ./gates/artefact-binding/                       ok    3.014s
    G-AB-a MATRIX:
      CONTROL — default store root; engine holds the SAME              HTTP 200  driven 1  ARTEFACT-A
      THE PROPERTY — default store root; engine holds a DIFFERENT      HTTP 503  driven 0  nothing
      CONTROL — root moved by $OLLAMA_MODELS; engine holds the SAME    HTTP 200  driven 1  ARTEFACT-A
      THE PROPERTY — root moved by $OLLAMA_MODELS; engine DIFFERENT    HTTP 503  driven 0  nothing
      clause 0/b (own blob corrupted, engine agreeing):                HTTP 503  driven 0
    G-AB-b MATRIX:
      an external volume …/volume-0/ollama/models        /v1/ask 200   named: true
      a second external volume …/volume-1/ollama/models  /v1/ask 200   named: true

$ go test -tags gate -count=1 ./gates/STORE/ ./gates/loadverify/ ./gates/bounded-read/ \
      ./gates/remote-host/ ./gates/durable-channel/ ./gates/record-wiring/             all ok
$ go test -tags gate -count=1 ./gates/antipattern/    TestA04 GREEN; TestA03 RED at 14 (the
                                                      intended governance-precedes-consumer ledger,
                                                      unchanged — neither new export is on it)
$ go vet -tags gate ./gates/...                       exit 0 (every gate unit still compiles)
$ go build ./... && go vet ./... && go test -count=1 ./...                              all ok
$ gofmt -e -l <every file I touched>                  clean, except the pre-existing
                                                      cmd/scd/verbs_prod.go import block (H-b59-11)
$ sh scripts/check-gates-protected.sh                 clean
$ git diff --name-only 895622cb..HEAD | grep -c '^gates/'                                0
```

**`gates/artefact-binding` has 0 mutants and that is the correct state** — neither gate could have one while
red (`docs/03` §3). Both are owed at acceptance (`H-r56-1`). **I cannot declare this unit done.**

**I did NOT run `just mutants` / `--verify-applies`.** See `H-b59-10` — it is the reviewer's instrument and
the tree carries someone else's dirty tracked file.

---

## 3. WHERE I THINK THE GATE IS BOUNDED — for the reviewer's mutant pass

`H-r56-1` names two mutants. I think there is a **third and it is the one my own fix could have walked
past**, so it is stated against myself:

> **`G-AB-b` requires the disclosure to TRACK across two roots, which kills a hard-coded default — but not a
> SECOND, INDEPENDENT DERIVATION that happens to agree.** A build that logs `ResolveStoreRoot()` and then
> hands `NewOllamaStore("")` the empty string (letting it re-derive) satisfies both arms perfectly, because
> the two derivations agree under every environment the gate sets. That build has a disclosure that is TRUE
> today and is not BOUND to the thing it describes — which is `24LOADOUT-P4`'s own sentence, one object
> along, at the disclosure instead of the artefact. **My build passes the resolved string to both stores
> precisely so this is not true of it, and nothing in the exam can tell the difference.** The mutant that
> would: make the logged derivation and the verified derivation disagree (e.g. log `$OLLAMA_MODELS` and
> verify `~/.ollama/models`); `G-AB-b` should red and would.

Otherwise I have no criticism of `GATES.md`/`CONTRACT.md`. The four-cell matrix, the two anti-vacuity
controls and the zero-generations clause are the right shape, and clause 0/b is the reason I could tell a
refusal apart from a broken box on the first run.

---

## HOLES

**`H-b59-1` — `H-r56-2`, THE OPERATOR POSTURE. I HAD TO CHOOSE ONE AND I AM SAYING SO RATHER THAN CHOOSING
IT QUIETLY. FOR DAVE.** `CONTRACT.md` §5 records that `docs/` has not decided what the appliance does when
the engine will not say what it holds, and that the fixture engine always answers so **neither posture is
graded in either direction**. **I chose FAIL CLOSED**, in all four states: the engine unreachable, a non-200,
a reply that is not the JSON this layer asked for, and a `digest` field that is not a sha256. The reason is
the tree's own standing discipline (`router.New`'s nil seams, `NewVerifying`'s nil verify,
`NewOllamaProvider`'s empty endpoint all refuse to construct) and `docs/00` §3's fail-closed rule. **The
cost is real and it is the reviewer's stated one:** a box whose engine predates `/api/tags`, or an
OpenAI-compatible engine that is not Ollama pointed at by `SC_OLLAMA_ENDPOINT`, now stops serving where it
used to work. It is pinned in `TestBindingFailsClosedWhenTheEngineWillNotSay` **so that changing the posture
is a change to a test somebody has to read**, not a silent edit.

**`H-b59-2` — the router's step-(2) refusal sentence now covers two different properties.** `router.go:397`
wraps whatever the seam returns as *"failed load-time blob-content verification, refusing to serve (§2.3
step 2)"*. An engine divergence is not a blob-content failure, and an operator reading only the prefix is
misled; the inner message says the truth in full. **I did not edit the router's frozen sentence to suit a new
caller** — widening it is a reviewer call and `gates/loadverify` may assert on it.

**`H-b59-3` — the identity equality is a LIVE property of a component this tree does not author.** `SAME=7,
DIFFERENT=0` on ollama 0.31.1 today; **nothing re-runs that measurement**, and `gates/artefact-binding`'s
fixture is told what to say, so a vendor change is invisible to the exam and turns the appliance into a box
that will not serve. Fail-closed, so not dangerous — but total. This is `H-b58-4`'s shape one surface along:
the fixture's shape is certified, what the real server EMITS is not.

**`H-b59-4` — THE CONTENT-REFUSAL LAYER'S MODEL IS UNBOUND AT BOTH ENDS, AND THIS IS THE ROW'S OWN SENTENCE
AT A WORSE PLACE.** `run.sh:177` provisions a loadout for the **reason model only**. The guard model is an
env value (`SC_GUARD_MODEL`, default `llama-guard3:1b`) handed to `guard.NewLlamaGuard(guardBase, guardModel)`
— **no router, no store, no digest, no §2.3 at all**, so there is nothing for AB-1 to bind. Its only check is
`run.sh:136`'s `grep -q "^${guard}\b"` over the **local** store: a NAME check (and `H-r56-4` measured it is
prefix-at-a-word-boundary, so `llama-guard3:1b-extra` satisfies it) at the end that does not generate.
`docs/01` §6 makes this the content-refusal boundary. **Strictly worse than the row I just fixed** — the
reason model at least had a digest at one end. Not fixed here: it needs a loadout entry, which is a
provisioning decision `docs/` and the queue own.

**`H-b59-5` — the embedding model, third member of the same class.** `ingestion/embed.py:37`
`SCD_EMBED_MODEL`, default `nomic-embed-text`, no loadout, no digest, no binding — and it is the model that
reads the **mission corpus**. Same sentence, third artefact.

**`H-b59-6` — the new outbound client is driven by no `gates/remote-host` roster entry.** No gate reds and
`G-RH-a` is correct: membership is by package import and `services/inference` is rostered. But `G-RH-b`,
`c`, `d`, `e` and `h` all reach the package through `NewOllamaProvider→For→Turn` and **none of them reaches
`BindStoreToEngine`**. Its withholding and its `Proxy: nil` / `CheckRedirect` are asserted only by my own
`services/inference` tests, **which are not the exam**. This is `H-b57-4`/`H-r56-3`'s standing shape at a new
member, and the roster is the reviewer's file.

**`H-b59-7` — the verify seam carries no context, so the caller's deadline cannot reach this outbound call.**
`router.NewVerifying`'s seam is `func(name, pinnedDigest string) error`, frozen and used by
`gates/loadverify`, so the bound is a 30 s client timeout instead. `24COST-P7` made a stuck verify wedge only
its own key, which is right — but "only its own key" for 30 s per boot is a property nothing grades.

**`H-b59-8` — the COMPUTE verb now pays the binding too, and no gate can see it.** `gates/compute` runs under
`-tags gate`, where `compute_prod.go` is compiled out. I wired it deliberately: the row's argument is that
the tier is bound to the weights, and a generated program is not a safer thing to get from unattested
weights than a sentence is. **Asserted by nothing.**

**`H-b59-9` — `/v1/status`'s `exercised` criterion does not apply to this pass.** It is a per-capability
runtime ledger (`core/capability`); this round wires no new capability, it repairs a binding on a path that
was already wired. Stated rather than claimed in either direction (`H-b58-6`'s handling, which the reviewer
accepted).

**`H-b59-10` — I deliberately did not run the tree-wide mutant census.** `AUDIT-LOG.md` is a **dirty tracked
file from an out-of-loop process** (it was dirty when I arrived and I have not touched it; the untracked
`drive-unmanned-*.log` files are the same process's). `H-r56-6` measures that a dirty tracked file *anywhere*
makes `grh-g-a` report **ROTTED BY NAME**, and that a round following the rot-repair discipline would then
destroy a good mutant. Running the census here would have manufactured exactly that report for the next
round to chase. The instrument is the reviewer's; I left it alone rather than leaving a false rot behind me.

**`H-b59-11` — `cmd/scd/verbs_prod.go` is not gofmt-clean and was not before I touched it.** Verified against
`HEAD:cmd/scd/verbs_prod.go` at `895622cb`: its import block was already unsorted. One of the ~40 the tree
already carries. **Not fixed — guarding the diff**; a formatting sweep is not this row's change.

---

## 4. WHAT IS UP NEXT

**REVIEWER.** `G-AB-a` and `G-AB-b` are green and have **0 mutants** (`H-r56-1`, owed at acceptance) — plus
the third mutant I argued against my own fix in §3. The standing rot debt is unchanged: **6 mutants in
`gates/L3/l33`**, one address, blocking `24GROUND-P3`.

**`H-b59-4` is the one I would file as a row if I could file rows.** The appliance's content-refusal layer
runs on weights nothing attested, checked only by a name-prefix grep at the end that does not generate. It is
`24LOADOUT-P4` at `docs/01` §6.

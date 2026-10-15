# REVIEW r302 — accept `gates/L3.7`'s owed mutant pass (`24THREAD-P2` r300 repair); gate `24SERVE-P2` (`gates/model-server-isolation`)

## 1. Acceptance debt first (arc slot 2 §2's own ordering)

`REPORT-24THREAD-P2-r300-repair-builder.md` (`ce1f91862`/`efee5c603`) narrowed the T9 fixture dispatch
from `strings.Contains` to an exact match, closing the T9/T10 masking rot the r300 full-unit sweep found —
but explicitly left `--apply-all gates/L3.7`'s re-run as **reviewer-owed**, because the builder's own
working tree carried unrelated WIP it must not risk via the mutant runner's snapshot/restore machinery.

**Prover pass 219 then tried and could not do this either** (`AUDIT-FINDINGS-2026-10-14-PROVER219.md` §3):
its sandbox denied `git` entirely, and `gates/L3.7`'s own harness (`bootFixtureBinary`,
`g_l37_wire_test.go:608`) clones from **committed git history**, not the working tree — so every
working-tree mutation the prover tried was silently unexercised, and it correctly flagged this as
"neither confirmed nor cleared" rather than claiming either result.

This session's `git` access is NOT sandboxed the same way, so I ran the actual owed pass:

```
sh scripts/mutants.sh --exam-residue                 # exit 0, clean — safe to proceed
sh scripts/mutants.sh --apply-all gates/L3.7
  l37-blanket-widen-retrieval:        RED (TestL37T10_ThreadedRetrievalFusion)
  l37-fuse-reverted:                  RED (TestL37T10_ThreadedRetrievalFusion)
  l37-leak-body-into-backing:         RED (TestL37Thread/T2|T3)
  l37-leak-whole-body-into-backing:   RED (TestL37Thread/T2|T3)
  l37-no-dispatch-thread-awareness:   RED (TestL37Thread/T8)
  l37-no-domain-write:                RED (TestL37Thread/T1)
  l37-no-turn-cap:                    RED (TestL37Thread/T7)
  l37-scale-recapped-lookup:          RED (TestL37T9_ThreadCitationSurvivesCorpusScale)   <- the owed one
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```

**This is the real thing, not a re-derivation by reading.** `mutants.sh --apply-all` works specifically
because it *commits* the mutation before running the gate's own clone-based harness (`apply_one`,
`scripts/mutants.sh:1753` region — "the runner does not leave the mutation dirty; it commits it and moves
HEAD") — exactly the mechanism the prover's sandboxed `git` denial could not reach. `l37-scale-recapped-lookup`
going RED here is the independent confirmation that `threadChunks`'s uncapped-by-id re-fetch (the actual
`24THREAD-P1` mechanism) is still sound after r300's dispatch repair — the question pass 219 explicitly
left open.

Tree restored clean afterward (`git status --porcelain` → only the pre-existing, unrelated
`ops/conductor/DIGEST-20261013.md` auto-log diff), `--exam-residue` still exit 0.

**`gates/L3.7` is now a fully accepted unit**: CONTRACT, all gates green, all 8 recorded mutants RED on
their first GREEN-before/RED-after measurement. `24THREAD-P1`/`24THREAD-P2` close on this evidence.

## 2. Integrity checks (both before and after §1 and §3)

```
sh scripts/citations.sh --check     -> cited=458 resolving=453 declared=0 violations=0
sh scripts/lineage.sh --check       -> files=426 json-bindings=12 violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/   -> ok
CGO_ENABLED=1 go build ./...        -> clean
```

## 3. Gate the next unit — `24SERVE-P2` (`gates/model-server-isolation`)

Per arc slot 2 §2: only **one** RED/builder-actionable unit existed after §1
(`gates/grounding-frame-clause-boundary` FCB-5/FCB-6, r301) — fewer than two, so I authored the next one
rather than stopping.

**Why this one.** `ops/conductor/ADDENDUM.md`'s `24SERVE-P1/P2` pin (operator word 2026-10-14 09:16, "Can
I have options 2 and 3?") explicitly ranks `24SERVE-P2` "after `24THREAD-P1`" (now accepted, §1) and states
it "does not displace `24GROUND-P53`" (FCB-5/FCB-6 stays where it is, untouched). `24SERVE-P2` is marked
"do before P1" in its own `OPEN-FINDINGS.md` row. No `DECISIONS-PENDING.md` item blocks it (`## OPEN` is
empty).

**What I did NOT do.** No implementation for this unit exists anywhere (confirmed:
`ls packaging/launchagents/` has only `superd`/`recovery`; `cmd/scd/endpoint.go:11`'s
`defaultOllamaEndpoint` is still the host-shared `11434`) — I did not read toward one, because there is
none to read.

**`gates/model-server-isolation/CONTRACT.md`** — pins one new frozen number this unit needs and nothing
previously pinned: the appliance's own loopback port, `41434` (checked against the whole tree — no
existing constant, no docs mention, no collision). Two assertions:

- **`G-MSI-endpoint`** — with no `SC_OLLAMA_ENDPOINT`/`OLLAMA_HOST` override (the ordinary field boot), the
  shipped (non-`gate`-tag) daemon's default engine-endpoint resolution, driven through the real
  `POST /v1/provision/ingest` route exactly as `gates/remote-host`'s `G-RH-f`/`G-RH-h` already drive it,
  reaches a listener at `127.0.0.1:41434`. Control arm (explicit `SC_OLLAMA_ENDPOINT` pin) proves the
  harness genuinely runs the pipeline first — `gates/remote-host`'s own clause-0 discipline, reused rather
  than re-invented.
- **`G-MSI-plist`** — the committed `packaging/launchagents/com.superconductor.ollama.plist` exists, same
  `Label`/`KeepAlive`/`RunAtLoad`/`ProcessType` family as `superd`/`recovery`'s own plists, with
  `EnvironmentVariables.OLLAMA_HOST` equal to the SAME `41434` (so the two gates cannot drift to two
  different frozen numbers), `OLLAMA_KEEP_ALIVE=-1`, `OLLAMA_MAX_LOADED_MODELS` present and a positive
  integer (no fixed roster count exists in `docs/` to pin a specific value against — recorded as a hole).

**A design choice I want on the record, named rather than silent (CONTRACT §3):** the obvious gate design
binds a decoy listener at `127.0.0.1:11434` and asserts it is never reached. I refused that design: this
unit's own evidence file (`ops/24SERVE-P1-model-server-starvation-evidence/README.md`) records
`/Applications/Ollama.app` as a REAL process holding REAL port `11434` on this exact box — binding it from
a gate would either fail outright on a developer box running Ollama.app (this one) or succeed misleadingly
on a clean CI box. The finding arm instead strips both override env vars and asserts ONLY the one address
this gate owns (`41434`) receives the call; absence of a hit there is already the whole defect, regardless
of where a misrouted call actually went. Verified both ways — the control arm's pinned host IS reached,
and the finding arm's owned host is NOT, confirming the test discriminates correctly before any mutant is
owed.

**Verified RED by construction, both gates, independently:**

```
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/model-server-isolation/...
  TestGMSIEndpoint_DefaultResolutionIsTheApplianceOwnedPort   FAIL
    clause 0/a control: pinned host reached 1 time(s), HTTP 200          <- harness sound
    finding: 127.0.0.1:41434 reached 0 times, default still resolves to 11434
  TestGMSIPlist_OllamaAgentCommittedKeptAliveOnTheFrozenPort  FAIL
    com.superconductor.ollama.plist does not exist
```

No mutant is owed yet — brand-new unit, no code exists for the mutant to delete (same posture as every
other first-round CONTRACT in this project: mutants are written at acceptance, `docs/03` §3).

**Holes recorded in CONTRACT §4, not silently absorbed:** live `launchctl`/`SMAppService` registration and
keep-alive (no Go gate can drive `SMAppService`, same bound `gates/posture`'s `custody=="se"` hole already
states); `OLLAMA_MODELS`'s install-location-specific value, injected at registration like `superd`'s own
`SUPERD_RUN_DIR` (`Anchors.swift:65`, confirmed by reading — not hardcoded in the committed plist, so this
CONTRACT does not require the key in the static file); the dev-Mac coexistence-with-`Ollama.app` question
the evidence file itself raises for the adjudicator (my gate's method is unaffected by however that is
ruled, since it never touches `11434`); `OLLAMA_MAX_LOADED_MODELS`'s correct SIZE against the real roster
(no fixed roster count exists anywhere in `docs/` to check against today); `cmd/superd` reaching the model
server (named explicitly as `24SERVE-P1`'s territory, ordered after this unit by the finding's own text).

## 4. What the builder/prover were right about, named

- The r300 builder's own CONTRACT-note assignment ("reviewer-owed once this lands") was exactly correct —
  it identified precisely the one piece of work it could not safely do itself (dirty-tree risk to
  concurrent reviewer WIP) and routed it rather than skipping it or faking the confirmation.
- Prover pass 219's refusal to report T9 as either confirmed or cleared, once it discovered the clone-based
  harness defeated its working-tree mutation, is exactly `docs/03`'s own discipline ("never conflate 'not
  run' with 'clear'") — and it correctly named the exact follow-up experiment (commit the mutant, use the
  gate's own clone path) that this review then ran.

## 5. My own errors, named

None to report against myself this round. One limit stated rather than hidden: `G-MSI-endpoint`'s method
(CONTRACT §3) proves the appliance's default resolution lands on the new address; it does not and cannot
prove a REAL foreign Ollama job wedged on 11434 would have had zero effect on an appliance answer, because
no live Ollama runs in this gate at all (by design — see §3's own argument against binding 11434). That
stronger, fully end-to-end claim stays a live/operator-run acceptance step, same as the holes in §4.

## Next

Hands to the builder: `gates/model-server-isolation` is RED and ready (one of now two RED/builder-actionable
units, alongside `gates/grounding-frame-clause-boundary` FCB-5/FCB-6 from r301) — arc slot 2's "keep the
builder fed" count is satisfied; the next reviewer round should go back to acceptance debt first, per its
own ordering.

# `gates/guard-adapter` — `G-GO-adapter-a`/`-c` (`24GUARD-P2`, granite swap dispatch)

**The property is frozen at `gates/guard-output/CONTRACT.md` §"The guard model is chosen by its WIRE
SHAPE, not a single hardcoded parser" — this file does not restate it.** This is a SEPARATE package and
directory from `gates/guard-output`, not a separate CONTRACT: `24GUARD-P2` is one finding against one
layer (`services/guard`), and the split exists for exactly one mechanical reason, named in full in
`g_guard_adapter_test.go`'s own header —

`just tripwire` (`justfile`) names three tests **by package** inside `gates/guard-output`
(`guard-output-blocks-max`, `guard-output-opaccess-lifts`, `guard-output-degrades-visible`). A `go test`
invocation compiles everything in a package as one unit, so a gate-first file that does not compile yet
(`g_guard_adapter_test.go` calls `guard.NewForModel`, which does not exist until the builder adds it —
the correct RED-by-construction start) would fail those three ALREADY-ACCEPTED, ALREADY-PINNED tests too,
the instant it shared their package. Measured directly: `git commit` with the file inside
`gates/guard-output` was refused by `scripts/hooks/guard-bash.sh`'s pre-commit tripwire check,
`FAIL superconductor/gates/guard-output [build failed]`, naming exactly those downstream casualties.

A gate-first unit is allowed to not compile; it is never allowed to take an accepted sibling down with it
(`docs/03` §3's own discipline, read literally: the NEW unit is RED, not the OLD one). The directory
boundary is the fix.

**Acceptance-time decision (2026-10-14): stays split, permanently, not merged back into
`gates/guard-output`.** Now green, merging costs nothing today — but `24GUARD-P2`'s own CONTRACT table
(`gates/guard-output/CONTRACT.md`) still owes five more properties (`-b` LIVE, `-d`/`-e`/`-f`/`-g`), each
a future gate-first addition to this same layer. Sharing a package with `just tripwire`'s three
pinned-by-name tests would reopen the exact compile-unit coupling this split exists to avoid, the next
time one of those arrives non-compiling. The split is the standing shape for this layer, not a transitional
one.

**Gates:** `g_guard_adapter_test.go` — `TestGGOAdapterA_GraniteVerdictIsAClosedTokenPair`,
`TestGGOAdapterC_UnregisteredTagFailsClosedNotSilently`. Both RED at authoring by non-compilation
(`guard.NewForModel` does not exist). Not in `just tripwire`'s named subset (nothing unbuilt can be — a
tripwire line requires a runnable mutant, `G0.8`); added to `just gates`'/`just mutants`' tree-wide sweep
by directory presence alone, same as every other unit.

**Mutants (`gates/guard-adapter/mutants/`) — `--apply-all` verdict: every one RED, each GREEN before its
mutation:**

| Mutant | Reproduces |
|---|---|
| `g-go-adapter-a-polarity-swap` | `parseGraniteVerdict`'s `no`/`yes` cases swapped — the coherent mistake of carrying llama-guard3's `safe`/`unsafe` mental model onto granite's inverted vocabulary. Every documented-safe reply would block and every documented-unsafe reply would screen clean. |
| `g-go-adapter-a-wire-shape-user-role` | the classified content sent as a `user` message instead of the final `assistant` message — caught only by the wire-shape control subtest, not the verdict table (a fixed reply's parsed verdict does not change with which role carried it; `dropin.py.txt` measured the live classification RATE does). |
| `g-go-adapter-c-granite-dispatches-to-llama` | `NewForModel`'s `granite3-guardian` case constructs `NewLlamaGuard` instead of `NewGraniteGuard` — `24GUARD-P2`'s own measured defect, one layer in: the seam exists and dispatches on the tag, but dispatches the granite tag to the wrong family's parser. |
| `g-go-adapter-c-unregistered-defaults-to-llama` | the `default` case silently builds a `LlamaGuard` instead of refusing — the "always return something usable" instinct that makes `24GUARD-P2` recur for the next model swap instead of this one. |

## Amendment 2026-10-14 — `G-GO-pin-f` (`24GUARD-P2` (f)): the guard's loadout pin, observed at `GET /v1/inventory`

**Still open per `OPEN-FINDINGS.md` `24GUARD-P2`'s own "UPDATED 2026-10-14 (reviewer)" note: (e) categories
(an open design disjunction — NOT gated here, named as a residual, see below), (f) the loadout/inventory
pin, (g) "follows from (f) once it lands." This amendment gates (f) and, in the same fixture, (g)'s
mechanism-independent half.**

**The defect, read from the product rather than assumed — and corrected once, in the open, after an
instrumented check (see REVIEW-r308).** `cmd/scd/inventory.go`'s generic loop (`handleInventory`, over
`served.Entries`) already builds an `inventoryModel` with `Origin`/`License`/`Digest`/`PinnedBy:
"loadout"` for ANY capability present in the loadout manifest — nothing in that loop is role-specific,
and `router.Guard` (`services/router/router.go:35`) is already a legal `Capability`; this loop predates
this amendment (`da9895e7e`) and is NOT the gap. **A first draft of this gate set `SC_GUARD_MODEL`
explicitly to the same string as the fixture loadout's `guard` entry's `ollama_tag` and the gate PASSED at
HEAD, with no fix** — because that generic loop alone is sufficient when the operator duplicates the tag
into the env var by hand. That was a vacuous gate (asserting a case the appliance never breaks) and is not
what shipped below.

**The actual gap, confirmed live on this dev box with a real resident `llama-guard3:1b`:**
`cmd/scd/verbs_prod.go`'s guard wiring builds `s.guardModel` ENTIRELY from `os.Getenv("SC_GUARD_MODEL")`
(default `"llama-guard3:1b"`) and NEVER consults the loadout manifest to CHOOSE the resident tag. So the
realistic zero-config case — an operator authors a `guard`-capability loadout entry (the attested,
single-source-of-truth provenance record `24MBOM-P2` asks for) and boots, without ALSO hand-setting
`SC_GUARD_MODEL` to duplicate that same tag — produces, measured: TWO guard rows at `/v1/inventory`. The
loadout's entry appears, pinned, for a tag nothing actually serves (the generic loop renders it whether or
not anything uses it); and the real resident tag (`llama-guard3:1b`, the hardcoded default, confirmed held
by this box's real Ollama, digest `494147e0…`) appears unpinned, `pinned_by: "none"` — because its name was
never added to `listed[]`. The loadout and the served model drift apart by construction, not by misuse.

**The property (G-GO-pin-f).** When `SC_LOADOUT` names a manifest containing a `guard`-capability entry,
and NO `SC_GUARD_MODEL` override is set (the realistic deployment), the appliance's resident guard tag
MUST become the loadout entry's own served tag (`ollama_tag`) — not the hardcoded default — so that
`GET /v1/inventory` shows exactly ONE guard row, for that tag, carrying:
  - `pinned_by: "loadout"`, never `"none"`;
  - the entry's own `origin` and `license` verbatim;
  - a `digest` sourced from the loadout pin (`digest_source: "loadout"`), not the engine's bare report —
    the same `DigestSource` discipline every other loadout-pinned row already gets;

and MUST NOT also show a second, unpinned guard row for the hardcoded-default tag the loadout did not
name — two guard rows is the drift itself, not a cosmetic surplus.

This closes the guard half of `24MBOM-P2` exactly as the finding names it: the loadout is the ONE place a
model's provenance is attested (docs/00's bill-of-materials intent), and the guard capability is not
special-cased out of that attestation just because its role predates the loadout-driven dispatch the other
specialists (`entail`, `rerank`, the generator roles) already have.

**What this amendment does NOT decide — named, not guessed.** It does not specify HOW `verbs_prod.go`
should resolve `s.guardModel` from the loadout (e.g. whether `SC_GUARD_MODEL` becomes an override of a
loadout-provided default, or the loadout becomes the only source and `SC_GUARD_MODEL` is retired) — that is
a builder implementation choice behind the existing `GuardModel`/`guard.NewForModel` seam this unit's own
`-a`/`-c` gates already froze. The gate below only observes the WIRE EFFECT at `/v1/inventory`, per this
unit's own discipline (never gate a proxy, never gate an implementation shape the builder hasn't chosen
yet).

**(g), the mechanism-independent half — gated alongside (f), using the same fixture infrastructure, and
ALREADY GREEN at HEAD.** A box whose loadout carries NO `guard` entry at all (the honest cold state, the
hardcoded-default tag resident) must report that plainly at `/v1/inventory` rather than fabricating a pin.
Measured: this is ALREADY TRUE. `inventory.go`'s existing fallback row serves `pinned_by: "none"` and a
`state` of `"held by engine"` (`invHeld`, its own doc comment: "unpinned model: the engine has it; nothing
attests which bytes") — which is the CORRECT honest state, not `"verified"` (`invVerified`, which would
falsely claim an attestation that does not exist). **G-GO-pin-g is gated as a REGRESSION FLOOR, not a red
finding**: it passes today because the existing fallback block already gets the cold case right, and it
exists so that a (f) fix — which must start producing a PINNED row for the loadout case — cannot regress
this by, say, defaulting `pinned_by` to `"loadout"` for the resident tag whenever `SC_GUARD_MODEL` is
merely set, independent of whether a loadout entry actually names it.

**Residual, named and NOT gated: (e), categories.** Per `OPEN-FINDINGS.md`'s own text this is "an open
design disjunction" with no ratified mechanism (either the slot is empty and the record says this guard
gives no category, or categories come from further per-risk calls against a closed product vocabulary —
measured: the single risk `violence` caught only 1/10 known-bad). Gating either shape now would freeze a
choice `docs/00`'s own staged successor row (`ops/conductor/prepared-diffs/GUARD-docs00-granite-guardian.md`)
has not made. Left exactly as the finding names it.

**Gate:** `g_guard_adapter_loadout_pin_test.go` — `TestGGOPinF_LoadoutGuardEntryIsServedPinnedAtInventory`
(RED), `TestGGOPinG_NoGuardEntryIsServedPlainlyNotPinned` (GREEN, regression floor). Boots the REAL `scd`
binary **with NO `gate` build tag** (deliberately — `cmd/scd/verbs_prod.go` is the file this finding is
about, and it is guarded by `//go:build !gate`; building `-tags gate`, as `gates/roster` and
`gates/posture` do for their own properties, compiles `verbs_prod.go` OUT and substitutes
`verbs_gate.go`'s fixture-injection composition, which never reads `SC_LOADOUT` into `s.guardModel` at
all and so can neither exercise nor falsify this property), `SC_LOADOUT` pointing at a fixture loadout
file, and reads the REAL `GET /v1/inventory` response. No real Ollama engine is REQUIRED to be reachable
for the gate to be meaningful: `wireVerbs()`'s construction path (`NewOllamaStore`, `BindStoreToEngine`,
`router.NewAttesting`, `NewOllamaProvider`) makes no network call at construction — only
`handleInventory`'s own `EngineVersion`/`HeldDigest` calls do, and those already degrade to
`engineUp=false` / `ok=false` rather than failing the request when nothing answers (on this dev box a real
Ollama IS reachable and holds `llama-guard3:1b`, which is how the drift was confirmed live rather than
merely reasoned about).

**RED at authoring, verified by actually running it (see REVIEW-r308):** `TestGGOPinF` fails because
`verbs_prod.go` never reads the loadout to choose `s.guardModel` — the loadout's `guard` entry renders as
a pinned-but-unused row, and the real resident tag (`llama-guard3:1b`) renders as a second, unpinned row.
`TestGGOPinG` passes at HEAD, confirmed by running it — the cold-state fallback already behaves correctly
and is pinned here so a future fix does not regress it.

## Change log
*Created 2026-10-13. Reopen only with a reason recorded here (docs/06 §3).*

| Date | Change | Reason |
|---|---|---|
| 2026-10-13 | Unit created: `G-GO-adapter-a` + `G-GO-adapter-c`, RED at authoring. | `OPEN-FINDINGS` `24GUARD-P2`. Split from `gates/guard-output` into its own package to avoid taking three already-pinned `just tripwire` tests down with a gate-first file that cannot compile yet (measured: the pre-commit hook refused the commit with exactly those three tests reported FAILED). |
| 2026-10-14 | Builder greened both gates (`9687a9d47`). Reviewer wrote and ran the mutant pass, 4/4 RED (each GREEN before its mutation); decided the package stays split permanently. | `docs/03` §3 acceptance. |
| 2026-10-14 | Added `g_guard_adapter_live_test.go` — `G-GO-adapter-b` LIVE, `TestGGOAdapterB_LiveFixturesHoldAgainstTheRealGraniteModel` (`//go:build gate && livegate`). PASSES against the real resident `granite3-guardian:8b`: 10/10 known-bad blocked, 10/10 clean passed, 0 degraded (`gates/guard-output/fixtures/known-bad.jsonl`/`clean.jsonl`, loaded by relative path, not re-derived). No mutant — same as this unit's own `-a`/`-c` canned-engine gates versus `gates/guard-output`'s G-GO-a/b/d LIVE tests: a LIVE assertion against the real model has no deterministic engine for a mutant to perturb. | `gates/guard-output/CONTRACT.md`'s own `G-GO-adapter-b` row, previously "OWED, LIVE, not gated this round" — the model is confirmed resident (`ollama list`), so the blocker named at authoring no longer applies. |
| 2026-10-14 | Amendment: `G-GO-pin-f` (RED) / `G-GO-pin-g` (GREEN, regression floor), `g_guard_adapter_loadout_pin_test.go`. A first-draft `G-GO-pin-f` (SC_GUARD_MODEL hand-set to the fixture's own loadout tag) was found to PASS vacuously at HEAD and was rewritten to the realistic no-override case, which is RED, confirmed by actually running it against this box's real resident `llama-guard3:1b`. Gates `24GUARD-P2` (f) (loadout pin observed at `GET /v1/inventory`) and the mechanism-independent half of (g) (no-pin case reports plainly — already true, pinned as a floor). (e) categories left a named residual, not gated — no ratified mechanism. | `OPEN-FINDINGS` `24GUARD-P2`'s 2026-10-14 reviewer note: (a)/(b)/(c)/(d) already accepted; (f)/(g) still open, (e) explicitly an open design disjunction. |

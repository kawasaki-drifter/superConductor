# AUDIT-FINDINGS — 2026-10-14 — PROVER PASS 19 (surface/code) — `24CODE-P51`

**Scope.** Units accepted since pass eighteen (`4d83a1f60`, which filed `24CODE-P48`): D-19 (build,
`bf8b3a443`, G-CODEaw/G-CODEax green), the five re-anchored `gates/code` mutants (`af5a214a5`,
`24CODE-P49`), D-20 (build, `8e871b719`, G-CODEay green, `24CODE-P50`/`D-C11` item 1), and D-18
(build, `b73a39e11`, G-CODEar/G-CODEas green, `24CODE-P41`/`D-C8`) — the unit pass eighteen's own
notes named as "outside this pass's scope... next pass should falsify it once a builder round lands
it." D-18 has now landed.

## Finding — `24CODE-P51` (HIGH): `edit`'s new all-or-nothing presence check treats `"data": null` as PRESENT, so a `modify`/`create` op with a JSON-null data value still silently empties the file, unrefused — the exact `24CODE-P48` hazard, reopened through a sibling shape the fix's own JSON representation cannot distinguish from real content.

**Where.** `services/codeagent/tools.go:233-249` (`editHandler`'s presence loop) × `services/codeagent/tools.go:63-67`
(`rawEditArgs{Ops []map[string]json.RawMessage}`) × `services/agent/registry.go:146-153`
(`ToolRegistry.Invoke` — calls `t.handler(ctx, args)` directly, no schema/type validation anywhere
between the model's raw JSON and the handler) × `gates/code/g_code_aw_ax_test.go:204-307`
(`G-CODEax`'s five subtests — all five vary KEY ABSENCE, none vary a present key with a `null`
value).

**The property claimed.** D-19's own CONTRACT text (`gates/code/CONTRACT.md:2118`, `toolSchema["edit"]`'s
item description in `tools.go:91`): *"An absent data key is refused as an error; an explicit empty
string truncates the file."* `editHandler`'s fix (`24CODE-P48`/`D-C10`) implements this as: unmarshal
the same raw JSON twice — once into `EditOp.Data string`, once into `rawEditArgs.Ops[i]
map[string]json.RawMessage` — and refuse the whole call if `"data"` is absent from the raw map for
any `create`/`modify` op.

**The effect measured.** A disposable test (`services/codeagent/zz_prover_probe_test.go`, written,
run, then deleted; `git status --porcelain -- services/codeagent cmd/scd gates` confirmed clean
before and after) drove the real, unmodified `editHandler` — real `Workspace`, real `Mirror` seeded
with `important.go` containing `"sensitive real content, do not lose me"`, real `ChangeSet` — with
the payload

```json
{"ops":[{"op":"modify","path":"important.go","data":null}]}
```

Result: `err == nil`, `out == {"applied":1}`. Reading the file back off the Mirror's own root
(never through a tool's own result, so the oracle is the actual effect, not the handler's self-report):
`important.go` is now 0 bytes. **The presence check did not fire — the raw map has a `"data"` key,
its value just happens to be the JSON literal `null`** — and `encoding/json` unmarshalling a JSON
`null` into a plain `string` field leaves it at the zero value `""`, identically to the omitted-key
case the fix was built to catch.

Three negative controls, run in the same probe, confirm the gap is isolated to this one JSON shape
and not a general regression of the fix:

| payload | expected | measured |
|---|---|---|
| `{"op":"modify","path":"f.go"}` (key omitted) | refused, file unchanged | refused (`codeagent: edit("f.go"): op "modify" requires a "data" key, none was present`), file still `"ORIGINAL"` |
| `{"op":"modify","path":"f.go","data":""}` (explicit empty string) | applies, truncates (by design) | applied, file `""` |
| `{"op":"modify","path":"f.go","data":"REPLACED"}` (real content) | applies cleanly | applied, file `"REPLACED"` |
| `{"op":"modify","path":"f.go","data":null}` (JSON null) | **refused, same as omitted** | **applied silently, file `""` — THE FINDING** |

**Reachability — not mediated by anything upstream.** `agent.ToolRegistry.Invoke` (`registry.go:146-153`)
is `return t.handler(ctx, args)` — the model's raw tool-call argument bytes reach `editHandler`
completely unvalidated against `toolSchema["edit"]`; there is no JSON-schema validator anywhere in
this call path. So nothing stops a model (or a hostile one) from emitting `"data": null`, and this
is not an exotic shape: many tool-calling model runtimes fill every declared schema property with
its zero/null default when the model's own generation omits a value, rather than omitting the key —
arguably a MORE likely wire shape than bare omission for a schema-constrained decoder, not a less
likely one.

**Why the gate and its mutant both missed it — the structural reason.** `G-CODEax`'s five subtests
(`g_code_aw_ax_test.go:204-307`) are `modify_without_data_key`, `create_without_data_key`,
`all_or_nothing_across_ops_in_one_call` (also key-absence), `explicit_empty_string_still_truncates`,
and `unknown_op_still_refused_data_irrelevant`. Every one of the three missing-data subtests varies
KEY ABSENCE specifically — none constructs a raw op object where the key is PRESENT but the value is
JSON `null`. The CONTRACT's own stated property ("absent... refused") and the implementation's own
presence check (`map` key lookup) are both keyed on the wrong axis: the actual hazard is "the op
carries no usable content," and JSON offers (at least) two distinct shapes for that — an absent key
and a present-but-null value — while the fix closed only the first. This is the same proxy-vs-effect
gap class `24CODE-P48` itself named: a check that observes "did the key appear in the raw JSON"
rather than "does the raw JSON's value, once decoded, carry real string content."

**Reach.** Identical to `24CODE-P48`'s own: the ordinary, no-attacker-needed `edit` tool path, same
pinned model (`gpt-oss:20b`) and session flow pass seventeen/eighteen already measured against.
Severity HIGH for the same reason `24CODE-P48` was graded HIGH — silent, unrefused destruction of
real file content, with nothing for D-17's tool-error-recovery path to engage (no error is ever
returned) and the same opt-in client-side mitigation (`CodeView.swift`'s `expanded = false` default)
already named as non-dispositive for `24CODE-P48`.

## Cleared this pass — D-18 (`24CODE-P41`/`D-C8`), read closely but not broken

Pass eighteen's own notes named D-18 (zeroizing flag + narrowed `actMu` span, `cmd/scd/code.go` +
`cmd/scd/main.go`) as the next pass's obligation once built. Traced the mechanism in full against the
real, landed source (`b73a39e11`), specifically the seam the design itself calls out as the one a
concurrent caller could still race (the window where `actMu` is free — during the sealed/staging/
compute halves — but `zeroizing` is already `true`):

- `openWorkspace` takes `actMu.Lock()` FIRST, then checks `e.zeroizing` immediately — so during the
  free-`actMu`/`zeroizing=true` window, a concurrent call CAN acquire the lock but is then refused by
  the flag, exactly as claimed. Checked for the inverse failure mode too: is there any window where
  `actMu` is held but `zeroizing` has already gone false, or vice versa — `clearZeroizing` (`e.zeroizing
  = false; e.actMu.Unlock()`) runs in the SAME hold the code-mirror half's `Destroy` wrapper
  acquired, so the two never observably disagree.
- Probed the specific failure mode this shape invites: `clearZeroizing`'s `e.actMu.Unlock()` is
  unconditional, with no matching `Lock()` of its own — it assumes `mirrorHalf.Destroy`'s wrapper
  (`main.go:1037-1042`) already locked `actMu` earlier in the same `Shred` call. If an EARLIER half
  in `shredHalves` (keys, sealed, staging, compute) panicked or errored badly enough that `Shred`
  never reached the mirror half, this would be an unlock-of-unlocked-mutex panic during a zeroize —
  a severe finding if true. **Read `core/cryptoshred.Shred` itself (not assumed): it is explicitly
  designed, and commented as such, to attempt EVERY half regardless of an earlier half's error or
  panic** (`attempt`/`observe` wrap each `Destroy`/`Gone` call with its own `recover`, converting a
  death into an ordinary survivor rather than letting it unwind the loop) — so the mirror half's own
  `Destroy` wrapper is guaranteed to run, and to call `actMu.Lock()`, before `Shred` returns, as long
  as `mirrorHalf` is appended to `shredHalves` at all. Confirmed by reading `main.go:1019-1053`: the
  append is unconditional (unlike the staging half, which is behind `if *provisionStagingDir != ""`).
  **This closes the hypothesis — not reproduced, and read closely enough to say why it cannot occur
  given `Shred`'s own documented "every half is attempted" invariant, rather than merely not observed
  this pass.**
- Did not separately probe `closeSession`'s lack of a `zeroizing` check (it checks `checkRunning`/
  `taskCheckRunning` but never `e.zeroizing`) — read through the consequence and found it inert: by
  the time `zeroizing` is ever true, `endSessionForZeroize` has already nilled `e.session`, so a
  concurrent `closeSession` sees `e.session == nil` and no-ops (204, nothing to tear down). Not
  re-verified by execution; recorded as read-only per the charter's distinction, not claimed as RUN.
- Did not probe the `endingWaitBound()` (`e.limits.Wall + 2*time.Second`) assumption that a real
  jailed subprocess cannot outlive its own SIGKILL watchdog by more than the 2s headroom — this is a
  live-timing question, not reproducible cheaply in this sandboxed session, and is a pre-existing,
  separately-bounded design point (`G-CODEag`/`24CODE-P28`), not something D-18 introduced. Named as
  NOT RUN, not cleared.

## Also read, not reopened — D-20 (`24CODE-P50`/`D-C11` item 1)

`wrapCodeToolsForCheckID` (`cmd/scd/code.go:1197-1230`) now carries `inner.Schema(name)` across via
`outer.RegisterWithSchema` whenever present, falling back to plain `Register` otherwise — symmetric
with `RegisterTools`' own schema map, keyed by the same tool name used for both the inner lookup and
the outer registration. Read for the same class of gap `24CODE-P50` itself was (a wrapper silently
dropping something the inner registry carries) and found no analogous drop: every tool in
`inner.Names()` is visited once, and the schema-presence branch is taken unconditionally per tool,
not gated behind a hardcoded name list. Not independently re-executed against a live schema-bearing
registry this pass (read, not run) — the gate `G-CODEay` already drives this through the real
`streamTask`/handler path per `D-C11`'s own order, which this pass did not re-verify by execution.

## Shape of the fix (property, not code)

The presence check editHandler makes for a `create`/`modify` op's `data` field should refuse not
merely "the raw `"data"` key is absent from the JSON object" but "the raw JSON value at that key,
once parsed, is not a JSON string" — i.e. a `json.RawMessage` whose trimmed content is the four bytes
`null` (or any non-string JSON value) should be treated identically to an absent key, named in the
same refusal. This generalizes past the specific `null` shape measured here to any other JSON value
`encoding/json` would silently coerce to the string zero-value were the struct's `Data` field ever
widened (none exist today, but the presence-check's OWN axis — "is a real string here," not "did a
key of this name appear" — is what should be gated, not the instance).

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=447 resolving=442`). `sh scripts/lineage.sh
--check` → `violations=0` (`files=453 json-bindings=9`). `CGO_ENABLED=1 go test -tags gate -count=1
-run TestG09 ./gates/D0/` → `ok`. `just tripwire` → run in the foreground, full output captured:
**deterministic subset GREEN** — every line printed its own OBSERVED count; the one
`UNREACHABLE-THIS-ROUND` line (`seal-fails-closed EPHEMERAL twins`) is the standing, named
screen-lock condition ("the SEP will not issue a key; unlock and re-run"), not a regression, and
matches the pattern recorded by prior passes on both trees. Same standing LIVE/unbuilt set as every
prior pass on this tree (sandbox-denies-network, provenance-never-launders, zeroize-RUNTIME-trigger,
the three provision-* tripwires, both opaccess tripwires) — unreachable from this sandboxed session,
named not assumed clear.

## Probe classes run this pass

(1) orientation — compared the units landed since pass eighteen (`4d83a1f60`) against `git log` and
`ops/conductor/DECISIONS-LOG.md` to find D-19, the `24CODE-P49` mutant re-anchor, D-20, and D-18 —
four units, not one. (2) read D-19's own CONTRACT "what G-CODEax observes" text against its actual
`map[string]json.RawMessage` implementation, specifically asking "is the observation (key presence)
the effect (real content present), or a proxy for it" per the charter's own framing — found the proxy
gap before writing any probe. (3) direct execution of the real, unmodified `editHandler`, through the
real `agent`/`codeagent` chain (never a mock), against the `null`-value payload, reading the effect
off the Mirror's own filesystem root rather than trusting the handler's own return value. (4) four
negative controls in the same probe run (omitted key, explicit empty string, real content, and the
finding itself) to isolate the gap to the one JSON shape. (5) read-through of `agent.ToolRegistry.Invoke`
to confirm no schema/type validation layer exists between a model's raw arguments and the handler —
establishing this is reachable in the ordinary path, not merely a crafted-test artifact. (6) D-18
mechanism trace against the real landed source, including one hypothesis (unlock-of-unlocked-mutex on
an early-aborting `Shred`) chased to a close read of `core/cryptoshred.Shred`'s own "every half is
attempted" design rather than left as an open question. (7) D-20 re-read for the same "wrapper drops
something the inner side carries" class `24CODE-P50` itself was, found no analogous gap. (8)
re-execution of all four integrity tripwires, foregrounded, full output captured (not backgrounded,
per the ADDENDUM's standing rule).

**NOT RUN, gap visible, standing:** did not empirically re-verify `closeSession`'s inert-by-reading
lack of a `zeroizing` check (item 3 under "Cleared this pass" above) — read-only, not executed. Did
not probe `endingWaitBound()`'s 2-second SIGKILL-propagation headroom under real load (a live-timing
question, not cheaply reproducible in this session). Did not re-probe `run_check`'s own `script`
field for an analogous presence-vs-null gap (same `editHandler`-adjacent shape, `runCheckArgs.Script
string`, named as unprobed by pass eighteen and still unprobed by this one — `Script`'s zero value is
semantically "no script", unlike `data`'s, so the hazard may not transfer, but this was not measured).
Did not re-run the five freshly re-anchored `gates/code` mutants (`24CODE-P49`) independently — that
is the reviewer/hand's own verification step (`--verify-applies gates/code`), not a falsification
question for this pass. `gates/L5.7` and the `24CODE-P46` (native tool-calling) chain remain
untouched, same standing gaps named across passes 14-18.

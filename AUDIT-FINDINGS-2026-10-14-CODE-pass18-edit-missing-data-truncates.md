# AUDIT-FINDINGS-2026-10-14-CODE-pass18 — `edit`'s missing-`data` field silently empties a real file

**Prover pass eighteen on `surface/code`, 2026-10-14.** Falsifying the two units accepted since pass
seventeen (`cf222bc5a`): D-17 (`24CODE-P47`/`D-C9`, `G-CODEat`/`G-CODEau`/`G-CODEav`, accepted `211a6206f`)
and D-18 (`24CODE-P41`/`D-C8`, `G-CODEar`/`G-CODEas`, gated RED only at `314e2e20d` — not yet built, so not
in scope for falsification this pass per the charter's "units accepted since your last pass").

## Where

`services/codeagent/tools.go:220-250` (`editHandler`) × `services/codeagent/tools.go:26-30,58-60`
(`EditOp`/`editArgs` — `Data string` with no Go-level or JSON-schema requiredness) ×
`services/codeagent/tools.go:84` (`toolSchema["edit"]` — `{"type":"object","properties":{"ops":{"type":
"array","items":{"type":"object"}}},"required":["ops"]}`, the TOP-level shape D-17 froze; the nested
`items` schema is still the bare `{"type":"object"}` placeholder `H-code-m` named) ×
`services/codeagent/changeset.go:52-63,117-147` (`ChangeSet.Note`/`renderFile` — correctly tracks and
diffs whatever the mirror's present bytes are, with no concept of "this looks unintentional") ×
`superConductor/CodeView.swift:536,564-569` (`ChangeFileRow`: `@State private var expanded = false` —
per-file diff is collapsed by default, toggled open one file at a time).

## The property claimed

`gates/code/CONTRACT.md`'s own "What G-CODEat/au/av cannot see" section (added at r64, `314e2e20d`'s
sibling reviewer round) names exactly this gap and declines to gate it: *"The `edit` tool's nested
`ops[]` item schema... a correct top-level shape wrapping an item schema that is itself still the
placeholder... passes this gate. Named as a hole, not silently assumed."* `D-C9`'s ruling (`DECISIONS-
LOG.md` line 1950-1952) froze the TOP-level `properties`/`required` table (`edit` → `{"ops": required}`)
and left the nested `EditOp` shape to a future amendment. Nobody had yet measured what that gap
actually DOES, live, to the handler — the CONTRACT's own language treats it as "the schema is thin,"
not "the handler loses data."

## The effect measured

Ran the real, unmodified `services/codeagent` package directly (disposable
`zz_prover18_probe_test.go`/`zz_prover18b_probe_test.go`, both deleted before filing; `git status
--porcelain -- services/codeagent cmd/scd gates` confirmed clean before and after; `CGO_ENABLED=1 go
build ./...` clean after cleanup):

1. **Modify, no `data` key** — seeded a real file (`existing.txt`, content `"important content, do not
   lose me"`) into a real `Workspace`, built a real `Mirror`+`ChangeSet`, registered the real tool set
   via `RegisterTools`, and invoked `edit` through the real `agent.ToolRegistry` with
   `{"ops":[{"op":"modify","path":"existing.txt"}]}` — the exact JSON shape a model given the current
   nested-placeholder schema (no properties, no required list, for the item type) has no reason to
   avoid, since nothing tells it `data` exists. MEASURED: `reg.Invoke` returns `{"applied":1}`, `err ==
   nil`, the emitted `ToolEvent` carries `Outcome: "ok"`. The mirror's `existing.txt` is now `""` (0
   bytes) — **the real file's content was silently discarded, with no error anywhere in the chain.**
   `cs.Files(m)` renders this as an ordinary `op: "modify"` entry, `new_digest` equal to
   `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` — the well-known SHA-256 of the
   empty string — with no flag distinguishing it from a deliberate empty-file write.
2. **Create, no `data` key** — same setup, `{"ops":[{"op":"create","path":"new-note.txt"}]}`. MEASURED:
   `{"applied":1}`, `err == nil`, file content `""`. Lower-severity sibling of (1) (nothing pre-existing
   to lose), confirming the root cause is the shared `Data string` zero-value fallback, not something
   `modify`-specific.

**Why it is silent, mechanistically:** Go's `encoding/json` cannot distinguish "the model omitted
`data`" from "the model sent `"data":""`" when unmarshalling into a plain `string` field — both produce
the zero value. `editHandler` never checks `op.Data != ""` before calling `m.WriteFile(op.Path,
[]byte(op.Data))`; there is no analogue of `read`'s/D-17's new `confine`-level "path required" refusal
for `edit`'s own required-but-unmarked `data`. The nested schema gap and this zero-value collapse
compound: a model that DID know `data` was required would still send it; a model that doesn't is
indistinguishable, downstream, from one intentionally writing an empty file.

## Why the gate and its mutants both missed it

`G-CODEat` asserts the TOP-level `properties`/`required` table matches a frozen list — `edit` →
`{"ops": required}` — and the CONTRACT explicitly scopes this to the top level, naming the nested gap
as out-of-scope by its own hand (quoted above). No mutant in the D-17 amendment touches `EditOp`'s own
fields or `editHandler`'s body at all — the unit's four mutants (`g-codeat-placeholder-schema`,
`g-codeat-drop-required`, `g-codeau-handler-error-fatal`, `g-codeav-restore-empty-to-root`) all exercise
`read`, never `edit`. `G-CODEau` itself is scoped to exactly one tool (`read`) by the CONTRACT's own
stated precedent ("single-tool suffices... the property under test is the LOOP's generic dispatch
branch, not per-tool error behavior") — correctly, for the loop-continuation property, but that scoping
means no gate anywhere exercises `edit`'s OWN handler-level validation, which (unlike `read`'s) has none
to exercise: `editHandler` has no equivalent of `confine`'s new empty-path refusal, because nothing in
D-17 touched it. The structural reason is the same one the CONTRACT names for the schema gap and then
doesn't chase: a proxy (top-level shape match) was gated; the effect (does a plausible, schema-permitted
omission corrupt real content) was never executed.

## Reachability / blast radius

**No attacker model — the ordinary path.** Any live `code` session where the model constructs an `edit`
call and, lacking any nested-schema signal that `data` exists or is required, omits it for a `modify` or
`create` op. This is the SAME live model (`gpt-oss:20b`) and the SAME wire shape pass seventeen already
measured failing in a related way (`24CODE-P47`) — not a hypothetical entrant. Severity is HIGH, not MED,
because the failure mode is **silent content destruction**, not a refused or erroring call the operator
would notice from an error banner: `applied: 1`, no `ToolEvent` error, no loop interruption, nothing for
D-17's own new error-recovery path to even engage (there is no error to recover from).

**Client-side mitigation exists but is opt-in, not structural.** `ChangeFileRow`'s diff is collapsed
(`expanded = false` by default) per file, toggled individually — confirmed by reading
`superConductor/CodeView.swift:536,564-569`, not assumed. A unified diff WOULD show the whole file
turning blank (all `-` lines, no `+` lines) if expanded, so an operator who opens every changed file's
diff before confirming `/v1/code/apply` would likely catch this. But nothing requires that: the row's
label (`"MODIFY existing.txt"`) is IDENTICAL whether the model wrote real content or emptied the file,
and across a multi-file batch (the `ops[]` array's whole reason to exist) one truncated file is one row
among several, same shape as `24CODE-P41`/`D-C8`'s own "masked client-side only... not masked at the
server" language for a different unit in this same CONTRACT.

## Cleared this pass (negative controls, recorded per the charter's §2)

- **`run_check`'s undocumented `script` requiredness** (the CONTRACT's own second named gap, same
  section) — NOT probed this pass; named as a remaining gap, not measured either way.
- **Unknown/malformed `op` strings** (e.g. wrong case, extra fields) — read, not independently re-run:
  `editHandler`'s `switch op.Op` default case returns a clean, named error (`"unknown op %q"`) which
  D-17's own loop fix now correctly turns into a `role:"tool"` reply — this path is NOT silent, unlike
  the missing-`data` path. Not a finding.
- **Retry-after-partial-failure amplification** (hypothesis: a batch where op N fails, the model retries
  the whole batch, op 1..N-1 double-apply) — read, not executed: `Mirror.Remove` uses `os.RemoveAll`
  (idempotent on an already-missing path) and `Mirror.WriteFile` is naturally idempotent (same path, same
  bytes), so a naive full-batch retry does not compound. Not pursued further; named as read-only,
  per the charter's distinction between READ and RUN.
- **D-18 (`24CODE-P41`/`D-C8`, `G-CODEar`/`G-CODEas`)** — gated RED this round (`314e2e20d`) but not yet
  built; outside this pass's scope ("units accepted since your last pass"). Next pass should falsify it
  once a builder round lands it.

## Shape of the fix (property, not code)

An `edit` op whose semantics require content (`create`, `modify`) should REFUSE, naming the problem,
when `data` is absent from the raw JSON — not merely absent-and-defaulted — exactly as D-17 already made
`read`'s empty `path` do via `confine`. This needs an actual presence check (raw `json.RawMessage`/map
probe, or a pointer field, since a plain `string` cannot distinguish "absent" from "empty-and-intended")
so a deliberate empty-file write stays possible while an omitted field is refused instead of silently
accepted as zero bytes. Separately — and this is the CONTRACT's own already-named, still-open gap, not a
new one — the nested `EditOp` item schema wired to the model should name `op`/`path`/`data` and `op`'s
closed enum, so the model has a chance to send `data` in the first place rather than merely being
refused for omitting it.

## Tripwires (this pass)

`sh scripts/citations.sh --check` → `violations=0` (`cited=444 resolving=439`). `sh scripts/lineage.sh
--check` → pending (run alongside the commit). `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09
./gates/D0/` → pending (run alongside the commit). `just tripwire` → run in the foreground before this
pass's commit, per the ADDENDUM's own standing instruction never to background it.

## Probe classes run this pass

(1) orientation — compared the two units accepted since pass seventeen (`AUDIT-LOG.md`/git log against
`gates/code/CONTRACT.md`'s own change log) and excluded D-18 as not-yet-built. (2) read the accepted
unit's own CONTRACT section against itself, specifically its disclosed "cannot see" list, as the
charter instructs ("is the observation the effect, or a proxy for it?") rather than re-litigating the
property it DOES gate (confirmed holding, not reopened). (3) direct execution of the real, unmodified
package against two payload shapes (`modify`, `create`) a model would plausibly produce given the
undisclosed nested schema, through the real registry/handler/changeset chain, not a mock. (4) read-only
trace of the client mitigation's actual default state (`CodeView.swift`) rather than assuming either
"the UI definitely catches this" or "the UI definitely doesn't." (5) three negative controls (unknown-op
handling, retry idempotency, D-18 scope) recorded so a later pass does not re-run them blind.

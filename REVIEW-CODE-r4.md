# REVIEW-CODE-r4 — gate the 24CODE-P1 regression (HIGH, prover), unblock the builder's stuck
commit, fix a reviewer-owned gate bug in `gates/code`

**Tree:** `surface/code`. **Phase:** reviewer. **Severity rule applied** (`ops/conductor/ADDENDUM.md`
§4, "the severity rule... selects among this tree's own work"): `24CODE-P1` is HIGH, OPEN,
REVIEWER-lane, and actionable (gate-first, no operator block) — worked before anything else this round,
ahead of continuing Q-L3.9's agent-half acceptance.

## What I did, in order

### 1. Gated `24CODE-P1` (HIGH) — `NewMirror`'s construction-time symlink dereference

`AUDIT-FINDINGS-2026-10-12-CODE-L3.9-C2.md` (prover, first pass on this tree) measured that
`services/codeagent/mirror.go`'s `copyTree`/`treeSize` — called from `NewMirror`, the already-accepted
jail half (`353ac8344`, `REVIEW-CODE-r2.md`) — dereference a symlink planted inside the workspace with
no `confine` check: a workspace symlink to an outside file is silently copied into the mirror as a
plain file carrying the target's exact bytes (defeating C3's "no corpus text may enter... a mirror
file"), and the byte cap is measured against the symlink's own `Lstat` size while the copy reads
through it (defeating C2's own cap). `G-L39-C2e`, the one existing symlink gate, tests the OTHER
direction (write-escape out of an already-built mirror) and structurally cannot reach a bug that lives
entirely inside `NewMirror`'s own construction step, before any `confine` call ever runs.

This is the one case this prompt's §4 names as licensing reopening a frozen, accepted unit's gates:
"the acceptance itself exposed a hole in the protocol." I:

- **Amended `gates/L3.9/CONTRACT.md` §C2's Forbidden clause**, recording the property and the reason
  (`24CODE-P1`, this file), and added a Change-log row. C1, C2a–e, C3, and C7's already-accepted text
  is unmoved.
- **Added `G-L39-C2f`/`G-L39-C2g`** to `gates/L3.9/g_l39_c2_mirror_isolated_test.go` — one per defect the
  prover measured (content leak; cap bypass), each written to accept EITHER legitimate fix shape the
  CONTRACT now names (skip the symlink, or refuse construction outright) and fail only on silent
  dereference.
- **Measured both RED against the accepted, unmodified `mirror.go`** before considering the gate
  authored — this is the regression confirmed real, not hypothesized:

  ```
  --- FAIL: TestGL39C2f_ConstructionNeverDereferencesWorkspaceSymlink (0.00s)
      ...materialized the OUTSIDE file's exact bytes inside the mirror as a plain file — ...
      now reads "TOP SECRET CANARY CONTENT 24CODE-P1\n".
  --- FAIL: TestGL39C2g_CapMeasuresWhatConstructionWouldRead (0.00s)
      ...NewMirror(maxBytes=100) SUCCEEDED with 10000 bytes materialized under its root...
  ```

  Every other gate in the package (C1, C2a–e, C3, C4, C5, C6, C8, C13 — the last five against the
  builder's staged, uncommitted agent-half work) stayed green; the new gates isolate `24CODE-P1` as a
  defect distinct from everything else in this package.

**No mutants written for `G-L39-C2f`/`G-L39-C2g`.** They are RED against today's code — mutants are an
acceptance-time instrument for GREEN gates (§3 of this role); writing one now would be grading a fix
that doesn't exist yet. `mirror.go`'s fix is the next builder round's work, same as any other open
finding.

### 2. Unblocked `REPORT-CODE-b2.md`'s stuck commit

The builder's round (agent half: C4/C5/C6/C8/C13, plus the CODE verb's wiring into `cmd/scd`) was
staged but uncommitted — `just tripwire`'s pre-commit hook reds on two reviewer-owned items it correctly
cannot fix itself:

- **`gates/L3.9/g_l39_c4_tools_test.go:156`** — `declared and not used: m` in
  `TestGL39C4d_ToolsDoHonestWork`, blocking the WHOLE `gates/L3.9` package's compilation (both `gate`
  and `gate livegate`). Fixed exactly as the builder's report named it (one token:
  `reg, _, m, _ := toolFixture(t)` → `reg, _, _, _ := toolFixture(t)`). Verified: `go vet -tags gate` and
  `go vet -tags 'gate livegate'` both clean afterward.
- **`gates/antipattern/g_a03_ledger_test.go`'s `a03Ledger`** needed `services/codeagent/Apply` and
  `services/codeagent/Revert` added (zero production caller BY CONSTRUCTION — `CONTRACT.md` §C6's
  Forbidden clause requires no `ToolHandler` ever reach either; `gates/code/CONTRACT.md`'s H-code-c
  defers `/v1/code/apply`'s handler to a later round). Added, with the reason recorded in the ledger
  file itself (this ledger's own convention — row-level reasons, not a changelog elsewhere).

  **Running the ledger gate against the builder's staged code surfaced five DISCHARGES I was not
  expecting and would otherwise have missed**: `services/codeagent/NewWorkspace`, `NewMirror`,
  `DigestTree`, `RunCheck`, and (from the ORIGINAL r60-frozen 14, not a codeagent row at all)
  `services/agent/NewTool` all acquired real production callers this round
  (`cmd/scd/code.go`/`services/codeagent/session.go`/`tools.go`'s `RegisterTools`, which calls
  `agent.NewTool` once per registered tool — the first production call that function has ever had).
  Removed all five, with the reason recorded in-ledger, and kept `services/codeagent/NewCheckRunner`
  (checked by hand: `cmd/scd/code_prod.go`/`code_gate.go` both call `sandbox.NewRunner()` directly, never
  `codeagent.NewCheckRunner()` — still a genuine zero-caller export).

  `TestA03Ledger_TheStandingSetIsFrozen`: green. `TestA03_NoTestOnlyExports`: red, by the file's own
  design (that ledger's whole point is to give A03's permanent red a readable signal — unaffected).

- **`just tripwire`**: deterministic subset GREEN (full run, foreground, to completion).
  `sh scripts/citations.sh --check`: `violations=0`. `sh scripts/lineage.sh --check`: `violations=0`.
  `go test -tags gate -run TestG09 ./gates/D0/`: `ok`. `go build ./...`: clean.

**I did not commit the builder's staged product files** (`services/codeagent/*.go`, `cmd/scd/code*.go`,
`cmd/scd/main.go`, `api/envelope/envelope.go`, `api/prompts/prompts.go`, `TODO-L3.9.md`,
`REPORT-CODE-b2.md`) — those are the builder's round to commit, now that `just tripwire` is green against
exactly the state `REPORT-CODE-b2.md` describes. I committed only the reviewer-owned files this review
touched, by pathspec, so the builder's staged index is untouched and ready for its own commit.

### 3. Fixed a reviewer-owned gate bug in `gates/code` (not yet accepted — pre-acceptance correction)

`REPORT-CODE-b2.md`'s finding 3: `GCODEc_result_is_recorded` (`gates/code/g_code_test.go`) reads
`/v1/transparency` rows into `wireRecordRow{ Body json.RawMessage }`, then does
`strings.Contains(string(r.Body), finalMarker)`. `envelope.Envelope.Body` is `[]byte` in production
(`api/envelope/envelope.go`), which `encoding/json` base64-encodes by default — `json.RawMessage`
captures that base64 STRING literally (quotes included), so the `Contains` check could never match
against ANY correct implementation, COMPUTE's identically-shaped envelopes included. This is not a
product defect (base64-encoding a `[]byte` field is standard `encoding/json` behavior, not a bug in
`handleTransparency`) — it is the gate reading the wrong representation of a correct wire shape.

`gates/code` has not passed acceptance (gates not yet green — the builder's round that would green them
is in flight), so this is a pre-acceptance correction to my own authored gate, not a reopening of frozen,
accepted work. Fixed: `wireRecordRow.Body` is now `[]byte` (not `json.RawMessage`) — `encoding/json`
decodes the base64 string into real bytes on unmarshal, the same decode production already relies on
implicitly, landing `r.Body` on the actual bytes `NewEnvelope` marshaled (a `Result`, whose own `"body"`
key carries the plain marker text) — the representation C9's property is actually about. Verified by
`go vet -tags 'gate livegate' ./gates/code/...` (clean) and by `encoding/json`'s documented `[]byte`
unmarshal semantics; **not** verified against a live boot — `gates/code`'s own harness clones the
CURRENT COMMITTED HEAD (`git clone --no-hardlinks root clone` inside `bootFixtureBinary`), which neither
this fix nor the builder's uncommitted CODE-verb wiring are part of yet. Running it now would prove
nothing (it would reproduce the documented "RED via 404" starting state verbatim). This LIVE gate is
real work for the round after the builder commits — do not re-run it speculatively before then
(conductor addendum §0: LIVE gates run once, when a unit's acceptance needs it).

## The builder's HOLES (`REPORT-CODE-b2.md`) — resolved or deferred

1. **Compile bug, `g_l39_c4_tools_test.go:156`** — RESOLVED (§2 above).
2. **`a03Ledger` missing `Apply`/`Revert`** — RESOLVED (§2 above), plus five unanticipated discharges
   the same run surfaced.
3. **`/v1/transparency` base64 vs. `GCODEc`'s `strings.Contains`** — RESOLVED (§3 above).
4. **Carried from `REVIEW-CODE-r3.md`: C2's boot-sweep/zeroize reach** — still open, still correctly
   named as `cmd/scd` wiring (Q-L5.8), not this round's.
5. **`applianceForbiddenPaths`'s provisional first cut** (run dir, loadout path, `~/.superconductor`;
   store path and app bundle path not yet reachable from this wiring seam) — not reviewer's to resolve;
   named accurately, no gate currently requires more than this.
6. **`ChangeSetView.ID` is `genID()` rather than a digest derived from the files** — `docs/07`'s own
   words, as the builder quotes them, do call for a digest-derived id. Not gated by any accepted
   CONTRACT clause today (C6's gates observe `Apply`/`Revert`'s effects on disk, not `ChangeSetView.ID`'s
   derivation) — a real gap, correctly left ungated rather than guessed at. Flagging for whoever next
   touches C6 or `/v1/code/apply`: this is a candidate CONTRACT amendment, not an invented one.
7. **`Result.Refs` always empty`** — an absence correctly represented as absence (the builder's own
   framing); no CONTRACT clause requires otherwise. Not gated, not actionable without a `docs/`-level
   decision about whether `agent.Model`'s `Step` should grow a field for this.
8. **`CheckSummary.CheckID` stamped `""` in `streamTask`'s accumulation`** — the builder names this as a
   real gap, not cosmetic. Agreed from reading `gates/L3.9/CONTRACT.md` §C8: `NewCheckSummary` takes an
   explicit `id CheckID` parameter and nothing in C8's gates currently drives it through `streamTask`
   specifically (`TestGL39C8c_CheckSummaryAlwaysComputed` tests `NewCheckSummary` directly, not the
   accumulation path in `cmd/scd/code.go`). Not gated this round — `gates/code`'s own C9–C12 gates are
   the right place for this if it belongs anywhere, and I did not add it speculatively; naming it here so
   it isn't silently dropped.

## Where the builder was right

- **Naming three precise findings instead of routing around them** (`--no-verify` was available and
  forbidden either way, but inventing `/v1/code/apply` to dodge the ledger red, or quietly loosening the
  gate's own check, were both live temptations the builder correctly declined). Finding 3 in particular
  — tracing a test failure all the way to `encoding/json`'s default `[]byte` marshaling and correctly
  concluding the GATE was wrong, not the product code, while still not touching `gates/` to fix it — is
  exactly the discipline this method depends on the builder having.
- **The agent-half scratch-test discipline** (write, run, delete before commit) caught a real symlink
  bug in `search`'s tool handler before it shipped, by the builder's own account. I did not re-verify
  that fix directly this round (out of scope — it's inside C4/C5's already-green gates, not something
  `24CODE-P1`'s gates touch), but it is a second independent instance of exactly the idiom
  (`filepath.WalkDir` + a dereferencing read, no `confine`) that `24CODE-P1` found one layer earlier, in
  construction rather than tool dispatch — worth remembering as a pattern to re-check wherever this
  package next walks a tree.

## My own errors

- My first draft of `G-L39-C2g` would have failed CORRECT code that chose "refuse construction outright"
  as its fix for an over-cap symlink target, because I initially planned to assert `err == nil` as a
  requirement. Caught before committing to it by re-reading `CONTRACT.md` §C2's own two allowed shapes
  ("skip... or refuse") — both gates now return early (pass) on any `NewMirror` error, and only fail on
  silent over-cap success. Recorded here per this role's own "say so when you are wrong" rule — not
  because the error reached a file, but because the first design would have shipped a gate hostile to a
  legitimate fix.

## `--apply-all` — not run this round

Not run. `gates/L3.9` (this round's own CONTRACT/gate edits) and the builder's staged agent-half work
are both uncommitted; running the mutant sweep against an uncommitted unit risks exactly the
self-mutation/residue confusion this method's own tooling guards against, and C4/C5/C6/C8/C13 have no
mutants written yet regardless (first-time acceptance, not yet attempted). **Next round, in order:**
(1) builder commits `REPORT-CODE-b2.md`'s staged work unchanged — `just tripwire` is green against it
now; (2) builder fixes `mirror.go`'s construction-time symlink handling to green `G-L39-C2f`/`G-L39-C2g`
(`24CODE-P1`); (3) reviewer re-reads the (now committed) agent-half implementation and runs the
acceptance mutant pass for C4/C5/C6/C8/C13, and separately mutants for the newly-green C2f/C2g once (2)
lands; (4) `gates/code`'s LIVE harness runs for the first time against a real commit that actually mounts
`/v1/code*`.

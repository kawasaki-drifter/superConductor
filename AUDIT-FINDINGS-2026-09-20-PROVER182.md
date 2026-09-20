# AUDIT-FINDINGS — PROVER PASS 182 (2026-09-20)

**At HEAD `19301d447` (previous pass: 181 at `831f448fe`). Working tree carries uncommitted builder work
on top of HEAD** — `scripts/lineage.sh`'s `G-LIN-i` attestation-reading fix (CONTRACT.md §9), the renamed
`gates/lineage-census/g_lin_i_attestation_test.go`, and a formatting correction to `ops/conductor/
MBOM-ATTESTATION.md` — per `TODO-lineage-census.md` Round 7, blocked on commit by the standing
`lineage-census-reach` declared-count tripwire (reviewer-owned bump, 18→19, not yet landed). This pass
measured against the tree AS IT SITS, working-tree fix included, because that is what is about to become
the accepted state.

## What was accepted/authored since pass 181 (`831f448fe`..`19301d447`)

- `aef8f2c1c` — `G-CIT-l` authored gate-first (`24CONF-P11` direction A). RED at authoring, no fix yet —
  not a target for falsification this pass (nothing to falsify in an intentionally-red gate).
- `b0fb271f5`/`3fe545ef8`/`427c23ef3` — an exam-residue incident (`gcit-i-the-exemption-is-silent.sh`
  temp-mutant misfired, dismissed, restored, reported). Read the report; no residual concern found — the
  repair matches the file's own pre-mutation state and `citations.sh --check` is `violations=0`.
- `19301d447` — `REVIEW-r166`: `24LINEAGE-P5` items 3+5 — the `docs/01` T1-anchor prepared diff (reserved
  set, correctly staged rather than edited in place) and `gates/lineage-census/CONTRACT.md` §9 (`G-LIN-i`),
  gate-first, verified RED against the live census at authoring.
- **Uncommitted, working tree only:** the builder's `G-LIN-i` fix (Round 7, `TODO-lineage-census.md`) —
  `scripts/lineage.sh`'s manifest-reading arm, and the `.pending-builder-fix` suffix dropped from the gate
  file. This is the freshest, least-scrutinized code in the tree and the main target of this pass.

## Probe classes run

1. **Live zero-mutation execution against a constructed fixture**, not the Go test harness — built an
   isolated 33-file base tree (mirroring `helpers_test.go`'s `newBase`) under `build/prover-tmp/` (the
   session sandbox does not permit writes outside the repo root, so `/tmp` was unavailable; used the
   project's own scratch convention instead of `git stash`/worktree tricks that would touch shared state).
   Confirmed the base answers `un-attested=1` clean-with-no-manifest (matches `G-LIN-i.1`'s own assertion),
   then confirmed a bare `ATTESTED: olmo3:7b — origin: sighted` line correctly silences it (`un-attested=0`)
   as a control before varying anything.
2. **Grammar-axis variation on the manifest line** — the CONTRACT's own explicit claim ("regardless of
   column order or surrounding markdown table syntax") named the axis to vary; tried a markdown-table-cell
   wrapping and a bullet-list wrapping, both natural ways a human (or the builder itself, twice, on the two
   real rows) writes a "row" in a markdown ledger.
3. **CONTRACT-vs-code cross-check** — read CONTRACT.md §9 in full before running anything, extracted every
   sentence stating a property, and checked each one against `scripts/lineage.sh`'s actual regex/awk/sed
   pipeline rather than against the gate's fixtures (which only exercise what their author anticipated).
4. **Fixture-vs-property gap check** — read `gates/lineage-census/helpers_test.go`'s `manifest()` builder
   and `g_lin_i_attestation_test.go`'s four subtests line by line to confirm no existing fixture already
   covers the wrapped forms (none do — `manifest()` always emits the bare form).
5. **Tripwire re-confirmation** (§3) — see below. Note: this pass's own first probe attempt tripped a
   REAL tripwire regression as a side effect (own-goal, disclosed in full below) and was cleaned up before
   re-confirming.
6. **§4b intent check** — re-read `docs/00` §3 fresh (not from memory). `G-LIN-i`/`24LINEAGE-P6` reaches
   `docs/00` §3's full-lineage sentence and "the MBOM is the deliverable this rule is measured by" in one
   hop; no drift found in my own summary against the file.

## Finding: `24LINEAGE-P6` (MED) — CONTRACT §9's markdown-tolerance claim is false of the shipped read

Filed as a full row in `OPEN-FINDINGS.md`. Summary of the measurement for the record:

**Property claimed** (`gates/lineage-census/CONTRACT.md` §9): an `ATTESTED: <name>` marker attests a
binding's name "case-insensitively, regardless of column order or surrounding markdown table syntax — the
gate only requires the marker line, not a specific table shape."

**Mechanism** (`scripts/lineage.sh`, working-tree fix): `grep -Ei '^ATTESTED:[[:space:]]' "${manifest_rel}"`
— anchored at column 1. Nothing strips a leading `|`, `-`, `>`, backtick, or indentation before matching.

**Effect measured**, real script, isolated fixture, three runs in sequence, same binding
(`provisioning/loadout.json`'s `"ollama_tag": "olmo3:7b"`) held constant, only the manifest varied:

| manifest line | `un-attested=` |
|---|---|
| `ATTESTED: olmo3:7b — origin: sighted` (bare, control) | `0` |
| `\| ATTESTED: olmo3:7b \| origin: sighted \|` (markdown table cell) | `1` |
| `- ATTESTED: olmo3:7b — origin: sighted` (bullet list) | `1` |

Full output for the table-cell case:

```
UNATTESTED-JSON provisioning/loadout.json:olmo3:7b
LINEAGE: exempt: gates/ (hostile fixtures) · ops/*-evidence/ (frozen evidence) · vendor/ build/ node_modules/ archive/ .wip-parked/ (root only) · comments (prose is not a binding)
LINEAGE: not walked: .md .txt (prose and plain lists) · every other file type not named under WHAT IS A BINDING (.log .diff .tmpl .pbxproj … and extensionless files) — a name there is neither judged nor certified
LINEAGE: evidence-zone bindings: 0
LINEAGE: un-attested=1
LINEAGE: files=33 json-bindings=1 violations=0
```

**Not contrived — already true of the committed manifest this same round.** `ops/conductor/
MBOM-ATTESTATION.md`'s two real rows were originally hand-written backtick-wrapped
(`` `ATTESTED: gpt-oss:20b` ``), which is the identical failure mode one character simpler (a single
leading backtick instead of a pipe or hyphen). The builder found this independently while sanity-checking
the real tree beyond the gate's own fixtures (`TODO-lineage-census.md` Round 7, item 4) and fixed the two
rows in place. **That fix repairs today's two rows; it does not repair the mechanism**, and CONTRACT §9's
text still promises tolerance the code does not have. Any future row written as a table cell, a bullet, a
blockquote, or otherwise indented reproduces the same silent failure — and since `un-attested` never gates
the exit code or the `violations` count (by design, per CONTRACT §9's own frozen surface table), nothing
downstream notices. The manifest can silently stop attesting a row with no red gate and no error — only a
human noticing `un-attested=<n>` moved.

**Why the gate and its own author's testing missed it:** `gates/lineage-census/helpers_test.go`'s
`manifest(t, root, lines...)` fixture builder — shared by all four `G-LIN-i` subtests — unconditionally
emits `"ATTESTED: " + l + "\n"`, the bare form, every time. No subtest in `g_lin_i_attestation_test.go`
constructs a wrapped line, so CONTRACT §9's explicit "regardless of ... markdown table syntax" clause has
never been exercised by anything that runs. The builder's own round-7 report names the backtick case as a
"Hole, flagged for the reviewer, not mine to fix" and correctly identifies it as a missing fixture — but
frames it as one specific wrapping (backticks) rather than the general contradiction between the CONTRACT's
tolerance claim and the anchored-at-column-1 implementation, so a fixture keyed only to backticks would
re-pass a table-cell or bullet variant.

**Reachability / blast radius:** live and immediate, not latent — the two real rows in the tree already
hit this once, this same round, before the builder caught it by hand. Blast radius is bounded because
`un-attested` is advisory-only today (does not fail a build or block a commit) — but that is exactly the
property D-10's ruling and this whole arm exist to make trustworthy for "a future signed MBOM."

**Shape of the fix, not code:** a reviewer choice between (a) widen the marker read to strip a leading
table-cell/list/blockquote/backtick wrapper before anchoring on `ATTESTED:`, with fixtures for at least
table-cell, bullet, and backtick forms, or (b) narrow CONTRACT §9's own text to state plainly that the
marker must be the first token on its own line, dropping the "regardless of ... surrounding markdown table
syntax" clause it currently makes false. Either way, `G-LIN-i` needs at least one subtest that wraps the
marker in something, which none of its current four do.

## Own-goal, disclosed rather than silently corrected

The first probe attempt built its fixture (including throwaway `.py`/`.go`-shaped files, copying
`helpers_test.go`'s `newBase` pattern) under `build/prover-tmp/` inside the live repo (the sandbox refuses
writes to `/tmp`, so this session used the repo's own `build/` scratch convention instead). Running
`just tripwire` with that fixture still present tripped a REAL, different tripwire —
`TestA05_PythonZoning` (`antipattern-live-set`) — because `build/prover-tmp/base/tools/t0N.py` are `.py`
files outside `ingestion/`/the sandbox and `A05`'s scan is not restricted to the census's own exemption
zones. This is exactly the standing gotcha this project has already recorded once (scratch `.py`/`.go`
left in the repo tree is in the exam, not outside it) — cleaned up immediately (`rm -rf build/prover-tmp`)
and re-ran `just tripwire` to confirm the regression was self-inflicted and fully reverted: `A05` back to
green, only the pre-existing, disclosed `lineage-census-reach` declared-count mismatch (18 declared, 19
observed — the known Round-7 commit blocker, `TODO-lineage-census.md`) remained. No lasting effect on the
tree; recorded here so a probe-class log stays honest about what actually touched the tree this pass, not
just what was intended.

## §3 TRIPWIRES

- `sh scripts/citations.sh --check` — live tree: `violations=0`, `cited=346 resolving=341 declared=0`.
- `sh scripts/lineage.sh --check` — live tree (working-tree fix included): `violations=0`, `un-attested=0`,
  `files=374 json-bindings=10`.
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` — `ok`.
- `just tripwire` (deterministic subset) — **RED, for the known/disclosed reason only**: every named
  deterministic tripwire property (`no-unauthenticated-file-read`, `record-append-only` surface+effect,
  `record-tamper-EVIDENT`, `record-survives-reopen` both arms, `provenance-never-launders`,
  `sandbox-read-contained`, `injection-tag-at-ingest`, `no-fake-controls`, both `antipattern-live-set` and
  its two sub-lines) EXECUTED GREEN this round. The one failure, `lineage-census-reach (24LINEAGE-P2)`,
  fails for the exact reason `TODO-lineage-census.md` Round 7 already discloses — the working-tree fix adds
  a 19th genuinely-passing top-level `TestGLin_` test while the declared count (`gates/D0/
  g10_tripwire_membership_test.go`, `justfile:318`) still says 18 — and is not a new regression this pass
  found; it is the reviewer-owned landing step still pending.
- LIVE block (seal / sandbox-by-enforcement / provenance-under-live) — **unreachable this pass**, standing,
  no hardware-day session. Last genuinely proven per prior passes' own disclosure; not re-claimed here.

## §4b — intent check

Re-read `docs/00` §3 fresh (not from summary/memory) before judging `G-LIN-i`. The full-lineage rule
sentence and "the MBOM is the deliverable this rule is measured by, and `scripts/lineage.sh --check` is
its census" are both present verbatim as read. `24LINEAGE-P6`'s subject (`G-LIN-i`/MBOM-ATTESTATION) is
D-10's ruled mechanism for closing the property-vs-proxy gap `docs/00` §3 already names directly — no
chain through loop-introduced scaffolding, one hop to the frozen doc. No drift found in my own working
summary against the file; nothing else surfaced this pass that would call for a §4b OPERATOR-lane row.

## Cleared

- `G-LIN-i`'s core mechanism for the bare/unwrapped marker form: exact-match silencing (no prefix credit,
  measured — `gpt-oss:20b`'s attestation does not silence `gpt-oss:120b`, per the gate's own
  `no_prefix_credit` subtest, re-derived independently against the live script during this pass's control
  runs), case-insensitivity, the disjointness from `DENY`-caught bindings (not double-counted), and the
  CANNOT-ANSWER-on-unreadable-manifest path all measured consistent with CONTRACT §9 for every fixture the
  gate itself already carries.
- `grep -vFxf`-based "clean bindings" isolation (`scripts/lineage.sh:230`): re-derived the logic by hand
  against `hits`/`hits2`/`hits3` construction; line-number-prefixed (`grep -n`) entries make exact-line
  matching unambiguous even when two bindings share identical JSON text, so no false-merge risk there.
- The exam-residue incident report (`REPORT: exam-residue incident gcit-i-the-exemption-is-silent`,
  `427c23ef3`): read in full, repair matches the file's own pre-mutation state, no residual concern.

## Not run (gap visible)

- `G-CIT-l`'s eventual fix (citing-walk git-awareness) — currently RED-by-design (gate-first, no fix
  landed), nothing to falsify yet. Revisit once a builder fix lands.
- A live-hardware pass on the LIVE tripwire block — standing gap, unreachable this session as in every
  recent pass.
- Whether `gates/D0`'s own sibling machinery has an equivalent markdown-tolerance claim anywhere else in
  the tree (`PROSPECTIVE:`/`KNOWN` exemption channels were spot-read for the §4b/cross-check pass but not
  exhaustively swept for the same wrapped-marker failure mode).

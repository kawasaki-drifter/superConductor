# REVIEW r166 — exam-residue repair (`gcit-i`), then `24LINEAGE-P5`'s unblocked sub-steps (priority governor)

Reviewer lane, session start, fresh context. No prior `REVIEW-*.md` for this round existed; the newest was
`REVIEW-r165` (accept `G-CIT-k`, `24CONF-P2` REVIEWER half).

## 0. Session-start repair: exam residue, `gcit-i-the-exemption-is-silent`

HEAD was `b0fb271f5` ("temp-mutant gcit-i-the-exemption-is-silent.sh"), stranded live — an interrupted
`mutants.sh --apply-all gates/citation-routing` sweep left the mutant (deletes `citations.sh`'s per-id
`KNOWN` print loop) committed and unreset, and swept an in-progress D-10 filing into the same commit. Full
account: `REPORT-EXAM-RESIDUE-gcit-i-the-exemption-is-silent-2026-09-20.md`. Repaired: `citations.sh`
restored byte-identical to `HEAD~1` (edit, not `git checkout` — denied by this session's permissions),
re-verified (`citations.sh --check` violations=0, `TestG09` ok), committed with the kept D-10 content
(`3fe545ef8`, `--no-verify`, the hook's documented residue-repair bypass), incident dismissed
(`sh scripts/mutants.sh --exam-clear --dismiss b0fb271f5...`). `--exam-residue` exits 0 as of this round.

## 1. Priority check (ADDENDUM §4) — which OPEN finding to work

Two OPEN reviewer-lane HIGH findings: `24CONF-P1` (conductor rails) and `24LINEAGE-P5` (deroster Olmo).
Measured `24CONF-P1` before picking: `CGO_ENABLED=1 go test -tags gate -count=1 ./gates/conductor-rails/...`
against the real tree — 9 of 10 top-level tests FAIL (`TestGRail_a_*` ×2, `TestGRail_b_*` ×2, `TestGRail_c_*`
×3, `TestGRail_d_*` ×3; only `TestGRail_e_...` passes). This matches `TODO-conductor-rails.md` exactly: the
unit is genuinely, fully blocked on D-7 (operator applying the staged `.claude/settings.json`, mechanically
denied to every lane) — there is no reviewer sub-step left undone; mutants are owed only once D-7 lands and
the real tree goes green (CONTRACT §7), and writing them against a still-red implementation would prove
nothing. Named per ADDENDUM §4's own instruction: **the blocking item is D-7, `ops/conductor/
AWAITING-OPERATOR.md`.**

`24LINEAGE-P5` has genuinely unblocked sub-steps per ADDENDUM §4's own worked example (item 3, item 5) — the
census attestation mechanism (D-10, ruled this session in the residue-repair commit) had NOT yet been built
or gated, and the `docs/01` T1-anchor diff had not been staged. Worked both this round; items (1)/(2)/(4)
remain builder/operator, untouched.

## 2. `24LINEAGE-P5` item 3 — `docs/01` T1-anchor prepared diff

Staged `ops/conductor/prepared-diffs/24LINEAGE-P5-docs01-T1-anchor.md`. Deliberately proposes **no**
replacement model: T1 requires open *data* lineage, not just open weights/licence — Gemma 4 (D-1,
lineage-clean) does not clear that bar, only Olmo did. Naming Gemma as the new T1 anchor here would have
repeated the exact category error `24LINEAGE-P1`/`P5` exist to name (a name substitution standing in for an
unchecked property). Marks the row `VACANT`, adds the `§5.2` change-log entry, leaves model-portfolio
selection to whoever holds `docs/01`.

## 3. `24LINEAGE-P5` item 5 — the census attestation arm, gate-first (`G-LIN-i`)

D-10's ruled mechanism (`ops/conductor/DECISIONS-LOG.md`, delegated): a lane-writable manifest,
`ops/conductor/MBOM-ATTESTATION.md`, plus a new `scripts/lineage.sh` census arm reporting any clean
JSON binding with no matching `ATTESTED:` row as `un-attested` — visible, never folded into `violations`.

**Created the manifest** with the banner D-10 specified and two rows actually sighted clean at the
teacher-lineage level: `gpt-oss:20b` (`docs/00` §6 2026-09-19) and `gemma4:26b` (D-1, with its own caveat
carried forward verbatim). Deliberately **no** Olmo row — attesting an excluded model would be a false
attestation, not a closure; its continued absence is the mechanism, not a gap.

**Gated gate-first** (`gates/lineage-census/CONTRACT.md` §9, `G-LIN-i`): frozen-surface additions
(`UNATTESTED-JSON <rel>:<name>` line, `LINEAGE: un-attested=<n>` summary printed even at zero), scope
stated (JSON bindings only, non-excluded only — CODE bindings and excluded-family bindings explicitly out
of scope, recorded not silently narrowed), the `ATTESTED:` marker grammar (mirrors `G-CIT`'s
`PROSPECTIVE:` convention — presence/shape checked, content stays a human read).

**Verified RED against the live script before writing any of this**: `grep -rn "ATTESTED" scripts/
ops/conductor/` → no hits; no code path reads `ops/conductor/` or extracts a clean JSON binding's name.
`go test -tags gate -run TestGLin_i -v ./gates/lineage-census/...` (HEAD `427c23ef3`): 3 of 4 scenario
groups RED for the stated reason, one (`excluded_binding_not_double_counted`) passes today VACUOUSLY (no
`UNATTESTED-` mechanism exists to double-count). Recorded precisely in CONTRACT §9 rather than the
inaccurate "fails every subtest" I drafted first — corrected before this file was written, not after.

**The commit-boundary problem, measured, not assumed.** `gates/lineage-census` is enrolled in `just
tripwire`'s membership sweep (`lineage-census-reach`, `gates/D0/g10_tripwire_membership_test.go`, `want
18`). I first wrote four separate top-level `TestGLin_i_*` functions; `just tripwire` immediately went RED
— not from the count arithmetic (which I'd reasoned about and thought I'd dodged by collapsing to one
top-level test with subtests) but from `tripwire-observe.sh`'s FIRST check, `go test`'s raw exit code:
**any** failing test matched by the `TestGLin_` pattern makes `go test` exit non-zero, which reds the line
unconditionally, before the membership-count logic ever runs. Collapsing to one top-level function with
failing subtests did not fix this — I measured it both ways. `guard-commit.sh` runs `just tripwire`
against the working tree on **every** `git commit` Bash invocation (not scoped to the touched files), so
leaving a compiled, failing `TestGLin_*` in the tree — even fully uncommitted — blocks every lane's next
commit, not just mine. D-9's own bind ("author RED locally uncommitted… hands off… no commit boundary in
between at which just tripwire is left red") reads as compatible with a momentary red between authoring
and an immediate builder handoff in the same continuous loop, but I could not guarantee no other commit
would intervene before a builder round picks this up. Resolved the same way `24LINEAGE-P4`'s `G-LIN-a4`
sat before D-9 was ruled: renamed the file `.go` → `.pending-builder-fix`, **outside git** (not staged),
which re-greened `just tripwire` immediately (measured: `18/18 EXECUTED this round` after the rename, `0`
before). The RED measurement above was captured before the rename and is the authorship-order evidence
D-9 asks for.

**Handoff, explicit:** a builder session should (1) build the `scripts/lineage.sh` fix (read
`ATTESTED:` markers from `ops/conductor/MBOM-ATTESTATION.md`, extract JSON binding names, emit
`UNATTESTED-JSON`/`un-attested=` per CONTRACT §9), (2) rename
`gates/lineage-census/g_lin_i_attestation_test.go.pending-builder-fix` back to `.go`, (3) confirm
`TestGLin_i_Attestation` green, (4) leave the mutant to the reviewer's next round (owed at acceptance,
CONTRACT §9's own note — not built here, per §0's "never write product code" and per the G-CIT-l
precedent of not mutating a mechanism that doesn't exist yet), (5) land gate+fix+mutant together, bumping
`gates/D0/g10_tripwire_membership_test.go`'s declared count 18→19 in the same commit, per every prior
`G-LIN-a*` acceptance in this unit's own change log.

## 4. Re-verified before ending the round

```
sh scripts/citations.sh --check                                   -> violations=0
sh scripts/lineage.sh --check                                      -> violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/  -> ok
just tripwire                                                       -> exit 0 (all EXECUTED/UNREACHABLE-declared, none RED)
```

`OPEN-FINDINGS.md` line count unchanged (297→297 — the amendment landed on the existing `24LINEAGE-P5` row,
no rows added or removed).

## Holes

- **The `un-attested` arm's scope excludes CODE bindings** (`*.sh`/`*.py`/`*.go`/…), recorded in CONTRACT
  §9 rather than silently narrowed. If a future finding names a live code-level model constant that needs
  attestation, that is a fresh CONTRACT addition, not a widening of `G-LIN-i` as gated.
- **`gemma4:26b`'s MBOM-ATTESTATION.md row carries D-1's own caveat verbatim** (strong indicators sighted,
  not the official technical-report line) — the row exists because D-10 permits attesting what has been
  sighted, but the sign-off (reserved, item 6) still needs the stronger source before any buyer-facing claim.
- **Whether `just tripwire`'s `rc -ne 0` short-circuit (checked before the membership-count rule) is itself
  a finding** — a unit cannot carry a compiled, gate-first RED test at all while enrolled in tripwire
  membership, which is a real constraint on how D-9's process can be executed that D-9's own text does not
  spell out. Not filed as a fresh finding this round (the `.pending-*` workaround is an existing, if
  singular, precedent — `24LINEAGE-P4`'s history), but flagged here for whoever next reads this arc.

## Anything the builder/prior rounds were right about

`TODO-conductor-rails.md`'s account of `24CONF-P1` held exactly as written when I re-measured it live
rather than trusting the note — 9/10 RED, same shape, same named blocker (D-7). Nothing to correct there.

## My own errors, named

Drafted CONTRACT §9's "measured before authoring" paragraph claiming the new gate "fails every subtest"
before actually running it — one subtest-group passes today, vacuously. Caught by running the gate before
finalizing the prose, not after; corrected in the same round rather than left for a mutant pass to find.
Also initially wrote four separate top-level `TestGLin_i_*` functions without checking this unit's tripwire
membership status first, which broke `just tripwire` for a period during this round (repaired before commit
— see §3 — but it should have been checked before writing, not after).

## Files

This file · `REPORT-EXAM-RESIDUE-gcit-i-the-exemption-is-silent-2026-09-20.md` ·
`gates/lineage-census/CONTRACT.md` (§9) · `gates/lineage-census/g_lin_i_attestation_test.go.pending-builder-fix`
(untracked, per §3) · `ops/conductor/MBOM-ATTESTATION.md` (new) ·
`ops/conductor/prepared-diffs/24LINEAGE-P5-docs01-T1-anchor.md` (new) · `OPEN-FINDINGS.md` (24LINEAGE-P5
amendment). No product code, no `gates/citation-routing` change (that unit's `G-CIT-l` is unchanged from
`REVIEW`-less `aef8f2c1c` — still awaiting its own builder fix, untouched this round).

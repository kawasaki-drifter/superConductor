# REVIEW r153 — D-3 landed: A05's `ops/<x>-evidence/` exemption, its premise observed per round, and the tripwire GREEN

Under the standing build-autonomy delegation (`docs/00` §6, 2026-09-19). Everything below is **delegated**, not
operator-reviewed. Arc 1, reviewer lane, second pass — it discharges what `REVIEW-r152` left owed.

## Phase triage

B-shaped, as r152 said: no QUEUED unit is gateable (`24RETR-P21` is a builder campaign parked on its own
Phase-1 off-ramp) and `just tripwire` was red. **D-3 was ruled** (`ops/conductor/DECISIONS-LOG.md`, delegated)
with three bindings on this lane; this pass applies them.

## Result

`just tripwire` **GREEN** ("deterministic subset GREEN — every line above printed its own OBSERVED count").
`sh scripts/citations.sh --check` `violations=0` · `sh scripts/lineage.sh --check` `files=355 violations=0` ·
`TestG09` `ok`. Four commits: `656e262a0` (the builder's A04 fix, landed here because guard-commit fail-closes on
the A05 red the builder could not clear), `8383dd504` (the exam), `649ac9c37` (D-3 records),
`b5ac97a45` (a mutant repair — see *my errors*). This file lands in a fifth.

## D-3, binding by binding

**1. Exemption shape — done.** `TestA05_PythonZoning` skips a directory iff `a05EvidenceDir(rel)`: exactly two
segments, first `ops`, second ending `-evidence`. `TestA05_EvidenceExemptionIsExactSegment` pins the predicate's
boundary (12 cases: `ops`, `ops/some-note`, `ops/x-evidence-old`, `ops/evidence`, `ops/a/b-evidence`,
`opsx/y-evidence`, `services/x-evidence`, `cmd/ops/x-evidence`, …).

**2. Both halves, observed — done.**
(i) Nine `a05-python-in-*` mutants: a `.py` under each of `cmd/ services/ api/ core/ app/`, under `ops/` bare,
under `ops/<x>/`, under `services/<x>-evidence/` (right suffix, wrong first segment) and under
`ops/<g>/<x>-evidence/` (three segments). All RED. **The exempt half is observed by the tree itself:** 17
evidence `.py` files are present and the gate is green over them — a rule that rejected everything would not be.
(ii) `TestA05_ProductTreeNamesNoOpsPath`: no non-test, non-comment Go or Swift source, and neither the `justfile`
(full-line `#` comments stripped) nor `project.pbxproj`, names an `ops/` path. Scanners are a tokeniser
(`go/scanner`) and a small state machine (Swift) — **not regexes over source** — and
`TestA05_OpsLiteralScannersSeeCodeNotComments` runs 22 constructed cases both ways: a literal after
`"https://…"` on the same line is SEEN (a `//`-stripping regex would hide it), a quote inside a comment is not
invented, `devops/x` `stops/x` `dev-ops/x` are not hits. The walk is **default-in** (a new top-level dir is
scanned until someone excludes it) and carries a not-vacuous floor: it must reach `cmd services api core
superConductor` and find literals in both languages. Three `a05premise-*` mutants (Go literal, Swift literal,
justfile recipe) — all RED; the Swift one matters because the app target already carries several *comments*
naming `ops/…` notes (`App.swift`, `Answer.swift`, `AskClient.swift`), so a naive scan reds on the tree as it stands.

**3. Doc catches up — done.** The prepared `docs/05` §8 row was applied verbatim (append only; §2 untouched). No
hook refused it. That row says the exemption is "gated both ways" — it is, as above.

**Wired into the tripwire, not just `just gates`.** New `obs` line + a NEW `declaredIndex` entry
(`a05-ops-evidence-exemption-premise (D-3)`, `--want 3`) rather than widening the existing
`antipattern-live-set` line — a new member leaves the old declaration byte-identical, the smaller frozen-gate
edit. Recorded in `gates/D0/CONTRACT.md`'s change log, as g10's header requires.

## The `--apply-all` result, verbatim (second sweep, at `b5ac97a45`)

```
$ sh scripts/mutants.sh --apply-all gates/antipattern
  a03ledger-a-new-zero-caller-export.sh: RED  (gate TestA03Ledger_TheStandingSetIsFrozen caught it, -tags 'gate'; GREEN before the mutation)
  a03ledger-b-ops-evidence-launders-a-caller.sh: RED  (gate TestA03Ledger_TheStandingSetIsFrozen caught it, -tags 'gate'; GREEN before the mutation)
  a04-fake-control-in-script.sh: RED  (gate TestA04_NoFakeControls caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-api.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-app.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-cmd.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-core.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-bare-file.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-nested-evidence.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-ops-note-dir.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-services-evidence-lookalike.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05-python-in-services.sh: RED  (gate TestA05_PythonZoning caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-go-ops-literal-in-product.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-justfile-runs-an-ops-probe.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
  a05premise-swift-ops-literal-in-product.sh: RED  (gate TestA05_ProductTreeNamesNoOpsPath caught it, -tags 'gate'; GREEN before the mutation)
MUTANT PASS: every recorded mutant made its gate RED (each GREEN before its mutation).
```
(The runner's per-mutant `mutant … applied` / `restore_tree: removed …` lines are omitted; the verdict lines are
complete.) Tree verified restored after the sweeps: same dirty set as before, no stray dirs, `--exam-residue`
silent.

The **first** sweep, at `649ac9c37`, was `MUTANT PASS FAILED` on one mutant — see *my errors*. That is the
runner doing its job, not a pass.

`gates/antipattern` is **not** accepted as a "unit" in the DELIVERABLES sense (it is the tree-wide antipattern
package); what is true is that every recorded mutant in it certifies its gate.

## What the premise gate CANNOT see (stated, not hidden)

- **A path assembled at runtime** (`"o" + "ps/"`, env var, flag). It reads string literals. It targets the
  drift that actually happens — a probe path moving from a comment into code — not an adversary.
- **`scripts/`.** Three files name `ops/`: `lineage.sh` and `hooks/guard-paths.sh` (governance tooling) and
  `conduct.sh` (the driver). None is a build or ship step; measured 2026-09-19, **not gated**. A new script that
  *executes* an evidence probe would falsify D-3's premise and this gate would not notice. If the operator wants
  that closed, the shape is a frozen ledger of the scripts allowed to name `ops/` — which is the A03-ledger
  burden, so I did not build it unasked.
- **Raw Swift strings** `#"…"#` are read as ordinary ones (content still captured).

## Holes and things not to lose

1. **`HasPrefix` looseness in A05's *existing* skips — CONFIRMED (D-3's "observation for the reviewer").**
   Measured: an untracked `evaluator/zz_probe.py` passes `TestA05_PythonZoning` (skipped by
   `HasPrefix(rel, "eval")`; scratch file removed, tree verified clean). By reading the same predicate, and NOT
   measured, `sandboxes/`, `ingestion-old/`, `.github/` (via `.git`) and `.venv-*` are skipped the same way.
   D-3 ruled tightening these "a separate unit", so I did not touch them. It is a gate-side fix
   (reviewer lane): exact-segment each, with a mutant per look-alike. **Not filed in `OPEN-FINDINGS.md`** (Dave's
   file); this is the record. Highest-value one-line reason to do it: the hole is in the invariant D-3 just
   spent a ruling protecting.
2. **`lineage.sh`'s CANNOT-ANSWER path is still unproven by execution.** Builder hole, carried. I tried:
   `chmod` is blocked in this session too, and there is no other route — `find -type f` does not walk symlinks.
   Owed to a session with `chmod` (create an unreadable `scripts/zz.sh`, expect exit 2, `rm` it).
   **A neighbouring gap I found by reading, not running:** the `find` that builds the walk is never checked for a
   non-zero exit, so an unreadable *directory* is silently skipped and `violations=0` is reported over a subtree
   it never read — the same fake-control class the builder just removed one level down. Builder lane; not
   measured; hypothesis, not finding.
3. **Stale prose (builder's file, r152 hole 3):** `cmd/scd/attribute.go:326` still names
   `ChunkEntailmentScoreWithFallback`. Untouched.
4. **`TestA03_NoTestOnlyExports` remains RED by design** (27 ledgered dead exports; not in the tripwire set).
   Deletion of the six orphaned wrappers stays open to the builder lane and each discharges its row.
5. **r152's process-gap note stands:** `24RETR-P19`/`P20` landed two sibling reds that their acceptances
   (`citations.sh` + package tests, not `just tripwire`) did not see. An auditor's item, not mine to fix.
6. **Uncommitted, not mine, left alone:** modified/untracked files under `ops/24RETR-P20-evidence/`,
   `ops/24RETR-P21-evidence/`, `DIGEST-20260919.md`, `build/`, Xcode `xcuserdata`. `guard-paths` freezes
   evidence for every lane; I did not stage any of it. (`build/` is untracked scratch and **is in the A05
   walk for `.py`** — see my error #2.)

## Anything the builder was right about

- **The A04 finding was real and the fix is right.** `lineage.sh`'s `|| true` was the exact idiom, and the
  builder found the *behavioural* consequence (an unreadable file silently reporting `violations=0`), not just
  the text. Its "nothing committed, do not `git add -A`" hand-back was correct and made this landing safe.
- **Its hypothesis from r152 that G12 clears with A04** was mine and measured true by the builder.
- **The builder left the gate alone** — every red it could see was named and routed, none was "fixed" by
  editing `gates/`. That channel is intact.

## My own errors, named

1. **`a05-python-in-ops-nested-evidence` refused its own path.** Its self-check `case "${dir}" in
   ops/*-evidence)` was meant to reject an *exempt* dir; in a shell `case`, `*` matches `/`, so it matched its own
   deliberately three-segment path and reported "IS an exempt dir — would survive by design" — the mutant never
   applied. The first `--apply-all` caught it (FAILED TO APPLY); fixed by settling "three or more segments"
   first (`ops/*/*) :`) and committed (`b5ac97a45`) before the second sweep. The other eight mutants carry the
   same `ops/*-evidence` arm; it is correct for them because none is a three-segment `ops/` path, but it is the
   same latent trap if anyone re-points one.
2. **I left a Python file in the tree.** `build/gen_a05_mutants.py`, a generator I wrote to stamp out nine
   mutants. `TestA05_PythonZoning` — the gate I was in the middle of amending — redded on it, correctly, and
   failed `just tripwire`. Removed. It is a small live demonstration that the gate bites, and the second time in
   two passes a reviewer scratch file inside the repo has been *in the census* (r152's `build/…-bak/*.go` was the
   first). Lesson, restated for the next reviewer: **scratch in this repo is measured by the exam; keep it
   outside the walk or do not write it.**
3. **I considered a bare `-evidence` substring heuristic in the premise gate and dropped it before writing it**
   — any prose literal containing a word like "counter-evidence" would trip it (reasoned, not measured), and a
   gate that reds on prose gets exempted, which is how a gate dies. Not shipped; recorded so the reason survives.
4. **Tool friction, not a defect:** `/tmp` is outside this session's allowed directories, `chmod` and several
   compound shell forms are blocked in this non-interactive harness. A reviewer should not budget for either.

## Files changed

`gates/antipattern/antipattern_test.go` (`a05EvidenceDir` skip) · `gates/antipattern/a05_ops_evidence_test.go`
(new) · `gates/antipattern/mutants/a05-*.{sh,gate}` (12 new) · `gates/D0/g10_tripwire_membership_test.go` (one new
`declaredIndex` entry) · `gates/D0/CONTRACT.md` (change-log row, with reason) · `justfile` (one new `obs` line) ·
`docs/05-REPO.md` (§8 row, from the prepared diff) · this file. Landed with `REVIEW-r152` and the builder's A04
scripts.

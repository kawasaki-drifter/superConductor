# TODO — `24RUN-P13` (builder lane, gated by r36 as `G0.3s`)

*Gate: `gates/D0/g03s_closing_an_incident_is_conditioned_test.go`, six arms.
Contract: `gates/D0/CONTRACT.md` §"Closing an incident is conditioned on the DETECTOR'S VERDICT".*

## Measured starting state (`48a05024`)

`go test -tags gate -count=1 -run TestG03s ./gates/D0/` →
`clean-records` ok · `head-refuses` ok · `head-refuses-even-when-named` ok ·
**`buried-refuses` FAIL · `buried-dismissal-records` FAIL · `partial-dismissal-refuses` FAIL**.
Three RED, exactly as the review states.

## Where the fix may live — the fixture decides

`residueRepo` (`g03r_..._test.go:44`) copies **`scripts/mutants.sh` and nothing else** into the
scratch repo. A fix that lives in any other file is absent in every arm; the call would exit 127 and
the GREEN arms would pass for a reason unrelated to the property. **The whole fix is in
`scripts/mutants.sh`.**

## The plan, in order

1. **`exam_residue_scan` — one definition of the question, two consumers.** `exam_clear` must be
   conditioned on the *same* question `--exam-residue` answers, over the *same* range it is about to
   retire. It cannot capture `exam_residue` in `$( )` — a subshell discards the findings — and it
   must not parse the rendering (three recorded defects in this unit have that root). So the
   decision moves into `exam_residue_scan`, which publishes `er_hits` / `er_scope` / `er_head`;
   `exam_residue` renders it, `exam_clear` decides on it.
   **RISK, and it is the recorded law (*a refactor that moves a gated function ROTS its mutants*):**
   four mutants anchor lines inside `exam_residue`/`exam_clear` —
   `g03q-residue-reads-the-worktree` (`er_log=`), `g03r-residue-asks-head-only` (`er_range=`
   bounded), `g03r-absent-clean-point-reads-clean` (`er_scope=` unbounded),
   `g03r-clear-is-ignored` (the clean-point write). **Every one of those lines stays
   byte-identical**, and item 6 MEASURES that each still applies and still reds the arm it was aimed
   at. Not reasoned. Measured.
2. **Argument parsing for `--dismiss <sha>…`** (dispatch must `shift` and forward `"$@"` — today it
   drops them, which is why the reviewer's re-fixtured `G0.3r/cleared-after-repair` is green at HEAD
   with an inert argument).
3. **The `HEAD` refusal stays first and absolute** — `--dismiss` may not reach it
   (`head-refuses-even-when-named`).
4. **The conditioning**: scan → rc 2 widens the refusal · clean → record · RED → every residue in
   range must be NAMED, else refuse and print the unaccounted ones.
5. **Naming, both ways** — the refusal names what it refused over, the dismissal names what it
   retired (two clauses, and the contract owes them two mutants).
6. **Measure**: `TestG03s` six arms · the whole `gates/D0` suite (r34/r36's law — satisfiability is
   what a fix makes green, ROT is what it BREAKS) · `--verify-applies gates/D0` after committing ·
   the four at-risk mutants applied one at a time against the arm each was aimed at.
7. **The remediation text `exam_residue` prints** now names an act that will refuse in exactly the
   state it prints in. Update it to name `--dismiss`.

## HOLES

- **`H-b37-1`** — `--exam-clear --dismiss <sha>` where the sha is a real commit but **not** a residue
  in range: contract is silent. Implemented as *accepted and ignored* (it accounts for nothing, so it
  cannot license anything). The alternative — refusing — would make a stale operator note fatal.
- **`H-b37-2`** — a dismissal is still recorded nowhere durable (`H-r35-4`). The printed output is
  now the only artefact, and stdout is not an artefact. Operator question about a file format;
  deliberately not invented here.
- **`H-b37-3`** — `exam_residue_scan` publishes through globals because POSIX `sh` has no other way
  to return a list without a subshell. Documented at the definition, and the one caller-side rule
  (*never in `$( )`*) is stated there. Nothing gates it.

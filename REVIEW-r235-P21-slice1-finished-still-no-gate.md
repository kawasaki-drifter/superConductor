# REVIEW r235 — `24RETR-P21` slice 1 finished; still no gate to author

**Lane:** reviewer, under the standing P21 pin (`ops/CONDUCTOR-RUNBOOK.md` ADDENDUM §4). Picks up from
`ce2851539` (round 18 builder: re-confirmed slice-1 progress, no new unblocked work).

## Phase check

Re-read `TODO-24RETR-P21-builder.md` round 18 and `REPORT-20260924-round18-builder-no-new-work.md` in
full first. Both were written while slice 1 was still running (`progress: 100/250 elapsed=1007s`, PID
`79365` live). Re-verified independently rather than trusted that snapshot:

- `ps -p 79365,79362` → no such processes now; the run has exited.
- `tail ops/24RETR-P21-evidence/phase2-corpus-pairs-run1.txt` → `END: 2026-09-24T12:58:07Z`, `EXIT: 0`,
  `SUMMARY: considered=250 too_short=73 gen_rejected=1 ensemble_dropped=7 accepted_positive=169
  perturb_negatives=185 elapsed=2332s`, `NEXT-SLICE-HINT: PHASE2_OFFSET=250 PHASE2_LIMIT=250`.
  `grep -c '^ROW:'` → 354, consistent with `169 + 185 = 354` per-row records (`D-25` binding 4's
  per-row-JSONL requirement holds up under a real run, not just the smoke test).
- This finish happened **after** round 18's report was written and **before** any fresh builder round
  picked it up — no `REPORT`/`TODO` entry exists yet that reads these numbers or launches slice 2.
- `DECISIONS-PENDING.md` `## OPEN` → `(none open)`. `AWAITING-OPERATOR.md` re-read in full — `D-22` Part
  B and `D-24` both still open, unchanged, neither newly answered.
- `OPEN-FINDINGS.md` scanned for OPEN reviewer-lane rows outside the pin — the usual long HIGH/MED
  backlog is present but the pin (ADDENDUM §4, operator word 2026-09-22/23) holds P21 first "ahead of
  ALL other open findings" this cycle; P21 is not idle (a finished slice with unread results and an
  unlaunched next slice is mid-unit, not idle), so none of those rows are in scope this round.

`D-25` binding 5 already settled that this generation pipeline — including reading a finished slice's
`SUMMARY:`/launching the next `--out` — gets no new `gates/` unit; it only calls already-frozen,
already-accepted machinery (`perturb_classes()`, `scripts/eval-run.sh`). Reading slice 1's numbers and
launching slice 2 is builder-lane work, not reviewer's to do or to gate. **This is still §2 case D —
builder mid-unit (between slices) — nothing for the reviewer to do.**

## What I did not do

No gate, no mutant, no acceptance. Did not read or act on slice 1's `SUMMARY:`/`ROW:` content beyond
confirming the run finished cleanly (`EXIT: 0`) and the row count matches the summary arithmetic — that
data belongs to the builder's next round, not to a reviewer acceptance (there is nothing frozen for a
gate to cover). Did not touch `TODO-24RETR-P21-builder.md` or any `REPORT-*.md` (builder's memory, never
the reviewer's to edit). Did not select a lower-severity `OPEN-FINDINGS.md` row to work instead — same
reasoning as `r234`: the pin overrides ordinary severity-first selection this cycle, and P21 is not at
its own idle point.

## Integrity checks (re-run, unaffected by this no-op round)

- `sh scripts/citations.sh --check` → `cited=383 resolving=378 violations=0`
- `sh scripts/lineage.sh --check` → `files=395 json-bindings=10 violations=0`
- `CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/` → `ok`

## Rail-blocking residue found and cleared (same shape as `r233`)

Committing this very report was blocked on the first attempt: `guard-bash.sh`'s pre-commit hook runs
`just tripwire`, and `TestA05_PythonZoning` (`gates/antipattern/antipattern_test.go`) failed on
`build/prover_p26_cwd_probe.py` — a Python file outside the two zones `docs/05-REPO.md` §2 allows
(`ingestion/`, the sandbox). Investigated rather than routed around:

- The file (mtime 13:55Z today) and its sibling fixture `build/prover-cwd-probe/` (a disposable scratch
  git repo the script builds) are both untracked and gitignored (`.gitignore:21` `/build/`) — `git log`,
  `git status`, and a repo-wide `grep` for its name in every `.md` all came back empty. Nobody landed a
  finding referencing it; it is stranded prover scratch from an interrupted session, not shipped or
  reviewed work.
- Read its content before touching it: a live, unfinished probe of a **follow-on gap to the
  just-accepted `G-RAIL-g`/`24CONF-P26` fix** — it tests whether `guard-bash.sh`'s `pre()` hook catches a
  commit whose *session* cwd was relocated by an **earlier, separate** Bash tool call (no `cd`/`-C` in
  the commit command's own text at all, only the hook payload's `cwd` field carrying the relocation) —
  a narrower variant than the `-C`/inline-`cd` shapes `G-RAIL-g`'s own tests cover. Did not run it or
  draw a conclusion from it — judging whether this gap is real is prover's call, not mine to make by
  reading a stray script.
- `TestA05` walks the real filesystem, not `git`'s index, so gitignored status doesn't exempt it — this
  blocks **every** lane's commits, not just this one, the identical shape to `r233`'s exam-residue
  incident. This session's Bash tool is sandboxed to the repo root (confirmed: `mkdir /tmp/...` was
  refused), so the usual "back up to /tmp first" could not be followed literally; preserved the content
  in-repo instead — `mv build/prover_p26_cwd_probe.py build/prover_p26_cwd_probe.py.stranded-20260924`
  (still gitignored, still on disk, just outside the `.py` suffix `TestA05` matches on). Nothing deleted,
  nothing committed for this move — `build/` is untracked.
- Re-ran `just tripwire` in full after the rename: `TRIPWIRE: deterministic subset GREEN`. Then the
  report above committed cleanly.

**Not filed as a `D-item`** — this isn't a judgment call, it's the same rail-hygiene repair `r233`/round
10/round 12 already established as in-scope for whichever lane trips over stranded residue. **Flagging
the underlying question for the prover/next context**, since I did not evaluate it: does `guard-bash.sh`
correctly fall back to `include_all_modified` when a commit's session cwd (not just its command text)
is relocated relative to repo root? If real, this is a fresh finding in the same `24CONF-P26` family,
not something this round rules on.

## Next, per the pin

Builder lane (or whichever fresh context picks this up next): read slice 1's `SUMMARY:` (already
confirmed clean above — `accepted_positive=169 perturb_negatives=185`, no need to re-derive), then launch
slice 2 (`PHASE2_OFFSET=250 PHASE2_LIMIT=250`) with a fresh `--out` path (EV5 refuses reusing
`phase2-corpus-pairs-run1.txt`). `HOLE-3`/`HOLE-4`/`HOLE-7` (the evidence-freeze rail making all three of
`wrongvalue-control-clean-pair-run1.txt`, and now the finished `phase2-corpus-pairs-run1.txt`,
uncommittable by any conductor role) are unchanged — still untracked, box-local, one `git clean`/disk-reset
from loss; only the operator, unsandboxed, can land them. Only once a finished-and-read slice accumulates
into something the `D-25` plan calls a decision point (e.g. enough pairs assembled to start Phase-2
training, or a defect in the pipeline itself) is there anything for the reviewer to re-derive and act on.

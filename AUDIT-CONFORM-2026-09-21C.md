# AUDIT-CONFORM-2026-09-21C — eighth conformance pass

**Range:** `8312b0b80` (AUDIT-CONFORM-2026-09-21B, the seventh pass) → `15dabc506` (HEAD). 16 commits.
A live conductor driver (`pid 62934`, `.conduct-run.sh --arcs 6`) was running concurrently; the working
tree carries in-flight, uncommitted `24CONF-P17` builder work (`api/grounding/zz_p17_punctuation_cost_probe_test.go`)
outside this pass's audited range — noted, not evaluated, since it is not yet accepted work.

## Method

Read only the frozen docs first: `docs/00-PRODUCT.md` (§3, §6 full log), `docs/03-METHOD.md`,
`docs/04-ANTIPATTERNS.md`, `CLAUDE.md`, `ops/conductor/ADDENDUM.md`. Checklist fixed before reading any
commit in range:

1. **Invariant drift** — does anything accepted this range narrow a `docs/00` §3 property?
2. **The adjudicator** — any new D-items this range; ruled inside the delegation or should-have-been-parked?
3. **Label honesty** — anything delegated presented as operator-reviewed, or vice versa?
4. **Gate laundering** — a gate reshaped to admit what it was written to refuse?
5. **Parked-item rot** — `AWAITING-OPERATOR.md` items silently worked around instead of waited on?

## Verdicts

**1. Invariant drift — CLEAN, one constitution edit, independently verified as operator-pen.**
`15dabc506` edits `docs/00-PRODUCT.md` §4's egress row and adds a §6 ratification row, plus two
`docs/02-DELIVERABLES.md` rows (L2.7, L3.6) — all four are in the reserved/constitution set.
`scripts/hooks/guard-paths.sh` mechanically denies conductor-role writes to these files (`reason()`
returns `"constitution"` only when `CONDUCTOR=1`), and no `ops/conductor/prepared-diffs/` entry exists
for this change — the only two ways a conductor lane could have landed it (an override or a staged
diff) are both absent, and the commit body carries a direct operator quote ("the ability to export is
a requirement … I will go with your recommendation") in the exact style of every other operator-pen
constitution edit in the log (2026-09-19, 2026-09-20, 2026-09-21 L5.7 row). Read as an attended
session, consistent with the mechanism's design. **Substance:** the egress invariant is refined, not
relaxed — "nothing leaves over a wire" preserves the no-network-egress property; export is confined to
local media behind the existing confirm boundary (S.4, the same domain as zeroize), reuses the SE
signing pattern, and is spec-only this range (`docs/design/L2.7-L3.6-classification-export.md`, read in
full: C1–C5/E1–E9 gate properties present and well-formed, no `gates/` directory yet exists — no
premature capability claim). `BUILD-QUEUE.md` correctly queues both behind `Q-L5.7` per the doc's own
text. **No drift.**

**2. The adjudicator — N/A, nothing to audit.** `ops/conductor/DECISIONS-PENDING.md`'s `OPEN` section is
empty; no D-item opened or ruled this range. `D-15` (the last ruling) was already audited by the prior
pass (`8312b0b80`).

**3. Label honesty — ONE finding, filed below (`24CONF-P18`, HIGH).** `24CONF-P1` (HIGH) was closed in
substance on 2026-09-20 (`dfad07239`, "24CONF-P1 CLOSED"), independently re-verified this pass by
running `gates/conductor-rails` live, twice (`ok 203.312s`, `ok 205.157s` — the exact rails the finding
named: Bash-tool writes, `git -c core.hooksPath` bypass, `ollama run` pull side-door). The
`OPEN-FINDINGS.md` row was never updated and still reads `OPEN · REVIEWER lane` today. **Three
conformance passes ran after the closing commit and none caught it** — the same three passes that,
between them, named `24CONF-P12`, `24CONF-P13`, `24CONF-P15`, and a note on `24CONF-P16`: every one of
them an instance of this exact ledger-drift shape, without the family's own progenitor ever being
re-checked. A second, cleanly-disclosed instance of the same root cause landed this very range:
`REVIEW-r186` accepts `24GROUND-P39` (HIGH) with a certifying mutant and writes "Status column update
is Dave's, not mine" — correct under the file's literal header text, and still stale today. Diagnosed
to a mechanism, not just a symptom, this time: `OPEN-FINDINGS.md`'s own rules ("the reviewer must not
edit this file") predate and conflict with `docs/00` §6's 2026-07-28 delegation ("the operator delegates
OPEN-FINDINGS Status closure to the reviewer-assistant/loop… labelled `delegated`"), and no lane has
ever been assigned the delegated-closure step as standing work. Full detail in the filed row.

**4. Gate laundering — CLEAN, spot-verified.** The `SUP-3`/`SUP-4`/`SUP-5` sequence
(`gates/grounding-support`) holds gate-before-code ordering throughout this range: `9ff425a31`
(REVIEW-r184, gate SUP-5) at 18:20 → `b58bdc30a` (builder) at 18:42 → `39403dac3` (REVIEW-r186, accept
+ certifying mutant) at 18:48; `9e1f55954`→`577abcd05` (SUP-3) and the SUP-4 gate embedded in
`2c5251576`→`e14d7e703` (SUP-4) show the same shape. `CGO_ENABLED=1 go test -tags gate -count=1
./gates/grounding-support/...` re-run live this pass: `ok 0.436s`. Dual hand confirmed by direct file
census: of the 16 commits in range, only six touch `gates/`, and every one is a `REVIEW-r*` commit
(`39403dac3`, `9ff425a31`, `e14d7e703`, `2c5251576`, `577abcd05`, `9e1f55954`); no builder or prover
commit touches `gates/**`. (Note: `2c5251576` mixes an operator font-drop with reviewer gate-authoring
in one commit — a commit-hygiene smell, not a rail violation; not filed, below the bar.) H-L57-1's
boundary (D-15: undeclared wire fields ship absent/placeholder, not fabricated) verified directly in
`superConductor/ApplianceClient.swift` — `title`, `category`, `ingestedDate`, `attestation` are
explicitly `nil`-defaulted with an inline comment ("no title field exists on the wire"), the honest-
absence shape `docs/04` #4 requires, not a stub.

**5. Parked-item rot — CLEAN.** `D-1` (gemma4 licence), `D-2` (glass drill), `D-4` (P21 reframe/D-5
downstream) all sit untouched in `AWAITING-OPERATOR.md`; no ensemble work committed against an Olmo
voter, no `gemma4:26b` MBOM entry landed. `D-15`'s prepared diff
(`ops/conductor/prepared-diffs/D-15-docs07-l57-minimal-fields.md`) still awaits operator application;
the shell code built this range respects the boundary it draws (see §4). Nothing silently worked
around.

## Findings filed

- **`24CONF-P18`** (HIGH) — ledger-drift mechanism, `24CONF-P1` measured-closed-but-shown-OPEN for
  three consecutive audit passes, `24GROUND-P39` a fresh disclosed instance of the same conflict.
  Filed in `OPEN-FINDINGS.md`.

## Standing checks

`sh scripts/citations.sh --check` → `violations=0`. `sh scripts/lineage.sh --check` → `violations=0`,
`un-attested=0`. Both re-run after this pass's own `OPEN-FINDINGS.md` edit (line count 312→313, exactly
one row appended, no reflow).

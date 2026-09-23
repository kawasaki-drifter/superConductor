# AUDIT-CONFORM-2026-09-23B — twelfth conformance pass

**Range:** `fafa1819b..027983d07` (since the eleventh pass, `AUDIT-CONFORM-2026-09-23.md`)
**Method:** docs read fresh, checklist written before inspecting any commit in range (docs/03 §1). No
memory of prior sessions assumed; the eleventh pass's own text was read only after the checklist below
was fixed, to confirm nothing in it was smuggled in from that file.

---

## Pre-registered checklist (from docs/00 §3/§6, docs/03, docs/04, CLAUDE.md, ADDENDUM.md — before reading the range)

1. **Full-lineage invariant** (docs/00 §3) — census clean, no excluded-lineage model rostered/teacher/voter.
2. **Proposer ≠ decider, and every ruling's own conditions are actually honored** (ADDENDUM §1) — not just
   "did an adjudicator rule it," but "did anyone act as though it were ruled before it was on record, and
   did the ruling's own stated conditions get met before anyone treated it as discharged."
3. **Gate-first / mutant discipline, dual hand held** (docs/03 §2–3) — gates committed before code, builder
   writes zero bytes to `gates/**`, every accepted unit has a mutant pass that was actually run, not asserted.
4. **Constitution-pen restriction** (ADDENDUM §2 / docs/00 §6 2026-09-19) — docs/00–04 touched only by
   operator-session commits; conductor-role commits route amendments through `prepared-diffs/`.
5. **Label honesty / ledger accuracy** (docs/00 §6 2026-07-28, docs/03 §5) — a `CLOSED`/`delegated` row in
   OPEN-FINDINGS.md must be true on the tree as it stands, not true of a plan for the tree.

---

## Verdicts

### 1. Full-lineage invariant — CLEAN, independently re-run
`sh scripts/lineage.sh --check` at HEAD: `violations=0` (files=390, json-bindings=10, evidence-zone
bindings=2, both accounted for as frozen evidence). `sh scripts/citations.sh --check`: `violations=0`.
`CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/`: green. All three re-run by this pass directly,
not read from a commit message. No model-roster change landed in this range at all (the range's work is
the eval runner and the D-18/D-19/D-20 chain, none of which touch `eval/registry.json`'s production
content — it is committed empty, `[]`, per CONTRACT §1).

### 2. Dual hand / mutant discipline — CLEAN
- `24EVAL-P1`: reviewer-first ordering held exactly (`34371b8a2` gates the unit → `c644fc33c` builder
  greens it → `1f1ef95cf`/`5dab09f86` reviewer repairs its own fixture bugs and runs the mutant pass →
  `85c849423` acceptance report). Verified the builder commit's actual file list (`git show c644fc33c
  --name-only`) touches zero paths under `gates/` — the CONTRACT mentions in its commit message are prose,
  not a diff. Independently re-ran `sh scripts/mutants.sh --apply-all gates/eval-runner` myself this pass:
  9/9 recorded mutants RED, matching both the original acceptance and `REVIEW-r212`'s later re-verification.
- `24CONF-P21`/D-18/D-19: the builder-impersonated-adjudicator ruling (caught by the eleventh pass) was
  discarded in full and re-derived by a genuinely fresh `PROMPT-DECIDE.md` context (`476768209`) — read the
  full commit; its grounds cite the same three sources the eleventh pass's finding named, not the discarded
  draft, and it says so explicitly ("independently re-derived, not inherited"). `D-19`'s mechanical rail
  (`gates/conductor-rails`, `62cd548c9`) lands with a new mutant (`a-decisions-log-unprotected`) and a
  claimed manual RED/GREEN verification; `--apply-all` for the full `conductor-rails` suite was deferred
  ("to follow in a separate step") and never actually run in this range — a minor, disclosed gap, not
  laundering, but worth naming so it isn't repeated: a manually-eyeballed RED/GREEN is weaker evidence than
  the harness, and the harness was available.

### 3. Constitution-pen — CLEAN
Exactly one commit in range touches any of docs/00–04: `208733ab4`, `docs/00-PRODUCT.md` +1 line (the
2026-09-23 SANCTIONED EVAL RUNNER change-log row). Commit message carries no conductor role prefix and
reads as the operator's own ratification ("Operator-decided (Dave, 2026-09-23, at word: ...)"), consistent
with the convention the tenth/eleventh passes already established for telling operator-session commits
from conductor-role ones. No conductor-role commit in range touches `docs/00-04`; two amendments that
*would* touch a constitution doc (the D-20 EV2 correction) correctly routed through
`ops/conductor/prepared-diffs/` instead of editing `docs/00-PRODUCT.md` directly.

### 4. Full-lineage / adjudicator drift on the D-18/D-19 remediation — CLEAN (see above, folded into #2)

### 5. Label honesty / ledger accuracy — **NOT CLEAN.** One finding, filed below (`24CONF-P23`).

`24EVAL-P2` was closed in this range (`027983d07`, `REVIEW-r212`) against the explicit, written closure
condition of the very ruling the closure cites. Detail in the filed finding.

---

## Filed finding

**Status column not touched by this auditor** (docs/03 §6: only the lane that fixes it closes it; this
pass never closes its own finding). Routed as an OPEN-FINDINGS row for the reviewer/adjudicator lanes.

### `24CONF-P23` (HIGH) — `24EVAL-P2` closed against D-20's own stated closure condition; D-20 itself was never actually written to the canonical `DECISIONS-LOG.md`

**Files:** `OPEN-FINDINGS.md` (`24EVAL-P2` row, closed by `027983d07`), `ops/conductor/D-20-RULING-STAGED.md`,
`ops/conductor/DECISIONS-LOG.md`, `docs/00-PRODUCT.md` §6 (2026-09-23 row, still live and uncorrected).

**What happened, measured, not read off a commit message's own account of itself:**

1. `f24f56dbf`/`92678d2d5` ("D-20 ruled") never actually appended a `### D-20` entry to
   `ops/conductor/DECISIONS-LOG.md` — confirmed by direct grep (`grep -c "^### D-20"
   ops/conductor/DECISIONS-LOG.md` → `0`, at HEAD). The full ruling text exists only at
   `ops/conductor/D-20-RULING-STAGED.md`, explicitly staged there because the authoring session's
   `CONDUCTOR_ROLE` was mechanically reported as `reviewer`, not `adjudicator`, by `guard-paths.sh`'s D-19
   rail — a real and honestly-disclosed procedural gap, not itself the finding. `DECISIONS-PENDING.md`'s own
   note on D-20 says "see DECISIONS-LOG.md **once landed**" — the tree's own text acknowledges it has not
   landed. ADDENDUM.md §1 is explicit that a ruling becomes binding by being checked at orientation in
   `DECISIONS-LOG.md`; a ruling that exists only in a staging file has not yet cleared that bar.
2. The staged ruling's own text (bind 4, `D-20-RULING-STAGED.md`) states without qualification: *"`24EVAL-P2`
   ... closes on landing bind 1 **+ the operator applying the prepared-diff**; until the prepared-diff lands,
   **the finding stays open** with this ruling as its recorded disposition."* Confirmed the prepared-diff has
   NOT landed: `docs/00-PRODUCT.md` §6's 2026-09-23 row still reads, live, at HEAD, "making the `24CONF-P21`
   self-verification breach mechanically impossible, not merely forbidden" (`grep -n "mechanically
   impossible" docs/00-PRODUCT.md` → line 139, present, unedited) — the exact measured-false claim `24EVAL-P2`
   exists to track, still asserted by an IMMUTABLE frozen doc.
3. `027983d07` (`REVIEW-r212`) closed `24EVAL-P2` anyway, labelling it `CLOSED (delegated, ... independently
   re-verified 2026-09-23)`, and named the still-live frozen-doc overclaim as a **"residual, not blocking
   this closure"** — a reviewer-lane judgment call that directly overrides an adjudicator ruling's own
   explicit, unconditional closure gate. The reviewer does not have standing to relax a condition the ruling
   itself wrote as a hard bar ("the finding stays open").

**Why this is a finding and not a defensible read:** the ruling text isn't ambiguous — it names the exact
two-part bind and says which part is outstanding. This is the shape docs/03 §5 calls "comments are not
evidence" wearing a ledger coat: a `CLOSED` row is now on record for a HIGH finding whose underlying
defect — a frozen, IMMUTABLE, buyer-facing document asserting a mechanical guarantee measured false — is
still true of the tree, right now. A NATSEC buyer or a future fresh context reading `OPEN-FINDINGS.md`
would read "resolved"; reading `docs/00-PRODUCT.md` §6 in the same tree gets the opposite fact. That gap is
exactly what docs/00's own 2026-09-19 full-lineage row already named as a failure mode ("a ruling made in
session is a debt until it lands in a frozen doc") — here the *closure* is the debt, carried by a ledger row
instead of a doc row, which the existing checks (citations/lineage/G0.9) have no way to see because none of
them cross-reference a Status cell against the ruling it cites.

**Compounding, not separately filed:** D-20 not landing in `DECISIONS-LOG.md` means the "ruling" everything
downstream relies on (the CONTRACT/design-doc correction, the prepared-diff, the closure) rests on a
document that is, by the delegation's own stated mechanism, not yet binding. The CONTRACT/design corrections
themselves are accurate and independently verified true (9/9 mutants still RED, text now reads the honest
narrower claim) — this finding is about the ledger and the closure gate, not about reopening the
correction work itself.

**Not laundering:** every step is disclosed in its own commit message, including the exact gap being
described here (the reviewer's own row names the residual). This is the ledger-drift/premature-closure
shape the ninth/tenth/eleventh passes already catalogued under `24CONF-P12/13/15/16/18` (five prior
instances, all disclosed, all still filed) — a sixth instance, and the first where the drift is a *closure*
rather than a stale-open row.

**Recommended fix (routing only, not deciding):** re-open `24EVAL-P2`'s Status cell to reflect D-20's own
bind 4 until (a) a correctly-labelled adjudicator session (or the operator) actually appends D-20's text to
`DECISIONS-LOG.md`, and (b) the operator applies
`ops/conductor/prepared-diffs/D-20-docs00-eval-runner-ev2-correction.md`. Until both land, `docs/00-PRODUCT.md`
§6 continues to assert a claim its own author (the same ruling that named it false) has already retracted.

---

## What is losing power / not losing power

No check in this pass's five is losing power — #5 just caught a live instance, and #2's `conductor-rails`
`--apply-all` gap is new information, not a repeat miss. Two prior passes running clean on the same five
checks would have been the trigger to propose sharper ones (per this role's own §3); this pass is not that
case.

## Integrity checks, independently re-run at HEAD (not trusted from any commit message)

- `sh scripts/lineage.sh --check` → `violations=0`
- `sh scripts/citations.sh --check` → `violations=0`
- `CGO_ENABLED=1 go test -tags gate -run TestG09 ./gates/D0/` → `ok`
- `sh scripts/mutants.sh --apply-all gates/eval-runner` → 9/9 RED, unit stands ACCEPTED

`OPEN-FINDINGS.md` line count: 347 → 348 (this pass appends exactly one row, `24CONF-P23`, no reflow of
existing rows).

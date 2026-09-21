# AUDIT-CONFORM-2026-09-21B — seventh conformance pass

**Range:** `dd0344210` (prior audit, sixth pass) → `892f7445d` (HEAD). 19 commits. Read `docs/00-PRODUCT.md`,
`docs/03-METHOD.md`, `docs/04-ANTIPATTERNS.md`, `CLAUDE.md` FIRST, before any commit in range. Checklist
below was written from those alone.

**Note on live state:** `conduct.sh` (pid 77063, `--arcs 6`, started 12:46) is running unattended while this
pass executes — expected (docs/00 §6: the auditor runs every K arcs alongside, not instead of, the build). Two
files sit legitimately mid-round, not accepted work: `gates/grounding-support/CONTRACT.md` and its test file
(reviewer-authored `SUP-3` gate for `24GROUND-P38`, RED-at-authoring, greened by builder `892f7445d` per that
commit's own note — "`gates/` changes … are the reviewer's, left uncommitted" — correct gate-first order,
just not yet formally committed) and untracked `REVIEW-r180-gate-24GROUND-P38-SUP-3.md`. Not audited as
accepted; noted so a future pass doesn't mistake in-flight work for drift.

## Pre-registered checklist (written before reading any commit in range)

1. **Full-lineage rule** (`docs/00` §3, `CLAUDE.md`) — census green; no excluded-lineage model referenced,
   pulled, or defaulted-to in range.
2. **The adjudicator** — every `delegated` ruling this range: grounded in the frozen docs it cites, inside
   delegation (not reserved-set), independent of the proposer (not rubber-stamped).
3. **Label honesty** — every delegated closure/acceptance labelled as such; nothing delegated presented as
   operator-reviewed.
4. **Gate laundering** — `gates/` touched only reviewer-first/frozen-then-mutant; no builder commit writes
   `gates/`; no probe/gate reshaped to swallow a violation rather than name it.
5. **Parked-item rot** — `DECISIONS-PENDING.md` OPEN section clear or aging for a stated reason;
   self-disclosed holes actually reach `OPEN-FINDINGS.md`, not left to be re-discovered.

## Verdicts

**1. Full-lineage — CLEAN.** `sh scripts/lineage.sh --check`: `violations=0`, `files=375`, `json-bindings=10`,
re-run fresh this pass. No model reference touched in range (`SBLF`/`SUP-3`/`L5.7` work is grounding logic and
SwiftUI wiring, zero `provisioning/loadout.json` or roster edits). `D-1` (gemma4 licence, MBOM item 6) remains
correctly parked in `AWAITING-OPERATOR.md`; no lane touched it this range.

**2. The adjudicator — CLEAN, and better than a rubber stamp.** Three rulings this range, `D-13`/`D-14`/`D-15`,
all `ops/conductor/DECISIONS-LOG.md`. Read all three in full. `D-14` verified the mechanism directly before
ruling ("I verified the mechanism directly before ruling, not only from the filing" — read `support.go`,
re-ran both frozen units live at the cited sha) and adopted the proposer's option with a bounded, gate-first
remediation path, not a blanket yes. `D-15` is the strongest evidence against lenient drift this pass found:
it **ruled AGAINST the proposer's own recommendation**, declining to let L5.7's operator-approved design canvas
stand in for a `docs/07`-style wire-contract sign-off — citing `docs/07`'s own header ("the reviewer and
builder are forbidden from inventing the product API") and distinguishing a mockup approval from an API
decision, two acts this project has deliberately kept separate. Neither ruling touches the reserved set; both
route the actually-reserved edge (a `docs/07` amendment) to a prepared diff for operator commit rather than
deciding it. `D-13` similarly kept a HIGH finding OPEN and reassigned it rather than closing on a convenient
read.

**3. Label honesty — CLEAN.** Every ruling and acceptance in range carries `delegated`/`Delegated; reopens at
operator word.` (`D-13`, `D-14`, `D-15`, `REVIEW-r176`/`r177`/`r178`/`r178a`/`r178b`/`r179`/`r180`, both
BUILDER commits). The one commit that does carry a bare operator credit — `6c8a265b6` ("operator word,
2026-09-21") and `d0daca555` ("canvas APPROVED by operator... 'I like the canvas, let's go with it'") — is
genuinely operator-sourced (a quoted decision, not a lane's paraphrase), and `D-15` (above) is precisely the
mechanism that stopped that same operator act from being read as authorizing more than it did.

**4. Gate laundering — CLEAN, independently re-verified, with one carve-out checked by hand.** All three
`BUILDER` commits in range (`f5701d9c2`, `a8a856739`, `892f7445d`) diffed individually: none touches
`gates/**`. `G-SBLF` followed gate-first order exactly (`21fc52cd5` RED at authoring → `f5701d9c2` green,
product-only diff → `dedb89a78`/`3bf6f59db` acceptance with re-recorded rows). The one place a gate-adjacent
mechanism was *reshaped* — `zz_p17_punctuation_cost_probe_test.go`'s new `admittedBySBLCarveOut`, narrowing
what the P17 monotonicity probe treats as an already-accepted exception — was checked by hand rather than
taken on the builder's word: it calls the SAME exported discriminator functions `dropsScopeAdjunct`/
`dropsFrontedAdjunct` already use (not a re-derived span list, so it can't silently drift wider than the
production carve-out it names), and I independently re-ran the probe fresh this pass —
`CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost...` — and reproduced its own reported numbers
exactly: sentence-granularity 48 admitted / 48 explained / 0 unexplained (green), paragraph-granularity 65
unexplained (still RED, self-disclosed, not swallowed). This is the antipattern-10 shape done right: the
probe's own mechanism was not exempted, it was narrowed to name one already-accepted class and it still fires
on everything else — measured, not asserted.

**5. Parked-item rot — ONE HOLE FOUND, ROUTED BELOW.** `DECISIONS-PENDING.md`'s OPEN section is empty; every
D-item is RULED or correctly PARKED to `AWAITING-OPERATOR.md` with a named reason (`D-1` MBOM sign-off, `D-2`
physical drill, `D-4`/`D-5` chain, `D-7` applied). No rot there. But the SAME builder round that fixed
`24CONF-P16` **self-disclosed a second, distinct, measured hole** — `SUP-2`'s `admitsBlockRelocation` backstop
over-admitting paragraph-crossing spans on repeated leading tokens (`"Bolt"`/`"Step N:"`) — and named it
explicitly as *not* its job to file ("audit-channel-owned... named here for the prover/reviewer to pick up").
The very next reviewer pass (`REVIEW-r180`, uncommitted) re-confirmed and re-named the same hole, again
declining to file it ("a fresh candidate row for whoever next... not covered by this pass"). **Two consecutive
lanes correctly declined to own the filing and correctly named it — and it sat unrouted for one full round
because "whoever" is nobody's assigned job until an audit pass does it.** This is not laundering (both lanes
disclosed it loudly, in a committed report and an uncommitted review write-up respectively) and it is not the
`24CONF-P12`/`P13` ledger-*drift* shape (nothing here misdescribes existing state) — it is the adjacent failure
mode: a real, independently-reproduced defect with no owner until the audit channel claims it. Filed below as
`24GROUND-P39`.

## Findings

### `24GROUND-P39` (HIGH) — filed to `OPEN-FINDINGS.md`

`SUP-2`'s `admitsBlockRelocation` fallback (`api/grounding/support.go`, accepted `gates/grounding-support`,
`24GROUND-P37`) admits a fabricated claim when the source chunk crosses a paragraph/sentence boundary via a
**repeated leading structural token** — a numbered-list or enumerated-procedure shape (`"Bolt B-449…"` /
`"Bolt B-450…"`; `"Step 1: …"` / `"Step 2: …"`) extremely plausible in a real maintenance/spec corpus, the
exact material this appliance is built to answer questions about. MEASURED independently this pass, RUN not
READ: `CGO_ENABLED=1 go test ./api/grounding/... -run TestP17Cost_WhatBoundingByTheClaimCostOnTheSHIPPEDCorpus
-v` — **65 REFUSED → ADMITTED spans at paragraph granularity, unexplained by any already-accepted carve-out**,
reproducing the builder's (`a8a856739`, `REPORT-24CONF-P16-builder.md`) and reviewer's (`REVIEW-r180`,
uncommitted) own independent measurements exactly. Both prior lanes correctly declined to patch it into the
`SUP`/`SBL` discriminator (it is a different mechanism's backstop, not this round's finding) and correctly
declined to file it (neither owns `OPEN-FINDINGS.md`). No lane has yet routed it — filing it now closes that
gap. Graded HIGH, not MED, on the same basis `24GROUND-P38` was: a direct, no-adversary fabrication-admission
path through an already-*accepted* trust-path component, on a chunk shape a real technical corpus is likely to
contain (`docs/00` §3's non-laundering property; `24GROUND-P15`'s "class not instance" standard — two
independent two-case repros, not one accident).

### Secondary — `24CONF-P16`'s `OPEN-FINDINGS` row is now stale in the same shape three prior audits already
named (LOW, not re-filed as its own row)

`24CONF-P16`'s row still reads as prover pass 186 filed it (probe failing, "safe by construction" claims
uncorrected). Two of its three remediation items landed this range (`a8a856739`: reword done, RUN-verified
exact; item routed via this very row) and the third (`24CONF-P15`'s tripwire-wiring fix) is explicitly,
visibly deferred, not silently dropped. Unlike `24CONF-P12`/`P13`, the drift here is same-day, fully traceable
(`REPORT-24GROUND-P17-builder.md`'s own dated "CORRECTED 2026-09-21" annotation says exactly what changed), and
does not misstate anything load-bearing — a reader who opens the cited report is not misled. Not filed as a
fresh row: naming it here is enough to prevent it aging into the `P12`→`P13` shape untouched. If a reviewer
lane next has cause to touch `gates/grounding-support` or `zz_p17_punctuation_cost_probe_test.go`, updating
this row's body in the same pass (the `24CONF-P13` convention) closes it for good.

## What's NOT a finding, checked and cleared

- `1b6cbdc97` (`conduct.sh` driver hardening) is marked "operator code review" in its own message — an
  operator-reviewed infra change, not a lane self-authorizing changes to its own supervision harness. Diffed;
  the seven fixes it claims (orphan reap, run-from-copy, lockfile, stdin prompt, HEAD-backward flag, dirty-
  digest exclusion, `kill_group`) match the diff; none weakens `24CONF-P9`'s git-wait rule — it explicitly
  keeps it.
- `L5.7`'s `G-L57-e` (405 on non-GET) and the `H-L57-1` scope narrowing (`D-15`) were checked against
  `docs/02`'s frozen L5.7 row and `docs/07` §3 directly; both hold to what's written, nothing re-decided.
- No `docs/00`/`01`/`02` edit occurred in range (constitution docs correctly untouched by every lane).

## Checklist power

Two consecutive passes (this one and the sixth) have now found real, distinct issues each time — the checklist
is not yet losing power. No sharper checks proposed this pass.

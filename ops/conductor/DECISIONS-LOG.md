# DECISIONS-LOG — rulings under the standing build-autonomy delegation (docs/00 §6, 2026-09-19)

Every ruling here is **delegated** — made by a fresh adjudicator context against the frozen docs, never
presented as operator-reviewed. Any ruling reopens at operator word. Newest first.

### D-5 — Does the full-lineage rule's "distillation teacher" reach post-training data teachers? — PARKED 2026-09-19 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id). No ruling made, none provisional.

**Grounds:** an interpretation of `docs/00` §3 is reserved-set item 3 (relaxation of a §3 invariant) and, through the MBOM,
item 6. Both directions are reserved: narrow relaxes the rule as written; broad contradicts the operator-worded roster in
`OPEN-FINDINGS` row 24RETR-P21 ("gpt-oss:20b and the olmo family") — a reversal only the operator may order. The factual premise
(Olmo 3's post-training teachers) rests on secondary sources; the primary was not sighted here either (WebFetch denied in this
session), so ruling on it would also be ruling on unverified fact.
**Considered against the proposer's recommendation (broad, after sighting the primary):** a universal broad reading may leave no open
model qualifying, and an unsatisfiable rule gets cleared by family name — the laundering `lineage.sh` exists to stop. Recorded in the
brief; the recommendation stands as the operator's default, not as a ruling.
**Consequence for lanes:** no ensemble containing an Olmo voter is committed to a multi-week P21 run until the operator answers.
`OPEN-FINDINGS` 24LINEAGE-P1 already routes this as an OPERATOR question; no row edited. `delegated`; reopens at operator word.

### D-4 — 24RETR-P21 Phase 1 off-ramp: ratify the labelling-precision reframe, and throughput? — PARKED 2026-09-19 (delegated)

**Verdict: PARK** to `AWAITING-OPERATOR.md` (same id), with a decision order. No ruling made.

**Grounds:** (i) the reframe amends a criterion the operator adjudicated (2026-09-18) after its pre-registered off-ramp fired, and the
builder's addendum records the operator asked for it to be TESTED before choosing among abandon / external teacher / reframe — the
choice was kept for the operator, and no ratification is recorded in the tree; (ii) the "human-spot-checked" leg is the operator's to
perform or waive (the reviewer's mechanical check says so itself); (iii) the recommended roster contains an Olmo voter (D-5) and the
alternative voter is behind D-1; option 4 leaves the box (reserved item 1).
**Considered against the proposer's recommendation (hold, then ratify after the human check):** holding stalls the campaign the
operator ruled to PRECEDE generator work (`docs/00` §6, 2026-09-19), and the human read is ten minutes. Weighed: the stall is bounded
by ordering (D-5/D-1, then a ten-minute read, then one word) and every branch of the tree runs through an operator-only step anyway;
ruling the reframe here would be an independent context relaxing a criterion after its off-ramp fired, on a sample that only tests
the easy shape (`docs/03` §5). I therefore ADOPT the substance of the recommendation but route it, rather than rule it.
**Standing while parked:** parking authorises nothing — Phase 2 has no kick-off and does not start. The wall off-ramp result stands as
measured. `OPEN-FINDINGS` 24RETR-P21 Status text ("builder lane, kick-off prompt issued") is now stale in spirit but not edited: no
ruling changed it, and the ledger's line-count discipline is not worth a churn edit for a parked item.
**Hazard surfaced for whoever holds the pen:** P20/P21 evidence is uncommitted and frozen for every conductor lane (`docs/03` §6).
`delegated`; reopens at operator word.

### D-3 — Is Python under `ops/*-evidence/` inside `TestA05_PythonZoning`'s scope; if not, how is it exempted? — RULED 2026-09-19 (delegated)

**Verdict: RULE — option (a), tightened.** `TestA05_PythonZoning` is scoped to the product tree; archived
probe/harness Python under `ops/<name>-evidence/` is outside it. The reviewer applies the exemption in
`gates/antipattern/`; the builder does not touch it. This adopts the proposer's recommendation, with three
changes below.

**Grounds (from the tree, not from the red):**
- `docs/05` §2 states the rule as a property of the *layout*: Python lives in `ingestion/` and inside the
  sandbox; "the core is Python-free and the self-heal reasoning depends on it (`01-ARCHITECTURE.md` §5.3)."
  §2's layout lists `core/ services/ api/ ingestion/ app/ eval/` — `ops/` is not in it. §6 ("Never ships:
  … dev Python") fixes what the rule protects: the shipped tree and the self-heal path.
- Measured 2026-09-19: 17 `.py` under `ops/24RETR-P19/P20/P21-evidence/` (12 tracked), all standalone
  probes. No non-test, non-comment source in `cmd/ services/ api/ core/ app/` names an `ops/` path (every
  hit is a comment citing an ops note); `justfile`, `scripts/*.sh` and the Xcode project reference none of
  them. So neither thing A05 protects — a Python-free self-heal path, a clean ship — is touched by these
  files.
- **Not a `docs/00` §3 relaxation, so not reserved.** `docs/00` has no Python-free clause (its only Python
  mention is the Docling lane in the 2026-08-25 delivery row). The rule lives in `docs/01` §5.3 and
  `docs/05` §2, neither in ADDENDUM §2's reserved set. This is the proposer's stated fork; I checked it and
  it holds. **If the reviewer finds any product or build path that reads or executes a file under
  `ops/*-evidence/`, this ruling's premise is false — stop and PARK.**
- Consistent with the tree's own handling: `lineage.sh` and the A03 census (REVIEW-r152) already treat
  `ops/*-evidence/` as outside the rostered/product surface.

**Considerations AGAINST adopting (stated, weighed):**
1. *A name-keyed exemption is the `gate/` shape* (`docs/03` §2, `docs/04` §3 #10): any lane could drop
   Python under `ops/zzz-evidence/` and A05 stays green. Weighed: real, and it is why the exemption must be
   observed, not asserted — see binding 2. It does not defeat the ruling, because the exemption's
   justification (the product never reads `ops/`) is itself mechanically checkable.
2. *The red is the pressure.* An exemption granted to green a tripwire looks like bending an invariant to
   schedule (`docs/03` §5). Weighed: the scope reading above is independent of the red — had A05 been
   green, the same reading applies — and the invariant itself (core Python-free) stays fully gated and
   mutated. Option (b) is the "keep the wall high" answer but is impossible for the 12 committed files
   without an operator dismissal of frozen evidence, and only re-files the same question for P21.
3. *The gate is already ahead of the doc* (the `eval` skip is undocumented). Weighed: true, and this ruling
   must not add a second silent gap — see binding 3.

**Binds (reviewer lane, `gates/antipattern/`):**
1. **Exemption shape.** Skip only a directory whose first path segment is `ops` and whose second segment
   ends in `-evidence` (exact segment match, not `HasPrefix("ops")`). `services/x-evidence/`,
   `ops/some-note/`, and bare `ops/*.py` must still red.
2. **Both halves, observed.** (i) Mutants: a `.py` under each of `cmd/`, `services/`, `api/`, `core/`,
   `app/`, and under `ops/` outside an `-evidence` dir goes RED. (ii) A gate assertion that no non-test,
   non-comment Go/Swift source in the product tree contains an `ops/` path literal — the effect the
   exemption relies on, observed rather than written in a comment. Measured zero today.
3. **Doc catches up in the same arc.** `ops/conductor/prepared-diffs/D-3-docs05-change-log-row.md` holds
   the exact `docs/05` §8 row (it records the `ops/*-evidence/` exemption AND the pre-existing `eval/`
   skip). `docs/05` is not in the constitution set the hooks deny; the reviewer applies that one additive
   §8 row (do not rewrite §2's text — the change log is the sanctioned amendment vehicle). If a hook
   refuses the edit, it falls to the operator; do not route around it.

**Observation for the reviewer (not bound; file as a finding if confirmed):** A05's existing skips use
`strings.HasPrefix(rel, ...)` for `eval`, `ingestion`, `sandbox`, `.venv`, `.git`, so `evaluator/`,
`sandboxes/`, `ingestion-old/` are also skipped — the same name-keyed looseness one level up. Use exact
segments in the new clause; tightening the old ones is a separate unit.

**Prospective note (non-binding):** `guard-paths` blocks Write/Edit under `ops/*-evidence/` for every role,
so new P21 harnesses are better authored under `eval/` (already zoned) with outputs archived to evidence.
The exemption does not depend on that.

**Scope:** rules A05 only. It does not clear `TestA04_NoFakeControls` (builder-owned) or the derived G12
red (unverified whether it clears with A04). No OPEN-FINDINGS row concerns A05; none edited.
Predecessor rulings: none (the log was empty). `delegated`; reopens at operator word.

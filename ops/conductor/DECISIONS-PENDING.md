# DECISIONS-PENDING — questions filed by conductor lanes, cleared by the adjudicator

Form per item (under OPEN): `### D-<n> — <question>` · **Options:** · **Recommendation:** · **Proposer:** role, date.
Proposer never equals decider. Reserved-set items still get filed here; the adjudicator PARKS them.

## OPEN

### D-10 — `24LINEAGE-P5` item 5's attestation mechanism: what shape closes the census's property-vs-proxy gap (`24LINEAGE-P1`)?

`scripts/lineage.sh` enforces the full-lineage rule (docs/00 §3/§6) by NAME DENYLIST — a family list of
Chinese-origin backbones/teachers, matched against ollama tags, HF org/repo ids and code identifiers. That
is a **proxy** for the property the rule actually states ("no Chinese-origin model anywhere in the
lineage"), and the proxy has a known blind spot: Olmo is not Chinese-named, so the census could not see
its teacher lineage (QwQ-32B/DeepSeek-R1/Qwen3, sighted only by the operator reading a paper, D-5) and
would have stayed `violations=0` with Olmo resident forever. `24LINEAGE-P5` item 5 names the fix as "a
per-rostered-model SIGHTED teacher-lineage attestation, NOT `olmo` hacked into the regex" — a category
error the row explicitly warns against (widening the denylist by one more caught name teaches the census
to keep failing the same way on the next un-Chinese-named-but-Chinese-taught model). I ruled against
authoring a `gates/` contract for this alone last round (`REVIEW-r164` §4) because the mechanism is
genuinely underspecified and touches the MBOM (reserved-set item 6) — a design trade decided by the party
proposing it is exactly what D-8 was filed to avoid on a smaller question. Filing the D-item itself, per
that round's own recorded next step, rather than attempting a contract against an unruled mechanism.

**Options:**
1. **A new plain-file manifest, lane-writable (e.g. `MBOM.md` or `docs/mbom/`), one row per rostered
   model**: name, backbone origin, distillation teacher(s), the sighted source (paper/arXiv id, org
   writeup), who sighted it, date. Not under `docs/00-04` (so it is not constitution-locked — builder/
   reviewer can add a row when a model is rostered), but its promotion to a SIGNED, buyer-facing MBOM stays
   the reserved operator act (item 6) — this file is the attestation ledger the sign-off reads FROM, not
   the sign-off itself. `lineage.sh --check` gains a mechanical arm: every distinct model-name binding the
   existing walk already finds must have a matching manifest row, or the census reports it un-attested
   (a new class, not a silent pass — the census's own `CANNOT ANSWER` discipline already refuses to certify
   what it has not read). The manifest's ROW EXISTING is mechanically checkable; the row's CONTENT being
   true is not — same split this project already ships for `PROSPECTIVE:` citations (`gates/citation-
   routing`): the exam verifies a claim was MADE, a human verifies it was made HONESTLY.
2. **A `gates/`-read structured file** (JSON/YAML under `gates/lineage-census/`), same content as option 1
   but reviewer-owned instead of lane-shared, so only the reviewer (who authors the census) can add a row.
   Tighter custody, but every new rostered model then blocks on a reviewer round before its binding can
   census-pass, even when the builder/operator already sighted the lineage — a process cost option 1 does
   not pay.
3. **Extend `docs/00` §3's own table** with one attestation row per model, inside the frozen constitution
   doc. Strongest authority (the rule and its evidence live in one place), but `docs/00` is mechanically
   denied to every conductor role — every new model would need a prepared-diff + operator-apply cycle
   (same shape as D-7's stranded settings.json fix), which does not scale to "one row per rostered model"
   the way options 1/2 do, and risks becoming the next stranded-pending-operator item.
4. **No manifest — widen `lineage.sh`'s own comment/citation convention**: require the binding SITE itself
   (the `ollama_tag`/`model` key line) to carry an adjacent sighted-source citation, machine-parsed the same
   way `G-CIT`'s `PROSPECTIVE:` marker is. Cheapest to build (no new file, reuses an established grammar),
   but scatters one model's attestation across every site it is bound at instead of one canonical row, and
   a model bound in N places needs N citations kept in sync — the exact "second index that can drift from
   the thing it indexes" `gates/citation-routing/CONTRACT.md` §3 already named as a rejected shape for a
   sibling problem (`PROSPECTIVE-CITATIONS.md`) and declined for that reason.

**Recommendation:** Option 1. It is the only shape that (a) keeps the mechanically-checkable half (a row
exists) cleanly separated from the human-judged half (the row is true) — the same split this project
already trusts for prospective citations, so it needs no new kind of exam, just a new census arm of the
already-frozen shape; (b) does not gate ordinary rostering work on a reviewer round the way option 2 does,
while still keeping SIGN-OFF as the reserved operator act option 3 would also protect, just without
constitution-doc churn; (c) avoids option 4's N-sites-per-model drift risk, which this project's own
CONTRACT already has a named, rejected precedent for. Against it: a lane-writable manifest is one more file
a lane could write dishonestly into — mitigated the same way `PROSPECTIVE:` declarations are, by the
census checking presence and shape, never content, and by the sign-off (item 6) remaining the operator's
independent read of the same rows before anything is presented to a buyer as verified.

**Proposer:** reviewer, 2026-09-20.

(D-4 and D-5 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

(D-3 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-6 ruled 2026-09-19, see DECISIONS-LOG.md)

(D-7 parked to AWAITING-OPERATOR.md 2026-09-19, see DECISIONS-LOG.md)

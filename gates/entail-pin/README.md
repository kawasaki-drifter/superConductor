# `gates/entail-pin/` — the reviewer-owned, non-frozen artifact pin for the rebuilt `cmd/scd-entail`

**Not a gate unit.** No `CONTRACT.md`, no `g*_*.go` — invisible to `find gates -name 'g*_*.go'`
(`scripts/mutants.sh`'s own unit-discovery walk), deliberately: this directory holds data three (soon
four) gate units read, not a property any of them certifies on its own.

**Why this exists — `ops/conductor/DECISIONS-LOG.md` `D-31` (2026-10-12) amended by `D-33` (same day).**
`gates/grounding-contradiction-wire`'s real-backend arm (`G-CWP-neg`) needs `cmd/scd-entail` rebuilt with
the `24GROUND-P44` fix (`probs[1]` → `probs[best]`, already landed in `cmd/scd-entail/main.go`) and
re-installed — but the three gates that activate the real entailer (`G-CWP`, `gates/grounding-backend-
parity`, `gates/grounding-frame-precision`) all hardcode `ops/24RETR-P19-evidence/loadout-entail.json` as
their artifact pin, and that file is frozen evidence (`scripts/hooks/guard-paths.sh`'s `OUTSIDE_EVIDENCE`
rule — unwritable by any role, any mode). `D-31` ruled: author a NEW, reviewer-owned pin file instead of
hand-editing the frozen one, and repoint the three gates at it. `D-33` (same day) then found the literal
install path `D-31` named, `/opt/homebrew/var/sc-entail/scd-entail`, guarded READ-ONLY by the operator's
own word (`24LIVE-P1-GUARD`, set 10:02 the same morning, independent of this ruling) — so the rebuilt
binary installs at a NEW path instead, outside both `/opt/homebrew/var/sc-entail/` and
`/opt/homebrew/var/sc-rerank/`, "a scratch or `gates/`-owned location, reviewer's to place."

**This session's bind-1 act (reviewer lane): name that path and author this file.** `bin.path` is set to
`bin/sc-entail/scd-entail` (repo-root-relative shown; the field itself carries the absolute path on this
box) — the repo's own pre-existing, `.gitignore`d `/bin/` build-artifact directory (`.gitignore`: "Build
artifacts. /bin/"), not a path under `gates/` itself: the actual INSTALL step is builder-lane work
(`D-31` bind 2), and `scripts/hooks/guard-paths.sh` denies the builder role any write under `gates/**` —
so the binary cannot live there, only this pointer to it can. `ort_lib`/`model`/`tokenizer` are copied
unchanged from `ops/24RETR-P19-evidence/loadout-entail.json` — `24GROUND-P44`'s fix touches none of them,
confirmed by reading the fix itself (`cmd/scd-entail/main.go`'s `probs[best]` change touches only which
probability is returned, not model/tokenizer/runtime loading).

**`bin.sha256` — FILLED (bind 3, this round).** Independently hashed the installed binary (not a
builder-reported number): `db20b19ea482ca0df5ab70e9ceb1a30948c51844c3a66d423f32ab1d6f2c59b2`. Sanity-
checked via `go version -m`: `mod superconductor v0.0.0-20261012175542-ac3148ae1136+dirty`, consistent
with the committed `24GROUND-P44` fix (`c3343eca2`) and the file's own mtime (18:58, same session as the
builder's install commit `20ce60715`).

**Bind 3 outcome — PARTIAL, and the reason is recorded as a new finding, not a mistake to silently retry.**
Repointing all four files surfaced `OPEN-FINDINGS.md` `24GROUND-P51` (HIGH): the rebuilt, probability-
fixed binary correctly reports high-confidence Contradiction labels `sentenceContradicts` was previously
blind to (the OLD bug's `probs[1]` masked it) — but the underlying NLI model argmaxes Contradiction at
0.9+ confidence for sentences with NO topical relation at all, so the poisoning mechanism now fires far
too broadly. Concretely:

- `gates/grounding-backend-parity` / `gates/grounding-frame-precision` — repointed, confirmed GREEN
  (bind 3 step 4, done). These two carry no `sentenceContradicts` dependency in their own fixtures.
- `gates/grounding-contradiction-wire` (`G-CWP`) — repointed; `G-CWP-neg`/`G-CWP-sanity` now PASS for the
  first time (the fix this unit targets works), but `G-CWP-ctl` — the unit's OWN control against "poisons
  on any second sentence" — now FAILS, for real-model-calibration reasons, not a wiring defect. Step 5
  (the owed mutant pass) stays undone; acceptance is blocked on `24GROUND-P51`, not on the probability fix.
- `gates/grounding-coordinated-disjunct` (`G-CLD`) — repointed, found to flip two of its own already-
  ACCEPTED rows to wrongly refused (same mechanism, an unrelated list item in its own multi-fact premise
  chunk), then **REVERTED back to `ops/24RETR-P19-evidence/loadout-entail.json`** to protect its ACCEPTED
  status — see that unit's own `CONTRACT.md` §3/§5 item 6. It stays on the old pin until `24GROUND-P51`
  resolves.

`D-35` filed in `ops/conductor/DECISIONS-PENDING.md`: whether/how to proceed given this, and who scopes
the companion fix (`sentenceContradicts` bound, model/threshold recalibration, or a topical-overlap
precondition). `ops/24RETR-P19-evidence/loadout-entail.json` is untouched by any of this — it stays the
accurate historical record of what the P19 investigation measured, and `G-CLD` reads it again for now.

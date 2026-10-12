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

**`bin.sha256` is deliberately empty — not yet measured, not a placeholder standing in for one.** Per
`D-31` bind 1, the reviewer sets this field only AFTER independently verifying the digest of the rebuilt
binary once installed at the path above ("the reviewer independently verifies that digest against the
installed file… rather than trusting a builder-reported hash"). Until it is filled, any gate reading this
file and trying to activate the real entailer against `bin.path` fails closed (file not found at that
path) — correctly: there is nothing installed there yet, and no gate may read a digest that was never
measured.

**Next steps, in order (unchanged from `D-31`/`D-33`, restated here for the next reader):**
1. Builder lane rebuilds `cmd/scd-entail` (plain `go build`, no CGO) and installs it at `bin.path` above.
2. Reviewer lane independently hashes the installed binary, fills `bin.sha256` in this file.
3. Reviewer lane repoints `gates/grounding-contradiction-wire/g_cwp_contradiction_wire_test.go`,
   `gates/grounding-backend-parity/g_bkp_backend_independence_test.go`,
   `gates/grounding-frame-precision/g_fpr_precision_not_just_class_test.go`, and
   `gates/grounding-coordinated-disjunct/g_cld_coordinated_disjunct_test.go` (a fourth file, authored
   after `D-31`/`D-33` but reading the OLD pin for the same reason — nothing was installed at this path
   yet when it was authored; see that unit's own CONTRACT §3/§5 item 6) at this file instead of
   `ops/24RETR-P19-evidence/loadout-entail.json`.
4. `gates/grounding-backend-parity` and `gates/grounding-frame-precision` re-run in FULL, unmutated,
   confirmed to STAY green against the new pin.
5. `gates/grounding-contradiction-wire`'s two owed mutants (CONTRACT §5) authored and run for `G-CWP`'s
   own acceptance.

`ops/24RETR-P19-evidence/loadout-entail.json` is untouched by any of this — it stays the accurate
historical record of what the P19 investigation measured; it simply stops being the file these gates
dereference going forward.

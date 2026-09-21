# TODO — `gates/L5.7` (Unified shell, "Instrument") — builder

*Read `REVIEW-r176-gate-L5.7-unified-shell.md` and `gates/L5.7/CONTRACT.md` first. This file is memory
across rounds — refresh it, don't trust recall.*

## State at round start

- `gates/L5.7/` gated by r176: `g_l57_floor_test.go` (`//go:build gate`) and `g_l57_ask_seam_test.go`
  (`//go:build livegate`).
- **G-L57-a/b/c/d (livegate): PASS already**, measured by the reviewer at authoring time. Nothing to
  build — the wire floor they observe was already built by Phase B / `gates/L1.3` / `gates/wire` /
  `gates/worthalook`. Re-run to confirm, do not "fix" what is not red.
- **G-L57-e (gate): RED at HEAD.** `/v1/status`, `/v1/roster`, `/v1/library`, `/v1/transparency` all
  accept `POST` (200) instead of refusing it (405). This is the one real gap this round builds.
- P1/P4/P7-timing/P8-client/P10/P11-client: HOLE, LIVE, SwiftUI-only — not this lane's work, not
  gateable from Go, no action.
- P2/P7-fields/P8-fields/P9-attestation: forked to **D-15**, OPEN in `ops/conductor/DECISIONS-PENDING.md`
  as of round start. Proposer (reviewer) recommended option 1 but did NOT rule. **Builder must not act on
  H-L57-1's fields until D-15 is ruled** — inventing the wire shape now is exactly what `docs/07`'s header
  and the addendum's proposer-never-decider rule forbid.

## PLAN

1. **[UNBLOCKED] Green G-L57-e.** Add a method guard so `/v1/status`, `/v1/roster`, `/v1/library`,
   `/v1/transparency` refuse anything but `GET` with `405`. Minimal: wrap the four `mux.HandleFunc`
   registrations in `cmd/scd/main.go`; do not touch `/v1/wire`, `/v1/worthalook`, or any write route —
   they are outside what G-L57-e asserts and outside P8's named surface.
2. **[BLOCKED on D-15]** Everything in H-L57-1 (rail/strip state, Library table fields, roster
   digest/lineage, provision attestation/dark-readback). No gate exists for these yet — nothing to green.
   Do not pre-build ahead of the ruling.
3. **[NOT THIS LANE]** All SwiftUI/client work (P1, P4, P7 timing, P8 client half, P10, P11 client half).
   Held LIVE per `gates/L5` H1 precedent, proven on the real device, not by `go test`.

## HOLES

(none new this round — carrying H-L57-0/H-L57-1 as the reviewer named them; not mine to resolve)

## Verification commands

```
CGO_ENABLED=1 go vet -tags gate ./gates/L5.7/...
CGO_ENABLED=1 go test -tags gate -run TestGL57e -v ./gates/L5.7/...
CGO_ENABLED=1 go build ./...
sh scripts/citations.sh --check
sh scripts/lineage.sh --check
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/
```

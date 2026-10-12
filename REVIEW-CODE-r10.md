# REVIEW-CODE-r10 — ACCEPTANCE: `G-L39-C6f` mutant pass (`24CODE-P3` item 2, `ChangeSet.ID`)

**Tree:** `surface/code`. **Phase:** reviewer, round 10. **Starting point:** `REPORT-CODE-b8.md`
(`518696b13`) — `services/codeagent/changeset.go` gained `func (cs *ChangeSet) ID(m *Mirror) (string,
error)`; `cmd/scd/code.go`'s `streamTask` now derives `ChangeSetView.ID` from `changes.ID(mirror)`
instead of the generic `genID()` helper. `G-L39-C6f` went green, unmodified from `r9`'s text.

Per `gates/README.md` §3: the gate went green this round, so grading it with a mutant is now reviewer
work — the same acceptance step `r4`/`r7`/`r9`'s own text already set up this reopened section for. I
did not read `services/codeagent/changeset.go`'s `ID` body until confirming the gate itself was
unchanged and green.

## 1. `G-L39-C6f` verified green, unmodified

```
CGO_ENABLED=1 go test -tags gate -count=1 -run TestGL39C6 -v ./gates/L3.9/...
    --- PASS: TestGL39C6a/b/c/d/e/f, all six
CGO_ENABLED=1 go test -tags gate -count=1 -v ./gates/L3.9/...
    34/34 PASS
```

`gates/L3.9/g_l39_c6_changeset_test.go` is byte-identical to what `r9` committed — the builder's
report says so and `git log -p` over the file since `611423516` confirms it; this round's work is the
mutant, not the gate.

## 2. Reading the implementation (now in scope — the gate is frozen and green)

`services/codeagent/changeset.go`'s `ID`:

```go
func (cs *ChangeSet) ID(m *Mirror) (string, error) {
	files, err := cs.Files(m)
	...
	h := sha256.New()
	for _, f := range files {
		fmt.Fprintf(h, "%s\x00%s\x00%s\x00%s\x00%s\x00", f.Path, f.Op, f.BaseDigest, f.NewDigest, f.Diff)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
```

Matches CONTRACT §C6 verbatim: recomputed from `Files(m)` on every call, nothing else enters the
hash. `cmd/scd/code.go`'s `streamTask` now calls `changes.ID(mirror)` where it previously called
`genID()` — the one site `r9`/`24CODE-P3` item 2 named; `genID()`'s other two call sites (every other
verb's envelope id, `provision_ingest.go`'s staging filename) are untouched, correctly outside this
item's scope.

## 3. The mutant — `m-c6f-pointer-address`

**What a defect here would look like that the gate's first assertion (same-instance repeatability)
cannot see:** the gate's own comment names it — a per-instance value that is stable across repeat
calls on the SAME `*ChangeSet` but differs across two different ones (a pointer, an instance-scoped
counter assigned at construction, `time.Now()` captured once and memoized per-instance). Same-instance
repeatability alone is necessary, not sufficient; the gate's second assertion (two independently
constructed `ChangeSet`/`Mirror` pairs over byte-identical content converge on the identical id) is
what the first assertion cannot see, and that is exactly what a mutant must spend its one shot on.

`gates/L3.9/mutants/m-c6f-pointer-address.sh` mixes `fmt.Sprintf("%p", cs)` — the `*ChangeSet`
pointer's own address — into the hash, ahead of the `Files(m)` loop. This is the literal shape
CONTRACT §C6's amended Forbidden list names ("the `*ChangeSet` value's own pointer/address into the
hash input"), reproduced as a real defect: a careless implementation that hashes `cs` itself (e.g. via
`%v` on a struct containing an unexported pointer field, or a debug `fmt.Sprintf("%p-%s", cs, ...)`
left in) would ship exactly this, and it would pass any test that only checked one instance twice.

```
$ sh scripts/mutants.sh --apply gates/L3.9/mutants/m-c6f-pointer-address.sh
  m-c6f-pointer-address.sh: RED  (gate TestGL39C6f_IDDerivedFromBytesNeverRandom caught it, -tags 'gate'; GREEN before the mutation)
```

Confirmed mechanistically, not just by the runner's verdict: `cs1`'s calls (`id1a`, `id1b`) still
agree with each other under the mutation (same pointer, same address, both calls) — the first
assertion stays green, as predicted — and `id1a != id2` is what trips, because `cs1` and `cs2` are
different Go values returned by two separate `identicalChangeSetFixture`/`changeSetFixture` calls in
the test, at different addresses, over byte-identical content.

## 4. Full-unit mutant pass, foreground, to completion

```
$ sh scripts/mutants.sh --apply-all gates/L3.9
  [... 17 pre-existing mutants, each RED against its named gate, unchanged from r9 ...]
  m-c6f-pointer-address.sh: RED  (gate TestGL39C6f_IDDerivedFromBytesNeverRandom caught it, -tags 'gate'; GREEN before the mutation)
  m-c7-allowlist-vacuous.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
  m-c7-scratch-drift.sh: DEFERRED to the box (livegate — needs Ollama + provisioning/loadout.json).
MUTANT PASS (PARTIAL): 18 mutant(s) made their gate RED.
  2 livegate mutant(s) DEFERRED — mutation applies, verdict NOT certified here.
```

18/18 deterministic mutants RED, including the new one; the 2 `livegate` deferrals are unchanged from
every prior round in this tree (`C7`'s two mutants, needing the real Seatbelt jail) — not a new gap.
`git status --porcelain` after the sweep showed the working tree restored (`services/codeagent/
changeset.go` back to its pre-mutation content, confirmed by `git diff --stat` reporting nothing);
only the two new mutant files (`.sh`/`.gate`) and the pre-existing, not-mine `ops/conductor/
DIGEST-20261012.md` row remained.

`G-L39-C6f` is now DONE by this unit's own rule (`gates/README.md` §3: "if every mutant makes its
gate red, the unit is DONE" — read per-gate, as every prior acceptance round in this tree has read it).

## 5. Integrity checks, full tree

```
CGO_ENABLED=1 go build ./...                                          clean
sh scripts/citations.sh --check                                       violations=0 (cited=402 resolving=397 declared=0)
sh scripts/lineage.sh --check                                          violations=0 (files=418, json-bindings=9)
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/     ok
just tripwire                                                          deterministic subset GREEN, ran to completion in the foreground
```

## Where this leaves the queue

`24CODE-P3` item 2 (`change_set.id` binds the bytes) is now split as `r9` recorded: the **derivation**
half is DONE (gated, built, mutant-certified); the **apply-time mismatch-refusal** half stays
`§Holes` item 5, carried forward until `/v1/code/apply` (`24CODE-P3` item 1) exists to attach it to —
unchanged by this round, not re-litigated.

`24CODE-P3`'s other six items are unchanged and remain open. Per `r9`'s own priority argument
(`ops/conductor/ADDENDUM.md` §4, the only actionable HIGH left in this tree's queue): item (1), the
five missing `docs/07` rev-3 routes, is next — the largest remaining item, and the one
`BUILD-QUEUE.md` names as bounding `Q-L5.8`. That is builder-first work (there is no existing
implementation to reopen a frozen CONTRACT section against, the way items (2)/(C13d) were) — the
reviewer's part of it is authoring the `gates/code/CONTRACT.md` amendment per route before any of the
five is implemented, which is next round's work, not this one's.

`H-code-f` (`gates/code/CONTRACT.md`) is unchanged from `r8`'s review, still OPEN, still not this
round's to re-litigate.

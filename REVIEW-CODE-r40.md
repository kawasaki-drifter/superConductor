# REVIEW-CODE-r40 — G-L58-a's mutant pass: ACCEPTED

**Tree:** `surface/code`. **Phase:** reviewer, round 40. **Starting point:** `e9fd9be47`
(`REPORT-CODE-b38.md` at `HEAD`).

## 1. Phase

B's own report named the next actionable reviewer work directly: "write and verify the two G-L58-a
mutants named above... now that `code_gate.go`'s lever exists to patch." `gates/L5.8/CONTRACT.md`'s
"Mutants — deferred to acceptance" section already named both at minimum. Phase A per this role's
§2: the gate is green (`d4f7ce92c` landed `H-L58-2`'s lever) and `gates/L5.8/mutants/` was empty ⇒
ACCEPTANCE.

## 2. Mutants added (`c8a4ed259`)

**`g-l58-a-hardcode-serving-true.sh`** — patches `cmd/scd/code.go`'s `status()` so the failure path
(when `e.bind(ctx)` errors) still reports `serving:true`/`model:"fixture-code"` instead of
`false`/`""`. The success path is untouched (a successful bind still overwrites `model` with the
real name), so this is a pure "lie on failure" mutation, not a build-breaking one.

**`g-l58-a-drop-the-reprobe.sh`** — adds a package-level cache (`codeStatusCacheHit` +
`codeStatusCacheServing`/`codeStatusCacheModel`) in front of `status()` and changes the body to
populate it once and reuse it thereafter, instead of calling `e.bind(ctx)` on every call. This is
the literal "cached, not re-probed" shape G-L58-a exists to catch.

Both verified RED, foreground, one Bash call each, per the addendum's current acceptance protocol
(the reviewer no longer runs the full `gates/code` sweep):

```
sh scripts/mutants.sh --apply gates/L5.8/mutants/g-l58-a-hardcode-serving-true.sh
  g-l58-a-hardcode-serving-true.sh: RED  (gate TestGL58A_ServingReprobedNeverCached caught it, -tags 'gate'; GREEN before the mutation)

sh scripts/mutants.sh --apply gates/L5.8/mutants/g-l58-a-drop-the-reprobe.sh
  g-l58-a-drop-the-reprobe.sh: RED  (gate TestGL58A_ServingReprobedNeverCached caught it, -tags 'gate'; GREEN before the mutation)
```

Both report GREEN-before/RED-after — the baseline check (24RUN-P1) held for each. Working tree
confirmed clean after both applies (`git status --porcelain -- gates cmd services api core scripts
superConductor` empty); `git log` shows no `temp-mutant` residue at HEAD.

**G-L58-a is DONE** (`docs/03-METHOD.md` §3: every mutant red ⇒ done). `gates/L5.8`'s S1 wire half
is closed; S2/S3/S7/S8 stay the operator's LIVE read (`H-L58-1`, unchanged).

## 3. Integrity checks (all green, after the commit)

```
git status --porcelain -- gates cmd services api core scripts superConductor   # empty, both before and after applies
sh scripts/citations.sh --check                                                # violations=0
sh scripts/lineage.sh --check                                                  # violations=0
CGO_ENABLED=1 go test -tags gate -count=1 -run TestG09 ./gates/D0/             # ok
just tripwire                                                                  # deterministic subset GREEN
```

## 4. Where the builder was right

`REPORT-CODE-b38.md` correctly declined to write the mutants itself ("Mutant pass for G-L58-a is
reviewer work, correctly not done here... I did not write them; `gates/` is the reviewer's in
entirety") and correctly flagged that it was not its place to run the addendum's `--verify-applies
gates/code` sweep (operator's hand now, per the 2026-10-13 01:15 note) — both calls hold up.

## 5. My own errors, named

None this round. The two mutants matched CONTRACT.md's own prediction exactly on the first attempt;
no repair was needed.

## 6. Next actionable work

- No further gated `L3.9`/`L5.8` work is open that I can see. Per `REPORT-CODE-b38.md` §4 and this
  tree's standing exception, the builder's next lane is `TODO-L5.8.md`'s SwiftUI checklist unless a
  fresh gated item appears.
- `24CODE-P9`'s race half and `24CODE-P18`/`P21` remain reviewer-first and ungated, unchanged from
  r39's own accounting — not this round's or this unit's.
- `Q-CODE-EVAL` (the queue's third step) is still behind `Q-L5.8`'s remaining non-wire (LIVE) half;
  not started.

## Commits this round

- `c8a4ed259` — `gates/L5.8/mutants`: G-L58-a hardcode-serving / drop-the-reprobe (both verified RED)

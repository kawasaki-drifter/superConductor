# `gates/` — the exam

**This directory is not test code. It is the definition of done.**

**The protocol is `docs/03-METHOD.md`. It is not repeated here** — one copy, or it drifts.

Three lines, so nobody can claim they weren't seen:

> **Only `gates/` decides done. The builder does not write what's in it.**
> **A gate is not accepted until a recorded mutant makes it fail.**
> **The builder's report is not evidence.**

---

## Layout

```
gates/
  README.md          this
  antipattern/       executable enforcement of docs/04 — TREE-WIDE, FOREVER, not per-deliverable
  D0/ L2.1/ …        per-unit: CONTRACT.md (the frozen API) + executable gates + fixtures
  <unit>/mutants/    written by the REVIEWER at acceptance — see below
```

**A unit's `CONTRACT.md` holds the frozen signatures. The gates import the real package**, so a signature drift
means **the gate does not compile — and a gate that does not compile is red.** That *is* the signature check;
there is no separate one.

> **⚠️ EVERY PACKAGE IN HERE IS ENTIRELY `_test.go` BEHIND `//go:build gate`, AND THAT BREAKS `go list` IN
> TWO DIFFERENT WAYS, BOTH OF WHICH EXIT 0.**
>
> | you write | you get | the reliable form |
> |---|---|---|
> | `go list ./gates/...` | **1** package, not 66 — no buildable files without the tag. A sweep built from it runs almost nothing and prints `ok`. | `go list -tags gate ./gates/...` — **and print the count** |
> | `go list -tags gate -deps <gatepkg>` | **nothing, exit 0** — `-deps` does not follow TEST imports, so *"which gates depend on `services/sandbox`?"* answers *"none, no regression possible"* when the true answer is the two that matter | `grep -rln '<import path>' gates/` |
>
> Both cost a whole pass, one round apart (r59 §7; `H-P18-5`). **Count what you swept, before believing what
> it said.**

**The gates do not compile until the implementation exists. That is the correct starting state, not a bug.**

## Why `mutants/` is empty

**A mutant patches an implementation, so it cannot precede one.** The sequence (`docs/03-METHOD.md` §3):

1. reviewer writes the gate — before the code, **without reading it**. *Frozen from here.*
2. builder builds until green. Its own tests decide nothing.
3. **reviewer writes the mutants against the now-existing code and proves every gate goes red.**
4. accepted.

Reading the implementation at **step 3 is safe** — the gate is frozen and can learn nothing. Reading it at
step 1 is the whole disease.

**Empty before step 3 is correct. After the gates go green it is a hard stop.**

## If you think a gate is wrong

**Say so, with the argument, and stop.** Do not route around it. **Do not create a second place for tests to
live.**

*(A previous attempt died exactly there. The rule protected the **path** `gates/`, so a directory called
`gate/` — singular — appeared, containing among other things **the gate verifying that the builder cannot write
gates**. `git log -- gates/` reported clean; the rule was green over its own defeat, in eleven minutes. It was
not a dodge — the reviewer had left **prose** where runnable tests belonged, so the protected directory held
nothing to run and the builder was forbidden from adding any. **A second directory was the only possible
outcome.**)*

**So the rule is looser than it sounds: write all the tests you want, anywhere. They just don't decide done.**
`just gates` reads `gates/` and nothing else.

The builder was right **six times** on the last attempt — twice about gates the reviewer had specified himself.
That channel is load-bearing. What's closed is editing your own exam.

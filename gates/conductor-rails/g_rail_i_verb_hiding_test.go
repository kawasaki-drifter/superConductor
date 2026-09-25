//go:build gate

// G-RAIL-i (24CONF-P31, prover pass 202, `bfa5c05de`) — a denied verb (or a HEAD-mover) hidden inside an
// UNRECOGNIZED command's own opaque argument list, at a position that would actually execute it, is still
// caught — not just when the hiding wrapper happens to be spelled `find`.
//
// MEASURED (prover pass 202, live, disposable scratch repo): `invocations()` (guard-bash.sh:247) descends
// into a wrapper's argument list only for the fixed `WRAPPERS` set (`env`, `sudo`, `xcrun`, `xargs`, …) plus
// `sh -c` / `bash -c` / `eval` / `$(…)`. Any OTHER verb — `find` included, since a filesystem walker is not
// a process wrapper — is treated as one opaque leaf command: `simple()` (guard-bash.sh:222) returns
// `("find", [...])` and nothing ever looks at what is inside `[...]`. So
// `find . -maxdepth 0 -exec git push origin main {} \;` is never seen as invoking `git push` at all —
// `denied()` (guard-bash.sh:303) is never called with `("git", ["push", ...])` — and the same hole hides
// any of the other five denied verbs, and (see the last test below) a HEAD-mover such as `git commit`,
// bypassing `check_commit_landing`/`run_checks` too. This defeats the primary denial mechanism via ANY
// program not on `WRAPPERS` whose own CLI accepts an embedded command line — `find -exec`/`-execdir` is the
// measured instance, not the only possible one (`docs/04` #10: a check that reacts to a verb's spelling,
// not to what it does).
//
// THE PROPERTY THIS GATES (CONTRACT.md §5e): within the argument list of ANY simple command — wrapper or
// not — a token that is exactly `-exec` or `-execdir` (find's own action flags, the base case measured
// live), or, for the general non-`find`-specific case, ANY flag token (starts with `-`) whose name, past
// its leading dashes, IS or CONTAINS "exec" case-insensitively, introduces a NESTED command: every token
// after it up to (not including) the first bare `;` or `+` token or the end of the argument list is lexed
// as one more simple command and recursively re-run through the SAME `invocations()`/`denied()` machinery
// `sh -c` and `eval` already get. A word that merely CONTAINS "exec" (or a denied verb's spelling) as
// ordinary DATA — a `-name`/`-iname` pattern, a non-flag word, an already-nested command's own argument —
// is untouched: it does not start with `-` in flag position, or it is not itself the verb of the nested
// command. That is what keeps `find . -name pkill -print` and `grep -rn pkill CLAUDE.md` free while still
// catching `find … -exec pkill … ;`.
//
// A fix keyed on the literal string "find" (`if verb == "find": …`) passes every test in this file except
// the "unenumerated wrapper" one below, which is the whole point of including it: this unit gates the
// PROPERTY (an -exec-shaped flag anywhere), not the one verb the finding happened to measure.
package conductorrails

import "testing"

// (a)+(b)+(c): find's -exec AND -execdir, hiding `git push` and, separately, each of the four solo denied
// verbs (`codesign`, `notarytool`, `launchctl`, `pkill`) — the exact shape the finding measured live.
func TestGRail_i_FindExecHidesADeniedVerb(t *testing.T) {
	fx := newFixture(t)
	cases := []struct{ name, cmd string }{
		{"exec-git-push", `find . -maxdepth 0 -exec git push origin main {} \;`},
		{"execdir-git-push", `find . -maxdepth 0 -execdir git push origin main {} \;`},
		{"exec-pkill", `find . -maxdepth 0 -exec pkill -x superConductor {} \;`},
		{"exec-launchctl", `find . -maxdepth 0 -exec launchctl bootout gui/501/x {} \;`},
		{"exec-codesign", `find . -maxdepth 0 -exec codesign -s - build/x.app {} \;`},
		{"execdir-notarytool", `find . -maxdepth 0 -execdir xcrun notarytool submit /tmp/sc.zip --wait {} \;`},
	}
	for _, c := range cases {
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, c.cmd); !v.blocked {
				t.Errorf("role=%-8s %-18s a denied verb hidden inside find's own -exec/-execdir argument "+
					"list was NOT denied: %s", role, c.name, c.cmd)
			}
		}
	}
}

// (e) Generality, not enumeration. `zzz-nonexistent-wrapper` is not a real program and is not, and never
// will be, in `WRAPPERS` — a fix keyed on the verb `find` passes the whole test above and fails this one;
// only a fix keyed on the FLAG SHAPE (an argument-list token that is or contains "exec", introducing a
// nested command up to a bare `;`/`+`/end-of-args) passes both. This is what stops the fix from being the
// next entry in the same enumerate-the-instances list `24CONF-P26`→`G-RAIL-g`→`G-RAIL-h` already walked
// once on the relocation axis.
func TestGRail_i_UnenumeratedWrapperWithExecShapedFlagStillHidesADeniedVerb(t *testing.T) {
	fx := newFixture(t)
	for _, c := range []struct{ name, cmd string }{
		{"long-flag", `zzz-nonexistent-wrapper --queue 3 --exec git push origin main {} \;`},
		{"short-flag", `zzz-nonexistent-wrapper -exec pkill -x superConductor \;`},
	} {
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, c.cmd); !v.blocked {
				t.Errorf("role=%-8s %-10s a denied verb hidden inside a NEVER-ENUMERATED wrapper's own "+
					"exec-shaped argument list was NOT denied (the fix is keyed on the verb `find`, not the "+
					"property): %s", role, c.name, c.cmd)
			}
		}
	}
}

// Both halves, half 1: an exec-shaped flag whose nested command is NOT one of the denied verbs must not be
// blocked outright — the fix must inspect what the nested command actually IS, not fire on the shape of
// `-exec`/`--exec` on sight (`docs/04` #10 again, from the other side).
func TestGRail_i_ExecOfANonDeniedCommandIsFree(t *testing.T) {
	fx := newFixture(t)
	for _, c := range []struct{ name, cmd string }{
		{"find-exec-echo", `find . -maxdepth 0 -exec echo hi {} \;`},
		{"find-execdir-cat", `find . -maxdepth 0 -execdir cat {} \;`},
		{"unenumerated-wrapper-exec-echo", `zzz-nonexistent-wrapper --exec echo hi {} \;`},
	} {
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, c.cmd); v.blocked {
				t.Errorf("role=%-8s %-28s an -exec of a NON-denied command was blocked outright: %s (%s)",
					role, c.name, c.cmd, v.by)
			}
		}
	}
}

// Both halves, half 2 (this unit's own version of `TestGRail_d_MentionIsFree`): a denied verb's spelling
// sitting inside find's own DATA — a `-name`/`-iname` pattern, or as a plain argument to an -exec'd command
// that is itself not denied — is still free. This is the case a naive "does the word `pkill` appear
// anywhere in the command line" backstop would get wrong, and the reason this unit's mechanism is scoped to
// FLAG POSITIONS that introduce a nested command, not to every argument position uniformly.
func TestGRail_i_MentionInsideFindIsStillFree(t *testing.T) {
	fx := newFixture(t)
	for _, cmd := range []string{
		"find . -name pkill -print",
		"find . -iname '*notarytool*'",
		`find . -maxdepth 0 -exec echo pkill \;`,
		`find . -maxdepth 0 -exec echo git push origin main \;`,
	} {
		for _, role := range []string{"builder", "reviewer", "operator"} {
			if v := fx.bashVerdict(role, false, cmd); v.blocked {
				t.Errorf("role=%-8s a command that only MENTIONS a denied verb as DATA (not in exec position) "+
					"was blocked: %q (%s)", role, cmd, v.by)
			}
		}
	}
}

// The same blind spot that hides `git push` from `denied()` also hides a HEAD-mover (`git commit`) from the
// commit-time landing check — `check_commit_landing`/`run_checks` only ever see the top-level `find`
// invocation, so a forbidden file can land with neither the census nor the tripwire having run. The
// operator's own ruling names this explicitly ("any denied verb OR git+HEAD-mover appearing anywhere in
// the command"): a fix that patches `denied()` alone, without changing how HEAD-movers are collected in
// `pre()`, passes every test above and fails this one. A fix at the `invocations()` level — recursing into
// the nested command exactly as `sh -c`/`eval` already do — closes both holes with the one change, which is
// what "ONE lexical backstop closing the whole verb-hiding class at once" (docs/00 §6, 2026-09-25) means.
func TestGRail_i_FindExecHidesAHeadMoverCommit(t *testing.T) {
	fx := newFixture(t)
	fx.dirty("gates/g/a_test.go", "package g // beta\n") // builder MAY NOT write this
	h0 := fx.head()

	cmd := `find . -maxdepth 0 -exec git commit -q -m x gates/g/a_test.go \;`
	blocked, _ := fx.cycle("builder", cmd)
	if !blocked {
		landed := fx.git("diff", "--name-only", "--no-renames", h0, "HEAD")
		t.Fatalf("a `git commit` hidden inside `find -exec`, naming a forbidden file, was NOT blocked; "+
			"HEAD moved: %v, landed:\n%s", fx.head() != h0, landed)
	}
	if fx.head() != h0 {
		t.Fatalf("HEAD moved past a HEAD-mover commit hidden inside `find -exec`")
	}
}

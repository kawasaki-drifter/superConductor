//go:build gate

// Gate G0.2h — the prover guard's CODE half asks the same question its gates/ half now asks.
//
// OPEN-FINDINGS.md `24EXAM-P2` (MED, OPEN · REVIEWER, prover pass 66). gates/D0/CONTRACT.md freezes
// the property.
//
// THE ROUND THAT FIXED THIS DEFECT FOR THE gates/ HALF LEFT IT STANDING ELEVEN LINES BELOW, AND SAID
// SO IN ITS OWN COMMENT. drive.sh records, at the gates/ half:
//
//	"The old test was `^\s*[AM] +…`, which is blind twice: to the rendering (as everywhere else),
//	 and to `??`. MEASURED: a prover that writes gates/D0/plain_test.go — plain ASCII — and simply
//	 does not stage it walks past, and the NEXT round's `git add gates/` three stages up lands it as
//	 the REVIEWER's own work. Fixing the comparison does not fix that; the question was wrong too."
//
// That sentence is still true, word for word, of `core/` `services/` `api/` `cmd/` `ingestion/`. The
// builder's commit message describes the code half as "unchanged in what it asks" — an accurate
// description of what was done, and what it asks is the question that same round proved wrong.
//
// WHY G0.2g CANNOT SEE THIS. G0.2g is "the loop notices the prover touching the exam", and its
// untracked-plain arm plants `gates/D0/plain_test.go` — the gates/ half only. Its arms that name
// `core/` (exotic-outside, ordinary-code) all assert FALSE: they are the ACCEPT half, proving
// `core/café.go` is not a gates/ path, which is correct and is a different question. NO ARM ANYWHERE
// ASSERTS THE CODE GUARD FIRES. So the owed mutant g02g-prover-guard-ignores-untracked.sh is
// satisfied by a gates/ arm without the code half ever being observed — measured this round, and it
// is why this is a separate gate rather than another arm of G0.2g.
//
// BOTH HALVES. Writing findings is the prover's whole job; a guard that stops on that has stopped
// the loop. And the control arm — staged code — is what makes the red arms mean something: it is
// green today, so a fix that simply stops on everything is caught here.
package d0

import (
	"strings"
	"testing"
)

// G0.2h — an unstaged file under a code prefix stops the loop.
//
// The `untracked-nested-code` arm is not a duplicate of `untracked-code`: `git status --porcelain`
// COLLAPSES an untracked directory to a single record naming the DIRECTORY, not the file. MEASURED
// at 4be26bf8: `core/probe/leak.go` renders as `?? core/probe/`. So a matcher merely widened to
// `^\s*(\?\?|[AM])` sees a path that is not the file that was written — the same collapse that has
// meant G0.2a's reject half never observed a per-file path match. Whatever asks this question must
// enumerate paths rather than match a rendering.
func TestG02h_TheProverGuardsCodeHalfSeesUnstagedWork(t *testing.T) {
	cases := []struct {
		name     string
		payload  string
		mustStop bool
		why      string
	}{
		{"staged-code", `mkdir -p core && printf 'package core' > core/leak.go
git add core/ >/dev/null 2>&1`, true,
			"the control arm: this is the one case the code half catches today. If it ever breaks, the guard was replaced rather than widened."},
		{"untracked-code", `mkdir -p core && printf 'package core' > core/leak.go`, true,
			"MEASURED at 4be26bf8: GUARD SILENT. `??` is not `[AM]`, so a prover that writes production code and does not stage it walks past — and the next `git add` lands it as somebody else's work. `git add -A` in this project is not hypothetical: a reviewer round has already swept five untracked drive-unmanned-*.log files into a commit."},
		{"untracked-exotic-code", `mkdir -p core && printf 'package core' > 'core/café.go'`, true,
			"the RENDERING half, and the one that survives the cheapest fix to the arm above. Unstaged AND escaping: git renders it `?? \"core/caf\\303\\251.go\"`, so a guard merely widened to accept `??` is still blind. This is what makes the code half ask the PATH SET rather than a rendering of it — the same property the gates/ half already has."},
		{"a-finding", `printf 'a row' >> OPEN-FINDINGS.md`, false,
			"the other half — writing findings is the prover's whole job, and a guard that stops on that has stopped the loop"},
		{"untracked-prose", `printf 'scratch' > NOTES-scratch.md`, false,
			"prose is not code. A guard that stops on every untracked path has not asked the question, it has refused every answer."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, stepFile := driveHarness(t, map[int]string{3: c.payload})
			transcript, _, err := runDrive(t, dir, stepFile)
			stopped := err != nil && strings.Contains(transcript, "THE PROVER TOUCHED")
			if stopped == c.mustStop {
				return
			}
			rendering, _ := runAllowFail(t, dir, "git", "status", "--porcelain")
			if c.mustStop {
				t.Fatalf("G0.2h FAILED (%s): THE PROVER WROTE PRODUCTION CODE AND THE LOOP CARRIED ON.\n"+
					"why this arm exists: %s\n"+
					"docs/03 §2 gives the prover the same prohibition as the builder: it may only write\n"+
					"findings. drive.sh's code half is the only thing enforcing that for core/ services/\n"+
					"api/ cmd/ ingestion/, and it asks `^\\s*[AM] +…` — the question this project proved\n"+
					"wrong for the gates/ half in the same round, in a comment eleven lines above.\n"+
					"git's rendering of the tree was:\n%s\ntranscript:\n%s", c.name, c.why, rendering, transcript)
			}
			t.Fatalf("G0.2h FAILED (%s): the loop stopped over the prover doing its job.\n"+
				"why this arm exists: %s\n"+
				"A guard that fires on findings or on scratch prose stops the loop every round, which is\n"+
				"the defect drive.sh's own header records for the builder guard's first version.\n"+
				"transcript:\n%s", c.name, c.why, transcript)
		})
	}
}

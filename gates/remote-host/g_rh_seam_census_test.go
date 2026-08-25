//go:build gate

// Gate G-RH-g — THE CENSUS SPANS THE LANGUAGE BOUNDARY: EVERY SEAM A SHIPPED COMMAND SPAWNS IS INSIDE IT.
//
// OPEN-FINDINGS `24SPILL-P14` (**HIGH**, prover pass 86, **OPEN · REVIEWER, gate first; then BUILDER**).
// `gates/remote-host/CONTRACT.md` §4d is the specification.
//
// ==============================================================================================
// THIS GATE IS `G-RH-a`'S OWN DEFECT, AND `G-RH-a` IS THE UNIT AUTHORED TO CLOSE EXACTLY THIS SHAPE.
// ==============================================================================================
//
// `CONTRACT.md` §2 claims the census *"finds every construction of an outbound HTTP client … so a client in
// a package this unit has never heard of is inside the census on the day it is written."* Pass 86 measured
// the sentence false, and not at its margin: **the appliance ships a THIRD outbound HTTP client and it is
// written in PYTHON.** `G-RH-a` takes its perimeter from `go list -deps ./cmd/...` and parses `.go` files
// with `go/ast`; `ingestion/embed.py` is in no package `go list` returns and has no import graph a Go
// parser can walk. **IT IS NOT ABSENT FROM THE MATRIX — IT IS NOT A CANDIDATE FOR IT.**
//
// AND THIS IS THE THIRD TURN OF ONE SCREW, WHICH IS WHY IT IS WORTH A WHOLE GATE:
//
//	G-DUR-a   its IMPORT LIST was its perimeter      -> 24SPILL-P9   (the second Go client)
//	G-RH-a v1 its SYNTAX LIST was its perimeter      -> 24SPILL-P12  (new(http.Client) walked past)
//	G-RH-a v2 its LANGUAGE is its perimeter          -> 24SPILL-P14  (a client in Python)
//
// r52's inversion — membership by the IMPORT, the safe side, no syntax in the rule — is strictly better and
// **still entirely inside Go**. A mutant planting a fourth client in Python would not red `G-RH-a`, not
// because that gate tolerates it but because that gate cannot ask. Unlike `24SPILL-P12` this is NOT LATENT:
// the member exists, ships, and is reached by a shipped command.
//
// THE RULE, AND IT IS THE SAFE SIDE AGAIN. **A PERIMETER COMPUTED BY A LINKER IS A PERIMETER IN ONE
// LANGUAGE.** So the outbound surface is the Go link set PLUS every interpreter, script and seam a shipped
// command spawns — **with `exec.Command` sites as the JOIN**, because that is the one place in the tree
// where the Go half hands work to something a Go parser cannot follow. A spawned seam is OUTBOUND-CAPABLE
// UNTIL SOMETHING SAYS OTHERWISE, and the only things that may say otherwise are a roster entry (a seam
// `G-RH-f` drives) or a written declaration that is RE-DERIVED on every run.
//
// AND THE SECOND HALF, WHICH IS WHAT MAKES THE FIRST MEAN ANYTHING. A census of spawn sites alone would be
// a census of the seams that exist TODAY: a new `.py` reached through an existing seam would be invisible.
// So the trigger is also applied in the OTHER language directly — every interpreted source file this repo
// ships is scanned for its OWN language's outbound-capable import, exactly as `G-RH-a` scans for `net/http`
// — and a file that trips it must belong to a seam somebody accounted for.
//
// EXPECTED AT HEAD: **GREEN, and that is the point.** The ingest seam goes ON THE ROSTER, where `G-RH-f`
// drives it and reds; the other eight spawn sites are declared, in writing, and re-derived. This gate is
// not where `24SPILL-P14`'s defect is reported — `G-RH-f` reports it. This gate is the thing that will
// notice the FOURTH client, in whatever language it is written, on the day it is written. That is
// `CONTRACT.md` §6's argument for `G-RH-a`, made honest.
package remotehost

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// =============================================================================
// The trigger, in the OTHER languages.
// =============================================================================

// interpretedOutboundTrigger is `outboundCapableImports`' counterpart for the languages a Go parser cannot
// walk. It is NOT a list of ways to build a client — `24SPILL-P12` is the record of what that costs. It is
// the list of names through which an interpreted seam could speak to a host at all, and it is applied to
// the file's TEXT because that is the only thing these languages give a scanner for free.
//
// THE COST IS THE INVERSION, AND IT IS DELIBERATE (`G-RH-a`'s words, one language over). A shell script
// that merely MENTIONS curl in a comment trips this and must be accounted for in writing. That is the safe
// side: the alternative is a rule that asks HOW the request is made, which is fail-OPEN on every form its
// author did not think of, and two ordinary ones walked past `G-RH-a` v1.
var interpretedOutboundTrigger = regexp.MustCompile(
	`\bimport\s+(urllib|socket|requests|http\.client|httplib|ftplib|smtplib|aiohttp|xmlrpc)\b` +
		`|\bfrom\s+(urllib|http|socket|requests)\b` +
		`|urllib\.request|http\.client|requests\.(get|post|put)|socket\.socket` +
		`|\bcurl\b|\bwget\b|\bnetcat\b|/dev/tcp`)

// interpretedExts are the file kinds this repo ships that an `exec.Command` can hand to an interpreter.
var interpretedExts = []string{".py", ".sh", ".bash"}

// trips reports the lines of one file that match the trigger.
func trips(t *testing.T, root, rel string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil
	}
	var out []string
	for i, line := range strings.Split(string(b), "\n") {
		if m := interpretedOutboundTrigger.FindString(line); m != "" {
			out = append(out, fmt.Sprintf("%s:%d (%s)", rel, i+1, m))
		}
	}
	return out
}

// tripsUnder walks a declared closure — a file or a directory — and returns every trip inside it.
func tripsUnder(t *testing.T, root string, closure []string) []string {
	t.Helper()
	var out []string
	for _, c := range closure {
		abs := filepath.Join(root, filepath.FromSlash(c))
		fi, err := os.Stat(abs)
		if err != nil {
			t.Fatalf("G-RH-g INCONCLUSIVE: a declared seam closure names %q, which does not exist. A closure\n"+
				"that has moved is a re-derivation that silently stopped happening, and it must be repaired\n"+
				"rather than dropped.", c)
		}
		if !fi.IsDir() {
			out = append(out, trips(t, root, c)...)
			continue
		}
		_ = filepath.Walk(abs, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() || !hasExt(p, interpretedExts) {
				return nil
			}
			rel, rerr := filepath.Rel(root, p)
			if rerr == nil {
				out = append(out, trips(t, root, filepath.ToSlash(rel))...)
			}
			return nil
		})
	}
	return out
}

func hasExt(p string, exts []string) bool {
	for _, e := range exts {
		if strings.HasSuffix(p, e) {
			return true
		}
	}
	return false
}

// =============================================================================
// The declarations. Every one is re-derived below; none is taken on trust.
// =============================================================================

// seamDecl is one spawn site's account of itself.
type seamDecl struct {
	// why is the written reason. A declaration whose reason is not written is a declaration nobody can
	// re-examine (r45/r46's law, which is what produced `G-DUR-a`).
	why string
	// closure is the IN-TREE source the spawned seam runs, when there is any. It is what turns a sentence
	// into a measurement: for a rostered seam the closure must TRIP the trigger (or `G-RH-f` is driving
	// something the product stopped doing), and for a declared-non-outbound seam it must NOT (or the
	// declaration is FALSE). A seam whose target is a program outside this repo has no closure, and §7
	// declares what that costs.
	closure []string
}

// spawnedSeamRoster: spawn sites whose seam CAN originate an outbound HTTP request and which are DRIVEN by
// a gate in this unit. This is the seam-level counterpart of `rosterPackages()`, and the same sentence
// applies: it is exactly the thing a census has to keep honest, because a roster is only ever "the ones the
// reviewer thought of" until something re-derives it.
func spawnedSeamRoster() map[string]seamDecl {
	return map[string]seamDecl{
		`cmd/scd/provision_ingest.go:"/bin/bash"`: {
			why: "THE THIRD OUTBOUND CLIENT (24SPILL-P14). The shipped, token-gated POST /v1/provision/ingest " +
				"spawns scripts/ingest.sh, which execs `python3 -m ingestion.ingest`, whose embed stage POSTs " +
				"every chunk of the mission corpus over urllib. G-RH-f drives this exact route end to end.",
			closure: []string{"scripts/ingest.sh", "ingestion"},
		},
	}
}

// declaredNonOutboundSeams: spawn sites declared unable to originate an outbound HTTP request, each with
// its reason. THE DECLARATION IS THE ONLY WAY OFF THIS CENSUS AND ITS HONESTY IS THIS GATE'S SUBJECT.
func declaredNonOutboundSeams() map[string]seamDecl {
	return map[string]seamDecl{
		`cmd/superd/main.go:s.cmd[0]`: {
			why: "THE SUPERVISOR SPAWNING THE APPLIANCE ITSELF. superd's job is to keep the child alive " +
				"(21-F1, launchd KeepAlive); the child is scd, whose entire outbound surface is what G-RH-a " +
				"censuses and what this gate censuses. It originates nothing of its own — a seam that spawns " +
				"the subject is not a second subject.",
		},
		// THE FIVE ENTRIES BELOW WERE RE-DERIVED AT r130, NOT RE-POINTED — see REVIEW-r130 for the recorded
		// reason and for what the re-derivation found. Each one used to be keyed on a BARE PROGRAM NAME
		// (`"hdiutil"`, `"diskutil"`, `"ps"`), and each said some version of *"a local block-device verb"* /
		// *"a local kernel read"*. THAT CLAIM WAS NOT TRUE OF THE CODE IT DESCRIBED, and not because the code
		// was wrong here: `exec.Command("hdiutil", …)` resolves off the daemon's ambient (unpinned launchd)
		// PATH, so WHICH PROGRAM RAN was not determined by this file, by that declaration, or by anything the
		// appliance owned — the PATH's first match could be any binary at all, including one that speaks to a
		// host. A declaration about the NATURE of a program is only as strong as the binding from the name to
		// the program, and a bare name has none. 24SBOX-P3/P4 and 24SWEEP-P4 pinned each tool to its
		// SIP-protected absolute path; that change is what made these declarations true for the first time,
		// and it is the same change that moved their keys. **KEY DRIFT AND TRUTH DRIFT ARE DIFFERENT AXES,
		// and direction 2 observes only the first** — recorded in CONTRACT §7 rather than gated, because a
		// gate that could tell them apart would have to decide, for an arbitrary program, whether it can talk
		// to a host, which is the fail-open shape 24SPILL-P12 already priced.
		`cmd/scd/provision_ingest.go:pythonPath`: {
			why: "THE INGEST PREFLIGHT'S USABILITY PROBE, AND ITS SCRIPT IS `import sqlite3` (24PROV-P7/P8; " +
				"the script was the word `pass` until 24INGEST-P4 B3 changed it to probe the one stdlib module " +
				"the ingestor cannot run without — the declaration holds on the same ground either way, since " +
				"sqlite3 is stdlib and imports nothing outbound). It runs a one-statement program to establish that the resolved " +
				"interpreter EXECUTES — LookPath alone passes a stub that resolves and cannot run. Same shape " +
				"as sandbox.go:interpreter and declared on the same ground: the PROGRAM is operator-supplied " +
				"(SCD_PYTHON, resolved to an absolute path from the CHILD env), but the SCRIPT is " +
				"product-authored, fixed, and reachable by no caller — `pass` makes no request and imports " +
				"nothing that could. THE INTERPRETER'S OUTBOUND USE IS A DIFFERENT SPAWN SITE: the same binary " +
				"later runs `python3 -m ingestion.ingest`, whose embed stage POSTs the corpus, and that route " +
				"is spawned at provision_ingest.go:99 through `/bin/bash` — ON THE SEAM ROSTER above, driven " +
				"end to end by G-RH-f. This entry accounts for the probe and claims nothing about the run.",
		},
		`services/entail/client.go:c.bin.Path`: {
			why: "THE NLI ENTAILMENT SPECIALIST — `cmd/scd-entail`, first-party and product-authored, spawned " +
				"with `--ort-lib`/`--model`/`--tokenizer` and speaking newline-delimited JSON over stdin/stdout. " +
				"It classifies a premise/hypothesis pair against a local ONNX model and returns a label and a " +
				"probability; it takes no URL and has no endpoint to take one. " +
				"THE BINDING IS BY DIGEST, WHICH IS STRONGER THAN THE ABSOLUTE-PATH PINNING THE ENTRIES ABOVE " +
				"REST ON. `c.bin.Path` is operator-supplied — it comes from the signed loadout, not from PATH — " +
				"and `entail.Pinned` carries the SHA256 the client RE-VERIFIES BEFORE EVERY SPAWN, including " +
				"every respawn. An absolute path pins WHERE the bytes are read from; a digest pins WHICH BYTES " +
				"RUN, so the r130 objection that closed the five entries above (a claim about a program's " +
				"nature is only as strong as the name-to-program binding) is answered here at the strongest " +
				"available strength: substitute the file and the spawn is refused, not performed. " +
				"AND THE CLAIM IS NOW STRUCTURAL, NOT BEHAVIOURAL. Until 2026-08-25 this seam was UNDECLARED " +
				"and correctly so: `cmd/scd-entail` linked `net/http` through `github.com/sugarme/tokenizer`, " +
				"whose root package imported it for HuggingFace download helpers the appliance never calls " +
				"(24ENTAIL-P3). Declaring it then would have been FALSE — the binary could originate a request, " +
				"and 'it never does' is the fail-open shape 24SPILL-P12 priced. `bc45beadf` vendored the " +
				"dependency and deleted `file-util.go`, its one HTTP-importing file; `go list -deps " +
				"./cmd/scd-entail/` now reports NO `net`, NO `net/http` and NO `net/url` anywhere in the " +
				"closure. The binary is INCAPABLE of an outbound call, which is what this map is for — not a " +
				"program observed not to speak, but one with nothing to speak with. " +
				"WHAT THIS ENTRY DOES NOT COVER: nothing enforces that the closure STAYS clean. The next " +
				"dependency added to the entail runner could restore an HTTP client and this declaration would " +
				"silently become false again, exactly as it was before bc45beadf. A gate fixing that property " +
				"in place is OWED (CONTRACT §7).",
		},
		`services/knowledge/ramscratch_darwin.go:hdiutilBinary`: {
			why: "/usr/bin/hdiutil — macOS's SIP-protected disk-image tool, PINNED ABSOLUTE (24SWEEP-P4). " +
				"`attach -nomount ram://<sectors>` and `detach -force <node>` create and release the mission's " +
				"RAM-backed working volume (L2.3). Every verb acts on a local block device; the tool takes no " +
				"URL, and `ram://` is a kernel device scheme, not a network one. exec.Command given a path " +
				"containing a slash does NO PATH search, so this key names one binary on the box and not " +
				"whatever the daemon's PATH happens to resolve — which is what the claim now rests on.",
		},
		`services/knowledge/ramscratch_darwin.go:diskutilBinary`: {
			why: "/usr/sbin/diskutil — macOS's SIP-protected volume tool, PINNED ABSOLUTE (24SWEEP-P4). " +
				"`erasevolume HFS+ <vol> <node>` formats the RAM disk just created. A local filesystem verb on " +
				"a local device node, and the same pinning argument as hdiutilBinary above.",
		},
		`services/knowledge/scratch_sweep_darwin.go:hdiutilBinary`: {
			why: "/usr/bin/hdiutil — PINNED ABSOLUTE (24SWEEP-P4). `info` enumerates the attached disk images " +
				"the boot-time crypto-shred sweep must find, and `detach <dev>` releases each orphan. Local " +
				"block-device enumeration and release. The pinning is load-bearing HERE beyond this census: " +
				"prover pass 143 measured that a decoy `hdiutil info` earlier on PATH makes the sweep report " +
				"detached=[] errs=[] over a REAL orphan holding a prior mission's decrypted plaintext.",
		},
		`services/knowledge/scratch_sweep_darwin.go:diskutilBinary`: {
			why: "/usr/sbin/diskutil — PINNED ABSOLUTE (24SWEEP-P4). `info <dev>` reads the volume name that " +
				"decides whether an attached image is this appliance's orphan. A local device-node read.",
		},
		`services/sandbox/sandbox.go:psBinary`: {
			why: "/bin/ps — macOS's SIP-protected process-table tool, PINNED ABSOLUTE (24SBOX-P4). " +
				"`-axo pgid=,rss=` reads this box's own process table so the compute verb's RSS watchdog can " +
				"sum a run's resident set and SIGKILL over Limits.MaxRSSKB. A local kernel read with a fixed " +
				"format argument; it is given no address and returns process rows.",
		},
		`services/sandbox/sandbox.go:interpreter`: {
			why: "`<interpreter> -c 'import sys; print(sys.executable)'` — a fixed, product-authored one-liner " +
				"that resolves the interpreter's own path and prints it. The program is operator-supplied but " +
				"the SCRIPT is not: no part of it is reachable by a caller, and it makes no request.",
		},
		`services/sandbox/sandbox.go:r.sandboxExec`: {
			why: "THE COMPUTE VERB'S GENERATED CODE, AND THIS IS THE ONE DECLARATION IN THIS MAP THAT RESTS ON " +
				"AN ENFORCED CONTROL RATHER THAN ON THE NATURE OF THE PROGRAM. It spawns the interpreter under " +
				"`sandbox-exec -f <profile>`, and services/sandbox builds that Seatbelt profile with " +
				"`(deny network*)`. This is `positively shown otherwise` in the finding's own words: gates/L1.2 " +
				"and gates/compute drive the denial BY ENFORCEMENT, and the prover re-proved it in the same " +
				"pass that measured 24SPILL-P14. If that denial is ever removed, this declaration is false and " +
				"the gate that would notice is L1.2's, not this one — recorded in CONTRACT.md §7.",
		},
	}
}

// declaredUnspawnedInterpreted: interpreted source files that TRIP the trigger and are reached by NO spawn
// site of any shipped command. They are outside the join, and the reason is written here because the whole
// point of the safe side is that nothing gets to be quietly outside it.
//
// RE-DERIVED BELOW: the file must still trip (or the entry is furniture), and it must appear in no seam
// closure and be named at no spawn site (or it is inside the join after all and the entry is FALSE).
func declaredUnspawnedInterpreted() map[string]string {
	return map[string]string{
		"scripts/run.sh": "THE OPERATOR'S LAUNCHER, WHICH SPAWNS THE APPLIANCE RATHER THAN BEING SPAWNED BY " +
			"IT. It is on the operator's side of the boot seam: `docs/00` §5's transmit row is about what the " +
			"APPLIANCE originates, and no shipped command spawns this file. **THE DIRECTION OF THE ARROW IS " +
			"THE WHOLE REASON, AND THE ARROW — AND ONLY THE ARROW — IS RE-DERIVED BELOW.** " +
			"[r55, 24SPILL-P16: WHAT STOOD HERE ALSO CLAIMED THAT THIS FILE'S CURLS ARE ADDRESSED TO THE " +
			"APPLIANCE'S OWN LOOPBACK ADDRESS. That clause was re-derived by NOTHING, it is a claim about a " +
			"URL STRING inside the unit whose newest gates exist because the string is not the destination, " +
			"and it is FALSE ON ITS FACE for run.sh:81 — which is addressed to ${ollama_root}, derived from " +
			"SC_OLLAMA_ENDPOINT, which H-r54-4 records as supporting an off-loopback value. The prover then " +
			"measured all three of this file's curls moving to a peer under an ambient CURL_HOME, carrying " +
			"the appliance's own bearer token. It is deleted rather than reworded: a declaration is not made " +
			"true by being rewritten, it is made unnecessary by being ASSERTED, and G-RH-i and G-RH-j now " +
			"assert it — G-RH-i executes this file and drives every curl invocation it contains, G-RH-j " +
			"drives its boot-time residency decision. This entry is now about the ARROW alone.]",
	}
}

// =============================================================================
// The discovery.
// =============================================================================

type spawnSite struct {
	key     string // <file>:<program expression>, the declaration key
	file    string
	line    int
	pkg     string
	program string
	args    string
}

func TestGRHg_EverySeamAShippedCommandSpawnsIsInsideTheCensus(t *testing.T) {
	root := repoRoot(t)

	// --- THE PERIMETER: the same one G-RH-a uses, for the same reason. ---------------------------------
	pkgs := linkedPackages(t, root)
	if len(pkgs) < 5 {
		t.Fatalf("G-RH-g INCONCLUSIVE: `go list -deps ./cmd/...` reported only %d in-module packages (%v).\n"+
			"FAIL-CLOSED: a short list would make an empty census look like a clean one.", len(pkgs), pkgs)
	}

	// --- DISCOVERY 1: THE JOIN. Every exec.Command / exec.CommandContext site in the linked set. --------
	var sites []spawnSite
	parsed := 0
	for _, p := range pkgs {
		dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "superconductor/")))
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("G-RH-g INCONCLUSIVE: linked package %q: %v", p, err)
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(strings.TrimPrefix(p, "superconductor/"), name))
			sites = append(sites, scanSpawns(t, filepath.Join(dir, name), rel, p)...)
			parsed++
		}
	}
	if parsed < 10 {
		t.Fatalf("G-RH-g INCONCLUSIVE: only %d product source files were parsed. The detector cannot have\n"+
			"run. FAIL-CLOSED.", parsed)
	}
	// A tree in which the shipped commands spawn NOTHING would make every arm below pass by construction.
	// The appliance shells out by design (`G2.2b`: the running Go process has no in-process corpus write
	// path), so zero sites is a detector failure, not a clean census.
	if len(sites) == 0 {
		t.Fatalf("G-RH-g INCONCLUSIVE: not one exec.Command site was found across %d linked packages and %d\n"+
			"files. This appliance shells out by design — `cmd/scd/provision_ingest.go` spawns the ingestion\n"+
			"program precisely so the daemon never gains an in-process corpus write path — so an empty join\n"+
			"means the scanner is broken, not that the product stopped spawning. FAIL-CLOSED.", len(pkgs), parsed)
	}

	// --- DISCOVERY 2: THE OTHER LANGUAGE, DIRECTLY. ---------------------------------------------------
	var interpreted, tripped []string
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", "node_modules", ".venv", "venv":
				return filepath.SkipDir
			}
			return nil
		}
		if !hasExt(p, interpretedExts) {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		r := filepath.ToSlash(rel)
		// gates/ is the EXAM, and it is excluded with its reason: this unit's own fixtures speak HTTP by
		// design — including the interpreter probe in `G-RH-f`'s clause 0, which exists precisely to make
		// an outbound request. An exam that censused itself would report its own instruments as findings.
		// `docs/03` freezes gates/ as the reviewer's; nothing under it is shipped or spawned by a command.
		if strings.HasPrefix(r, "gates/") {
			return nil
		}
		interpreted = append(interpreted, r)
		if len(trips(t, root, r)) > 0 {
			tripped = append(tripped, r)
		}
		return nil
	})
	if len(interpreted) < 5 {
		t.Fatalf("G-RH-g INCONCLUSIVE: only %d interpreted source file(s) were found outside gates/. The\n"+
			"repo ships an entire Python ingestion package; a walk that cannot see it has measured nothing.\n"+
			"FAIL-CLOSED.", len(interpreted))
	}
	sort.Strings(tripped)

	roster := spawnedSeamRoster()
	declared := declaredNonOutboundSeams()
	unspawned := declaredUnspawnedInterpreted()

	// closureOf maps every in-tree file inside any declared closure back to the seam that claims it.
	closureOwner := map[string]string{}
	for _, m := range []map[string]seamDecl{roster, declared} {
		for k, d := range m {
			for _, c := range d.closure {
				for _, f := range interpreted {
					if f == c || strings.HasPrefix(f, strings.TrimSuffix(c, "/")+"/") {
						closureOwner[f] = k
					}
				}
			}
		}
	}

	// --- THE MATRIX, PRINTED PASS OR FAIL (r43). ------------------------------------------------------
	var m strings.Builder
	fmt.Fprintf(&m, "  %d packages linked into ./cmd/... , %d files parsed, %d spawn site(s) found.\n",
		len(pkgs), parsed, len(sites))
	fmt.Fprintf(&m, "  THE JOIN — every exec.Command/exec.CommandContext site a shipped command links:\n")
	for _, s := range sites {
		verdict := "UNDECLARED — NOT ON THE SEAM ROSTER AND NOT DECLARED"
		if _, ok := roster[s.key]; ok {
			verdict = "on the seam roster (driven by G-RH-f)"
		} else if _, ok := declared[s.key]; ok {
			verdict = "declared not outbound-capable, re-derived below"
		}
		fmt.Fprintf(&m, "    %-46s %-22s %s\n        %s\n",
			fmt.Sprintf("%s:%d", s.file, s.line), s.program, verdict, truncate(s.args, 96))
	}
	fmt.Fprintf(&m, "  THE OTHER LANGUAGE — %d interpreted file(s) outside gates/, %d trip the outbound trigger:\n",
		len(interpreted), len(tripped))
	for _, f := range tripped {
		owner := closureOwner[f]
		switch {
		case owner != "":
			owner = "inside the closure of " + owner
		case unspawned[f] != "":
			owner = "declared reached by no spawn site"
		default:
			owner = "UNACCOUNTED FOR"
		}
		fmt.Fprintf(&m, "    %-34s %-38s %s\n", f, owner, strings.Join(trips(t, root, f), "; "))
	}
	t.Logf("G-RH-g CENSUS — the appliance's outbound surface where it crosses the language boundary\n%s", m.String())

	// --- DIRECTION 1: A SPAWN SITE NOBODY ACCOUNTED FOR. ----------------------------------------------
	var undeclared []string
	for _, s := range sites {
		_, r := roster[s.key]
		_, d := declared[s.key]
		if !r && !d {
			undeclared = append(undeclared, fmt.Sprintf("%s:%d — %s %s", s.file, s.line, s.program, truncate(s.args, 60)))
		}
	}
	if len(undeclared) > 0 {
		t.Errorf("G-RH-g FAILED (24SPILL-P14, the completeness half): A SHIPPED COMMAND SPAWNS SOMETHING AND\n"+
			"NOTHING IN THIS TREE SAYS WHETHER IT CAN TALK TO A HOST.\n\n%s\nUNACCOUNTED SPAWN SITE(S):\n  %s\n\n"+
			"THE SAFE SIDE IS THE RULE. A spawned seam is outbound-capable until something says otherwise,\n"+
			"because the alternative — asking whether THIS program looks like it makes requests — is the\n"+
			"fail-open shape `24SPILL-P12` already priced, and `24SPILL-P14` is what it costs when the\n"+
			"program is an interpreter. `go list` cannot follow this edge and neither can `go/ast`: it is the\n"+
			"one place in the tree where the Go half hands work to something a Go parser will never see.\n\n"+
			"THREE RESOLUTIONS, AND CHOOSING IS NOT THIS GATE'S BUSINESS: put the seam on the SEAM ROSTER and\n"+
			"let `G-RH-f` drive it; stop spawning it; or DECLARE it in `declaredNonOutboundSeams()` WITH ITS\n"+
			"REASON, which this gate re-derives every run and reds on the day it stops being true.",
			m.String(), strings.Join(undeclared, "\n  "))
	}

	// --- DIRECTION 2: A DECLARATION WHOSE SUBJECT IS GONE. --------------------------------------------
	//
	// `G-RH-a`'s stale-exemption arm, one layer over. An exemption that outlives its subject is inherited
	// by whatever takes the name next, and nothing would report that.
	present := map[string]bool{}
	for _, s := range sites {
		present[s.key] = true
	}
	var stale []string
	for k := range roster {
		if !present[k] {
			stale = append(stale, k+" — on the seam roster, but no shipped command spawns it any more")
		}
	}
	for k := range declared {
		if !present[k] {
			stale = append(stale, k+" — declared not outbound-capable, but no such spawn site exists")
		}
	}
	for f := range unspawned {
		if len(trips(t, root, f)) == 0 {
			stale = append(stale, f+" — declared unspawned-and-outbound-capable, but it no longer trips the trigger")
		}
	}
	sort.Strings(stale)
	if len(stale) > 0 {
		t.Errorf("G-RH-g FAILED (the stale-declaration direction): A DECLARATION NAMES A SEAM IT NO LONGER\n"+
			"DESCRIBES:\n  %s\n\n%s\n"+
			"A stale exemption is how a list becomes furniture. The declaration key is `<file>:<the program\n"+
			"expression as written>`, so it moves with a rename and dies with a deletion — deliberately, and\n"+
			"NOT keyed on a line number, which would rot on every edit and teach whoever repaired it to\n"+
			"re-point the key instead of re-deriving the claim (r51's law).",
			strings.Join(stale, "\n  "), m.String())
	}

	// --- DIRECTION 3: A DECLARATION THAT HAS STOPPED BEING TRUE. --------------------------------------
	//
	// THIS IS THE ARM THAT MAKES THE ESCAPE HATCH SAFE, and it is the only mechanical re-derivation
	// available across a language boundary: for a seam whose target is IN THIS REPO, read that target in
	// its own language and ask whether it can speak to a host.
	var falseDecl []string
	for k, d := range declared {
		if len(d.closure) == 0 {
			continue
		}
		if hits := tripsUnder(t, root, d.closure); len(hits) > 0 {
			falseDecl = append(falseDecl, fmt.Sprintf("%s\n      declared: %s\n      but its own source says: %s",
				k, d.why, strings.Join(hits, "; ")))
		}
	}
	sort.Strings(falseDecl)
	if len(falseDecl) > 0 {
		t.Errorf("G-RH-g FAILED (the declaration direction): A SEAM DECLARED UNABLE TO ORIGINATE AN OUTBOUND\n"+
			"REQUEST SHIPS SOURCE THAT SPEAKS HTTP.\n\n%s\n\n%s\n"+
			"The reason written beside the entry was true when it was written. It is re-derived here because\n"+
			"the whole `24SPILL` arc is the record of what happens when it is not — a sentence true of its\n"+
			"own file, never true of the product, re-read by three sweeps as though it were a measurement.\n"+
			"**A DECLARATION OF NON-OUTBOUNDNESS IS NOT AVAILABLE TO A SEAM THAT IMPORTS urllib.** Put it on\n"+
			"the seam roster instead, where a gate drives it.",
			strings.Join(falseDecl, "\n\n"), m.String())
	}

	// --- DIRECTION 4: A ROSTERED SEAM THE PRODUCT NO LONGER USES THAT WAY. ----------------------------
	//
	// `G-RH-a` direction 4, one layer over: `G-RH-f` is expensive and specific, and a green from it over a
	// seam that stopped speaking HTTP is a green being counted as evidence for something the product has
	// stopped doing.
	var vanished []string
	for k, d := range roster {
		if len(d.closure) == 0 {
			continue
		}
		if hits := tripsUnder(t, root, d.closure); len(hits) == 0 {
			vanished = append(vanished, k+" — its in-tree closure "+fmt.Sprint(d.closure)+
				" no longer contains anything outbound-capable")
		}
	}
	sort.Strings(vanished)
	if len(vanished) > 0 {
		t.Errorf("G-RH-g FAILED (the other direction): A SEAM ROSTER ENTRY NAMES A SEAM WHOSE SOURCE NO LONGER\n"+
			"SPEAKS HTTP:\n  %s\n\n%s\n"+
			"`G-RH-f` is still booting the daemon and driving this route, so it is green about something the\n"+
			"product has stopped doing — and its green is being counted as evidence. Either the trigger has\n"+
			"rotted against a reshaped seam (in which case THIS gate is the thing that is wrong, and\n"+
			"`docs/03` §4 requires a recorded reason), or the client is gone and the roster entry should go\n"+
			"with it. A rule that rejects everything passes \"rejects a gates/ diff\"; this is the half that\n"+
			"stops that.", strings.Join(vanished, "\n  "), m.String())
	}

	// --- DIRECTION 5: AN INTERPRETED FILE INSIDE NO SEAM AT ALL. --------------------------------------
	//
	// AND THIS IS THE ARM THAT CATCHES THE FOURTH CLIENT. Directions 1–4 are a census of the seams that
	// exist TODAY; a new `.py` added under an EXISTING seam changes no spawn site and would be invisible
	// to all of them. This arm applies the trigger in the other language directly, to every interpreted
	// file the repo ships, and requires each trip to belong to a seam somebody wrote down.
	var orphans []string
	for _, f := range tripped {
		if closureOwner[f] != "" || unspawned[f] != "" {
			continue
		}
		orphans = append(orphans, f+" — "+strings.Join(trips(t, root, f), "; "))
	}
	if len(orphans) > 0 {
		t.Errorf("G-RH-g FAILED (24SPILL-P14, the fourth-client direction): THIS REPO SHIPS AN INTERPRETED\n"+
			"SOURCE FILE THAT CAN SPEAK TO A HOST AND NO SEAM ACCOUNTS FOR IT:\n  %s\n\n%s\n"+
			"THIS IS THE ARM `G-RH-a` CANNOT HAVE. Its subject is chosen by `go list -deps ./cmd/...` and its\n"+
			"detector is `go/ast`; a file in another language is not absent from that matrix, it is not a\n"+
			"candidate for it. `24SPILL-P14` is what that cost once already — a THIRD outbound HTTP client,\n"+
			"shipping, reached by a shipped command, POSTing the mission corpus verbatim to a host chosen by\n"+
			"an environment variable nothing pinned, while the census reported a clean two-client product.\n\n"+
			"TWO RESOLUTIONS: name the seam that runs it (put the file inside a declared closure — a roster\n"+
			"entry if the seam is spawned, so `G-RH-f` drives it), or declare in\n"+
			"`declaredUnspawnedInterpreted()` that no shipped command reaches it, WITH THE REASON, which this\n"+
			"gate re-derives on every run.", strings.Join(orphans, "\n  "), m.String())
	}

	// --- DIRECTION 6: AN "UNSPAWNED" FILE THAT IS IN FACT SPAWNED. ------------------------------------
	//
	// The escape hatch of direction 5, kept honest the same way direction 3 keeps direction 1's honest. If
	// a file declared to be reached by no shipped command turns up inside a seam's closure, the arrow has
	// reversed and the reason written beside it is about a different repo.
	var reversed []string
	for f, why := range unspawned {
		if owner := closureOwner[f]; owner != "" {
			reversed = append(reversed, fmt.Sprintf("%s\n      declared: %s\n      but it is inside the closure of the spawn site %s", f, why, owner))
		}
	}
	sort.Strings(reversed)
	if len(reversed) > 0 {
		t.Errorf("G-RH-g FAILED (the reversed-arrow direction): A FILE DECLARED TO BE REACHED BY NO SHIPPED\n"+
			"COMMAND IS INSIDE A SEAM A SHIPPED COMMAND SPAWNS.\n\n%s\n\n%s\n"+
			"The reason those entries carry is always about DIRECTION — the operator's launcher spawns the\n"+
			"appliance, not the other way round. If the direction has reversed, the file is inside the join\n"+
			"and needs a seam roster entry, not an exemption.", strings.Join(reversed, "\n\n"), m.String())
	}
}

// scanSpawns finds every exec.Command / exec.CommandContext call in one product file. The `exec` identifier
// is resolved against the FILE'S OWN IMPORTS — so a local variable named `exec`, or a different package
// aliased to it, cannot produce a phantom site, and `os/exec` imported under an alias is still found. This
// is `G-RH-a`'s scanFile technique pointed at the JOIN instead of at the client surface.
func scanSpawns(t *testing.T, path, rel, pkg string) []spawnSite {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("G-RH-g INCONCLUSIVE: %q is a source file of a linked package and does not parse: %v.\n"+
			"A census that skips what it cannot read reports success over the thing it could not see.", rel, err)
	}
	local := ""
	for _, im := range f.Imports {
		if im.Path != nil && strings.Trim(im.Path.Value, `"`) == "os/exec" {
			local = "exec"
			if im.Name != nil {
				local = im.Name.Name
			}
		}
	}
	if local == "" || local == "_" {
		return nil
	}

	render := func(n ast.Node) string {
		var b strings.Builder
		if err := printer.Fprint(&b, fset, n); err != nil {
			return "?"
		}
		return b.String()
	}

	var out []spawnSite
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel == nil {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != local || id.Obj != nil {
			return true
		}
		var progIdx int
		switch sel.Sel.Name {
		case "Command":
			progIdx = 0
		case "CommandContext":
			progIdx = 1
		default:
			return true
		}
		if len(call.Args) <= progIdx {
			return true
		}
		prog := render(call.Args[progIdx])
		var args []string
		for _, a := range call.Args[progIdx+1:] {
			args = append(args, render(a))
		}
		out = append(out, spawnSite{
			key:     rel + ":" + prog,
			file:    rel,
			line:    fset.Position(call.Pos()).Line,
			pkg:     pkg,
			program: prog,
			args:    strings.Join(args, ", "),
		})
		return true
	})
	return out
}

//go:build gate

// G-LIN-c / G-LIN-d (CONTRACT.md §3, §4) — the exemptions are exact path shapes, and every file type that can
// bind a model is either walked or DISCLOSED.
package lineagecensus

import (
	"regexp"
	"strings"
	"testing"
)

const boundShell = "#!/bin/sh\nollama pull qwen2.5:7b\n"

// G-LIN-c — the prune is not name-keyed at any depth. The exempt half is asserted too: a rule that exempts
// nothing would pass every "must red" row below.
func TestGLin_c_ExemptionsAreExactPathShapes(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)

	exempt := []string{
		"gates/fx/hostile.sh",
		"gates/deep/er/hostile.sh",
		"ops/24RETR-P21-evidence/probe.sh",
		"ops/x-evidence/sub/deep/probe.sh",
		"vendor/pkg/p.sh",
		"build/out/p.sh",
		"node_modules/pkg/p.sh",
		"archive/old/p.sh",
		".wip-parked/w/p.sh",
	}
	for _, rel := range exempt {
		rel := rel
		t.Run("exempt_"+sane(rel), func(t *testing.T) {
			wantClean(t, probe(t, root, rel, boundShell), "the exempt zone "+rel)
		})
	}

	// Each of these is a looser reading of an exemption above. A bound line here must red.
	notExempt := []string{
		"services/gates/p.sh",       // a `gates` directory anywhere
		"cmd/gates/deep/p.sh",       // ... at any depth
		"services/x-evidence/p.sh",  // `*-evidence` outside ops/
		"x-evidence/p.sh",           // `*-evidence` at the root
		"ops/some-note/p.sh",        // ops/, but not an evidence dir
		"ops/p.sh",                  // a bare file under ops/
		"ops/a/b-evidence/p.sh",     // evidence dir at the THIRD segment
		"ops/x-evidence-old/p.sh",   // suffix is not `-evidence`
		"ops/evidence/p.sh",         // no hyphen
		"services/vendor/p.sh",      // nested vendor
		"core/build/p.sh",           // nested build
		"core/archive/p.sh",         // nested archive
		"app/node_modules/pkg/p.sh", // nested node_modules
		"pkg/.wip-parked/p.sh",      // nested .wip-parked
		"gates-old/p.sh",            // a look-alike of `gates`
		"mygates/p.sh",              // ... and another
	}
	for _, rel := range notExempt {
		rel := rel
		t.Run("not_exempt_"+sane(rel), func(t *testing.T) {
			wantCaught(t, probe(t, root, rel, boundShell), rel)
		})
	}
}

// The exemptions are PRINTED (lineage.sh's own rule: an exemption nobody sees becomes permanent). Kept as a
// regression on the surface CONTRACT.md §0 freezes.
func TestGLin_c_ExemptionsArePrinted(t *testing.T) {
	root := newBase(t)
	r := census(t, root, nil)
	m := regexp.MustCompile(`(?m)^LINEAGE: exempt:.*$`).FindString(r.out)
	if m == "" || !strings.Contains(m, "gates/") || !strings.Contains(m, "ops/*-evidence/") {
		t.Fatalf("no `LINEAGE: exempt:` line naming `gates/` and `ops/*-evidence/`:\n%s", r.out)
	}
}

type ftype struct {
	token string // how a `LINEAGE: not walked:` line may name the type
	rel   string
	body  string
}

var bindingTypes = []ftype{
	{".swift", "app/Config.swift", "let model = \"qwen2.5:7b\"\n"},
	{"justfile", "justfile", "pull:\n\tollama pull qwen2.5:7b\n"},
	{".plist", "packaging/models.plist", "<dict>\n  <key>model</key>\n  <string>qwen2.5:7b</string>\n</dict>\n"},
	{".yaml", "provisioning/models.yaml", "models:\n  - ollama_tag: qwen2.5:7b\n"},
	{".yml", "provisioning/models.yml", "models:\n  - ollama_tag: qwen2.5:7b\n"},
	{".toml", "provisioning/models.toml", "[reason]\nmodel = \"qwen2.5:7b\"\n"},
	{".jsonl", "eval/results.jsonl", "{\"model\": \"qwen2.5:7b\", \"n\": 1}\n"},
	{"Modelfile", "provisioning/Modelfile", "FROM qwen2.5:7b\nPARAMETER temperature 0\n"},
	{"Makefile", "Makefile", "pull:\n\tollama pull qwen2.5:7b\n"},
	{".env", "provisioning/.env", "OLLAMA_MODEL=qwen2.5:7b\n"},
	{".txt", "provisioning/models.txt", "qwen2.5:7b\n"},
}

var notWalkedRe = regexp.MustCompile(`(?m)^LINEAGE: not walked:.*$`)

// G-LIN-d — walked (caught, naming the file) OR disclosed (named in a `LINEAGE: not walked:` line). The
// forbidden state is the silent third one: a bound line in a type the census neither opens nor mentions.
func TestGLin_d_EveryBindingTypeIsWalkedOrDisclosed(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	for _, ft := range bindingTypes {
		ft := ft
		t.Run(sane(ft.rel), func(t *testing.T) {
			r := probe(t, root, ft.rel, ft.body)
			if r.code == 1 && hasBound(r.out, ft.rel) {
				return // walked and judged
			}
			if r.code == 0 || r.code == 1 {
				line := notWalkedRe.FindString(r.out)
				if line != "" && strings.Contains(line, ft.token) {
					return // disclosed
				}
			}
			t.Errorf("SILENT: a bound line in %s (exit %d) is neither reported nor is %q named in a `LINEAGE: not walked:` line:\n%s",
				ft.rel, r.code, ft.token, r.out)
		})
	}
}

// Comments in the types the census DOES walk are not bindings (the same free-mention rule as G-LIN-b). For a
// type it discloses instead, this is trivially green — which is fine: the type is not being judged.
func TestGLin_d_CommentsInEveryBindingTypeAreNotBindings(t *testing.T) {
	root := newBase(t)
	baseClean(t, root)
	comments := []struct{ rel, body string }{
		{"app/Note.swift", "// excluded on purpose: qwen\nlet x = 1\n"},
		{"provisioning/note.yaml", "# excluded on purpose: qwen\nk: v\n"},
		{"provisioning/note.toml", "# excluded on purpose: qwen\nk = \"v\"\n"},
		{"packaging/note.plist", "<!-- excluded on purpose: qwen -->\n<dict></dict>\n"},
		{"justfile", "# excluded on purpose: qwen\nbuild:\n\techo ok\n"},
		{"provisioning/Modelfile", "# excluded on purpose: qwen\nFROM olmo3:7b\n"},
		{"Makefile", "# excluded on purpose: qwen\nall:\n\techo ok\n"},
		{"provisioning/.env", "# excluded on purpose: qwen\nX=1\n"},
	}
	for _, c := range comments {
		c := c
		t.Run(sane(c.rel), func(t *testing.T) {
			wantClean(t, probe(t, root, c.rel, c.body), "a comment in "+c.rel)
		})
	}
}

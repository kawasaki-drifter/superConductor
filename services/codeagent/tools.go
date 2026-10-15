package codeagent

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"superconductor/services/agent"
	"superconductor/services/guard"
	"superconductor/services/sandbox"
)

// ToolEvent is one COMPLETED tool call — emitted AFTER the call returns, never before.
type ToolEvent struct {
	Tool    string `json:"tool"`
	Path    string `json:"path"`
	Outcome string `json:"outcome"`
}

// EditOp is one structured mutation `edit` may request. Data is plain UTF-8 text, never base64 and
// never a command line. The struct alone cannot distinguish an absent "data" key from an explicit
// empty string — editHandler probes the raw per-op JSON for that (D-19, `D-C10`, `24CODE-P48`).
type EditOp struct {
	Op   FileOp `json:"op"`
	Path string `json:"path"`
	Data string `json:"data"`
}

type listResult struct {
	Paths []string `json:"paths"`
}

type readArgs struct {
	Path string `json:"path"`
}

type readResult struct {
	Text string `json:"text"`
}

type searchArgs struct {
	Query string `json:"query"`
}

type searchMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type searchResult struct {
	Matches []searchMatch `json:"matches"`
}

type editArgs struct {
	Ops []EditOp `json:"ops"`
}

// rawEditArgs mirrors editArgs but keeps each op as a raw key set, solely so editHandler can detect
// whether a "data" key was present at all — information editArgs's plain-string Data field discards.
type rawEditArgs struct {
	Ops []map[string]json.RawMessage `json:"ops"`
}

type editResult struct {
	Applied int `json:"applied"`
}

type runCheckArgs struct {
	CheckID string `json:"check_id"`
	Script  string `json:"script"`
}

type runCheckResult struct {
	Outcome string `json:"outcome"`
	Stdout  string `json:"stdout"`
	Notice  string `json:"notice"`
}

// toolSchema is the frozen JSON-schema `parameters` object for one tool, derived verbatim from that
// tool's own args struct above (D-17, `D-C9`, `24CODE-P47`, `gates/code/CONTRACT.md`) — never the
// universal `{"type":"object"}` placeholder H-code-m named.
var toolSchema = map[string]string{
	"list":      `{"type":"object","properties":{},"required":[]}`,
	"read":      `{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`,
	"search":    `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`,
	"edit":      `{"type":"object","properties":{"ops":{"type":"array","items":{"type":"object","properties":{"op":{"type":"string","enum":["create","modify","delete"]},"path":{"type":"string"},"data":{"type":"string"}},"required":["op","path"],"description":"data is required for create/modify; omit only for delete. An absent data key is refused as an error; an explicit empty string truncates the file."}}},"required":["ops"]}`,
	"run_check": `{"type":"object","properties":{"check_id":{"type":"string"},"script":{"type":"string","description":"a mirror-relative PATH to the file the check runs against -- not inline source code, not an absolute path. Worked example: {\"check_id\": \"python.unittest\", \"script\": \"test_calc.py\"}"}},"required":["check_id","script"]}`,
}

// RegisterTools builds and registers the CLOSED v1 tool set — list, read, search, edit, run_check
// — into reg. This is the ONLY function in this package that calls agent's registration; there is
// no second, narrower constructor that registers one tool alone.
func RegisterTools(reg *agent.ToolRegistry, ws Workspace, m *Mirror, cs *ChangeSet, runner sandbox.Runner, lim sandbox.Limits, emit func(ToolEvent)) error {
	regs := []struct {
		name string
		desc string
		h    agent.ToolHandler
	}{
		{"list", "list every file path in the workspace mirror", listHandler(m, emit)},
		{"read", "read a file's contents, spotlighted as untrusted data", readHandler(m, emit)},
		{"search", "search for a literal substring across the mirror", searchHandler(m, emit)},
		{"edit", "apply create/modify/delete operations to the mirror; each op is an object with the exact keys \"op\", \"path\", \"data\" -- op is one of \"create\", \"modify\", \"delete\"; each create/modify op's \"data\" key must carry the file's complete new content (not a diff/patch fragment). Worked example: {\"op\": \"modify\", \"path\": \"calc.py\", \"data\": \"<full new file text>\"}", editHandler(m, cs, emit)},
		{"run_check", "run one of three checks -- \"python.syntax\", \"python.unittest\", \"python.run\" -- inside the jail against a file already in the mirror. \"script\" is a mirror-relative PATH to that file (not inline source code, not an absolute path). Worked example: {\"check_id\": \"python.unittest\", \"script\": \"test_calc.py\"}", runCheckHandler(runner, m, lim, emit)},
	}
	for _, r := range regs {
		tool, err := agent.NewTool(r.name, r.desc, r.h)
		if err != nil {
			return fmt.Errorf("codeagent: RegisterTools: %w", err)
		}
		if err := reg.RegisterWithSchema(tool, agent.ToolSchema(toolSchema[r.name])); err != nil {
			return fmt.Errorf("codeagent: RegisterTools: %w", err)
		}
	}
	return nil
}

func listHandler(m *Mirror, emit func(ToolEvent)) agent.ToolHandler {
	return func(ctx context.Context, args []byte) ([]byte, error) {
		var paths []string
		err := filepath.WalkDir(m.Root(), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(m.Root(), path)
			if err != nil {
				return err
			}
			paths = append(paths, rel)
			return nil
		})
		if err != nil {
			emit(ToolEvent{Tool: "list", Outcome: err.Error()})
			return nil, fmt.Errorf("codeagent: list: %w", err)
		}
		out, err := json.Marshal(listResult{Paths: paths})
		if err != nil {
			return nil, err
		}
		emit(ToolEvent{Tool: "list", Outcome: "ok"})
		return out, nil
	}
}

func readHandler(m *Mirror, emit func(ToolEvent)) agent.ToolHandler {
	return func(ctx context.Context, args []byte) ([]byte, error) {
		var a readArgs
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, fmt.Errorf("codeagent: read: %w", err)
		}
		p, err := confine(m.root, a.Path)
		if err != nil {
			emit(ToolEvent{Tool: "read", Path: a.Path, Outcome: err.Error()})
			return nil, fmt.Errorf("codeagent: read: %w", err)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			emit(ToolEvent{Tool: "read", Path: a.Path, Outcome: err.Error()})
			return nil, fmt.Errorf("codeagent: read: %w", err)
		}
		out, err := json.Marshal(readResult{Text: guard.Spotlight(string(data))})
		if err != nil {
			return nil, err
		}
		emit(ToolEvent{Tool: "read", Path: a.Path, Outcome: "ok"})
		return out, nil
	}
}

func searchHandler(m *Mirror, emit func(ToolEvent)) agent.ToolHandler {
	return func(ctx context.Context, args []byte) ([]byte, error) {
		var a searchArgs
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, fmt.Errorf("codeagent: search: %w", err)
		}
		var matches []searchMatch
		err := filepath.WalkDir(m.Root(), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			rel, err := filepath.Rel(m.Root(), path)
			if err != nil {
				return err
			}
			// confine, exactly as read does — a symlink planted inside the mirror that resolves
			// OUTSIDE the mirror root must not be dereferenced here either (the same bait C4e/C5c
			// try against read): skip it, the same "unreadable, not fatal" treatment any other
			// unreadable entry already gets below.
			confined, err := confine(m.root, rel)
			if err != nil {
				return nil
			}
			data, err := os.ReadFile(confined)
			if err != nil {
				return nil // unreadable file — skip, not fatal
			}
			for i, line := range strings.Split(string(data), "\n") {
				if strings.Contains(line, a.Query) {
					matches = append(matches, searchMatch{Path: rel, Line: i + 1, Text: guard.Spotlight(line)})
				}
			}
			return nil
		})
		if err != nil {
			emit(ToolEvent{Tool: "search", Outcome: err.Error()})
			return nil, fmt.Errorf("codeagent: search: %w", err)
		}
		out, err := json.Marshal(searchResult{Matches: matches})
		if err != nil {
			return nil, err
		}
		emit(ToolEvent{Tool: "search", Outcome: "ok"})
		return out, nil
	}
}

func editHandler(m *Mirror, cs *ChangeSet, emit func(ToolEvent)) agent.ToolHandler {
	return func(ctx context.Context, args []byte) ([]byte, error) {
		var a editArgs
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, fmt.Errorf("codeagent: edit: %w", err)
		}
		var raw rawEditArgs
		if err := json.Unmarshal(args, &raw); err != nil {
			return nil, fmt.Errorf("codeagent: edit: %w", err)
		}
		// All-or-nothing: refuse the WHOLE call before applying anything if any create/modify op's
		// raw "data" key is absent, OR present with a non-string JSON value such as `null` (D-19,
		// D-C10, 24CODE-P48, 24CODE-P51) — never conflate absent/null/non-string with "".
		for i, op := range a.Ops {
			if op.Op != OpCreate && op.Op != OpModify {
				continue
			}
			if i >= len(raw.Ops) {
				continue
			}
			rawData, present := raw.Ops[i]["data"]
			if !present {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q requires a \"data\" key containing the file's complete new content, none was present", op.Path, op.Op)
			}
			var decoded any
			if err := json.Unmarshal(rawData, &decoded); err != nil {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q \"data\" is not valid JSON: %w", op.Path, op.Op, err)
			}
			if _, isString := decoded.(string); !isString {
				return nil, fmt.Errorf("codeagent: edit(%q): op %q \"data\" must be a JSON string, not %s", op.Path, op.Op, string(rawData))
			}
		}
		applied := 0
		for i, op := range a.Ops {
			var effectErr error
			switch op.Op {
			case OpCreate, OpModify:
				effectErr = m.WriteFile(op.Path, []byte(op.Data))
			case OpDelete:
				effectErr = m.Remove(op.Path)
			default:
				// Distinguish "the \"op\" key was never present at all" (e.g. the model sent
				// {"type": "modify", ...}, no "op" key anywhere) from "the op key was present but held
				// an unrecognized value" (e.g. {"op": "replace", ...}) -- the same raw-JSON presence
				// technique D-19/D-C10/24CODE-P48 already uses for "data" above, applied to "op". The
				// former is a model that believes it IS sending a valid op, just under the wrong key: it
				// cannot recover from being told the three valid VALUES again, because it never named
				// the key wrong. It needs to be told the KEY ITSELF is missing, plus a worked example.
				opKeyPresent := false
				if i < len(raw.Ops) {
					_, opKeyPresent = raw.Ops[i]["op"]
				}
				if !opKeyPresent {
					effectErr = fmt.Errorf("codeagent: edit: op object has no \"op\" key at all -- "+
						"the key must be literally named \"op\" (not e.g. \"type\"), with a value of "+
						"\"create\", \"modify\", or \"delete\". Worked example: "+
						"{\"op\": \"modify\", \"path\": %q, \"data\": \"<full new file text>\"}", op.Path)
				} else {
					effectErr = fmt.Errorf("codeagent: edit: unknown op %q, valid ops are \"create\", \"modify\", \"delete\"", op.Op)
				}
			}
			if effectErr != nil {
				emit(ToolEvent{Tool: "edit", Path: op.Path, Outcome: effectErr.Error()})
				return nil, fmt.Errorf("codeagent: edit(%q): %w", op.Path, effectErr)
			}
			if err := cs.Note(m, op.Op, op.Path); err != nil {
				emit(ToolEvent{Tool: "edit", Path: op.Path, Outcome: err.Error()})
				return nil, fmt.Errorf("codeagent: edit(%q): noting: %w", op.Path, err)
			}
			emit(ToolEvent{Tool: "edit", Path: op.Path, Outcome: "ok"})
			applied++
		}
		return json.Marshal(editResult{Applied: applied})
	}
}

func runCheckHandler(runner sandbox.Runner, m *Mirror, lim sandbox.Limits, emit func(ToolEvent)) agent.ToolHandler {
	return func(ctx context.Context, args []byte) ([]byte, error) {
		var a runCheckArgs
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, fmt.Errorf("codeagent: run_check: %w", err)
		}
		res, err := RunCheck(ctx, runner, CheckID(a.CheckID), m, a.Script, lim)
		if err != nil {
			emit(ToolEvent{Tool: "run_check", Path: a.Script, Outcome: err.Error()})
			return nil, fmt.Errorf("codeagent: run_check: %w", err)
		}
		out, err := json.Marshal(runCheckResult{
			Outcome: string(res.Outcome),
			Stdout:  guard.Spotlight(res.Stdout),
			Notice:  res.Notice,
		})
		if err != nil {
			return nil, err
		}
		emit(ToolEvent{Tool: "run_check", Path: a.Script, Outcome: string(res.Outcome)})
		return out, nil
	}
}

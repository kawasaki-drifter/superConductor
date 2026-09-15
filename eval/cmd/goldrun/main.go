// Command goldrun is the P1 harness end-to-end runner (24RETR-P3, docs/reviews/26AUG-RET-CONSOLIDATED-
// handoff.md §2/§6): it drives the real gold question set through the SERVED /v1/ask path — never an
// internal shortcut — and scores the result with eval.FalseRefused, the primary refusal metric adopted
// 2026-08-28. It is a dev/QA tool, not part of the shipped product: it belongs beside the eval package it
// exercises, not in cmd/ with the shipped binaries.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"superconductor/eval"
)

// wireClaim/wireAnswer mirror cmd/scd/verbs.go's wire shapes just enough to parse the served response —
// duplicated rather than imported, because cmd/scd is package main and exports nothing this tool could
// import; the wire JSON contract (docs/07 §4) is the actual interface, not the Go type.
//
// wireCitation mirrors Phase B / B2's citation OBJECT shape (ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md):
// `citations` on the wire changed from `[string]` to `[{chunk_id, doc_id, section, section_grade,
// store}]`. MEASURED, not merely reasoned about: the pre-fix version of this file (bare `[]string`)
// silently failed `json.Unmarshal` on any claim carrying a real citation — `encoding/json` returns an
// UnmarshalTypeError decoding a JSON object into a Go `string` slice element, which parseResult below
// turns into an empty `eval.ServedAnswer{}` (Class="", AnswerText="", Citations=nil) for that question.
// 25 of 55 sample-w3-55 answers hit this on the first post-B2 paired run, each one indistinguishable from
// a genuine false-refusal to the scorer — a McNemar comparison run against that broken decode reported 13
// "regressed" questions, all sharing the exact same-second-zero-value signature, none of them a real
// product change. goldrun is a dev/QA tool (see the file doc above), not `gates/` — this is this session's
// own file to fix, and the fix is checked against a live server's real event, not merely against the
// change in cmd/scd/verbs.go: see ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md's smoke test.
type wireCitation struct {
	ChunkID string `json:"chunk_id"`
}

type wireClaim struct {
	Text      string         `json:"text"`
	Citations []wireCitation `json:"citations"`
	Class     string         `json:"class"`
}

type wireAnswer struct {
	Kind   string      `json:"kind"`
	Class  string      `json:"class"`
	Claims []wireClaim `json:"claims"`
}

// resultRow pairs one gold question with what the served path returned for it.
type resultRow struct {
	q       eval.GoldQuestion
	a       eval.ServedAnswer
	elapsed time.Duration
	// funnelLog is the raw target.log lines written between issuing this question and receiving its
	// answer (26AUG-RET sampled-read measurement, item 3) — read by byte offset around the request, not
	// parsed here, so a change to the log line's shape can't break the harness silently.
	funnelLog string
}

func main() {
	questionsPath := flag.String("questions", "eval/goldset/questions.json", "path to the gold question set (JSON array of eval.GoldQuestion)")
	runDir := flag.String("rundir", "", "the appliance's run dir (default: ~/Library/Application Support/superConductor/run)")
	outPath := flag.String("out", "", "optional path to write per-question results as JSON")
	timeout := flag.Duration("timeout", 60*time.Second, "per-question HTTP timeout")
	flag.Parse()

	questions, err := loadQuestions(*questionsPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "goldrun: loading questions:", err)
		os.Exit(1)
	}
	if len(questions) == 0 {
		fmt.Fprintln(os.Stderr, "goldrun: empty question set is no evidence — refusing to report anything")
		os.Exit(1)
	}

	addr, token, err := readRunDir(*runDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "goldrun: reading run dir:", err)
		os.Exit(1)
	}
	targetLogPath := *runDir
	if targetLogPath == "" {
		if home, herr := os.UserHomeDir(); herr == nil {
			targetLogPath = filepath.Join(home, "Library", "Application Support", "superConductor", "run")
		}
	}
	targetLogPath = filepath.Join(targetLogPath, "target.log")

	client := &http.Client{Timeout: *timeout}
	served := make(map[string]eval.ServedAnswer, len(questions))
	var rows []resultRow

	for i, q := range questions {
		offsetBefore := fileSize(targetLogPath)
		start := time.Now()
		a, err := ask(client, addr, token, q.ID, q.Query)
		elapsed := time.Since(start)
		funnelLog := readFrom(targetLogPath, offsetBefore)
		if err != nil {
			fmt.Fprintf(os.Stderr, "goldrun: [%d/%d] %s: request failed: %v\n", i+1, len(questions), q.ID, err)
			a = eval.ServedAnswer{QuestionID: q.ID} // absent — FalseRefusalRateGold counts this as refused
		}
		served[q.ID] = a
		rows = append(rows, resultRow{q, a, elapsed, funnelLog})
		verdict := "OK"
		if q.ExpectsRefusal {
			if eval.FalseAnswered(q, a) {
				verdict = "FALSE-ANSWERED"
			}
		} else if eval.FalseRefused(q, a) {
			verdict = "FALSE-REFUSED"
		}
		fmt.Printf("[%d/%d] %-28s %-14s class=%-11s %-14s %s\n", i+1, len(questions), q.ID, q.Category, a.Class, elapsed.Round(time.Millisecond), verdict)
	}

	// FalseRefused/FalseRefusalRateGold are defined over gold-ANSWERABLE questions only; negative
	// controls (ExpectsRefusal) are split out and scored by FalseAnswered instead (24RETR-P4 sizing pass,
	// 2026-08-31 — "measured-must-be-true outranks answer rate": a fix that trades one for the other must
	// be visible, so the two metrics are reported separately, never blended into one rate).
	positives := eval.PositiveOnly(questions)
	negatives := eval.NegativeOnly(questions)

	rate := eval.FalseRefusalRateGold(positives, served)
	breakdown := eval.FalseRefusalBreakdown(positives, served)
	fmt.Println()
	fmt.Printf("false-refusal rate (gold, primary metric): %.1f%% (%d gold-answerable questions)\n", rate*100, len(positives))
	cats := make([]string, 0, len(breakdown))
	for c := range breakdown {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	for _, c := range cats {
		fmt.Printf("  %-16s %.1f%%\n", c, breakdown[c]*100)
	}

	if len(negatives) > 0 {
		faRate := eval.FalseAnsweredRate(negatives, served)
		faBreakdown := eval.FalseAnsweredBreakdown(negatives, served)
		fmt.Println()
		fmt.Printf("false-answered rate (negative controls): %.1f%% (%d questions)\n", faRate*100, len(negatives))
		faCats := make([]string, 0, len(faBreakdown))
		for c := range faBreakdown {
			faCats = append(faCats, c)
		}
		sort.Strings(faCats)
		for _, c := range faCats {
			fmt.Printf("  %-16s %.1f%%\n", c, faBreakdown[c]*100)
		}
	}

	// Supplementary check, per eval/refusal.go's demotion: report where LooksLikeRefusal and FalseRefused
	// disagree, since that gap IS the finding 24RETR-P3 measured — it should stay visible, not just fixed.
	// Gold-answerable questions only (FalseRefused is undefined over negative controls).
	disagree := 0
	for _, r := range rows {
		if r.q.ExpectsRefusal {
			continue
		}
		fr := eval.FalseRefused(r.q, r.a)
		llr := eval.LooksLikeRefusal(r.a.AnswerText)
		if fr != llr {
			disagree++
		}
	}
	fmt.Printf("\nLooksLikeRefusal disagrees with FalseRefused on %d of %d gold-answerable questions (supplementary check; "+
		"see eval/refusal.go's demotion note for why this gap is expected, not a bug)\n", disagree, len(positives))

	if *outPath != "" {
		if err := writeResults(*outPath, rows); err != nil {
			fmt.Fprintln(os.Stderr, "goldrun: writing results:", err)
			os.Exit(1)
		}
	}
}

func loadQuestions(path string) ([]eval.GoldQuestion, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var qs []eval.GoldQuestion
	if err := json.Unmarshal(b, &qs); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return qs, nil
}

// readRunDir reads the served appliance's address and bearer token exactly as the app itself writes
// them (cmd/scd/main.go's run dir) — this tool talks to the SAME served path an operator would, never a
// direct store open, matching the review's "run end-to-end through the served /v1/ask path".
func readRunDir(dir string) (addr, token string, err error) {
	if dir == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", "", herr
		}
		dir = filepath.Join(home, "Library", "Application Support", "superConductor", "run")
	}
	addrB, err := os.ReadFile(filepath.Join(dir, "address"))
	if err != nil {
		return "", "", fmt.Errorf("address: %w", err)
	}
	tokenB, err := os.ReadFile(filepath.Join(dir, "token"))
	if err != nil {
		return "", "", fmt.Errorf("token: %w", err)
	}
	return strings.TrimSpace(string(addrB)), strings.TrimSpace(string(tokenB)), nil
}

// ask drives one question through the served /v1/ask SSE path and returns the final `result` event,
// mapped to eval.ServedAnswer.
func ask(client *http.Client, addr, token, questionID, question string) (eval.ServedAnswer, error) {
	body, _ := json.Marshal(map[string]string{"question": question})
	req, err := http.NewRequest(http.MethodPost, addr+"/v1/ask", strings.NewReader(string(body)))
	if err != nil {
		return eval.ServedAnswer{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return eval.ServedAnswer{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return eval.ServedAnswer{}, fmt.Errorf("status %d", resp.StatusCode)
	}

	var lastEvent, lastData string
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			lastEvent = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			lastData = strings.TrimPrefix(line, "data: ")
			if lastEvent == "result" {
				var wa wireAnswer
				if err := json.Unmarshal([]byte(lastData), &wa); err != nil {
					return eval.ServedAnswer{}, fmt.Errorf("parsing result event: %w", err)
				}
				return toServedAnswer(questionID, wa), nil
			}
		}
	}
	if err := sc.Err(); err != nil {
		return eval.ServedAnswer{}, err
	}
	return eval.ServedAnswer{}, fmt.Errorf("stream ended with no result event (last event: %q)", lastEvent)
}

func toServedAnswer(questionID string, wa wireAnswer) eval.ServedAnswer {
	var texts []string
	citeSet := map[string]bool{}
	var cites []string
	for _, c := range wa.Claims {
		texts = append(texts, c.Text)
		for _, cite := range c.Citations {
			if !citeSet[cite.ChunkID] {
				citeSet[cite.ChunkID] = true
				cites = append(cites, cite.ChunkID)
			}
		}
	}
	return eval.ServedAnswer{
		QuestionID: questionID,
		Class:      wa.Class,
		AnswerText: strings.Join(texts, " "),
		Citations:  cites,
	}
}

// fileSize returns the current size of path, or 0 if it can't be stat'd — a missing/unreadable
// target.log degrades this instrumentation to "no funnel-log window captured", never a harness abort.
func fileSize(path string) int64 {
	fi, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return fi.Size()
}

// readFrom reads target.log from byte offset to its current end — the lines scd wrote while this one
// question was in flight. Read-only, additive: it observes what the funnel already logged and never
// touches the funnel's own behaviour (26AUG-RET sampled-read measurement, item 3).
func readFrom(path string, offset int64) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if _, err := f.Seek(offset, 0); err != nil {
		return ""
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return ""
	}
	return string(b)
}

func writeResults(path string, rows []resultRow) error {
	type outRow struct {
		Question  eval.GoldQuestion `json:"question"`
		Served    eval.ServedAnswer `json:"served"`
		Refused   bool              `json:"false_refused"`
		ElapsedMS int64             `json:"elapsed_ms"`
		FunnelLog string            `json:"funnel_log"`
	}
	out := make([]outRow, len(rows))
	for i, r := range rows {
		out[i] = outRow{
			Question:  r.q,
			Served:    r.a,
			Refused:   eval.FalseRefused(r.q, r.a),
			ElapsedMS: r.elapsed.Milliseconds(),
			FunnelLog: r.funnelLog,
		}
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

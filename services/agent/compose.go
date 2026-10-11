package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const debugCompose = true

func statementsDebug(s []ComposeStatement) string {
	var b strings.Builder
	for _, st := range s {
		b.WriteString(fmt.Sprintf("[%d]=%q(%v) ", st.Number, st.Text, st.Citations))
	}
	return b.String()
}
func intsDebug(n []int) string       { return fmt.Sprint(n) }
func stringsDebug(s []string) string { return fmt.Sprint(s) }
func errString(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}

// COMPOSE — L3.8 X10 MECHANISM (docs/design/L3.8-explainer.md, "X10 MECHANISM", `24L38-P2`). After
// grounding has settled the claims, ONE further call to the loadout's generator turns the measured
// claims into connected prose; every composed sentence is put to the SAME per-citation veto
// (backing.backs) before it is allowed to replace the claims it names. This file is the PROMPT
// CONSTRUCTION and REPLY PARSING either side of that call; the call itself (ctx, the bound model) stays
// in cmd/scd/verbs.go, which is the only place both live (explain.go deliberately holds neither —
// gates/L3.8/CONTRACT.md §0 never asks this package to construct a model or a context).

// ComposeStatement is one measured claim offered to the composer: numbered and carrying the citations
// of the candidate it came from. Numbers are 1-based and assigned by buildComposeStatements, grouped by
// the passage a claim cites (docs/design/L3.8-composer-prompt.md's own call shape) — never by map
// iteration, so the same measured set always numbers the same way (X6/X10e).
type ComposeStatement struct {
	Number    int
	Text      string
	Citations []string
}

// ComposeFunc performs the one further generator call (X10 MECHANISM item 1) and returns its raw reply
// text, or an error. The caller (verbs.go) owns ctx and the bound agent.Model; this package stays free
// of both, so no gate has to construct either to exercise AssembleExplanation (CONTRACT.md §0). A nil
// ComposeFunc disables composition entirely (every measured candidate renders one span each, X1-X9's
// pre-X10 form) — AssembleExplanation never calls through a nil composer.
type ComposeFunc func(question string, statements []ComposeStatement) (reply string, err error)

// composeMinStatements is the floor below which composition is never attempted: merging needs at least
// two statements, and every X1-X9 gate's own fixture question (gates/L3.8/CONTRACT.md's
// l38GenericQuestion, and X8's "unbacked" question) grounds exactly ONE measured claim — so this floor
// is what keeps every already-ACCEPTED gate (348e2b2f1) untouched by a compose call it never needed.
const composeMinStatements = 2

// BuildComposeMessages renders the compose call's transcript: a system turn (the composer's own
// instructions, docs/design/L3.8-composer-prompt.md) and a user turn carrying the seam
// `cmd/scd/verbs_gate.go`'s scripted canary recognises ("Question the reader asked: ", CONTRACT.md §2a)
// followed by the measured statements ONLY — never a retrieved passage, never a non-measured claim
// (X10j). Statements are grouped under "Source A:", "Source B:" … by first citation, in the order
// buildComposeStatements already numbered them; the grouping header is for the generator's own
// readability (docs/design/L3.8-composer-prompt.md's call shape) and is not re-parsed by this package —
// only the numbered lines are read back out of a reply.
func BuildComposeMessages(systemPrompt, question string, statements []ComposeStatement) []Message {
	var b strings.Builder
	b.WriteString("Question the reader asked: ")
	b.WriteString(question)
	b.WriteString("\n\nStatements:\n")
	group := -1
	lastKey := "\x00" // never equal to a real (possibly empty) citation id on the first iteration
	for _, s := range statements {
		key := ""
		if len(s.Citations) > 0 {
			key = s.Citations[0]
		}
		if key != lastKey {
			group++
			b.WriteString("Source " + string(rune('A'+group)) + ":\n")
			lastKey = key
		}
		b.WriteString(strconv.Itoa(s.Number))
		b.WriteString(". ")
		b.WriteString(s.Text)
		b.WriteString("\n")
	}
	return []Message{
		{Role: System, Content: systemPrompt},
		{Role: User, Content: b.String()},
	}
}

// composedLine is one tagged sentence a composer reply names, before its numbers are resolved against
// the statements actually offered (resolveComposedLine) — docs/design/L3.8-composer-prompt.md "Reading
// the reply".
type composedLine struct {
	Numbers []int
	Text    string
}

// composeTagLineRE matches one tagged reply line: a bracketed, comma-separated number list, then text.
// A line with no `[...]` tag at all never matches and is silently discarded (the reading grammar's own
// rule) — never treated as a parse failure of the WHOLE reply, only of that one line.
var composeTagLineRE = regexp.MustCompile(`^\[([0-9,\s]+)\]\s*(.*)$`)

// parseComposerReply splits a composer reply into its body and summary sentences
// (docs/design/L3.8-composer-prompt.md "Reading the reply"). ok reports whether the reply had the
// expected STRUCTURE at all (a line reading exactly `SUMMARY`) — the scripted canary's one failure
// reply (CONTRACT.md §2a, `COMPOSER_PROBE_FAILURE`) has no such line, by design, so this is the single
// check that turns a composer failure (garbage, a refusal, no reply) into X10(i)'s fallback rather than
// a reply this function has to separately recognise as garbage.
func parseComposerReply(reply string) (body, summary []composedLine, ok bool) {
	section := &body
	for _, raw := range strings.Split(reply, "\n") {
		line := strings.TrimSpace(raw)
		if line == "SUMMARY" {
			ok = true
			section = &summary
			continue
		}
		if line == "" {
			continue
		}
		m := composeTagLineRE.FindStringSubmatch(line)
		if m == nil {
			continue // no tag: discarded (the reading grammar's own rule), not a failure of the reply
		}
		text := strings.TrimSpace(m[2])
		if text == "" {
			continue
		}
		var nums []int
		valid := true
		for _, tok := range strings.Split(m[1], ",") {
			n, err := strconv.Atoi(strings.TrimSpace(tok))
			if err != nil {
				valid = false
				break
			}
			nums = append(nums, n)
		}
		if !valid || len(nums) == 0 {
			continue
		}
		*section = append(*section, composedLine{Numbers: nums, Text: text})
	}
	return body, summary, ok
}

// resolveComposedLine resolves a parsed line's tag numbers against the statements actually offered
// (numberToIdx, keyed into `base`, the pre-composition candidate slice). ok is false — the whole line
// discarded, X10(h) — if ANY tagged number names no statement at all (an unknown tag is never partially
// honoured). On success, cites is the deduplicated, sorted union of the named candidates' own citations
// (X10 MECHANISM item 2's "candidate citations are the union of the citations of the claims its tag
// names").
func resolveComposedLine(line composedLine, numberToIdx map[int]int, base []candidateSpan) (idxs []int, cites []string, ok bool) {
	for _, n := range line.Numbers {
		idx, found := numberToIdx[n]
		if !found {
			return nil, nil, false
		}
		idxs = append(idxs, idx)
	}
	var all []string
	for _, idx := range idxs {
		all = append(all, base[idx].citations...)
	}
	return idxs, uniqueSorted(all), true
}

// composedSentenceVerified is X10 MECHANISM item 2's per-sentence veto: a composed sentence is shown
// only if its OWN text — not any constituent's original text — is backed by EVERY passage it cites
// (backing.backs, the one entailment veto this package already shares with keptCitations). A sentence
// drawing on two distinct passages therefore survives only if EACH alone already states the full
// composed sentence, which an honest cross-passage merge essentially never does — "prose composes
// freely within a passage and conservatively across passages" (X10 MECHANISM item 2), with no new
// entailment rule and no second opinion.
func composedSentenceVerified(cites []string, text string, b backing) bool {
	if len(cites) == 0 {
		return false
	}
	for _, id := range cites {
		if backed, _ := b.backs(id, text); !backed {
			return false
		}
	}
	return true
}

// uniqueSorted returns the deduplicated, sorted union of ids — X6/X10(e) forbid a map-iteration-order
// leak into a rendered span's Citations, the same reason synthesizeGlueCandidate sorts its own ids.
func uniqueSorted(ids []string) []string {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sortStrings(out)
	return out
}

// buildComposeStatements numbers the measured candidates at `measuredIdx` (indices into `candidates`)
// for the compose call, grouped by first citation — the SAME grouping BuildComposeMessages renders
// under "Source A:"/"Source B:" headers, so a claim's assigned number is stable between the prompt sent
// and the numberToIdx map used to resolve the reply. Order is deterministic: groups in order of first
// appearance among `measuredIdx` (which is itself in original proposed-claim order), and within a group,
// original order — never map iteration (X6/X10e).
func buildComposeStatements(candidates []candidateSpan, measuredIdx []int) ([]ComposeStatement, map[int]int) {
	type group struct {
		key  string
		idxs []int
	}
	var groups []group
	groupOf := make(map[string]int, len(measuredIdx))
	for _, idx := range measuredIdx {
		key := ""
		if cites := candidates[idx].citations; len(cites) > 0 {
			key = cites[0]
		}
		gi, ok := groupOf[key]
		if !ok {
			gi = len(groups)
			groupOf[key] = gi
			groups = append(groups, group{key: key})
		}
		groups[gi].idxs = append(groups[gi].idxs, idx)
	}

	statements := make([]ComposeStatement, 0, len(measuredIdx))
	numberToIdx := make(map[int]int, len(measuredIdx))
	n := 0
	for _, g := range groups {
		for _, idx := range g.idxs {
			n++
			statements = append(statements, ComposeStatement{
				Number:    n,
				Text:      candidates[idx].text,
				Citations: append([]string{}, candidates[idx].citations...),
			})
			numberToIdx[n] = idx
		}
	}
	return statements, numberToIdx
}

// compose is X10(f)-(j): it attempts ONE composer call over the measured candidates in `base` and
// returns the final body candidates (composed sentences first, in the composer's own order, then every
// measured claim no surviving sentence named, verbatim, then every non-measured candidate untouched —
// X10 MECHANISM item 3: "nothing grounded is lost, nothing is shown twice") plus the composed summary
// sentences (verified the same way, item 4). Falls back to `base` unchanged and a nil composedSummary —
// X10(i), the span-list fallback — whenever: composition is disabled (compose == nil), fewer than
// composeMinStatements measured candidates exist, the call itself errors, or the reply does not parse
// (CONTRACT.md §2a's one failure marker, or any other garbage).
func composeBody(base []candidateSpan, question string, compose ComposeFunc, bk backing) (final []candidateSpan, composedSummary []Span) {
	var measuredIdx []int
	for i, c := range base {
		if c.draftedNew && c.state == SpanMeasured {
			measuredIdx = append(measuredIdx, i)
		}
	}
	if compose == nil || len(measuredIdx) < composeMinStatements {
		return base, nil
	}

	statements, numberToIdx := buildComposeStatements(base, measuredIdx)
	reply, err := compose(question, statements)
	if debugCompose {
		println("DEBUG statements:", statementsDebug(statements))
		println("DEBUG reply:", reply)
		println("DEBUG err:", errString(err))
	}
	if err != nil {
		return base, nil // X10(i): a composer call failure is never an error — the span list, honestly
	}
	bodyLines, summaryLines, ok := parseComposerReply(reply)
	if debugCompose {
		println("DEBUG ok:", ok, "bodyLines:", len(bodyLines), "summaryLines:", len(summaryLines))
	}
	if !ok {
		return base, nil // X10(i): an unparseable reply falls back the same way
	}

	absorbed := make(map[int]bool, len(measuredIdx))
	var composedBody []candidateSpan
	for _, line := range bodyLines {
		idxs, cites, rok := resolveComposedLine(line, numberToIdx, base)
		if debugCompose {
			println("DEBUG line:", line.Text, "numbers:", intsDebug(line.Numbers), "rok:", rok, "cites:", stringsDebug(cites))
		}
		if !rok {
			continue // X10(h): an unknown tag discards the whole line, never partially
		}
		verified := composedSentenceVerified(cites, line.Text, bk)
		if debugCompose {
			println("DEBUG verified:", verified)
		}
		if !verified {
			continue // X10(b)/(g): the veto refused it — the claims it named fall back, unabsorbed
		}
		for _, idx := range idxs {
			absorbed[idx] = true
		}
		composedBody = append(composedBody, candidateSpan{
			text: line.Text, state: SpanMeasured, citations: cites, draftedNew: true,
		})
	}

	final = make([]candidateSpan, 0, len(base))
	final = append(final, composedBody...)
	for i, c := range base {
		if absorbed[i] {
			continue
		}
		final = append(final, c)
	}

	for _, line := range summaryLines {
		_, cites, rok := resolveComposedLine(line, numberToIdx, base)
		if !rok {
			continue
		}
		if !composedSentenceVerified(cites, line.Text, bk) {
			continue
		}
		composedSummary = append(composedSummary, Span{
			Text: line.Text, Kind: Factual, State: SpanMeasured, Citations: cites,
		})
	}
	return final, composedSummary
}

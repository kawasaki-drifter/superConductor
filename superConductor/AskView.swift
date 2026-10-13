import SwiftUI
import Combine

// L3.7 / P13 — one exchange in a thread: the question as the operator typed it, and what came back. A turn
// is appended when its ask ends, whether it succeeded or failed, and is never edited afterwards.
struct AskTurn: Identifiable {
    let id = UUID()
    let question: String
    let result: AskResult?       // the authoritative terminal envelope, kind-decoded; nil when the ask failed
    let error: String?           // the plain-language failure, when it failed
    let elapsed: TimeInterval?   // client-measured, see AskModel
    // Phase B / B6's progress lane for THIS turn — SOURCES CONSULTED, kept deliberately separate from the
    // result's own claims/lines (P6: consulting a chunk is not asserting it).
    let sources: [ProgressSource]
    let guardVerdict: ProgressGuardVerdict?
}

// P3, P5, P6, P12 — Ask is ONE door: one input, no verb selector, no mode. The operator asks in plain
// language and the surface renders whatever `kind` the backend returns, never inferring it client-side.
//
// L3.7 / P13 — "thread, not chat". The surface keeps the turns of the thread on screen, oldest first, and
// passes the appliance's own thread id back on the next ask. What a thread carries forward is decided by
// the appliance (the operator's earlier QUESTIONS and the passages earlier turns CITED, re-retrieved and
// re-grounded — never an earlier answer's prose); this model sends an id and nothing else. It never sends
// earlier questions or answers itself, so the shell cannot widen what a follow-up is grounded in.
@MainActor
final class AskModel: ObservableObject {
    @Published var question = ""
    @Published var turns: [AskTurn] = []    // the thread on screen: finished turns, oldest first
    @Published var asking: String?          // the question in flight, shown under the finished turns
    @Published var busy = false

    // The id the appliance minted for this thread, taken from a terminal result and never invented here.
    // nil until an answer returns one. `threadKept` says what the last answer showed: true, the appliance
    // returned an id (it keeps thread context); false, it returned none (every ask stands alone); nil, no
    // answer yet. The surface states which, in words, so a list of earlier turns on screen is never taken
    // for memory the appliance does not have.
    @Published var threadID: String?
    @Published var threadKept: Bool?

    // The progress lane of the ask IN FLIGHT; copied onto the turn when it ends.
    @Published var stage: String?
    @Published var sources: [ProgressSource] = []
    @Published var guardVerdict: ProgressGuardVerdict?

    // P6 — worth-a-look is a DISTINCT secondary panel, never merged into citations. Fetched from
    // `/v1/worthalook` after the result lands — it is not part of the SSE stream, and a fetch failure
    // (older appliance, transient error) renders as an absent panel, never an error surfacing over the
    // answer that DID render successfully. It belongs to the latest turn only.
    @Published var worthALook: [WorthALookRow] = []

    // Client-measured, not a wire field — `wireAnswer`/`wireReport`/`wireComputation` carry no elapsed
    // time or envelope id (searched `cmd/scd/verbs.go`, `api/envelope`: neither reaches this event). The
    // result header's "answered in N s" is timed here; an envelope id is not rendered at all rather than
    // invented (docs/03-METHOD.md: absence is the only honest representation of absence).
    private var startedAt: ContinuousClock.Instant?
    // R3-5: wall-clock start of the ask in flight, so the progress lane can count seconds while the wire
    // is silent (the server emits nothing between `retrieved` and `drafted`). Client-side liveness only.
    @Published var startedDate: Date?

    func submit() {
        let q = question.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty, !busy else { return }
        busy = true; asking = q; question = ""
        stage = nil; sources = []; guardVerdict = nil; worthALook = []
        let clock = ContinuousClock()
        startedAt = clock.now
        startedDate = Date()
        LibraryIndex.shared.ensureLoaded()   // P6: citation excerpts resolve against this once loaded
        let sent = threadID

        Task {
            do {
                let run = try RunHandle.discover()
                let outcome = try await AskStream.ask(q, thread: sent, on: run) { [weak self] progress in
                    Task { @MainActor in
                        guard let self else { return }
                        switch progress {
                        case .stage(let s): self.stage = s
                        case .source(let s):
                            self.sources.append(s)
                            LibraryIndex.shared.remember(s)   // citation excerpts (24LIB-P1)
                        case .guardVerdict(let g): self.guardVerdict = g
                        case .adjudication: break  // status only; the terminal result is what renders
                        }
                    }
                }
                let elapsed = startedAt.map { $0.duration(to: clock.now).timeInterval }
                if let t = outcome.thread {
                    threadID = t; threadKept = true
                } else {
                    threadKept = false   // threadID stays whatever it was: nil on such an appliance
                }
                turns.append(AskTurn(question: q, result: outcome.result, error: nil, elapsed: elapsed,
                                     sources: sources, guardVerdict: guardVerdict))
                if let run2 = try? RunHandle.discover(), let wal = try? await ApplianceAPI.worthALook(on: run2) {
                    worthALook = wal
                }
            } catch {
                // A failed ask is a turn too: the question stays on screen with what went wrong, and goes
                // back into the input so a retry is one keypress. It changes nothing about the thread.
                turns.append(AskTurn(question: q, result: nil, error: plainError(error), elapsed: nil,
                                     sources: sources, guardVerdict: guardVerdict))
                if question.isEmpty { question = q }
            }
            self.asking = nil
            self.busy = false
            self.startedDate = nil
        }
    }

    // Starts over: the next ask names no thread, so the appliance mints a new one. Nothing is deleted on
    // the appliance — the record keeps every turn; this clears the screen and drops the id.
    func newThread() {
        guard !busy else { return }
        turns = []; threadID = nil; threadKept = nil
        stage = nil; sources = []; guardVerdict = nil; worthALook = []
    }
}

private extension Duration {
    var timeInterval: TimeInterval {
        let (seconds, attoseconds) = (components.seconds, components.attoseconds)
        return TimeInterval(seconds) + TimeInterval(attoseconds) / 1e18
    }
}

struct AskView: View {
    // R3-2: owned by Shell, not this view — Shell rebuilds `case .ask: AskView()` fresh on every rail
    // selection (Shell.swift's `content` switch is a @ViewBuilder, not a persisted hierarchy), so an
    // @StateObject here was reborn empty on every visit. An @ObservedObject over a shell-lived instance
    // survives the switch: the question, the thread and the scroll are exactly as they were.
    @ObservedObject var m: AskModel

    private static let pendingID = "ask-in-flight"

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            // P13 — prior turns above, each with its badge; the input below.
            ScrollViewReader { proxy in
                ScrollView {
                    HStack(alignment: .top, spacing: 16) {
                        VStack(alignment: .leading, spacing: 16) {
                            if m.turns.isEmpty && m.asking == nil {
                                // Calculations are not offered here: no calculation model is installed on
                                // this appliance, so a calculation-shaped ask returns 503 (24DISP-P4).
                                Text("Answers are grounded in your corpus and cited, or marked NOT GROUNDED. "
                                     + "A request for a report renders line by line, with a citation or "
                                     + "UNKNOWN on every line.")
                                    .font(Theme.sans(13)).foregroundColor(Theme.muted)
                            }
                            ForEach(m.turns) { turn in
                                let latest = turn.id == m.turns.last?.id && m.asking == nil
                                AskTurnView(turn: turn, isLatest: latest)
                                    .id(turn.id)
                                if !latest { Divider().overlay(Theme.line) }
                            }
                            if let q = m.asking {
                                VStack(alignment: .leading, spacing: 10) {
                                    AskQuestionLine(question: q)
                                    ProgressLaneView(stage: m.stage, sources: m.sources, since: m.startedDate)
                                }
                                .id(Self.pendingID)
                            }
                            if !m.turns.isEmpty { ClassLegendView() }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)

                        // Only rows that can actually open a document are shown, and the panel is not drawn
                        // at all when there are none (operator word 2026-10-11). Today that is always: the
                        // server resolves no doc_id at corpus scale (24WALR-P3), and a column of inert record
                        // ids is noise, not a reading list.
                        let openable = m.worthALook.filter { $0.docID?.isEmpty == false }
                        if m.asking == nil && m.turns.last?.result != nil && !openable.isEmpty {
                            WorthALookPanel(rows: openable)
                                .frame(width: 280)
                        }
                    }
                }
                // A new turn is read from its question down, so the view moves to the TOP of the newest
                // turn, not to the bottom of the page.
                // The move waits one layout pass: the turn that was just appended has to be in the tree
                // (and the in-flight block out of it) before its position means anything.
                .onChange(of: m.turns.count) { _, _ in
                    guard let last = m.turns.last else { return }
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) {
                        proxy.scrollTo(last.id, anchor: .top)
                    }
                }
                .onChange(of: m.asking) { _, q in
                    guard q != nil else { return }
                    DispatchQueue.main.asyncAfter(deadline: .now() + 0.15) {
                        proxy.scrollTo(Self.pendingID, anchor: .top)
                    }
                }
            }

            if m.busy {
                StageStripView(stage: m.stage)
            }

            if !m.turns.isEmpty {
                ThreadStatusView(turnCount: m.turns.count, kept: m.threadKept, busy: m.busy,
                                 newThread: m.newThread)
            }

            HStack {
                TextField(m.turns.isEmpty ? "Ask a question, or request a report…"
                                          : "Ask a follow-up…",
                          text: $m.question, onCommit: m.submit)
                    .textFieldStyle(.plain)
                    .padding(10)
                    .background(Theme.panel)
                    .cornerRadius(6)
                    .foregroundColor(Theme.text)
                    .font(Theme.sans(14))
                    .disabled(m.busy)
                Button(m.busy ? "…" : "Ask", action: m.submit)
                    .disabled(m.busy || m.question.isEmpty)
                    .buttonStyle(.borderedProminent)
                    .tint(Theme.teal)
            }
        }
        .padding()
        .background(Theme.ground)
    }
}

// P13 — the operator's own words, set apart from everything the appliance returned beneath them.
struct AskQuestionLine: View {
    let question: String

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text("YOU ASKED")
                .font(Theme.mono(9, weight: .medium)).foregroundColor(Theme.dim)
            Text(question)
                .font(Theme.sans(14, weight: .medium)).foregroundColor(Theme.text)
                .textSelection(.enabled)
        }
        .padding(8)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.panel)
        .cornerRadius(6)
    }
}

// P13 — one finished turn: the question, then exactly what the single-result surface drew before threads
// existed (reading, badge, result by kind). An earlier turn keeps its badge and its citations; only its
// SOURCES CONSULTED list folds away, because that list is the progress lane, not the answer.
struct AskTurnView: View {
    let turn: AskTurn
    let isLatest: Bool
    @State private var showSources = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            AskQuestionLine(question: turn.question)
            if let err = turn.error {
                Text(err)
                    .font(Theme.sans(13))
                    .foregroundColor(Theme.red)
                    .textSelection(.enabled)
            } else if let r = turn.result {
                ResultHeaderView(reading: r.readingLabel, citationCount: r.citationCount,
                                 elapsed: turn.elapsed)
                AskResultView(result: r)
                if !turn.sources.isEmpty {
                    if isLatest {
                        SourcesConsultedView(sources: turn.sources, guardVerdict: turn.guardVerdict)
                    } else {
                        DisclosureGroup("sources consulted (\(turn.sources.count))", isExpanded: $showSources) {
                            SourcesConsultedView(sources: turn.sources, guardVerdict: turn.guardVerdict)
                        }
                        .font(Theme.sans(11)).foregroundColor(Theme.dim)
                    }
                }
            }
        }
    }
}

// P13 — says, in words, what the thread on screen is to the APPLIANCE. Earlier turns stay visible either
// way; whether the next question is answered in their light is the appliance's doing, and it reports that
// by returning a thread id or not. The surface never implies memory the appliance did not show.
struct ThreadStatusView: View {
    let turnCount: Int
    let kept: Bool?
    let busy: Bool
    let newThread: () -> Void

    private var caption: String {
        switch kept {
        case .some(true):
            return "A follow-up carries your earlier questions and the passages they cited. "
                 + "An earlier answer is never used as a source."
        case .some(false):
            return "This appliance answers each question on its own. Earlier questions are not carried forward."
        case .none:
            return ""
        }
    }

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            // "in this thread" only once the appliance has shown it keeps one; otherwise these are simply
            // the questions on screen.
            Text("\(turnCount) question\(turnCount == 1 ? "" : "s") \(kept == true ? "in this thread" : "on screen")")
                .font(Theme.mono(10)).foregroundColor(Theme.dim)
            if !caption.isEmpty {
                Text(caption).font(Theme.sans(10)).foregroundColor(Theme.dim)
            }
            Spacer()
            Button(kept == true ? "New thread" : "Clear", action: newThread)
                .buttonStyle(.plain)
                .font(Theme.sans(11, weight: .medium))
                .foregroundColor(busy ? Theme.dim : Theme.teal)
                .disabled(busy)
        }
    }
}

// P12 — the result header names the appliance's OWN reading of the request ("read as a question" / "read
// as a request for a document" / "read as a request for a calculation") so a wrong reading is visible and
// the operator rephrases, rather than a silent misfire. ROUND 2 B: adds "grounded in N passages · answered
// in N s" (N = citation count; time client-measured — neither is a wire field, see AskModel).
struct ResultHeaderView: View {
    let reading: String
    let citationCount: Int
    let elapsed: TimeInterval?

    var body: some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(reading)
                    .font(Theme.sans(11, weight: .medium))
                    .foregroundColor(Theme.dim)
                Text(summary)
                    .font(Theme.mono(10)).foregroundColor(Theme.dim)
            }
            Spacer()
        }
    }

    private var summary: String {
        let n = "grounded in \(citationCount) passage\(citationCount == 1 ? "" : "s")"
        guard let elapsed else { return n }
        return "\(n) · answered in \(String(format: "%.1f", elapsed))s"
    }
}

// P3 — "the three classes you will see", the caption's own words. Rendered under every result as the
// closed set the badges draw from, never a fourth ad-hoc state.
struct ClassLegendView: View {
    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 10) {
                GroundingBadge(.measured)
                GroundingBadge(.ungrounded)
                LegendChip(label: "REFUSED", color: Theme.red)
            }
            Text("The three classes you will see")
                .font(Theme.sans(10)).foregroundColor(Theme.dim)
        }
        .padding(.top, 4)
    }
}

// REFUSED is a presentation of `.ungrounded` (Answer.swift's ProvenanceClass has no separate refused
// case — `answer.refusal`/`report.refusal` is the boolean that names it) — the legend still shows it as
// its own chip because P3 names it as a class the operator sees, distinctly captioned from a partial
// ungrounded claim.
struct LegendChip: View {
    let label: String
    let color: Color
    var body: some View {
        Text(label)
            .font(Theme.mono(9, weight: .medium))
            .padding(.horizontal, 5).padding(.vertical, 2)
            .background(color.opacity(0.2))
            .foregroundColor(color)
            .cornerRadius(3)
    }
}

// P5 — the six-stage mono strip, each lighting teal as it completes. Stages arrive in wire order
// (retrieved → drafted → attributed) plus two named in the design doc that have no distinct SSE event of
// their own on this wire today (adjudication/guard fire per-claim/once, not as a named stage) — "guard"
// maps from `guardVerdict` arriving, and "result" lights only once `busy` goes false with a result in
// hand, which StageStripView cannot see (AskView owns that transition) so it stops at "guard" while busy.
struct StageStripView: View {
    let stage: String?

    private static let stages = ["retrieved", "drafted", "attributed", "adjudication", "guard", "result"]

    private var completedIndex: Int {
        guard let stage, let i = Self.stages.firstIndex(of: stage) else { return -1 }
        return i
    }

    var body: some View {
        HStack(spacing: 8) {
            ForEach(Array(Self.stages.enumerated()), id: \.offset) { i, name in
                Text(name)
                    .font(Theme.mono(10, weight: i <= completedIndex ? .medium : .regular))
                    .foregroundColor(i <= completedIndex ? Theme.teal : Theme.dim)
                if i < Self.stages.count - 1 {
                    Text("·").foregroundColor(Theme.dim)
                }
            }
        }
        .padding(.vertical, 2)
    }
}

// P6 — worth-a-look is "not an answer, a reading list" (docs/design/L5.7-unified-shell.md), STRUCTURALLY
// DISTINCT from citations (WorthALookRow carries no chunk_id; a citation carries no `why`) — a separate
// card type, never merged into the citation list beside it.
//
// What the rows ARE: `/v1/worthalook` serves entries of the appliance's own RECORD, ranked newest first,
// each with the reason it surfaced and — when its record cited one — the document it drew on
// (cmd/scd/worthalook.go). They are not passages scored against the question on screen, and this panel
// used to say they were. It now says what they are, and lists each DOCUMENT once: fourteen entries that
// all drew on one document are one thing to read, not fourteen.
struct WorthALookPanel: View {
    let rows: [WorthALookRow]

    private struct Doc: Identifiable {
        let id: String        // the document id — what opening it needs
        let newestWhy: String // the reason on the newest entry that drew on it
        let entries: Int
    }

    // One card per document, in the order the appliance ranked their newest entries. Callers pass only
    // rows that can open a document (AskView filters); a row without one is skipped here too.
    private var docs: [Doc] {
        var order: [String] = []
        var why: [String: String] = [:]
        var count: [String: Int] = [:]
        for row in rows {
            guard let doc = row.docID, !doc.isEmpty else { continue }
            if count[doc] == nil { order.append(doc); why[doc] = row.why }
            count[doc, default: 0] += 1
        }
        return order.map { Doc(id: $0, newestWhy: why[$0] ?? "", entries: count[$0] ?? 1) }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Worth a look").font(Theme.sans(13, weight: .semibold)).foregroundColor(Theme.text)
            Text("Documents that recent entries in this appliance's record drew on, newest first. "
                 + "Not an answer — a reading list.")
                .font(Theme.sans(10)).foregroundColor(Theme.dim)

            ForEach(docs) { doc in
                // R3-1: opens the ACTUAL document (server-resolved doc_id), never a guess. Filtering
                // Library down to this one doc is this shell's "open" — there is no separate per-
                // document detail surface (P7's Library IS the table).
                Button(action: { LibraryNavigation.shared.open(doc: doc.id) }) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(doc.id).font(Theme.sans(11, weight: .medium)).foregroundColor(Theme.muted)
                            .lineLimit(2)
                        Text(doc.entries == 1 ? doc.newestWhy
                                              : "\(doc.newestWhy) · and \(doc.entries - 1) earlier")
                            .font(Theme.sans(11)).foregroundColor(Theme.dim).lineLimit(3)
                    }
                    .padding(8)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .background(Theme.panel)
                    .cornerRadius(6)
                }
                .buttonStyle(.plain)
            }

            Divider().overlay(Theme.line)
            Text("Every citation resolves to a chunk id inside the sealed store. Nothing shown here was "
                 + "fetched from a network.")
                .font(Theme.sans(9)).foregroundColor(Theme.dim)
        }
        .padding(10)
        .background(Theme.raised)
        .cornerRadius(8)
    }
}

// Dispatches to the kind-specific renderer. P12: the surface renders BY KIND, never inferring it.
struct AskResultView: View {
    let result: AskResult
    var body: some View {
        switch result {
        case .answer(let a):      AnswerView(answer: a)
        case .report(let r):      ReportResultView(report: r)
        case .computation(let c): ComputationResultView(computation: c)
        }
    }
}

struct AnswerView: View {
    let answer: Answer

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                GroundingBadge(answer.answerClass)
                Text("\(answer.producer.model) · \(answer.producer.tier) · \(answer.producer.promptVersion)")
                    .font(Theme.mono(10)).foregroundColor(Theme.dim)
            }

            // B7: claims[] is served MEASURED-ONLY — the render loop below does not need to re-filter,
            // but stays explicit rather than trusting the wire alone (the same discipline B7's own fix
            // exists to enforce): an ungrounded claim's text must never render as a sentence.
            let measuredClaims = (answer.claims ?? []).filter { $0.claimClass == .measured }

            if answer.refusal {
                HStack(spacing: 6) {
                    GroundingBadge(.ungrounded)
                    Text("deliberate refusal — nothing in this answer grounded")
                        .font(Theme.sans(13)).foregroundColor(Theme.amber)
                }
            } else if answer.refusedClaims > 0 && answer.spans.isEmpty {
                // The badge above is the envelope's own class (P3 — never inferred here), and the appliance
                // classes a whole answer NOT GROUNDED as soon as ONE drafted claim fails. Say in plain words
                // what that means for what is on screen: everything shown below DID ground and is cited;
                // the claims that did not are withheld, not shown.
                Text("\(measuredClaims.count) claim\(measuredClaims.count == 1 ? "" : "s") grounded and shown below, each with its source · "
                     + "\(answer.refusedClaims) more could not be grounded and \(answer.refusedClaims == 1 ? "is" : "are") withheld")
                    .font(Theme.sans(11)).foregroundColor(Theme.muted)
            }

            if !answer.spans.isEmpty {
                // L3.8: an explainer envelope draws as summary + footnoted explanation + sources.
                ExplainerView(summary: answer.summary, spans: answer.spans)
            } else if !measuredClaims.isEmpty {
                ForEach(measuredClaims) { c in
                    VStack(alignment: .leading, spacing: 3) {
                        HStack(alignment: .top, spacing: 6) {
                            GroundingBadge(c.claimClass)
                            Text(c.text).font(Theme.sans(13)).foregroundColor(Theme.text).textSelection(.enabled)
                        }
                        if !c.citations.isEmpty {
                            CitationRow(citations: c.citations)
                        } else {
                            Text("⚠ measured with no source — report this")
                                .font(Theme.sans(11)).foregroundColor(Theme.amber)
                        }
                    }
                }
            } else if let body = answer.body {
                Text(body).font(Theme.sans(13)).foregroundColor(Theme.text).textSelection(.enabled)
            }
        }
    }
}

// P12 — Report: every line carries its citation chip OR a visible UNKNOWN marker, never a bare unsourced
// line. A half-filled report renders as complete-and-honest, not as an error.
struct ReportResultView: View {
    let report: Report

    // ROUND 2 B: "N lines · M cited · K unknown · 0 unsourced" — unsourced is COMPUTED, not hardcoded, so
    // a line that is neither UNKNOWN nor carries a citation (a shape L3.4's bait-it invariant forbids) is
    // visible here rather than silently assumed impossible.
    private var cited: Int { report.lines.filter { !$0.isUnknown && !$0.citations.isEmpty }.count }
    private var unknown: Int { report.lines.filter(\.isUnknown).count }
    private var unsourced: Int { report.lines.filter { !$0.isUnknown && $0.citations.isEmpty }.count }

    // L3.8 / X7: a report that carries spans draws in the explainer form; an older one keeps its lines.
    var body: some View {
        if report.spans.isEmpty {
            linesBody
        } else {
            VStack(alignment: .leading, spacing: 10) {
                HStack(spacing: 8) {
                    GroundingBadge(report.reportClass)
                    Text("\(report.producer.model) · \(report.producer.tier) · \(report.producer.promptVersion)")
                        .font(Theme.mono(10)).foregroundColor(Theme.dim)
                }
                if report.refusal {
                    Text("nothing in this request grounded")
                        .font(Theme.sans(13)).foregroundColor(Theme.amber)
                }
                ExplainerView(summary: report.summary, spans: report.spans)
            }
        }
    }

    private var linesBody: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                GroundingBadge(report.reportClass)
                Text("\(report.producer.model) · \(report.producer.tier) · \(report.producer.promptVersion)")
                    .font(Theme.mono(10)).foregroundColor(Theme.dim)
            }
            Text("\(report.lines.count) lines · \(cited) cited · \(unknown) unknown · \(unsourced) unsourced")
                .font(Theme.mono(11)).foregroundColor(Theme.muted)
            if report.refusal {
                Text("every line UNKNOWN — nothing in this request grounded")
                    .font(Theme.sans(13)).foregroundColor(Theme.amber)
            } else if report.refusedClaims > 0 {
                Text("\(report.refusedClaims) of \(report.lines.count) lines are UNKNOWN")
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
            }
            ForEach(report.lines) { line in
                HStack(alignment: .top, spacing: 6) {
                    Text("—").font(Theme.sans(13)).foregroundColor(Theme.dim)
                    VStack(alignment: .leading, spacing: 3) {
                        if line.isUnknown {
                            Text("UNKNOWN")
                                .font(Theme.mono(12, weight: .medium))
                                .foregroundColor(Theme.amber)
                                .padding(.horizontal, 5).padding(.vertical, 1)
                                .background(Theme.amber.opacity(0.15))
                                .cornerRadius(3)
                        } else {
                            Text(line.text).font(Theme.sans(13)).foregroundColor(Theme.text).textSelection(.enabled)
                            if !line.citations.isEmpty {
                                CitationRow(citations: line.citations)
                            }
                        }
                    }
                }
            }
        }
    }
}

// P12 — Computation: `computed` provenance, visibly not a grounded answer. No citation is ever attached
// to a computed body — there is nothing to cite.
struct ComputationResultView: View {
    let computation: Computation
    @State private var showCode = false

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                GroundingBadge(computation.computationClass)
                Text("\(computation.producer.model) · \(computation.producer.tier) · \(computation.producer.promptVersion)")
                    .font(Theme.mono(10)).foregroundColor(Theme.dim)
            }
            Text(computation.body)
                .font(Theme.mono(13)).foregroundColor(Theme.text).textSelection(.enabled)

            DisclosureGroup("generated code", isExpanded: $showCode) {
                Text(computation.code)
                    .font(Theme.mono(11)).foregroundColor(Theme.dim)
                    .textSelection(.enabled)
                    .padding(8)
                    .background(Theme.panel)
                    .cornerRadius(6)
            }
            .font(Theme.sans(11)).foregroundColor(Theme.dim)
        }
    }
}

// P6 — every rendered citation shows document · section (advisory), the passage excerpt, and its chunk
// id; activating it opens that document in Library. ROUND 2 B: the excerpt/store come from resolving the
// citation's chunk id against `/v1/library` via the shared LibraryIndex — a citation object on the wire
// carries no text of its own (Answer.swift). `ingested`/corpus size are H-L57-1 holes: omitted, never
// guessed, when the index has no row for a chunk id (a stale citation, or the index still loading).
struct CitationRow: View {
    let citations: [Citation]
    @ObservedObject private var index = LibraryIndex.shared

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            ForEach(citations) { c in
                CitationCard(citation: c, chunk: index.chunk(c.chunkID))
            }
        }
    }
}

struct CitationCard: View {
    let citation: Citation
    let chunk: LibraryChunkRow?

    // "document · §section" where the chunk carries a section, else document alone.
    private var title: String {
        let doc = citation.docID?.isEmpty == false ? citation.docID! : citation.chunkID
        guard let sec = Self.cleanSection(citation.section) else { return doc }
        return "\(doc) · §\(sec)"
    }

    // The wire's section is the chunk's raw heading path and can carry Markdown heading marks and the
    // first table row with it ("## Infantry rifles\n| Name | Origin |…"). Show the heading words only:
    // first line, heading marks stripped; nothing at all if what is left is a table row or empty.
    static func cleanSection(_ raw: String?) -> String? {
        guard let first = raw?.split(whereSeparator: \.isNewline).first else { return nil }
        let t = first.drop(while: { $0 == "#" || $0 == " " }).trimmingCharacters(in: .whitespaces)
        return (t.isEmpty || t.hasPrefix("|")) ? nil : t
    }

    // chunk <id> · store <store> — "ingested"/corpus size are H-L57-1 holes, omitted rather than guessed.
    private var metadataLine: String {
        var parts = ["chunk \(citation.chunkID)"]
        if let store = chunk?.store ?? citation.store, !store.isEmpty { parts.append("store \(store)") }
        return parts.joined(separator: " · ")
    }

    // R3-1: the document this citation actually resolves to, never a guess — the wire's own doc_id first,
    // the shared Library index's copy of the same chunk second (a fresher index than a stale wire value
    // would still name the same document; neither is ever invented).
    private var resolvedDocID: String? {
        if let doc = citation.docID, !doc.isEmpty { return doc }
        if let doc = chunk?.docID, !doc.isEmpty { return doc }
        return nil
    }

    var body: some View {
        let card = VStack(alignment: .leading, spacing: 3) {
            Text(title).font(Theme.sans(11, weight: .medium)).foregroundColor(Theme.muted)
            if let excerpt = chunk?.text, !excerpt.isEmpty {
                Text(excerpt)
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
                    .lineLimit(3)
            }
            Text(metadataLine).font(Theme.mono(10)).foregroundColor(Theme.dim)
        }
        .padding(6)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.panel)
        .cornerRadius(5)

        if let doc = resolvedDocID {
            Button(action: { LibraryNavigation.shared.open(doc: doc, chunk: citation.chunkID) }) { card }
                .buttonStyle(.plain)
        } else {
            // R3-1: never `open(doc: "")` (Library unfiltered) standing in for "I don't actually know" —
            // a citation with no resolvable document is not a tap target.
            card
        }
    }
}

// P3 — the grounding badge, taken from `class`, before the text, never inferred.
struct GroundingBadge: View {
    let cls: ProvenanceClass
    init(_ cls: ProvenanceClass) { self.cls = cls }
    var body: some View {
        Text(cls.label)
            .font(Theme.mono(9, weight: .medium))
            .padding(.horizontal, 5).padding(.vertical, 2)
            .background(Theme.badgeColor(cls).opacity(0.2))
            .foregroundColor(Theme.badgeColor(cls))
            .cornerRadius(3)
    }
}

// P5 — the stage progression, live, before the result arrives.
struct ProgressLaneView: View {
    let stage: String?
    let sources: [ProgressSource]
    var since: Date? = nil

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            // R3-5: a seconds counter so a long, silent draft does not look like a hang. The first
            // question after an idle spell also loads the model, which alone can take most of a minute.
            TimelineView(.periodic(from: .now, by: 1)) { context in
                let secs = since.map { max(0, Int(context.date.timeIntervalSince($0))) }
                VStack(alignment: .leading, spacing: 4) {
                    Text(secs.map { "\(stageLabel) \($0)s" } ?? stageLabel)
                        .font(Theme.sans(13)).foregroundColor(Theme.muted)
                    if let secs, secs >= 20 {
                        Text("Still working. The first question after a pause loads the model and can "
                             + "take over a minute.")
                            .font(Theme.sans(11)).foregroundColor(Theme.dim)
                    }
                }
            }
            if !sources.isEmpty {
                Text("consulting \(sources.count) source\(sources.count == 1 ? "" : "s")…")
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
            }
        }
    }

    var stageLabel: String {
        // A stage event names what has just FINISHED, so the label says what is happening NOW. (The old
        // mapping showed "searching the corpus…" for the whole of drafting — the longest, silent stretch.)
        switch stage {
        case "retrieved":  return "drafting an answer from the passages found…"
        case "drafted":    return "checking each claim against its source…"
        case "attributed": return "writing up the answer…"   // L3.8: the compose step runs here
        default:           return "searching the corpus…"
        }
    }
}

// P6 — SOURCES CONSULTED is a distinct secondary panel, never merged into the citations above it.
struct SourcesConsultedView: View {
    let sources: [ProgressSource]
    let guardVerdict: ProgressGuardVerdict?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Divider().overlay(Theme.line)
            HStack(spacing: 6) {
                Text("SOURCES CONSULTED")
                    .font(Theme.sans(10, weight: .semibold))
                    .foregroundColor(Theme.dim)
                if let g = guardVerdict, g.flagged {
                    Text("flagged: \((g.categories ?? []).joined(separator: ", "))")
                        .font(Theme.sans(11)).foregroundColor(Theme.amber)
                }
            }
            ForEach(sources) { s in
                VStack(alignment: .leading, spacing: 1) {
                    Text(sourceLabel(s)).font(Theme.mono(11, weight: .medium)).foregroundColor(Theme.muted)
                    Text(s.text).font(Theme.sans(11)).foregroundColor(Theme.dim).lineLimit(2)
                }
            }
        }
    }

    func sourceLabel(_ s: ProgressSource) -> String {
        var parts = [s.docID?.isEmpty == false ? s.docID! : s.chunkID]
        if let store = s.store, !store.isEmpty { parts.append(store) }
        if let sec = s.section, !sec.isEmpty { parts.append("\(sec) (\(s.sectionGrade ?? "advisory"))") }
        return parts.joined(separator: " · ")
    }
}

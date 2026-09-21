import SwiftUI
import Combine

// P3, P5, P6, P12 — Ask is ONE door: one input, no verb selector, no mode. The operator asks in plain
// language and the surface renders whatever `kind` the backend returns, never inferring it client-side.
// Until `H-L57-2` (the backend dispatcher) lands, `/v1/ask` only ever returns `.answer` — the report and
// computation renderers below are built and exercised by decoding the same wire shapes `/v1/report` and
// `/v1/compute` already serve, ready for the day the dispatcher routes a plain ask to them over this door.
@MainActor
final class AskModel: ObservableObject {
    @Published var question = ""
    @Published var result: AskResult?       // the authoritative terminal envelope, kind-decoded
    @Published var error: String?
    @Published var busy = false

    // Phase B / B6's progress lane — SOURCES CONSULTED, kept deliberately separate from the result's own
    // claims/lines (P6: consulting a chunk is not asserting it).
    @Published var stage: String?
    @Published var sources: [ProgressSource] = []
    @Published var guardVerdict: ProgressGuardVerdict?

    func submit() {
        let q = question.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty, !busy else { return }
        busy = true; error = nil; result = nil
        stage = nil; sources = []; guardVerdict = nil

        Task {
            do {
                let run = try RunHandle.discover()
                self.result = try await AskStream.ask(q, on: run) { [weak self] progress in
                    Task { @MainActor in
                        guard let self else { return }
                        switch progress {
                        case .stage(let s): self.stage = s
                        case .source(let s): self.sources.append(s)
                        case .guardVerdict(let g): self.guardVerdict = g
                        case .adjudication: break  // status only; the terminal result is what renders
                        }
                    }
                }
            } catch {
                self.error = "\(error)"
            }
            self.busy = false
        }
    }
}

struct AskView: View {
    @StateObject private var m = AskModel()

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack {
                TextField("Ask a question, request a document, or request a calculation…",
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

            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if let err = m.error {
                        Text(err)
                            .font(Theme.sans(13))
                            .foregroundColor(Theme.red)
                            .textSelection(.enabled)
                    } else if let r = m.result {
                        ResultHeaderView(reading: r.readingLabel)
                        AskResultView(result: r)
                        if !m.sources.isEmpty {
                            SourcesConsultedView(sources: m.sources, guardVerdict: m.guardVerdict)
                        }
                    } else if m.busy {
                        ProgressLaneView(stage: m.stage, sources: m.sources)
                    } else {
                        Text("Answers are grounded in your corpus and cited, or marked NOT GROUNDED. "
                             + "A document request renders line-by-line with a citation or UNKNOWN on "
                             + "every line. A calculation renders its sandboxed output, never a citation.")
                            .font(Theme.sans(13)).foregroundColor(Theme.muted)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .padding()
        .background(Theme.ground)
    }
}

// P12 — the result header names the appliance's OWN reading of the request ("read as a question" / "read
// as a request for a document" / "read as a request for a calculation") so a wrong reading is visible and
// the operator rephrases, rather than a silent misfire.
struct ResultHeaderView: View {
    let reading: String
    var body: some View {
        Text(reading)
            .font(Theme.sans(11, weight: .medium))
            .foregroundColor(Theme.dim)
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
            } else if answer.refusedClaims > 0 {
                Text("\(answer.refusedClaims) of \(answer.refusedClaims + measuredClaims.count) claims did not ground")
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
            }

            if !measuredClaims.isEmpty {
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

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                GroundingBadge(report.reportClass)
                Text("\(report.producer.model) · \(report.producer.tier) · \(report.producer.promptVersion)")
                    .font(Theme.mono(10)).foregroundColor(Theme.dim)
            }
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

// P6 — every rendered citation shows document · section (advisory) · chunk id; activating opens Library.
struct CitationRow: View {
    let citations: [Citation]
    var body: some View {
        Text("sources: " + citations.map(\.displayLabel).joined(separator: ", "))
            .font(Theme.mono(11)).foregroundColor(Theme.dim)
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

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(stageLabel).font(Theme.sans(13)).foregroundColor(Theme.muted)
            if !sources.isEmpty {
                Text("consulting \(sources.count) source\(sources.count == 1 ? "" : "s")…")
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
            }
        }
    }

    var stageLabel: String {
        switch stage {
        case "retrieved":  return "searching the corpus…"
        case "drafted":    return "drafting…"
        case "attributed": return "checking sources…"
        default:           return "asking…"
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

import SwiftUI

// L3.8 — the explainer form on the glass (docs/design/L3.8-explainer.md; wire: gates/L3.8/CONTRACT.md §1).
// An answer or report that carries `summary` + `body` spans renders as a short summary, a footnoted
// explanation, and a numbered source list — instead of the flat claim cards.
//
// What this view will and will not draw, by span (the shell never promotes anything):
//   factual · measured · cited     -> prose, followed by its footnote numbers
//   connective · measured          -> prose (glue; it asserts nothing new, so it may carry no footnote)
//   factual · unverified           -> NEVER prose. Its own block, marked UNVERIFIED, with the attempted
//                                     source so the operator can open it and judge (X8)
//   factual · unknown              -> NEVER shown as a sentence. Counted and declared as a gap (X5); an
//                                     ungrounded draft's words do not reach the reader as text
//   factual · measured · NO source -> not drawn as prose; flagged, because X1 forbids it on the wire
//   anything unrecognised          -> treated as factual and not measured (err toward "must be cited")
struct ExplainerView: View {
    let summary: [Span]
    let spans: [Span]
    @ObservedObject private var index = LibraryIndex.shared

    // One footnote number per distinct cited chunk, in order of first appearance — the summary leads, so
    // it numbers first. Only citations the view actually shows (measured prose, unverified blocks) count.
    private var footnotes: [Citation] {
        var seen = Set<String>()
        var out: [Citation] = []
        for s in summary + spans where s.isProse || s.isUnverified {
            for c in s.citations where !seen.contains(c.chunkID) {
                seen.insert(c.chunkID)
                out.append(c)
            }
        }
        return out
    }

    private var numbers: [String: Int] {
        var m: [String: Int] = [:]
        for (i, c) in footnotes.enumerated() { m[c.chunkID] = i + 1 }
        return m
    }

    private var unverified: [Span] { spans.filter(\.isUnverified) }
    private var unknownCount: Int { spans.filter(\.isGap).count }
    private var bareCount: Int { (summary + spans).filter(\.isBareMeasured).count }
    private var summaryHasGapNotice: Bool { summary.contains { !$0.isProse } }

    // With only a few grounded sentences the summary can be the explanation over again. Drawing the same
    // sentences twice helps nobody, so the summary is shown only when it is shorter than, or says
    // something differently from, the explanation. Nothing is hidden: every sentence is still on screen.
    private var summaryRepeatsBody: Bool {
        let bodyProse = spans.filter {
            $0.isProse && !($0.kind == "connective"
                && $0.text.trimmingCharacters(in: .whitespacesAndNewlines) == Self.attributionBoilerplate)
        }
        let sumProse = summary.filter(\.isProse)
        guard !sumProse.isEmpty, bodyProse.count <= 3 else { return false }
        let bodyTexts = Set(bodyProse.map { $0.text.trimmingCharacters(in: .whitespacesAndNewlines) })
        return sumProse.allSatisfy { bodyTexts.contains($0.text.trimmingCharacters(in: .whitespacesAndNewlines)) }
    }

    var body: some View {
        let nums = numbers
        VStack(alignment: .leading, spacing: 14) {
            if summary.contains(where: \.isProse) && !summaryRepeatsBody {
                section("SUMMARY") {
                    Text(prose(summary, nums))
                        .font(Theme.sans(14)).lineSpacing(4).textSelection(.enabled)
                        .fixedSize(horizontal: false, vertical: true)
                    if summaryHasGapNotice || unknownCount > 0 || !unverified.isEmpty {
                        // The shell's own words, never the wire's: a non-measured span is not prose here.
                        Text("Parts of this question could not be grounded in your documents — see below.")
                            .font(Theme.sans(11)).foregroundColor(Theme.amber)
                    }
                }
            }

            if spans.contains(where: \.isProse) {
                section(summaryRepeatsBody ? "ANSWER" : "EXPLANATION") {
                    Text(prose(spans, nums))
                        .font(Theme.sans(summaryRepeatsBody ? 14 : 13)).lineSpacing(4).textSelection(.enabled)
                        .fixedSize(horizontal: false, vertical: true)
                    if summaryRepeatsBody && (unknownCount > 0 || !unverified.isEmpty) {
                        Text("Parts of this question could not be grounded in your documents — see below.")
                            .font(Theme.sans(11)).foregroundColor(Theme.amber)
                    }
                }
            }

            if !unverified.isEmpty {
                section("UNVERIFIED — CHECK THE SOURCE YOURSELF") {
                    Text("The appliance found a passage for each statement below but could not confirm the "
                         + "passage supports it. They are not part of the answer.")
                        .font(Theme.sans(11)).foregroundColor(Theme.dim)
                    ForEach(unverified) { s in
                        HStack(alignment: .top, spacing: 6) {
                            Text("UNVERIFIED")
                                .font(Theme.mono(9, weight: .medium))
                                .padding(.horizontal, 5).padding(.vertical, 2)
                                .background(Theme.amber.opacity(0.2)).foregroundColor(Theme.amber)
                                .cornerRadius(3)
                            Text(marked(s, nums, color: Theme.muted))
                                .font(Theme.sans(12)).textSelection(.enabled)
                                .fixedSize(horizontal: false, vertical: true)
                        }
                    }
                }
            }

            if unknownCount > 0 {
                HStack(spacing: 6) {
                    Text("UNKNOWN")
                        .font(Theme.mono(9, weight: .medium))
                        .padding(.horizontal, 5).padding(.vertical, 2)
                        .background(Theme.amber.opacity(0.2)).foregroundColor(Theme.amber)
                        .cornerRadius(3)
                    Text("\(unknownCount) further point\(unknownCount == 1 ? "" : "s") could not be grounded in "
                         + "your documents and \(unknownCount == 1 ? "is" : "are") not shown.")
                        .font(Theme.sans(11)).foregroundColor(Theme.muted)
                }
            }

            if bareCount > 0 {
                Text("⚠ \(bareCount) statement\(bareCount == 1 ? "" : "s") arrived marked as grounded but with "
                     + "no source, and \(bareCount == 1 ? "was" : "were") not shown — report this")
                    .font(Theme.sans(11)).foregroundColor(Theme.amber)
            }

            if !footnotes.isEmpty {
                section("SOURCES") {
                    ForEach(Array(footnotes.enumerated()), id: \.offset) { i, c in
                        HStack(alignment: .top, spacing: 6) {
                            Text("[\(i + 1)]")
                                .font(Theme.mono(11, weight: .medium)).foregroundColor(Theme.teal)
                                .frame(width: 30, alignment: .trailing)
                            CitationCard(citation: c, chunk: index.chunk(c.chunkID))
                        }
                    }
                }
            }
        }
    }

    @ViewBuilder
    private func section<Content: View>(_ title: String, @ViewBuilder _ content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(title).font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)
            content()
        }
    }

    // The appliance closes every explanation with one fixed connective sentence saying the facts above
    // come from the cited material (services/agent/explain.go, synthesizeGlueCandidate). The numbered
    // source list directly below the prose says exactly that, so the sentence is not drawn — this one
    // exact sentence, matched whole; any other connective span is prose like the rest.
    private static let attributionBoilerplate =
        "The measured facts above are drawn directly from the cited corpus material."

    // Prose spans, in wire order, each followed by its footnote numbers.
    private func prose(_ list: [Span], _ nums: [String: Int]) -> AttributedString {
        var out = AttributedString()
        for s in list where s.isProse {
            if s.kind == "connective",
               s.text.trimmingCharacters(in: .whitespacesAndNewlines) == Self.attributionBoilerplate { continue }
            out += marked(s, nums, color: Theme.text)
            out += AttributedString(" ")
        }
        return out
    }

    private func marked(_ s: Span, _ nums: [String: Int], color: Color) -> AttributedString {
        var t = AttributedString(s.text.trimmingCharacters(in: .whitespacesAndNewlines))
        t.foregroundColor = color
        for n in Set(s.citations.compactMap { nums[$0.chunkID] }).sorted() {
            var m = AttributedString(" [\(n)]")
            m.font = Theme.mono(10, weight: .medium)
            m.foregroundColor = Theme.teal
            t += m
        }
        return t
    }
}

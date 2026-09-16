import SwiftUI
import AppKit
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444), no longer transitively re-exported by SwiftUI

// superConductor operator app — L5, first cut: the ASK surface, working end to end.
//
// One surface, honestly. Library / System / Provision are NOT here as dead tabs — absence is
// the only honest representation of absence (docs/03-METHOD.md). They arrive as their own cuts.
//
// The dark, legible resting state is the default (docs/02 §D-L5): offline is not an error, every
// answer shows its provenance, and a NOT-GROUNDED answer is shown as such, never as sourced.

// `swift run` launches a bare SwiftPM executable, not a bundled .app — without a bundle/Info.plist
// macOS treats a SwiftUI app as a background accessory: the window may never surface or take focus.
// This delegate forces the process to be a regular, foreground UI app at launch so the window
// actually appears and comes to front. (A bundled .app would carry this in its Info.plist instead.)
final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
        // Bring up the appliance: register the superd + recovery LaunchAgents (§2.3). The app IS the
        // appliance — launching it anchors superd (which spawns scd) and the recovery lifeboat. Idempotent
        // and non-fatal; the shell stays a usable Ask client even if registration is deferred for approval.
        Anchors.register()
    }
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}

@main
struct SuperConductorApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) var delegate

    var body: some Scene {
        WindowGroup("superConductor") {
            // Two tabs, because there are two surfaces. Library / System / Provision-history are
            // NOT here as dead tabs — absence is the only honest representation of absence
            // (docs/03-METHOD.md). They arrive as their own cuts.
            TabView {
                AskView()
                    .tabItem { Label("Ask", systemImage: "magnifyingglass") }
                    .tag(0)
                ProvisionView()
                    .tabItem { Label("Provision", systemImage: "square.and.arrow.down") }
                    .tag(1)
            }
            .frame(minWidth: 640, minHeight: 480)
            .preferredColorScheme(.dark)
        }
    }
}

@MainActor
final class AskModel: ObservableObject {
    @Published var question = ""
    @Published var answer: Answer?    // the authoritative terminal envelope
    @Published var error: String?
    @Published var busy = false

    // Phase B / B6's progress lane (ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md) — SOURCES CONSULTED, kept
    // deliberately separate from `answer.claims` (CLAIMS ASSERTED) rather than merged into one list: the
    // directive's own framing ("UI renders progress distinct from answer") is about not letting "the
    // appliance looked at this" read as "the appliance is asserting this." `sources`/`stage`/`guardVerdict`
    // are progress; only `answer` is ever rendered as the answer of record.
    @Published var stage: String?
    @Published var sources: [ProgressSource] = []
    @Published var guardVerdict: ProgressGuardVerdict?

    func submit() {
        let q = question.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty, !busy else { return }
        busy = true; error = nil; answer = nil
        stage = nil; sources = []; guardVerdict = nil

        Task {
            do {
                let run = try RunHandle.discover()
                self.answer = try await AskStream.ask(q, on: run) { [weak self] progress in
                    Task { @MainActor in
                        guard let self else { return }
                        switch progress {
                        case .stage(let s): self.stage = s
                        case .source(let s): self.sources.append(s)
                        case .guardVerdict(let g): self.guardVerdict = g
                        case .adjudication: break  // status only; the terminal `result` is what renders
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
                TextField("Ask across your intel…", text: $m.question, onCommit: m.submit)
                    .textFieldStyle(.roundedBorder)
                    .disabled(m.busy)
                Button(m.busy ? "…" : "Ask", action: m.submit)
                    .disabled(m.busy || m.question.isEmpty)
            }

            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    if let err = m.error {
                        Text(err)
                            .font(.callout)
                            .foregroundColor(.orange)
                            .textSelection(.enabled)
                    } else if let a = m.answer {
                        AnswerView(answer: a)
                        // SOURCES CONSULTED — B6's progress lane, rendered as its own section, visually
                        // distinct from the claims above: consulting a chunk is not asserting it.
                        if !m.sources.isEmpty {
                            SourcesConsultedView(sources: m.sources, guardVerdict: m.guardVerdict)
                        }
                    } else if m.busy {
                        ProgressLaneView(stage: m.stage, sources: m.sources)
                    } else if !m.busy {
                        Text("Answers are grounded in your corpus and cited, or marked NOT GROUNDED. Never a fabricated source.")
                            .font(.callout).foregroundColor(.secondary)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
        }
        .padding()
    }
}

struct AnswerView: View {
    let answer: Answer

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            // The origin footer: model + tier + prompt version (docs/07 §4). Provenance always
            // visible — the operator always knows who produced this and how.
            HStack(spacing: 8) {
                classChip(answer.answerClass)
                Text("\(answer.producer.model) · \(answer.producer.tier) · \(answer.producer.promptVersion)")
                    .font(.caption2).foregroundColor(.secondary)
            }

            // B7 (ops/DEPLOY-WINDOW-RECORD-2026-09-10.md, the rifle glass-drill FAIL): the server now sends
            // claims[] measured-only, but this view does not TRUST that alone — an ungrounded claim's text
            // must never render as a sentence under any styling, so the render loop below is filtered here
            // too rather than gated on `c.claimClass` inside an unfiltered ForEach. A classChip beside the
            // text was not a defense: it labeled the sentence "NOT GROUNDED" and showed it anyway, which is
            // exactly what the operator saw served as the answer.
            let measuredClaims = (answer.claims ?? []).filter { $0.claimClass == .measured }

            // B3's deliberate refusal notice: every claim refused is a DISTINCT signal from an ordinary
            // partial answer — surfaced explicitly rather than left for the operator to infer from an
            // all-ungrounded-looking claims list (closes the andrew-bolton silence).
            //
            // The "N of M" total is refusedClaims + measuredClaims.count, NOT claims.count: claims[] is
            // measured-only post-B7, so the served array's own length is no longer "how many were proposed."
            if answer.refusal {
                Text("⚠ deliberate refusal — nothing in this answer grounded")
                    .font(.callout).foregroundColor(.orange)
            } else if answer.refusedClaims > 0 {
                Text("\(answer.refusedClaims) of \(answer.refusedClaims + measuredClaims.count) claims did not ground")
                    .font(.caption2).foregroundColor(.secondary)
            }

            if !measuredClaims.isEmpty {
                ForEach(measuredClaims) { c in
                    VStack(alignment: .leading, spacing: 3) {
                        HStack(alignment: .top, spacing: 6) {
                            classChip(c.claimClass)
                            Text(c.text).textSelection(.enabled)
                        }
                        if !c.citations.isEmpty {
                            // Minimal rendering — doc_id/store are citation-grade; section is ALWAYS
                            // marked advisory (B2 constraint) rather than shown as if equally reliable.
                            // The full doc+section+store badge with section behind disclosure is app-side
                            // follow-up work, not done in this pass.
                            Text("sources: " + c.citations.map(\.displayLabel).joined(separator: ", "))
                                .font(.caption2).foregroundColor(.secondary)
                        } else {
                            // Should never happen — grounding drops a measured claim with no
                            // citation server-side. Surfaced loudly if it ever reaches the UI.
                            Text("⚠ measured with no source — report this")
                                .font(.caption2).foregroundColor(.orange)
                        }
                    }
                }
            } else if let body = answer.body {
                Text(body).textSelection(.enabled)
            }
        }
    }

    @ViewBuilder
    func classChip(_ c: ProvenanceClass) -> some View {
        Text(c.label)
            .font(.system(size: 10, weight: .bold))
            .padding(.horizontal, 5).padding(.vertical, 2)
            .background(color(c).opacity(0.25))
            .foregroundColor(color(c))
            .cornerRadius(3)
    }

    func color(_ c: ProvenanceClass) -> Color {
        switch c {
        case .measured:   return .green
        case .inferred:   return .yellow
        case .computed:   return .cyan
        case .ungrounded: return .orange
        }
    }
}

// ProgressLaneView — B6's progress lane WHILE GENERATING (ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md):
// the coarse stage marker plus sources consulted so far, arriving before the answer of record. Never
// renders claim/draft text — only chunk identity + the corpus's own (already-trusted) text, which is why
// this is safe to show as it streams, unlike the old `token` channel B1 deleted.
struct ProgressLaneView: View {
    let stage: String?
    let sources: [ProgressSource]

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Text(stageLabel).font(.callout).foregroundColor(.secondary)
            if !sources.isEmpty {
                Text("consulting \(sources.count) source\(sources.count == 1 ? "" : "s")…")
                    .font(.caption2).foregroundColor(.secondary)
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

// SourcesConsultedView — B6's progress lane AFTER the answer arrives: which corpus chunks the answer
// actually cites (post-attribution only — never a chunk the funnel merely retrieved and discarded) plus
// the guard's verdict. A SEPARATE section from AnswerView's claims, deliberately: consulting a source is
// not asserting it, and the two must never visually blur into one list (the directive's own framing).
struct SourcesConsultedView: View {
    let sources: [ProgressSource]
    let guardVerdict: ProgressGuardVerdict?

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Divider()
            HStack(spacing: 6) {
                Text("SOURCES CONSULTED")
                    .font(.system(size: 10, weight: .bold))
                    .foregroundColor(.secondary)
                if let g = guardVerdict, g.flagged {
                    Text("flagged: \((g.categories ?? []).joined(separator: ", "))")
                        .font(.caption2).foregroundColor(.orange)
                }
            }
            ForEach(sources) { s in
                VStack(alignment: .leading, spacing: 1) {
                    Text(sourceLabel(s)).font(.caption).bold()
                    Text(s.text).font(.caption2).foregroundColor(.secondary).lineLimit(2)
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

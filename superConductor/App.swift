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
    @Published var live = ""          // provisional token stream — never rendered as sourced
    @Published var answer: Answer?    // the authoritative terminal envelope
    @Published var error: String?
    @Published var busy = false

    func submit() {
        let q = question.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty, !busy else { return }
        busy = true; error = nil; answer = nil; live = ""

        Task {
            do {
                let run = try RunHandle.discover()
                let a = try await AskStream.ask(q, on: run) { [weak self] tok in
                    Task { @MainActor in self?.live += tok }
                }
                self.answer = a
                self.live = ""        // the terminal envelope replaces the provisional stream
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
                    } else if !m.live.isEmpty {
                        // Provisional generation — explicitly marked, never shown as sourced.
                        VStack(alignment: .leading, spacing: 4) {
                            Text("generating… (provisional, not yet grounded)")
                                .font(.caption2).foregroundColor(.secondary)
                            Text(m.live).foregroundColor(.secondary)
                        }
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

            if let claims = answer.claims, !claims.isEmpty {
                ForEach(claims) { c in
                    VStack(alignment: .leading, spacing: 3) {
                        HStack(alignment: .top, spacing: 6) {
                            classChip(c.claimClass)
                            Text(c.text).textSelection(.enabled)
                        }
                        if !c.citations.isEmpty {
                            Text("sources: " + c.citations.joined(separator: ", "))
                                .font(.caption2).foregroundColor(.secondary)
                        } else if c.claimClass == .measured {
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

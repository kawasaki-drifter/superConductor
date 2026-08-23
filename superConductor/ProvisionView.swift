import SwiftUI
import AppKit
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444), no longer transitively re-exported by SwiftUI

// The Provision surface (L5.5) — corpus in, then dark. One tab, five states, nothing else.
//
// The state machine IS the honesty here: every phase renders what is true at that moment and
// nothing that is not. There is no "ready" state before a directory is chosen, no progress bar
// with an invented percentage, and `.dark` is reported as an ACKNOWLEDGEMENT because that is all
// the daemon does — it takes no network action, so a UI that claimed it severed something would be
// claiming an act that never happened.
//
// The confirmation before going dark is the one place this surface deliberately slows the operator
// down: the physical act (disconnect the provisioning network) is theirs, not the appliance's, and
// the dialog says so rather than implying the button does it.

@MainActor
final class ProvisionModel: ObservableObject {
    enum Phase: Equatable {
        case idle
        case selected(String)   // path chosen, not yet ingested
        case ingesting
        case ingested(String)   // staging path, ready to go dark
        case restarting
        case ready
        case failed(String)
    }

    @Published var phase: Phase = .idle
    @Published var showDarkConfirm = false

    func selectCorpus() {
        let panel = NSOpenPanel()
        panel.title = "Select corpus directory"
        panel.message = "Choose the directory containing the documents to ingest."
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.canCreateDirectories = false
        if panel.runModal() == .OK, let url = panel.url {
            phase = .selected(url.path)
        }
    }

    func ingest() {
        guard case .selected(let path) = phase else { return }
        phase = .ingesting
        Task {
            do {
                let run = try RunHandle.discover()
                let result = try await ProvisionAPI.ingest(corpusDir: path, on: run)
                phase = .ingested(result.staging)
            } catch {
                phase = .failed("\(error)")
            }
        }
    }

    func goingDark() {
        Task {
            do {
                let run = try RunHandle.discover()
                try await ProvisionAPI.dark(on: run)
                phase = .restarting
                _ = try await ProvisionAPI.waitForRestart()
                phase = .ready
            } catch {
                phase = .failed("\(error)")
            }
        }
    }

    // The failure path's only exit. It returns to `.idle` rather than to the previously selected
    // path: a refusal may have been about that directory, and re-offering it as if it were still
    // good is how an operator retries the same mistake.
    func reset() { phase = .idle }
}

struct ProvisionView: View {
    @StateObject private var m = ProvisionModel()

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            // Header
            VStack(alignment: .leading, spacing: 4) {
                Text("Provision")
                    .font(.title2).bold()
                Text("Ingest your corpus while briefly online, then go dark.")
                    .font(.callout).foregroundColor(.secondary)
            }

            Divider()

            // Phase-specific content
            switch m.phase {

            case .idle:
                VStack(alignment: .leading, spacing: 12) {
                    Text("No corpus selected.")
                        .foregroundColor(.secondary)
                    Button("Select corpus directory…") { m.selectCorpus() }
                }

            case .selected(let path):
                VStack(alignment: .leading, spacing: 12) {
                    Label(path, systemImage: "folder")
                        .font(.callout).foregroundColor(.secondary)
                        .lineLimit(2)
                    HStack {
                        Button("Change…") { m.selectCorpus() }
                        Button("Ingest") { m.ingest() }
                            .buttonStyle(.borderedProminent)
                    }
                }

            case .ingesting:
                HStack(spacing: 10) {
                    ProgressView().scaleEffect(0.8)
                    Text("Ingesting corpus…").foregroundColor(.secondary)
                }

            case .ingested:
                VStack(alignment: .leading, spacing: 16) {
                    Label("Corpus ingested.", systemImage: "checkmark.circle")
                        .foregroundColor(.green)
                    Text("Confirm the appliance is now air-gapped, then go dark.")
                        .font(.callout).foregroundColor(.secondary)
                    Button("Go Dark") { m.showDarkConfirm = true }
                        .buttonStyle(.borderedProminent)
                        .tint(.orange)
                }
                .confirmationDialog("Going dark", isPresented: $m.showDarkConfirm,
                                    titleVisibility: .visible) {
                    Button("Go Dark", role: .destructive) { m.goingDark() }
                    Button("Cancel", role: .cancel) {}
                } message: {
                    Text("The appliance will acknowledge dark state. Disconnect from the " +
                         "provisioning network before continuing.")
                }

            case .restarting:
                HStack(spacing: 10) {
                    ProgressView().scaleEffect(0.8)
                    Text("Restarting appliance…").foregroundColor(.secondary)
                }

            case .ready:
                Label("Ready. The corpus is live — switch to Ask for your first question.",
                      systemImage: "checkmark.circle.fill")
                    .foregroundColor(.green)

            case .failed(let msg):
                VStack(alignment: .leading, spacing: 8) {
                    Label("Failed.", systemImage: "xmark.circle")
                        .foregroundColor(.orange)
                    Text(msg)
                        .font(.callout).foregroundColor(.secondary)
                        .textSelection(.enabled)
                    Button("Try again") { m.reset() }
                }
            }

            Spacer()
        }
        .padding()
        .frame(minWidth: 400, minHeight: 300)
    }
}

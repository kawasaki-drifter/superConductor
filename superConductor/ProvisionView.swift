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
        case ready
        case failed(String)
    }

    @Published var phase: Phase = .idle
    @Published var showDarkConfirm = false
    // Polled separately from `ingest()`'s own request (24INGEST-P6): a PDF corpus can take Docling tens
    // of minutes, during which `.ingesting` was previously one indeterminate spinner. nil renders as the
    // same spinner it always was — a box with no progress to report yet, or an older daemon with no
    // /v1/provision/progress route, degrades to exactly today's behavior rather than a broken view.
    @Published var currentProgress: IngestProgress?
    private var pollTask: Task<Void, Never>?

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
        currentProgress = nil
        Task {
            do {
                let run = try RunHandle.discover()
                startPolling(on: run)
                let result = try await ProvisionAPI.ingest(corpusDir: path, on: run)
                pollTask?.cancel()
                phase = .ingested(result.staging)
            } catch {
                pollTask?.cancel()
                phase = .failed("\(error)")
            }
        }
    }

    // Polls GET /v1/provision/progress on a fixed interval while the ingest request above is in flight.
    // This Task is independent of `ingest()`'s own request Task, and of the view: neither disappearing
    // (a tab switch) nor this poll loop being cancelled at completion above stops the ingest itself — the
    // daemon keeps running it server-side regardless (the operator can leave the window, per 24INGEST-P6's
    // acceptance). A poll failure just leaves `currentProgress` at its last known value; it never turns
    // into a `.failed` phase, since the ingest's own request is the only source of truth for that.
    private func startPolling(on run: RunHandle) {
        pollTask?.cancel()
        pollTask = Task {
            while !Task.isCancelled {
                if let p = await ProvisionAPI.progress(on: run) {
                    currentProgress = p
                }
                try? await Task.sleep(nanoseconds: 1_500_000_000)
            }
        }
    }

    func goingDark() {
        Task {
            do {
                let run = try RunHandle.discover()
                try await ProvisionAPI.dark(on: run)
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

    // States what is actually known right now, nothing invented: with no progress yet (or an older
    // daemon that never answers /v1/provision/progress), the honest statement is "ingesting corpus", not
    // a fabricated document count.
    private var ingestingHeadline: String {
        guard let p = m.currentProgress, let index = p.index, let total = p.total, total > 0 else {
            return "Ingesting corpus…"
        }
        let file = p.file.map { " (\($0))" } ?? ""
        return "Ingesting document \(index) of \(total)\(file)…"
    }

    private var corpusStepDone: Bool {
        switch m.phase {
        case .ingested, .ready: return true
        default: return false
        }
    }
    private var darkStepDone: Bool {
        if case .ready = m.phase { return true }
        return false
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 20) {
            // Header
            VStack(alignment: .leading, spacing: 4) {
                Text("Provision")
                    .font(.title2).bold()
                Text("Three steps: Loadout, then Corpus, then Go dark.")
                    .font(.callout).foregroundColor(.secondary)
            }

            // P9 — three attested steps. Loadout's own per-step attestation is an H-L57-1 hole (no wire
            // field exists) — this reads "provisioned", not "attested", since that is what is actually
            // knowable today: the verbs answer at all only once a loadout is wired server-side.
            HStack(spacing: 6) {
                Label("Loadout provisioned", systemImage: "checkmark.circle.fill")
                    .foregroundColor(.green).font(.caption)
                Image(systemName: "chevron.right").foregroundColor(.secondary).font(.caption2)
                Label("Corpus", systemImage: corpusStepDone ? "checkmark.circle.fill" : "circle")
                    .foregroundColor(corpusStepDone ? .green : .secondary).font(.caption)
                Image(systemName: "chevron.right").foregroundColor(.secondary).font(.caption2)
                Label("Go dark", systemImage: darkStepDone ? "checkmark.circle.fill" : "circle")
                    .foregroundColor(darkStepDone ? .green : .secondary).font(.caption)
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
                VStack(alignment: .leading, spacing: 10) {
                    HStack(spacing: 10) {
                        ProgressView().scaleEffect(0.8)
                        Text(ingestingHeadline).foregroundColor(.secondary)
                    }
                    // A PDF corpus can take Docling tens of minutes; per-document progress (24INGEST-P6)
                    // replaces the indeterminate wait with what is actually true right now. Absent (nil,
                    // or a daemon too old to serve /v1/provision/progress) renders as just the line above —
                    // the same honest "no progress bar with an invented percentage" rule this view already
                    // follows, extended to a signal that may not exist rather than faked when it doesn't.
                    if let total = m.currentProgress?.total, total > 0 {
                        ProgressView(value: Double(m.currentProgress?.index ?? 0), total: Double(total))
                    }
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

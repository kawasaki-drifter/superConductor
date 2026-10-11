import SwiftUI
import AppKit
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444), no longer transitively re-exported by SwiftUI

// The Provision surface (L5.5, restyled ROUND 2 into the L5.7 shell's three-numbered-step-card shape).
// Loadout → Corpus → Go dark. The state machine IS the honesty here: every phase renders what is true at
// that moment and nothing that is not. There is no "ready" state before a directory is chosen, no
// progress bar with an invented percentage, and `.dark` is reported as an ACKNOWLEDGEMENT because that is
// all the daemon does — it takes no network action, so a UI that claimed it severed something would be
// claiming an act that never happened.
//
// The confirmation before going dark is the one place this surface deliberately slows the operator down:
// the physical act (disconnect the provisioning network) is theirs, not the appliance's, and the dialog
// says so rather than implying the button does it. ROUND 2 keeps that dialog as the actual confirmation
// gate — P9 says going dark "reads as one-way", not that the confirmation step must be removed (that
// instruction is P7 zeroize's, named explicitly there and nowhere else) — but the band's copy is now
// always visible above the button rather than only inside the dialog, so the irreversibility is stated
// before the operator ever taps anything.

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
    @Published var showIngestConfirm = false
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
                phase = .failed(plainError(error))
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
                phase = .failed(plainError(error))
            }
        }
    }

    // The failure path's only exit. It returns to `.idle` rather than to the previously selected
    // path: a refusal may have been about that directory, and re-offering it as if it were still
    // good is how an operator retries the same mistake.
    func reset() { phase = .idle }
}

struct ProvisionView: View {
    @ObservedObject var appliance: ApplianceState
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

    private var stagingPath: String? {
        switch m.phase {
        case .ingested(let p): return p
        default: return nil
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            Text("Provision").font(Theme.sans(18, weight: .semibold)).foregroundColor(Theme.text)
            Text("Three steps: Loadout, then Corpus, then Go dark.")
                .font(Theme.sans(12)).foregroundColor(Theme.muted)

            if case .failed(let msg) = m.phase {
                HStack(alignment: .top, spacing: 8) {
                    Text("FAILED").font(Theme.mono(11, weight: .medium)).foregroundColor(Theme.red)
                    Text(msg).font(Theme.sans(12)).foregroundColor(Theme.muted).textSelection(.enabled)
                    Spacer()
                    Button("Try again") { m.reset() }
                }
                .padding(10)
                .background(Theme.red.opacity(0.1))
                .cornerRadius(6)
            }

            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    loadoutCard
                    corpusCard
                    goDarkBand
                }
            }
        }
        .padding(20)
        .background(Theme.ground)
    }

    // Step 1 — per-step attestation is an H-L57-1 hole (no wire field); model NAMES are real (/v1/roster).
    private var loadoutCard: some View {
        stepCard(number: 1, title: "Loadout", done: true) {
            VStack(alignment: .leading, spacing: 6) {
                if appliance.roster.isEmpty {
                    Text("The model loadout was installed with this appliance.")
                        .font(Theme.sans(12)).foregroundColor(Theme.dim)
                } else {
                    ForEach(appliance.roster) { row in
                        HStack {
                            Text(row.capability).font(Theme.sans(11)).foregroundColor(Theme.muted)
                                .frame(width: 100, alignment: .leading)
                            Text(row.name).font(Theme.mono(11)).foregroundColor(Theme.text)
                            Spacer()
                            if ShellFlags.showUnwired {
                                Text("digest —").font(Theme.mono(10)).foregroundColor(Theme.dim)
                            }
                        }
                    }
                }
                if ShellFlags.showUnwired {
                    Text("Per-model digest/attestation await H-L57-1.")
                        .font(Theme.sans(10)).foregroundColor(Theme.dim)
                }
            }
        }
    }

    // Step 2 — source/staging path are real (client-chosen / server-returned); attestation/store are
    // H-L57-1 holes.
    private var corpusCard: some View {
        stepCard(number: 2, title: "Corpus", done: corpusStepDone) {
            VStack(alignment: .leading, spacing: 10) {
                switch m.phase {
                case .idle:
                    HStack {
                        Text("No new corpus selected. The corpus already on this appliance stays in "
                             + "use until you ingest another.")
                            .font(Theme.sans(12)).foregroundColor(Theme.dim)
                        Spacer()
                        Button("Select corpus directory…") { m.selectCorpus() }
                    }

                case .selected(let path):
                    detailRow("source", path)
                    HStack {
                        Button("Change…") { m.selectCorpus() }
                        // Ingest REPLACES the whole served corpus and destroys the one it supersedes
                        // (cmd/scd/provision_ingest.go), and reads only the files directly inside the
                        // chosen folder (ingestion/ingest.py) — so it is confirmed, in those words, the
                        // same way Go Dark is. One un-confirmed click here could replace a provisioned
                        // corpus with whatever two files sat at the top of the wrong folder.
                        Button("Ingest…") { m.showIngestConfirm = true }
                            .buttonStyle(.borderedProminent).tint(Theme.teal)
                            .confirmationDialog("Replace the corpus?", isPresented: $m.showIngestConfirm,
                                                titleVisibility: .visible) {
                                Button("Replace the corpus and ingest", role: .destructive) { m.ingest() }
                                Button("Cancel", role: .cancel) {}
                            } message: {
                                Text("Ingesting replaces the whole corpus this appliance answers from. "
                                     + "The current corpus is destroyed once the new one is ready. Only "
                                     + "files directly inside the chosen folder are read — subfolders are "
                                     + "skipped. A large corpus takes more than an hour.")
                            }
                    }

                case .ingesting:
                    HStack(spacing: 10) {
                        ProgressView().scaleEffect(0.7)
                        Text(ingestingHeadline).font(Theme.sans(12)).foregroundColor(Theme.muted)
                    }
                    if let total = m.currentProgress?.total, total > 0 {
                        ProgressView(value: Double(m.currentProgress?.index ?? 0), total: Double(total))
                            .tint(Theme.teal)
                    }

                case .ingested(let staging):
                    detailRow("taken-in", staging)
                    if ShellFlags.showUnwired { detailRow("attestation", "—") }
                    Label("Corpus ingested.", systemImage: "checkmark.circle")
                        .font(Theme.sans(12)).foregroundColor(Theme.teal)

                case .ready:
                    if let staging = stagingPath { detailRow("taken-in", staging) }
                    if ShellFlags.showUnwired { detailRow("attestation", "—") }
                    Label("Corpus ingested.", systemImage: "checkmark.circle")
                        .font(Theme.sans(12)).foregroundColor(Theme.teal)

                case .failed:
                    Text("Corpus step did not complete.").font(Theme.sans(12)).foregroundColor(Theme.dim)
                }
            }
        }
    }

    // Step 3 — the Go-dark band. Its one-way copy is always visible, not hidden behind the dialog; the
    // dialog itself remains the confirmation gate for the irreversible act.
    private var goDarkBand: some View {
        stepCard(number: 3, title: "Go dark", done: darkStepDone) {
            VStack(alignment: .leading, spacing: 10) {
                Text("This step is one-way. The appliance acknowledges dark state; it takes no network "
                     + "action of its own — disconnecting from the provisioning network is a physical act "
                     + "you perform.")
                    .font(Theme.sans(11)).foregroundColor(Theme.muted)
                Text("Available once step 2 has completed in this session.")
                    .font(Theme.sans(10)).foregroundColor(Theme.dim)

                if darkStepDone {
                    Label("Dark. The corpus is live — switch to Ask for your first question.",
                          systemImage: "checkmark.circle.fill")
                        .font(Theme.sans(12)).foregroundColor(Theme.teal)
                } else {
                    Button("Go Dark") { m.showDarkConfirm = true }
                        .buttonStyle(.borderedProminent)
                        .tint(Theme.amber)
                        .disabled(!corpusStepDone)
                        .confirmationDialog("Going dark", isPresented: $m.showDarkConfirm,
                                            titleVisibility: .visible) {
                            Button("Go Dark", role: .destructive) { m.goingDark() }
                            Button("Cancel", role: .cancel) {}
                        } message: {
                            Text("The appliance will acknowledge dark state. Disconnect from the " +
                                 "provisioning network before continuing.")
                        }
                }
            }
        }
    }

    private func detailRow(_ label: String, _ value: String) -> some View {
        HStack(alignment: .top, spacing: 6) {
            Text(label).font(Theme.sans(10, weight: .medium)).foregroundColor(Theme.dim)
                .frame(width: 70, alignment: .leading)
            Text(value).font(Theme.mono(11)).foregroundColor(Theme.muted)
                .textSelection(.enabled).lineLimit(2)
        }
    }

    @ViewBuilder
    private func stepCard<Content: View>(number: Int, title: String, done: Bool,
                                          @ViewBuilder content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                ZStack {
                    Circle().fill(done ? Theme.teal.opacity(0.2) : Theme.raised)
                    Text(done ? "✓" : "\(number)")
                        .font(Theme.mono(11, weight: .medium))
                        .foregroundColor(done ? Theme.teal : Theme.muted)
                }
                .frame(width: 22, height: 22)
                Text(title).font(Theme.sans(13, weight: .semibold)).foregroundColor(Theme.text)
            }
            content()
        }
        .padding(14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Theme.panel)
        .cornerRadius(8)
    }
}

import SwiftUI
import AppKit
import Combine   // @Published/ObservableObject: explicit under MEMBER_IMPORT_VISIBILITY (SE-0444)

// The Code surface (L5.8, docs/design/L3.9-L5.8-code-surface.md S1-S8). A workspace agent, not a
// mode of Ask: the operator points at a folder outside the seal, the agent works in a mirror it
// never sees directly, and nothing reaches the folder except an explicit apply (C6). Every control
// here is built from what the server actually serves — no typed path, no typed command, no second
// window (S7/S8).

@MainActor
final class CodeModel: ObservableObject {
    // S1 — the rail entry's own gate. Polled independently of ApplianceState so this file stays
    // self-contained (new file, per this round's rule against touching shared files more than a hunk).
    @Published var serving = false
    private var pollTask: Task<Void, Never>?

    @Published var status: CodeStatus?
    @Published var workspaceBusy = false
    @Published var workspaceError: String?

    @Published var task = ""
    @Published var busy = false
    @Published var liveLines: [CodeLiveLine] = []
    @Published var result: CodeResult?
    @Published var taskError: String?

    @Published var selectedFiles: Set<String> = []
    @Published var applyBusy = false
    @Published var lastApply: ApplyResult?
    @Published var applyError: String?

    @Published var checkBusy: String?
    @Published var checkRuns: [CodeCheckResult] = []
    @Published var checkError: String?

    @Published var filePane: FilePaneState?
    @Published var filePaneBusy = false
    @Published var filePaneError: String?

    private var session: String { status?.session ?? "" }

    func start() {
        pollTask?.cancel()
        pollTask = Task {
            while !Task.isCancelled {
                await refreshStatus()
                try? await Task.sleep(nanoseconds: 3_000_000_000)
            }
        }
    }

    func stop() { pollTask?.cancel() }

    func refreshStatus() async {
        guard let run = try? RunHandle.discover() else { serving = false; return }
        guard let s = try? await CodeAPI.status(on: run) else { serving = false; return }
        status = s
        serving = s.serving
    }

    func chooseWorkspace() {
        let panel = NSOpenPanel()
        panel.title = "Choose a workspace folder"
        panel.message = "Pick the project folder the agent will work in. It stays outside the seal."
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.allowsMultipleSelection = false
        panel.canCreateDirectories = false
        guard panel.runModal() == .OK, let url = panel.url else { return }
        openWorkspace(url.path)
    }

    private func openWorkspace(_ path: String) {
        workspaceBusy = true; workspaceError = nil
        result = nil; liveLines = []; selectedFiles = []; lastApply = nil; checkRuns = []
        Task {
            defer { workspaceBusy = false }
            do {
                let run = try RunHandle.discover()
                _ = try await CodeAPI.openWorkspace(path: path, on: run)
                await refreshStatus()
            } catch {
                workspaceError = plainError(error)
            }
        }
    }

    func submitTask() {
        let t = task.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !t.isEmpty, !busy else { return }
        busy = true; taskError = nil; result = nil; liveLines = []
        Task {
            defer { busy = false }
            do {
                let run = try RunHandle.discover()
                self.result = try await CodeStream.task(t, on: run) { [weak self] progress in
                    Task { @MainActor in
                        guard let self else { return }
                        self.liveLines.append(CodeLiveLine(text: Self.wording(progress)))
                    }
                }
                self.task = ""
                self.selectedFiles = Set((self.result?.changeSet?.files ?? []).map(\.path))
            } catch {
                self.taskError = plainError(error)
            }
            await refreshStatus()
        }
    }

    private static func wording(_ event: CodeProgressEvent) -> String {
        switch event {
        case .stage(let s):
            switch s {
            case "planning": return "planning"
            case "reading":  return "reading"
            case "editing":  return "editing"
            case "checking": return "checking"
            case "result":   return "finishing"
            default:         return s
            }
        case .tool(let t):
            switch t.tool {
            case "list":      return "listed `\(t.path)`"
            case "read":      return "read `\(t.path)`"
            case "search":    return "searched `\(t.path)`"
            case "edit":      return "edited `\(t.path)`: \(t.outcome)"
            case "run_check": return "ran a check: \(t.outcome)"
            default:          return "\(t.tool) `\(t.path)`: \(t.outcome)"
            }
        }
    }

    func toggleFile(_ path: String) {
        if selectedFiles.contains(path) { selectedFiles.remove(path) } else { selectedFiles.insert(path) }
    }

    func applySelected() {
        guard let cs = result?.changeSet, !selectedFiles.isEmpty, !applyBusy else { return }
        applyBusy = true; applyError = nil
        Task {
            defer { applyBusy = false }
            do {
                let run = try RunHandle.discover()
                lastApply = try await CodeAPI.apply(session: session, changeSet: cs.id,
                                                     files: Array(selectedFiles), on: run)
            } catch {
                applyError = plainError(error)
            }
        }
    }

    // S5's "Discard" — a local act only: nothing on the wire undoes a proposal that was never
    // applied, so discarding just stops the shell from offering it.
    func discardChangeSet() {
        result = nil
        selectedFiles = []
    }

    func revertLastApply() {
        guard let applyID = lastApply?.applyID, !applyID.isEmpty, !applyBusy else { return }
        applyBusy = true; applyError = nil
        Task {
            defer { applyBusy = false }
            do {
                let run = try RunHandle.discover()
                lastApply = try await CodeAPI.revert(applyID: applyID, on: run)
            } catch {
                applyError = plainError(error)
            }
        }
    }

    func runCheck(_ checkID: String) {
        guard checkBusy == nil else { return }
        checkBusy = checkID; checkError = nil
        Task {
            defer { checkBusy = nil }
            do {
                let run = try RunHandle.discover()
                let r = try await CodeAPI.check(session: session, checkID: checkID, target: nil, on: run)
                checkRuns.insert(r, at: 0)
            } catch {
                checkError = plainError(error)
            }
        }
    }

    func openFile(path: String, side: String) {
        filePaneBusy = true; filePaneError = nil
        Task {
            defer { filePaneBusy = false }
            do {
                let run = try RunHandle.discover()
                let f = try await CodeAPI.file(session: session, path: path, side: side, on: run)
                filePane = FilePaneState(file: f)
            } catch {
                filePaneError = plainError(error)
            }
        }
    }

    func closeFilePane() { filePane = nil }
}

struct CodeLiveLine: Identifiable {
    let id = UUID()
    let text: String
}

struct FilePaneState {
    let file: CodeFile
}

struct CodeView: View {
    @ObservedObject var m: CodeModel

    var body: some View {
        HStack(spacing: 0) {
            VStack(alignment: .leading, spacing: 0) {
                WorkspaceBar(m: m)
                Divider().overlay(Theme.line)
                if m.status?.workspace != nil {
                    ScrollView {
                        VStack(alignment: .leading, spacing: 16) {
                            TaskPanel(m: m)
                            if let result = m.result { ResultPanel(m: m, result: result) }
                            if let cs = m.result?.changeSet { ChangeSetPanel(m: m, changeSet: cs) }
                            ChecksPanel(m: m)
                        }
                        .padding(16)
                    }
                } else {
                    emptyState
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)

            if let pane = m.filePane {
                Divider().overlay(Theme.line)
                FilePaneView(state: pane, onClose: { m.closeFilePane() })
                    .frame(width: 420)
            }
        }
        .background(Theme.ground)
    }

    private var emptyState: some View {
        VStack(spacing: 14) {
            Image(systemName: "folder.badge.gearshape")
                .font(.system(size: 28)).foregroundColor(Theme.muted)
            Text("This folder is not sealed and is not destroyed by zeroize.")
                .font(Theme.sans(13)).foregroundColor(Theme.muted)
                .frame(maxWidth: 420).multilineTextAlignment(.center)
            Button("Choose a workspace folder") { m.chooseWorkspace() }
                .buttonStyle(.borderedProminent)
                .tint(Theme.teal)
                .disabled(m.workspaceBusy)
            if let err = m.workspaceError {
                Text(err).font(Theme.sans(11)).foregroundColor(Theme.amber)
                    .frame(maxWidth: 420).multilineTextAlignment(.center)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }
}

// S2 — the workspace bar states custody ALWAYS: folder name, full path (mono), file count, a
// permanent amber "OUTSIDE THE SEAL" badge and the one sentence naming what that means.
struct WorkspaceBar: View {
    @ObservedObject var m: CodeModel

    var body: some View {
        if let ws = m.status?.workspace {
            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 10) {
                    Text((ws.root as NSString).lastPathComponent)
                        .font(Theme.sans(14, weight: .semibold)).foregroundColor(Theme.text)
                    LegendChip(label: "OUTSIDE THE SEAL", color: Theme.amber)
                    Spacer()
                    Text("\(ws.files.count) file\(ws.files.count == 1 ? "" : "s")")
                        .font(Theme.mono(11)).foregroundColor(Theme.muted)
                    Button("Change…") { m.chooseWorkspace() }
                        .buttonStyle(.plain).foregroundColor(Theme.teal)
                        .disabled(m.workspaceBusy)
                }
                Text(ws.root).font(Theme.mono(11)).foregroundColor(Theme.dim).lineLimit(1).truncationMode(.middle)
                Text("This folder is not sealed and is not destroyed by zeroize.")
                    .font(Theme.sans(10)).foregroundColor(Theme.dim)
            }
            .padding(12)
        }
    }
}

// S3 — one task field, one Send; the work is visible as it happens (stage/tool events in plain
// words — never draft prose, C10).
struct TaskPanel: View {
    @ObservedObject var m: CodeModel

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 8) {
                TextField("Describe what to do in this workspace", text: $m.task, axis: .vertical)
                    .textFieldStyle(.plain)
                    .font(Theme.sans(13)).foregroundColor(Theme.text)
                    .padding(8)
                    .background(Theme.panel)
                    .cornerRadius(6)
                    .onSubmit { m.submitTask() }
                Button("Send") { m.submitTask() }
                    .buttonStyle(.borderedProminent)
                    .tint(Theme.teal)
                    .disabled(m.busy || m.task.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
            }
            if m.busy || !m.liveLines.isEmpty {
                VStack(alignment: .leading, spacing: 3) {
                    ForEach(m.liveLines) { line in
                        Text(line.text).font(Theme.mono(11)).foregroundColor(Theme.muted)
                    }
                    if m.busy {
                        Text("working…").font(Theme.mono(11)).foregroundColor(Theme.dim)
                    }
                }
                .padding(10)
                .frame(maxWidth: .infinity, alignment: .leading)
                .background(Theme.panel)
                .cornerRadius(6)
            }
            if let err = m.taskError {
                Text(err).font(Theme.sans(11)).foregroundColor(Theme.amber)
            }
        }
    }
}

// S4 — the class badge comes FIRST, taken from the envelope's class, never inferred. A Code result
// is never `measured` (C8) — if one ever arrived that way, that is the bait this view must not
// quietly paint over, so the anomaly gets its own loud label rather than a grounded-looking badge.
struct ResultPanel: View {
    @ObservedObject var m: CodeModel
    let result: CodeResult

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if result.resultClass == .measured {
                LegendChip(label: "UNEXPECTED: CLASS=MEASURED", color: Theme.red)
            } else {
                LegendChip(label: "NOT GROUNDED · MODEL REASONING", color: Theme.amber)
            }
            Text(result.body).font(Theme.sans(13)).foregroundColor(Theme.text)
                .lineSpacing(4).textSelection(.enabled)
                .fixedSize(horizontal: false, vertical: true)

            if !result.finished {
                Text("Stopped before finishing: \(result.reason)")
                    .font(Theme.sans(11)).foregroundColor(Theme.amber)
            }

            if !result.refs.isEmpty {
                // Visibly NOT citation cards: mono path:line chips only, no document/section/store.
                HStack(spacing: 6) {
                    ForEach(result.refs) { ref in
                        Button(action: { m.openFile(path: ref.path, side: "mirror") }) {
                            Text("\(ref.path):\(ref.lineStart)-\(ref.lineEnd)")
                                .font(Theme.mono(10, weight: .medium))
                                .padding(.horizontal, 6).padding(.vertical, 3)
                                .background(Theme.raised)
                                .foregroundColor(Theme.muted)
                                .cornerRadius(4)
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .padding(12)
        .background(Theme.panel)
        .cornerRadius(8)
    }
}

// S5 — the change-set panel. One row per file; Apply selected is the operator's explicit act
// (never hold-to-confirm — "Calls made in filing" #4), Discard drops the proposal locally, Revert
// undoes the last apply while the session is open.
struct ChangeSetPanel: View {
    @ObservedObject var m: CodeModel
    let changeSet: ChangeSetView

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("CHANGES").font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)

            ForEach(changeSet.files) { file in
                ChangeFileRow(m: m, file: file,
                              selected: m.selectedFiles.contains(file.path),
                              outcome: outcome(for: file.path))
            }

            HStack(spacing: 10) {
                Button("Apply selected") { m.applySelected() }
                    .buttonStyle(.borderedProminent).tint(Theme.teal)
                    .disabled(m.applyBusy || m.selectedFiles.isEmpty)
                Button("Discard") { m.discardChangeSet() }
                    .buttonStyle(.bordered)
                    .disabled(m.applyBusy)
                if m.lastApply != nil {
                    Button("Revert") { m.revertLastApply() }
                        .buttonStyle(.bordered)
                        .disabled(m.applyBusy)
                }
            }
            if let err = m.applyError {
                Text(err).font(Theme.sans(11)).foregroundColor(Theme.amber)
            }
        }
        .padding(12)
        .background(Theme.panel)
        .cornerRadius(8)
    }

    // A refusal is a RESULT, never an error state (S5) — rendered inline on the row it names.
    private func outcome(for path: String) -> String? {
        guard let apply = m.lastApply else { return nil }
        if apply.applied.contains(path) { return "applied" }
        if let refusal = apply.refused.first(where: { $0.path == path }) {
            return "refused: \(refusal.reason)"
        }
        return nil
    }
}

struct ChangeFileRow: View {
    @ObservedObject var m: CodeModel
    let file: ChangeFile
    let selected: Bool
    let outcome: String?
    @State private var expanded = false

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Button(action: { m.toggleFile(file.path) }) {
                    Image(systemName: selected ? "checkmark.square.fill" : "square")
                        .foregroundColor(selected ? Theme.teal : Theme.dim)
                }
                .buttonStyle(.plain)

                if file.op == "delete" {
                    LegendChip(label: "DELETE", color: Theme.red)
                } else {
                    Text(file.op.uppercased()).font(Theme.mono(9, weight: .medium)).foregroundColor(Theme.dim)
                }
                Text(file.path).font(Theme.mono(12)).foregroundColor(Theme.text)
                Spacer()
                if let outcome {
                    Text(outcome).font(Theme.sans(10)).foregroundColor(outcome == "applied" ? Theme.teal : Theme.amber)
                }
                Button(expanded ? "Hide diff" : "Show diff") { expanded.toggle() }
                    .buttonStyle(.plain).foregroundColor(Theme.muted).font(Theme.sans(10))
            }
            if expanded {
                DiffView(diff: file.diff)
            }
        }
        .padding(8)
        .background(Theme.raised)
        .cornerRadius(6)
    }
}

// Diff gutter marks in NEUTRAL tones only — no red/green highlighting (L5.7 P4's closed 3-colour
// census). The file DELETION label above is the only chromatic marker this panel uses.
struct DiffView: View {
    let diff: String

    var body: some View {
        ScrollView(.horizontal) {
            VStack(alignment: .leading, spacing: 1) {
                ForEach(Array(diff.split(separator: "\n", omittingEmptySubsequences: false).enumerated()), id: \.offset) { _, line in
                    Text(line.isEmpty ? " " : String(line))
                        .font(Theme.mono(10))
                        .foregroundColor(line.hasPrefix("+") ? Theme.text : (line.hasPrefix("-") ? Theme.muted : Theme.dim))
                }
            }
            .padding(8)
        }
        .frame(maxHeight: 220)
        .background(Theme.ground)
        .cornerRadius(4)
    }
}

// S6 — the checks panel. Buttons are built from the workspace's served `checks[]`; no command is
// ever typed. No checks available: one sentence, no control.
struct ChecksPanel: View {
    @ObservedObject var m: CodeModel

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("CHECKS").font(Theme.sans(10, weight: .semibold)).foregroundColor(Theme.dim)

            let available = m.status?.workspace?.checks ?? []
            if available.isEmpty {
                Text("This workspace has no checks available.")
                    .font(Theme.sans(11)).foregroundColor(Theme.dim)
            } else {
                HStack(spacing: 8) {
                    ForEach(available, id: \.self) { checkID in
                        Button(checkID) { m.runCheck(checkID) }
                            .buttonStyle(.bordered)
                            .disabled(m.checkBusy != nil)
                    }
                }
            }
            if let err = m.checkError {
                Text(err).font(Theme.sans(11)).foregroundColor(Theme.amber)
            }
            ForEach(m.checkRuns) { run in
                CheckRunRow(run: run)
            }
        }
        .padding(12)
        .background(Theme.panel)
        .cornerRadius(8)
    }
}

struct CheckRunRow: View {
    let run: CodeCheckResult
    @State private var expanded = false

    private var outcomeLabel: String {
        switch run.outcome {
        case "passed": return "passed"
        case "failed": return "failed"
        case "limit":  return "stopped at a limit"
        default:       return run.outcome
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(spacing: 8) {
                Text(run.checkID).font(Theme.mono(12, weight: .medium)).foregroundColor(Theme.text)
                Text(outcomeLabel).font(Theme.sans(11)).foregroundColor(Theme.muted)
                LegendChip(label: "COMPUTED", color: Theme.muted)
                Spacer()
                Button(expanded ? "Hide output" : "Show output") { expanded.toggle() }
                    .buttonStyle(.plain).foregroundColor(Theme.muted).font(Theme.sans(10))
            }
            if expanded {
                ScrollView {
                    Text(run.body).font(Theme.mono(10)).foregroundColor(Theme.dim)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .textSelection(.enabled)
                }
                .frame(maxHeight: 220)
                .background(Theme.ground)
                .cornerRadius(4)
                .padding(.top, 2)
            }
        }
        .padding(8)
        .background(Theme.raised)
        .cornerRadius(6)
    }
}

// The file pane — a pane in THIS window (S8: "the file pane is a pane"), never a second window.
// Paged, mono; `side` names which half of the apply boundary this content comes from.
struct FilePaneView: View {
    let state: FilePaneState
    let onClose: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack {
                VStack(alignment: .leading, spacing: 2) {
                    Text(state.file.path).font(Theme.mono(12, weight: .medium)).foregroundColor(Theme.text)
                    Text(state.file.side).font(Theme.sans(10)).foregroundColor(Theme.dim)
                }
                Spacer()
                Button(action: onClose) {
                    Image(systemName: "xmark.circle.fill").foregroundColor(Theme.dim)
                }
                .buttonStyle(.plain)
            }
            .padding(12)
            Divider().overlay(Theme.line)
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(Array(state.file.lines.enumerated()), id: \.offset) { i, line in
                        HStack(spacing: 8) {
                            Text("\(state.file.from + i + 1)")
                                .font(Theme.mono(10)).foregroundColor(Theme.dim)
                                .frame(width: 36, alignment: .trailing)
                            Text(line).font(Theme.mono(11)).foregroundColor(Theme.text)
                            Spacer()
                        }
                    }
                }
                .padding(.horizontal, 12).padding(.vertical, 8)
            }
        }
        .background(Theme.panel)
    }
}

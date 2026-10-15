import Foundation

// The CODE verb's wire (docs/07-APP-API.md "Code (L3.9 / L5.8)", gates/code/CONTRACT.md and its
// Amendment 2026-10-12 — the authority on the shapes as actually built; `cmd/scd/code.go` read
// directly to confirm field names/casing). Eight routes, all token-bearing, against the local
// `scd` address only — same `RunHandle`/`WireError` the rest of the shell uses, nothing new there.
//
// A Code envelope is NEVER `measured` and carries no `claims`/`citations`/`citation_stores` (C8) —
// deliberately NOT modeled on Answer.swift's Claim/Citation types. `refs[]` are locators into the
// WORKSPACE, structurally distinct from a corpus citation.

// --- status / workspace -------------------------------------------------------------------------------

struct CodeWorkspace: Decodable {
    let root: String
    let files: [String]
    let checks: [String]
}

// GET /v1/code's response (S1: "what the Code surface may draw"). `workspace`/`session` are `nil`
// until a workspace is registered — the rail entry is drawn only when `serving` is true (S1), never
// inferred from whether a workspace happens to be open.
struct CodeStatus: Decodable {
    let serving: Bool
    let model: String
    let workspace: CodeWorkspace?
    let session: String?
}

// --- the terminal result envelope (POST /v1/code/task's SSE `result`) --------------------------------

// A locator into the WORKSPACE (C8) — never a citation, never resolved through /v1/library.
struct CodeRef: Decodable, Identifiable {
    let id = UUID()
    let path: String
    let lineStart: Int
    let lineEnd: Int
    let digest: String

    enum CodingKeys: String, CodingKey {
        case path, digest
        case lineStart = "line_start"
        case lineEnd = "line_end"
    }
}

struct ChangeFile: Decodable, Identifiable {
    let id = UUID()
    let path: String
    let op: String          // create · modify · delete (FileOp, C6)
    let baseDigest: String
    let newDigest: String
    let diff: String

    enum CodingKeys: String, CodingKey {
        case path, op, diff
        case baseDigest = "base_digest"
        case newDigest = "new_digest"
    }
}

struct ChangeSetView: Decodable {
    let id: String
    let files: [ChangeFile]
}

// One check's result as it rides inside a Code envelope's body — ALWAYS class "computed" (C7); the
// envelope's own `class` is the Code result's, not this check's.
struct CheckSummary: Decodable, Identifiable {
    let id = UUID()
    let checkID: String
    let outcome: String     // passed · failed · limit
    let summaryClass: String
    let body: String

    enum CodingKeys: String, CodingKey {
        case checkID = "check_id"
        case outcome, body
        case summaryClass = "class"
    }
}

// The Code envelope (docs/07): `kind: "code"`, `class` is always `inferred` in practice (C8 forbids
// `measured`) but decoded, never assumed, so a wire drift is visible rather than silently painted
// over. `session` rides the wire as a plain string (never optional here — `cmd/scd/code.go` sends
// `""` today; HOLES notes the D-3 session-id gap this leaves).
struct CodeResult: Decodable {
    let id: String
    let time: String
    let kind: String
    let resultClass: ProvenanceClass
    let producer: Producer
    let session: String
    let body: String
    let refs: [CodeRef]
    let changeSet: ChangeSetView?
    let checks: [CheckSummary]
    let finished: Bool
    let reason: String

    enum CodingKeys: String, CodingKey {
        case id, time, kind, producer, session, body, refs, checks, finished, reason
        case resultClass = "class"
        case changeSet = "change_set"
    }
}

// --- the other four routes' response shapes -------------------------------------------------------

// POST /v1/code/check's response — a COMPUTED envelope, independent of the Code envelope's own
// kind/class (docs/07): an operator-direct check is always `computation`/`computed`.
struct CodeCheckResult: Decodable, Identifiable {
    let id: String
    let time: String
    let kind: String
    let resultClass: ProvenanceClass
    let producer: Producer
    let checkID: String
    let outcome: String
    let body: String

    enum CodingKeys: String, CodingKey {
        case id, time, kind, producer, outcome, body
        case resultClass = "class"
        case checkID = "check_id"
    }
}

struct CodeFile: Decodable {
    let path: String
    let side: String        // workspace · mirror
    let digest: String
    let from: Int
    let lines: [String]
}

struct ApplyRefusal: Decodable, Identifiable {
    let id = UUID()
    let path: String
    let reason: String      // stale · outside-root · not-in-change-set
}

struct ApplyResult: Decodable {
    let applyID: String
    let applied: [String]
    let refused: [ApplyRefusal]

    enum CodingKeys: String, CodingKey {
        case applied, refused
        case applyID = "apply_id"
    }
}

// --- /v1/code/task's progress lane (stage/tool events, never model prose — C10) ---------------------

struct CodeToolEvent: Decodable, Identifiable {
    let id = UUID()
    let tool: String
    let path: String
    let outcome: String
}

enum CodeProgressEvent {
    case stage(String)
    case tool(CodeToolEvent)
}

// --- structured refusals (409/422 bodies, docs/07: {error, refusal}) --------------------------------

struct CodeRefusalBody: Decodable {
    let error: String
    let refusal: String
}

// A refusal is a RESULT, never a thrown HTTP mystery (TODO-L5.8.md round 2). 409 means another writer
// is mid-flight — `task-running`/`check-running`, docs/07's "one writer at a time" amendment, raised by
// `/v1/code/task`, `/v1/code/check`, `/v1/code/apply` and `/v1/code/revert`. 422 is a workspace
// registration refusal (`24CODE-P10`): `appliance-path`/`not-a-directory`/`over-cap`. Both carry
// `{error, refusal}`, decoded here so the panel that hit one shows its own plain sentence instead of
// `Wire.plainError`'s generic wording.
enum CodeRefusal: Error {
    case conflict(String)            // "task-running" · "check-running"
    case workspace(String, String)   // error words (verbatim), refusal code
}

private func codeWireError(_ code: Int, _ data: Data) -> Error {
    if code == 409 || code == 422, let body = try? JSONDecoder().decode(CodeRefusalBody.self, from: data) {
        return code == 409 ? CodeRefusal.conflict(body.refusal) : CodeRefusal.workspace(body.error, body.refusal)
    }
    return WireError.http(code, String(data: data, encoding: .utf8) ?? "")
}

// The one plain sentence for any Code-panel error: a structured refusal first, `Wire.plainError`
// otherwise (docs/00 §5 — no terminal, ever). `action` names the control the panel was trying to use
// ("Apply" · "Revert" · "Run the check" · "Send the task") so a conflict reads as "A task is still
// running. Apply when it has finished." rather than a generic refusal.
func codePlainError(_ error: Error, attempting action: String) -> String {
    if let r = error as? CodeRefusal {
        switch r {
        case .workspace(let message, _):
            return message
        case .conflict("task-running"):
            return "A task is still running. \(action) when it has finished."
        case .conflict("check-running"):
            return "A check is still running. \(action) when it has finished."
        case .conflict:
            return "The appliance is busy with another Code operation. \(action) again shortly."
        }
    }
    return plainError(error)
}

enum CodeAPI {
    private static func get<T: Decodable>(_ path: String, on run: RunHandle, as type: T.Type) async throws -> T {
        let req = try run.request(path)
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw codeWireError(http.statusCode, data)
        }
        return try JSONDecoder().decode(T.self, from: data)
    }

    private static func post<T: Decodable>(_ path: String, body: [String: Any], on run: RunHandle, as type: T.Type) async throws -> T {
        let req = try run.request(path, method: "POST", jsonBody: body)
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw codeWireError(http.statusCode, data)
        }
        return try JSONDecoder().decode(T.self, from: data)
    }

    static func status(on run: RunHandle) async throws -> CodeStatus {
        try await get("/v1/code", on: run, as: CodeStatus.self)
    }

    // `supersedes` names the session open BEFORE this call (D-3 extended, G-CODEai, 24CODE-P34/P35):
    // the server refuses unless it names the currently open session, or is empty while none is open.
    // Omitted from the body entirely when empty (TODO-L5.8.md round 4's "sends none") rather than sent
    // as an empty string — the server's own struct decode treats a missing field identically, but the
    // wire then shows the caller's own belief about openness rather than papering over it with "".
    static func openWorkspace(path: String, supersedes: String = "", on run: RunHandle) async throws -> CodeWorkspace {
        var body: [String: Any] = ["path": path]
        if !supersedes.isEmpty { body["supersedes"] = supersedes }
        return try await post("/v1/code/workspace", body: body, on: run, as: CodeWorkspace.self)
    }

    static func check(session: String, checkID: String, target: String?, on run: RunHandle) async throws -> CodeCheckResult {
        var body: [String: Any] = ["session": session, "check_id": checkID]
        if let target { body["target"] = target }
        return try await post("/v1/code/check", body: body, on: run, as: CodeCheckResult.self)
    }

    static func file(session: String, path: String, side: String, from: Int? = nil, count: Int? = nil,
                      on run: RunHandle) async throws -> CodeFile {
        var req = try run.request("/v1/code/file")
        var items = [URLQueryItem(name: "session", value: session),
                     URLQueryItem(name: "path", value: path),
                     URLQueryItem(name: "side", value: side)]
        if let from { items.append(URLQueryItem(name: "from", value: String(from))) }
        if let count { items.append(URLQueryItem(name: "count", value: String(count))) }
        guard var comps = URLComponents(url: req.url!, resolvingAgainstBaseURL: false) else {
            throw WireError.badResponse("could not build the file-pane request URL")
        }
        comps.queryItems = items
        req.url = comps.url
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 200 {
            throw WireError.http(http.statusCode, String(data: data, encoding: .utf8) ?? "")
        }
        return try JSONDecoder().decode(CodeFile.self, from: data)
    }

    static func apply(session: String, changeSet: String, files: [String], on run: RunHandle) async throws -> ApplyResult {
        try await post("/v1/code/apply",
                        body: ["session": session, "change_set": changeSet, "files": files],
                        on: run, as: ApplyResult.self)
    }

    static func revert(applyID: String, on run: RunHandle) async throws -> ApplyResult {
        try await post("/v1/code/revert", body: ["apply_id": applyID], on: run, as: ApplyResult.self)
    }

    // `session` names the open session the caller believes it is ending (TODO-L5.8.md round 4,
    // 24CODE-P35) — `GET /v1/code`'s own `session` field, never typed. Routed through `codeWireError`
    // like every other route now that the body can carry a 409 `check-running` refusal, not just the
    // plain-text 422 the server sends for a stale/mismatched name.
    static func close(session: String, on run: RunHandle) async throws {
        let req = try run.request("/v1/code/close", method: "POST", jsonBody: ["session": session])
        let (data, resp) = try await URLSession.shared.data(for: req)
        if let http = resp as? HTTPURLResponse, http.statusCode != 204, http.statusCode != 200 {
            throw codeWireError(http.statusCode, data)
        }
    }
}

// POSTs /v1/code/task and reads the SSE stream (docs/07, C10). Same robust event-boundary rule
// AskStream.ask already uses (URLSession's AsyncLineSequence does not reliably deliver the blank-line
// separator): an event is complete when the next `event:` line arrives, on a blank line, or at stream
// end. onProgress fires for every stage/tool event, in wire order, before the terminal event.
struct CodeStream {
    static func task(_ text: String, on run: RunHandle,
                      onProgress: @escaping (CodeProgressEvent) -> Void = { _ in }) async throws -> CodeResult {
        var req = try run.request("/v1/code/task", method: "POST", jsonBody: ["task": text])
        req.timeoutInterval = 600   // R3-5's rationale applies identically: the agent loop can sit silent
        let (bytes, response) = try await URLSession.shared.bytes(for: req)

        if let http = response as? HTTPURLResponse, http.statusCode != 200 {
            var body = ""
            for try await line in bytes.lines { body += line + "\n" }
            throw codeWireError(http.statusCode, body.data(using: .utf8) ?? Data())
        }

        var event = ""
        var data = ""
        var pending = false
        var terminal: CodeResult?

        func flush() throws {
            if pending {
                try dispatch(event: event, data: data, onProgress: onProgress, terminal: &terminal)
            }
            event = ""; data = ""; pending = false
        }

        for try await line in bytes.lines {
            if line.isEmpty {
                try flush()
                continue
            }
            if line.hasPrefix("event:") {
                try flush()
                event = line.dropFirst("event:".count).trimmingCharacters(in: .whitespaces)
                pending = true
            } else if line.hasPrefix("data:") {
                let d = line.dropFirst("data:".count).trimmingCharacters(in: .whitespaces)
                data = data.isEmpty ? d : data + "\n" + d
                pending = true
            }
        }
        try flush()

        guard let result = terminal else {
            throw WireError.badResponse("the stream ended with no authoritative `result` envelope")
        }
        return result
    }

    private static func dispatch(event: String, data: String,
                                  onProgress: (CodeProgressEvent) -> Void, terminal: inout CodeResult?) throws {
        guard !data.isEmpty else { return }
        guard let d = data.data(using: .utf8) else { return }
        switch event {
        case "result":
            terminal = try JSONDecoder().decode(CodeResult.self, from: d)
        case "error":
            struct ErrorEvent: Decodable { let error: String }
            if let e = try? JSONDecoder().decode(ErrorEvent.self, from: d) {
                throw WireError.badResponse(e.error)
            }
            throw WireError.badResponse(data)
        case "stage":
            struct Stage: Decodable { let stage: String }
            if let s = try? JSONDecoder().decode(Stage.self, from: d) { onProgress(.stage(s.stage)) }
        case "tool":
            if let t = try? JSONDecoder().decode(CodeToolEvent.self, from: d) { onProgress(.tool(t)) }
        default:
            break
        }
    }
}

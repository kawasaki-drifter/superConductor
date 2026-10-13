import Foundation

// ProgressEvent is Phase B / B6's pre-`result` progress lane (ops/CAMPAIGN-2026-09-10.md,
// ops/PHASE-B-WIRE-V2-CONTRACT-2026-09-15.md): admitted-chunk sources, coarse stage markers, per-claim
// adjudication status, and the guard verdict — NEVER draft/think/refused-claim text (mirrors B1's
// anti-laundering rule at claim granularity: an `.adjudication` case whose class is `ungrounded` never
// carries text). This is deliberately NOT the old `token` live-typing channel B1 deleted: sources
// consulted is a distinct signal from claims asserted, and the UI must render it that way (AskView).
enum ProgressEvent {
    case stage(String)
    case source(ProgressSource)
    case adjudication(ProgressAdjudication)
    case guardVerdict(ProgressGuardVerdict)
}

struct ProgressSource: Decodable, Identifiable {
    let id = UUID()
    let chunkID: String
    let docID: String?
    let section: String?
    let sectionGrade: String?
    let store: String?
    let text: String

    enum CodingKeys: String, CodingKey {
        case chunkID = "chunk_id", docID = "doc_id", section
        case sectionGrade = "section_grade", store, text
    }
}

struct ProgressAdjudication: Decodable, Identifiable {
    let id = UUID()
    let claimClass: String
    let citations: [String]?
    let text: String?  // absent when claimClass == "ungrounded" — never present for a refused claim

    enum CodingKeys: String, CodingKey {
        case claimClass = "class", citations, text
    }
}

struct ProgressGuardVerdict: Decodable {
    let screening: String
    let flagged: Bool
    let categories: [String]?
}

// POSTs /v1/ask and reads the SSE stream (docs/07 §3-§4, extended by the wire-v2 contract doc above).
//
// Phase B / B1 DELETED the provisional `token` event path server-side — cmd/scd/verbs.go no longer
// streams raw, pre-grounding generation at all. B6 replaced it with the typed progress events above,
// handed to the caller-supplied `onProgress` as they arrive; the terminal `result` envelope (or an
// `error`/`screened` event) remains the sole answer of record — if the two ever disagree, the terminal
// envelope wins, same as the old token-vs-result rule this file used to state for the deleted channel.
// What one ask returns: the kind-decoded terminal result, and the thread id the appliance stamped on it
// (L3.7). `thread` is nil when the appliance returned none — it keeps no thread memory.
struct AskOutcome {
    let result: AskResult
    let thread: String?
}

struct AskStream {
    // Returns the authoritative terminal result — P12: kind-decoded (answer/report/computation), never
    // assumed. onProgress fires for every stage/source/adjudication/guard event, in wire order, before the
    // terminal event; never for a blocked answer (the server emits nothing but `screened` in that case —
    // see the wire-v2 contract doc).
    //
    // L3.7: `thread` is the id a PRIOR result on this appliance carried; nil starts a fresh thread. The
    // field is omitted, not sent empty, when there is none, so an older appliance sees today's request.
    static func ask(_ question: String, thread: String? = nil, on run: RunHandle,
                    onProgress: @escaping (ProgressEvent) -> Void = { _ in }) async throws -> AskOutcome {
        var body: [String: Any] = ["question": question]
        if let thread, !thread.isEmpty { body["thread"] = thread }
        var req = try run.request("/v1/ask", method: "POST", jsonBody: body)
        // R3-5 (operator LIVE read 2026-10-11), INTERIM, client half only. URLRequest's default
        // timeoutInterval is a 60 s IDLE timer, and the server emits nothing between `stage:retrieved`
        // and `stage:drafted` — so a cold generator load, a long draft, or an ask queued behind another
        // died here as NSURLErrorDomain -1001 while the appliance was still working. 600 s is a decided
        // ceiling on wire SILENCE, not on the ask. The server-side liveness event and a plain-language
        // failure state are still owed (R3-5); this line does not close that finding.
        req.timeoutInterval = 600
        let (bytes, response) = try await URLSession.shared.bytes(for: req)

        if let http = response as? HTTPURLResponse, http.statusCode != 200 {
            // Read whatever body arrived for a legible error (401 => re-read .run/token, §2).
            var body = ""
            for try await line in bytes.lines { body += line + "\n" }
            throw WireError.http(http.statusCode, body)
        }

        // SSE: events separated by blank lines; each has `event:` and `data:` lines. We must NOT rely on
        // the blank separator being delivered: URLSession's `bytes.lines` (AsyncLineSequence) does not
        // reliably yield empty lines between events, so a blank-line-only parser silently concatenates one
        // event's `data:` onto the next and then hands the JSON decoder `{…}\n{…}` — the "unexpected '{'
        // after top-level value" failure. The robust rule: an event is complete when the NEXT `event:` line
        // arrives (or the stream ends), OR on a blank line. We flush the pending event in all three cases.
        var event = ""
        var data = ""
        var pending = false            // we have accumulated at least one line of a not-yet-flushed event
        var terminal: AskResult?
        var terminalThread: String?

        func flush() throws {
            if pending {
                try dispatch(event: event, data: data, onProgress: onProgress, terminal: &terminal,
                             thread: &terminalThread)
            }
            event = ""; data = ""; pending = false
        }

        for try await line in bytes.lines {
            if line.isEmpty {
                try flush()                                   // explicit separator (when delivered)
                continue
            }
            if line.hasPrefix("event:") {
                try flush()                                   // a new event starts ⇒ flush the previous one
                event = line.dropFirst("event:".count).trimmingCharacters(in: .whitespaces)
                pending = true
            } else if line.hasPrefix("data:") {
                let d = line.dropFirst("data:".count).trimmingCharacters(in: .whitespaces)
                data = data.isEmpty ? d : data + "\n" + d
                pending = true
            }
        }
        try flush()                                           // the final event, with no trailing blank line

        guard let result = terminal else {
            throw WireError.badResponse("the stream ended with no authoritative `result` envelope")
        }
        return AskOutcome(result: result, thread: terminalThread)
    }

    private static func dispatch(event: String, data: String,
                                 onProgress: (ProgressEvent) -> Void, terminal: inout AskResult?,
                                 thread: inout String?) throws {
        guard !data.isEmpty else { return }
        guard let d = data.data(using: .utf8) else { return }
        switch event {
        case "result":
            terminal = try AskResult.decode(d)
            thread = AskResult.thread(in: d)
        case "error":
            throw WireError.badResponse(data)
        case "stage":
            struct Stage: Decodable { let stage: String }
            if let s = try? JSONDecoder().decode(Stage.self, from: d) { onProgress(.stage(s.stage)) }
        case "source":
            if let s = try? JSONDecoder().decode(ProgressSource.self, from: d) { onProgress(.source(s)) }
        case "adjudication":
            if let a = try? JSONDecoder().decode(ProgressAdjudication.self, from: d) { onProgress(.adjudication(a)) }
        case "guard":
            if let g = try? JSONDecoder().decode(ProgressGuardVerdict.self, from: d) { onProgress(.guardVerdict(g)) }
        default:
            break
        }
    }
}

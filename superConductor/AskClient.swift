import Foundation

// POSTs /v1/ask and reads the SSE stream (docs/07 §3-§4).
//
// Phase B / B1 (ops/CAMPAIGN-2026-09-10.md) DELETED the provisional `token` event path server-side —
// cmd/scd/verbs.go no longer streams raw, pre-grounding generation at all, so there is no live-typing
// content for this client to surface anymore. The stream now carries only the terminal `result`
// envelope (the answer of record) or an `error`/`screened` event. This client used to also parse
// `token` events and hand them to a caller-supplied callback for a live-typing UX; that channel and
// its anti-laundering caveat (a token streamed as fluent, cited-looking prose that grounds out to
// `ungrounded` must not remain on screen as if sourced) no longer apply because there is nothing to
// stream early. B6 will reintroduce a DIFFERENT pre-`result` signal (a progress lane: admitted chunks,
// stage events, per-claim adjudication — never draft/token text), which is not this mechanism and will
// need its own parsing when it lands.
struct AskStream {
    // Returns the authoritative terminal Answer.
    static func ask(_ question: String, on run: RunHandle) async throws -> Answer {
        let req = try run.request("/v1/ask", method: "POST", jsonBody: ["question": question])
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
        var terminal: Answer?

        func flush() throws {
            if pending {
                try dispatch(event: event, data: data, terminal: &terminal)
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

        guard let answer = terminal else {
            throw WireError.badResponse("the stream ended with no authoritative `result` envelope")
        }
        return answer
    }

    private static func dispatch(event: String, data: String, terminal: inout Answer?) throws {
        guard !data.isEmpty else { return }
        switch event {
        case "result":
            guard let d = data.data(using: .utf8) else { return }
            terminal = try JSONDecoder().decode(Answer.self, from: d)
        case "error":
            throw WireError.badResponse(data)
        default:
            break
        }
    }
}

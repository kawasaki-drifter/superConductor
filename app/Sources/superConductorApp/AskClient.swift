import Foundation

// POSTs /v1/ask and reads the SSE stream (docs/07 §3-§4). The anti-laundering rule is
// load-bearing and it lives HERE, in the client, because it is a UI concern:
//
//   token events are PROVISIONAL display only — raw generation, no provenance.
//   the terminal `result` event is the ANSWER OF RECORD.
//
// A token streamed as fluent, cited-looking prose that grounds out to `ungrounded` (or whose
// citation was dropped) must NOT remain on screen as if sourced. So this surfaces the live
// tokens for the typing feel, but the returned Answer — the grounded terminal envelope — is
// what the view renders as truth. If the two disagree, the terminal envelope wins.

struct AskStream {
    // onToken: provisional raw text, for the live-typing UX only. Never treat as sourced.
    // Returns the authoritative terminal Answer.
    static func ask(_ question: String, on run: RunHandle,
                    onToken: @escaping (String) -> Void) async throws -> Answer {
        let req = try run.request("/v1/ask", method: "POST", jsonBody: ["question": question])
        let (bytes, response) = try await URLSession.shared.bytes(for: req)

        if let http = response as? HTTPURLResponse, http.statusCode != 200 {
            // Read whatever body arrived for a legible error (401 => re-read .run/token, §2).
            var body = ""
            for try await line in bytes.lines { body += line + "\n" }
            throw WireError.http(http.statusCode, body)
        }

        // SSE: blocks separated by blank lines; each has `event:` and `data:` lines.
        var event = ""
        var data = ""
        var terminal: Answer?

        for try await line in bytes.lines {
            if line.isEmpty {
                try dispatch(event: event, data: data, onToken: onToken, terminal: &terminal)
                event = ""; data = ""
                continue
            }
            if line.hasPrefix("event:") {
                event = line.dropFirst("event:".count).trimmingCharacters(in: .whitespaces)
            } else if line.hasPrefix("data:") {
                let d = line.dropFirst("data:".count).trimmingCharacters(in: .whitespaces)
                data = data.isEmpty ? d : data + "\n" + d
            }
        }
        // A final block with no trailing blank line.
        try dispatch(event: event, data: data, onToken: onToken, terminal: &terminal)

        guard let answer = terminal else {
            throw WireError.badResponse("the stream ended with no authoritative `result` envelope")
        }
        return answer
    }

    private static func dispatch(event: String, data: String,
                                 onToken: (String) -> Void,
                                 terminal: inout Answer?) throws {
        guard !data.isEmpty else { return }
        switch event {
        case "token":
            // Provisional. Decode the token text if it's wrapped, else use raw.
            if let d = data.data(using: .utf8),
               let obj = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
               let t = obj["text"] as? String {
                onToken(t)
            } else {
                onToken(data)
            }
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

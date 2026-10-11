import Foundation

// The app↔appliance wire (docs/07). Discovery via .run/address, auth via the per-run bearer
// token in .run/token (docs/07 §2). Both are owner-readable-only files the daemon writes; the
// app reads them, never hardcodes a port or a secret.
//
// This is the CLIENT half of the wire whose SERVER half is Go-gated (gates/L5). The v1 defect
// this structure exists to prevent: "the Ask client drifted onto a retired auth protocol and
// shipped a surface that 403'd." Here the client derives its endpoint and its auth from what
// the running daemon actually wrote — it cannot drift onto a shape the server isn't serving.

enum WireError: Error, CustomStringConvertible {
    case notRunning(String)
    case http(Int, String)
    case badResponse(String)

    var description: String {
        switch self {
        case .notRunning(let s): return s
        case .http(let code, let body): return "appliance returned HTTP \(code): \(body)"
        case .badResponse(let s): return "could not read the appliance's reply: \(s)"
        }
    }
}

struct RunHandle {
    let base: URL
    let token: String

    // Finds the running appliance's .run/ dir. SC_RUN_DIR pins it explicitly; failing that we look in
    // the canonical bundle run dir superd derives; failing that we walk UP from the working directory
    // looking for a `.run/address`, so the app finds the daemon whether it was launched from a signed
    // bundle, from the repo root, or from app/ — no fragile relative path to thread through
    // `swift run`, and no env injection required for the bundled case.
    static func discover() throws -> RunHandle {
        let dir = try locateRunDir()
        let addressPath = "\(dir)/address"
        let tokenPath = "\(dir)/token"

        guard let addr = try? String(contentsOfFile: addressPath, encoding: .utf8) else {
            throw WireError.notRunning(
                "The appliance isn't running (no \(addressPath)).\n" +
                "Start it:  SC_LOADOUT=provisioning/loadout.json just run")
        }
        guard let url = URL(string: addr.trimmingCharacters(in: .whitespacesAndNewlines)) else {
            throw WireError.badResponse("\(addressPath) is not a URL: \(addr)")
        }
        guard let tok = try? String(contentsOfFile: tokenPath, encoding: .utf8) else {
            throw WireError.notRunning(
                "No auth token at \(tokenPath) — re-run the appliance (docs/07 §2).")
        }
        return RunHandle(base: url, token: tok.trimmingCharacters(in: .whitespacesAndNewlines))
    }

    // Resolves the .run directory, in three steps, most explicit first. (1) SC_RUN_DIR wins if set
    // (absolute or relative). (2) The canonical BUNDLE run dir, if it holds an `address`. (3) Climb
    // from the current directory to the filesystem root, returning the first ancestor that holds a
    // `.run/address`. Returns "./.run" as the last resort so the error message names a real path.
    private static func locateRunDir() throws -> String {
        let env = ProcessInfo.processInfo.environment["SC_RUN_DIR"]
        if let d = env, !d.isEmpty { return d }

        let fm = FileManager.default

        // (2) The bundle run dir: the well-known path superd always derives (core/bundlepath's
        // RunDir, gated by gates/superd-resolve G-SRES-i). Checked BEFORE the walk because a bundled
        // launch has neither end of the old rendezvous — SMAppService injects no SC_RUN_DIR, and the
        // working directory of an app launched from Login Items is not the repo root, so the climb
        // below never reaches the dir the daemon it just anchored is actually serving out of. The
        // symptom was "The appliance isn't running (no .run/address)" with scd running the whole time.
        //
        // A pure read: no new state, no new dependency, and it is a fallback rather than an override —
        // SC_RUN_DIR still wins above (dev `swift run`), and the climb still follows below (the repo
        // root, `just run`, scripts/run.sh). The `address` file, not the directory, is the evidence:
        // the directory survives a daemon that has stopped.
        let bundleRun = fm.homeDirectoryForCurrentUser
            .appendingPathComponent("Library/Application Support/superConductor/run")
        if fm.fileExists(atPath: bundleRun.appendingPathComponent("address").path) {
            return bundleRun.path
        }

        // (3) The climb.
        var dir = URL(fileURLWithPath: fm.currentDirectoryPath)
        while true {
            let candidate = dir.appendingPathComponent(".run/address")
            if fm.fileExists(atPath: candidate.path) {
                return dir.appendingPathComponent(".run").path
            }
            let parent = dir.deletingLastPathComponent()
            if parent.path == dir.path { break } // reached the root
            dir = parent
        }
        return ".run"
    }

    // A GET with query parameters. URLComponents does the escaping, so a document name with spaces,
    // commas or an ampersand in it travels as a value and never as syntax.
    func request(_ path: String, query: [URLQueryItem]) throws -> URLRequest {
        guard var comps = URLComponents(url: base.appendingPathComponent(path), resolvingAgainstBaseURL: false) else {
            throw WireError.badResponse("could not form a request for \(path)")
        }
        comps.queryItems = query
        // URLComponents leaves "+" alone in a query value and a server reads it as a space.
        comps.percentEncodedQuery = comps.percentEncodedQuery?.replacingOccurrences(of: "+", with: "%2B")
        guard let url = comps.url else {
            throw WireError.badResponse("could not form a request for \(path)")
        }
        var req = URLRequest(url: url)
        req.httpMethod = "GET"
        req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        return req
    }

    func request(_ path: String, method: String = "GET", jsonBody: [String: Any]? = nil) throws -> URLRequest {
        var req = URLRequest(url: base.appendingPathComponent(path))
        req.httpMethod = method
        req.setValue("Bearer \(token)", forHTTPHeaderField: "Authorization")
        if let body = jsonBody {
            req.setValue("application/json", forHTTPHeaderField: "Content-Type")
            req.httpBody = try JSONSerialization.data(withJSONObject: body)
        }
        return req
    }
}

// Operator-facing wording for a failed request (R3-5 (c), operator LIVE read 2026-10-11: a timeout was
// shown as an NSURLErrorDomain dump). docs/00 §5: no terminal, ever — not in an error message either, so
// nothing here repeats a path, a command or a framework error code. The raw error still goes to the
// console for whoever is debugging.
func plainError(_ error: Error) -> String {
    print("superConductor: request failed: \(error)")
    if let e = error as? WireError {
        switch e {
        case .notRunning:
            return "The appliance isn't running. Quit superConductor, open it again, and retry."
        case .badResponse:
            return "The appliance's reply couldn't be read. Try again."
        case .http(let code, let body):
            let b = body.trimmingCharacters(in: .whitespacesAndNewlines)
            if code == 503 && b.hasPrefix("compute:") {
                return "Calculations aren't available on this appliance yet — no calculation model is "
                     + "installed. Ask it as a question about your documents instead."
            }
            if code == 503 {
                return "The appliance can't answer right now — its model isn't ready. Wait a moment and try again."
            }
            if code == 401 {
                return "The appliance has restarted since this window opened. Quit superConductor, open it again, and retry."
            }
            return b.isEmpty ? "The appliance refused the request." : "The appliance refused the request: \(b)"
        }
    }
    if let u = error as? URLError {
        switch u.code {
        case .timedOut:
            return "The appliance took too long to reply, so the request was abandoned. It may still be "
                 + "busy — wait a moment and ask again."
        case .cannotConnectToHost, .networkConnectionLost, .cannotFindHost, .notConnectedToInternet:
            return "Can't reach the appliance. When the status at the top left reads \"connected\", try again."
        case .cancelled:
            return "The request was cancelled."
        default:
            break
        }
    }
    return "Something went wrong talking to the appliance. Try again."
}

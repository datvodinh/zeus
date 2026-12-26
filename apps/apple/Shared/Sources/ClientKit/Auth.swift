import Foundation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// What /v1/auth/state says about this session.
public struct AuthState: Codable, Equatable, Sendable {
    public struct Providers: Codable, Equatable, Sendable {
        public var email: Bool
        public var github: Bool
        public var apple: Bool
    }

    public var setup: Bool
    public var signedIn: Bool
    public var name: String
    public var needPasskey: Bool?
    public var passkeys: Int?
    /// How many of the owner's recovery codes are unused.
    public var recoveryCodes: Int?
    /// This session enrolled the device's key (it confirms with Face ID, no passkey needed).
    public var deviceKey: Bool?
    public var email: String?
    public var github: String?
    public var apple: Bool?
    public var providers: Providers
}

public struct BrokerError: Error, LocalizedError, Sendable {
    public var message: String
    public var code: String
    /// Exactly why, for refusals the app words or handles itself (e.g. "passkey").
    public var reason: String
    public init(_ message: String, code: String = "internal", reason: String = "") {
        self.message = message
        self.code = code
        self.reason = reason
    }

    /// The broker wants your passkey first (a step-up in the last two minutes).
    public static func needsPasskey(_ error: Error) -> Bool { (error as? Self)?.reason == "passkey" }

    public var errorDescription: String? { message }
}

/// The broker's HTTP sign-in API. The session lives in a cookie in `HTTPCookieStorage.shared`, which the
/// WebSocket sends too.
public struct AuthAPI: Sendable {
    public let base: URL
    let session: URLSession

    public init(base: URL, session: URLSession = .shared) {
        self.base = base
        self.session = session
    }

    func url(_ path: String) -> URL {
        // swiftlint:disable:next force_unwrapping - a URL built from a valid URL and a fixed path always parses
        URL(string: path, relativeTo: base)!.absoluteURL
    }

    public func state() async throws -> AuthState {
        let (data, res) = try await session.data(from: url("/v1/auth/state"))
        try check(res, data)
        return try JSONDecoder().decode(AuthState.self, from: data)
    }

    public func githubInstall() async -> URL? {
        guard let (data, res) = try? await session.data(from: url("/v1/github/app")), (try? check(res, data)) != nil else { return nil }
        return (Self.field(data, "install_url") as? String).flatMap { $0.isEmpty ? nil : URL(string: $0) }
    }

    @discardableResult
    public func post(_ path: String, _ body: [String: any Sendable]? = nil) async throws -> Data {
        var req = URLRequest(url: url(path))
        req.httpMethod = "POST"
        req.setValue("application/json", forHTTPHeaderField: "Content-Type")
        if let body { req.httpBody = try JSONSerialization.data(withJSONObject: body) }
        let (data, res) = try await session.data(for: req)
        try check(res, data)
        return data
    }

    static func field(_ data: Data, _ key: String) -> Any? {
        ((try? JSONSerialization.jsonObject(with: data)) as? [String: Any])?[key]
    }

    public func emailStart(_ email: String, setupToken: String? = nil) async throws {
        var b: [String: any Sendable] = ["email": email]
        if let setupToken { b["setupToken"] = setupToken }
        try await post("/v1/auth/email/start", b)
    }

    /// Returns true when the passkey is still needed as the second factor.
    public func emailFinish(_ email: String, code: String) async throws -> Bool {
        let r = try await post("/v1/auth/email/finish", ["email": email, "code": code])
        return Self.field(r, "needPasskey") as? Bool ?? false
    }

    public func signOut() async throws { try await post("/v1/auth/logout") }

    public func recover(_ code: String) async throws { try await post("/v1/auth/recover", ["code": code]) }

    /// Recovery codes for an owner with no passkey (onboarding's Not on This Device); given once, shown once.
    public func newRecoveryCodes() async throws -> [String] {
        let r = try await post("/v1/auth/recovery/new")
        return Self.field(r, "recoveryCodes") as? [String] ?? []
    }

    /// A one-time ticket that opens this session in a browser sheet (passkey page, Connect GitHub).
    public func ticket() async throws -> String {
        let r = try await post("/v1/auth/native/ticket")
        guard let t = Self.field(r, "ticket") as? String else { throw BrokerError("start again") }
        return t
    }

    /// Trades the code a provider sign-in handed back for this app's session. True when the passkey is still needed.
    public func redeem(_ code: String) async throws -> Bool {
        let r = try await post("/v1/auth/native/redeem", ["redeem": code])
        return Self.field(r, "needPasskey") as? Bool ?? false
    }

    // swiftlint:disable force_unwrapping - a URL built from a valid URL and a fixed path always parses

    /// A broker page opened in a browser sheet with this session: `next` must be an /v1/auth/ path.
    public func enterURL(ticket: String, next: String) -> URL {
        var c = URLComponents(url: url("/v1/auth/native/enter"), resolvingAgainstBaseURL: true)!
        c.queryItems = [URLQueryItem(name: "ticket", value: ticket), URLQueryItem(name: "next", value: next)]
        return c.url!
    }

    /// The broker's passkey page for hosts the app can't use passkeys on itself.
    public func passkeyPageURL(ticket: String?, mode: String, scheme: String) -> URL {
        var c = URLComponents(url: url("/v1/auth/web/passkey"), resolvingAgainstBaseURL: true)!
        c.queryItems = [URLQueryItem(name: "mode", value: mode), URLQueryItem(name: "scheme", value: scheme)]
        if let ticket { c.queryItems?.append(URLQueryItem(name: "ticket", value: ticket)) }
        return c.url!
    }

    /// The page that starts a GitHub or Apple sign-in in the browser.
    public func oauthURL(_ provider: String, setup: String? = nil, connect: Bool = false, native: String? = nil) -> URL {
        var c = URLComponents(url: url("/v1/auth/\(provider)/start"), resolvingAgainstBaseURL: true)!
        var q: [URLQueryItem] = []
        if let setup { q.append(URLQueryItem(name: "setup", value: setup)) }
        if connect { q.append(URLQueryItem(name: "connect", value: "1")) }
        if let native { q.append(URLQueryItem(name: "native", value: native)) }
        c.queryItems = q.isEmpty ? nil : q
        return c.url!
    }
    // swiftlint:enable force_unwrapping

    func check(_ res: URLResponse, _ data: Data) throws {
        guard let h = res as? HTTPURLResponse else { return }
        if (200..<300).contains(h.statusCode) { return }
        let text = String(data: data, encoding: .utf8)?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        throw BrokerError(
            text.isEmpty ? HTTPURLResponse.localizedString(forStatusCode: h.statusCode) : text,
            code: h.statusCode == 401 ? "unauthorized" : "http_\(h.statusCode)")
    }
}

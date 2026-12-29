import AppRules
import AuthenticationServices
import ClientKit
import Foundation

#if os(iOS)
    import UIKit
#else
    import AppKit
#endif

extension Data {
    init?(base64url s: String) {
        var b = s.replacingOccurrences(of: "-", with: "+").replacingOccurrences(of: "_", with: "/")
        b += String(repeating: "=", count: (4 - b.count % 4) % 4)
        self.init(base64Encoded: b)
    }

    var base64url: String {
        base64EncodedString().replacingOccurrences(of: "+", with: "-").replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: "=", with: "")
    }
}

/// Hands a system object the delegate got on the main thread to the main actor.
private struct Unchecked<T>: @unchecked Sendable {
    let value: T
}

/// Runs one ASAuthorization request and returns its credential.
@MainActor
private final class Ceremony: NSObject, ASAuthorizationControllerDelegate, ASAuthorizationControllerPresentationContextProviding {
    private var cont: CheckedContinuation<ASAuthorizationCredential, Error>?
    private var keep: Ceremony?

    func run(_ req: ASAuthorizationRequest) async throws -> ASAuthorizationCredential {
        let c = ASAuthorizationController(authorizationRequests: [req])
        c.delegate = self
        c.presentationContextProvider = self
        keep = self
        return try await withCheckedThrowingContinuation { k in
            cont = k
            c.performRequests()
        }
    }

    nonisolated func presentationAnchor(for controller: ASAuthorizationController) -> ASPresentationAnchor {
        MainActor.assumeIsolated { AppInfo.anchor }
    }

    nonisolated func authorizationController(controller: ASAuthorizationController, didCompleteWithAuthorization a: ASAuthorization) {
        let cred = Unchecked(value: a.credential)
        MainActor.assumeIsolated {
            cont?.resume(returning: cred.value)
            cont = nil
            keep = nil
        }
    }

    nonisolated func authorizationController(controller: ASAuthorizationController, didCompleteWithError error: Error) {
        MainActor.assumeIsolated {
            cont?.resume(throwing: error)
            cont = nil
            keep = nil
        }
    }
}

/// A browser sheet that ends on the app's scheme. Private unless `remembers`: a sheet that carries the app's session
/// must not leave it in the browser's cookies.
@MainActor
enum WebAuth {
    private final class Context: NSObject, ASWebAuthenticationPresentationContextProviding {
        nonisolated func presentationAnchor(for session: ASWebAuthenticationSession) -> ASPresentationAnchor {
            MainActor.assumeIsolated { AppInfo.anchor }
        }
    }

    private struct Sheet {
        let id: UUID
        let session: ASWebAuthenticationSession
        let answer: CheckedContinuation<URL, any Error>
    }

    private static let context = Context()
    private static var sheet: Sheet?
    private static var gone: ContinuousClock.Instant?

    static func open(_ url: URL, remembers: Bool = false) async throws -> URL {
        cancel()
        let id = UUID()
        return try await withCheckedThrowingContinuation { k in
            let s = ASWebAuthenticationSession(url: url, callback: .customScheme(AppInfo.scheme), completionHandler: ended(id))
            s.prefersEphemeralWebBrowserSession = !remembers
            s.presentationContextProvider = context
            sheet = Sheet(id: id, session: s, answer: k)
            s.start()
        }
    }

    /// The iPhone answers as its sheet starts to close, so what happens at once happens behind it. The Mac's is a window
    /// of its own.
    static func closes() async {
        #if os(iOS)
            if let gone { try? await Task.sleep(until: gone, clock: .continuous) }
        #endif
    }

    static func cancel() {
        guard let open = sheet else { return }
        end(open.id, .failure(CancellationError()))
        open.session.cancel()
    }

    /// The system may answer a session that was canceled here too, so only the first answer counts.
    private static func end(_ id: UUID, _ result: Swift.Result<URL, any Error>) {
        guard let open = sheet, open.id == id else { return }
        sheet = nil
        open.answer.resume(with: result)
    }

    nonisolated private static func ended(_ id: UUID) -> @Sendable (URL?, (any Error)?) -> Void {
        { url, error in
            let result: Swift.Result<URL, any Error> = if let url { .success(url) } else { .failure(error ?? BrokerError("Canceled")) }
            Task { @MainActor in
                gone = ContinuousClock.now + .milliseconds(600)
                end(id, result)
            }
        }
    }
}

/// Passkeys against the broker: add one, sign in with one (second factor), confirm with one before production.
/// Native on hosts this build lists; the broker's passkey page in a browser sheet elsewhere.
@MainActor
enum Passkeys {
    private static func native(_ model: AppModel) -> Bool {
        guard let h = model.broker?.host() else { return false }
        return AppInfo.passkeyHosts.contains(h)
    }

    /// Native when this build is associated with the broker; the broker's passkey page when it is not, or when the
    /// system says the association is not verified yet.
    private static func either<T>(_ model: AppModel, native f: () async throws -> T, web w: () async throws -> T) async throws -> T {
        guard native(model) else { return try await w() }
        do {
            return try await f()
        } catch let e as ASAuthorizationError where e.code != .canceled {
            return try await w()
        }
    }

    private static func object(_ d: Data) throws -> [String: Any] {
        guard let o = try JSONSerialization.jsonObject(with: d) as? [String: Any] else { throw BrokerError("start again") }
        return o
    }

    private static func web(_ model: AppModel, mode: String) async throws -> [String] {
        guard let auth = model.auth else { throw BrokerError("No broker") }
        let first = mode == "login" && model.authState?.needPasskey != true
        let t = first ? nil : try await auth.ticket()
        let back = SignInAnswer(try await WebAuth.open(auth.passkeyPageURL(ticket: t, mode: mode, scheme: AppInfo.scheme)))
        guard back["ok"] != nil else { throw BrokerError("Canceled") }
        if let code = back["redeem"] { _ = try await auth.redeem(code) }
        return back["codes"]?.split(separator: ",").map(String.init) ?? []
    }

    /// Adds a passkey (or, with a setup token, makes the owner with one). Returns recovery codes for the first one.
    static func register(model: AppModel, setupToken: String?) async throws -> [String] {
        if setupToken != nil { return try await registerNative(model: model, setupToken: setupToken) }
        return try await either(
            model, native: { try await registerNative(model: model, setupToken: nil) },
            web: { try await web(model, mode: "register") })
    }

    private static func registerNative(model: AppModel, setupToken: String?) async throws -> [String] {
        guard let auth = model.auth else { throw BrokerError("No broker") }
        var body: [String: any Sendable] = [:]
        if let setupToken { body["setupToken"] = setupToken }
        let o = try object(try await auth.post("/v1/auth/register/begin", body))
        guard let pk = o["publicKey"] as? [String: Any], let ch = (pk["challenge"] as? String).flatMap(Data.init(base64url:)),
            let user = pk["user"] as? [String: Any], let uid = (user["id"] as? String).flatMap(Data.init(base64url:)),
            let name = user["name"] as? String
        else { throw BrokerError("start again") }
        let rp = (pk["rp"] as? [String: Any])?["id"] as? String ?? model.broker?.host() ?? ""
        let p = ASAuthorizationPlatformPublicKeyCredentialProvider(relyingPartyIdentifier: rp)
        let req = p.createCredentialRegistrationRequest(challenge: ch, name: name, userID: uid)
        guard let c = try await Ceremony().run(req) as? ASAuthorizationPlatformPublicKeyCredentialRegistration,
            let att = c.rawAttestationObject
        else { throw BrokerError("No passkey was made") }
        let r = try await auth.post(
            "/v1/auth/register/finish",
            [
                "id": c.credentialID.base64url, "rawId": c.credentialID.base64url, "type": "public-key",
                "response": [
                    "clientDataJSON": c.rawClientDataJSON.base64url, "attestationObject": att.base64url,
                    "transports": ["internal", "hybrid"]
                ] as [String: any Sendable]
            ])
        return (try? object(r))?["recoveryCodes"] as? [String] ?? []
    }

    private static func assert(model: AppModel, base: String) async throws {
        guard let auth = model.auth else { throw BrokerError("No broker") }
        let o = try object(try await auth.post("/v1/auth/\(base)/begin"))
        if o["none"] as? Bool == true { return }
        guard let pk = o["publicKey"] as? [String: Any], let ch = (pk["challenge"] as? String).flatMap(Data.init(base64url:)) else {
            throw BrokerError("start again")
        }
        let rp = pk["rpId"] as? String ?? model.broker?.host() ?? ""
        let p = ASAuthorizationPlatformPublicKeyCredentialProvider(relyingPartyIdentifier: rp)
        let req = p.createCredentialAssertionRequest(challenge: ch)
        req.userVerificationPreference = .required
        req.allowedCredentials = ((pk["allowCredentials"] as? [[String: Any]]) ?? []).compactMap {
            ($0["id"] as? String).flatMap(Data.init(base64url:)).map(ASAuthorizationPlatformPublicKeyCredentialDescriptor.init(credentialID:))
        }
        guard let c = try await Ceremony().run(req) as? ASAuthorizationPlatformPublicKeyCredentialAssertion else {
            throw BrokerError("No passkey was used")
        }
        var response: [String: any Sendable] = [
            "clientDataJSON": c.rawClientDataJSON.base64url, "authenticatorData": c.rawAuthenticatorData.base64url,
            "signature": c.signature.base64url
        ]
        if !c.userID.isEmpty { response["userHandle"] = c.userID.base64url }
        try await auth.post(
            "/v1/auth/\(base)/finish",
            [
                "id": c.credentialID.base64url, "rawId": c.credentialID.base64url, "type": "public-key", "response": response
            ])
    }

    /// The second factor after a provider or email sign-in.
    static func signIn(model: AppModel) async throws {
        try await either(model, native: { try await assert(model: model, base: "login") }, web: { _ = try await web(model, mode: "login") })
    }

    /// Face ID or Touch ID right before approving production or turning on a real screen: with this device's key
    /// where it has one, else with a passkey.
    static func stepUp(model: AppModel) async throws {
        if try await DeviceKey.confirm(model: model) { return }
        try await either(model, native: { try await assert(model: model, base: "stepup") }, web: { _ = try await web(model, mode: "stepup") })
    }
}

/// GitHub and Apple sign-in in a browser sheet; the broker hands the session back on the app's scheme.
@MainActor
enum OAuth {
    /// Signs in (or with `connect`, links the provider to the signed-in owner). True when the passkey is still needed.
    @discardableResult
    static func signIn(_ provider: String, model: AppModel, setup: String? = nil, connect: Bool = false) async throws -> Bool {
        guard let auth = model.auth else { throw BrokerError("No broker") }
        var url = auth.oauthURL(provider, setup: setup, connect: connect, native: AppInfo.scheme)
        let signedIn = model.authState?.signedIn == true
        if signedIn {
            let path = url.path() + (url.query().map { "?\($0)" } ?? "")
            url = auth.enterURL(ticket: try await auth.ticket(), next: path)
        }
        let back = SignInAnswer(try await WebAuth.open(url, remembers: !signedIn && !connect))
        let result = back["result"] ?? ""
        if result.hasPrefix("error:") { throw BrokerError(String(result.dropFirst(6))) }
        if let code = back["redeem"] { return try await auth.redeem(code) }
        return result == "passkey"
    }
}

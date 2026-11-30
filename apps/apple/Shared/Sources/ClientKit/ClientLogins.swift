import CoreFFI
import Foundation
import Observation
import SwiftProtobuf
import Wire

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// Sign-ins and model lists: one sign-in per harness, held by the broker for every computer.
extension Client {
    /// Every harness's shared sign-in, with the methods its CLI has.
    @discardableResult
    public func loadLogins() async throws -> [Protocol_V1_Login] {
        let r = try await send(.loginList(Protocol_V1_LoginList()))
        guard case .logins(let ls)? = r.result else { return [] }
        for l in ls.logins { logins[l.harness] = l }
        return ls.logins
    }

    /// Runs the harness's own sign-in on a computer; its steps arrive as `loginSteps[id]`.
    public func startLogin(_ harness: String, method: String) async throws -> Protocol_V1_Login {
        loginSteps["login:\(harness)"] = nil
        var m = Protocol_V1_LoginStart()
        m.harness = harness
        m.method = method
        let r = try await send(.loginStart(m))
        guard case .login(let l)? = r.result else { throw BrokerError("No sign-in", code: "internal") }
        logins[l.harness] = l
        return l
    }

    /// A pasted code or key for a sign-in (`method` picks a key method).
    public func answerLogin(_ id: String, code: String, method: String = "") async throws -> Protocol_V1_Login {
        var m = Protocol_V1_LoginAnswer()
        m.id = id
        m.code = code
        m.method = method
        let r = try await send(.loginAnswer(m))
        guard case .login(let l)? = r.result else { throw BrokerError("No sign-in", code: "internal") }
        logins[l.harness] = l
        return l
    }

    public func cancelLogin(_ id: String) async {
        var m = Protocol_V1_LoginCancel()
        m.id = id
        loginSteps[id] = nil
        _ = try? await send(.loginCancel(m))
    }

    /// Sign out: the stored sign-in is deleted and runs on it pause.
    public func endLogin(_ id: String) async throws {
        var m = Protocol_V1_LoginEnd()
        m.id = id
        let r = try await send(.loginEnd(m))
        if case .login(let l)? = r.result { logins[l.harness] = l }
    }

    /// The harness's models as its CLI lists them; `refresh` asks the CLI again.
    public func models(_ harness: String, refresh: Bool = false) async throws -> Protocol_V1_Models {
        var m = Protocol_V1_ModelsList()
        m.harness = harness
        m.refresh = refresh
        let r = try await send(.modelsList(m))
        guard case .models(let ms)? = r.result else { return Protocol_V1_Models() }
        for x in ms.models where !x.name.isEmpty { Fmt.modelNames[x.id] = x.name }
        return ms
    }
}

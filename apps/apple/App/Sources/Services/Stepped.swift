import AuthenticationServices
import ClientKit
import CoreFFI

extension AppModel {
    @discardableResult
    func stepped(_ params: Params) async throws -> Response {
        guard let client else { throw CancellationError() }
        do {
            return try await client.send(params)
        } catch let error where BrokerError.needsPasskey(error) {
            try await Passkeys.stepUp(model: self)
            return try await client.send(params)
        }
    }

    @discardableResult
    func steps(_ params: Params) async -> Bool {
        do {
            try await stepped(params)
            return true
        } catch {
            if !error.isCancel { show(error.localizedDescription) }
            return false
        }
    }
}

extension Error {
    var isCancel: Bool {
        switch self {
        case is CancellationError: true
        case let e as BrokerError: e.message == "Canceled"
        case let e as ASAuthorizationError: e.code == .canceled
        case let e as ASWebAuthenticationSessionError: e.code == .canceledLogin
        default: false
        }
    }
}

extension Protocol_V1_ProjectUpdate {
    init(_ p: Project) {
        self.init()
        id = p.id
        name = p.name
        instructions = p.instructions
        repos = p.repos
        sessionVisibility = p.sessionVisibility
        icon = p.icon
        color = p.color
    }
}

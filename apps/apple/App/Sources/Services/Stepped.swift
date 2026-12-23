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

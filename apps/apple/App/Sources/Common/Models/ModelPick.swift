import AppRules
import ClientKit
import DesignSystem
import SwiftUI

typealias ModelInfo = Protocol_V1_ModelInfo

struct ModelPick {
    let harness: String
    let model: String
    let agents: [String]
    let pick: (String, String) -> Void

    static let threadAgents = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli"]
    static let hostAgents = ["claude-code", "codex", "opencode"]
}

@MainActor
@Observable
final class ModelLists {
    static let shared = ModelLists()
    private(set) var lists: [String: Protocol_V1_Models] = [:]
    private(set) var failed: [String: String] = [:]

    func load(_ harness: String, _ client: Client, refresh: Bool = false) async {
        guard !harness.isEmpty else { return }
        do {
            let got = try await client.models(harness, refresh: refresh)
            if lists[harness] != got { lists[harness] = got }
            if failed[harness] != nil { failed[harness] = nil }
        } catch is CancellationError {
            return
        } catch {
            failed[harness] = error.localizedDescription
        }
    }

    func models(_ harness: String) -> [ModelInfo] { lists[harness]?.models ?? [] }

    func name(_ harness: String, _ model: String) -> String {
        if harness.isEmpty { return "Automatic" }
        let list = models(harness)
        let found = model.isEmpty ? list.first(where: \.isDefault) : list.first { $0.id == model }
        if let found { return found.said }
        return model.isEmpty ? Fmt.harness(harness) : model
    }

    func answered(_ harness: String) -> Bool { harness.isEmpty || lists[harness] != nil || failed[harness] != nil }

    func choice(_ harness: String, _ model: String) -> String {
        model.isEmpty ? "Default" : models(harness).first { $0.id == model }?.said ?? model
    }
}

extension ModelInfo {
    var said: String { (name.isEmpty ? id : name).replacing(" (recommended)", with: "") }
}

private struct LoadsModels: ViewModifier {
    @Environment(Client.self) private var client
    let harness: String

    func body(content: Content) -> some View {
        content.task(id: "\(harness) \(client.modelRevs[harness] ?? 0)") { await ModelLists.shared.load(harness, client) }
    }
}

extension View {
    func loadsModels(_ harness: String) -> some View { modifier(LoadsModels(harness: harness)) }
}

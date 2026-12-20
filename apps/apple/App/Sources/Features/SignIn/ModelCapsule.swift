import ClientKit
import DesignSystem
import SwiftUI

/// What the composer's model capsule shows and changes: the agent and model in use, the agents the Agent row offers,
/// and what a tap on a model does with the two.
struct ModelPick {
    var harness: String
    var model: String
    var agents: [String]
    var pick: (String, String) -> Void

    /// The agents a thread can be put on, in the menu's order.
    static let threadAgents = ["claude-code", "codex", "opencode", "grok-build", "gemini-cli"]
    /// The agents that can host the coordinator.
    static let hostAgents = ["claude-code", "codex", "opencode"]
}

/// The model capsule in the composer (design system 59 and 60): the name of the model that will answer, in words
/// only. On iPhone it is in the bar's second row while you write; on the Mac and iPad it ends the field. A tap opens
/// the model picker with the Agent row: a popover at the capsule on the Mac, a sheet elsewhere.
struct ModelCapsule: View {
    @Environment(Client.self) private var client
    let pick: ModelPick
    /// The widest it may be beside the words. In a row of its own it has none: the row gives it what is free.
    var most: CGFloat? = 124
    @State private var open = false
    @State private var list: [ModelInfo] = []

    /// The model's own name; on Default the model the agent resolves to, and the agent's name until that is known.
    private var label: String {
        if pick.harness.isEmpty { return "Automatic" }
        let m = pick.model.isEmpty ? list.first(where: \.isDefault) : list.first { $0.id == pick.model }
        if let m { return m.name.isEmpty ? m.id : m.name }
        return pick.model.isEmpty ? Fmt.harness(pick.harness) : pick.model
    }

    private var picker: some View {
        ModelPicker(harness: pick.harness, selected: pick.model, agents: pick.agents, pickAgent: pick.pick) { _ in }
    }

    var body: some View {
        Button {
            open = true
        } label: {
            Text(label)
                .font(.scaled(size: Theme.mac ? 12 : 14, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
                .truncationMode(.tail)
                .padding(.horizontal, 11)
                .frame(height: 32)
                .background(Capsule().fill(Theme.overlay(0.1)))
                .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .frame(maxWidth: most)
        .frame(height: 40)
        .accessibilityLabel("Model")
        .accessibilityValue(label)
        .accessibilityIdentifier("model-capsule")
        #if os(macOS)
            .popover(isPresented: $open, arrowEdge: .top) { picker.frame(width: 360, height: 460) }
        #else
            .sheet(isPresented: $open) { picker }
        #endif
        .task(id: "\(pick.harness) \(client.modelRevs[pick.harness] ?? 0)") {
            guard !pick.harness.isEmpty else { return }
            if let l = try? await client.models(pick.harness) { list = l.models }
        }
    }
}

import AppRules
import DesignSystem
import SwiftUI

struct ModelCell: View {
    var label = "Model"
    let harness: String
    let model: String
    var id = ""
    let pick: (String) -> Void
    @State private var open = false

    var body: some View {
        Cell(label, value: ModelLists.shared.choice(harness, model)) { open = true }
            .loadsModels(harness)
            .accessibilityIdentifier(id)
            .modifier(OpensModels(pick: ModelPick(harness: harness, model: model, agents: [harness]) { _, model in pick(model) }, open: $open))
    }
}

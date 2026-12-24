import ClientKit
import DesignSystem
import SwiftUI

struct PasskeySheet<Content: View>: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let title: String
    let question: String
    let id: String
    let change: Params
    var ready = true
    @ViewBuilder let content: Content
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        SheetPage(title, width: 360) {
            SheetQuestion(question)
            content
            Refused(error)
        } foot: {
            Button("Continue with Passkey") { Task { await go() } }
                .buttonStyle(.main.wide)
                .disabled(busy || !ready)
                .accessibilityIdentifier("\(id)-continue")
        }
        .region("\(id)-sheet")
    }

    private func go() async {
        busy = true
        error = ""
        defer { busy = false }
        do {
            try await model.stepped(change)
            if case .machineDecide = change { _ = try? await model.client?.loadWorkers() }
            model.haptic(.success)
            dismiss()
        } catch {
            if !error.isCancel { self.error = error.localizedDescription }
        }
    }
}

extension PasskeySheet where Content == EmptyView {
    init(title: String, question: String, id: String, change: Params) {
        self.init(title: title, question: question, id: id, change: change) { EmptyView() }
    }
}

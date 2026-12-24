import ClientKit
import DesignSystem
import SwiftUI

struct PasskeySheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let title: String
    let question: String
    let id: String
    let change: Params
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        SheetPage(title, width: 360) {
            SheetQuestion(question)
            Refused(error)
        } foot: {
            Button("Continue with Passkey") { Task { await go() } }
                .buttonStyle(.main.wide)
                .disabled(busy)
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
            model.haptic(.success)
            dismiss()
        } catch {
            if !error.isCancel { self.error = error.localizedDescription }
        }
    }
}

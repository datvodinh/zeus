import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// In place of the composer of a project lost with its removed computer (contract 20, D5): what is here is all that
/// is left and nothing can run in it, so the one thing to do is Archive.
struct LostSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project
    @State private var busy = false

    /// The reason, in the prototype's words.
    static func words(_ p: Project) -> String {
        "\(p.lostWith) was removed and kept no copy of \(p.name). What is here is all that is left; nothing can run in it."
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            Text(Self.words(project))
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .fixedSize(horizontal: false, vertical: true)
                .accessibilityIdentifier("chat-lost")
            HStack {
                Spacer(minLength: 0)
                Button {
                    Task { await archive() }
                } label: {
                    Text("Archive \(project.name)")
                }
                .buttonStyle(.pill)
                .disabled(busy)
                .accessibilityIdentifier("chat-lost-archive")
            }
        }
        .padding(16)
        .background(Theme.overlay(0.06), in: RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous))
        .padding(.horizontal, Theme.S.edge)
        .padding(.bottom, 8)
    }

    private func archive() async {
        busy = true
        defer { busy = false }
        await model.setFlags(project.id, archived: true)
        if model.project(project.id) == nil {
            nav.forget(project.id) { _ in false }
            model.haptic(.success)
        }
    }
}

import ClientKit
import DesignSystem
import SwiftUI

struct Lost: View {
    @Environment(AppModel.self) private var model
    @Environment(Nav.self) private var nav
    let project: Project
    @State private var busy = false

    var body: some View {
        Dock(asks: true) {
            VStack(spacing: 0) {
                AskWords(question: "\(project.lostWith) was removed") {
                    Text("It kept no copy of \(project.name). What is here is all that is left, and nothing can run in it.")
                        .words(.sub)
                        .foregroundStyle(Theme.text2)
                        .fixedSize(horizontal: false, vertical: true)
                }
                Button("Archive \(project.name)") { Task { await archive() } }
                    .buttonStyle(.main.wide)
                    .disabled(busy)
                    .accessibilityIdentifier("chat-lost-archive")
            }
            .padding(Kit.pick(10, pad: 12, mac: 12))
        }
        .region("chat-lost")
    }

    private func archive() async {
        busy = true
        defer { busy = false }
        guard await model.setFlags(project.id, archived: true) else { return }
        nav.forget(project.id)
        model.haptic(.success)
    }
}

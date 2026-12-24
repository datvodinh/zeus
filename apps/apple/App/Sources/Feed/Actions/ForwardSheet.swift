import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ForwardSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let m: MessageRef
    @State private var more = false

    var body: some View {
        let threads = client.threads(m.project).sorted { $0.updatedMs > $1.updatedMs }
        let open = threads.filter { $0.state != "done" }
        let done = threads.filter { $0.state == "done" }
        SheetPage("Forward To") {
            Rows { Cell("New Thread") { send("") }.accessibilityIdentifier("forward-new") }
            Rows { ForEach(open) { row($0) } }
            Rows("Done") {
                ForEach(more ? done : Array(done.prefix(3))) { row($0) }
                if !more, done.count > 3 {
                    Button {
                        withAnimation(.settle) { more = true }
                    } label: {
                        Text("\(done.count - 3) more").words(.body).foregroundStyle(Theme.text2).row()
                    }
                    .buttonStyle(.row)
                    .accessibilityIdentifier("forward-more")
                }
            }
        }
        .region("forward-sheet")
    }

    private func row(_ t: ThreadVm) -> some View {
        Cell(t.title) { send(t.id) }.accessibilityIdentifier("forward-thread")
    }

    private func send(_ thread: String) {
        Task { await MessageActions.shared.forward(m, to: thread, model: model) }
    }
}

import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ThreadDock: View {
    @Environment(AppModel.self) private var model
    let id: String
    let tv: ThreadView

    var body: some View {
        let t = tv.thread
        Dock {
            MessageBox(stream: Streams.thread(id), pick: .of(t, model), running: t?.active == true && t?.state == "working", stop: stop) { text, reply in
                await send(text, reply)
            }
        }
    }

    private func stop() {
        model.haptic(.stop)
        Task { await model.act(id, "stop") }
    }

    private func send(_ text: String, _ reply: String) async -> Bool {
        let quote = Quotes.shared.held[id]
        let done = await model.run(
            .threadSend(
                .with {
                    $0.thread = id
                    $0.text = text
                    $0.replyTo = reply
                    if let quote { $0.quote = quote }
                }))
        guard done != nil else { return false }
        model.haptic(.send)
        Quotes.shared.held[id] = nil
        return true
    }
}

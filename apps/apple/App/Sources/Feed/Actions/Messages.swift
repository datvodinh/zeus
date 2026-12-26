import ClientKit
import CoreFFI
import SwiftUI

struct MessageRef: Equatable, Identifiable {
    let stream: String
    let id: String
    let text: String
    let mine: Bool
    let project: String
}

@MainActor
@Observable
final class MessageActions {
    static let shared = MessageActions()
    nonisolated static let reactions = ["👍", "❤️", "🎉", "👀", "⚠️"]

    var editing: MessageRef?
    var replying: MessageRef?
    var forwarding: MessageRef?

    nonisolated static func key(_ id: String) -> String { "message:\(id)" }

    func waits(_ id: String) -> Bool { Later.shared.waits(Self.key(id)) }
    func isOut(_ id: String) -> Bool { Later.shared.isOut(Self.key(id)) }
    func isGone(_ id: String) -> Bool { Later.shared.stages[Self.key(id)] == .sent }

    func reply(_ m: MessageRef) {
        editing = nil
        replying = m
    }

    func edit(_ m: MessageRef) {
        replying = nil
        editing = m
    }

    func cancel() {
        replying = nil
        editing = nil
    }

    func react(_ m: MessageRef, _ emoji: String, on: Bool, model: AppModel) {
        Task {
            await model.run(
                .messageReact(
                    .with {
                        $0.stream = m.stream
                        $0.message = m.id
                        $0.emoji = emoji
                        $0.on = on
                    }))
        }
    }

    func delete(_ m: MessageRef, model: AppModel) {
        if editing?.id == m.id { editing = nil }
        if replying?.id == m.id { replying = nil }
        withAnimation(.settle) {
            Later.shared.hold(Self.key(m.id), "", model: model) {
                try await model.stepped(
                    .messageDelete(
                        .with {
                            $0.stream = m.stream
                            $0.message = m.id
                        }))
            }
        }
    }

    func undo(_ id: String) { withAnimation(.settle) { Later.shared.undo(Self.key(id)) } }

    func save(_ text: String, model: AppModel) async -> Bool {
        guard let m = editing else { return false }
        editing = nil
        guard text != m.text else { return true }
        return await model.run(
            .messageEdit(
                .with {
                    $0.stream = m.stream
                    $0.message = m.id
                    $0.text = text
                })) != nil
    }

    func forward(_ m: MessageRef, to thread: String, model: AppModel) async {
        forwarding = nil
        let done = await model.run(
            .messageForward(
                .with {
                    $0.stream = m.stream
                    $0.message = m.id
                    $0.thread = thread
                    $0.new = thread.isEmpty
                }))
        guard done != nil else { return }
        model.haptic(.success)
        model.show(thread.isEmpty ? "Forwarded to a new thread" : "Forwarded")
    }
}

extension MessageRef {
    @MainActor
    static func lastMine(_ client: Client, stream: String) -> MessageRef? {
        let parts = stream.split(separator: ":", maxSplits: 1).map(String.init)
        guard parts.count == 2 else { return nil }
        let inThread = parts[0] == "thread"
        let items = inThread ? client.thread(parts[1]).items : client.chat(parts[1]).items
        let project = inThread ? client.thread(parts[1]).thread?.project ?? "" : parts[1]
        for it in items.reversed() where it.marks?.deleted != true && !Later.shared.isOut(MessageActions.key(it.itemId)) {
            switch it {
            case .message(let id, _, let author, _, let text, _, _, _, _, _, _, _, _) where author == "human" && !text.isEmpty:
                return MessageRef(stream: stream, id: id, text: text, mine: true, project: project)
            case .you(let id, _, let text, _, let author, _, _) where author != "coordinator":
                return MessageRef(stream: stream, id: id, text: text, mine: true, project: project)
            default: continue
            }
        }
        return nil
    }
}

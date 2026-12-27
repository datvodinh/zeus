import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct ChatScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.online) private var online
    let project: String
    var inbox: InInbox?
    @State private var listens = false
    @State private var time = Fmt.nowMs()

    var body: some View {
        let chat = client.chat(project)
        let p = model.project(project)
        let facts = ChatFacts(p, fleet: client.fleet(), threads: chat.threads, asking: chat.items.asking)
        let posts = client.outbox.pending(project)
        let ready = chat.loaded || !posts.isEmpty
        let found = nav.found?.step(chat: project, loaded: chat.loaded, ids: chat.items.map(\.itemId))
        Loading(ready: ready, failed: client.loadFailure("this chat", loaded: chat.loaded, model: model)) {
            ZStack {
                if chat.items.isEmpty, posts.isEmpty {
                    if let p { NewChat(project: p, facts: facts, send: send).transition(.opacity) }
                } else {
                    FeedScroll(
                        stream: Streams.chat(project), items: chat.items, last: last(chat, posts), sent: posts.last?.id ?? "",
                        reveal: { if case .show(let id)? = found { id } else { nil } }(), revealed: { nav.found = nil }
                    ) {
                        FeedView(
                            items: chat.items, stream: Streams.chat(project), project: project, look: model.look(project),
                            now: now(chat, facts, posts), live: FeedLive(inTurn: chat.working, blocked: false), loaded: chat.loaded,
                            threads: chat.threads, pulls: chat.pulls, posts: posts
                        ) {
                            if facts.away, !facts.machine.isEmpty, posts.isEmpty, chat.items.last?.isYours == true {
                                Under { Text(facts.restoring ? "Sends after the restore" : "Sends when \(facts.machine) is back") }
                                    .accessibilityIdentifier("chat-waits")
                            }
                            if let p { ChooseRepository(project: p) }
                        } aside: {
                        }
                    }
                    .transition(.opacity)
                }
            }
            .animation(.fade, value: chat.items.isEmpty && posts.isEmpty)
        } skeleton: {
            ChatBones()
        }
        .lower {
            if let inbox {
                Dock(asks: true) { inbox.ask }
            } else {
                ChatDock(project: project, p: p, chat: chat, listens: $listens, send: send)
            }
        }
        .pages(with: chat.items.openQuestions.first?.id)
        .modifier(ForwardHost())
        .fileDrop(project: project, on: inbox == nil && p?.lostWith.isEmpty != false)
        .screen()
        .bar(title(p)) {
            ChatLine(facts: facts)
        } buttons: {
            if let inbox { inbox.menu } else if !Kit.wide { ThreadsButton(project: project, busy: facts.busy) }
        }
        .region("chat-feed")
        .onChange(of: chat.working) { was, now in if was, !now { model.haptic(.turnDone) } }
        .onChange(of: found == .drop, initial: true) { _, drop in if drop { nav.found = nil } }
        .onChange(of: chat.items.count) { _, _ in model.markRead(project) }
        .task(id: chat.working) {
            while chat.working, !Task.isCancelled {
                time = Fmt.nowMs()
                try? await Task.sleep(for: .seconds(30))
            }
        }
        .task(id: project) {
            if inbox == nil { nav.lastProject = project }
            model.markRead(project)
            await client.watching([Streams.chat(project), Streams.fleet])
        }
    }

    private func title(_ p: Project?) -> BarName {
        let name = p?.name ?? ""
        return BarName(
            name: name, look: model.look(project), mood: p?.mood, label: inbox == nil ? "\(name), settings" : "Open \(name)", id: "project-name-capsule",
            project: inbox == nil ? project : nil, action: inbox == nil ? nil : { nav.open(.chat(project)) }, back: inbox?.back)
    }

    private func now(_ chat: ChatView, _ facts: ChatFacts, _ posts: [Outbox.Item]) -> Now {
        if let trouble = facts.trouble, online { return Now(words: trouble.words) }
        let sends = online && posts.contains { $0.state == .sent || $0.state != .failed && $0.files.isEmpty }
        return .chat(chat, sends: sends, listens: listens, ms: chat.workingSinceMs > 0 ? time - chat.workingSinceMs : 0)
    }

    private func last(_ chat: ChatView, _ posts: [Outbox.Item]) -> String {
        "\(chat.items.count) \(chat.items.last?.hashValue ?? 0) \(chat.working) \(posts.map { "\($0.id)\($0.state)" })"
    }

    private func send(_ text: String, _ reply: String = "") {
        client.outbox.send(project: project, text: text, replyTo: reply)
        model.haptic(.send)
    }
}

struct ChatBones: View {
    var body: some View {
        VStack(alignment: .trailing, spacing: FeedStand.gap) {
            Spacer(minLength: 0)
            Bone(width: 226, height: 44, radius: 22)
            Bone(height: 106, radius: Kit.now.radius.card)
            Bone(width: 150, height: 44, radius: 22)
            Bone(height: 156, radius: Kit.now.radius.card)
        }
        .padding(.horizontal, Kit.pick(16, pad: 28, mac: 28))
        .padding(.bottom, 14)
        .frame(maxWidth: Kit.wide ? 776 : .infinity, maxHeight: .infinity)
        .frame(maxWidth: .infinity)
        .clipped()
    }
}

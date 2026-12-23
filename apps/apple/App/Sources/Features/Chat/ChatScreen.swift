import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Project chat with the coordinator (design system v1.8): the status line, then prose with inline thread tags,
/// threads' posts under their connectors, question panels and file chips, then the one-row composer.
struct ChatScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    @State private var seen: Set<String> = []
    @State private var marked: FoundRow?

    var body: some View {
        let chat = client.chat(project)
        let p = model.project(project)
        let name = p?.name ?? ""
        let working = chat.threads.filter { $0.state == "working" && !$0.rested }
        let open = chat.items.compactMap { if case .question(_, _, let q) = $0, q.state == "open" { q } else { nil } }
        let jump = open.first { !seen.contains($0.id) }
        let outbox = client.outbox.pending(project)
        // The coordinator runs on one of your computers: while that one is off, the chat says so and messages wait.
        let host = client.fleet().machines.first { $0.id == p?.coordinatorMachine }
        let away = host.map { !$0.online } ?? false
        // It runs on its standby until the computer it was taken for is back.
        let home = client.fleet().machines.first { $0.id == p?.standbyFor }
        let onStandby = if let host, let home { "On \(host.name) until \(home.name) is back" } else { "" }
        // It is being restored from its backup on another computer: the chat says where, and messages wait for that.
        let restoring = p?.coordinatorState == "restoring" ? client.fleet().machines.first { $0.id == p?.restoringOn }?.name ?? "" : ""
        // It is being carried to the computer chosen for it: the chat says where it goes.
        let movingTo = p?.coordinatorState == "moving" ? host?.name ?? "" : ""
        // Lost with its removed computer (D5): read only, with the reason and Archive in place of the composer.
        let lost = !(p?.lostWith ?? "").isEmpty
        let found = nav.found?.step(chat: project, loaded: chat.loaded, ids: chat.items.map(\.itemId))
        let status = ChatStatusLine(
            working: working.count, needs: max(open.count, chat.threads.filter { $0.state == "needs_you" }.count),
            away: away ? host?.name ?? "" : "", standby: onStandby, restoring: restoring, moving: movingTo, lost: lost,
            inline: DeskLook.pointer)
        VStack(spacing: 0) {
            Loading(ready: chat.loaded || !outbox.isEmpty, failed: client.loadFailure("this chat", loaded: chat.loaded, model: model)) {
                let empty = chat.items.isEmpty && outbox.isEmpty
                ZStack {
                    Color.clear
                    if empty, let p {
                        NewChat(project: p, host: host?.name ?? "", away: away) { text in
                            client.outbox.send(project: project, text: text)
                            model.haptic(.send)
                        }
                        .transition(.opacity)
                    } else if !empty {
                        FeedScroll(
                            last: "\(chat.items.count):\(chat.items.last?.hashValue ?? 0):\(chat.working):\(outbox.map { "\($0.id)\($0.state)" })",
                            jump: jump.map { q in (id: "q:\(q.id)", title: q.from == "coordinator" || q.threadTitle.isEmpty ? "A question" : "\(q.threadTitle) asks") },
                            reveal: { if case .show(let id)? = found { id } else { nil } }(),
                            revealed: {
                                marked = FoundRow(id: $0)
                                nav.found = nil
                            }
                        ) {
                            FeedView(
                                items: chat.items, stream: Streams.chat(project), project: project, working: chat.working, workingSince: chat.workingSinceMs, pulls: chat.pulls)
                            ForEach(outbox) { PendingBubble(item: $0, outbox: client.outbox) }
                            if away, let host, outbox.isEmpty, Self.lastIsYours(chat.items) {
                                Text(restoring.isEmpty ? "Sends when \(host.name) is back" : "Sends after the restore")
                                    .font(.scaled(size: 16))
                                    .foregroundStyle(Theme.text3)
                                    .frame(maxWidth: .infinity, alignment: .trailing)
                                    .accessibilityIdentifier("chat-waits")
                            }
                        } header: { proxy in
                            FindBar(stream: Streams.chat(project), items: chat.items, proxy: proxy)
                        }
                        .environment(\.foundRow, marked)
                        .environment(
                            \.questionSeen,
                            { id, on in
                                if on { seen.insert(id) } else { seen.remove(id) }
                            }
                        )
                        .region("chat-feed")
                    }
                }
                .animation(.fade, value: empty)
            } skeleton: {
                ChatSkeleton()
            }
            // No fill of its own: the chat runs under the bar and this line, and the system's soft edge is all that covers it.
            .safeAreaBar(edge: .top, spacing: 0) {
                if !status.inline { status.modifier(TouchClosesKeyboard(alone: false)) }
            }
            .safeAreaBar(edge: .bottom) {
                if lost, let p {
                    LostSheet(project: p)
                } else {
                    Composer(project: project, stream: Streams.chat(project), modelPick: hostPick) { text, reply in
                        client.outbox.send(project: project, text: text, replyTo: reply)
                        model.haptic(.send)
                        return true
                    }
                }
            }
        }
        .holdHost(project: project)
        .fileDrop(project: project, on: !lost)
        .fileHost()
        .onChange(of: chat.working) { was, now in if was, !now { model.haptic(.turnDone) } }
        .onChange(of: found == .drop, initial: true) { _, drop in if drop { nav.found = nil } }
        .onChange(of: chat.items.count) { _, _ in model.markRead(project) }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(name)
        .inlineTitle()
        .toolbar {
            ChatBar(
                nav: nav, project: project, vm: p, dot: !open.isEmpty || chat.threads.contains { $0.state == "needs_you" },
                desk: nav.desk, pane: nav.pane, top: nav.projectsPath.last, status: status.inline ? status : nil,
                settings: nav.projectSettings == project)
        }
        .task(id: project) {
            nav.lastProject = project
            model.markRead(project)
            await client.watching([Streams.chat(project), Streams.fleet])
        }
    }

    /// The last thing in the chat is your own message: with the coordinator's computer off, it waits there.
    private static func lastIsYours(_ items: [Item]) -> Bool {
        if case .message(_, _, let author, _, _, _, _, _, _, _, _, _, _)? = items.last { return author == "human" }
        return false
    }

    /// The model capsule: the coordinator's agent and model, the first entry of its order. A pick puts that agent's
    /// entry first with the model; the others keep their order behind it as the fallbacks (design system 59).
    private var hostPick: ModelPick? {
        guard let s = model.settings, let first = s.coordinatorHosts.first else { return nil }
        return ModelPick(harness: first.harness, model: first.model, agents: ModelPick.hostAgents) { harness, m in
            var host = s.coordinatorHosts.first { $0.harness == harness } ?? .with { $0.harness = harness }
            host.model = m
            host.noLogin = false
            var next = s
            next.coordinatorHosts = [host] + s.coordinatorHosts.filter { $0.harness != harness }
            Task { await model.saveSettings(next) }
        }
    }
}

/// A message still on its way out: 50% while it waits for the connection ("Sends when online"); after three failed
/// tries it stays at full strength with "Not sent · Retry" under it (tap to retry, long press to delete).
struct PendingBubble: View {
    @Environment(Client.self) private var client
    let item: Outbox.Item
    let outbox: Outbox

    var body: some View {
        let failed = item.state == .failed
        let files = client.attachments.items(item.files)
        let uploading = files.contains { if case .uploading = $0.state { true } else { false } }
        let waiting = item.state == .queued && !uploading
        // swiftlint:disable:next accessibility_trait_for_button - a button only while failed: the trait is added below then
        VStack(alignment: .trailing, spacing: 4) {
            if !files.isEmpty {
                SentFiles(project: item.project, files: files.map { FileRefVm(path: $0.path.isEmpty ? $0.name : $0.path, size: $0.size, mime: $0.mime) })
                    .opacity(failed ? 1 : 0.5)
            }
            if !item.text.isEmpty { YouBubble(text: item.text).opacity(waiting ? 0.5 : 1) }
            if failed {
                HStack(spacing: 6) {
                    MarkGlyph(mark: .failed)
                    Text("Not sent").foregroundStyle(Theme.danger)
                    Text("\u{00B7}").foregroundStyle(Theme.text3)
                    Text("Retry").fontWeight(.semibold).foregroundStyle(Theme.text)
                }
                .font(.scaled(size: 16))
            } else if waiting || uploading {
                Text(uploading ? "Sending" : "Sends when online")
                    .font(.scaled(size: 16))
                    .foregroundStyle(Theme.text3)
            }
        }
        .frame(maxWidth: .infinity, alignment: .trailing)
        .contentShape(Rectangle())
        .onTapGesture { if failed { outbox.retry(item.id) } }
        .contextMenu {
            if failed {
                Button("Retry") { outbox.retry(item.id) }
                Button("Delete", role: .destructive) { outbox.delete(item.id) }
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier(failed ? "failed-message" : waiting ? "queued-message" : "you-message")
        .accessibilityAddTraits(failed ? .isButton : [])
    }
}

/// Under the chat title (design system 22): "● 1 working · ■ 1 needs you", "Offline · ■ 1 needs you", "linux-01 is
/// offline", or "On mac-studio until linux-01 is back" on the standby, in a glass capsule: the chat scrolls under it.
/// With nothing to say the row is gone and the chat has its height.
struct ChatStatusLine: View {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    let working: Int
    let needs: Int
    /// The coordinator's computer, by name, while it is off.
    var away = ""
    /// "On mac-studio until linux-01 is back" while the project runs on its standby computer.
    var standby = ""
    /// The computer the project is being restored on, by name, while it is.
    var restoring = ""
    /// The computer the project is being carried to, by name, while it is.
    var moving = ""
    /// The project was lost with its removed computer: the line says only that.
    var lost = false
    /// The Mac draws it as the second line of the toolbar's title, with no capsule of its own.
    var inline = false
    @State private var now = Date()

    var body: some View {
        let k = ConnectionCapsule.kind(client: client, model: model, now: now)
        let down = k == .offline || k == .unreachable
        let busy = working > 0 || needs > 0
        let quiet = !lost && !down && !busy && restoring.isEmpty && moving.isEmpty && away.isEmpty && standby.isEmpty
        Group {
            if inline {
                if !quiet {
                    words(down: down, busy: busy)
                        .font(.mac(size: DeskLook.small))
                        .monospacedDigit()
                        .accessibilityElement(children: .combine)
                        .accessibilityIdentifier("chat-status")
                }
            } else {
                Color.clear
                    .frame(maxWidth: .infinity)
                    .frame(height: quiet ? 0 : CGFloat(32).kit)
                    .overlay { if !quiet { line(down: down, busy: busy).padding(.horizontal, Theme.S.edge) } }
            }
        }
        .task(id: client.downSince) {
            while !Task.isCancelled, client.downSince != nil {
                now = Date()
                try? await Task.sleep(for: .seconds(5))
            }
        }
    }

    private func line(down: Bool, busy: Bool) -> some View {
        words(down: down, busy: busy)
            .font(.scaled(size: 16))
            .monospacedDigit()
            .padding(.horizontal, 14)
            .frame(height: CGFloat(32).kit)
            .glassEffect(Theme.glassOverContent, in: .capsule)
            .animation(.settle, value: working)
            .animation(.settle, value: needs)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("chat-status")
    }

    private func words(down: Bool, busy: Bool) -> some View {
        HStack(spacing: inline ? 4 : 6) {
            if lost {
                MarkGlyph(mark: .offline)
                Text("Its computer was removed").foregroundStyle(Theme.text2).accessibilityIdentifier("coordinator-lost")
            } else if down {
                Image(systemName: "wifi.slash").font(.scaled(size: inline ? 13 : 16)).foregroundStyle(Theme.text2).accessibilityHidden(true)
                Text("Offline").foregroundStyle(Theme.text2)
                if needs > 0 { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            } else if !restoring.isEmpty {
                MarkGlyph(mark: .running)
                Text("Restoring on \(restoring)").foregroundStyle(Theme.text2).lineLimit(1).accessibilityIdentifier("coordinator-restoring")
                if needs > 0 { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            } else if !moving.isEmpty {
                MarkGlyph(mark: .running)
                Text("Moving to \(moving)").foregroundStyle(Theme.text2).lineLimit(1).accessibilityIdentifier("coordinator-moving")
                if needs > 0 || working > 0 { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            } else if !away.isEmpty {
                MarkGlyph(mark: .offline)
                Text("\(away) is offline").foregroundStyle(Theme.text2).accessibilityIdentifier("coordinator-away")
                if needs > 0 { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            } else if !busy, !standby.isEmpty {
                Text(standby).foregroundStyle(Theme.text2).lineLimit(1).accessibilityIdentifier("coordinator-standby-line")
            }
            if working > 0, !down, !lost, away.isEmpty {
                Circle().fill(Theme.text).frame(width: inline ? 6 : 7, height: inline ? 6 : 7)
                Text("\(working) working").contentTransition(.numericText()).foregroundStyle(Theme.text2)
            }
            if working > 0, needs > 0, !down, !lost, away.isEmpty { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            if needs > 0, !lost {
                RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.accent).frame(width: inline ? 7 : 9, height: inline ? 7 : 9)
                Text("\(needs) needs you").contentTransition(.numericText()).foregroundStyle(Theme.text)
            }
        }
    }
}

/// The chat while its first page loads, anchored to the bottom like the feed: coordinator lines, your bubble, a
/// thread card.
struct ChatSkeleton: View {
    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 22) {
                Spacer(minLength: 0)
                VStack(alignment: .leading, spacing: 8) {
                    SkeletonBar(size: .small, width: 84)
                    SkeletonBar(width: 260)
                    SkeletonBar(width: 220)
                }
                HStack {
                    Spacer(minLength: 60)
                    SkeletonBlock(radius: Theme.R.bubble).frame(width: 190, height: 38)
                }
                VStack(alignment: .leading, spacing: 8) {
                    SkeletonBar(size: .small, width: 84)
                    SkeletonBar(width: 280)
                    SkeletonBar(width: 240)
                    SkeletonBar(width: 150)
                }
                SkeletonBlock(radius: Theme.R.card).frame(height: 86)
                HStack {
                    Spacer(minLength: 60)
                    SkeletonBlock(radius: Theme.R.bubble).frame(width: 140, height: 38)
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.bottom, 12)
        }
    }
}

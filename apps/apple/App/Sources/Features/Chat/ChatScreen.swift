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

    var body: some View {
        @Bindable var nav = nav
        let chat = client.chat(project)
        let p = model.project(project)
        let name = p?.name ?? ""
        let working = chat.threads.filter { $0.state == "working" }
        let needs = chat.threads.filter { ["needs_you", "paused", "failed"].contains($0.state) }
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
                            jump: jump.map { q in (id: "q:\(q.id)", title: q.from == "coordinator" || q.threadTitle.isEmpty ? "A question" : "\(q.threadTitle) asks") }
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
                        .environment(
                            \.questionSeen,
                            { id, on in
                                if on { seen.insert(id) } else { seen.remove(id) }
                            }
                        )
                        .region("chat-feed")
                    }
                }
                .animation(.easeOut(duration: 0.2), value: empty)
            } skeleton: {
                ChatSkeleton()
            }
            .safeAreaBar(edge: .top, spacing: 0) {
                if nav.compact {
                    ChatStatusLine(
                        working: working.count, needs: max(open.count, chat.threads.filter { $0.state == "needs_you" }.count),
                        away: away ? host?.name ?? "" : "", standby: onStandby, restoring: restoring, moving: movingTo, lost: lost
                    )
                    .background {
                        VStack(spacing: 0) {
                            Theme.bg
                            LinearGradient(colors: [Theme.bg, Theme.bg.opacity(0)], startPoint: .top, endPoint: .bottom)
                                .frame(height: 16)
                        }
                        .padding(.bottom, -16)
                        .ignoresSafeArea(edges: .top)
                        .allowsHitTesting(false)
                    }
                }
            }
            .safeAreaBar(edge: .bottom) {
                if lost, let p {
                    LostSheet(project: p)
                } else {
                    Composer(project: nav.compact ? project : nil, stream: Streams.chat(project), modelPick: hostPick) { text, reply in
                        client.outbox.send(project: project, text: text, replyTo: reply)
                        model.haptic(.send)
                        return true
                    }
                }
            }
        }
        .holdHost(project: project)
        .fileDrop(project: project, on: !lost)
        .connectionCapsule(!nav.compact)
        .fileHost()
        .onChange(of: chat.working) { was, now in if was, !now { model.haptic(.turnDone) } }
        .onChange(of: chat.items.count) { _, _ in model.markRead(project) }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(name)
        .inlineTitle()
        .toolbar {
            if nav.compact {
                ChatBar(
                    nav: nav, project: project, vm: p, dot: !open.isEmpty || chat.threads.contains { $0.state == "needs_you" },
                    desk: nav.desk, pane: nav.pane, top: nav.projectsPath.last)
            }
        }
        .inspector(isPresented: Binding(get: { !nav.compact && nav.inspector }, set: { nav.inspector = $0 })) {
            ScrollView {
                VStack(alignment: .leading, spacing: 10) {
                    if !working.isEmpty {
                        Text("Working").font(Theme.F.header).foregroundStyle(Theme.text2).padding(.leading, 2)
                        grid(working)
                    }
                    if !needs.isEmpty {
                        Text("Needs you").font(Theme.F.header).foregroundStyle(Theme.text2).padding(.leading, 2).padding(.top, 10)
                        grid(needs)
                    }
                }
                .padding(.horizontal, 16)
                .padding(.vertical, 14)
            }
            .scrollContentBackground(.hidden)
            .background(Theme.macInspector.ignoresSafeArea())
            .navBackground(Theme.macInspector)
            .inspectorColumnWidth(min: 280, ideal: 320, max: 420)
            .region("chat-inspector")
        }
        .task(id: project) {
            nav.lastProject = project
            model.markRead(project)
            await client.watching([Streams.chat(project), Streams.fleet])
        }
    }

    /// The last thing in the chat is your own message: with the coordinator's computer off, it waits there.
    private static func lastIsYours(_ items: [Item]) -> Bool {
        if case .message(_, _, let author, _, _, _, _, _, _, _, _, _)? = items.last { return author == "human" }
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

    private func grid(_ ts: [ThreadVm]) -> some View {
        LazyVGrid(columns: [GridItem(.flexible(), spacing: 10), GridItem(.flexible())], spacing: 10) {
            ForEach(ts) { ThreadCard(thread: $0) }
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

/// Under the chat title (design system 22): "● 1 working · ■ 1 needs you", "Offline · ■ 1 needs you" while the
/// connection is down (component 39), "linux-01 is offline" while the coordinator's computer is off (component 54),
/// "On mac-studio until linux-01 is back" while the project runs on its standby, or
/// "✓ All quiet". The row is always kept, so the chat never moves when the first
/// thread starts. The content scrolls under it with the soft edge.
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
    @State private var now = Date()

    var body: some View {
        let k = ConnectionCapsule.kind(client: client, model: model, now: now)
        let down = k == .offline || k == .unreachable
        HStack(spacing: 6) {
            if lost {
                MarkGlyph(mark: .offline)
                Text("Its computer was removed").foregroundStyle(Theme.text2).accessibilityIdentifier("coordinator-lost")
            } else if down {
                Image(systemName: "wifi.slash").font(.scaled(size: 16)).foregroundStyle(Theme.text2)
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
            } else if working == 0, needs == 0, !standby.isEmpty {
                Text(standby).foregroundStyle(Theme.text2).lineLimit(1).accessibilityIdentifier("coordinator-standby-line")
            } else if working == 0, needs == 0 {
                Image(systemName: "checkmark").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text2)
                Text("All quiet").foregroundStyle(Theme.text2)
            }
            if working > 0, !down, !lost, away.isEmpty {
                Circle().fill(Theme.text).frame(width: 7, height: 7)
                Text("\(working) working").contentTransition(.numericText()).foregroundStyle(Theme.text2)
            }
            if working > 0, needs > 0, !down, !lost, away.isEmpty { Text("\u{00B7}").foregroundStyle(Theme.text3) }
            if needs > 0, !lost {
                RoundedRectangle(cornerRadius: 2.5, style: .continuous).fill(Theme.accent).frame(width: 9, height: 9)
                Text("\(needs) needs you").contentTransition(.numericText()).foregroundStyle(Theme.text)
            }
        }
        .font(.scaled(size: 16))
        .monospacedDigit()
        .frame(maxWidth: .infinity)
        .frame(height: CGFloat(24).kit)
        .animation(.snappy(duration: 0.2), value: working)
        .animation(.snappy(duration: 0.2), value: needs)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("chat-status")
        .task(id: client.downSince) {
            while !Task.isCancelled, client.downSince != nil {
                now = Date()
                try? await Task.sleep(for: .seconds(5))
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

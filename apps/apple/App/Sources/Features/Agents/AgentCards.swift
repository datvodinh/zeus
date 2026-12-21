import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// iPhone, Machines › Agents: the coordinator's card, a card for each agent signed in on a worker, then the agents
/// still to sign in, two across. Each opens the agent's own page.
struct AgentCards: View {
    @Environment(Client.self) private var client

    var body: some View {
        let ready = harnessOrder.filter { signedIn($0) }
        let rest = harnessOrder.filter { !ready.contains($0) }
        VStack(alignment: .leading, spacing: 0) {
            CoordinatorCard()
            if !ready.isEmpty {
                Header(text: "Ready").padding(.top, Theme.S.section)
                VStack(spacing: Theme.S.cardGap) {
                    ForEach(ready, id: \.self) { ReadyAgentCard(harness: $0) }
                }
            }
            if !rest.isEmpty {
                Header(text: "Add an agent").padding(.top, Theme.S.section)
                LazyVGrid(columns: [GridItem(.flexible(), spacing: Theme.S.cardGap), GridItem(.flexible())], spacing: Theme.S.cardGap) {
                    ForEach(rest, id: \.self) { NewAgentCard(harness: $0) }
                }
            }
        }
        .region("agent-list")
        .region("harness-list")
        .task { await client.watchingWorkers() }
    }

    private func signedIn(_ h: String) -> Bool {
        client.workers.contains { m in m.signIns.contains { $0.harness == h && ($0.state == "yes" || $0.state == "unknown") } }
    }
}

/// The coordinator: the agent it runs on, big, with how much of its session is used, then its model and its backup.
struct CoordinatorCard: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var picking = false

    var body: some View {
        let hosts = model.settings?.coordinatorHosts ?? []
        let host = hosts.first
        let session = host.flatMap { usageWindows($0.harness, client.fleet().usage).session }
        VStack(alignment: .leading, spacing: 14) {
            Button {
                nav.open(.agent("coordinator"))
            } label: {
                HStack(alignment: .center, spacing: 12) {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Coordinator").font(Theme.F.header).foregroundStyle(Theme.text2)
                        if let host { AgentLogo(harness: host.harness, size: 32) }
                        Text(host.map { Fmt.harness($0.harness) } ?? "Not set up")
                            .font(.scaled(size: 24, weight: .bold))
                            .foregroundStyle(Theme.text)
                            .lineLimit(1)
                            .minimumScaleFactor(0.8)
                    }
                    Spacer(minLength: 8)
                    if let session {
                        VStack(spacing: 6) {
                            UsageRing(used: session.utilization, size: 64, line: 5) {
                                Text(verbatim: percent(session.utilization)).font(Theme.mono(15, .semibold)).foregroundStyle(Theme.text)
                            }
                            if session.resetsMs > 0 {
                                Text("to \(Fmt.clock(session.resetsMs))").font(Theme.F.caption).foregroundStyle(Theme.text2)
                            }
                        }
                        .accessibilityElement(children: .combine)
                        .accessibilityLabel("\(percent(session.utilization)) of the session used")
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityIdentifier("coordinator-row")
            if let host {
                HStack(spacing: 8) {
                    SmallChip(title: Fmt.model(host.model), opens: true) { picking = true }
                        .accessibilityIdentifier("coordinator-model")
                    SmallChip(title: hosts.count > 1 ? "Then \(Fmt.harness(hosts[1].harness))" : "Backup", glyph: hosts.count > 1 ? "" : "plus") {
                        nav.open(.agent("coordinator"))
                    }
                    .accessibilityIdentifier("coordinator-backup")
                }
            }
        }
        .panelCard()
        .sheet(isPresented: $picking) {
            if let s = model.settings, let host {
                ModelPicker(harness: host.harness, selected: host.model) { m in
                    var n = s
                    if !n.coordinatorHosts.isEmpty { n.coordinatorHosts[0].model = m }
                    Task { await model.saveSettings(n) }
                }
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

/// An agent signed in on a worker: its logo and name, how much of its windows is used, and the workers it is on, the
/// ones running a thread of it marked with a dot.
struct ReadyAgentCard: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let harness: String

    var body: some View {
        let on = client.workers.filter { m in m.signIns.contains { $0.harness == harness && ($0.state == "yes" || $0.state == "unknown") } }
        let running = Set(workByMachine(model, client).filter { $0.value.contains { $0.harness == harness } }.keys)
        Button {
            nav.open(.harness(harness))
        } label: {
            VStack(alignment: .leading, spacing: 12) {
                HStack(spacing: 12) {
                    AgentLogo(harness: harness, size: 28)
                    VStack(alignment: .leading, spacing: 2) {
                        Text(Fmt.harness(harness)).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1)
                        Text(line).font(Theme.F.cardMeta).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                    Spacer(minLength: 8)
                    Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
                }
                if !on.isEmpty {
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack(spacing: 6) {
                            ForEach(on, id: \.id) { m in
                                HStack(spacing: 6) {
                                    if running.contains(m.id) { Circle().fill(Theme.text).frame(width: 6, height: 6) }
                                    Text(m.name).font(Theme.F.cardMeta).foregroundStyle(Theme.text).lineLimit(1)
                                }
                                .padding(.horizontal, 10)
                                .frame(height: 28)
                                .background(Capsule().fill(Theme.bg3))
                            }
                        }
                    }
                    .scrollDisabled(on.count < 3)
                }
            }
            .panelCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .accessibilityLabel("\(Fmt.harness(harness)), \(signedInWords(harness, client.workers)), \(line)")
        .accessibilityIdentifier("harness-row-\(harness)")
    }

    private var line: String {
        let w = usageWindows(harness, client.fleet().usage)
        let parts = [w.session.map { "\(percent($0.utilization)) of session" }, w.week.map { "\(percent($0.utilization)) of week" }].compactMap(\.self)
        return parts.isEmpty ? "Signed in" : parts.joined(separator: " \u{00B7} ")
    }
}

/// An agent no worker is signed in to: its logo plain, its name, and Sign in, which opens its page.
struct NewAgentCard: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let harness: String

    var body: some View {
        Button {
            nav.open(.harness(harness))
        } label: {
            VStack(alignment: .leading, spacing: 0) {
                AgentLogo(harness: harness, size: 34).foregroundStyle(Theme.text)
                Spacer(minLength: 12)
                Text(Fmt.harness(harness)).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(2).minimumScaleFactor(0.85)
                Text("Sign in")
                    .font(.scaled(size: 13, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 12)
                    .frame(height: 28)
                    .background(Capsule().fill(Theme.bg3))
                    .padding(.top, 10)
            }
            .frame(maxWidth: .infinity, minHeight: CGFloat(120).grown, alignment: .topLeading)
            .panelCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .accessibilityLabel("\(Fmt.harness(harness)), \(signedInWords(harness, client.workers))")
        .accessibilityIdentifier("harness-row-\(harness)")
    }
}

/// A small capsule on a card: a second action, on the inner gray (on the page, the card's). `opens` adds the down chevron of something that
/// opens a choice.
struct SmallChip: View {
    let title: String
    var glyph = ""
    var opens = false
    var fill = Theme.bg3
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 5) {
                if !glyph.isEmpty { Image(systemName: glyph).font(.scaled(size: 12, weight: .semibold)).accessibilityHidden(true) }
                Text(title).lineLimit(1)
                if opens { Image(systemName: "chevron.down").font(.scaled(size: 10, weight: .bold)).accessibilityHidden(true) }
            }
            .font(.scaled(size: 14, weight: .medium))
            .foregroundStyle(Theme.text)
            .padding(.horizontal, 12)
            .frame(height: CGFloat(32).grown)
            .background(Capsule().fill(fill))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
    }
}

extension View {
    /// A card on the page: 16 inside, the raised ground and the card's corner, no border.
    func panelCard(_ inset: CGFloat = 16) -> some View {
        padding(inset)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.card))
    }
}

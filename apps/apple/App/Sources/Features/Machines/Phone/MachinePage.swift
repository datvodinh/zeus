#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// A machine on iPhone and iPad: its picture large, what it is doing, its threads, its load and its agents. The rest
    /// (Details, Screens, Connections, switching pictures off, Unpair) is in the ••• menu.
    struct MachinePage: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        let machine: MachineVm
        @State private var confirm = false

        var body: some View {
            let m = machine
            let working = PhoneMachines.working(model, client)[m.id] ?? []
            let desktops = client.fleet().desktops.filter { $0.machine == m.id }
            let top = desktops.first { $0.state == "ready" && $0.driver != "none" }
            let facts = PhoneMachines.facts(client, m.id)
            let card = ScreenCard.of(facts, os: m.os, online: m.online)
            let threads = working.isEmpty ? PhoneMachines.recent(model, client, machine: m.id) : working
            ScrollView {
                VStack(alignment: .leading, spacing: 12) {
                    picture(m, working: working.count, opens: opens(m, top))
                    Text(MachineTiles.line(online: m.online, working: working.count))
                        .font(.scaled(size: 16, weight: .medium))
                        .foregroundStyle(Theme.text2)
                        .frame(maxWidth: .infinity)
                        .padding(.top, 0).padding(.bottom, 6)
                        .accessibilityIdentifier("machine-state-line")
                    ScreenAsk(machine: m, card: card)
                    MachineThreads(threads: threads, working: !working.isEmpty)
                    if m.online { MachineLoadRow(load: PhoneMachines.row(client, m.id).flatMap { $0.hasLoad ? $0.load : nil }) }
                    MachineAgents(harnesses: m.harnesses.filter { $0 != "script" })
                    MachineSetup(machine: m.id)
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 8)
                .padding(.bottom, 40)
                .frame(maxWidth: 720)
                .frame(maxWidth: .infinity)
            }
            .toolbar { MachineMenu(machine: m, facts: facts) { confirm = true } }
            .confirmationDialog("Remove \(m.name)?", isPresented: $confirm) {
                Button("Remove \(m.name)", role: .destructive) { Task { await remove(m) } }
                    .accessibilityIdentifier("remove-confirm")
            }
            .region("machine-detail")
        }

        /// The live screen opens from the picture: the desktop being watched, else the machine's screens.
        private func opens(_ m: MachineVm, _ top: DesktopVm?) -> Route? {
            if let top { return .desktop(top.id) }
            return m.desktops || m.host ? .desktops(m.id) : nil
        }

        private func remove(_ m: MachineVm) async {
            if await model.run(
                .machineDecide(
                    .with {
                        $0.machine = m.id
                        $0.decision = "revoke"
                    })) != nil
            {
                ScreenPictureStore.shared.delete(m.id)
                nav.back()
            }
        }

        @ViewBuilder
        private func picture(_ m: MachineVm, working: Int, opens: Route?) -> some View {
            if let opens {
                Button {
                    nav.open(opens)
                } label: {
                    MachinePicture(machine: m, working: working, big: true)
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Open the screen of \(m.name)")
                .accessibilityIdentifier("machine-live")
            } else {
                MachinePicture(machine: m, working: working, big: true)
            }
        }
    }
#endif

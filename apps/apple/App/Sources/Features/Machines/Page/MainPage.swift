import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct MainPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    @State private var removing = false

    var body: some View {
        let info = client.info(m.id)
        let threads = model.threadsOn(client)[m.id] ?? []
        let screens = client.fleet().desktops.filter { $0.machine == m.id }
        let screen = m.online ? screens.real(on: m.id) ?? screens.ordered.first : nil
        let controls = !threads.isEmpty && screen?.kind == "host" && m.hostOn && screen?.state == "ready"
        Page {
            if !Kit.wide { top(threads, info, opens: screen) }
            FinishSetup(items: info?.setup ?? [])
            if !threads.isEmpty {
                Rows {
                    ForEach(threads, id: \.id) { t in
                        ThreadRow(t: t, bare: false, line: model.project(t.project).map { Text(verbatim: $0.name) })
                    }
                }
                .region("machine-threads")
            }
            AgentsHere(m: m)
            OtherScreens(m: m, listed: Set(threads.map(\.id)))
            if !m.sandbox { OutsideSandbox(m: m) }
            #if os(macOS)
                if let info { WorkerSettings(machine: info) }
            #endif
            About(m: m)
            Rows { Cell("Remove", danger: true) { removing = true }.accessibilityIdentifier("remove") }
        }
        .foot(screen != nil) {
            Button(controls ? "Take Control" : "Open Screen") { if let screen { open(screen, controls: controls) } }
                .buttonStyle(controls ? .main.wide : .quiet.wide)
                .accessibilityIdentifier("machine-screen")
        }
        .bar(BarName(name: m.name)) {
            if !m.online { Text(m.line()) }
        }
        .modifier(Removal(m: m, asking: $removing))
        .region("machine-detail")
    }

    @ViewBuilder private func top(_ threads: [ThreadVm], _ info: Protocol_V1_Machine?, opens screen: DesktopVm?) -> some View {
        MachinePicture(m: m, threads: threads, radius: Kit.now.radius.card, open: screen.map { d in { open(d, controls: false) } })
        if !m.online {
            Lead(m.line(), leading: false).accessibilityIdentifier("machine-line")
        } else if case .why(let words, let hint) = m.screenCard(info), screen == nil || !hint.isEmpty {
            Lead([words, hint].filter { !$0.isEmpty }.joined(separator: ". "), leading: false).accessibilityIdentifier("screen-why")
        }
    }

    private func open(_ screen: DesktopVm, controls: Bool) {
        if controls { nav.control = screen.id }
        nav.open(.desktop(screen.id))
    }
}

struct FinishSetup: View {
    let items: [Protocol_V1_SetupItem]

    var body: some View {
        if !items.isEmpty {
            Rows("Finish setup", leads: true) {
                ForEach(items, id: \.key) { item in
                    VStack(alignment: .leading, spacing: 0) {
                        Text(Fmt.nice(item.title)).words(.strong).foregroundStyle(Theme.text)
                        if !item.text.isEmpty { Text(Fmt.nice(item.text)).words(.sub).foregroundStyle(Theme.text2) }
                        if !item.command.isEmpty {
                            CommandBox(text: item.command, copies: true, id: "setup-\(item.key)-command").padding(.top, 10)
                        }
                    }
                    .fixedSize(horizontal: false, vertical: true)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, Kit.now.rowSide)
                    .padding(.top, Kit.pick(14, pad: 11, mac: 9))
                    .padding(.bottom, Kit.pick(14, pad: 12, mac: 10))
                    .accessibilityElement(children: .contain)
                    .accessibilityIdentifier("setup-\(item.key)")
                }
            }
            .region("machine-setup")
        }
    }
}

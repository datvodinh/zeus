import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct OtherScreens: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    let listed: Set<String>

    var body: some View {
        let screens = client.fleet().desktops.filter { $0.machine == m.id && $0.kind != "host" && !listed.contains($0.thread) }.ordered
        if !screens.isEmpty {
            VStack(alignment: .leading, spacing: Kit.pick(10, pad: 8, mac: 7)) {
                Head("Screens")
                MachineTiles { ForEach(screens, id: \.id, content: tile) }
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .region("desktops")
        }
        if m.host { RealScreen(m: m) }
    }

    private func tile(_ d: DesktopVm) -> some View {
        ScreenTile(name: d.title, line: d.doing, off: d.state == "off") {
            nav.open(.desktop(d.id))
        } picture: {
            DesktopPicture(d: d, thumb: true).aspectRatio(16 / 10, contentMode: .fit).card(Kit.now.radius.inner)
        } aside: {
        }
        .accessibilityIdentifier("desktop-\(d.thread.isEmpty ? d.id : d.thread)")
    }
}

struct RealScreen: View {
    enum Ask: Identifiable {
        case screen, agents

        var id: Self { self }
    }

    @Environment(AppModel.self) private var model
    let m: MachineVm
    @State private var asking: Ask?

    var body: some View {
        Rows {
            ToggleCell("Control its screen", isOn: lets(.screen, now: m.hostOn), id: "host-screen")
            ToggleCell("Agents use it too", isOn: lets(.agents, now: m.agentsOnHost), id: "agents-on-host").disabled(!m.hostOn)
        }
        .region("real-screen")
        .sheet(item: $asking) { RealScreenSheet(m: m, ask: $0) }
    }

    private func lets(_ what: Ask, now: Bool) -> Binding<Bool> {
        Binding {
            now
        } set: { on in
            if on { asking = what } else { Task { await model.run(m.letting(what, false)) } }
        }
    }
}

struct RealScreenSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    let m: MachineVm
    let ask: RealScreen.Ask
    @State private var busy = false
    @State private var error = ""

    var body: some View {
        SheetPage(m.name, width: 360) {
            SheetQuestion(ask == .screen ? "Open and control its screen from here?" : "Let agents use its own screen?")
            Refused(error)
        } foot: {
            Button("Continue with Passkey") { Task { await go() } }
                .buttonStyle(.main.wide)
                .disabled(busy)
                .accessibilityIdentifier("host-continue")
        }
        .region("host-sheet")
    }

    private func go() async {
        busy = true
        error = ""
        defer { busy = false }
        do {
            try await model.stepped(m.letting(ask, true))
            model.haptic(.success)
            dismiss()
        } catch {
            self.error = error.localizedDescription
        }
    }
}

extension MachineVm {
    fileprivate func letting(_ what: RealScreen.Ask, _ on: Bool) -> Params {
        .machineDecide(
            .with {
                $0.machine = id
                $0.decision = "update"
                if what == .screen { $0.hostScreen = on } else { $0.agentsOnHost = on }
            })
    }
}

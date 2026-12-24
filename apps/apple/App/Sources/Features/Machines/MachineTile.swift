import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct MachineTile: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let m: MachineVm
    let threads: [ThreadVm]
    @State private var asking = false

    var body: some View {
        let busy = m.online ? threads.first(where: \.inTurn) : nil
        ScreenTile(
            name: m.name, line: m.line(threads), off: !m.online && m.status != "pending", on: Kit.wide && nav.top(.machine(m.id))
        ) {
            nav.open(.machine(m.id))
        } picture: {
            MachinePicture(m: m, threads: threads)
        } aside: {
            if let busy { Face(model.look(busy.project), mood: busy.work.mood, size: Kit.pick(26, pad: 26, mac: 22), label: "At work") }
        }
        .contextMenu {
            Button("Open") { nav.open(.machine(m.id)) }.accessibilityIdentifier("hold-open-machine")
            if m.online, let real = client.fleet().desktops.real(on: m.id) {
                Button("Open Screen") { nav.open(.desktop(real.id)) }.accessibilityIdentifier("hold-open-screen")
            }
            PictureItem(m: m, state: client.info(m.id)?.snapshots?.state, model: model, asking: $asking)
        }
        .modifier(PictureAsk(m: m, asking: $asking))
        .accessibilityValue(busy == nil ? "" : "At work")
        .accessibilityIdentifier("machine-card")
    }
}

struct ScreenTile<Picture: View, Aside: View>: View {
    let name: String
    let line: String
    var off = false
    var on = false
    let action: () -> Void
    @ViewBuilder let picture: Picture
    @ViewBuilder let aside: Aside
    @State private var hovered = false

    var body: some View {
        Button(action: action) {
            VStack(alignment: .leading, spacing: 0) {
                picture.opacity(off ? 0.6 : 1).background { ring }
                HStack(spacing: Kit.pick(8, pad: 8, mac: 7)) {
                    Text(verbatim: name).words(.strong).foregroundStyle(Theme.text).lineLimit(1)
                    aside.frame(height: Kit.pick(26, pad: 26, mac: 20))
                }
                .frame(minHeight: Kit.pick(26, pad: 26, mac: 20))
                .padding(.top, 9)
                .padding(.horizontal, 2)
                Text(verbatim: line).words(.sub).foregroundStyle(Theme.text2).lineLimit(1).padding(.horizontal, 2)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
        }
        .buttonStyle(.press)
        .onHover { hovered = $0 }
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("\(name), \(line)")
        .accessibilityAddTraits(.isButton)
        .accessibilityAction(.default, action)
    }

    private var ring: some View {
        let radius = Kit.now.radius.inner
        return ZStack {
            if on {
                Theme.rounded(radius + 5.5).fill(Theme.accent).padding(-5.5)
                Theme.rounded(radius + 3).fill(Theme.bg).padding(-3)
            } else if hovered {
                Theme.rounded(radius + 3).fill(Theme.hover).padding(-3)
            }
        }
        .animation(.fade, value: hovered)
        .animation(.fade, value: on)
    }
}

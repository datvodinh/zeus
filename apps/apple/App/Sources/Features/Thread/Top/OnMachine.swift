import ClientKit
import DesignSystem
import SwiftUI

struct OnMachine: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.barPlace) private var place
    @Environment(\.paneRoom) private var room
    let tv: ThreadView
    @State private var words: CGFloat = 0

    private static let most: CGFloat = 180
    private static let dot: CGFloat = 7
    private static var side: CGFloat { Kit.pick(14, pad: 14, mac: 10) }

    var body: some View {
        if let run = tv.runs.last {
            let online = client.fleet().machines.contains { $0.id == run.machine && $0.online }
            let state = online ? "Connected" : "Offline"
            Group {
                if Kit.wide, fits {
                    Button {
                        nav.open(.machine(run.machine))
                    } label: {
                        AtMost(Self.most) {
                            HStack(spacing: Self.dot) {
                                dot(online)
                                name(run.machineName)
                                    .foregroundStyle(online ? Theme.text : Theme.text2)
                                    .truncationMode(.middle)
                            }
                            .padding(.horizontal, Self.side)
                        }
                        .frame(height: BarLine.side)
                        .contentShape(Capsule())
                        .fixedSize()
                        .floats(in: .capsule, touch: true)
                    }
                    .buttonStyle(.press)
                    .help("\(run.machineName), \(state)")
                } else {
                    Menu {
                        Button {
                            nav.open(.machine(run.machine))
                        } label: {
                            Text(verbatim: run.machineName)
                            Text(state)
                        }
                        .accessibilityIdentifier("open-thread-machine")
                    } label: {
                        Image(systemName: "desktopcomputer")
                            .font(.system(size: Kit.pick(14, pad: 16, mac: 13), weight: .semibold))
                            .accessibilityHidden(true)
                            .overlay(alignment: .topTrailing) { dot(online).offset(x: 4, y: -4) }
                    }
                    .menuIndicator(.hidden)
                    .help("\(run.machineName), \(state)")
                }
            }
            .accessibilityLabel("\(run.machineName), \(state)")
            .accessibilityIdentifier("thread-machine")
            .background { if Kit.wide { whole(run.machineName) } }
        }
    }

    /// Both names whole, with all that stands in the pane's bar beside them (`PaneRow`, `BarTitle`).
    private var fits: Bool {
        guard place == .pane, let room else { return true }
        let titleSide: CGFloat = Kit.pick(18, pad: 18, mac: 14)
        let icons: CGFloat = nav.paneGoesBack ? 3 : 2
        let bar = 2 * BarLine.inset + icons * BarLine.side + (icons + 2) * BarLine.gap
        return words + 2 * titleSide + 2 * Self.dot + 2 * Self.side + bar <= room.bar
    }

    private func whole(_ machine: String) -> some View {
        HStack(spacing: 0) {
            Text(tv.thread?.title ?? "").font(.role(.body, .semibold))
            if let step = tv.step?.short { Text(step).font(.role(.small)).monospacedDigit().padding(.leading, 6) }
            name(machine)
        }
        .lineLimit(1)
        .fixedSize()
        .hidden()
        .accessibilityHidden(true)
        .onGeometryChange(for: CGFloat.self) {
            $0.size.width
        } action: {
            words = $0
        }
    }

    private func name(_ machine: String) -> some View { Text(verbatim: machine).words(.sub, .semibold).lineLimit(1) }

    private func dot(_ online: Bool) -> some View {
        Circle().fill(online ? Theme.text : Theme.danger).frame(width: Self.dot, height: Self.dot).accessibilityHidden(true)
    }
}

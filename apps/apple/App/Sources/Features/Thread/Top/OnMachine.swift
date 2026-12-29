import ClientKit
import DesignSystem
import SwiftUI

struct OnMachine: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @Environment(\.barPlace) private var place
    @Environment(\.deskWidths) private var widths
    @Environment(\.deskTab) private var tab
    let tv: ThreadView
    @State private var words: CGFloat = 0
    @State private var over = false

    private static let dot: CGFloat = 7
    private static let side: CGFloat = 14

    var body: some View {
        if let run = tv.runs.last {
            let online = client.fleet().machines.contains { $0.id == run.machine && $0.online }
            let state = online ? "Connected" : "Offline"
            Group {
                if Kit.wide, fits {
                    Button {
                        nav.open(.machine(run.machine))
                    } label: {
                        AtMost(most) {
                            HStack(spacing: Self.dot) {
                                dot(online)
                                name(run.machineName)
                                    .foregroundStyle(online ? Theme.text : Theme.text2)
                                    .truncationMode(.middle)
                            }
                            .padding(.horizontal, Self.side)
                        }
                        .frame(height: BarLine.side)
                        .background(over ? Theme.hover : .clear, in: .capsule)
                        .contentShape(Capsule())
                        .fixedSize()
                        .floats(in: .capsule, touch: true, firm: true)
                        .onHover { over = $0 && Kit.pointer }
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
                            .font(.system(size: Kit.pick(14, pad: 16, mac: 15), weight: .semibold))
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

    /// The machine's name stands in every pane of a Mac that is as wide as a pane is at first. In a narrower one, and on an
    /// iPad, it stands where both names are whole. The thread's count and its second line give way before (`BarTitle`).
    private var fits: Bool {
        guard let room, let widths else { return true }
        return bothWhole(in: room) || Kit.pointer && widths.bar > DeskWidths.columns.pane - 1
    }

    private var most: CGFloat {
        guard let room, !bothWhole(in: room) else { return 180 }
        return min(180, room / 2)
    }

    private func bothWhole(in room: CGFloat) -> Bool {
        let titleSide: CGFloat = Kit.pick(18, pad: 17, mac: 16)
        return words + 2 * titleSide + 2 * Self.dot + 2 * Self.side <= room
    }

    /// What the two names have in the pane's bar, beside all that stands there (`PaneRow`).
    private var room: CGFloat? {
        guard place == .pane, let widths else { return nil }
        let icons: CGFloat = nav.paneGoesBack(on: tab ?? nav.tab) ? 2 : 1
        return widths.bar - BarLine.inset - icons * (BarLine.side + BarLine.gap) - BarLine.gap - BarLine.ends
    }

    private func whole(_ machine: String) -> some View {
        HStack(spacing: 0) {
            Text(tv.thread?.title ?? "").font(.role(.body, .semibold))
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

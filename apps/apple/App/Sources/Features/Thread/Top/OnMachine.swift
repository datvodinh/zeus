import ClientKit
import DesignSystem
import SwiftUI

struct OnMachine: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let tv: ThreadView

    static let most: CGFloat = 180

    var body: some View {
        if let run = tv.runs.last {
            let online = client.fleet().machines.contains { $0.id == run.machine && $0.online }
            let state = online ? "Connected" : "Offline"
            Group {
                if Kit.wide {
                    Button {
                        nav.open(.machine(run.machine))
                    } label: {
                        AtMost(Self.most) {
                            HStack(spacing: 7) {
                                dot(online)
                                Text(verbatim: run.machineName)
                                    .words(.sub, .semibold)
                                    .foregroundStyle(online ? Theme.text : Theme.text2)
                                    .lineLimit(1)
                                    .truncationMode(.middle)
                            }
                            .padding(.horizontal, Kit.pick(14, pad: 14, mac: 10))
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
                            .font(.system(size: 14, weight: .semibold))
                            .accessibilityHidden(true)
                            .overlay(alignment: .topTrailing) { dot(online).offset(x: 4, y: -4) }
                    }
                    .menuIndicator(.hidden)
                }
            }
            .accessibilityLabel("\(run.machineName), \(state)")
            .accessibilityIdentifier("thread-machine")
        }
    }

    private func dot(_ online: Bool) -> some View {
        Circle().fill(online ? Theme.text : Theme.danger).frame(width: 7, height: 7).accessibilityHidden(true)
    }
}

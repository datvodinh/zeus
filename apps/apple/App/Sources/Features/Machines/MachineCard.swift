import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension MachineVm {
    /// The status glyph of a machine's card: running while a thread works on it, the ring while it is offline.
    func cardMark(_ working: [ThreadVm]) -> Mark {
        if !online { return .offline }
        return working.isEmpty ? .none : .running
    }

    /// The words beside the glyph: offline and since when, the projects it coordinates, what runs, or idle and since when.
    func cardLine(_ working: [ThreadVm]) -> String {
        if !online {
            let d = lastSeenMs > 0 ? Fmt.age(lastSeenMs) : ""
            return d.isEmpty || d == "now" ? "Offline" : "Offline \u{00B7} \(d)"
        }
        if role == "coordinator" { return hostedWord }
        if let t = working.first { return working.count > 1 ? "\(working.count) running" : t.title }
        let quiet = lastActiveMs > 0 ? Fmt.age(lastActiveMs) : ""
        return quiet.isEmpty || quiet == "now" ? "Idle" : "Idle \u{00B7} \(quiet)"
    }
}

/// A machine tile: its screen inside a fixed 16:10 tile, letterboxed on the raised matte so a phone shows as a
/// phone, then the name (17 semibold) and the status (glyph plus words).
struct MachineCard: View {
    let machine: MachineVm
    let working: [ThreadVm]

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            MachineTile(machine: machine, working: working, radius: Theme.R.card)
            Text(machine.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1).padding(.top, 9)
            StatusWords(machine.cardMark(working), machine.cardLine(working)).padding(.top, 2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
    }
}

/// What a machine shows in 16:10: a node's commands, the projects it coordinates, the face of the thread working on
/// it, or its own art. Dimmed while it is offline.
struct MachineTile: View {
    let machine: MachineVm
    let working: [ThreadVm]
    var radius: CGFloat = Theme.R.inner

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        ZStack {
            shape.fill(Theme.bg3)
            if machine.role == "capability" {
                VStack(spacing: 6) {
                    Text("\(machine.commands.count) \(machine.commands.count == 1 ? "command" : "commands")")
                        .font(Theme.F.status)
                        .foregroundStyle(Theme.text2)
                        .accessibilityIdentifier("node-face")
                    Text("Node").font(.scaled(size: 12, weight: .semibold)).foregroundStyle(Theme.text2)
                        .padding(.horizontal, 8).frame(height: 22)
                        .background(Capsule().fill(Theme.fill3))
                }
            } else if machine.role == "coordinator" {
                HostedBusts(projects: machine.hostedProjects)
            } else if let t = working.first {
                ThreadFace(thread: t, radius: Theme.R.inner)
                    .padding(6)
            } else {
                CoverArt(seed: machine.id)
            }
        }
        .aspectRatio(16 / 10, contentMode: .fit)
        .clipShape(shape)
        .opacity(machine.online ? 1 : 0.45)
    }
}

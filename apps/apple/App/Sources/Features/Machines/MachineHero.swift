import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// The top of Machines on iPhone: the machine doing the most work, its screen the width of the page under a glass
/// caption, then a chip for each thread running on it.
struct MachineHero: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let machine: MachineVm
    let working: [ThreadVm]

    /// The machine with the most threads running, else the first worker online, else the first machine.
    static func pick(_ list: [MachineVm], _ work: [String: [ThreadVm]]) -> MachineVm? {
        list.filter { !(work[$0.id] ?? []).isEmpty }.max { (work[$0.id]?.count ?? 0) < (work[$1.id]?.count ?? 0) }
            ?? list.first { $0.online && $0.role != "capability" && $0.role != "coordinator" } ?? list.first
    }

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous)
        let face = working.first
        let screen = face.map { client.thread($0.id).screen != nil } ?? false
        VStack(alignment: .leading, spacing: 10) {
            Button {
                nav.open(.machine(machine.id))
            } label: {
                ZStack(alignment: .bottom) {
                    Theme.card
                    Group {
                        if let face {
                            ThreadFace(thread: face, radius: 0).padding(.bottom, screen ? 0 : 74)
                        } else if machine.role == "coordinator" {
                            HostedBusts(projects: machine.hostedProjects).padding(.bottom, 74)
                        } else if machine.role == "capability" {
                            MachineTile(machine: machine, working: [], radius: 0).padding(.bottom, 74)
                        } else {
                            CoverArt(seed: machine.id).opacity(machine.online ? 1 : 0.45)
                        }
                    }
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    caption.padding(8)
                }
                .frame(height: CGFloat(268).grown)
                .overlay(alignment: .topLeading) {
                    if face != nil, !screen { ScreenTag(text: "Live", dot: true).padding(12) }
                }
                .clipShape(shape)
                .contentShape(shape)
            }
            .buttonStyle(.card)
            .accessibilityIdentifier("machine-card")
            if !working.isEmpty { chips }
        }
        .region("machine-hero")
    }

    private var caption: some View {
        let harnesses = working.map(\.harness).reduce(into: [String]()) { if !$0.contains($1), !$1.isEmpty { $0.append($1) } }
        return HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                Text(machine.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1)
                StatusWords(machine.cardMark(working), line)
            }
            Spacer(minLength: 8)
            HStack(spacing: 8) {
                ForEach(harnesses.prefix(3), id: \.self) { AgentLogo(harness: $0, size: 18).foregroundStyle(Theme.text) }
            }
            Image(systemName: "arrow.up.left.and.arrow.down.right")
                .font(.scaled(size: 15, weight: .semibold))
                .foregroundStyle(Theme.text2)
                .accessibilityHidden(true)
        }
        .padding(.horizontal, 16)
        .frame(height: 64)
        .frame(maxWidth: .infinity)
        .glassEffect(Theme.glass, in: RoundedRectangle(cornerRadius: Theme.R.card - 8, style: .continuous))
    }

    /// "2 threads running · CPU 38%" while it works, else the card's own words.
    private var line: String {
        guard !working.isEmpty else { return machine.cardLine(working) }
        let runs = working.count == 1 ? "1 thread running" : "\(working.count) threads running"
        let w = client.workers.first { $0.id == machine.id }
        guard let w, w.hasLoad, w.load.cpu >= 0 else { return runs }
        return "\(runs) \u{00B7} CPU \(Int((w.load.cpu * 100).rounded()))%"
    }

    private var chips: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) {
                ForEach(working, id: \.id) { t in
                    Button {
                        nav.open(.thread(t.id))
                    } label: {
                        HStack(spacing: 7) {
                            Image(systemName: "bubble.left").font(.scaled(size: 13, weight: .medium)).accessibilityHidden(true)
                            Text(t.title).lineLimit(1).frame(maxWidth: 220, alignment: .leading)
                            Text(Fmt.age(t.createdMs)).monospacedDigit().foregroundStyle(Theme.text2)
                        }
                        .font(.scaled(size: 14, weight: .medium))
                        .foregroundStyle(Theme.text)
                        .padding(.horizontal, 14)
                        .frame(height: CGFloat(34).grown)
                        .background(Capsule().fill(Theme.card))
                        .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("hero-thread")
                }
            }
        }
        .scrollClipDisabled()
    }
}

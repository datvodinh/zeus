import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Who drives a desktop, as the Screen grid, the watch page and the computer page say it.
enum DesktopWords {
    static func driver(_ d: DesktopVm) -> String {
        if d.state == "off" { return "Off" }
        if d.state == "booting" { return "Booting" }
        switch d.driver {
        case "agent": return "\(agent(d)) driving"
        case "you": return "You\u{2019}re in control"
        default: return "Nobody \u{00B7} ready"
        }
    }

    static func agent(_ d: DesktopVm) -> String {
        d.driverHarness.isEmpty ? "The agent" : Fmt.harness(d.driverHarness)
    }

    static func mark(_ d: DesktopVm) -> Mark {
        d.state == "ready" && d.driver != "none" ? .running : .offline
    }

    /// The desktop an id names; a run's key also finds the real screen lent to that run.
    static func find(_ ds: [DesktopVm], _ id: String) -> DesktopVm? {
        ds.first { $0.id == id } ?? ds.first { !$0.run.isEmpty && "run:\($0.run)" == id }
    }

    /// The real screen is locked until you turn it on for its computer.
    static func locked(_ d: DesktopVm, _ ms: [MachineVm]) -> Bool {
        d.kind == "host" && !(ms.first { $0.id == d.machine }?.hostOn ?? false)
    }

    /// The real screen first, then agents driving, then yours.
    static func sorted(_ ds: [DesktopVm]) -> [DesktopVm] {
        let rank = ["agent": 0, "you": 1]
        return ds.sorted { a, b in
            if (a.kind == "host") != (b.kind == "host") { return a.kind == "host" }
            let ra = a.state == "ready" ? rank[a.driver] ?? 2 : 3
            let rb = b.state == "ready" ? rank[b.driver] ?? 2 : 3
            if ra != rb { return ra < rb }
            return a.title < b.title
        }
    }
}

/// A desktop's picture: an agent's live screen by its run, the real screen's frames, a thumbnail for tiles, or a mark
/// while it is off or booting.
struct DesktopPicture: View {
    @Environment(Client.self) private var client
    let desktop: DesktopVm
    var thumb = false
    var locked = false
    var radius: CGFloat = Theme.R.screen
    var onInput: ((ScreenInputEvent) -> Void)?
    @State private var image: PlatformImage?
    @State private var size = CGSize(width: 1280, height: 800)

    var body: some View {
        let live = desktop.state == "ready"
        if live, !thumb, !desktop.run.isEmpty {
            ScreenView(run: desktop.run, on: true, liveBadge: true, driving: onInput != nil, radius: radius)
                .overlay {
                    if let onInput {
                        ControlSurface(
                            size: desktop.width > 0 ? CGSize(width: Int(desktop.width), height: Int(desktop.height)) : size,
                            send: onInput)
                    }
                }
        } else {
            ZStack {
                Rectangle().fill(Theme.bg3)
                if let image {
                    Image(platform: image)
                        .resizable().scaledToFit()
                        .accessibilityLabel("Screen")
                        .accessibilityIdentifier(thumb ? "desktop-thumb" : "live-frame")
                } else if desktop.state == "booting" || live {
                    Dots(size: 5)
                } else {
                    Image(systemName: locked ? "lock.fill" : "power")
                        .font(.scaled(size: 22, weight: .medium))
                        .foregroundStyle(Theme.text3)
                        .accessibilityLabel(Spoken.desktop(locked: locked))
                }
            }
            .aspectRatio(size.width / max(size.height, 1), contentMode: .fit)
            .clipShape(RoundedRectangle(cornerRadius: radius, style: .continuous))
            .overlay {
                if let onInput { ControlSurface(size: size, send: onInput) }
            }
            .task(id: live ? "\(desktop.id):\(thumb)" : "") {
                if let f = client.lastDesktopFrame(desktop.id) { show(f) }
                guard live else { return }
                for await f in client.desktopFrames(desktop.id, thumb: thumb && onInput == nil) { show(f) }
            }
        }
    }

    private func show(_ f: ScreenFrame) {
        if !f.thumb, f.width > 0, f.height > 0 { size = CGSize(width: f.width, height: f.height) }
        if let i = PlatformImage(data: f.jpeg) { image = i }
    }
}

/// One desktop in the Screen grid: its thumbnail, title and who drives it.
struct DesktopTile: View {
    let desktop: DesktopVm
    var locked = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            DesktopPicture(desktop: desktop, thumb: true, locked: locked, radius: 17)
                .frame(maxWidth: .infinity)
                .aspectRatio(16 / 10, contentMode: .fit)
                .background(RoundedRectangle(cornerRadius: 17, style: .continuous).fill(Theme.bg3))
                .clipShape(RoundedRectangle(cornerRadius: 17, style: .continuous))
            Text(desktop.title)
                .font(Theme.F.title3)
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .padding(.horizontal, 4)
            StatusWords(DesktopWords.mark(desktop), DesktopWords.driver(desktop))
                .padding(.horizontal, 4)
        }
        .contentShape(Rectangle())
    }
}

/// Machines > computer > Screen: every desktop on the computer with a live thumbnail and who drives it, then the
/// Real screen switches where the computer can show its own screen.
struct DesktopsScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let machine: String

    var body: some View {
        let fleet = client.fleet()
        let desks = DesktopWords.sorted(fleet.desktops.filter { $0.machine == machine })
        let m = fleet.machines.first { $0.id == machine }
        ScrollView {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                LazyVGrid(columns: [GridItem(.flexible(), spacing: 14), GridItem(.flexible())], alignment: .leading, spacing: 20) {
                    ForEach(desks, id: \.id) { d in
                        Button {
                            nav.open(.desktop(d.id))
                        } label: {
                            DesktopTile(desktop: d, locked: DesktopWords.locked(d, fleet.machines))
                        }
                        .buttonStyle(.plain)
                        .accessibilityIdentifier(d.kind == "host" ? "desktop-host" : "desktop-\(d.thread)")
                    }
                }
                .region("desktops")
                if desks.isEmpty {
                    EmptyState(title: "No desktops yet. An agent\u{2019}s opens when it first uses this computer.")
                        .accessibilityIdentifier("desktops-empty")
                }
                if let m, m.host { RealScreenGroup(machine: m) }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.vertical, 8)
        }
        .screen()
        .navigationTitle("Screen")
        .inlineTitle()
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

/// Machines > computer > Threads here: the threads working on this computer now.
struct MachineThreadsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let machine: String

    var body: some View {
        let work = workByMachine(model, client)[machine] ?? []
        ScrollView {
            Group2 {
                ForEach(Array(work.enumerated()), id: \.element.id) { i, w in
                    if i > 0 { Sep() }
                    Cell(w.title, sub: model.project(w.project)?.name ?? "", action: { nav.open(.thread(w.id)) })
                }
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.vertical, 8)
        }
        .screen()
        .navigationTitle("Threads Here")
        .inlineTitle()
        .overlay { if work.isEmpty { EmptyState(title: "No threads here now") } }
    }
}

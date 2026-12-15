import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Watching one desktop: the picture, the agent's steps under it, and Open Thread pinned at the bottom; Control only on
/// the computer's real screen, since an agent's own desktop is only watched. A tap on the picture fills the display.
struct DesktopScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var confirm = false
    @State private var turnOn: RealScreenGroup.Ask?
    @State private var full = false

    var body: some View {
        let fleet = client.fleet()
        Group {
            if let d = DesktopWords.find(fleet.desktops, id) {
                let locked = DesktopWords.locked(d, fleet.machines)
                let computer = fleet.machines.first { $0.id == d.machine }?.name ?? ""
                ScrollView {
                    // The picture starts 8 under the status line, as in Control, and the steps 12 under the picture.
                    VStack(spacing: 12) {
                        StatusWords(DesktopWords.mark(d), [DesktopWords.driver(d), computer].filter { !$0.isEmpty }.joined(separator: " \u{00B7} "))
                            .padding(.bottom, -4)
                            .accessibilityIdentifier("desktop-driver")
                        DesktopPicture(desktop: d, locked: locked, radius: Theme.R.card)
                            .frame(maxWidth: .infinity)
                            .contentShape(Rectangle())
                            .onTapGesture { if d.state == "ready", !locked { full = true } }
                            .accessibilityAddTraits(.isButton)
                            .region("desktop-picture")
                        if !d.thread.isEmpty { DesktopSteps(thread: d.thread) }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.vertical, 8)
                }
                .safeAreaInset(edge: .bottom) {
                    // With a thread on the desktop, Open Thread leads and the desktop's own button is plain and narrow.
                    let lead = d.thread.isEmpty
                    HStack(spacing: 10) {
                        if !lead {
                            Button {
                                nav.open(.thread(d.thread))
                            } label: {
                                Text("Open Thread").frame(maxWidth: .infinity)
                            }
                            .buttonStyle(.pillPrimaryLarge)
                            .accessibilityIdentifier("open-thread")
                        }
                        if d.kind != "host" {
                            EmptyView()
                        } else if locked {
                            Button {
                                turnOn = .screen
                            } label: {
                                Text("Turn On").frame(maxWidth: .infinity)
                            }
                            .buttonStyle(PillButtonStyle(kind: lead ? .tinted : .glass, large: true))
                            .frame(width: lead ? nil : 120)
                            .accessibilityIdentifier("desktop-turn-on")
                        } else if d.state == "off" {
                            Button {
                                Task { await open(d) }
                            } label: {
                                Text("Open").frame(maxWidth: .infinity)
                            }
                            .buttonStyle(PillButtonStyle(kind: lead ? .tinted : .glass, large: true))
                            .frame(width: lead ? nil : 120)
                            .accessibilityIdentifier("desktop-open")
                        } else {
                            Button {
                                if d.driver == "agent" { confirm = true } else { nav.open(.control(id)) }
                            } label: {
                                Text("Control").frame(maxWidth: .infinity)
                            }
                            .buttonStyle(PillButtonStyle(kind: lead ? .tinted : .glass, large: true))
                            .frame(width: lead ? nil : 120)
                            .disabled(d.state != "ready")
                            .accessibilityIdentifier("desktop-control")
                        }
                    }
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, 12)
                }
                .screen()
                .navigationTitle(d.title)
                .inlineTitle()
                .toolbar {
                    if d.state == "ready", !locked {
                        ToolbarItem(placement: .primaryAction) {
                            Button {
                                full = true
                            } label: {
                                Image(systemName: "arrow.up.left.and.arrow.down.right")
                            }
                            .accessibilityLabel("Full Screen")
                            .accessibilityIdentifier("desktop-full")
                        }
                    }
                }
                .coverScreen(isPresented: $full, thread: d.thread) {
                    FullPicture(caption: d.thread.isEmpty ? "" : DesktopWords.driver(d)) { DesktopPicture(desktop: d, radius: 0) }
                }
                .confirmationDialog("Take control from \(DesktopWords.agent(d))?", isPresented: $confirm, titleVisibility: .visible) {
                    Button("Take Control") { nav.open(.control(id)) }.accessibilityIdentifier("take-control")
                    Button("Cancel", role: .cancel) {}
                } message: {
                    Text("\(d.threadTitle.isEmpty ? "The thread" : d.threadTitle) waits until you hand back")
                }
                .sheet(item: $turnOn) { ask in
                    if let m = fleet.machines.first(where: { $0.id == d.machine }) { RealScreenSheet(machine: m, ask: ask) }
                }
            } else {
                EmptyState(title: "")
            }
        }
        .task(id: DesktopWords.find(fleet.desktops, id)?.thread ?? "") {
            let thread = DesktopWords.find(client.fleet().desktops, id)?.thread ?? ""
            await client.watching(thread.isEmpty ? [Streams.fleet] : [Streams.fleet, Streams.thread(thread)])
        }
    }

    private func open(_ d: DesktopVm) async {
        _ = await model.run(
            .desktopOpen(
                .with {
                    $0.machine = d.machine
                    $0.kind = d.kind
                }))
    }
}

/// What the agent on a desktop is doing: its thread's latest run of calls, the one line the thread page shows.
struct DesktopSteps: View {
    @Environment(Client.self) private var client
    let thread: String

    var body: some View {
        let tv = client.thread(thread)
        let live = tv.thread?.inTurn == true
        if let (id, entries) = latest(tv), CallWords.line(entries.map(\.words), inTurn: live, blocked: false) != nil {
            CallsLine(id: id, entries: entries, thread: thread, inTurn: live, blocked: false)
                .frame(maxWidth: .infinity, alignment: .leading)
                .callsHost(thread: thread)
                .region("desktop-steps")
        }
    }

    private func latest(_ tv: ThreadView) -> (String, [CallEntry])? {
        for row in Feed.rows(tv.items, inThread: true).reversed() {
            if case .calls(let id, let list) = row { return (id, list) }
        }
        return nil
    }
}

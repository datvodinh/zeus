import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A phone's Machines tab, with the agents beside the machines. The desk has a place for each (`MachinesDesk`, `AgentsDesk`).
struct MachinesScreen: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        Turning(key: nav.part, keys: MachinesPart.allCases) { part in
            switch part {
            case .machines: MachineGrid()
            case .agents: AgentsList()
            }
        }
        .screen()
        .modifier(SegmentBar(id: "machines-tab", options: MachinesPart.allCases.map { ($0, $0.rawValue) }, selection: part, adds: nav.part == .machines) { AddMachine() })
        .tabPage()
        .modifier(WatchesMachines())
    }

    private var part: Binding<MachinesPart> { Binding(get: { nav.part }, set: { nav.part = $0 }) }
}

struct MachinesDesk: View {
    var body: some View {
        MachineGrid()
            .screen()
            .bar(BarName(name: "Machines", plain: true)) {
            } buttons: {
                AddMachine()
            }
            .tabPage()
            .modifier(WatchesMachines())
    }
}

private struct AddMachine: View {
    @Environment(Nav.self) private var nav

    var body: some View {
        Button {
            nav.addMachine = true
        } label: {
            Image(systemName: "plus")
        }
        .help("Add a Machine")
        .accessibilityLabel("Add a Machine")
        .accessibilityIdentifier("add-machine")
    }
}

private struct MachineGrid: View {
    private static let many = 12

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav

    var body: some View {
        let fleet = client.fleet()
        let paired = fleet.machines.filter { $0.status != "revoked" }
        let all = paired.filter { !Later.shared.isOut($0.id) }
        Loading(ready: fleet.loaded, failed: client.loadFailure("your machines", loaded: fleet.loaded, model: model, place: .rest)) {
            if all.isEmpty { empty } else { tiles(all) }
        } skeleton: {
            MachineBones()
        }
        .onChange(of: all.first?.id, initial: true) { _, id in nav.offer(id.map(Route.machine), for: "machines") }
        .onChange(of: fleet.loaded ? paired.map(\.id) : nil, initial: true) { _, ids in if let ids { Snapshots.prune(ids) } }
    }

    private var empty: some View {
        Nothing("No machines yet", item: "laptop", place: .rest) {
            Button("Add a Machine") { nav.addMachine = true }.buttonStyle(.main).accessibilityIdentifier("add-machine-zero")
        }
        .screen()
    }

    private func tiles(_ all: [MachineVm]) -> some View {
        @Bindable var nav = nav
        let words = nav.machineWords.trimmingCharacters(in: .whitespaces)
        let shown = words.isEmpty ? all : all.filter { $0.name.localizedCaseInsensitiveContains(words) }
        let threads = model.threadsOn(client)
        return ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if all.count > Self.many {
                    SearchField(text: $nav.machineWords, prompt: "Search", id: "machines-search").frame(maxWidth: Kit.wide ? 256 : nil)
                }
                MachineTiles {
                    ForEach(shown, id: \.id) { MachineTile(m: $0, threads: threads[$0.id] ?? []) }
                }
            }
            .padding(.horizontal, MachineSpace.side)
            .padding(.top, MachineSpace.top)
            .padding(.bottom, 24)
            .animation(.settle, value: shown.map(\.id))
        }
        .modifier(KeepsScroll(page: "machines"))
        .screen()
        .scrollDismissesKeyboard(.interactively)
        .refreshable { await client.refresh([Streams.fleet]) }
        .region("machines-grid")
    }
}

private enum MachineSpace {
    static var side: CGFloat { Kit.paneSide }
    static var top: CGFloat { Kit.wide ? Kit.paneTop : 0 }

    /// How many stand side by side.
    static func fit(_ width: CGFloat) -> Int { max(2, Int((width + 18) / 268)) }
}

struct MachineTiles<Tiles: View>: View {
    @ViewBuilder let tiles: Tiles
    @Environment(\.pageRoom) private var room
    @State private var measured: Int?

    /// A page of the desk knows its room before it is laid out.
    private var fit: Int { measured ?? room.map { MachineSpace.fit($0.wide - 2 * MachineSpace.side) } ?? (Kit.wide ? 3 : 2) }

    var body: some View {
        let across = TextScale.shared.roomy && !Kit.wide ? 1 : fit
        LazyVGrid(
            columns: Array(repeating: GridItem(.flexible(), spacing: Kit.pick(12, pad: 16, mac: 18), alignment: .top), count: across),
            alignment: .leading, spacing: Kit.pick(20, pad: 26, mac: 24)
        ) { tiles }
        .onGeometryChange(for: Int.self) {
            MachineSpace.fit($0.size.width)
        } action: {
            measured = $0
        }
    }
}

private struct MachineBones: View {
    var body: some View {
        MachineTiles {
            ForEach(0..<(Kit.wide ? 3 : 4), id: \.self) { i in
                VStack(alignment: .leading, spacing: 11) {
                    Bone(height: 1, radius: Kit.now.radius.inner).aspectRatio(16 / 10, contentMode: .fit)
                    Bone(width: [92, 76, 104, 84][i % 4])
                }
            }
        }
        .padding(.horizontal, MachineSpace.side)
        .padding(.top, MachineSpace.top)
        .frame(maxHeight: .infinity, alignment: .top)
        .screen()
    }
}

struct WatchesMachines: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client

    func body(content: Content) -> some View {
        content
            .task(id: model.projects.map(\.id)) { await client.watching([Streams.fleet] + model.projects.map { Streams.chat($0.id) }) }
            .task(id: threads) { await client.watching(threads) }
            .task { await client.watchingWorkers() }
    }

    private var threads: [String] { model.openThreads.map { Streams.thread($0.id) } }
}

import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct MachinesScreen: View {
    @Environment(Nav.self) private var nav

    private var options: [(value: MachinesPart, label: String)] {
        (Kit.wide ? MachinesPart.allCases : [.machines, .agents]).map { ($0, $0.rawValue) }
    }

    var body: some View {
        Turning(key: nav.part, index: MachinesPart.allCases.firstIndex(of: nav.part) ?? 0) {
            switch nav.part {
            case .machines: MachineGrid()
            case .agents: AgentsList()
            case .connections: ConnectionsList()
            }
        }
        .screen()
        .modifier(SegmentBar(id: "machines-tab", options: options, selection: part, name: "Machines", adds: nav.part != .agents) { plus })
        .tabPage()
        .modifier(WatchesMachines())
    }

    private var part: Binding<MachinesPart> { Binding(get: { nav.part }, set: { nav.turn($0) }) }

    private var plus: some View {
        let words = nav.part == .connections ? "Add a Connection" : "Add a Machine"
        return Button {
            if nav.part == .connections { nav.addConnection = true } else { nav.addMachine = true }
        } label: {
            Image(systemName: "plus")
        }
        .help(words)
        .accessibilityLabel(words)
        .accessibilityIdentifier(nav.part == .connections ? "add-connection" : "add-machine")
    }
}

private struct MachineGrid: View {
    private static let many = 12

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var query = ""

    var body: some View {
        let fleet = client.fleet()
        let paired = fleet.machines.filter { $0.status != "revoked" }
        let all = paired.filter { !Later.shared.isOut($0.id) }
        Loading(ready: fleet.loaded, failed: client.loadFailure("your machines", loaded: fleet.loaded, model: model, place: .rest)) {
            if all.isEmpty { empty } else { tiles(all) }
        } skeleton: {
            MachineBones()
        }
        .onChange(of: all.first?.id, initial: true) { _, id in nav.offer(id.map(Route.machine), for: MachinesPart.machines.rawValue) }
        .onChange(of: fleet.loaded ? paired.map(\.id) : nil, initial: true) { _, ids in if let ids { Snapshots.prune(ids) } }
    }

    private var empty: some View {
        Nothing("No machines yet", item: "laptop", place: .rest) {
            Button("Add a Machine") { nav.addMachine = true }.buttonStyle(.main).accessibilityIdentifier("add-machine-zero")
        }
        .screen()
    }

    private func tiles(_ all: [MachineVm]) -> some View {
        let words = query.trimmingCharacters(in: .whitespaces)
        let shown = words.isEmpty ? all : all.filter { $0.name.localizedCaseInsensitiveContains(words) }
        let threads = model.threadsOn(client)
        return ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                if all.count > Self.many {
                    SearchField(text: $query, prompt: "Search", id: "machines-search").frame(maxWidth: Kit.wide ? 256 : nil)
                }
                MachineTiles {
                    ForEach(shown, id: \.id) { MachineTile(m: $0, threads: threads[$0.id] ?? []) }
                }
            }
            .padding(.horizontal, Kit.pick(16, pad: 24, mac: 24))
            .padding(.top, Kit.pick(0, pad: 16, mac: 16))
            .padding(.bottom, 24)
            .animation(.settle, value: shown.map(\.id))
        }
        .screen()
        .scrollDismissesKeyboard(.interactively)
        .refreshable { await client.refresh([Streams.fleet]) }
        .region("machines-grid")
    }
}

struct MachineTiles<Tiles: View>: View {
    @ViewBuilder let tiles: Tiles
    @State private var fit = Kit.wide ? 3 : 2

    var body: some View {
        let across = TextScale.shared.roomy && !Kit.wide ? 1 : fit
        LazyVGrid(
            columns: Array(repeating: GridItem(.flexible(), spacing: Kit.pick(12, pad: 18, mac: 18), alignment: .top), count: across),
            alignment: .leading, spacing: Kit.pick(20, pad: 22, mac: 22)
        ) { tiles }
        .onGeometryChange(for: Int.self) {
            max(2, Int(($0.size.width + 18) / 268))
        } action: {
            fit = $0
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
        .padding(.horizontal, Kit.pick(16, pad: 24, mac: 24))
        .padding(.top, Kit.pick(0, pad: 16, mac: 16))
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

#if os(iOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// One machine on the Machines page: its picture, its name and one word. Alone it fills the width, larger.
    struct PhoneMachineTile: View {
        @Environment(Nav.self) private var nav
        let machine: MachineVm
        let working: Int
        var solo = false

        var body: some View {
            Button {
                nav.open(.machine(machine.id))
            } label: {
                VStack(alignment: .leading, spacing: 0) {
                    MachinePicture(machine: machine, working: working, big: solo)
                    Text(machine.name)
                        .font(.scaled(size: solo ? 20 : 17, weight: .semibold))
                        .foregroundStyle(Theme.text)
                        .lineLimit(2)
                        .padding(.top, 9)
                        .padding(.horizontal, 4)
                    Text(MachineTiles.word(online: machine.online, working: working, pending: machine.status == "pending"))
                        .font(.scaled(size: solo ? 16 : 15, weight: .medium))
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                        .padding(.horizontal, 4)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("machine-card")
        }
    }

    /// Every machine as a tile, two across in a fixed order, or one filling the width.
    struct MachineTileGrid: View {
        let list: [MachineVm]
        let work: [String: [ThreadVm]]

        var body: some View {
            let byId = Dictionary(list.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
            let order = MachineTiles.order(list.map { TileKey(id: $0.id, name: $0.name) })
            let cols = MachineTiles.columns(count: list.count, roomy: TextScale.shared.roomy)
            LazyVGrid(
                columns: Array(repeating: GridItem(.flexible(), spacing: 13, alignment: .top), count: cols),
                alignment: .leading, spacing: 20
            ) {
                ForEach(order, id: \.self) { id in
                    if let m = byId[id] { PhoneMachineTile(machine: m, working: work[id]?.count ?? 0, solo: list.count == 1) }
                }
            }
            .region("machines-grid")
        }
    }
#endif

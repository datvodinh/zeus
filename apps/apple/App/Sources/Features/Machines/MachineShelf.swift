import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Every machine on iPhone: a row of cards to swipe through, ending with Add, or all of them two across after See All.
struct MachineShelf: View {
    @Environment(Nav.self) private var nav
    let list: [MachineVm]
    let work: [String: [ThreadVm]]
    /// The machine the hero above already shows, left out of the row (See All shows every machine).
    var shown: String?
    let add: () -> Void
    @State private var all = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Header(text: "Machines", action: list.count > 2 ? (all ? "Show Less" : "See All") : nil) {
                withAnimation(.settle) { all.toggle() }
            }
            if all {
                LazyVGrid(columns: [GridItem(.flexible(), spacing: Theme.S.cardGap), GridItem(.flexible())], spacing: Theme.S.cardGap) {
                    ForEach(list) { card($0) }
                }
            } else {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(alignment: .top, spacing: Theme.S.cardGap) {
                        ForEach(list.filter { $0.id != shown }) { card($0).frame(width: CGFloat(236).grown) }
                        addCard
                    }
                    .fixedSize(horizontal: false, vertical: true)
                    .scrollTargetLayout()
                }
                .scrollTargetBehavior(.viewAligned)
                .scrollClipDisabled()
            }
        }
        .region("machines-grid")
    }

    private func card(_ m: MachineVm) -> some View {
        let working = work[m.id] ?? []
        return Button {
            nav.open(.machine(m.id))
        } label: {
            VStack(alignment: .leading, spacing: 0) {
                MachineTile(machine: m, working: working)
                VStack(alignment: .leading, spacing: 2) {
                    Text(m.name).font(Theme.F.name).foregroundStyle(Theme.text).lineLimit(1)
                    StatusWords(m.cardMark(working), m.cardLine(working))
                }
                .padding(.horizontal, 8)
                .padding(.top, 10)
                .padding(.bottom, 6)
            }
            .panelCard(8)
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .accessibilityIdentifier("machine-card")
    }

    private var addCard: some View {
        Button(action: add) {
            VStack(spacing: 8) {
                Image(systemName: "plus").font(.scaled(size: 22, weight: .medium)).accessibilityHidden(true)
                Text("Add").font(Theme.F.name)
            }
            .foregroundStyle(Theme.text)
            .frame(width: CGFloat(132).grown)
            .frame(maxHeight: .infinity)
            .background(RoundedRectangle(cornerRadius: Theme.R.card, style: .continuous).fill(Theme.card))
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .accessibilityLabel("Add Machine")
        .accessibilityIdentifier("add-machine-card")
    }
}

/// Connections, as one card under the machines: their names, how many, and the page that lists them.
struct ConnectionsCard: View {
    @Environment(Nav.self) private var nav
    let names: [String]

    var body: some View {
        Button {
            nav.open(.credentials)
        } label: {
            HStack(spacing: 14) {
                Image(systemName: "link").font(.scaled(size: 18, weight: .medium)).foregroundStyle(Theme.text).accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Connections").font(Theme.F.name).foregroundStyle(Theme.text)
                    Text(names.isEmpty ? "None yet" : names.prefix(3).joined(separator: ", "))
                        .font(Theme.F.cardMeta).foregroundStyle(Theme.text2).lineLimit(1)
                }
                Spacer(minLength: 8)
                if !names.isEmpty { Text("\(names.count)").font(Theme.F.body).monospacedDigit().foregroundStyle(Theme.text2) }
                Image(systemName: "chevron.right").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text3).accessibilityHidden(true)
            }
            .panelCard()
            .contentShape(Rectangle())
        }
        .buttonStyle(.card)
        .accessibilityIdentifier("open-credentials")
    }
}

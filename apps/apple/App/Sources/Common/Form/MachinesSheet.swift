import ClientKit
import DesignSystem
import SwiftUI

struct MachinesSheet: View {
    let title: String
    let chosen: [String]
    var only: [String]?
    let change: ([String]) -> Void

    static func words(_ chosen: [String]) -> String {
        chosen.isEmpty ? "All" : chosen.count > 2 ? "\(chosen.count) machines" : chosen.joined(separator: ", ")
    }

    var body: some View {
        SheetPage(title, done: "Done") { MachineSwitches(chosen: chosen, only: only, change: change) }.region("machines-sheet")
    }
}

struct MachineSwitches: View {
    @Environment(Client.self) private var client
    let chosen: [String]
    var only: [String]?
    let change: ([String]) -> Void

    var body: some View {
        let names = client.fleet().machines.filter { $0.status == "approved" }.map(\.name).filter { only?.contains($0) ?? true }
        let on = chosen.isEmpty ? names : names.filter(chosen.contains)
        Rows {
            ForEach(names, id: \.self) { name in
                ToggleCell(
                    name,
                    isOn: Binding(
                        get: { on.contains(name) },
                        set: { now in
                            let next = names.filter { $0 == name ? now : on.contains($0) }
                            if !next.isEmpty { change(next.count == names.count ? [] : next) }
                        }),
                    id: "machine-\(name)"
                )
                .disabled(on == [name])
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

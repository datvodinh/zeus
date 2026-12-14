import ClientKit
import DesignSystem
import SwiftUI

struct Scope: Equatable {
    var machines: [String] = []
}

/// The computers that may use a connection (empty = all).
struct ScopeFields: View {
    @Environment(Client.self) private var client
    @Binding var scope: Scope

    var body: some View {
        let machines = client.fleet().machines.filter { $0.status == "approved" }.map(\.name)
        Sec("Computers") {
            ForEach(machines, id: \.self) { m in
                Toggle(
                    m,
                    isOn: Binding(
                        get: { scope.machines.isEmpty || scope.machines.contains(m) },
                        set: { on in
                            scope.machines = toggle(scope.machines.isEmpty ? machines : scope.machines, m, on)
                        }))
            }
        }
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }

    private func toggle(_ list: [String], _ v: String, _ on: Bool) -> [String] {
        on ? (list.contains(v) ? list : list + [v]) : list.filter { $0 != v }
    }
}

struct ScopeSheet: View {
    @Environment(\.dismiss) private var dismiss
    let title: String
    // swiftlint:disable:next private_swiftui_state - seeded by the caller through the memberwise init
    @State var scope: Scope
    let save: (Scope) -> Void

    var body: some View {
        NavigationStack {
            Form { ScopeFields(scope: $scope) }
                .boardForm()
                .navigationTitle(title)
                .toolbar {
                    ToolbarItem(placement: .cancellationAction) { Button("Cancel") { dismiss() } }
                    ToolbarItem(placement: .confirmationAction) { Button("Save") { save(scope) } }
                }
        }
        .presentationDetents([.medium, .large])
        .sheetStyle()
        .sheetSize(480, 420)
    }
}

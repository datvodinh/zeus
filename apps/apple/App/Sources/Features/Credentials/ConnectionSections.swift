import ClientKit
import DesignSystem
import SwiftUI

/// What a connection is for, the variables its values reach a run as and where it is used, with Edit Connection.
/// Never a value.
struct ConnectionSections: View {
    let c: Credential
    let changed: () async -> Void
    @State private var edit = false

    var body: some View {
        Sec("What It Is For") { Text(c.description_p).font(Theme.F.body) }
            .accessibilityIdentifier("conn-about")
        Sec("Values") {
            ForEach(c.keys, id: \.key) { k in
                LabeledContent(k.key, value: k.hint.isEmpty ? "••••" : "••••\(k.hint)")
                    .font(.scaled(size: Theme.mac ? 13 : 15, design: .monospaced))
            }
        }
        .accessibilityIdentifier("conn-keys")
        if !c.hosts.isEmpty {
            Sec("Where It Is Used") {
                Text(c.hosts.joined(separator: ", "))
                    .font(.scaled(size: Theme.mac ? 13 : 15, design: .monospaced))
            }
            .accessibilityIdentifier("conn-where")
        }
        Sec {
            Button("Edit Connection") { edit = true }
                .foregroundStyle(Theme.text)
                .accessibilityIdentifier("conn-edit")
        }
        .sheet(isPresented: $edit) {
            EditConnectionSheet(c: c) {
                edit = false
                Task { await changed() }
            }
        }
    }
}

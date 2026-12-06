import ClientKit
import DesignSystem
import SwiftUI

/// What a connection is for and the variables its values reach a run as. Never a value.
struct ConnectionSections: View {
    let c: Credential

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
    }
}

import CoreFFI
import DesignSystem
import SwiftUI

/// The computers already paired, each with its check.
struct PairedComputers: View {
    let machines: [MachineVm]

    var body: some View {
        Group2 {
            ForEach(Array(machines.enumerated()), id: \.element.id) { i, m in
                if i > 0 { Sep() }
                Cell(m.name) { Image(systemName: "checkmark").font(.scaled(size: 14, weight: .semibold)).foregroundStyle(Theme.text).accessibilityLabel("Paired") }
            }
        }
    }
}

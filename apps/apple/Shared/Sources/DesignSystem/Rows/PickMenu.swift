import SwiftUI

public struct PickMenu<V: Hashable, Shown: View>: View {
    private let label: String
    private let selection: Binding<V>
    private let options: [(V, String)]
    private let off: Set<V>
    private let shown: Shown

    public init(_ label: String, selection: Binding<V>, options: [(V, String)], off: Set<V> = [], @ViewBuilder shown: () -> Shown) {
        self.label = label
        self.selection = selection
        self.options = options
        self.off = off
        self.shown = shown()
    }

    public var body: some View {
        Menu {
            Picker(label, selection: selection) {
                ForEach(Array(options.enumerated()), id: \.offset) { _, option in Text(option.1).tag(option.0).selectionDisabled(off.contains(option.0)) }
            }
            .pickerStyle(.inline)
            .toggleStyle(.automatic)
        } label: {
            shown
        }
        .menuStyle(.button)
        .menuIndicator(.hidden)
    }
}

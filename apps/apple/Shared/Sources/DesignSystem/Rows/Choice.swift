import SwiftUI

public struct PickCell<V: Hashable>: View {
    @Environment(\.asForm) private var asForm
    private let label: String
    private let sub: String
    private let wrong: String
    private let selection: Binding<V>
    private let options: [(V, String)]
    private let id: String
    private let off: Set<V>
    private let going: Bool

    public init(
        _ label: String, sub: String = "", wrong: String = "", selection: Binding<V>, options: [(V, String)], id: String = "", off: Set<V> = [],
        going: Bool = false
    ) {
        self.label = label
        self.sub = sub
        self.wrong = wrong
        self.selection = selection
        self.options = options
        self.id = id
        self.off = off
        self.going = going
    }

    private var value: String { options.first { $0.0 == selection.wrappedValue }?.1 ?? "" }

    public var body: some View {
        if asForm {
            FormRow(label: label, sub: sub) { menu { Text(value) }.buttonStyle(FormButton(opens: true)) }
        } else {
            menu {
                Cell(label, sub: sub, wrong: wrong) { Chosen(value, going: going) }
            }
            .buttonStyle(.row)
        }
    }

    private func menu<Shown: View>(@ViewBuilder _ shown: () -> Shown) -> some View {
        PickMenu(label, selection: selection, options: options, off: off, shown: shown)
            .accessibilityLabel(going ? "\(label), on its way" : label)
            .accessibilityValue(value)
            .accessibilityIdentifier(id)
    }
}

public struct Chosen: View {
    @Environment(\.asForm) private var asForm
    private let words: String
    private let going: Bool

    public init(_ words: String, going: Bool = false) {
        self.words = words
        self.going = going
    }

    public var body: some View {
        HStack(spacing: Kit.pick(6, pad: 6, mac: 5)) {
            Text(words).going(going)
            if !asForm { UpDown() }
        }
    }
}

public struct ToggleCell: View {
    private let label: String
    private let sub: String
    private let wrong: String
    private let isOn: Binding<Bool>
    private let id: String

    public init(_ label: String, sub: String = "", wrong: String = "", isOn: Binding<Bool>, id: String = "") {
        self.label = label
        self.sub = sub
        self.wrong = wrong
        self.isOn = isOn
        self.id = id
    }

    public var body: some View {
        Cell(label, sub: sub, wrong: wrong) {
            Switch(isOn: isOn)
                .accessibilityRepresentation { Toggle(label, isOn: isOn) }
                .accessibilityIdentifier(id)
        }
    }
}

public struct TickCell: View {
    @Environment(\.asForm) private var asForm
    private let label: String
    private let sub: String
    private let on: Bool
    private let action: () -> Void

    public init(_ label: String, sub: String = "", on: Bool, action: @escaping () -> Void) {
        self.label = label
        self.sub = sub
        self.on = on
        self.action = action
    }

    public var body: some View {
        Group {
            if asForm { FormRadio(label: label, on: on, action: action) } else { Cell(label, sub: sub, action: action) { Tick(on: on) } }
        }
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

public struct Tick: View {
    private let on: Bool

    public init(on: Bool = true) {
        self.on = on
    }

    public var body: some View {
        Image(systemName: "checkmark")
            .font(.system(size: CGFloat(Kit.pick(15, pad: 14, mac: 12)).grown, weight: .semibold))
            .foregroundStyle(Theme.text)
            .scaleEffect(on ? 1 : 0.6)
            .opacity(on ? 1 : 0)
            .animation(.snap, value: on)
            .accessibilityHidden(true)
    }
}

import SwiftUI

public struct Cell<Right: View>: View {
    @Environment(\.asForm) private var asForm
    private let label: String
    private let sub: String
    private let wrong: String
    private let mono: Bool
    private let bold: Bool
    private let chevron: Bool
    private let danger: Bool
    private let action: (() -> Void)?
    private let right: Right

    public init(
        _ label: String, sub: String = "", wrong: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false,
        danger: Bool = false, action: (() -> Void)? = nil, @ViewBuilder right: () -> Right
    ) {
        self.label = label
        self.sub = sub
        self.wrong = wrong
        self.mono = mono
        self.bold = bold
        self.chevron = chevron
        self.danger = danger
        self.action = action
        self.right = right()
    }

    public var body: some View {
        if asForm {
            form
        } else if let action {
            Button(action: action) { row }.buttonStyle(.row)
        } else {
            row
        }
    }

    @ViewBuilder private var form: some View {
        if let action, Right.self == EmptyView.self {
            Button(label, action: action).buttonStyle(FormButton(danger: danger)).modifier(FormLine(atStart: true))
        } else {
            FormRow(label: label, sub: wrong.isEmpty ? sub : wrong) {
                if let action { Button(action: action) { right }.buttonStyle(FormButton(opens: true)) } else { right }
            }
        }
    }

    private var row: some View {
        let roomy = TextScale.shared.roomy
        let gap: CGFloat = Kit.pick(12, pad: 12, mac: 10)
        return HStack(spacing: gap) {
            Sides(gap: gap, stacks: roomy) {
                VStack(alignment: .leading, spacing: 0) {
                    Text(label)
                        .words(mono ? .code : bold ? .strong : .body)
                        .foregroundStyle(danger ? Theme.danger : Theme.text)
                        .lineLimit(roomy ? 3 : 1)
                    if !sub.isEmpty || !wrong.isEmpty {
                        Text(wrong.isEmpty ? sub : wrong)
                            .words(.sub)
                            .foregroundStyle(wrong.isEmpty ? Theme.text2 : Theme.danger)
                            .lineLimit(wrong.isEmpty ? roomy ? 4 : 2 : nil)
                            .frame(idealWidth: 0, maxWidth: .infinity, alignment: .leading)
                    }
                }
                right
                    .font(.role(.body))
                    .foregroundStyle(Theme.text2)
                    .lineLimit(1)
            }
            if chevron { Chevron() }
        }
        .row()
    }
}

public struct Chevron: View {
    public init() {}

    public var body: some View {
        Image(systemName: "chevron.right")
            .font(.system(size: CGFloat(Kit.pick(13, pad: 12, mac: 10)).grown, weight: .semibold))
            .foregroundStyle(Theme.text3)
            .accessibilityHidden(true)
    }
}

struct UpDown: View {
    var size: CGFloat = Kit.pick(12, pad: 11, mac: 9)

    var body: some View {
        Image(systemName: "chevron.up.chevron.down")
            .font(.system(size: size.grown, weight: .semibold))
            .foregroundStyle(Theme.text3)
            .accessibilityHidden(true)
    }
}

extension Cell where Right == Text {
    public init(
        _ label: String, sub: String = "", value: String, mono: Bool = false, chevron: Bool = false, danger: Bool = false,
        action: (() -> Void)? = nil
    ) {
        self.init(label, sub: sub, mono: mono, chevron: chevron, danger: danger, action: action) { Text(value) }
    }
}

extension Cell where Right == EmptyView {
    public init(
        _ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false, danger: Bool = false,
        action: (() -> Void)? = nil
    ) {
        self.init(label, sub: sub, mono: mono, bold: bold, chevron: chevron, danger: danger, action: action) { EmptyView() }
    }
}

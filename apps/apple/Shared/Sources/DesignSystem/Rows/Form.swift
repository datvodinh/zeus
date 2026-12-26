import SwiftUI

extension EnvironmentValues {
    @Entry public var asForm = false
    @Entry var underHead = false
}

public enum FormSlots {
    public static let label: CGFloat = 216
    public static let gap: CGFloat = 14
    public static let start: CGFloat = 230
    public static let end: CGFloat = 40
    static let line: CGFloat = 28
    static let pill: CGFloat = 26
}

struct FormLine: ViewModifier {
    @Environment(\.underHead) private var underHead
    var atStart = false

    func body(content: Content) -> some View {
        content
            .padding(.leading, underHead || atStart ? FormSlots.start : 0)
            .padding(.trailing, FormSlots.end)
            .padding(.vertical, 2)
            .frame(maxWidth: .infinity, minHeight: FormSlots.line.grown, alignment: .leading)
    }
}

struct FormRow<Right: View>: View {
    @Environment(\.underHead) private var underHead
    let label: String
    let sub: String
    @ViewBuilder let right: Right

    var body: some View {
        HStack(spacing: FormSlots.gap) {
            VStack(alignment: underHead ? .leading : .trailing, spacing: 0) {
                Text(label).words(.body).foregroundStyle(underHead ? Theme.text : Theme.text2)
                if !sub.isEmpty { Text(sub).words(.small).foregroundStyle(Theme.text2) }
            }
            .multilineTextAlignment(underHead ? .leading : .trailing)
            .frame(width: underHead ? nil : FormSlots.label, alignment: .trailing)
            right
                .font(.role(.body))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: underHead ? .trailing : .leading)
        }
        .modifier(FormLine())
    }
}

struct FormButton: ButtonStyle {
    var danger = false
    var opens = false

    func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 6) {
            configuration.label.lineLimit(1)
            if opens {
                Image(systemName: "chevron.up.chevron.down")
                    .font(.system(size: CGFloat(9).grown, weight: .semibold))
                    .foregroundStyle(Theme.text3)
                    .accessibilityHidden(true)
            }
        }
        .font(.role(.body))
        .foregroundStyle(danger ? Theme.danger : Theme.text)
        .padding(.leading, opens ? 13 : 14)
        .padding(.trailing, opens ? 10 : 14)
        .frame(height: FormSlots.pill.grown)
        .background(Theme.fill, in: .capsule)
        .contentShape(Capsule())
        .opacity(configuration.isPressed ? 0.7 : 1)
    }
}

struct FormRadio: View {
    let label: String
    let on: Bool
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 9) {
                Circle()
                    .strokeBorder(on ? Theme.accent : Theme.text3, lineWidth: on ? 4.5 : 1.5)
                    .frame(width: 15, height: 15)
                    .accessibilityHidden(true)
                Text(label).words(.body).foregroundStyle(Theme.text)
            }
            .contentShape(Rectangle())
            .animation(.snap, value: on)
        }
        .buttonStyle(.plain)
        .modifier(FormLine())
    }
}

struct FormField: ViewModifier {
    func body(content: Content) -> some View {
        content
            .padding(.horizontal, 12)
            .frame(height: FormSlots.pill.grown)
            .background(Theme.fill, in: .capsule)
    }
}

extension View {
    public func formField() -> some View { modifier(FormField()) }
}

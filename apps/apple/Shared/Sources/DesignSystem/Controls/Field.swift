import SwiftUI

private struct Field: ViewModifier {
    let lines: Bool
    let high: CGFloat?
    @Environment(\.ground) private var ground

    func body(content: Content) -> some View {
        let radius: CGFloat = Kit.pick(26, pad: 22, mac: lines ? 18 : 17)
        let shape = Theme.rounded(radius)
        content
            .textFieldStyle(.plain)
            .font(.role(.body))
            .lineSpacing(Role.body.leading)
            .foregroundStyle(Theme.text)
            .tint(Theme.accent)
            .padding(.horizontal, Kit.now.rowSide)
            .padding(.vertical, Kit.pick(15, pad: 12, mac: 8))
            .frame(maxWidth: .infinity, minHeight: (high ?? Kit.now.row).grown, alignment: lines ? .topLeading : .leading)
            .contentShape(shape)
            .modifier(Lit(shape: shape, fill: ground == .sheet && Kit.pointer ? Theme.well : ground.fill, on: ground == .page))
    }
}

extension View {
    public func field(lines: Bool = false, high: CGFloat? = nil) -> some View { modifier(Field(lines: lines, high: high)) }
}

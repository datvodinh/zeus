import SwiftUI
import Tokens

/// The Mac's pointer sizes (design system 01, Scale: `native.desk`). An iPad's desk keeps its touch sizes, so each
/// part of the desk picks: the pointer's size on the Mac, the finger's on an iPad.
public enum DeskLook {
    #if os(macOS)
        public static let pointer = true
    #else
        public static let pointer = false
    #endif
    public static let row = Tokens.nativeDeskRow
    public static let rowTwo = Tokens.nativeDeskRowTwo
    public static let listRow = Tokens.nativeDeskListRow
    public static let control = Tokens.nativeDeskControl
    public static let button = Tokens.nativeDeskButton
    public static let text = Tokens.nativeDeskText
    public static let small = Tokens.nativeDeskSmall
    public static let title = Tokens.nativeDeskTitle
    public static let list = Tokens.nativeDeskList
    public static let rowRadius = Tokens.nativeDeskRadiusRow
    public static let groupRadius = Tokens.nativeDeskRadiusGroup
    public static let paletteRadius = Tokens.nativeDeskRadiusPalette
    public static let bubbleRadius = Tokens.nativeDeskRadiusBubble
    /// A card that stands alone in the main column, such as Getting started: it keeps a reading width.
    public static let card: CGFloat = 360

    public static func pick(_ mac: CGFloat, pad: CGFloat) -> CGFloat { pointer ? mac : pad }
}

private struct DeskDialogKey: EnvironmentKey {
    static let defaultValue = false
}

extension EnvironmentValues {
    /// Beside the Mac's Inbox list: a page's large buttons are a dialog's, trailing at 30, as in a sheet.
    public var deskDialog: Bool {
        get { self[DeskDialogKey.self] }
        set { self[DeskDialogKey.self] = newValue }
    }
}

private struct DeskFormKey: EnvironmentKey {
    static let defaultValue = false
}

extension EnvironmentValues {
    /// In a tab of the Mac's Settings window: a cell is a row of the system's form, which insets and spaces it.
    public var deskForm: Bool {
        get { self[DeskFormKey.self] }
        set { self[DeskFormKey.self] = newValue }
    }
}

/// A desk row's fill: white 10% while it is selected, 5% under the pointer.
private struct DeskRowFill: ViewModifier {
    let selected: Bool
    let radius: CGFloat
    @State private var hovered = false

    func body(content: Content) -> some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        content
            .background(shape.fill(Theme.overlay(selected ? 0.1 : hovered ? 0.05 : 0)))
            .contentShape(shape)
            .onHover { hovered = $0 }
    }
}

/// The pointer's fill over a part that has a ground of its own: white 5% while the pointer is on it.
private struct DeskHover<S: Shape>: ViewModifier {
    let shape: S
    @State private var hovered = false

    func body(content: Content) -> some View {
        content
            .overlay(shape.fill(Theme.overlay(hovered ? 0.05 : 0)).allowsHitTesting(false))
            .onHover { hovered = $0 }
    }
}

extension View {
    public func deskHover(_ shape: some Shape) -> some View { modifier(DeskHover(shape: shape)) }

    /// A row of a pane's list under the Mac's pointer: the fill reaches 8 past the row and takes no room. Itself on
    /// an iPad and an iPhone.
    @ViewBuilder
    public func deskPaneRow() -> some View {
        if DeskLook.pointer {
            padding(.horizontal, 8).padding(.vertical, 6).deskRowFill().padding(.horizontal, -8).padding(.vertical, -6)
        } else {
            self
        }
    }

    public func deskRowFill(selected: Bool = false, radius: CGFloat = DeskLook.rowRadius) -> some View {
        modifier(DeskRowFill(selected: selected, radius: radius))
    }
}

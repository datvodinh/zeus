import SwiftUI
import Tokens

/// The switch: system size. On is a state, so it is never the accent: a light track with a dark knob in dark, a dark
/// track with a white knob in light. Off is a gray track with a white knob.
public struct BoardSwitch: View {
    @Binding public var isOn: Bool

    public init(isOn: Binding<Bool>) {
        self._isOn = isOn
    }

    public var body: some View {
        let w: CGFloat = Theme.mac ? 38 : 51
        let h: CGFloat = Theme.mac ? 22 : 31
        let kw: CGFloat = Theme.mac ? 20 : 27
        let kh: CGFloat = Theme.mac ? 18 : 27
        ZStack(alignment: isOn ? .trailing : .leading) {
            Capsule().fill(isOn ? Theme.onTrack : Theme.offTrack)
            Capsule()
                .fill(isOn ? Theme.knobOn : Theme.knobOff)
                .frame(width: kw, height: kh)
                .shadow(color: Theme.shadow.opacity(0.25), radius: 3, y: 2)
                .padding(2)
        }
        .frame(width: w, height: h)
        .contentShape(Capsule())
        .onTapGesture { withAnimation(.move) { isOn.toggle() } }
        .accessibilityAddTraits([.isButton, .isToggle])
        .accessibilityValue(isOn ? "On" : "Off")
    }
}

/// Every Toggle in the app: its label on the leading side, the board switch trailing.
public struct BoardToggleStyle: ToggleStyle {

    public init() {}
    public func makeBody(configuration: Configuration) -> some View {
        HStack(spacing: 8) {
            configuration.label.font(Theme.F.body).foregroundStyle(Theme.text)
            Spacer(minLength: 8)
            BoardSwitch(isOn: configuration.$isOn)
        }
        .accessibilityRepresentation {
            Toggle(isOn: configuration.$isOn) { configuration.label }
        }
    }
}

extension ToggleStyle where Self == BoardToggleStyle {
    public static var board: BoardToggleStyle { BoardToggleStyle() }
}

/// Capsule buttons. `main` is the one main button of a screen or sheet: a flat capsule in the accent with its label in
/// `onAccent`, no glass (Create, Merge, Continue, Run Now, Done). Glass for a second action and Don't allow; tinted
/// glass for small buttons and for Allow in a confirmation, which is never the accent. Inside the accent agenda block
/// a button is `onWhite`. Large ones are 50 pt and fill the width on iPhone and iPad; small ones are 40 pt.
public struct PillButtonStyle: ButtonStyle {
    public enum Kind: Sendable { case glass, tinted, main, approve, approveInk, onWhite, destructive }
    public var kind = Kind.glass
    public var large = false
    /// Small buttons that share a row equally (Deny and Approve in an Inbox row or a needs-you block).
    public var fill = false
    @Environment(\.isEnabled) private var enabled
    @Environment(\.inSheet) private var inSheet
    @Environment(\.deskDialog) private var deskDialog

    public init(kind: Kind = .glass, large: Bool = false, fill: Bool = false) {
        self.kind = kind
        self.large = large
        self.fill = fill
    }

    /// The older names: primary is tinted glass, destructive is glass with red text.
    public init(primary: Bool, destructive: Bool = false, large: Bool = false) {
        kind = primary ? .tinted : destructive ? .destructive : .glass
        self.large = large
    }

    public func makeBody(configuration: Configuration) -> some View {
        // A Mac dialog's buttons are a pointer's: 30 tall and as wide as their words, at the dialog's trailing edge.
        let dialog = large && (inSheet || deskDialog) && DeskLook.pointer
        let h: CGFloat = dialog ? DeskLook.button : large ? CGFloat(50).grown : CGFloat(40).grown
        let label = configuration.label
            .font(dialog ? Font.mac(size: DeskLook.text, weight: .semibold) : large ? Theme.F.button : .scaled(size: 15, weight: .semibold))
            .lineLimit(1)
            .padding(.horizontal, large ? 18 : 16)
            .frame(minWidth: dialog ? 88 : nil)
            .frame(maxWidth: (large && !dialog) || fill ? .infinity : nil)
            .frame(height: h)
            .foregroundStyle(foreground)
            .contentShape(Capsule())
        Group {
            switch kind {
            case .main:
                label.background(Capsule().fill(Theme.accent))
                    .overlay(Capsule().fill(Theme.onAccent.opacity(configuration.isPressed ? 0.1 : 0)).allowsHitTesting(false))
            case .approveInk: label.background(Capsule().fill(Theme.onAccent))
            case .onWhite: label.background(Capsule().fill(Theme.onAccent.opacity(0.07)))
            case .tinted, .approve:
                if Theme.mac {
                    label.background(Capsule().fill(Theme.tint))
                } else {
                    label.glassEffect(.regular.tint(Theme.tint).interactive(), in: .capsule)
                }
            case .glass, .destructive:
                if Theme.mac {
                    label.background(Capsule().fill(Theme.fill3))
                } else {
                    label.glassEffect(Theme.glass.interactive(), in: .capsule)
                }
            }
        }
        .opacity(configuration.isPressed && kind != .main ? 0.8 : enabled ? 1 : 0.4)
        .scaleEffect(configuration.isPressed ? 0.97 : 1)
        .animation(.move, value: configuration.isPressed)
    }

    private var foreground: Color {
        switch kind {
        case .onWhite, .main: Theme.onAccent
        case .approveInk: Theme.accent
        case .destructive: Theme.danger
        case .glass, .tinted, .approve: Theme.text
        }
    }
}

extension ButtonStyle where Self == PillButtonStyle {
    public static var pill: PillButtonStyle { PillButtonStyle() }
    public static var pillPrimary: PillButtonStyle { PillButtonStyle(kind: .tinted) }
    public static var pillDestructive: PillButtonStyle { PillButtonStyle(kind: .destructive) }
    public static var pillLarge: PillButtonStyle { PillButtonStyle(large: true) }
    /// The main button of a screen or sheet. At most one on screen.
    public static var pillPrimaryLarge: PillButtonStyle { PillButtonStyle(kind: .main, large: true) }
    public static var pillDestructiveLarge: PillButtonStyle { PillButtonStyle(kind: .destructive, large: true) }
    public static var approve: PillButtonStyle { PillButtonStyle(kind: .approve) }
    public static var approveLarge: PillButtonStyle { PillButtonStyle(kind: .approve, large: true) }
    public static var approveInk: PillButtonStyle { PillButtonStyle(kind: .approveInk) }
    public static var onWhite: PillButtonStyle { PillButtonStyle(kind: .onWhite) }
}

/// A round 44 pt glass button for the navigation bar's own controls (avatar, +, panel, back) where the system bar
/// does not draw one.
public struct RoundGlass<Label: View>: View {
    public var dot = false
    public let action: () -> Void
    @ViewBuilder public var label: Label

    public init(dot: Bool = false, action: @escaping () -> Void, @ViewBuilder label: () -> Label) {
        self.dot = dot
        self.action = action
        self.label = label()
    }

    public var body: some View {
        Button(action: action) {
            label
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: 44, height: 44)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .glassEffect(Theme.glass.interactive(), in: .circle)
        .overlay(alignment: .topTrailing) {
            if dot {
                Circle().fill(Theme.accent).frame(width: 9, height: 9)
                    .overlay(Circle().strokeBorder(Theme.bg3, lineWidth: 2))
                    .padding(.top, 8).padding(.trailing, 9)
                    .accessibilityIdentifier("needs-you-dot")
            }
        }
    }
}

/// The bottom of a full-screen flow: full-width buttons, 20 pt from the sides, 50 pt above the screen's bottom edge.
public struct BottomBar<Content: View>: View {
    @ViewBuilder public var content: Content

    public init(@ViewBuilder content: () -> Content) {
        self.content = content()
    }

    public var body: some View {
        Group {
            if Theme.mac {
                HStack(spacing: 10) { content }
                    .frame(maxWidth: .infinity, alignment: .trailing)
            } else {
                VStack(spacing: 12) { content }
            }
        }
        .padding(.horizontal, Theme.S.ctaSide)
        .padding(.bottom, Theme.S.ctaBottom)
        .padding(.top, 8)
    }
}

/// Mac and iPad: a page's filter, a toolbar menu with the choices inline; the icon fills while a filter is on.
public struct FilterMenu<T: Hashable & CaseIterable & RawRepresentable>: View where T.RawValue == String, T.AllCases: RandomAccessCollection {
    @Binding public var value: T
    public let all: T

    public init(value: Binding<T>, all: T) {
        self._value = value
        self.all = all
    }

    public var body: some View {
        Menu {
            Picker("Show", selection: $value) {
                ForEach(T.allCases, id: \.self) { Text($0.rawValue).tag($0) }
            }
            .pickerStyle(.inline)
        } label: {
            Image(systemName: value == all ? "line.3.horizontal.decrease.circle" : "line.3.horizontal.decrease.circle.fill")
        }
        .accessibilityLabel("Filter")
        .accessibilityIdentifier("filter-menu")
    }
}

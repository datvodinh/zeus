import ClientKit
import SwiftUI
import Tokens

/// The iPhone design system v1 (design/tokens.json, group native): flat gray content, Liquid Glass on what you touch,
/// white only for what needs you, SF Pro for words and Geist Mono for numbers that change, commands and code.
enum Theme {
    static let bg = Tokens.nativeColorBg
    static let bg2 = Tokens.nativeColorBg2
    static let bg3 = Tokens.nativeColorBg3
    static let bg4 = Tokens.nativeColorBg4
    static let text = Tokens.nativeColorText
    static let text2 = Tokens.nativeColorText2
    static let text3 = Tokens.nativeColorText3
    static let text4 = Tokens.nativeColorText4
    static let sep = Tokens.nativeColorSep
    static let fill = Tokens.nativeColorFill
    static let fill3 = Tokens.nativeColorFill3
    static let fill4 = Tokens.nativeColorFill4
    static let danger = Tokens.nativeColorDanger
    static let code = Tokens.nativeColorCode
    static let macInspector = Tokens.nativeColorMacInspector
    static let macGroup = Tokens.nativeColorMacGroup
    static let macRowOn = Tokens.nativeColorMacRowOn
    static let macLine = Tokens.nativeColorMacLine
    static let screenPage = Color(red: 0.949, green: 0.949, blue: 0.969)
    /// The only white surface: what needs you. Ink is the text on it.
    static let needsYou = Tokens.nativeColorNeedsYou
    static let ink = Tokens.nativeColorInk
    /// Search fields, segmented tracks and chips.
    static let field = Tokens.nativeColorFill3
    static let onTrack = Tokens.nativeColorSwitchOn
    static let offTrack = Tokens.nativeColorSwitchOff

    /// A group's fill: bg2 on screens, bg3 inside sheets, white 5% on the Mac.
    static var group: Color {
        #if os(macOS)
        macGroup
        #else
        bg2
        #endif
    }

    /// A card's fill.
    static var card: Color {
        #if os(macOS)
        Color.white.opacity(0.06)
        #else
        bg2
        #endif
    }

    enum R {
        static let group = Theme.mac ? Tokens.nativeRadiusMacGroup : Tokens.nativeRadiusGroup
        static let card = Theme.mac ? Tokens.nativeRadiusMacCard : Tokens.nativeRadiusCard
        static let threadCard = Theme.mac ? CGFloat(18) : Tokens.nativeRadiusThreadCard
        static let screen = Tokens.nativeRadiusScreen
        static let face = Tokens.nativeRadiusFace
        static let tool = Tokens.nativeRadiusTool
        static let bubble = Tokens.nativeRadiusBubble
        static let code = Theme.mac ? Tokens.nativeRadiusMacGroup : Tokens.nativeRadiusCode
        static let macRow = Tokens.nativeRadiusMacRow
        /// Anything inside a card: thumbnails, code, key-value rows.
        static let inner = Tokens.nativeRadiusInner
        /// A sheet inset 8 pt from the 56 pt device corner.
        static let sheet = Tokens.nativeRadiusSheet
        static let composer = Tokens.nativeRadiusComposer
    }

    enum S {
        static let edge = Tokens.nativeSpaceEdge
        static let cell = Theme.mac ? Tokens.nativeSpaceMacCell : Tokens.nativeSpaceCell
        static var cellHeight: CGFloat { Theme.mac ? Tokens.nativeSpaceMacCellHeight : Tokens.nativeSpaceCellHeight.grown }
        static let section = Theme.mac ? CGFloat(18) : Tokens.nativeSpaceSection
        static let header = Theme.mac ? CGFloat(6) : Tokens.nativeSpaceHeader
        static let cardGap = Tokens.nativeSpaceCardGap
        static let button = Theme.mac ? Tokens.nativeSpaceMacButton : Tokens.nativeSpaceButton
        static let ctaSide = Tokens.nativeSpaceCtaSide
        /// Space under the bottom button: 50 from the screen edge, less the home indicator's safe area.
        static let ctaBottom = Theme.mac ? CGFloat(20) : Tokens.nativeSpaceCtaBottom - 34
    }

    /// The type ramp: iOS sizes from the boards, Mac sizes from the Mac boards.
    /// Projects covers: two columns 112 tall, or one column 160 tall from `.xxxLarge` text up.
    static var coverHeight: CGFloat { TextScale.shared.roomy ? 160 : CGFloat(112).grown }
    static var coverColumns: [GridItem] {
        TextScale.shared.roomy ? [GridItem(.flexible())] : [GridItem(.flexible(), spacing: 12), GridItem(.flexible())]
    }

    /// Deny and Approve: side by side, or stacked 8 apart from `.xxxLarge` text up.
    static var pair: AnyLayout {
        TextScale.shared.roomy ? AnyLayout(VStackLayout(spacing: 8)) : AnyLayout(HStackLayout(spacing: 10))
    }

    enum F {
        static var largeTitle: Font { Font.scaled(size: 34, weight: .bold) }
        static var title1: Font { Font.scaled(size: 28, weight: .bold) }
        static var title2: Font { Font.scaled(size: 22, weight: .bold) }
        static var title3: Font { Font.scaled(size: Theme.mac ? 15 : 20, weight: .semibold) }
        static var sectionTitle: Font { Font.scaled(size: Theme.mac ? 13 : 20, weight: Theme.mac ? .semibold : .bold) }
        static var headline: Font { Font.scaled(size: Theme.mac ? 13 : 17, weight: .semibold) }
        static var body: Font { Font.scaled(size: Theme.mac ? 13 : 17) }
        static var callout: Font { Font.scaled(size: Theme.mac ? 13 : 16) }
        static var sub: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        static var footnote: Font { Font.scaled(size: Theme.mac ? 12 : 13) }
        static var caption: Font { Font.scaled(size: Theme.mac ? 11 : 12) }
        static var caption2: Font { Font.scaled(size: 11, weight: .semibold) }
        static var header: Font { Font.scaled(size: 13, weight: .semibold) }
        static var mono: Font { Font.scaled(size: Theme.mac ? 12.5 : 15, design: .monospaced) }
        static var monoBody: Font { Font.scaled(size: Theme.mac ? 13 : 17, design: .monospaced) }
        static var chat: Font { Font.scaled(size: Theme.mac ? 14 : 19) }
        static var bubble: Font { Font.scaled(size: Theme.mac ? 14 : 19) }
        /// Card and row names, status lines, section labels and tab labels.
        static var name: Font { Font.scaled(size: Theme.mac ? 13 : 17, weight: .semibold) }
        static var status: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        static var section: Font { Font.scaled(size: 13, weight: .semibold) }
        static var ask: Font { Font.scaled(size: Theme.mac ? 15 : 19, weight: .semibold) }
        static var action: Font { Font.scaled(size: Theme.mac ? 15 : 21, weight: .semibold) }
        static var amount: Font { Theme.mono(Theme.mac ? 36 : 48, .semibold) }
        static var agendaTime: Font { Theme.mono(Theme.mac ? 14 : 17, .medium) }
        static var cardTitle: Font { Font.scaled(size: Theme.mac ? 13 : 15, weight: .semibold) }
        static var cardMeta: Font { Font.scaled(size: Theme.mac ? 12 : 13) }
        static var rowTitle: Font { Font.scaled(size: Theme.mac ? 14 : 16, weight: .semibold) }
        static var button: Font { Font.scaled(size: Theme.mac ? 14 : 16, weight: Theme.mac ? .medium : .semibold) }
        static var chip: Font { Font.scaled(size: Theme.mac ? 13 : 15) }
        static var inboxMeta: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        static var inboxAction: Font { Font.scaled(size: Theme.mac ? 14 : 21, weight: .semibold) }
        static var inboxActionMono: Font { Font.scaled(size: Theme.mac ? 12.5 : 15, weight: .medium, design: .monospaced) }
        static var heroLabel: Font { Font.scaled(size: 13, weight: .semibold) }
        static var heroAmount: Font { Font.scaled(size: Theme.mac ? 64 : 56, weight: .bold) }
        static var heroCommand: Font { Font.scaled(size: Theme.mac ? 28 : 24, weight: .semibold, design: .monospaced) }
        static var heroWhat: Font { Font.scaled(size: Theme.mac ? 17 : 19, weight: .semibold) }
        static var heroMeta: Font { Font.scaled(size: Theme.mac ? 13 : 15) }
        static var code: Font { Font.scaled(size: Theme.mac ? 12.5 : 13.5, design: .monospaced) }
        static var tool: Font { Font.scaled(size: Theme.mac ? 13 : 14) }
    }

    /// Geist Mono, only for times, amounts, counts, commands and code. Follows the text size like the text around it.
    static func mono(_ size: CGFloat, _ weight: Font.Weight = .regular) -> Font {
        let face = weight == .semibold || weight == .bold ? "GeistMono-SemiBold" : weight == .medium ? "GeistMono-Medium" : "GeistMono-Regular"
        return Font.custom(face, fixedSize: TextScale.shared.font(size))
    }

    /// Words with their clock times in Geist Mono: "Every day 08:00", "Next run Tomorrow 08:00".
    static func timed(_ words: String, _ size: CGFloat) -> Text {
        var out = Text(verbatim: "")
        var rest = Substring(words)
        while let r = rest.range(of: #"\d{1,2}:\d{2}"#, options: .regularExpression) {
            out = Text("\(out)\(Text(verbatim: String(rest[..<r.lowerBound])))\(Text(verbatim: String(rest[r])).font(mono(size)))")
            rest = rest[r.upperBound...]
        }
        return Text("\(out)\(Text(verbatim: String(rest)))")
    }

    static let mac: Bool = {
        #if os(macOS)
        true
        #else
        false
        #endif
    }()
}

extension View {
    /// The flat gray screen behind lists, forms and scroll views (never the system's black); bg2 inside sheets.
    func screen() -> some View {
        modifier(ScreenFill())
    }

    /// A sheet's own background.
    func sheetBackground() -> some View {
        #if os(iOS)
        presentationBackground(Theme.bg2)
        #else
        background(Theme.bg2)
        #endif
    }

    /// A full sheet: bg2 behind, bg3 groups (the Mac keeps its translucent groups).
    func sheetStyle() -> some View {
        #if os(iOS)
        environment(\.groupFill, Theme.bg3).environment(\.inSheet, true).presentationBackground(Theme.bg2)
        #else
        environment(\.inSheet, true)
        #endif
    }

    /// The column or inspector background behind the system chrome on iPhone and iPad; the Mac keeps its own.
    func navBackground(_ color: Color) -> some View {
        #if os(iOS)
        containerBackground(color, for: .navigation)
        #else
        self
        #endif
    }

    /// A sheet's smallest size on the Mac; iPhone and iPad sheets size themselves.
    func sheetSize(_ width: CGFloat, _ height: CGFloat) -> some View {
        #if os(macOS)
        frame(minWidth: width, minHeight: height)
        #else
        self
        #endif
    }

    /// Inline title on iOS; nothing on the Mac.
    func inlineTitle() -> some View {
        #if os(iOS)
        navigationBarTitleDisplayMode(.inline)
        #else
        self
        #endif
    }


    /// A search field only where the screen keeps one (the iPhone searches from its Search tab).
    @ViewBuilder
    func searchable(_ on: Bool, text: Binding<String>) -> some View {
        if on { searchable(text: text) } else { self }
    }
}


private struct ScreenFill: ViewModifier {
    @Environment(\.inSheet) private var inSheet

    func body(content: Content) -> some View {
        content
            .scrollContentBackground(.hidden)
            .background((inSheet ? Theme.bg2 : Theme.bg).ignoresSafeArea())
    }
}

private struct InSheetKey: EnvironmentKey {
    static let defaultValue = false
}

private struct GroupFillKey: EnvironmentKey {
    static let defaultValue: Color? = nil
}

extension EnvironmentValues {
    /// Inside a sheet: screens draw bg2 instead of bg.
    var inSheet: Bool {
        get { self[InSheetKey.self] }
        set { self[InSheetKey.self] = newValue }
    }

    /// Overrides a group's fill (sheets use bg3).
    var groupFill: Color? {
        get { self[GroupFillKey.self] }
        set { self[GroupFillKey.self] = newValue }
    }
}

/// A scrolling screen of groups with the boards' margins.
struct Page<Content: View>: View {
    var spacing: CGFloat = Theme.S.section
    var maxWidth: CGFloat = Theme.mac ? 720 : .infinity
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: spacing) {
                content
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, Theme.mac ? 12 : 4)
            .padding(.bottom, 40)
            .frame(maxWidth: maxWidth)
            .frame(maxWidth: .infinity)
        }
        .screen()
    }
}

/// The one toast: a 50 pt glass capsule 100 pt above the bottom. "✓ Approved" with a tinted Undo for 5 s after an
/// approval, a red "!" with Retry when an action fails.
struct ToastView: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let t = model.toast {
            GlassEffectContainer {
                HStack(spacing: 10) {
                    if t.failed {
                        Image(systemName: "xmark")
                            .font(.scaled(size: 9, weight: .heavy))
                            .foregroundStyle(Color.white)
                            .frame(width: 18, height: 18)
                            .background(Circle().fill(Theme.danger))
                            .accessibilityIdentifier("action-failed")
                    } else if t.action == "Undo" {
                        Image(systemName: "checkmark").font(.scaled(size: 15, weight: .semibold))
                    }
                    Text(t.text).font(.scaled(size: 16, weight: .semibold))
                    if let a = t.action {
                        Button(a) {
                            t.onAction?()
                            model.toast = nil
                        }
                        .buttonStyle(.pillPrimary)
                        .accessibilityIdentifier("toast-action")
                    }
                }
                .foregroundStyle(Theme.text)
                .padding(.leading, 18)
                .padding(.trailing, t.action == nil ? 18 : 7)
                .frame(height: 50)
                .glassEffect(.regular, in: .capsule)
            }
            .padding(.bottom, 100)
            .region("toast")
            .transition(.scale(scale: 0.9).combined(with: .opacity))
            .id(t.id)
        }
    }
}

struct EmptyState: View {
    let title: String

    var body: some View {
        Text(title)
            .font(Theme.F.body)
            .foregroundStyle(Theme.text3)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .padding(40)
            .accessibilityIdentifier("empty")
    }
}

/// A section label: 13 pt semibold secondary, sentence case, 8 pt above its group; an optional action on the right.
struct Header: View {
    let text: String
    var action: String?
    var perform: (() -> Void)?

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(text)
                .font(Theme.F.header)
                .foregroundStyle(Theme.text2)
            Spacer(minLength: 8)
            if let action, let perform {
                Button(action, action: perform)
                    .font(.scaled(size: 13, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("header-\(action.lowercased().replacingOccurrences(of: " ", with: "-"))")
            }
        }
        .padding(.horizontal, 4)
        .padding(.bottom, 8)
    }
}

/// A grouped section like the boards': a flat gray rounded block, rows split by hairlines, no borders.
struct Group2<Content: View>: View {
    var head: String?
    var action: String?
    var perform: (() -> Void)?
    @Environment(\.groupFill) private var fill
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let head { Header(text: head, action: action, perform: perform) }
            VStack(spacing: 0) {
                content
            }
            .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(fill ?? Theme.group))
            .clipShape(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// One row of a group: a title (and a line under it), then a value or control, and a chevron when it opens something.
struct Cell<Right: View>: View {
    var label: String
    var sub = ""
    var mono = false
    var bold = false
    var chevron = false
    var action: (() -> Void)?
    @ViewBuilder var right: Right

    var body: some View {
        let row = HStack(spacing: Theme.mac ? 10 : 14) {
            VStack(alignment: .leading, spacing: 1) {
                Text(label)
                    .font(mono ? Theme.F.monoBody : bold ? Theme.F.headline : Theme.F.body)
                    .foregroundStyle(Theme.text)
                    .lineLimit(1)
                    .truncationMode(.tail)
                if !sub.isEmpty {
                    Text(sub)
                        .font(Theme.F.sub)
                        .foregroundStyle(Theme.text2)
                        .lineLimit(1)
                }
            }
            .padding(.vertical, Theme.mac ? 6 : 10)
            Spacer(minLength: 8)
            right
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
            if chevron || action != nil {
                Image(systemName: "chevron.right")
                    .font(.scaled(size: Theme.mac ? 11 : 14, weight: .semibold))
                    .foregroundStyle(Theme.text3)
            }
        }
        .padding(.horizontal, Theme.S.cell)
        .frame(minHeight: Theme.S.cellHeight)
        .contentShape(Rectangle())
        if let action {
            Button(action: action) { row }.buttonStyle(.plain)
        } else {
            row
        }
    }
}

extension Cell {
    init(_ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, chevron: Bool = false,
         action: (() -> Void)? = nil, @ViewBuilder right: () -> Right) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.chevron = chevron
        self.action = action
        self.right = right()
    }
}

extension Cell where Right == Text {
    init(_ label: String, sub: String = "", value: String, mono: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.action = action
        right = Text(value)
    }
}

extension Cell where Right == EmptyView {
    init(_ label: String, sub: String = "", mono: Bool = false, bold: Bool = false, action: (() -> Void)? = nil) {
        self.label = label
        self.sub = sub
        self.mono = mono
        self.bold = bold
        self.action = action
        right = EmptyView()
    }
}

/// A row that picks one value from a menu, the value on the right.
struct PickCell<V: Hashable>: View {
    let label: String
    let selection: Binding<V>
    let options: [(V, String)]
    var id = ""

    var body: some View {
        Cell(label) {
            Picker(label, selection: selection) {
                ForEach(Array(options.enumerated()), id: \.offset) { _, o in Text(o.1).tag(o.0) }
            }
            .labelsHidden()
            .pickerStyle(.menu)
            .tint(Theme.text2)
            .fixedSize()
            .accessibilityIdentifier(id)
        }
    }
}

/// A row with a switch.
struct ToggleCell: View {
    let label: String
    var sub = ""
    let isOn: Binding<Bool>
    var id = ""

    var body: some View {
        Cell(label, sub: sub) {
            BoardSwitch(isOn: isOn)
                .accessibilityRepresentation { Toggle(label, isOn: isOn) }
                .accessibilityIdentifier(id)
        }
    }
}

struct Sep: View {
    var body: some View {
        Rectangle()
            .fill(Theme.mac ? Theme.macLine : Theme.sep)
            .frame(height: 0.5)
            .padding(.leading, Theme.S.cell)
            .padding(.trailing, Theme.mac ? Theme.S.cell : 0)
    }
}

/// The switch: system size, a light track with a dark knob when on, a gray track with a white knob when off.
struct BoardSwitch: View {
    @Binding var isOn: Bool

    var body: some View {
        let w: CGFloat = Theme.mac ? 38 : 51
        let h: CGFloat = Theme.mac ? 22 : 31
        let kw: CGFloat = Theme.mac ? 20 : 27
        let kh: CGFloat = Theme.mac ? 18 : 27
        ZStack(alignment: isOn ? .trailing : .leading) {
            Capsule().fill(isOn ? Theme.onTrack : Theme.offTrack)
            Capsule()
                .fill(isOn ? Theme.bg : Color.white)
                .frame(width: kw, height: kh)
                .shadow(color: .black.opacity(0.25), radius: 3, y: 2)
                .padding(2)
        }
        .frame(width: w, height: h)
        .contentShape(Capsule())
        .onTapGesture { withAnimation(.snappy(duration: 0.2)) { isOn.toggle() } }
    }
}

/// Every Toggle in the app: its label on the leading side, the board switch trailing.
struct BoardToggleStyle: ToggleStyle {
    func makeBody(configuration: Configuration) -> some View {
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
    static var board: BoardToggleStyle { BoardToggleStyle() }
}

/// Capsule buttons. Glass for secondary actions and Deny; tinted glass for primary actions that are not approvals (Run
/// Now, Create, New Project, Open); white Approve on dark, black Approve inside a white needs-you block. Large ones are
/// 50 pt and fill the width on iPhone and iPad; small ones are 36 pt. The Mac keeps 36 and 28 pt and its own fills.
struct PillButtonStyle: ButtonStyle {
    enum Kind { case glass, tinted, approve, approveInk, onWhite, destructive }
    var kind = Kind.glass
    var large = false
    /// Small buttons that share a row equally (Deny and Approve in an Inbox row or a needs-you block).
    var fill = false
    @Environment(\.isEnabled) private var enabled

    init(kind: Kind = .glass, large: Bool = false, fill: Bool = false) {
        self.kind = kind
        self.large = large
        self.fill = fill
    }

    /// The older names: primary is tinted glass, destructive is glass with red text.
    init(primary: Bool, destructive: Bool = false, large: Bool = false) {
        kind = primary ? .tinted : destructive ? .destructive : .glass
        self.large = large
    }

    func makeBody(configuration: Configuration) -> some View {
        let h: CGFloat = large ? (Theme.mac ? Theme.S.button : CGFloat(50).grown) : (Theme.mac ? 28 : CGFloat(40).grown)
        let label = configuration.label
            .font(large ? Theme.F.button : .scaled(size: Theme.mac ? 13 : 15, weight: .semibold))
            .lineLimit(1)
            .padding(.horizontal, large ? 18 : (Theme.mac ? 14 : 16))
            .frame(maxWidth: (large && !Theme.mac) || fill ? .infinity : nil)
            .frame(height: h)
            .foregroundStyle(foreground)
            .contentShape(Capsule())
        Group {
            switch kind {
            case .approve: label.background(Capsule().fill(Theme.needsYou))
            case .approveInk: label.background(Capsule().fill(Theme.ink))
            case .onWhite: label.background(Capsule().fill(Theme.ink.opacity(0.07)))
            case .tinted:
                if Theme.mac { label.background(Capsule().fill(Color.white.opacity(0.17))) } else {
                    label.glassEffect(.regular.tint(Color.white.opacity(0.17)).interactive(), in: .capsule)
                }
            case .glass, .destructive:
                if Theme.mac { label.background(Capsule().fill(Theme.fill3)) } else {
                    label.glassEffect(.regular.interactive(), in: .capsule)
                }
            }
        }
        .opacity(configuration.isPressed ? 0.8 : enabled ? 1 : 0.3)
        .scaleEffect(configuration.isPressed ? 0.97 : 1)
        .animation(.snappy(duration: 0.15), value: configuration.isPressed)
    }

    private var foreground: Color {
        switch kind {
        case .approve, .onWhite: Theme.ink
        case .approveInk: Theme.needsYou
        case .destructive: Theme.danger
        case .glass, .tinted: Theme.text
        }
    }
}

extension ButtonStyle where Self == PillButtonStyle {
    static var pill: PillButtonStyle { PillButtonStyle() }
    static var pillPrimary: PillButtonStyle { PillButtonStyle(kind: .tinted) }
    static var pillDestructive: PillButtonStyle { PillButtonStyle(kind: .destructive) }
    static var pillLarge: PillButtonStyle { PillButtonStyle(large: true) }
    static var pillPrimaryLarge: PillButtonStyle { PillButtonStyle(kind: .tinted, large: true) }
    static var pillDestructiveLarge: PillButtonStyle { PillButtonStyle(kind: .destructive, large: true) }
    static var approve: PillButtonStyle { PillButtonStyle(kind: .approve) }
    static var approveLarge: PillButtonStyle { PillButtonStyle(kind: .approve, large: true) }
    static var approveInk: PillButtonStyle { PillButtonStyle(kind: .approveInk) }
    static var onWhite: PillButtonStyle { PillButtonStyle(kind: .onWhite) }
}

/// A round 44 pt glass button for the navigation bar's own controls (avatar, +, panel, back) where the system bar
/// does not draw one.
struct RoundGlass<Label: View>: View {
    var dot = false
    let action: () -> Void
    @ViewBuilder var label: Label

    var body: some View {
        Button(action: action) {
            label
                .font(.scaled(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .frame(width: 44, height: 44)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .glassEffect(.regular.interactive(), in: .circle)
        .overlay(alignment: .topTrailing) {
            if dot {
                Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                    .overlay(Circle().strokeBorder(Theme.bg3, lineWidth: 2))
                    .padding(.top, 8).padding(.trailing, 9)
                    .accessibilityIdentifier("needs-you-dot")
            }
        }
    }
}

/// The bottom of a full-screen flow: full-width buttons, 20 pt from the sides, 50 pt above the screen's bottom edge.
struct BottomBar<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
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

/// A chip under a message (outputs, answers, decision options) or a repeat choice: a 36 pt capsule on the field fill,
/// lighter when chosen.
struct Chip: View {
    var title: String
    var icon = ""
    var primary = false
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 7) {
                if !icon.isEmpty { Image(systemName: icon).font(.scaled(size: Theme.mac ? 12 : 14)) }
                Text(title).lineLimit(1)
            }
            .font(.scaled(size: Theme.mac ? 13 : 15, weight: .medium))
            .padding(.horizontal, Theme.mac ? 11 : 15)
            .frame(height: Theme.mac ? 28 : 36)
            .foregroundStyle(Theme.text)
            .background(Capsule().fill(primary ? Color.white.opacity(0.2) : (Theme.mac ? Color.white.opacity(0.08) : Theme.field)))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(primary ? .isSelected : [])
    }
}

/// Chips that wrap onto more rows instead of scrolling off the edge.
struct WrapChips: Layout {
    var spacing: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let rows = arrange(width: proposal.width ?? .infinity, subviews)
        let width = rows.map { $0.width }.max() ?? 0
        let height = rows.reduce(0) { $0 + $1.height } + spacing * CGFloat(max(0, rows.count - 1))
        return CGSize(width: proposal.width ?? width, height: height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for row in arrange(width: bounds.width, subviews) {
            var x = bounds.minX
            for i in row.items {
                let size = subviews[i].sizeThatFits(.unspecified)
                subviews[i].place(at: CGPoint(x: x, y: y), proposal: ProposedViewSize(size))
                x += size.width + spacing
            }
            y += row.height + spacing
        }
    }

    private struct Row {
        var items: [Int] = []
        var width: CGFloat = 0
        var height: CGFloat = 0
    }

    private func arrange(width: CGFloat, _ subviews: Subviews) -> [Row] {
        var rows: [Row] = []
        var row = Row()
        for (i, v) in subviews.enumerated() {
            let size = v.sizeThatFits(.unspecified)
            if !row.items.isEmpty, row.width + spacing + size.width > width {
                rows.append(row)
                row = Row()
            }
            row.width += (row.items.isEmpty ? 0 : spacing) + size.width
            row.height = max(row.height, size.height)
            row.items.append(i)
        }
        if !row.items.isEmpty { rows.append(row) }
        return rows
    }
}

struct FlowChips<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        ScrollView(.horizontal, showsIndicators: false) {
            HStack(spacing: 8) { content }
        }
        .scrollClipDisabled()
    }
}

/// A count badge: white with black digits, the only badge in the app (the Inbox and the sidebar's Inbox row).
struct Badge: View {
    let count: Int
    var small = false

    var body: some View {
        Text("\(count)")
            .font(.scaled(size: small ? 11 : 13, weight: .bold))
            .monospacedDigit()
            .foregroundStyle(Theme.ink)
            .padding(.horizontal, small ? 5 : 6)
            .frame(minWidth: small ? 18 : 22, minHeight: small ? 18 : 22)
            .background(Capsule().fill(Theme.needsYou))
            .contentTransition(.numericText(value: Double(count)))
            .animation(.snappy(duration: 0.25), value: count)
    }
}

/// A small blurred tag on a screen: LIVE, YOU, or what the agent is doing.
struct ScreenTag: View {
    let text: String
    var dot = false

    var body: some View {
        HStack(spacing: 5) {
            if dot { Circle().fill(Color.white).frame(width: 6, height: 6) }
            Text(text).font(.scaled(size: dot ? 11 : 12, weight: dot ? .semibold : .medium)).lineLimit(1)
        }
        .foregroundStyle(.white)
        .padding(.horizontal, dot ? 8 : 10)
        .frame(height: dot ? 22 : 26)
        .background(Capsule().fill(Color(red: 30 / 255, green: 30 / 255, blue: 32 / 255).opacity(0.6)))
        .background(.ultraThinMaterial, in: Capsule())
    }
}

/// The one segmented control (Schedules, Machines, the project panel, filters): a 40 pt capsule track, the chosen
/// segment a white 18% fill (never white), a selection tick on change. Glass on a screen, the field fill in a sheet.
struct Segments<T: Hashable & CustomStringConvertible>: View {
    let options: [T]
    @Binding var value: T
    var id = "filter"
    @Environment(\.inSheet) private var inSheet
    @Namespace private var knob

    var body: some View {
        let row = HStack(spacing: 0) {
            ForEach(options, id: \.self) { o in
                Button {
                    withAnimation(.snappy(duration: 0.25)) { value = o }
                } label: {
                    Text(o.description)
                        .font(.scaled(size: 14, weight: .semibold))
                        .foregroundStyle(value == o ? Theme.text : Theme.text2)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .background {
                            if value == o {
                                Capsule().fill(Color.white.opacity(0.18))
                                    .overlay(Capsule().strokeBorder(LinearGradient(colors: [Color.white.opacity(0.18), .clear], startPoint: .top, endPoint: .center), lineWidth: 1))
                                    .matchedGeometryEffect(id: "knob", in: knob)
                            }
                        }
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(value == o ? .isSelected : [])
                .accessibilityIdentifier("\(id)-\(o.description.lowercased())")
            }
        }
        .padding(3)
        .frame(height: CGFloat(40).grown)
        #if os(iOS)
        .sensoryFeedback(.selection, trigger: value)
        #endif
        if inSheet || Theme.mac {
            row.background(Capsule().fill(Theme.field))
        } else {
            row.glassEffect(.regular, in: .capsule)
        }
    }
}

extension View {
    /// The board's segmented filters (All / Working / Done) under the title.
    func filterBar<T: Hashable & CustomStringConvertible>(_ options: [T], _ value: Binding<T>, shown: Bool = true) -> some View {
        safeAreaInset(edge: .top, spacing: 0) {
            if shown {
                Segments(options: options, value: value)
                    .padding(.horizontal, Theme.S.edge)
                    .padding(.bottom, 8)
                    .frame(maxWidth: Theme.mac ? 420 : .infinity)
            }
        }
    }
}

extension View {
    /// Names a screen or region for the UI tests. An identifier on a container would rename every control inside it,
    /// so debug builds carry the name on a one-point marker in the corner instead; release builds carry nothing.
    @ViewBuilder
    func region(_ id: String) -> some View {
        #if DEBUG
        overlay(alignment: .topLeading) {
            Color.clear
                .frame(width: 1, height: 1)
                .accessibilityElement()
                .accessibilityLabel(id)
                .accessibilityIdentifier(id)
        }
        #else
        self
        #endif
    }
}

/// A Form or List section drawn like the boards' groups: flat gray rows, hairlines, a sentence-case header.
struct Sec<Content: View>: View {
    var head: String?
    @Environment(\.groupFill) private var fill
    @ViewBuilder var content: Content

    init(_ head: String? = nil, @ViewBuilder content: () -> Content) {
        self.head = head
        self.content = content()
    }

    var body: some View {
        Section {
            content
        } header: {
            if let head {
                Text(head)
                    .font(Theme.F.header)
                    .foregroundStyle(Theme.text2)
                    .textCase(nil)
            }
        }
        .listRowBackground(fill ?? Theme.group)
        .listRowSeparatorTint(Theme.mac ? Theme.macLine : Theme.sep)
    }
}

extension View {
    /// A grouped Form or List on the boards' gray, with their row height and section spacing.
    func boardForm() -> some View {
        formStyle(.grouped)
            .screen()
            .tint(Theme.text2)
            .environment(\.defaultMinListRowHeight, Theme.S.cellHeight)
            #if os(iOS)
            .listSectionSpacing(Theme.S.section)
            #endif
    }
}

extension Color {
    /// A color from "#RRGGBB" (design/icons.json palette).
    init(hex: String) {
        let v = UInt32(hex.trimmingCharacters(in: CharacterSet(charactersIn: "#")), radix: 16) ?? 0xA1A1AA
        self.init(red: Double((v >> 16) & 0xFF) / 255, green: Double((v >> 8) & 0xFF) / 255, blue: Double(v & 0xFF) / 255)
    }
}

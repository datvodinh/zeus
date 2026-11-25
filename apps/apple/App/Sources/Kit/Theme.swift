import ClientKit
import SwiftUI
import Tokens

/// The native boards' values (design/tokens.json, group native). Content is flat gray; glass is for chrome only.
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
    }

    enum S {
        static let edge = Tokens.nativeSpaceEdge
        static let cell = Theme.mac ? Tokens.nativeSpaceMacCell : Tokens.nativeSpaceCell
        static let cellHeight = Theme.mac ? Tokens.nativeSpaceMacCellHeight : Tokens.nativeSpaceCellHeight
        static let section = Theme.mac ? CGFloat(18) : Tokens.nativeSpaceSection
        static let header = Theme.mac ? CGFloat(6) : Tokens.nativeSpaceHeader
        static let cardGap = Tokens.nativeSpaceCardGap
        static let button = Theme.mac ? Tokens.nativeSpaceMacButton : Tokens.nativeSpaceButton
        static let ctaSide = Tokens.nativeSpaceCtaSide
        /// Space under the bottom button: 50 from the screen edge, less the home indicator's safe area.
        static let ctaBottom = Theme.mac ? CGFloat(20) : Tokens.nativeSpaceCtaBottom - 34
    }

    /// The type ramp: iOS sizes from the boards, Mac sizes from the Mac boards.
    enum F {
        static let largeTitle = Font.system(size: 34, weight: .bold)
        static let title1 = Font.system(size: 28, weight: .bold)
        static let title2 = Font.system(size: 22, weight: .bold)
        static let title3 = Font.system(size: Theme.mac ? 15 : 20, weight: .semibold)
        static let sectionTitle = Font.system(size: Theme.mac ? 13 : 20, weight: Theme.mac ? .semibold : .bold)
        static let headline = Font.system(size: Theme.mac ? 13 : 17, weight: .semibold)
        static let body = Font.system(size: Theme.mac ? 13 : 17)
        static let callout = Font.system(size: Theme.mac ? 13 : 16)
        static let sub = Font.system(size: Theme.mac ? 12 : 15)
        static let footnote = Font.system(size: Theme.mac ? 12 : 13)
        static let caption = Font.system(size: Theme.mac ? 11 : 12)
        static let caption2 = Font.system(size: 11, weight: .semibold)
        static let header = Font.system(size: 13, weight: Theme.mac ? .semibold : .regular)
        static let mono = Font.system(size: Theme.mac ? 12.5 : 15, design: .monospaced)
        static let monoBody = Font.system(size: Theme.mac ? 13 : 17, design: .monospaced)
        static let chat = Font.system(size: Theme.mac ? 14 : 17)
        static let bubble = Font.system(size: Theme.mac ? 14 : 16)
        static let cardTitle = Font.system(size: Theme.mac ? 13 : 15, weight: .semibold)
        static let cardMeta = Font.system(size: Theme.mac ? 12 : 13)
        static let rowTitle = Font.system(size: Theme.mac ? 14 : 16, weight: .semibold)
        static let button = Font.system(size: Theme.mac ? 14 : 17, weight: Theme.mac ? .medium : .semibold)
        static let chip = Font.system(size: Theme.mac ? 13 : 15)
        static let inboxMeta = Font.system(size: Theme.mac ? 12 : 15)
        static let inboxAction = Font.system(size: Theme.mac ? 14 : 19, weight: .semibold)
        static let inboxActionMono = Font.system(size: Theme.mac ? 12.5 : 16, weight: .medium, design: .monospaced)
        static let heroLabel = Font.system(size: 13, weight: .semibold)
        static let heroAmount = Font.system(size: Theme.mac ? 64 : 56, weight: .bold)
        static let heroCommand = Font.system(size: Theme.mac ? 28 : 24, weight: .semibold, design: .monospaced)
        static let heroWhat = Font.system(size: Theme.mac ? 17 : 19, weight: .semibold)
        static let heroMeta = Font.system(size: Theme.mac ? 13 : 15)
        static let code = Font.system(size: Theme.mac ? 12.5 : 14, design: .monospaced)
        static let tool = Font.system(size: Theme.mac ? 13 : 14)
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

    /// Large title on iOS; nothing on the Mac.
    func largeTitle() -> some View {
        #if os(iOS)
        modifier(LargeTitle())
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

#if os(iOS)
/// Large titles on iPhone tab roots and lists; iPad uses the inline toolbar title, as the Mac does.
private struct LargeTitle: ViewModifier {
    @Environment(\.horizontalSizeClass) private var size

    func body(content: Content) -> some View {
        content.navigationBarTitleDisplayMode(size == .regular ? .inline : .large)
    }
}
#endif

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

struct ToastView: View {
    @Environment(AppModel.self) private var model

    var body: some View {
        if let t = model.toast {
            HStack(spacing: 10) {
                if t.failed {
                    Text("!")
                        .font(.system(size: 13, weight: .heavy))
                        .foregroundStyle(Color.white)
                        .frame(width: 16, height: 16)
                        .background(Circle().fill(Theme.danger))
                        .accessibilityIdentifier("action-failed")
                }
                Text(t.text).font(.system(size: 15, weight: .medium))
                if let a = t.action {
                    Button(a) {
                        t.onAction?()
                        model.toast = nil
                    }
                    .font(.system(size: 15, weight: .semibold))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 14)
                    .frame(height: 32)
                    .background(Capsule().fill(Theme.fill3))
                    .buttonStyle(.plain)
                    .accessibilityIdentifier("toast-action")
                }
            }
            .padding(.leading, 18)
            .padding(.trailing, t.action == nil ? 18 : 8)
            .frame(height: 48)
            .glassEffect(.regular, in: .capsule)
            .padding(.bottom, 96)
            .region("toast")
            .transition(.move(edge: .bottom).combined(with: .opacity))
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

/// A section header: 13 pt secondary, sentence case.
struct Header: View {
    let text: String

    var body: some View {
        Text(text)
            .font(Theme.F.header)
            .foregroundStyle(Theme.text2)
            .padding(.leading, Theme.mac ? 4 : 16)
            .padding(.bottom, Theme.S.header)
    }
}

/// A grouped section like the boards': a flat gray rounded block, rows split by hairlines, no borders.
struct Group2<Content: View>: View {
    var head: String?
    @Environment(\.groupFill) private var fill
    @ViewBuilder var content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let head { Header(text: head) }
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
            .padding(.vertical, Theme.mac ? 6 : 11)
            Spacer(minLength: 8)
            right
                .font(Theme.F.body)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
            if chevron || action != nil {
                Image(systemName: "chevron.right")
                    .font(.system(size: Theme.mac ? 11 : 14, weight: .semibold))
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

/// The boards' switch: a gray track, white when on with a black knob.
struct BoardSwitch: View {
    @Binding var isOn: Bool

    var body: some View {
        let w: CGFloat = Theme.mac ? 38 : 63
        let h: CGFloat = Theme.mac ? 22 : 28
        let kw: CGFloat = Theme.mac ? 20 : 37
        let kh: CGFloat = Theme.mac ? 18 : 24
        ZStack(alignment: isOn ? .trailing : .leading) {
            Capsule().fill(isOn ? Color.white : Theme.fill)
            Capsule()
                .fill(isOn ? Color.black : Color.white)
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

/// Capsule buttons: primary white on black, secondary gray, destructive gray with red text. Large ones fill the width
/// on iPhone and iPad (52 pt) and size to their label on the Mac (36 pt).
struct PillButtonStyle: ButtonStyle {
    var primary = false
    var destructive = false
    var large = false
    @Environment(\.isEnabled) private var enabled

    func makeBody(configuration: Configuration) -> some View {
        let h: CGFloat = large ? Theme.S.button : (Theme.mac ? 28 : 34)
        configuration.label
            .font(large ? Theme.F.button : .system(size: Theme.mac ? 13 : 15, weight: .semibold))
            .lineLimit(1)
            .padding(.horizontal, large ? 18 : (Theme.mac ? 14 : 16))
            .frame(maxWidth: large && !Theme.mac ? .infinity : nil)
            .frame(height: h)
            .foregroundStyle(primary ? Color.black : destructive ? Theme.danger : Theme.text)
            .background(Capsule().fill(primary ? Color.white : Theme.fill3))
            .contentShape(Capsule())
            .opacity(configuration.isPressed ? 0.75 : enabled ? 1 : 0.4)
    }
}

extension ButtonStyle where Self == PillButtonStyle {
    static var pill: PillButtonStyle { PillButtonStyle() }
    static var pillPrimary: PillButtonStyle { PillButtonStyle(primary: true) }
    static var pillDestructive: PillButtonStyle { PillButtonStyle(destructive: true) }
    static var pillLarge: PillButtonStyle { PillButtonStyle(large: true) }
    static var pillPrimaryLarge: PillButtonStyle { PillButtonStyle(primary: true, large: true) }
    static var pillDestructiveLarge: PillButtonStyle { PillButtonStyle(destructive: true, large: true) }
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

/// A chip under a message (outputs, answers, decision options).
struct Chip: View {
    var title: String
    var icon = ""
    var primary = false
    var action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 7) {
                if !icon.isEmpty { Image(systemName: icon).font(.system(size: Theme.mac ? 12 : 14)) }
                Text(title).lineLimit(1)
            }
            .font(Theme.F.chip)
            .padding(.horizontal, Theme.mac ? 11 : 13)
            .frame(height: Theme.mac ? 28 : 34)
            .foregroundStyle(primary ? Color.black : Theme.text)
            .background(Capsule().fill(primary ? Color.white : (Theme.mac ? Color.white.opacity(0.08) : Theme.bg3)))
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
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

/// The red count badge.
struct Badge: View {
    let count: Int
    var small = false

    var body: some View {
        Text("\(count)")
            .font(.system(size: small ? 11 : 13, weight: .semibold))
            .monospacedDigit()
            .foregroundStyle(.white)
            .padding(.horizontal, small ? 5 : 6)
            .frame(minWidth: small ? 18 : 22, minHeight: small ? 18 : 22)
            .background(Capsule().fill(Theme.danger))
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
            Text(text).font(.system(size: dot ? 11 : 12, weight: dot ? .semibold : .medium)).lineLimit(1)
        }
        .foregroundStyle(.white)
        .padding(.horizontal, dot ? 8 : 10)
        .frame(height: dot ? 22 : 26)
        .background(Capsule().fill(Color(red: 30 / 255, green: 30 / 255, blue: 32 / 255).opacity(0.6)))
        .background(.ultraThinMaterial, in: Capsule())
    }
}

/// A segmented control as drawn on the boards (gray track, lifted selection).
struct Segments<T: Hashable & CustomStringConvertible>: View {
    let options: [T]
    @Binding var value: T

    var body: some View {
        HStack(spacing: 0) {
            ForEach(options, id: \.self) { o in
                Button {
                    withAnimation(.snappy(duration: 0.2)) { value = o }
                } label: {
                    Text(o.description)
                        .font(.system(size: 14, weight: .medium))
                        .foregroundStyle(Theme.text)
                        .frame(maxWidth: .infinity, maxHeight: .infinity)
                        .background {
                            if value == o {
                                Capsule().fill(Theme.bg4).shadow(color: .black.opacity(0.3), radius: 4, y: 2)
                            }
                        }
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(value == o ? .isSelected : [])
                .accessibilityIdentifier("filter-\(o.description.lowercased())")
            }
        }
        .padding(2)
        .frame(height: 36)
        .background(Capsule().fill(Theme.fill4))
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

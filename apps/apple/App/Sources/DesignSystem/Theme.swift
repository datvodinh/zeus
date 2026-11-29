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
    /// The cover terminal's ground, and the five tones of the generated art (covers use the first four).
    static let terminal = Tokens.nativeColorTerminal
    static let art = [Tokens.nativeColorArt1, Tokens.nativeColorArt2, Tokens.nativeColorArt3, Tokens.nativeColorArt4, Tokens.nativeColorArt5]
    /// Text bars on the white plate in the Inbox's empty scene.
    static let artPlateLine = Tokens.nativeColorArtPlateLine
    static let macInspector = Tokens.nativeColorMacInspector
    static let macGroup = Tokens.nativeColorMacGroup
    static let macRowOn = Tokens.nativeColorMacRowOn
    static let macLine = Tokens.nativeColorMacLine
    static let screenPage = Color(red: 0.949, green: 0.949, blue: 0.969)
    /// The only white surface: what needs you. Ink is the text on it.
    static let needsYou = Tokens.nativeColorNeedsYou
    static let ink = Tokens.nativeColorInk
    /// Search fields and chips.
    static let field = Tokens.nativeColorFill3
    static let onTrack = Tokens.nativeColorSwitchOn
    static let offTrack = Tokens.nativeColorSwitchOff

    /// A group's fill: bg2 on screens, bg3 inside sheets.
    static let group = bg2

    /// A card's fill.
    static let card = bg2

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
    /// Projects covers: two columns 132 tall, or one column 180 tall from `.xxxLarge` text up.
    static var coverHeight: CGFloat { TextScale.shared.roomy ? 180 : CGFloat(132).grown }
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

    /// The first Mac boards' compact sizes. Retired: the Mac draws the iPhone kit at 0.9 (mac-spec v1.0, `TextScale`),
    /// so this is off on every platform and each branch on it goes when its file is next edited.
    static let mac = false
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

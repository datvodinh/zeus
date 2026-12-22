import AppRules
import SwiftUI
import Tokens

/// The iPhone design system (design/tokens.json, group native): flat gray content, Liquid Glass on what you touch,
/// the accent only for what waits for you and the one main action, SF Pro for words and Geist Mono for numbers that
/// change, commands and code. Every color has a dark and a light value and the mode on screen picks; this file, the
/// generated tokens and `Tokens/Palette.swift` are the only places a color value is written (the Swift lint keeps
/// `.white`, `.black` and `Color(red:)` out of every other file).
public enum Theme {
    #if os(iOS)
        /// iPhone and iPad: a true black page in dark and a soft gray one under white cards in light (design system 02).
        public static let bg = Color(light: Tokens.nativeLightPhoneBg, dark: Tokens.nativeColorPhoneBg)
        public static let bg2 = Color(light: Tokens.nativeLightPhoneBg2, dark: Tokens.nativeColorPhoneBg2)
        public static let bg3 = Color(light: Tokens.nativeLightPhoneBg3, dark: Tokens.nativeColorPhoneBg3)
        public static let bg4 = Color(light: Tokens.nativeLightPhoneBg4, dark: Tokens.nativeColorPhoneBg4)
    #else
        public static let bg = Color(light: Tokens.nativeLightBg, dark: Tokens.nativeColorBg)
        public static let bg2 = Color(light: Tokens.nativeLightBg2, dark: Tokens.nativeColorBg2)
        public static let bg3 = Color(light: Tokens.nativeLightBg3, dark: Tokens.nativeColorBg3)
        public static let bg4 = Color(light: Tokens.nativeLightBg4, dark: Tokens.nativeColorBg4)
    #endif
    public static let text = Color(light: Tokens.nativeLightText, dark: Tokens.nativeColorText)
    public static let text2 = Color(light: Tokens.nativeLightText2, dark: Tokens.nativeColorText2)
    public static let text3 = Color(light: Tokens.nativeLightText3, dark: Tokens.nativeColorText3)
    public static let text4 = Color(light: Tokens.nativeLightText4, dark: Tokens.nativeColorText4)
    public static let sep = Color(light: Tokens.nativeLightSep, dark: Tokens.nativeColorSep)
    public static let fill = Color(light: Tokens.nativeLightFill, dark: Tokens.nativeColorFill)
    public static let fill3 = Color(light: Tokens.nativeLightFill3, dark: Tokens.nativeColorFill3)
    public static let fill4 = Color(light: Tokens.nativeLightFill4, dark: Tokens.nativeColorFill4)
    public static let danger = Color(light: Tokens.nativeLightDanger, dark: Tokens.nativeColorDanger)
    public static let code = Color(light: Tokens.nativeLightCode, dark: Tokens.nativeColorCode)
    /// The cover terminal's ground, and the five tones of the generated art (covers use the first four).
    public static let terminal = Color(light: Tokens.nativeLightTerminal, dark: Tokens.nativeColorTerminal)
    public static let art = [
        Color(light: Tokens.nativeLightArt1, dark: Tokens.nativeColorArt1), Color(light: Tokens.nativeLightArt2, dark: Tokens.nativeColorArt2),
        Color(light: Tokens.nativeLightArt3, dark: Tokens.nativeColorArt3), Color(light: Tokens.nativeLightArt4, dark: Tokens.nativeColorArt4),
        Color(light: Tokens.nativeLightArt5, dark: Tokens.nativeColorArt5)
    ]
    /// The six grays an artifact's chart gives its series, in order (chart-1 to chart-6).
    public static let chart = [
        Color(light: Tokens.nativeLightChart1, dark: Tokens.nativeColorChart1), Color(light: Tokens.nativeLightChart2, dark: Tokens.nativeColorChart2),
        Color(light: Tokens.nativeLightChart3, dark: Tokens.nativeColorChart3), Color(light: Tokens.nativeLightChart4, dark: Tokens.nativeColorChart4),
        Color(light: Tokens.nativeLightChart5, dark: Tokens.nativeColorChart5), Color(light: Tokens.nativeLightChart6, dark: Tokens.nativeColorChart6)
    ]
    /// Text bars on the white plate in the Inbox's empty scene.
    public static let artPlateLine = Color(light: Tokens.nativeLightArtPlateLine, dark: Tokens.nativeColorArtPlateLine)
    /// Git's state marks (design system 55), and a diff's lines. Counts are never colored.
    public static let gitOpen = Color(light: Tokens.nativeLightGitOpen, dark: Tokens.nativeColorGitOpen)
    public static let gitMerged = Color(light: Tokens.nativeLightGitMerged, dark: Tokens.nativeColorGitMerged)
    public static let gitClosed = Color(light: Tokens.nativeLightGitClosed, dark: Tokens.nativeColorGitClosed)
    public static let diffAdded = Color(light: Tokens.nativeLightDiffAdded, dark: Tokens.nativeColorDiffAdded)
    public static let diffRemoved = Color(light: Tokens.nativeLightDiffRemoved, dark: Tokens.nativeColorDiffRemoved)
    public static let macInspector = Color(light: Tokens.nativeLightMacInspector, dark: Tokens.nativeColorMacInspector)
    public static let macGroup = Color(light: Tokens.nativeLightMacGroup, dark: Tokens.nativeColorMacGroup)
    public static let macRowOn = Color(light: Tokens.nativeLightMacRowOn, dark: Tokens.nativeColorMacRowOn)
    public static let macLine = Color(light: Tokens.nativeLightMacLine, dark: Tokens.nativeColorMacLine)
    /// The page of a drawn stand-in screen (a picture of a web page): content, so it is the same in both modes.
    public static let screenPage = Color(red: 0.949, green: 0.949, blue: 0.969)
    /// The accent: what waits for you, the one main button of a screen, Send with something to send and the
    /// recommended row. White in dark and near-black in light unless the person chose a color (Account > Appearance).
    /// Never a state, a second action, a toggle, text or anything destructive (design system, Accent rule).
    public static var accent: Color { Appearance.shared.accent.fill }
    /// Text and glyphs on the accent.
    public static let onAccent = AccentChoice.onFill
    /// Tinted glass: second actions, small buttons and a capsule that marks a state that is on. Never the accent.
    public static let tint = Color(light: Tokens.nativeLightTint, dark: Tokens.nativeColorTint)
    /// The dim behind a sheet or a held message.
    public static let dim = Color(light: Tokens.nativeLightDim, dark: Tokens.nativeColorDim)
    /// A soft shadow under something that floats. On the white page of light mode a third of it is enough: the full
    /// black that lifts a panel off dark gray would smudge white.
    public static let shadow = Color(light: Tokens.nativeLightShadow.opacity(0.32), dark: Tokens.nativeColorShadow)
    /// Liquid Glass for bars, menus and floating panels. In light it carries a breath of gray (5%, far under the
    /// 20% the design system allows), so glass has an edge on a white page instead of vanishing into it; in dark it
    /// is the system's glass untouched.
    public static var glass: Glass { .regular.tint(glassTint) }
    static let glassTint = Color(light: Tokens.nativeLightOverlay.opacity(0.05), dark: Tokens.nativeColorOverlay.opacity(0))
    /// Liquid Glass for a small control floating over the feed (the scroll-to-bottom arrow): the page's color at half
    /// strength under the glass keeps its glyph readable over a white bubble as well as the page.
    public static var glassOverContent: Glass { .regular.tint(bg.opacity(0.55)) }
    /// A mask's opaque part (only its alpha is used).
    public static let mask = Tokens.nativeColorShadow
    /// The page beside a picture in Full Screen, and text on it: dark in both modes.
    public static let alwaysBg = Tokens.nativeColorAlwaysBg
    public static let alwaysText = Tokens.nativeColorAlwaysText
    /// Text over a live picture's own scrim (a tag on a screen): light in both modes, because the scrim is dark.
    public static let onPicture = Tokens.nativeColorAlwaysText
    /// The scrim under a tag on a live picture.
    public static let pictureScrim = Tokens.nativeColorAlwaysBg.opacity(0.6)
    /// The × on the failed mark: white in dark, the page color in light.
    public static let onDanger = Color(light: Tokens.nativeLightBg, dark: Tokens.nativeColorSwitchKnobOff)
    /// A switch's knob, on and off.
    public static let knobOn = Color(light: Tokens.nativeLightSwitchKnob, dark: Tokens.nativeColorSwitchKnob)
    public static let knobOff = Color(light: Tokens.nativeLightSwitchKnobOff, dark: Tokens.nativeColorSwitchKnobOff)

    /// A project's own icon color (design/icons.json): data, not a theme color.
    public static func icon(_ hex: String?) -> Color { Color(hex: hex ?? "#A1A1AA") }

    /// A faint fill over the page: white at `n` in dark, black at half of `n` in light (wells, the + and mic circles,
    /// chips, tracks). `Theme.overlay(0.07)` is the sheet well.
    public static func overlay(_ n: Double) -> Color {
        Color(light: Tokens.nativeLightOverlay.opacity(n / 2), dark: Tokens.nativeColorOverlay.opacity(n))
    }

    /// The chosen segment of a page's tabs on their opaque bg2 track: the system gray's step above the track in dark,
    /// a clear gray in light, so the choice reads at a glance with nothing behind showing through.
    public static let segmentOn = overlay(0.28)

    /// Search fields and chips.
    public static let field = Color(light: Tokens.nativeLightFill3, dark: Tokens.nativeColorFill3)
    public static let onTrack = Color(light: Tokens.nativeLightSwitchOn, dark: Tokens.nativeColorSwitchOn)
    public static let offTrack = Color(light: Tokens.nativeLightSwitchOff, dark: Tokens.nativeColorSwitchOff)

    /// A group's fill: bg2 on screens, bg3 inside sheets.
    public static let group = bg2

    /// A card's fill.
    public static let card = bg2

    public enum R {
        public static let group = Theme.mac ? Tokens.nativeRadiusMacGroup : Tokens.nativeRadiusGroup
        public static let card = Theme.mac ? Tokens.nativeRadiusMacCard : Tokens.nativeRadiusCard
        public static let threadCard = Theme.mac ? CGFloat(18) : Tokens.nativeRadiusThreadCard
        public static let screen = Tokens.nativeRadiusScreen
        public static let face = Tokens.nativeRadiusFace
        public static let tool = Tokens.nativeRadiusTool
        public static let bubble = Tokens.nativeRadiusBubble
        public static let code = Theme.mac ? Tokens.nativeRadiusMacGroup : Tokens.nativeRadiusCode
        public static let macRow = Tokens.nativeRadiusMacRow
        /// Anything inside a card: thumbnails, code, key-value rows.
        public static let inner = Tokens.nativeRadiusInner
        /// A sheet inset 8 pt from the 56 pt device corner.
        public static let sheet = Tokens.nativeRadiusSheet
        public static let composer = Tokens.nativeRadiusComposer
    }

    public enum S {
        public static let edge = Tokens.nativeSpaceEdge
        public static let cell = Theme.mac ? Tokens.nativeSpaceMacCell : Tokens.nativeSpaceCell
        public static var cellHeight: CGFloat { Theme.mac ? Tokens.nativeSpaceMacCellHeight : Tokens.nativeSpaceCellHeight.grown }
        public static let section = Theme.mac ? CGFloat(18) : Tokens.nativeSpaceSection
        public static let header = Theme.mac ? CGFloat(6) : Tokens.nativeSpaceHeader
        public static let cardGap = Tokens.nativeSpaceCardGap
        public static let button = Theme.mac ? Tokens.nativeSpaceMacButton : Tokens.nativeSpaceButton
        public static let ctaSide = Tokens.nativeSpaceCtaSide
        /// Space under the bottom button: 50 from the screen edge, less the home indicator's safe area.
        public static let ctaBottom = Theme.mac ? CGFloat(20) : Tokens.nativeSpaceCtaBottom - 34
    }

    /// The type ramp: iOS sizes from the boards, Mac sizes from the Mac boards.
    /// Projects covers: two columns 132 tall, or one column 180 tall from `.xxxLarge` text up.
    public static var coverHeight: CGFloat { TextScale.shared.roomy ? 180 : CGFloat(132).grown }
    public static var coverColumns: [GridItem] {
        TextScale.shared.roomy ? [GridItem(.flexible())] : [GridItem(.flexible(), spacing: 12), GridItem(.flexible())]
    }

    /// Deny and Approve: side by side, or stacked 8 apart from `.xxxLarge` text up.
    public static var pair: AnyLayout {
        TextScale.shared.roomy ? AnyLayout(VStackLayout(spacing: 8)) : AnyLayout(HStackLayout(spacing: 10))
    }

    /// The one size of chat text, before the Text size setting: 17 on iPhone (Dat, 2026-12-21: 21 read "very big"),
    /// 21 on an iPad's desk, or the size that draws 15 in the Mac's window (design system, Scale).
    public static var chatSize: CGFloat {
        switch TextScale.shared.scale {
        case .mac: CGFloat((Sizes.macChat / Sizes.mac.factor).rounded())
        case .phone: 17
        case .desk: 21
        }
    }

    /// A thread's or a pull request's name on its pill in a line of chat text: four points under the words.
    public static var pillSize: CGFloat { TextScale.shared.scale == .phone ? 14 : 17 }

    public enum F {
        public static var largeTitle: Font { Font.scaled(size: 34, weight: .bold) }
        public static var title1: Font { Font.scaled(size: 28, weight: .bold) }
        public static var title2: Font { Font.scaled(size: 22, weight: .bold) }
        public static var title3: Font { Font.scaled(size: Theme.mac ? 15 : 20, weight: .semibold) }
        public static var sectionTitle: Font { Font.scaled(size: Theme.mac ? 13 : 20, weight: Theme.mac ? .semibold : .bold) }
        public static var headline: Font { Font.scaled(size: Theme.mac ? 13 : 17, weight: .semibold) }
        public static var body: Font { Font.scaled(size: Theme.mac ? 13 : 17) }
        public static var callout: Font { Font.scaled(size: Theme.mac ? 13 : 16) }
        public static var sub: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        public static var footnote: Font { Font.scaled(size: Theme.mac ? 12 : 13) }
        public static var caption: Font { Font.scaled(size: Theme.mac ? 11 : 12) }
        public static var caption2: Font { Font.scaled(size: 11, weight: .semibold) }
        public static var header: Font { Font.scaled(size: 13, weight: .semibold) }
        public static var mono: Font { Font.scaled(size: Theme.mac ? 12.5 : 15, design: .monospaced) }
        public static var monoBody: Font { Font.scaled(size: Theme.mac ? 13 : 17, design: .monospaced) }
        /// Chat text is one size everywhere: the coordinator's and an agent's words, your message, the composer.
        public static var chat: Font { Font.scaled(size: Theme.chatSize) }
        public static var bubble: Font { Font.scaled(size: Theme.chatSize) }
        /// Card and row names, status lines, section labels and tab labels.
        public static var name: Font { Font.scaled(size: Theme.mac ? 13 : 17, weight: .semibold) }
        public static var status: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        public static var section: Font { Font.scaled(size: 13, weight: .semibold) }
        public static var ask: Font { Font.scaled(size: Theme.mac ? 15 : 19, weight: .semibold) }
        public static var action: Font { Font.scaled(size: Theme.mac ? 15 : 21, weight: .semibold) }
        public static var amount: Font { Theme.mono(Theme.mac ? 36 : 48, .semibold) }
        public static var agendaTime: Font { Theme.mono(Theme.mac ? 14 : 17, .medium) }
        public static var cardTitle: Font { Font.scaled(size: Theme.mac ? 13 : 15, weight: .semibold) }
        public static var cardMeta: Font { Font.scaled(size: Theme.mac ? 12 : 13) }
        public static var rowTitle: Font { Font.scaled(size: Theme.mac ? 14 : 16, weight: .semibold) }
        public static var button: Font { Font.scaled(size: Theme.mac ? 14 : 16, weight: Theme.mac ? .medium : .semibold) }
        public static var chip: Font { Font.scaled(size: Theme.mac ? 13 : 15) }
        public static var inboxMeta: Font { Font.scaled(size: Theme.mac ? 12 : 14) }
        public static var inboxAction: Font { Font.scaled(size: Theme.mac ? 14 : 21, weight: .semibold) }
        public static var inboxActionMono: Font { Font.scaled(size: Theme.mac ? 12.5 : 15, weight: .medium, design: .monospaced) }
        public static var heroLabel: Font { Font.scaled(size: 13, weight: .semibold) }
        public static var heroAmount: Font { Font.scaled(size: Theme.mac ? 64 : 56, weight: .bold) }
        public static var heroCommand: Font { Font.scaled(size: Theme.mac ? 28 : 24, weight: .semibold, design: .monospaced) }
        public static var heroWhat: Font { Font.scaled(size: Theme.mac ? 17 : 19, weight: .semibold) }
        public static var heroMeta: Font { Font.scaled(size: Theme.mac ? 13 : 15) }
        public static var code: Font { Font.scaled(size: Theme.mac ? 12.5 : 13.5, design: .monospaced) }
        public static var tool: Font { Font.scaled(size: Theme.mac ? 13 : 14) }
    }

    /// Geist Mono, only for times, amounts, counts, commands and code. Follows the text size like the text around it.
    public static func mono(_ size: CGFloat, _ weight: Font.Weight = .regular) -> Font {
        let face = weight == .semibold || weight == .bold ? "GeistMono-SemiBold" : weight == .medium ? "GeistMono-Medium" : "GeistMono-Regular"
        return Font.custom(face, fixedSize: TextScale.shared.font(size))
    }

    /// Words with their clock times in Geist Mono: "Every day 08:00", "Next run Tomorrow 08:00".
    public static func timed(_ words: String, _ size: CGFloat) -> Text {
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
    public static let mac = false
}

extension View {
    /// The flat gray screen behind lists, forms and scroll views (never the system's black); bg2 inside sheets.
    public func screen() -> some View {
        modifier(ScreenFill())
    }

    /// A full sheet: bg2 behind, bg3 groups (the Mac keeps its translucent groups).
    public func sheetStyle() -> some View {
        #if os(iOS)
            environment(\.groupFill, Theme.bg3).environment(\.inSheet, true).presentationBackground(Theme.bg2)
        #else
            environment(\.inSheet, true)
        #endif
    }

    /// The column or inspector background behind the system chrome on iPhone and iPad; the Mac keeps its own.
    public func navBackground(_ color: Color) -> some View {
        #if os(iOS)
            containerBackground(color, for: .navigation)
        #else
            self
        #endif
    }

    /// A sheet's smallest size on the Mac; iPhone and iPad sheets size themselves.
    public func sheetSize(_ width: CGFloat, _ height: CGFloat) -> some View {
        #if os(macOS)
            frame(minWidth: width, minHeight: height)
        #else
            self
        #endif
    }

    /// Inline title on iOS; nothing on the Mac.
    public func inlineTitle() -> some View {
        #if os(iOS)
            navigationBarTitleDisplayMode(.inline)
        #else
            self
        #endif
    }

    /// A search field only where the screen keeps one (the iPhone searches from its Search tab).
    @ViewBuilder
    public func searchable(_ on: Bool, text: Binding<String>) -> some View {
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
    public var inSheet: Bool {
        get { self[InSheetKey.self] }
        set { self[InSheetKey.self] = newValue }
    }

    /// Overrides a group's fill (sheets use bg3).
    public var groupFill: Color? {
        get { self[GroupFillKey.self] }
        set { self[GroupFillKey.self] = newValue }
    }
}

/// A scrolling screen of groups with the boards' margins.
public struct Page<Content: View>: View {
    public var spacing: CGFloat = Theme.S.section
    public var maxWidth: CGFloat = Theme.mac ? 720 : .infinity
    @ViewBuilder public var content: Content

    public init(
        spacing: CGFloat = Theme.S.section,
        maxWidth: CGFloat = Theme.mac ? 720 : .infinity,
        @ViewBuilder content: () -> Content
    ) {
        self.spacing = spacing
        self.maxWidth = maxWidth
        self.content = content()
    }

    public var body: some View {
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

public struct EmptyState: View {
    public let title: String

    public init(title: String) {
        self.title = title
    }

    public var body: some View {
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
    public func region(_ id: String) -> some View {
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
    public func boardForm() -> some View {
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
    /// A color from "#RRGGBB": a project's own icon color from design/icons.json, which is data, not a theme color.
    public init(hex: String) {
        let v = UInt32(hex.trimmingCharacters(in: CharacterSet(charactersIn: "#")), radix: 16) ?? 0xA1A1AA
        self.init(red: Double((v >> 16) & 0xFF) / 255, green: Double((v >> 8) & 0xFF) / 255, blue: Double(v & 0xFF) / 255)
    }
}

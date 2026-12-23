import AppRules
import SwiftUI
import Tokens

extension Theme {
    public static let mac = false
    public static let fill3 = fill
    public static let fill4 = fillCard
    public static let code = well
    public static let terminal = Color(hex: "#0E0E10")
    public static let art = [bg3, bg4, bg3, bg4, bg3]
    public static let artPlateLine = bg4
    public static let gitOpen = text2
    public static let gitMerged = text2
    public static let gitClosed = danger
    public static let diffAdded = fill
    public static let diffRemoved = text3
    public static let macGroup = fillPane
    public static let macLine = sep
    public static let tint = bg3
    public static let shadow = Tokens.nativeColorShadow
    public static let onDanger = onAccent
    public static let screenPage = Color(red: 0.949, green: 0.949, blue: 0.969)
    public static let segmentOn = lens
    public static let field = fillCard
    public static let group = bg2
    public static let card = bg2
    public static var glass: Glass { .regular }
    public static var glassOverContent: Glass { .regular.tint(bg.opacity(0.55)) }
    public static func icon(_ hex: String?) -> Color { Color(hex: hex ?? "#A1A1AA") }

    public static func overlay(_ n: Double) -> Color {
        Color(light: Tokens.nativeLightOverlay.opacity(n / 2), dark: Tokens.nativeColorOverlay.opacity(n))
    }

    public enum R {
        public static var group: CGFloat { Kit.now.radius.card }
        public static var card: CGFloat { Kit.now.radius.card }
        public static var threadCard: CGFloat { Kit.now.radius.card }
        public static var screen: CGFloat { Kit.now.radius.inner }
        public static var face: CGFloat { Kit.now.radius.row }
        public static var tool: CGFloat { Kit.now.radius.row }
        public static var bubble: CGFloat { Kit.now.radius.card }
        public static var code: CGFloat { Kit.now.radius.inner }
        public static var inner: CGFloat { Kit.now.radius.inner }
        public static var sheet: CGFloat { Kit.now.radius.sheet }
    }

    public enum S {
        public static let edge: CGFloat = 16
        public static var cell: CGFloat { Kit.now.rowSide }
        public static var cellHeight: CGFloat { Kit.now.row.grown }
        public static var section: CGFloat { Kit.now.gap }
        public static let header: CGFloat = 10
        public static var cardGap: CGFloat { Kit.now.gap }
        public static let ctaSide: CGFloat = 16
        public static let ctaBottom: CGFloat = 14
    }

    public static var coverHeight: CGFloat { TextScale.shared.roomy ? 180 : CGFloat(132).grown }
    public static var coverColumns: [GridItem] {
        TextScale.shared.roomy ? [GridItem(.flexible())] : [GridItem(.flexible(), spacing: 12), GridItem(.flexible())]
    }
    public static var pair: AnyLayout {
        TextScale.shared.roomy ? AnyLayout(VStackLayout(spacing: 8)) : AnyLayout(HStackLayout(spacing: 8))
    }
    public static var chatSize: CGFloat { Kit.now.chat.size }
    public static var pillSize: CGFloat { Kit.now.sub.size }
    public static var chatLeading: CGFloat { Role.chat.leading }
    public static var chatWeight: Font.Weight { Kit.reading }

    public enum F {
        public static var largeTitle: Font { .role(.title) }
        public static var title1: Font { .role(.title) }
        public static var title2: Font { .role(.title) }
        public static var title3: Font { .role(.name) }
        public static var headline: Font { .role(.strong) }
        public static var body: Font { .role(.body) }
        public static var callout: Font { .role(.body) }
        public static var sub: Font { .role(.sub) }
        public static var footnote: Font { .role(.sub) }
        public static var caption: Font { .role(.small) }
        public static var header: Font { .role(.label) }
        public static var mono: Font { .role(.code) }
        public static var monoBody: Font { .role(.code) }
        public static var chat: Font { .role(.chat) }
        public static var bubble: Font { .role(.chat) }
        public static var name: Font { .role(.strong) }
        public static var status: Font { .role(.sub) }
        public static var amount: Font { .role(.title) }
        public static var agendaTime: Font { .role(.body) }
        public static var cardTitle: Font { .role(.strong) }
        public static var cardMeta: Font { .role(.small) }
        public static var heroWhat: Font { .role(.name) }
        public static var code: Font { .role(.code) }
    }

    public static func mono(_ size: CGFloat, _ weight: Font.Weight = .regular) -> Font { .scaled(size: size, weight: weight) }
    public static func timed(_ words: String, _ size: CGFloat) -> Text { Text(verbatim: words) }
}

public enum DeskLook {
    public static let pointer = Kit.pointer
    public static let row: CGFloat = 32
    public static let rowTwo: CGFloat = 44
    public static let listRow: CGFloat = 52
    public static let control: CGFloat = 28
    public static let button: CGFloat = 28
    public static let text: CGFloat = 13
    public static let small: CGFloat = 12
    public static let title: CGFloat = 15
    public static let list: CGFloat = 13
    public static let rowRadius: CGFloat = 10
    public static let paletteRadius: CGFloat = 26
    public static let bubbleRadius: CGFloat = 18
    public static let card: CGFloat = 360

    public static func pick(_ mac: CGFloat, pad: CGFloat) -> CGFloat { Kit.pointer ? mac : pad }
}

extension Font {
    private static var share: CGFloat { Kit.pick(1, pad: 0.9, mac: 0.8) }

    public static func scaled(size: CGFloat, weight: Font.Weight = .regular, design: Font.Design = .default) -> Font {
        let own = (size * share).rounded()
        if design == .monospaced { return Theme.code(TextScale.shared.font(own), bold: weight == .semibold || weight == .bold) }
        return .system(size: TextScale.shared.font(own), weight: weight == .regular ? Kit.reading : weight, design: design)
    }

    public static func small(_ size: CGFloat, weight: Font.Weight = .regular, design: Font.Design = .default) -> Font {
        scaled(size: Kit.pointer ? size : max(size, 14), weight: weight == .regular ? .medium : weight, design: design)
    }

    public static func mac(size: CGFloat, weight: Font.Weight = .regular) -> Font { .system(size: TextScale.shared.font(size), weight: weight) }
}

extension CGFloat {
    public var kit: CGFloat { (self * Kit.pick(1, pad: 0.9, mac: 0.8)).rounded() }
}

extension View {
    public func kitTouch() -> some View { contentShape(Circle()) }
    public func wideSegments() -> some View { frame(maxWidth: .infinity) }
    public func deskHover(_ shape: some Shape) -> some View { self }
    public func deskPaneRow() -> some View { self }
    public func deskRowFill(selected: Bool = false, radius: CGFloat = 10) -> some View {
        background(selected ? Theme.lens : .clear, in: Theme.rounded(radius))
    }
    public func sheetStyle() -> some View { environment(\.ground, .sheet).presentationBackground(Theme.sheet) }
    public func navBackground(_ color: Color) -> some View { self }
    public func sheetSize(_ width: CGFloat, _ height: CGFloat) -> some View {
        #if os(macOS)
            frame(minWidth: width, minHeight: height)
        #else
            self
        #endif
    }
    @ViewBuilder public func searchable(_ on: Bool, text: Binding<String>) -> some View {
        if on { searchable(text: text) } else { self }
    }
    public func boardForm() -> some View { formStyle(.grouped).screen().tint(Theme.text2) }
}

extension EnvironmentValues {
    @Entry public var deskDialog = false
    @Entry public var deskForm = false
    @Entry public var groupFill: Color?
    public var inSheet: Bool {
        get { ground == .sheet }
        set { ground = newValue ? .sheet : .page }
    }
}

extension Fmt {
    public static func since(_ ms: Int64) -> String { when(ms) }
}

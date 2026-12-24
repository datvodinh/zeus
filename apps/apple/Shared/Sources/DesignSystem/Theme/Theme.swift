import SwiftUI
import Tokens

public enum Theme {
    public static let bg = Color(light: Tokens.nativeLightBg, dark: Tokens.nativeColorBg)
    public static let bg2 = Color(light: Tokens.nativeLightBg2, dark: Tokens.nativeColorBg2)
    public static let bg3 = Color(light: Tokens.nativeLightBg3, dark: Tokens.nativeColorBg3)
    public static let bg4 = Color(light: Tokens.nativeLightBg4, dark: Tokens.nativeColorBg4)
    public static let sheet = Color(light: Tokens.nativeLightSheet, dark: Tokens.nativeColorSheet)
    public static let bubble = Color(light: Tokens.nativeLightBubble, dark: Tokens.nativeColorBubble)
    public static let panelTop = Color(light: Tokens.nativeLightPanelTop, dark: Tokens.nativeColorPanelTop)
    public static let panelBottom = Color(light: Tokens.nativeLightPanelBottom, dark: Tokens.nativeColorPanelBottom)

    public static let text = Color(light: Tokens.nativeLightText, dark: Tokens.nativeColorText)
    public static let text2 = Color(light: Tokens.nativeLightText2, dark: Tokens.nativeColorText2)
    #if os(macOS)
        public static let text3 = Color(light: Tokens.nativeLightText3Desk, dark: Tokens.nativeColorText3Desk)
    #else
        public static let text3 = Color(light: Tokens.nativeLightText3, dark: Tokens.nativeColorText3)
    #endif
    public static let text4 = Color(light: Tokens.nativeLightText4, dark: Tokens.nativeColorText4)
    public static let danger = Color(light: Tokens.nativeLightDanger, dark: Tokens.nativeColorDanger)

    public static let sep = Color(light: Tokens.nativeLightSep, dark: Tokens.nativeColorSep)
    public static let fill = Color(light: Tokens.nativeLightFill, dark: Tokens.nativeColorFill)
    public static let fillCard = Color(light: Tokens.nativeLightFillCard, dark: Tokens.nativeColorFillCard)
    public static let fillPane = Color(light: Tokens.nativeLightFillPane, dark: Tokens.nativeColorFillPane)
    public static let hover = Color(light: Tokens.nativeLightHover, dark: Tokens.nativeColorHover)
    public static let down = Color(light: Tokens.nativeLightDown, dark: Tokens.nativeColorDown)
    public static let lens = Color(light: Tokens.nativeLightLens, dark: Tokens.nativeColorLens)
    public static let well = Color(light: Tokens.nativeLightWell, dark: Tokens.nativeColorWell)
    public static let off = Color(light: Tokens.nativeLightSwitchOff, dark: Tokens.nativeColorSwitchOff)
    public static let knob = Color(light: Tokens.nativeLightKnob, dark: Tokens.nativeColorKnob)
    public static let dim = Color(light: Tokens.nativeLightDim, dark: Tokens.nativeColorDim)
    public static let veil = Color(light: Tokens.nativeLightVeil, dark: Tokens.nativeColorVeil)

    public static var accent: Color { Appearance.shared.accent.fill }
    public static let onAccent = AccentChoice.onFill

    public static let chart = [
        Color(light: Tokens.nativeLightChart1, dark: Tokens.nativeColorChart1), Color(light: Tokens.nativeLightChart2, dark: Tokens.nativeColorChart2),
        Color(light: Tokens.nativeLightChart3, dark: Tokens.nativeColorChart3), Color(light: Tokens.nativeLightChart4, dark: Tokens.nativeColorChart4),
        Color(light: Tokens.nativeLightChart5, dark: Tokens.nativeColorChart5), Color(light: Tokens.nativeLightChart6, dark: Tokens.nativeColorChart6)
    ]

    public static let alwaysBg = Tokens.nativeColorAlwaysBg
    public static let alwaysText = Tokens.nativeColorAlwaysText
    public static let onPicture = Tokens.nativeColorAlwaysText
    public static let pictureScrim = Tokens.nativeColorAlwaysBg.opacity(0.6)
    public static let mask = Tokens.nativeColorShadow
    public static let paper = Color(hex: "#FFFFFF")

    public static func tone(_ color: String) -> Color { tones[color] ?? text3 }

    private static let tones = [
        "honey": Color(light: Color(hex: "#FFA200"), dark: Color(hex: "#FFB700")),
        "coral": Color(hex: "#FF4A22"),
        "rose": Color(hex: "#FF2F9A"),
        "grape": Color(hex: "#8F46FF"),
        "sky": Color(hex: "#0F8BFF"),
        "mint": Color(hex: "#00D596")
    ]
}

extension Theme {
    public static let panel = sheen(panelTop, panelBottom)
    public static let glass = sheen(
        Color(light: Tokens.nativeLightGlassTop, dark: Tokens.nativeColorGlassTop),
        Color(light: Tokens.nativeLightGlassBottom, dark: Tokens.nativeColorGlassBottom))
    public static let glassAsk = sheen(
        Color(light: Tokens.nativeLightGlassAskTop, dark: Tokens.nativeColorGlassAskTop),
        Color(light: Tokens.nativeLightGlassAskBottom, dark: Tokens.nativeColorGlassAskBottom))
    public static let glassMenu = sheen(
        Color(light: Tokens.nativeLightGlassMenuTop, dark: Tokens.nativeColorGlassMenuTop),
        Color(light: Tokens.nativeLightGlassMenuBottom, dark: Tokens.nativeColorGlassMenuBottom))
    public static let rim = LinearGradient(
        stops: [
            .init(color: Color(light: Tokens.nativeLightRim1, dark: Tokens.nativeColorRim1), location: 0),
            .init(color: Color(light: Tokens.nativeLightRim2, dark: Tokens.nativeColorRim2), location: 0.28),
            .init(color: Color(light: Tokens.nativeLightRim3, dark: Tokens.nativeColorRim3), location: 0.6),
            .init(color: Color(light: Tokens.nativeLightRim4, dark: Tokens.nativeColorRim4), location: 1)
        ], startPoint: UnitPoint(x: 0.22, y: 0), endPoint: UnitPoint(x: 0.78, y: 1))

    private static func sheen(_ top: Color, _ bottom: Color) -> LinearGradient {
        LinearGradient(colors: [top, bottom], startPoint: .top, endPoint: .bottom)
    }

    static func shadow(dark: Double, light: Double) -> Color {
        Color(light: Tokens.nativeLightShadow.opacity(light), dark: Tokens.nativeColorShadow.opacity(dark))
    }

    static func line(dark: Double, light: Double) -> Color {
        Color(light: Tokens.nativeLightOverlay.opacity(light), dark: Tokens.nativeColorOverlay.opacity(dark))
    }
}

extension Color {
    public init(hex: String) {
        let v = UInt32(hex.trimmingCharacters(in: CharacterSet(charactersIn: "#")), radix: 16) ?? 0
        self.init(red: Double((v >> 16) & 0xFF) / 255, green: Double((v >> 8) & 0xFF) / 255, blue: Double(v & 0xFF) / 255)
    }
}

import SwiftUI
import Tokens

enum Paint {
    static let card = Color(light: Tokens.nativeLightBg2, dark: Tokens.nativeColorBg2)
    static let picture = Color(light: Tokens.nativeLightBg4, dark: Tokens.nativeColorBg4)
    static let text = Color(light: Tokens.nativeLightText, dark: Tokens.nativeColorText)
    static let text2 = Color(light: Tokens.nativeLightText2, dark: Tokens.nativeColorText2)
    static let danger = Color(light: Tokens.nativeLightDanger, dark: Tokens.nativeColorDanger)
    static let fill = Color(light: Tokens.nativeLightFill, dark: Tokens.nativeColorFill)
    static let well = Color(light: Tokens.nativeLightWell, dark: Tokens.nativeColorWell)
    static let note = Color(light: Tokens.nativeLightBg2.opacity(0.72), dark: Tokens.nativeColorBg2.opacity(0.72))
    static var you: Color { AppearanceStore.accent.fill }
    static let onYou = AccentChoice.onFill
}

extension Font {
    static let strong = Font.system(size: 17, weight: .semibold)
    static let sub = Font.system(size: 15, weight: .medium)
    static let subStrong = Font.system(size: 15, weight: .semibold)
    static let small = Font.system(size: 13, weight: .medium)
    static let command = Font.custom("JetBrainsMonoNL-Medium", fixedSize: 14)
}

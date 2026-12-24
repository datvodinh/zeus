import AppRules
import SwiftUI
import Tokens

public struct Kit: Sendable {
    public struct Letters: Sendable {
        public let size: CGFloat
        public let line: CGFloat

        init(_ size: CGFloat, _ line: CGFloat) {
            self.size = size
            self.line = line
        }
    }

    public struct Radius: Sendable {
        public let row: CGFloat
        public let inner: CGFloat
        public let card: CGFloat
        public let ask: CGFloat
        public let sheet: CGFloat
    }

    public let title: Letters
    public let name: Letters
    public let body: Letters
    public let sub: Letters
    public let small: Letters
    public let label: Letters
    public let chat: Letters
    public let code: Letters
    public let ask: Letters
    public let radius: Radius
    public let gap: CGFloat
    public let press: CGFloat
    public let button: CGFloat
    public let smallButton: CGFloat
    public let row: CGFloat
    public let rowSide: CGFloat
    public let rowTop: CGFloat
    public let bar: CGFloat

    public static let phone = Self(
        title: Letters(Tokens.nativePhoneTitle, Tokens.nativePhoneTitleLine),
        name: Letters(Tokens.nativePhoneName, Tokens.nativePhoneNameLine),
        body: Letters(Tokens.nativePhoneBody, Tokens.nativePhoneBodyLine),
        sub: Letters(Tokens.nativePhoneSub, Tokens.nativePhoneSubLine),
        small: Letters(Tokens.nativePhoneSmall, Tokens.nativePhoneSmallLine),
        label: Letters(Tokens.nativePhoneSub, Tokens.nativePhoneSubLine),
        chat: Letters(Tokens.nativePhoneChat, Tokens.nativePhoneChatLine),
        code: Letters(Tokens.nativePhoneCode, Tokens.nativePhoneCodeLine),
        ask: Letters(Tokens.nativePhoneAsk, Tokens.nativePhoneAskLine),
        radius: Radius(
            row: Tokens.nativePhoneRadiusRow, inner: Tokens.nativePhoneRadiusIn, card: Tokens.nativePhoneRadiusCard,
            ask: Tokens.nativePhoneRadiusAsk, sheet: Tokens.nativePhoneRadiusSheet),
        gap: Tokens.nativePhoneGap, press: Tokens.nativePhonePress, button: Tokens.nativePhoneButton, smallButton: 36,
        row: Tokens.nativePhoneRow, rowSide: 18, rowTop: 8, bar: Tokens.nativePhoneBar)

    public static let pad = Self(
        title: Letters(Tokens.nativePadTitle, Tokens.nativePadTitleLine),
        name: Letters(Tokens.nativePadName, Tokens.nativePadNameLine),
        body: Letters(Tokens.nativePadBody, Tokens.nativePadBodyLine),
        sub: Letters(Tokens.nativePadSub, Tokens.nativePadSubLine),
        small: Letters(Tokens.nativePadSmall, Tokens.nativePadSmallLine),
        label: Letters(Tokens.nativePadSmall, Tokens.nativePadSmallLine),
        chat: Letters(Tokens.nativePadChat, Tokens.nativePadChatLine),
        code: Letters(Tokens.nativePadCode, Tokens.nativePadCodeLine),
        ask: Letters(Tokens.nativePadAsk, Tokens.nativePadAskLine),
        radius: Radius(
            row: Tokens.nativePadRadiusRow, inner: Tokens.nativePadRadiusIn, card: Tokens.nativePadRadiusCard,
            ask: Tokens.nativePadRadiusAsk, sheet: Tokens.nativePadRadiusSheet),
        gap: 12, press: Tokens.nativePadControl, button: Tokens.nativePadButton, smallButton: 36,
        row: Tokens.nativePadRow, rowSide: 16, rowTop: 7, bar: Tokens.nativePadBar)

    public static let mac = Self(
        title: Letters(Tokens.nativeMacTitle, Tokens.nativeMacTitleLine),
        name: Letters(Tokens.nativeMacName, Tokens.nativeMacNameLine),
        body: Letters(Tokens.nativeMacBody, Tokens.nativeMacBodyLine),
        sub: Letters(Tokens.nativeMacSub, Tokens.nativeMacSubLine),
        small: Letters(Tokens.nativeMacSmall, Tokens.nativeMacSmallLine),
        label: Letters(Tokens.nativeMacSmall, Tokens.nativeMacSmallLine),
        chat: Letters(Tokens.nativeMacChat, Tokens.nativeMacChatLine),
        code: Letters(Tokens.nativeMacCode, Tokens.nativeMacCodeLine),
        ask: Letters(Tokens.nativeMacAsk, Tokens.nativeMacAskLine),
        radius: Radius(
            row: Tokens.nativeMacRadiusRow, inner: Tokens.nativeMacRadiusIn, card: Tokens.nativeMacRadiusCard,
            ask: Tokens.nativeMacRadiusAsk, sheet: Tokens.nativeMacRadiusSheet),
        gap: 10, press: Tokens.nativeMacControl, button: Tokens.nativeMacButton, smallButton: 24,
        row: 34, rowSide: 14, rowTop: 5, bar: Tokens.nativeMacBar)
}

extension Kit {
    #if os(macOS)
        public static let pointer = true
        public static let reading = Font.Weight.regular
    #else
        public static let pointer = false
        public static let reading = Font.Weight.medium
    #endif

    public static var now: Kit { pick(phone, pad: pad, mac: mac) }
    public static var wide: Bool { TextScale.shared.scale.wide }

    public static func pick<T>(_ phone: T, pad: T, mac: T) -> T {
        switch TextScale.shared.scale {
        case .phone: phone
        case .pad: pad
        case .mac: mac
        }
    }
}

import SwiftUI

#if canImport(UIKit)
    import UIKit
#elseif canImport(AppKit)
    import AppKit
#endif

extension Color {
    /// One color with a light and a dark value. The mode on screen picks, so a view never asks which mode it is in.
    public init(light: Color, dark: Color) {
        #if canImport(UIKit)
            self.init(uiColor: UIColor { $0.userInterfaceStyle == .light ? UIColor(light) : UIColor(dark) })
        #else
            self.init(nsColor: NSColor(name: nil) { $0.bestMatch(from: [.aqua, .darkAqua]) == .darkAqua ? NSColor(dark) : NSColor(light) })
        #endif
    }
}

/// Account > Appearance, the mode: the system's, or always dark or light.
public enum AppearanceMode: String, CaseIterable, Sendable {
    case system, dark, light

    public var name: String {
        switch self {
        case .system: "System"
        case .dark: "Dark"
        case .light: "Light"
        }
    }

    public var scheme: ColorScheme? {
        switch self {
        case .system: nil
        case .dark: .dark
        case .light: .light
        }
    }
}

/// Account > Appearance, the accent: what waits for you and the one main action of a screen (design system 57).
/// Default is white in dark and near-black in light. There are no other choices.
public enum AccentChoice: String, CaseIterable, Sendable {
    case standard = "default"
    case mint, sage, rose, sand

    public var name: String {
        switch self {
        case .standard: "Default"
        case .mint: "Mint"
        case .sage: "Sage"
        case .rose: "Rose"
        case .sand: "Sand"
        }
    }

    /// The accent's fill in the mode on screen.
    public var fill: Color { Self.fills[self] ?? Self.plain }

    /// Text and glyphs on any accent: ink in dark, white in light.
    public static let onFill = Color(light: Tokens.nativeAccentOnLight, dark: Tokens.nativeAccentOnDark)

    private static let plain = Color(light: Tokens.nativeAccentDefaultLight, dark: Tokens.nativeAccentDefaultDark)
    private static let fills: [AccentChoice: Color] = [
        .standard: plain,
        .mint: Color(light: Tokens.nativeAccentMintLight, dark: Tokens.nativeAccentMintDark),
        .sage: Color(light: Tokens.nativeAccentSageLight, dark: Tokens.nativeAccentSageDark),
        .rose: Color(light: Tokens.nativeAccentRoseLight, dark: Tokens.nativeAccentRoseDark),
        .sand: Color(light: Tokens.nativeAccentSandLight, dark: Tokens.nativeAccentSandDark)
    ]
}

/// Where the two choices are kept: on this device only, like Text size. On iPhone and iPad they sit in the App Group
/// so the widgets and the Live Activity read the accent. Nothing here is sent to a broker or shared between people.
public enum AppearanceStore {
    public static let modeKey = "appearance"
    public static let accentKey = "accent"

    public static var defaults: UserDefaults {
        #if os(iOS)
            if let group = Bundle.main.object(forInfoDictionaryKey: "AppGroup") as? String, let d = UserDefaults(suiteName: group) { return d }
        #endif
        return .standard
    }

    public static var mode: AppearanceMode {
        get { AppearanceMode(rawValue: defaults.string(forKey: modeKey) ?? "") ?? .system }
        set { defaults.set(newValue.rawValue, forKey: modeKey) }
    }

    public static var accent: AccentChoice {
        get { AccentChoice(rawValue: defaults.string(forKey: accentKey) ?? "") ?? .standard }
        set { defaults.set(newValue.rawValue, forKey: accentKey) }
    }
}

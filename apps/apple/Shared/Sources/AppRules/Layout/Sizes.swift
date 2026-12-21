/// The sizes a window draws: the iPhone's own, an iPad's desk (the iPhone's at 0.9, still for a finger), or the Mac's
/// window, which has a pointer and draws the desk set (design system, Scale; apps.md, The Mac window). An iPad
/// follows its layout: its desk keeps touch sizes and its compact width is the iPhone.
public enum Sizes: Sendable, Equatable {
    case phone
    case desk
    case mac

    public static func of(_ layout: AppLayout, mac: Bool = false) -> Self {
        guard layout == .desk else { return .phone }
        return mac ? .mac : .desk
    }

    /// What every metric is multiplied by.
    public var factor: Double {
        switch self {
        case .phone: 1
        case .desk: 0.9
        case .mac: 0.8
        }
    }

    /// The window is the desk's, with a sidebar and a pane, whoever points at it.
    public var wide: Bool { self != .phone }

    /// Text size has five steps, and a fresh install is on the second.
    public static let steps = 5
    public static let defaultStep = 1

    /// Dynamic Type's body and title sizes at the five steps, large to accessibility 1. The desk steps by these.
    public static let body: [Double] = [17, 19, 21, 23, 28]
    public static let title: [Double] = [28, 30, 32, 34, 38]

    /// How much the desk's sizes grow from the default step: 1 there, so the default step draws every size at 0.9.
    public static func grow(step: Int, title: Bool = false) -> Double {
        let table = title ? Self.title : body
        return table[clamp(step)] / table[defaultStep]
    }

    public static func clamp(_ step: Int) -> Int { min(max(step, 0), steps - 1) }

    /// Where the Text size step is kept. An iPad keeps one for each of its two layouts: its desk opens on the Mac's
    /// sizes whatever step its iPhone layout was left on, and a step chosen in one does not move the other.
    public func stepKey(mac: Bool) -> String { self == .desk && !mac ? Self.padDeskKey : Self.key }

    public static let key = "textSize"
    public static let padDeskKey = "textSizeDesk"
    public static let keys = [key, padDeskKey]

    /// A design size drawn on the desk at a step: text under 24 pt steps with the body sizes, display text with the
    /// titles'. On an iPad the chat's 21 is 19 at the default step.
    public static func deskFont(_ size: Double, step: Int) -> Double {
        (size * Self.desk.factor * grow(step: step, title: size >= 24)).rounded()
    }

    /// The same size in the Mac's window: close to Apple's own pair of scales, where an iPhone's 17 body sits beside a
    /// Mac's 13. Nothing is drawn under 10 at any step: a caption that is 11 on the iPhone would be 9.
    public static func macFont(_ size: Double, step: Int) -> Double {
        let drawn = (size * Self.mac.factor * grow(step: step, title: size >= 24)).rounded()
        return max(size <= 11 ? 10 : 11, drawn)
    }

    /// The chat's text in the Mac's window at the default step, in points.
    public static let macChat = 15.0

    public func font(_ size: Double, step: Int) -> Double {
        switch self {
        case .phone: size
        case .desk: Self.deskFont(size, step: step)
        case .mac: Self.macFont(size, step: step)
        }
    }
}

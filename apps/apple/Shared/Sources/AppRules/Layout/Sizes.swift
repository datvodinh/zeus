/// The sizes a window draws (mac-spec, Scale): the iPhone's own, or the desk's, which are the iPhone's at 0.9. The Mac
/// is always at the desk's. An iPad follows its layout, so its desk is the Mac's window at the Mac's sizes and its
/// compact width is the iPhone at the iPhone's.
public enum Sizes: Sendable, Equatable {
    case phone
    case desk

    public static func of(_ layout: AppLayout) -> Self { layout == .desk ? .desk : .phone }

    /// What every size is multiplied by.
    public var factor: Double { self == .desk ? 0.9 : 1 }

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
    /// titles'. The chat's 21 is 19 at the default step.
    public static func deskFont(_ size: Double, step: Int) -> Double {
        (size * Self.desk.factor * grow(step: step, title: size >= 24)).rounded()
    }
}

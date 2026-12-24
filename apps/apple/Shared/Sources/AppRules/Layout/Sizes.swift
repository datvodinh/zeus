public enum Sizes: Sendable, Equatable {
    case phone
    case pad
    case mac

    public static func of(_ layout: AppLayout, mac: Bool = false) -> Self {
        guard layout == .desk else { return .phone }
        return mac ? .mac : .pad
    }

    public var wide: Bool { self != .phone }

    public static let factors = [0.89, 1, 1.1, 1.21, 1.47]
    public static let steps = factors.count
    public static let defaultStep = 1

    public static func clamp(_ step: Int) -> Int { min(max(step, 0), steps - 1) }

    public static func factor(step: Int) -> Double { factors[clamp(step)] }

    public static func points(_ size: Double, step: Int) -> Double {
        max(min(size, 10), (size * factor(step: step) * 2).rounded() / 2)
    }

    public static let key = "textSize"
    public static let padKey = "textSizeDesk"
    public static let keys = [key, padKey]

    public var stepKey: String { self == .pad ? Self.padKey : Self.key }
}

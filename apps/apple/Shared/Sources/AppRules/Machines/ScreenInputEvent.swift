public struct ScreenInputEvent: Equatable, Sendable {
    public var action: String
    public var x: Int
    public var y: Int
    public var text: String
    public var dy: Int
    public var toX: Int
    public var toY: Int
    public var button: String
    public var mods: [String]

    public init(
        action: String, x: Int = 0, y: Int = 0, text: String = "", dy: Int = 0, toX: Int = 0, toY: Int = 0, button: String = "", mods: [String] = []
    ) {
        self.action = action
        self.x = x
        self.y = y
        self.text = text
        self.dy = dy
        self.toX = toX
        self.toY = toY
        self.button = button
        self.mods = mods
    }

    public func with(_ keys: inout HeldKeys) -> Self {
        let on = keys.on
        var out = self
        if !on.isEmpty, action == "type", text.count == 1 { out.action = "key" }
        guard ["key", "click", "drag"].contains(out.action) else { return out }
        if !on.isEmpty { out.mods = on }
        keys.spend()
        return out
    }
}

public struct HeldKeys: Equatable, Sendable {
    public private(set) var held: Set<String> = []
    public private(set) var locked: Set<String> = []

    public init() {}

    public var on: [String] { ["ctrl", "option", "cmd", "shift"].filter { held.contains($0) || locked.contains($0) } }

    public mutating func tap(_ key: String) {
        if locked.remove(key) != nil { return }
        if held.remove(key) == nil { held.insert(key) }
    }

    public mutating func lock(_ key: String) {
        held.remove(key)
        locked.insert(key)
    }

    public mutating func spend() { held = [] }
}

public enum Trackpad {
    private static let faster = 1.6

    public static func moved(
        _ at: (x: Double, y: Double), by: (x: Double, y: Double), pad: Double, screen: (width: Double, height: Double)
    ) -> (x: Double, y: Double) {
        let speed = faster / max(pad / max(screen.width, 1), 0.01)
        return (min(max(0, at.x + by.x * speed), screen.width), min(max(0, at.y + by.y * speed), screen.height))
    }
}

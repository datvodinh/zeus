enum Places {}

struct Box {
    let x: Double
    let y: Double
    let size: Double
}

struct Tint: Hashable, Sendable {
    let red: Double
    let green: Double
    let blue: Double

    init(_ red: Double, _ green: Double, _ blue: Double) {
        self.red = red / 255
        self.green = green / 255
        self.blue = blue / 255
    }
}

struct Pair {
    let dark: Tint
    let light: Tint
}

struct Fit {
    let dy: (awake: Double, flat: Double)
    let wide: (awake: Double, flat: Double)
    let high: (awake: Double, flat: Double)
    let at: Double
}

struct Spot {
    let x: Double
    let y: Double
    let scale: Double
    let floats: Bool
    let hold: (x: Double, y: Double)
}

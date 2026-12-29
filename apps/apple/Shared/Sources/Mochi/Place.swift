struct Place: Equatable {
    static let head = (wide: 0.83, low: 0.975)
    static let large = (wide: 0.7, low: 0.939)

    var pixels = 2
    var width = 0.0
    var left = 0.0
    var top = 0.0

    init(room: Double, density: Double, large: Bool) {
        let seat = large ? Self.large : Self.head
        let dots = min(3, max(1, density))
        var pixels = max(2, Int(whole(seat.wide * room / Places.headWide * dots)))
        if !(pixels - Int(whole(room * dots))).isMultiple(of: 2) { pixels += 1 }
        self.pixels = pixels
        width = Double(pixels) / dots
        left = (room - width) / 2
        top = whole((seat.low * room - Places.headLow * width) * dots) / dots
    }
}

extension Face {
    /// How much smaller, and how much higher about its middle, a large face looks like a head of the size `head`.
    public static func shrinks(large: Double, to head: Double) -> (scale: Double, lift: Double) {
        let scale = Place.head.wide * head / (Place.large.wide * large)
        return (scale, (Place.large.low - 0.5) * large * scale - (Place.head.low - 0.5) * head)
    }
}

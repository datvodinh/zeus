struct Place: Equatable {
    var pixels = 2
    var width = 0.0
    var left = 0.0
    var top = 0.0

    init(room: Double, density: Double, large: Bool, hand: Bool) {
        let dots = min(3, max(1, density))
        var pixels = max(2, Int(whole((large ? 0.7 : 0.83) * room / Places.headWide * dots)))
        if !(pixels - Int(whole(room * dots))).isMultiple(of: 2) { pixels += 1 }
        self.pixels = pixels
        width = Double(pixels) / dots
        left = (room - width) / 2 + (hand ? whole(Double(pixels) * 0.05) / dots : 0)
        top = whole(((large ? 0.939 : 0.975) * room - Places.headLow * width) * dots) / dots
    }
}

import CoreGraphics

struct Cut: Hashable, Sendable {
    struct Fit {
        let cut: Cut
        let square: CGAffineTransform
    }

    let file: String
    let wide: Int
    let high: Int
    let x: Double
    let y: Double
    let width: Double
    let height: Double

    static func step(_ scale: Double) -> Double { max(0.5, scale * 0.4) }

    static func fit(_ file: String, small: Bool, at: CGAffineTransform, box: CGRect, shows: CGRect) -> Fit {
        let lies = box.applying(at)
        let seen = shows.applying(at)
        let left = (seen.minX + 0.001).rounded(.down)
        let top = (seen.minY + 0.001).rounded(.down)
        let wide = max(1, (seen.maxX - left - 0.001).rounded(.up))
        let high = max(1, (seen.maxY - top - 0.001).rounded(.up))
        let cut = Self(
            file: small ? file + "-s" : file, wide: Int(wide), high: Int(high), x: lies.minX - left, y: lies.minY - top, width: lies.width,
            height: lies.height)
        return Fit(cut: cut, square: CGAffineTransform(a: wide, b: 0, c: 0, d: high, tx: left, ty: top).concatenating(at.inverted()))
    }
}

struct Glow: Hashable, Sendable {
    let tint: Tint
    let middle: Double
    let soft: Double
}

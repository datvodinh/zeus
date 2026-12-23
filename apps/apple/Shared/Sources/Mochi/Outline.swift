import Foundation

struct Dot: Equatable {
    var x: Double
    var z: Double
}

struct Outline {
    var dots: [Dot]
    var stroke: Double

    private static let half = 20
    private static let edge = 0.036
    private static let round = 2.25

    static let closed: Outline = {
        let dots = (0...half).map { i -> Dot in
            let u = Double(i) / Double(half) * 2 - 1
            return Dot(x: 0.17 * u, z: 0.045 - 0.11 * (1 - u * u))
        }
        return Outline(dots: dots + dots.reversed(), stroke: 0.058)
    }()

    static func line(_ reach: Double) -> Outline {
        let dots = (0...half).map { Dot(x: -reach + 2 * reach * Double($0) / Double(half), z: 0) }
        return Outline(dots: dots + dots.reversed(), stroke: 0.045)
    }

    static func heart(_ size: Double) -> Outline {
        let last = 2 * half + 1
        let k = 0.0122 * size
        let dots = (0...last).map { i -> Dot in
            let a = Double.pi * (Double(i) / Double(last) * 2 - 1)
            let x = k * 16 * pow(sin(a), 3)
            let z = k * (13 * cos(a) - 5 * cos(2 * a) - 2 * cos(3 * a) - cos(4 * a) + 2.5)
            return Dot(x: x * 1.06, z: z * 1.04 - 0.085 * exp(-pow(a / 0.42, 2)))
        }
        return Outline(dots: dots, stroke: 0.012)
    }

    static func lids(
        rx: Double = 0.2, rz: Double = 0.245, top: Double = 1.2, slant: Double = 0, cheek: Double = 2.2
    ) -> Outline {
        let a = rx - edge
        let b = rz - edge
        let soft = 0.06
        var upper: [Dot] = []
        var lower: [Dot] = []
        for i in 0...half {
            let u = -a * cos(Double.pi * Double(i) / Double(half))
            let h = b * pow(max(0, 1 - pow(abs(u / a), round)), 1 / round)
            let lid = top * b + slant * u - (top < 1 ? edge * 0.3 : 0)
            let near = max(soft - abs(h - lid), 0) / soft
            let under = 1 - pow(u / (rx * 1.02), 2)
            upper.append(Dot(x: u, z: top < 1.1 ? min(h, lid) - near * near * soft * 0.25 : h))
            lower.append(Dot(x: u, z: cheek < 2.1 ? max(-h, -cheek * b + b * sqrt(max(0, under)) + edge * 0.9) : -h))
        }
        let open = zip(upper, lower).map { $0.z >= $1.z }
        let first = open.firstIndex(of: true) ?? 0
        let last = open.lastIndex(of: true) ?? half
        for i in 0...half where !open[i] {
            let j = i < first ? first : i > last ? last : i
            let corner = Dot(x: upper[j].x, z: (upper[j].z + lower[j].z) / 2)
            upper[i] = corner
            lower[i] = corner
        }
        return Outline(dots: upper + lower.reversed(), stroke: edge)
    }
}

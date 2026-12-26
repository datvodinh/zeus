import Foundation

struct Run: Hashable, Sendable {
    var x: Int
    var y: Int
    let wide: Int
}

struct Cells {
    let runs: [Run]
    let wide: Int
    let left: Double
    let right: Double

    init(_ outline: Outline, open: Double, cell: Double) {
        let tall = max(0.05, open)
        let stroke = outline.stroke
        let xs = outline.dots.map(\.x)
        let zs = outline.dots.map(\.z)
        let x0 = (xs.min() ?? 0) - stroke
        let x1 = (xs.max() ?? 0) + stroke
        let z0 = ((zs.min() ?? 0) - stroke) * tall
        let z1 = ((zs.max() ?? 0) + stroke) * tall
        let wide = max(1, whole((x1 - x0) / cell))
        let high = max(1, whole((z1 - z0) / cell))
        let sx = wide / (x1 - x0)
        let sz = high / (z1 - z0)
        let top = whole(-z1 * sz)
        let drop = top + z1 * sz
        self.wide = Int(wide)
        left = x0 * sx
        right = x1 * sx
        let found = Self.gather(Int(wide), Int(top)..<Int(top + high)) { x, y in
            outline.holds(Dot(x: (Double(x) + 0.5) / sx + x0, z: (drop - Double(y) - 0.5) / (sz * tall)))
        }
        runs = found.isEmpty ? [Run(x: 0, y: 0, wide: Int(wide))] : found
    }

    private static func gather(_ wide: Int, _ rows: Range<Int>, on: (Int, Int) -> Bool) -> [Run] {
        var runs: [Run] = []
        for y in rows {
            var x = 0
            while x < wide {
                guard on(x, y) else { x += 1; continue }
                let from = x
                while x + 1 < wide, on(x + 1, y) { x += 1 }
                runs.append(Run(x: from, y: y, wide: x - from + 1))
                x += 2
            }
        }
        return runs
    }
}

extension Outline {
    func holds(_ p: Dot) -> Bool {
        var turns = 0
        for i in dots.indices {
            let a = dots[i]
            let b = dots[(i + 1) % dots.count]
            let dx = b.x - a.x
            let dz = b.z - a.z
            let long = dx * dx + dz * dz
            let k = long > 0 ? clamp(((p.x - a.x) * dx + (p.z - a.z) * dz) / long, 0, 1) : 0
            let ox = p.x - a.x - k * dx
            let oz = p.z - a.z - k * dz
            if ox * ox + oz * oz <= stroke * stroke { return true }
            let side = dx * (p.z - a.z) - (p.x - a.x) * dz
            if a.z <= p.z, b.z > p.z, side > 0 { turns += 1 }
            if a.z > p.z, b.z <= p.z, side < 0 { turns -= 1 }
        }
        return turns != 0
    }
}

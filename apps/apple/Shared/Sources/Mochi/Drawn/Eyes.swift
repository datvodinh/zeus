import CoreGraphics

struct Eyes: Hashable, Sendable {
    let runs: [Run]
    let wide: Int
    let high: Int
    let side: Int
    let dark: Bool

    var pixels: (wide: Int, high: Int) { (wide * side + 2, high * side + 2) }
}

struct EyePlace {
    static let middle = 224.0
    private static let wide = 128.0
    private static let tall = 134.0
    private static let cell = 0.036

    private struct Seen {
        let outline: Outline
        let open: Double
        let cell: Double
        let cells: Cells
    }

    private let paper: Paper
    private let k: Double
    private let gap: Double
    private let smaller: Double
    private var seen: [Seen?] = [nil, nil]
    private var last: Eyes?

    init(_ shot: Shot) {
        paper = shot.paper
        k = paper.scale
        let close = clamp((170 - Double(paper.pixels) / paper.dots) / 66, 0, 1)
        gap = 0.94 * mix(1, 1.06, close) * mix(1.02, 1.1, close)
        smaller = (shot.look.hat == "glasses" ? 0.86 : 1) * mix(1, 1.24, close)
    }

    mutating func sprite(_ head: Head, _ stands: CGAffineTransform) -> Sprite {
        let plain = head.pose.eyes[0].plain
        let size = (plain == nil ? 0.76 : mix(0.76, 1, 0.3)) * smaller
        let side = max(paper.dots, whole(Self.cell * Self.tall * size * k))
        let cell = side / k
        var runs: [Run] = []
        for (i, eye) in head.pose.eyes.enumerated() {
            let out = i == 1 ? 1.0 : -1.0
            let cells = cells(i, eye.outline, open: i == 1 ? head.open.1 : head.open.0, cell: cell / (Self.tall * size))
            let looks = eye.looks ? 1.0 : 0
            let x = whole((eye.x - out * Eye.spread + 0.13 * eye.gaze.x * looks) * Self.wide / cell)
            let y = whole((eye.z - 1.02 + 0.09 * eye.gaze.z * looks) * 125 / cell)
            let apart = Eye.spread * Self.wide * gap / cell
            let from = i == 1 ? max(1, whole(apart + cells.left)) : -max(1, whole(apart - cells.right)) - Double(cells.wide)
            runs += cells.runs.map { Run(x: $0.x + Int(from + x), y: $0.y - Int(y), wide: $0.wide) }
        }
        let left = runs.map(\.x).min() ?? 0
        let top = runs.map(\.y).min() ?? 0
        let eyes = drawn(runs, left: left, top: top, side: Int(side))
        let ground = stands.translatedBy(x: Self.middle + head.body.lean.value * 30, y: 303 + (plain == .shut ? 0 : 5))
        let snaps = abs(ground.b) < 0.004 && abs(ground.c) < 0.004
        let grid =
            snaps
            ? CGAffineTransform(translationX: whole(ground.tx), y: whole(ground.ty))
            : CGAffineTransform(scaleX: 1 / k, y: 1 / k).concatenating(ground)
        let box = CGAffineTransform(
            a: Double(eyes.pixels.wide), b: 0, c: 0, d: Double(eyes.pixels.high), tx: Double(left) * side - 1, ty: Double(top) * side - 1)
        var hop = Hasher()
        hop.combine(eyes)
        hop.combine(left)
        hop.combine(top)
        return Sprite(art: .eyes(eyes), at: box.concatenating(grid), strength: 1 - 0.35 * head.dim, snaps: snaps, hop: hop.finalize())
    }

    private mutating func cells(_ i: Int, _ outline: Outline, open: Double, cell: Double) -> Cells {
        if let seen = seen[i], seen.open == open, seen.cell == cell, seen.outline == outline { return seen.cells }
        let cells = Cells(outline, open: open, cell: cell)
        seen[i] = Seen(outline: outline, open: open, cell: cell, cells: cells)
        return cells
    }

    private mutating func drawn(_ runs: [Run], left: Int, top: Int, side: Int) -> Eyes {
        let runs = runs.map { Run(x: $0.x - left, y: $0.y - top, wide: $0.wide) }
        if let last, last.side == side, last.runs == runs { return last }
        let eyes = Eyes(
            runs: runs, wide: runs.map { $0.x + $0.wide }.max() ?? 1, high: (runs.map(\.y).max() ?? 0) + 1, side: side, dark: paper.dark)
        last = eyes
        return eyes
    }
}

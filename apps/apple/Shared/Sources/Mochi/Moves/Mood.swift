import Foundation

public enum Mood: String, CaseIterable, Sendable {
    case ready, hello, think, work, write, read, screen, search, listen, queue, ask, done, thanks, ship, error, offline, sleep
}

struct Eye {
    enum Plain { case shut, line }

    var outline: Outline
    var x: Double
    var z = 1.02
    var open = 1.0
    var gaze = (x: 0.0, z: 0.0)
    var looks = false
    var plain: Plain?

    static let spread = 0.315
}

struct Pose {
    var eyes: [Eye]
    var sy = 0.0
    var lean = 0.0
    var roll = 0.0
    var ears = 0.0
    var lift = 0.0
    var dim = 0.0
}

private typealias Side = Double

private func eyes(_ make: (Side) -> Eye) -> [Eye] { [make(-1), make(1)] }

private func happy(_ side: Side, up: Double = 0, z: Double = 1.05) -> Eye {
    Eye(outline: .lids(rx: 0.235, rz: 0.235 + 0.05 * up, cheek: 0.68), x: side * Eye.spread, z: z)
}

extension Mood {
    static let pace = 60.0

    var frames: Int {
        switch self {
        case .ready: 432
        case .hello: 168
        case .think: 264
        case .work: 306
        case .write: 270
        case .read: 252
        case .screen: 216
        case .search: 200
        case .listen: 258
        case .queue: 360
        case .ask: 312
        case .done: 204
        case .thanks: 228
        case .ship: 222
        case .error: 342
        case .offline: 60
        case .sleep: 250
        }
    }

    var loop: Double { Double(frames) / Self.pace }
    var still: Double { self == .ready || self == .sleep ? 0 : 0.1 }

    func turning(_ rate: Double) -> Double {
        let turn = 2 * Double.pi
        return max(1, whole(rate * loop / turn)) * turn / loop
    }

    private func waves(_ t: Double, _ times: Double, _ phase: Double = 0) -> Double { wave(t, times / loop, phase) }

    func pose(_ t: Double, toward: (x: Double, z: Double)? = nil) -> Pose {
        switch self {
        case .ready: ready(t, toward)
        case .hello: hello(t)
        case .think: think(t)
        case .work: work(t)
        case .write: write(t)
        case .read: read(t)
        case .screen: screen(t)
        case .search: search(t)
        case .listen: listen(t)
        case .queue: queue(t)
        case .ask: ask(t)
        case .done: done(t)
        case .thanks: thanks(t)
        case .ship: ship(t)
        case .error: error(t)
        case .offline: offline()
        case .sleep: sleep(t)
        }
    }

    private func eye(
        _ side: Side, _ outline: Outline, x: Double? = nil, z: Double = 1.02, open: Double = 1, gaze: (x: Double, z: Double) = (0, 0)
    ) -> Eye {
        Eye(outline: outline, x: x ?? side * Eye.spread, z: z, open: open, gaze: gaze, looks: true)
    }

    private func ready(_ t: Double, _ toward: (x: Double, z: Double)?) -> Pose {
        let gaze = toward ?? held(t, 7.2, [(0, (0, 0.05)), (1.9, (0.42, 0.12)), (3.1, (0.3, -0.1)), (4, (-0.42, 0.12)), (5.6, (0, 0.05))])
        return Pose(
            eyes: eyes { eye($0, .lids(), open: blinks(t, 7.2, [1.75, 5.45, 5.75]), gaze: gaze) },
            sy: 0.012 * waves(t, 2), lean: gaze.x * 0.02, ears: 0.12 * pulse(t, 7.2, 3, 0.12))
    }

    private func hello(_ t: Double) -> Pose {
        let wide = Outline.lids(rx: 0.21, rz: 0.265)
        let winks = within(t, 2.8) > 0.6
        return Pose(
            eyes: [eye(-1, wide, z: 1.04), winks ? happy(1, z: 1.03) : eye(1, wide, z: 1.04)],
            sy: 0.02 * waves(t, 4), roll: 0.07 * waves(t, 2), ears: 0.15 * waves(t, 4))
    }

    private func think(_ t: Double) -> Pose {
        let right = held(t, 4.4, [(0, 1.0), (2.2, 0.0)])
        let g = right > 0 ? 0.44 : -0.44
        return Pose(
            eyes: eyes { s in
                let w = s < 0 ? right : 1 - right
                return eye(
                    s, .lids(rz: 0.255 - 0.065 * w, top: 0.98 - 0.44 * w, slant: 0.1 * s),
                    x: s * Eye.spread + g * 0.13, z: 1.1, open: blinks(t, 4.4, [2.12, 4.32]), gaze: (g, 0.44 - 0.18 * w))
            },
            sy: 0.01 * waves(t, 2), roll: g * 0.09)
    }

    private func work(_ t: Double) -> Pose {
        let g = 0.48 * waves(t, 6)
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.205, top: 0.36, slant: 0.03 * $0), z: 1, open: blinks(t, 5.1, [4.4]), gaze: (g, -0.06)) },
            sy: 0.03 * waves(t, 9), lean: g * 0.02)
    }

    private func write(_ t: Double) -> Pose {
        let c = within(t, 1.5) / 1.5
        let g = c < 0.82 ? mix(-0.5, 0.5, c / 0.82) : mix(0.5, -0.5, (c - 0.82) / 0.18)
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.195, rz: 0.225, top: 0.12), z: 0.92, open: blinks(t, 4.5, [2.75]), gaze: (g, -0.36)) },
            sy: -0.015 + 0.008 * waves(t, 9), lean: g * 0.02)
    }

    private func read(_ t: Double) -> Pose {
        let p = within(t, 4.2)
        let row = (p / 1.4).rounded(.down)
        let q = within(p, 1.4) / 1.4
        let stops = [-0.5, -0.17, 0.16, 0.48]
        let g = q < 0.84 ? stops[min(3, Int(q / 0.21))] : mix(0.48, -0.5, (q - 0.84) / 0.16)
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.19, rz: 0.225, top: 0.74), z: 1, open: blinks(t, 4.2, [4.08]), gaze: (g, 0.02 - 0.16 * row)) },
            sy: -0.008 * row + 0.008 * waves(t, 2), lean: g * 0.035)
    }

    private func screen(_ t: Double) -> Pose {
        let gaze: (x: Double, z: Double) = held(t, 3.6, [(0, (-0.44, 0.22)), (0.9, (0.42, 0.3)), (1.8, (0.3, -0.22)), (2.7, (-0.32, -0.14))])
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.19, rz: 0.235), z: 1.04, open: blinks(t, 3.6, [2.62]), gaze: gaze) },
            sy: -0.055 * pulse(t, 0.9, 0.42, 0.1), lean: gaze.x * 0.05, roll: gaze.x * 0.05)
    }

    private func search(_ t: Double) -> Pose {
        let g = 0.46 * waves(t, 1)
        let q = g / 0.92 + 0.5
        return Pose(
            eyes: eyes { s in
                let w = s > 0 ? q : 1 - q
                return eye(s, .lids(rx: 0.15 + 0.085 * w, rz: 0.15 + 0.14 * w), x: s * Eye.spread + g * 0.13, z: 1.04, gaze: (g * 0.85, 0))
            },
            lean: g * 0.09, roll: g * 0.05)
    }

    private func listen(_ t: Double) -> Pose {
        let a = abs(waves(t, 3)) * 0.6 + 0.4 * abs(waves(t, 5, 0.11))
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.195 + 0.025 * a, rz: 0.25 + 0.065 * a), z: 1.06, open: blinks(t, 4.3, [3.6]), gaze: (0, 0.16)) },
            sy: 0.035 * a, ears: 0.22 * a)
    }

    private func queue(_ t: Double) -> Pose {
        let g = held(t, 6, [(0, -0.44), (2.9, 0.44)])
        return Pose(
            eyes: eyes {
                eye($0, .lids(rx: 0.21, rz: 0.22, top: 0.1, slant: -0.12 * $0), z: 0.99, open: blinks(t, 6, [2.5, 5.6], 0.3), gaze: (g, -0.34))
            },
            sy: -0.03 + 0.018 * waves(t, 2))
    }

    private func ask(_ t: Double) -> Pose {
        let c = within(t, 2.6)
        let j = c < 1 ? max(0, wave(c, 1)) : 0
        return Pose(
            eyes: eyes { eye($0, .lids(rx: 0.245, rz: 0.3 + 0.02 * j), z: 1.07, open: blinks(t, 5.2, [4.5]), gaze: (0.06, 0.36)) },
            sy: 0.05 * j - 0.05 * pulse(t, 2.6, 0.5, 0.12), ears: 0.2 * j, lift: 0.15 * j)
    }

    private func done(_ t: Double) -> Pose {
        let c = within(t, 1.7)
        let j = c < 0.62 ? sin(Double.pi * c / 0.62) : 0
        return Pose(
            eyes: eyes { happy($0, up: j) },
            sy: (j > 0 ? 0.09 : 0) - 0.1 * pulse(t, 1.7, 0.62, 0.14), roll: 0.05 * waves(t, 1), ears: -0.3 * j, lift: 0.2 * j)
    }

    private func thanks(_ t: Double) -> Pose {
        let p = pow(max(0, waves(t, 4)), 2)
        return Pose(
            eyes: eyes { Eye(outline: .heart(1 + 0.13 * p), x: $0 * Eye.spread, z: 1.03) },
            sy: 0.04 * p, roll: 0.03 * waves(t, 2))
    }

    private func ship(_ t: Double) -> Pose {
        Pose(
            eyes: eyes { eye($0, .lids(rx: 0.215, rz: 0.27), z: 1.12, open: blinks(t, 3.7, [3.1]), gaze: (0, 0.46)) },
            sy: 0.055 + 0.012 * waves(t, 2, 0.25), ears: -0.28 - 0.06 * waves(t, 2), lift: 0.16 + 0.05 * waves(t, 2))
    }

    private func error(_ t: Double) -> Pose {
        Pose(
            eyes: eyes {
                eye(
                    $0, .lids(rx: 0.225, rz: 0.26, top: 0.22, slant: -0.78 * $0), z: 0.97 + 0.01 * waves(t, 2),
                    open: blinks(t, 5.7, [3.2], 0.14), gaze: (-0.05, -0.36))
            },
            sy: -0.045 + 0.01 * waves(t, 2), roll: 0.1, ears: 0.5)
    }

    private func offline() -> Pose {
        Pose(eyes: eyes { Eye(outline: .line(0.12), x: $0 * Eye.spread, plain: .line) }, sy: -0.03, dim: 1)
    }

    private func sleep(_ t: Double) -> Pose {
        Pose(
            eyes: eyes { Eye(outline: .closed, x: $0 * Eye.spread, z: 0.92 + 0.012 * waves(t, 1), plain: .shut) },
            sy: 0.03 * waves(t, 1) - 0.05, ears: 0.42)
    }
}

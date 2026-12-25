import Foundation

func mix(_ a: Double, _ b: Double, _ k: Double) -> Double { a + (b - a) * k }

func clamp(_ v: Double, _ low: Double, _ high: Double) -> Double { max(low, min(high, v)) }

func whole(_ v: Double) -> Double { (v + 0.5).rounded(.down) }

func near(_ rate: Double, _ seconds: Double) -> Double { 1 - exp(-seconds * rate) }

func wave(_ t: Double, _ perSecond: Double, _ phase: Double = 0) -> Double {
    sin(2 * Double.pi * (t * perSecond + phase))
}

func within(_ t: Double, _ every: Double) -> Double {
    let rest = t.truncatingRemainder(dividingBy: every)
    return rest < 0 ? rest + every : rest
}

func held<T>(_ t: Double, _ every: Double, _ steps: [(from: Double, value: T)]) -> T {
    let at = within(t, every)
    return (steps.last { at >= $0.from } ?? steps[0]).value
}

func pulse(_ t: Double, _ every: Double, _ at: Double, _ half: Double) -> Double {
    let off = abs(within(t - at, every) - half)
    return off < half ? 1 - off / half : 0
}

func blinks(_ t: Double, _ every: Double, _ at: [Double], _ half: Double = 0.085) -> Double {
    let shut = at.map { pulse(t, every, $0, half) }.max() ?? 0
    return 1 - pow(shut, 0.7) * 0.95
}

struct Drift {
    private(set) var value = 0.0
    private var off = 0.0

    mutating func follow(_ to: Double, _ seconds: Double, jumps: Bool) {
        if jumps { off = value - to }
        off *= exp(-seconds * 8)
        value = to + off
    }
}

struct Spring {
    var value: Double
    var velocity = 0.0

    init(_ value: Double) {
        self.value = value
    }

    mutating func pull(to: Double, stiff: Double, damp: Double, seconds: Double, steps: Int = 2) {
        let h = seconds / Double(steps)
        for _ in 0..<steps {
            velocity += ((to - value) * stiff - velocity * damp) * h
            value += velocity * h
        }
    }

    mutating func rest(_ at: Double) {
        value = at
        velocity = 0
    }

    func settled(_ at: Double) -> Bool { abs(at - value) < 0.002 && abs(velocity) < 0.02 }
}

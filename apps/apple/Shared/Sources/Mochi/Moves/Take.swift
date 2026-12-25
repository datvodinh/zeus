import CoreGraphics
import Foundation
import QuartzCore

struct Loop: @unchecked Sendable {
    let film: Film
    let first: Head
    let spin: CAKeyframeAnimation?
    let frames: Int
}

actor Loops {
    static let shared = Loops()
    private static let most = 24
    private var kept: [Shot: Task<Loop, Never>] = [:]
    private var order: [Shot] = []

    func loop(_ shot: Shot) async -> Loop {
        if let task = kept[shot] { return await task.value }
        let task = Task.detached(priority: .userInitiated) { Loop(shot) }
        kept[shot] = task
        order.append(shot)
        if order.count > Self.most { kept.removeValue(forKey: order.removeFirst()) }
        return await task.value
    }
}

extension Loop {
    init(_ shot: Shot) {
        let frames = shot.look.mood.frames
        var head = Head(shot.look, rests: false, from: 0)
        head.wind(frames * Int((2 / shot.look.mood.loop).rounded(.up)))
        let first = head
        var drawing = Drawing(shot)
        var sheets: [[Sprite?]] = []
        for _ in 0..<frames {
            sheets.append(drawing.sprites(head))
            head.beat()
        }
        sheets.append(sheets[0])
        let turns = Head.spins(shot.look)
        self.init(
            film: Film(sheets, shot.paper, trims: true, spins: shot.look.hat == "propeller"), first: first,
            spin: turns > 0 ? Self.spin(shot, first, turns) : nil, frames: frames)
    }

    private static func spin(_ shot: Shot, _ first: Head, _ turns: Double) -> CAKeyframeAnimation? {
        var drawing = Drawing(shot)
        let blades = (0...12).compactMap { i -> Sprite? in
            var head = first
            head.hat.spin = Double(i % 12)
            return drawing.sprites(head)[Part.hat.rawValue]
        }
        return Film.turning(blades, seconds: 12 / turns)
    }
}

struct Take: Sendable {
    private static let settles = 96
    private static let looksOn = 150

    let shot: Shot
    let rests: Bool
    let begin: Double
    let film: Film
    let loop: Loop?
    private let first: Head
    private let last: Head
    private let toward: (x: Double, z: Double)?
    private let frames: Int

    init(_ shot: Shot, rests: Bool, after: Take?, loop: Loop?, toward: (x: Double, z: Double)?, at begin: Double) {
        var head = after?.head(at: begin) ?? Head(shot.look, rests: rests)
        head.change(shot.look, rests: rests)
        self.shot = shot
        self.rests = rests
        self.begin = begin
        self.loop = loop
        self.toward = toward
        frames = Self.settles + (toward == nil ? 0 : Self.looksOn)
        first = head
        var drawing = Drawing(shot)
        var sheets = [drawing.sprites(head)]
        for i in 0..<frames {
            head.beat(toward: i < Self.looksOn ? toward : nil)
            sheets.append(drawing.sprites(head))
        }
        last = head
        film = Film(sheets, shot.paper)
    }

    static func make(_ act: Act, after: Take?, toward: (x: Double, z: Double)?) async -> Take {
        let loop = act.moves ? await Loops.shared.loop(act.shot) : nil
        return await Task.detached(priority: .userInitiated) {
            Take(act.shot, rests: !act.moves, after: after, loop: loop, toward: toward, at: CACurrentMediaTime())
        }.value
    }

    var follows: Bool { toward != nil }
    var joins: Double { begin + film.seconds - last.t }
    var spinsFrom: Double { begin + film.seconds - last.hat.spin / max(0.01, Head.spins(shot.look)) }

    func head(at time: Double) -> Head {
        let passed = max(0, Int((time - begin) * Mood.pace))
        guard passed > frames, let loop else {
            var head = first
            for i in 0..<min(passed, frames) { head.beat(toward: i < Self.looksOn ? toward : nil) }
            return head
        }
        let beyond = passed - frames
        var head = loop.first
        head.wind((last.frame + beyond) % loop.frames)
        head.hat.spin = (last.hat.spin + Head.spins(shot.look) * Double(beyond) / Mood.pace).truncatingRemainder(dividingBy: 12)
        return head
    }
}

extension Head {
    fileprivate mutating func wind(_ frames: Int) {
        for _ in 0..<frames { beat() }
    }
}

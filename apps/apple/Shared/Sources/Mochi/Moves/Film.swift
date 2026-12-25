import CoreGraphics
import Foundation
import QuartzCore

struct Still: @unchecked Sendable {
    let at: CATransform3D
    let strength: Float
    let image: CGImage?

    static func sprites(_ shot: Shot) -> [Sprite?] {
        var drawing = Drawing(shot)
        return drawing.sprites(Head(shot.look, rests: true))
    }

    static func stills(_ sprites: [Sprite?], _ paper: Paper) -> [Still?] { sprites.map { $0.map { Film.still($0, paper) } } }
}

struct Film: @unchecked Sendable {
    typealias Strip = [CAKeyframeAnimation]

    private struct Key<Value> {
        let time: Double
        let value: Value
    }

    let strips: [Strip]
    let last: [Still?]
    let seconds: Double

    init(_ frames: [[Sprite?]], _ paper: Paper, trims: Bool = false, spins: Bool = false) {
        seconds = Double(frames.count - 1) / Mood.pace
        var strips: [Strip] = []
        for part in Part.allCases {
            let sprites = Self.filled(frames.map { $0[part.rawValue] })
            let there = frames.map { $0[part.rawValue] != nil }
            guard !sprites.isEmpty else {
                strips.append([])
                continue
            }
            var strip = Self.moves(sprites, paper, trims: trims) + Self.fades(sprites, there, trims: trims)
            if !(spins && part == .hat) { strip += Self.looks(sprites, trims: trims) }
            for one in strip { one.duration = seconds }
            strips.append(strip)
        }
        self.strips = strips
        last = Still.stills(frames.last ?? [], paper)
    }

    static func still(_ sprite: Sprite, _ paper: Paper) -> Still {
        Still(at: layered(sprite.at, paper), strength: Float(clamp(sprite.strength, 0, 1)), image: Pictures.shared.image(sprite.art))
    }

    static func turning(_ frames: [Sprite], seconds: Double) -> CAKeyframeAnimation? {
        let strip = looks(frames, trims: true).first
        strip?.duration = seconds
        return strip
    }

    private static func filled(_ sprites: [Sprite?]) -> [Sprite] {
        guard var near = sprites.lazy.compactMap({ $0 }).first else { return [] }
        return sprites.map { sprite in
            near = sprite ?? near
            return near
        }
    }

    private static func moves(_ sprites: [Sprite], _ paper: Paper, trims: Bool) -> Strip {
        let end = Double(sprites.count - 1)
        if trims, sprites.allSatisfy({ $0.at.lies(at: sprites[0].at) }) { return [] }
        var keys = [Key(time: 0, value: sprites[0].at)]
        for i in sprites.indices.dropFirst() {
            let (before, now) = (sprites[i - 1], sprites[i])
            let time = Double(i) / end
            if !now.snaps, !before.snaps, now.hop == before.hop {
                keys.append(Key(time: time, value: now.at))
            } else if now.at != before.at {
                keys.append(Key(time: time, value: before.at))
                keys.append(Key(time: time, value: now.at))
            }
        }
        if keys.last?.time != 1 { keys.append(Key(time: 1, value: sprites[sprites.count - 1].at)) }
        return [animation("transform", keys.map { Key(time: $0.time, value: NSValue(caTransform3D: layered($0.value, paper))) })]
    }

    private static func fades(_ sprites: [Sprite], _ there: [Bool], trims: Bool) -> Strip {
        let end = Double(sprites.count - 1)
        let strong = zip(sprites, there).map { $1 ? clamp($0.strength, 0, 1) : 0 }
        if trims, strong.allSatisfy({ abs($0 - strong[0]) < 0.002 }) { return [] }
        return [animation("opacity", strong.enumerated().map { Key(time: Double($0) / end, value: $1 as NSNumber) })]
    }

    private static func looks(_ sprites: [Sprite], trims: Bool) -> Strip {
        let end = Double(sprites.count - 1)
        let turns = sprites.indices.dropLast().filter { $0 == 0 || sprites[$0].art != sprites[$0 - 1].art }
        if trims, turns.count < 2 { return [] }
        let images = turns.compactMap { i in Pictures.shared.image(sprites[i].art).map { Key(time: Double(i) / end, value: $0) } }
        guard !images.isEmpty else { return [] }
        let strip = animation("contents", images)
        strip.calculationMode = .discrete
        strip.keyTimes?.append(1)
        return [strip]
    }

    private static func animation(_ path: String, _ keys: [Key<some Any>]) -> CAKeyframeAnimation {
        let animation = CAKeyframeAnimation(keyPath: path)
        animation.values = keys.map(\.value)
        animation.keyTimes = keys.map { $0.time as NSNumber }
        animation.preferredFrameRateRange = CAFrameRateRange(minimum: 30, maximum: 60, preferred: 60)
        return animation
    }

    private static func layered(_ at: CGAffineTransform, _ paper: Paper) -> CATransform3D {
        let points = at.concatenating(CGAffineTransform(scaleX: 1 / paper.dots, y: 1 / paper.dots))
        #if os(macOS)
            let up = CGAffineTransform(a: 1, b: 0, c: 0, d: -1, tx: 0, ty: 1)
            let down = CGAffineTransform(a: 1, b: 0, c: 0, d: -1, tx: 0, ty: Double(paper.pixels) / paper.dots)
            return CATransform3DMakeAffineTransform(up.concatenating(points).concatenating(down))
        #else
            return CATransform3DMakeAffineTransform(points)
        #endif
    }
}

extension CGAffineTransform {
    fileprivate func lies(at other: Self) -> Bool {
        abs(a - other.a) < 0.02 && abs(b - other.b) < 0.02 && abs(c - other.c) < 0.02 && abs(d - other.d) < 0.02
            && abs(tx - other.tx) < 0.02 && abs(ty - other.ty) < 0.02
    }
}

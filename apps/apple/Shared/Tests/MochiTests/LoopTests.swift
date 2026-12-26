import CoreGraphics
import Foundation
import Testing

@testable import Mochi

struct LoopTests {
    private func round(_ shot: Shot) -> (sheets: [[Sprite?]], next: [Sprite?]) {
        let mood = shot.look.mood
        var head = Head(shot.look, rests: false, from: 0)
        for _ in 0..<mood.frames * Int((2 / mood.loop).rounded(.up)) { head.beat() }
        var drawing = Drawing(shot)
        var sheets: [[Sprite?]] = []
        for _ in 0..<mood.frames {
            sheets.append(drawing.sprites(head))
            head.beat()
        }
        return (sheets, drawing.sprites(head))
    }

    private func apart(_ one: [Sprite?], _ other: [Sprite?]) -> Double {
        zip(one, other).reduce(0) { most, pair in
            guard let a = pair.0, let b = pair.1 else { return pair.0 == nil && pair.1 == nil ? most : .infinity }
            guard a.hop == b.hop else { return .infinity }
            let far = [a.at.a - b.at.a, a.at.b - b.at.b, a.at.c - b.at.c, a.at.d - b.at.d, a.at.tx - b.at.tx, a.at.ty - b.at.ty]
            return max(most, far.map { abs(Double($0)) }.max() ?? 0)
        }
    }

    @Test(arguments: Mood.allCases) func aMoodEndsWhereItBegan(_ mood: Mood) {
        let (start, end) = (mood.pose(0), mood.pose(mood.loop))
        for part in [\Pose.sy, \.lean, \.roll, \.ears, \.lift, \.dim] {
            #expect(abs(start[keyPath: part] - end[keyPath: part]) < 0.001, "\(part)")
        }
        for (a, b) in zip(start.eyes, end.eyes) {
            let far = [a.x - b.x, a.z - b.z, a.open - b.open, a.gaze.x - b.gaze.x, a.gaze.z - b.gaze.z]
            #expect(far.allSatisfy { abs($0) < 0.001 })
        }
        for rate in [1.36, 1.7, 2.1, 3.2, 8.5] { #expect(abs(sin(mood.loop * mood.turning(rate))) < 0.001) }
    }

    @Test(arguments: Mood.allCases) func aLoopGoesRoundWithoutAJump(_ mood: Mood) {
        for shot in Dressed.shots(mood) {
            let (sheets, next) = round(shot)
            #expect(apart(sheets[0], next) < 0.05, "\(shot.look.hat)")
        }
    }

    @Test(arguments: Mood.allCases) func aHeadThatComesFromAnotherMoodMeetsTheLoop(_ mood: Mood) {
        for shot in Dressed.shots(mood) {
            let (sheets, _) = round(shot)
            var before = shot.look
            before.mood = mood == .think ? .ship : .think
            before.item = ""
            var head = Head(before, rests: false)
            for _ in 0..<77 { head.beat() }
            head.change(shot.look, rests: false)
            for _ in 0..<96 { head.beat() }
            var drawing = Drawing(shot)
            #expect(apart(drawing.sprites(head), sheets[head.frame % mood.frames]) < 0.3, "\(shot.look.hat)")
        }
    }

    @Test(arguments: Mood.allCases) func upStraightTheEyesStandOnWholePixels(_ mood: Mood) {
        for shot in Dressed.shots(mood) {
            for sprite in round(shot).sheets.compactMap({ $0[Part.eyes.rawValue] }) where sprite.snaps {
                let at = [sprite.at.a, sprite.at.d, sprite.at.tx, sprite.at.ty]
                #expect(at.allSatisfy { $0 == $0.rounded() }, "\(shot.look.hat)")
            }
        }
    }
}

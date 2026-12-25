import QuartzCore
import Testing

@testable import Mochi

struct FilmTests {
    private func strips(_ mood: Mood) -> [CAKeyframeAnimation] {
        Dressed.shots(mood).flatMap { shot in
            let loop = Loop(shot)
            let take = Take(shot, rests: false, after: nil, loop: loop, toward: nil, at: 0)
            return loop.film.strips.flatMap { $0 } + take.film.strips.flatMap { $0 } + [loop.spin].compactMap { $0 }
        }
    }

    @Test(arguments: [Mood.ready, .write, .ask, .sleep]) func theKeysOfAFilmRiseFromItsStartToItsEnd(_ mood: Mood) {
        for strip in strips(mood) {
            let times = (strip.keyTimes ?? []).map(\.doubleValue)
            #expect(times.first == 0 && times.last == 1, "\(strip.keyPath ?? "")")
            #expect(zip(times, times.dropFirst()).allSatisfy { $0 <= $1 })
            #expect(times.count == (strip.values?.count ?? 0) + (strip.calculationMode == .discrete ? 1 : 0))
            #expect(strip.duration > 0)
        }
    }

    @Test func aHeadFoundLongAfterItsEntranceStandsInTheLoop() {
        for shot in Dressed.shots(.think) {
            let loop = Loop(shot)
            let take = Take(shot, rests: false, after: nil, loop: loop, toward: nil, at: 0)
            let late = take.head(at: take.film.seconds + 5 * shot.look.mood.loop)
            #expect(abs(late.t - take.head(at: take.film.seconds).t) < 0.001)
            #expect(abs(late.body.sy.value - take.head(at: take.film.seconds).body.sy.value) < 0.002)
        }
    }
}

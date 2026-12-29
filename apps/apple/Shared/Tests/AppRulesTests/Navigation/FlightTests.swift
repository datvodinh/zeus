import AppRules
import Testing

struct FlightTests {
    private let flight = Flight(x: -500, y: 280, scale: 0.15)

    @Test func itBeginsInTheWindowAndEndsOnTheButton() {
        let (begins, ends) = (flight.at(0), flight.at(1))
        #expect((begins.x, begins.y, begins.scale) == (0, 0, 1))
        #expect(ends.x == -500)
        #expect(abs(ends.y - 280) < 1e-9)
        #expect(abs(ends.scale - 0.15) < 1e-9)
    }

    @Test func timeOutsideTheFlightKeepsItAtAnEnd() {
        #expect(flight.at(-1) == flight.at(0))
        #expect(flight.at(2) == flight.at(1))
    }

    @Test func itGetsNearerAndSmallerAllTheTime() {
        let points = (0...60).map { flight.at(Double($0) / 60) }
        for (was, now) in zip(points, points.dropFirst()) {
            #expect(now.x < was.x)
            #expect(now.scale < was.scale)
        }
    }
}

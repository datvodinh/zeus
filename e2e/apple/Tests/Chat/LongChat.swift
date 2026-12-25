import XCTest

/// A chat of many screens. The feed only guesses how high the messages are that it has not drawn yet.
extension AppCase {
    /// Notes of one paragraph up to six, each paragraph with words of its own.
    func uneven(_ project: String, _ name: String, _ count: Int = 24) async throws {
        for i in 1...count {
            let words = "the refund export needs the charge id, the credit note and the amount on one line."
            try await broker.chat(project, (0...i % 6).map { "\(name), note \(i).\($0): \(words)" }.joined(separator: "\n\n"))
        }
    }

    /// Goes from the end up to the first note by equal steps. What is on the page moves as far as the finger each
    /// time, and a message that comes on the way moves nothing.
    func climbs(_ project: String, _ name: String) async throws {
        let first = "\(name), note 1.0"
        var was = try notes(name)
        var steps: [CGFloat] = []
        while (was.first { $0.key.hasPrefix(first) }?.value ?? 0) < 60, steps.count < 40 {
            if steps.count == 4 {
                try await broker.chat(project, "One more for \(name).")
                try await Task.sleep(for: .seconds(2))
                let now = try notes(name)
                XCTAssertEqual(try moved(was, now), 0, accuracy: 2, "a new message moved what you read")
                was = now
            }
            up()
            let now = try notes(name)
            steps.append(try moved(was, now))
            was = now
        }
        let went = steps.map { Int($0) }
        XCTAssertTrue(said(first).isHittable, "the first note is out of reach after \(went)")
        let usual = steps.sorted()[steps.count / 2]
        XCTAssertGreaterThan(usual, 100, "the page hardly moved: \(went)")
        for (i, by) in steps.dropLast().enumerated() {
            XCTAssertEqual(by, usual, accuracy: 30, "the page jumped in step \(i + 1): \(went)")
        }
    }

    /// One step up, held at its end so that the page does not run on.
    func up() {
        let x = el("composer").frame.midX
        let at = { (y: CGFloat) in
            self.app.coordinate(withNormalizedOffset: .zero).withOffset(CGVector(dx: x, dy: self.app.frame.height * y))
        }
        at(0.28).press(forDuration: 0.05, thenDragTo: at(0.7), withVelocity: .slow, thenHoldForDuration: 0.3)
    }

    /// How high each paragraph on the page stands.
    private func notes(_ name: String) throws -> [String: CGFloat] {
        var out: [String: CGFloat] = [:]
        var rest = [try app.snapshot()]
        while let one = rest.popLast() {
            if one.label.hasPrefix("\(name), note ") { out[one.label] = one.frame.minY }
            rest += one.children
        }
        return out
    }

    private func moved(_ was: [String: CGFloat], _ now: [String: CGFloat]) throws -> CGFloat {
        let by = now.compactMap { note, y in was[note].map { y - $0 } }.sorted()
        return try XCTUnwrap(by.isEmpty ? nil : by[by.count / 2], "nothing stayed on the page")
    }
}

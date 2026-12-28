import AppRules
import Testing

struct KindPartTests {
    @Test func `every icon is read whole, starts with a move and stays in its box`() {
        for kind in KindIcon.allCases {
            for part in [kind.main, kind.rest].compactMap(\.self) {
                let steps = part.steps
                #expect(!steps.isEmpty, "\(kind)")
                if case .move? = steps.first {} else { Issue.record("\(kind) starts with no move") }
                #expect(steps.flatMap(\.points).allSatisfy { (0...KindIcon.size).contains($0.x) && (0...KindIcon.size).contains($0.y) }, "\(kind)")
                #expect(part.isLine || steps.last == .close, "\(kind)")
            }
        }
    }

    @Test func `a path is the steps its letters say`() {
        #expect(
            KindPart.solid("M7 7.5L2.5 12C1 2 3 4 5 6Z").steps == [
                .move(.init(7, 7.5)), .line(.init(2.5, 12)), .curve(.init(5, 6), by: .init(1, 2), .init(3, 4)), .close
            ])
    }

    @Test(arguments: ["M1", "M1 2L3", "M1 2C1 2 3 4", "M1 2A1 2", "m1 2 3 4"])
    func `a path that is not plain draws nothing`(path: String) {
        #expect(KindPart.line(path).steps.isEmpty)
    }
}

extension KindPart.Step {
    fileprivate var points: [KindPart.Point] {
        switch self {
        case .move(let p), .line(let p): [p]
        case .curve(let p, let a, let b): [p, a, b]
        case .close: []
        }
    }
}

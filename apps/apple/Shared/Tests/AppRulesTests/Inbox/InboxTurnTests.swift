import AppRules
import Testing

struct InboxTurnTests {
    private let all = ["web", "docs", "pay", "mac"]

    private func shown(_ ids: [String], open: String?, next: String? = nil) -> String? {
        InboxTurn.shown(ids.map { [$0] }, open: open, next: next).map { ids[$0] }
    }

    @Test func afterAnAnswerTheOneBelowIsOpenAndAfterTheLastTheOneAbove() {
        #expect(all.map { InboxTurn.next(after: $0, in: all) } == ["docs", "pay", "mac", "pay"])
        #expect(InboxTurn.next(after: "web", in: ["web"]) == nil)
        #expect(InboxTurn.next(after: "gone", in: all) == nil)
    }

    @Test func theNextOneIsOpenAsSoonAsTheAnsweredOneLeavesAndNeverTheFirstBetween() {
        for id in all {
            let next = InboxTurn.next(after: id, in: all)
            #expect(shown(all, open: id, next: next) == id)
            #expect(shown(all.filter { $0 != id }, open: id, next: next) == next)
            #expect(shown(all.filter { $0 != id }, open: next) == next)
        }
    }

    @Test func withoutTheOneAskedForTheFirstIsOpen() {
        #expect(shown(all, open: nil) == "web")
        #expect(shown(all, open: nil, next: "pay") == "web")
        #expect(shown(all, open: "gone") == "web")
        #expect(shown(all, open: "gone", next: "gone too") == "web")
        #expect(shown([], open: "web", next: "docs") == nil)
    }

    @Test func aQuestionIsAlsoFoundByTheNameOfItsStep() {
        #expect(InboxTurn.shown([["web"], ["docs", "step"]], open: "step") == 1)
    }
}

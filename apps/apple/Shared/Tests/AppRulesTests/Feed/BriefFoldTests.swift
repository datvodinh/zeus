import AppRules
import Testing

struct BriefFoldTests {
    @Test func aShortBriefIsWhole() {
        #expect(!BriefFold.folds(whole: 54, cap: 160))
        #expect(!BriefFold.folds(whole: 160, cap: 160))
    }

    @Test func aBriefALineOrTwoOverIsWhole() {
        #expect(!BriefFold.folds(whole: 213, cap: 160))
    }

    @Test func aLongBriefFolds() {
        #expect(BriefFold.folds(whole: 214, cap: 160))
        #expect(BriefFold.folds(whole: 4_000, cap: 160))
    }

    @Test func aBriefNotYetMeasuredGoesByItsWords() {
        #expect(!BriefFold.folds(whole: 0, cap: 160))
        #expect(!BriefFold.likely("Fix the export button on Safari."))
        #expect(BriefFold.likely(String(repeating: "Find why export does nothing. ", count: 13)))
        #expect(BriefFold.likely((1...9).map { "Step \($0)" }.joined(separator: "\n")))
    }
}

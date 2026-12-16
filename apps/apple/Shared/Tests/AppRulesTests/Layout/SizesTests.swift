import AppRules
import Testing

/// Which sizes a window draws, and where each layout keeps its Text size step.
struct SizesTests {
    @Test func theDeskDrawsAtNineTenthsAndThePhoneAtItsOwn() {
        #expect(Sizes.of(.desk) == .desk)
        #expect(Sizes.of(.phone) == .phone)
        #expect(Sizes.desk.factor == 0.9)
        #expect(Sizes.phone.factor == 1)
    }

    @Test func anIPadIsAtTheMacsSizesOnlyWhileItDrawsTheDesk() {
        let regular = AppLayout.of(mac: false, phone: false, compactWidth: false)
        let compact = AppLayout.of(mac: false, phone: false, compactWidth: true)
        #expect(Sizes.of(regular) == Sizes.of(AppLayout.of(mac: true, phone: false, compactWidth: false)))
        #expect(Sizes.of(compact) == .phone)
    }

    @Test func anIPhoneOnItsSideKeepsItsOwnSizes() {
        #expect(Sizes.of(AppLayout.of(mac: false, phone: true, compactWidth: false)) == .phone)
    }

    @Test func theDefaultStepDrawsTheDesksSizes() {
        #expect(Sizes.grow(step: Sizes.defaultStep) == 1)
        #expect(Sizes.grow(step: Sizes.defaultStep, title: true) == 1)
        #expect(Sizes.deskFont(21, step: Sizes.defaultStep) == 19)
        #expect(Sizes.deskFont(17, step: Sizes.defaultStep) == 15)
        #expect(Sizes.deskFont(34, step: Sizes.defaultStep) == 31)
    }

    @Test func eachStepIsLargerThanTheOneBefore() {
        for step in 1..<Sizes.steps {
            #expect(Sizes.grow(step: step) > Sizes.grow(step: step - 1))
            #expect(Sizes.grow(step: step, title: true) > Sizes.grow(step: step - 1, title: true))
            #expect(Sizes.deskFont(21, step: step) > Sizes.deskFont(21, step: step - 1))
        }
    }

    @Test func aStepOutsideTheFiveIsTheNearestOne() {
        #expect(Sizes.clamp(-3) == 0)
        #expect(Sizes.clamp(9) == Sizes.steps - 1)
        #expect(Sizes.grow(step: 9) == Sizes.grow(step: Sizes.steps - 1))
        #expect(Sizes.body.count == Sizes.steps)
        #expect(Sizes.title.count == Sizes.steps)
    }

    @Test func anIPadsDeskKeepsItsOwnStep() {
        #expect(Sizes.desk.stepKey(mac: false) != Sizes.phone.stepKey(mac: false))
        #expect(Sizes.phone.stepKey(mac: false) == Sizes.key)
        #expect(Sizes.keys.contains(Sizes.desk.stepKey(mac: false)))
    }

    @Test func theMacKeepsTheStepItAlwaysHad() {
        #expect(Sizes.desk.stepKey(mac: true) == "textSize")
    }
}

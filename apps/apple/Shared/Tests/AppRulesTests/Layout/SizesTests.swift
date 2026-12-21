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

    @Test func theMacsWindowHasSizesOfItsOwn() {
        #expect(Sizes.of(.desk, mac: true) == .mac)
        #expect(Sizes.of(.phone, mac: true) == .phone)
        #expect(Sizes.mac.factor == 0.8)
        #expect(Sizes.mac.wide && Sizes.desk.wide && !Sizes.phone.wide)
    }

    @Test func theMacsTextFollowsApplesOwnPairOfScales() {
        let step = Sizes.defaultStep
        #expect(Sizes.macFont(17, step: step) == 14)
        #expect(Sizes.macFont(16, step: step) == 13)
        #expect(Sizes.macFont(14, step: step) == 11)
        #expect(Sizes.macFont(34, step: step) == 27)
        #expect(Sizes.macFont((Sizes.macChat / Sizes.mac.factor).rounded(), step: step) == Sizes.macChat)
    }

    @Test func nothingOnTheMacIsDrawnUnderTen() {
        for size in stride(from: 9.0, through: 34.0, by: 0.5) {
            #expect(Sizes.macFont(size, step: 0) >= 10)
        }
        #expect(Sizes.macFont(13, step: Sizes.defaultStep) == 11)
        #expect(Sizes.macFont(11, step: Sizes.defaultStep) == 10)
    }

    @Test func theMacsTextGrowsWithEachStep() {
        for step in 1..<Sizes.steps {
            #expect(Sizes.macFont(19, step: step) > Sizes.macFont(19, step: step - 1))
        }
    }

    @Test func anIPadsDeskKeepsItsTouchSizes() {
        let regular = AppLayout.of(mac: false, phone: false, compactWidth: false)
        let compact = AppLayout.of(mac: false, phone: false, compactWidth: true)
        #expect(Sizes.of(regular) == .desk)
        #expect(Sizes.of(compact) == .phone)
        #expect(Sizes.desk.font(21, step: Sizes.defaultStep) == 19)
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

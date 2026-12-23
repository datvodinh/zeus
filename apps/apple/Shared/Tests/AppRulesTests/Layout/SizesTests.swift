import AppRules
import Testing

struct SizesTests {
    @Test func aWindowDrawsTheSizesOfItsLayout() {
        #expect(Sizes.of(.phone) == .phone)
        #expect(Sizes.of(.desk) == .pad)
        #expect(Sizes.of(.desk, mac: true) == .mac)
        #expect(Sizes.of(.phone, mac: true) == .phone)
        #expect(Sizes.mac.wide && Sizes.pad.wide && !Sizes.phone.wide)
    }

    @Test func anIPadFollowsItsWidthAndAnIPhoneKeepsItsOwn() {
        #expect(Sizes.of(AppLayout.of(mac: false, phone: false, compactWidth: false)) == .pad)
        #expect(Sizes.of(AppLayout.of(mac: false, phone: false, compactWidth: true)) == .phone)
        #expect(Sizes.of(AppLayout.of(mac: false, phone: true, compactWidth: false)) == .phone)
    }

    @Test func aFreshInstallDrawsTheDesignsOwnSizes() {
        for size in [11.0, 13, 15, 17, 18, 28] {
            #expect(Sizes.points(size, step: Sizes.defaultStep) == size)
        }
    }

    @Test func eachStepIsLargerThanTheOneBefore() {
        for step in 1..<Sizes.steps {
            #expect(Sizes.points(17, step: step) > Sizes.points(17, step: step - 1))
        }
    }

    @Test func wordsLandOnHalfPointsAndNeverUnderTen() {
        #expect(Sizes.points(17, step: 0) == 15)
        #expect(Sizes.points(15, step: 2) == 16.5)
        #expect(Sizes.points(11, step: 0) == 10)
        #expect(Sizes.points(8, step: 0) == 8)
    }

    @Test func aStepOutsideTheFiveIsTheNearestOne() {
        #expect(Sizes.clamp(-3) == 0)
        #expect(Sizes.clamp(9) == Sizes.steps - 1)
        #expect(Sizes.factor(step: 9) == Sizes.factor(step: Sizes.steps - 1))
    }

    @Test func anIPadKeepsAStepForEachOfItsTwoLayouts() {
        #expect(Sizes.pad.stepKey != Sizes.phone.stepKey)
        #expect(Sizes.mac.stepKey == Sizes.phone.stepKey)
        #expect(Set(Sizes.keys) == [Sizes.pad.stepKey, Sizes.phone.stepKey])
    }
}

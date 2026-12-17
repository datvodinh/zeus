import AppRules
import Testing

struct FormLayingTests {
    @Test func aFormThatFitsDoesNotScroll() {
        #expect(!FormLaying.scrolls(room: 600, face: 240, row: 64, list: true))
        #expect(FormLaying.list(room: 600, face: 240, row: 64) == 296)
        #expect(!FormLaying.scrolls(room: 304, face: 240, row: 64, list: false))
    }

    @Test func theKeyboardLeavesNoRoomForTheListSoTheFormScrolls() {
        #expect(FormLaying.scrolls(room: 340, face: 240, row: 64, list: true))
        #expect(FormLaying.scrolls(room: 423, face: 240, row: 64, list: true))
        #expect(!FormLaying.scrolls(room: 424, face: 240, row: 64, list: true))
        #expect(FormLaying.scrolls(room: 200, face: 240, row: 64, list: false))
    }

    @Test func aFormNotYetMeasuredDoesNotScroll() {
        #expect(!FormLaying.scrolls(room: 0, face: 240, row: 64, list: true))
        #expect(FormLaying.list(room: 0, face: 240, row: 64) == 0)
    }
}

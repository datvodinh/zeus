import AppRules
import Testing

struct EscapeTests {
    @Test func thePaletteClosesFirstThenThePane() {
        #expect(EscapeStep.next(searching: true, pane: true) == .palette)
        #expect(EscapeStep.next(searching: true, pane: false) == .palette)
        #expect(EscapeStep.next(searching: false, pane: true) == .pane)
        #expect(EscapeStep.next(searching: false, pane: false) == .nothing)
    }
}

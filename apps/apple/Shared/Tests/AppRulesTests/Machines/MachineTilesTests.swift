import AppRules
import Testing

/// The Machines page on iPhone: one word a machine, a fixed order, and "Working" only for threads in a turn.
struct MachineTilesTests {
    @Test func oneWordForEachState() {
        #expect(MachineTiles.word(online: true, working: 2) == "Working")
        #expect(MachineTiles.word(online: true, working: 0) == "Ready")
        #expect(MachineTiles.word(online: false, working: 0) == "Offline")
        #expect(MachineTiles.word(online: false, working: 3) == "Offline")
        #expect(MachineTiles.word(online: true, working: 0, pending: true) == "Waiting")
    }

    @Test func loadIsThreeNumbers() {
        #expect(LoadWords.percent(0.384) == "38")
        #expect(LoadWords.percent(1) == "100")
        #expect(LoadWords.percent(0) == "0")
        #expect(LoadWords.percent(-1) == nil)
        #expect(LoadWords.freeGB(212_400_000_000) == "212")
        #expect(LoadWords.freeGB(9_460_000_000) == "9.5")
        #expect(LoadWords.freeGB(0) == "0")
        #expect(LoadWords.freeGB(-5) == nil)
    }

    @Test func theMachinePageSaysHowManyThreads() {
        #expect(MachineTiles.line(online: true, working: 1) == "Working on 1 thread")
        #expect(MachineTiles.line(online: true, working: 2) == "Working on 2 threads")
        #expect(MachineTiles.line(online: true, working: 0) == "Ready")
        #expect(MachineTiles.line(online: false, working: 2) == "Offline")
    }

    @Test func orderIsByNameAndNeverByState() {
        let keys = [
            TileKey(id: "c", name: "studio"), TileKey(id: "a", name: "Build box"),
            TileKey(id: "b", name: "build box"), TileKey(id: "d", name: "Air")
        ]
        #expect(MachineTiles.order(keys) == ["d", "a", "b", "c"])
        #expect(MachineTiles.order(keys.reversed()) == ["d", "a", "b", "c"])
    }

    @Test func onlyThreadsInATurnCountAsWorking() {
        let runs = [
            ThreadRun(id: "t1", machine: "m1", inTurn: true),
            ThreadRun(id: "t2", machine: "m1", inTurn: false),
            ThreadRun(id: "t3", machine: "m2", inTurn: true),
            ThreadRun(id: "t4", machine: "", inTurn: true)
        ]
        let by = MachineWork.byMachine(runs)
        #expect(by["m1"] == ["t1"])
        #expect(by["m2"] == ["t3"])
        #expect(by[""] == nil)
        #expect(by.count == 2)
    }

    @Test func aSingleMachineFillsTheWidth() {
        #expect(MachineTiles.columns(count: 1, roomy: false) == 1)
        #expect(MachineTiles.columns(count: 2, roomy: false) == 2)
        #expect(MachineTiles.columns(count: 5, roomy: false) == 2)
        #expect(MachineTiles.columns(count: 5, roomy: true) == 1)
    }
}

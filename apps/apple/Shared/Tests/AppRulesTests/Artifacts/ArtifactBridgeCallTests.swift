import AppRules
import Foundation
import Testing

/// A page's calls through the bridge: its rows to read, and in the viewer one to put or take away; a preview reads.
struct ArtifactBridgeCallTests {
    @Test func theViewerTakesEachCallAPageMakes() {
        #expect(ArtifactBridgeCall(["op": "list"], writes: true) == .list)
        #expect(ArtifactBridgeCall(["op": "put", "key": "t1", "value": "{\"done\":true}"], writes: true) == .put(key: "t1", json: "{\"done\":true}"))
        #expect(ArtifactBridgeCall(["op": "remove", "key": "t1"], writes: true) == .remove(key: "t1"))
    }

    @Test func aPreviewOnlyReads() {
        #expect(ArtifactBridgeCall(["op": "list"], writes: false) == .list)
        #expect(ArtifactBridgeCall(["op": "put", "key": "t1", "value": "1"], writes: false) == nil)
        #expect(ArtifactBridgeCall.refused(["op": "put"]) == "A preview only reads: open the page to change it.")
    }

    @Test func aCallMissingWhatItNeedsIsNone() {
        let bodies: [[String: Any]] = [["op": "put", "value": "1"], ["op": "put", "key": "t1"], ["op": "remove"], ["op": "drop"], ["key": "t1"]]
        for b in bodies { #expect(ArtifactBridgeCall(b, writes: true) == nil) }
        #expect(ArtifactBridgeCall("list", writes: true) == nil)
    }

    @Test func aRowReachesThePageWithItsJSONAsPut() {
        let r = ArtifactBridgeCall.row(key: "t1", json: "{\"done\":true}", by: "Dat", updatedMs: 5)
        #expect(r["key"] as? String == "t1" && r["value"] as? String == "{\"done\":true}" && r["by"] as? String == "Dat")
        #expect(r["updated"] as? Int64 == 5)
    }
}

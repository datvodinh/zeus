import AppRules
import Testing

@Suite struct HomeZoneTests {
    @Test(arguments: ["", "UTC", "Europe/Paris", "Etc/UTC"])
    func anAccountFollowsTheDeviceItIsUsedOn(account: String) {
        #expect(HomeZone.toTake(account, taken: nil, here: "Asia/Ho_Chi_Minh") == "Asia/Ho_Chi_Minh")
        #expect(HomeZone.toTake(account, taken: "Asia/Tokyo", here: "Asia/Ho_Chi_Minh") == "Asia/Ho_Chi_Minh")
    }

    @Test(arguments: ["", "UTC", "GMT", "Etc/UTC", "Etc/GMT"])
    func aDeviceOnUTCChangesNothing(here: String) {
        #expect(HomeZone.toTake("Asia/Tokyo", taken: nil, here: here) == nil)
        #expect(HomeZone.toTake("", taken: nil, here: here) == nil)
    }

    @Test func aDeviceThatStaysWhereItIsLeavesTheZoneAnotherOneSet() {
        #expect(HomeZone.toTake("Europe/Paris", taken: "Asia/Tokyo", here: "Asia/Tokyo") == nil)
        #expect(HomeZone.toTake("UTC", taken: "Asia/Tokyo", here: "Asia/Tokyo") == "Asia/Tokyo")
        #expect(HomeZone.toTake("Asia/Tokyo", taken: nil, here: "Asia/Tokyo") == nil)
    }
}

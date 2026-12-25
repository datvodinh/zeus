import AppRules
import Testing

@Suite struct HomeZoneTests {
    @Test(arguments: [
        ("", "Asia/Ho_Chi_Minh", "Asia/Ho_Chi_Minh"), ("UTC", "Asia/Ho_Chi_Minh", "Asia/Ho_Chi_Minh"), ("UTC", "Europe/Paris", "Europe/Paris"),
    ])
    func anAccountThatNeverChoseAZoneTakesTheDevices(account: String, here: String, want: String) {
        #expect(HomeZone.taken(by: account, here: here) == want)
    }

    @Test(arguments: [
        ("Europe/Paris", "Asia/Ho_Chi_Minh"), ("Etc/UTC", "Asia/Ho_Chi_Minh"), ("Asia/Tokyo", "UTC"), ("UTC", "UTC"), ("UTC", "GMT"), ("", ""),
        ("UTC", "Etc/UTC"),
    ])
    func aZoneYouChoseStaysAndADeviceOnUTCChangesNothing(account: String, here: String) {
        #expect(HomeZone.taken(by: account, here: here) == nil)
    }

    @Test func whatItTookIsNeverTakenAgain() {
        for here in ["Asia/Ho_Chi_Minh", "America/Los_Angeles", "Pacific/Chatham"] {
            let taken = HomeZone.taken(by: "UTC", here: here) ?? ""
            #expect(HomeZone.taken(by: taken, here: "Europe/Paris") == nil)
        }
    }

    @Test func utcIsAChoiceOfItsOwn() {
        #expect(HomeZone.shown("UTC") == HomeZone.utc)
        #expect(HomeZone.shown("") == HomeZone.utc)
        #expect(HomeZone.shown("Asia/Tokyo") == "Asia/Tokyo")
        #expect(HomeZone.taken(by: HomeZone.utc, here: "Asia/Tokyo") == nil)
    }
}

import Foundation

public enum HomeZone {
    public static let utc = "Etc/UTC"
    private static let unset: Set = ["", "UTC"]
    private static let none: Set = ["", "UTC", "GMT", utc, "Etc/GMT"]

    public static func shown(_ account: String) -> String { unset.contains(account) ? utc : account }

    public static func taken(by account: String, here: String) -> String? {
        unset.contains(account) && !none.contains(here) ? here : nil
    }
}

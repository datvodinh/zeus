public enum HomeZone {
    private static let unset: Set = ["", "UTC"]
    private static let none: Set = ["", "UTC", "GMT", "Etc/UTC", "Etc/GMT"]

    public static func toTake(_ account: String, taken: String?, here: String) -> String? {
        if none.contains(here) || here == account { return nil }
        return unset.contains(account) || here != taken ? here : nil
    }
}

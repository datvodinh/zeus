public enum StartLine {
    public static func words(_ title: String, by: String, ms: Int64, now: Int64 = Fmt.nowMs()) -> String {
        let said = title.replacing(" \u{00B7} ", with: ", ")
        return by == "schedule" || ms <= 0 ? said : "\(said), \(Fmt.midway(Fmt.mark(ms, now: now)))"
    }
}

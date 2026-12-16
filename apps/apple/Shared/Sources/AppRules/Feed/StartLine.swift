/// The line above a thread's start (docs/product/apps.md, A thread shows how it started).
public enum StartLine {
    /// Who started the thread and when: "Started from the project chat · 11:58". A schedule's own line already says
    /// when it runs ("Scheduled · daily 8 AM"), so it stands alone.
    public static func words(title: String, by: String, when: String) -> String {
        by == "schedule" || when.isEmpty ? title : "\(title) \u{00B7} \(when)"
    }
}

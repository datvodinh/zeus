/// Which item of the Inbox is open. The list and the page beside it both ask here, so they never differ.
public enum InboxTurn {
    /// The place of the open item. One that has left gives way to `next`, the one that was to follow it, or else to the first.
    /// An item can have more than one name.
    public static func shown(_ items: [[String]], open: String?, next: String? = nil) -> Int? {
        for name in [open, open == nil ? nil : next] {
            if let name, let at = items.firstIndex(where: { $0.contains(name) }) { return at }
        }
        return items.isEmpty ? nil : 0
    }

    /// What follows an item that is answered: the one below it, or the one above the last.
    public static func next(after id: String, in ids: [String]) -> String? {
        guard let at = ids.firstIndex(of: id) else { return nil }
        return ids.indices.contains(at + 1) ? ids[at + 1] : at > 0 ? ids[at - 1] : nil
    }
}

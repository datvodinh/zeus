import Foundation

/// One call of a page's bridge (/lib/bridge.js, docs/product/artifacts.md, Live pages), as the app takes it from the
/// page: list its rows, or put or remove one. A preview only reads, and anything else is no call at all.
public enum ArtifactBridgeCall: Equatable, Sendable {
    case list
    case put(key: String, json: String)
    case remove(key: String)

    public init?(_ body: Any, writes: Bool) {
        guard let d = body as? [String: Any], let op = d["op"] as? String else { return nil }
        let key = d["key"] as? String ?? ""
        switch op {
        case "list":
            self = .list
        case "put" where writes && !key.isEmpty:
            guard let json = d["value"] as? String else { return nil }
            self = .put(key: key, json: json)
        case "remove" where writes && !key.isEmpty:
            self = .remove(key: key)
        default:
            return nil
        }
    }

    /// A row as the page reads it: its value still the JSON the page put, which the bridge parses.
    public static func row(key: String, json: String, by: String, updatedMs: Int64) -> [String: Any] {
        ["key": key, "value": json, "by": by, "updated": updatedMs]
    }

    /// What the page hears when a call is refused: a preview's write, or a call the bridge does not make.
    public static func refused(_ body: Any) -> String {
        let op = (body as? [String: Any])?["op"] as? String ?? ""
        return ["put", "remove"].contains(op) ? "A preview only reads: open the page to change it." : "The bridge has no such call."
    }
}

import Foundation

/// One value of a connection as it is edited: its variable and the value. `hint` is set for a row whose value is
/// stored (the last characters, maybe empty); left empty, that row keeps it.
public struct ValueRow: Equatable, Sendable {
    public var key: String
    public var value: String
    public var hint: String?

    public init(key: String = "", value: String = "", hint: String? = nil) {
        self.key = key
        self.value = value
        self.hint = hint
    }
}

/// Add and Edit Connection's fields: a name, what it is for, values as variable and value, and the hosts they are used
/// with, or Agents see the values (`plain`). The hosts are typed in one field.
public struct ConnectionForm: Equatable, Sendable {
    public var name: String
    public var description: String
    public var rows: [ValueRow]
    public var hosts: String
    public var plain: Bool

    public init(name: String = "", description: String = "", rows: [ValueRow] = [ValueRow()], hosts: String = "", plain: Bool = false) {
        self.name = name
        self.description = description
        self.rows = rows
        self.hosts = hosts
        self.plain = plain
    }

    /// A stored connection as Edit opens it: every value kept until one is typed.
    public static func editing(name: String, description: String, keys: [(String, String)], hosts: [String], plain: Bool) -> Self {
        Self(
            name: name, description: description, rows: keys.map { ValueRow(key: $0.0, hint: $0.1) }, hosts: hosts.joined(separator: ", "),
            plain: plain)
    }

    /// A variable name as the broker takes it: capitals, digits and _, not starting with a digit, at most 64.
    public static func keyOK(_ k: String) -> Bool {
        guard let first = k.unicodeScalars.first, k.unicodeScalars.count <= 64, first == "_" || ("A"..."Z").contains(first)
        else { return false }
        return k.unicodeScalars.allSatisfy { $0 == "_" || ("A"..."Z").contains($0) || ("0"..."9").contains($0) }
    }

    /// The hosts typed in one field, split on spaces and commas, in lower case.
    public static func hosts(_ s: String) -> [String] {
        s.components(separatedBy: CharacterSet.whitespacesAndNewlines.union(CharacterSet(charactersIn: ","))).filter { !$0.isEmpty }
            .map { $0.lowercased() }
    }

    /// The value field's placeholder: what a row left empty keeps.
    public static func keep(_ r: ValueRow) -> String {
        guard let hint = r.hint else { return "Value" }
        return hint.isEmpty ? "Keep" : "Keep \u{2022}\u{2022}\u{2022}\u{2022}\(hint)"
    }

    /// Whether the broker would take it: a name, a description, hosts unless agents see the values, and each row a
    /// variable with a value or one stored.
    public var ready: Bool {
        !trim(name).isEmpty && !trim(description).isEmpty && (plain || !Self.hosts(hosts).isEmpty) && !rows.isEmpty
            && rows.allSatisfy { Self.keyOK(trim($0.key)) && (!trim($0.value).isEmpty || $0.hint != nil) }
    }

    /// A variable typed that the broker would refuse: the sheet says how to write one.
    public var badKey: Bool { rows.contains { !trim($0.key).isEmpty && !Self.keyOK(trim($0.key)) } }

    /// What `credential.set` gets, trimmed; an empty value keeps the stored one.
    public struct Sent: Equatable, Sendable {
        public let name: String
        public let description: String
        public let values: [ValueRow]
        public let hosts: [String]
        public let plain: Bool
    }

    public var sent: Sent {
        Sent(
            name: trim(name), description: trim(description), values: rows.map { ValueRow(key: trim($0.key), value: trim($0.value)) },
            hosts: plain ? [] : Self.hosts(hosts), plain: plain)
    }

    private func trim(_ s: String) -> String { s.trimmingCharacters(in: .whitespacesAndNewlines) }
}

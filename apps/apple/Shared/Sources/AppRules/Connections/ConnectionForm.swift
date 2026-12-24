import Foundation

public struct ConnectionForm: Equatable, Sendable {
    public struct Value: Equatable, Sendable {
        public var key: String
        public var value: String

        public init(key: String = "", value: String = "") {
            self.key = key
            self.value = value
        }

        var trimmed: Self { Self(key: trim(key), value: trim(value)) }
    }

    public var name = ""
    public var description = ""
    public var values = [Value()]
    public var hosts = ""

    public init() {}

    public static func keyOK(_ key: String) -> Bool { key.wholeMatch(of: /[A-Z_][A-Z0-9_]{0,63}/) != nil }

    public static func hosts(_ words: String) -> [String] {
        words.split { $0.isWhitespace || $0 == "," }.reduce(into: []) { hosts, word in
            let host = word.lowercased()
            if !hosts.contains(host) { hosts.append(host) }
        }
    }

    public var ready: Bool {
        !trim(name).isEmpty && !trim(description).isEmpty && !values.isEmpty
            && values.allSatisfy { Self.keyOK(trim($0.key)) && !trim($0.value).isEmpty }
    }

    public var badKey: Bool { values.contains { !trim($0.key).isEmpty && !Self.keyOK(trim($0.key)) } }

    public var sent: Self {
        var sent = self
        sent.name = trim(name)
        sent.description = trim(description)
        sent.values = values.map(\.trimmed)
        return sent
    }
}

private func trim(_ words: String) -> String { words.trimmingCharacters(in: .whitespacesAndNewlines) }

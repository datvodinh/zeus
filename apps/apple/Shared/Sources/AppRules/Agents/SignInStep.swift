import Foundation

public struct SignInNow: Equatable, Sendable {
    public var starts: Bool
    public var signed: Bool
    public var code: String
    public var shown: String
    public var refused: String

    public init(starts: Bool, signed: Bool, code: String = "", shown: String = "", refused: String = "") {
        self.starts = starts
        self.signed = signed
        self.code = code
        self.shown = shown
        self.refused = refused
    }

    public var step: SignInStep {
        if signed { return .done }
        if !starts || !refused.isEmpty { return .command }
        return code.isEmpty && shown.isEmpty ? .asking : .code
    }

    public var asks: Bool { starts && !signed && code.isEmpty && refused.isEmpty }
}

public enum SignInStep: Equatable, Sendable {
    case command, asking, code, done

    public var waits: Bool { self == .asking || self == .code }
}

extension Fmt {
    public static func page(_ url: String) -> String {
        guard let parts = URLComponents(string: url), let host = parts.host else { return url }
        return host + (parts.path == "/" ? "" : parts.path)
    }

    public static func plan(_ name: String) -> String {
        let words = name.split(separator: "_").map(String.init)
        if let kind = ["business", "enterprise"].first(where: words.contains) { return kind.capitalized }
        return words.map { $0.prefix(1).uppercased() + $0.dropFirst() }.joined(separator: " ")
    }

    public static func signedIn(_ harness: String, plan name: String) -> String {
        ["Signed in to", loginSite(harness), plan(name)].filter { !$0.isEmpty }.joined(separator: " ")
    }

    public static func loginSite(_ harness: String) -> String { harness == "opencode" ? loginName("codex") : loginName(harness) }
}

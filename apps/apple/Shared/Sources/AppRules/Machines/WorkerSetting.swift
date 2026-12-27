import Foundation

/// A setting you change from a worker's page, by the name its daemon uses, and how its row reads, as the web's.
public enum WorkerSetting: String, Sendable {
    case editor, desktops, idle

    /// How a row stands: yours to change, on its way, or not from here.
    public enum Standing: Equatable, Sendable {
        case open, applying, offline, failed(String), local, locked

        public var isYours: Bool { self != .local && self != .locked }

        public var words: String {
            switch self {
            case .local: "Set on the machine itself"
            case .offline: "When it is back online"
            default: ""
            }
        }

        public var refusal: String {
            if case .failed(let why) = self { Fmt.nice(why) } else { "" }
        }
    }

    /// What a worker says of all its settings.
    public struct Worker: Sendable {
        public var online: Bool
        public var locked: Bool
        public var local: [String]
        public var errors: [String: String]

        public init(online: Bool = true, locked: Bool = false, local: [String] = [], errors: [String: String] = [:]) {
            self.online = online
            self.locked = locked
            self.local = local
            self.errors = errors
        }
    }

    /// `chosen` is nil where you never chose.
    public func standing<V: Equatable>(chosen: V?, applied: V, on worker: Worker) -> Standing {
        if worker.locked { return .locked }
        if worker.local.contains(rawValue) { return .local }
        guard let chosen, chosen != applied else { return .open }
        if !worker.online { return .offline }
        return worker.errors[rawValue].map { .failed($0) } ?? .applying
    }

    public static func editorName(_ name: String) -> String {
        switch name {
        case "off": "Off"
        case "openvscode-server": "OpenVSCode Server"
        case "vscode": "VS Code"
        default: name
        }
    }

    /// The menu's editors: off, what the worker found or installs, and the one you chose if it is gone from there.
    public static func editorNames(found: [String], installs: [String] = [], now: String) -> [String] {
        let offered = found + installs
        return ["off"] + offered + (now == "off" || offered.contains(now) ? [] : [now])
    }

    /// An editor in the menu: one that choosing installs says so.
    public static func editorChoice(_ name: String, installs: [String], now: String) -> String {
        installs.contains(name) && name != now ? "Install \(editorName(name))" : editorName(name)
    }

    public static func editorQuestion(_ name: String, installs: [String]) -> String {
        installs.contains(name) ? "Install \(editorName(name)) and turn it on?" : "Turn on the editor?"
    }

    public static let idleTimes: [Int32] = [5, 10, 30, 60]

    public static func idleName(_ minutes: Int32) -> String { minutes == 60 ? "After 1 hour" : "After \(minutes) min" }

    /// A folder as typed, without spaces around it or slashes after it.
    public static func folder(_ typed: String) -> String {
        var p = typed.trimmingCharacters(in: .whitespacesAndNewlines)
        while p.count > 1, p.hasSuffix("/") || p.hasSuffix("\\") { p.removeLast() }
        return p
    }
}

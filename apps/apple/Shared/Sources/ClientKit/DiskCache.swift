import Foundation
import SwiftProtobuf

/// What the app showed last, kept on disk per broker so the next launch draws it at once (cache first): the core's
/// folded streams, the project list, the settings and who is signed in. Cleared at sign-out.
public struct DiskCache: Sendable {
    public let dir: URL

    public init(broker: URL) {
        let base =
            FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask).first
            ?? FileManager.default.temporaryDirectory
        let key = broker.absoluteString.unicodeScalars.map { c in
            CharacterSet.alphanumerics.contains(c) ? String(c) : "_"
        }.joined()
        dir = base.appending(path: "screens", directoryHint: .isDirectory).appending(path: key, directoryHint: .isDirectory)
    }

    public static func wipeAll() {
        guard let base = FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask).first else { return }
        try? FileManager.default.removeItem(at: base.appending(path: "screens", directoryHint: .isDirectory))
    }

    public func wipe() {
        try? FileManager.default.removeItem(at: dir)
    }

    public func read(_ name: String) -> Data? {
        try? Data(contentsOf: dir.appending(path: name))
    }

    public func write(_ name: String, _ data: Data) {
        try? FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        try? data.write(to: dir.appending(path: name), options: .atomic)
    }

    public func readMessage<M: SwiftProtobuf.Message>(_ name: String, as: M.Type) -> M? {
        guard let d = read(name) else { return nil }
        return try? M(serializedBytes: d)
    }

    public func writeMessage(_ name: String, _ m: some SwiftProtobuf.Message) {
        if let d: Data = try? m.serializedBytes() { write(name, d) }
    }

    public func readJSON<T: Decodable>(_ name: String, as: T.Type) -> T? {
        guard let d = read(name) else { return nil }
        return try? JSONDecoder().decode(T.self, from: d)
    }

    public func writeJSON(_ name: String, _ v: some Encodable) {
        if let d = try? JSONEncoder().encode(v) { write(name, d) }
    }
}

import Foundation

@MainActor
enum Peek {
    static let most: Int64 = 64 * 1024
    private static var kept: [URL: Task<String?, Never>] = [:]

    static func text(_ url: URL) async -> String {
        let reading = kept[url] ?? Task { await read(url) }
        kept[url] = reading
        if let words = await reading.value { return words }
        kept[url] = nil
        return ""
    }

    private static func read(_ url: URL) async -> String? {
        guard let (data, response) = try? await URLSession.shared.data(from: url) else { return nil }
        guard (response as? HTTPURLResponse)?.statusCode ?? 200 < 400 else { return nil }
        return String(String(decoding: data, as: UTF8.self).prefix(4000))
    }
}

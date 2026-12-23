import Foundation

@MainActor
enum Peek {
    static let most: Int64 = 64 * 1024
    private static var kept: [URL: Task<String, any Error>] = [:]

    static func text(_ url: URL) async -> String {
        let reading =
            kept[url]
            ?? Task {
                let (data, response) = try await URLSession.shared.data(from: url)
                guard (response as? HTTPURLResponse)?.statusCode ?? 200 < 400 else { throw URLError(.badServerResponse) }
                return String(String(decoding: data, as: UTF8.self).prefix(4000))
            }
        kept[url] = reading
        do {
            return try await reading.value
        } catch {
            kept[url] = nil
            return ""
        }
    }
}

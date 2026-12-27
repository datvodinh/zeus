import AppRules
import Foundation

#if canImport(FoundationNetworking)
    import FoundationNetworking
#endif

/// An HTTP answer that is not what was asked for, as an error that says why. The broker answers in plain text; a page
/// from whatever stands before it is not shown.
public enum Answer {
    public static func check(_ answer: URLResponse, _ data: Data) throws {
        guard let http = answer as? HTTPURLResponse, http.statusCode >= 400 else { return }
        let said = http.mimeType == "text/plain" ? String(decoding: data, as: UTF8.self).trimmingCharacters(in: .whitespacesAndNewlines) : ""
        if http.statusCode == 404 { throw BrokerError(Fmt.because("It\u{2019}s no longer there", said == "404 page not found" ? "" : said), code: "not_found") }
        throw BrokerError(said.isEmpty ? "The server answered \(http.statusCode)" : said, code: "http_\(http.statusCode)")
    }
}

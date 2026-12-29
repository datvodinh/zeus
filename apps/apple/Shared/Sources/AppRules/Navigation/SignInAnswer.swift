import Foundation

/// What the broker sends back on the app's scheme at the end of a browser sheet. It is written as a form, where a
/// space is a plus, which `URLComponents` would leave as it is.
public struct SignInAnswer {
    private let items: [URLQueryItem]

    public init(_ url: URL) {
        var parts = URLComponents(url: url, resolvingAgainstBaseURL: false)
        let form = parts?.percentEncodedQuery
        parts?.percentEncodedQuery = form?.replacingOccurrences(of: "+", with: "%20")
        items = parts?.queryItems ?? []
    }

    public subscript(_ name: String) -> String? {
        items.first { $0.name == name }.map { $0.value ?? "" }
    }
}

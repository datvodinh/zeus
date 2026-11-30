import ClientKit
import CoreFFI
import Foundation
import SwiftUI

/// What a message names (contract 21): threads, pull requests and commits. A link to a pull request the app does not
/// know stays the text it was.
enum Names {
    enum Piece: Equatable {
        case words(String)
        case thread(id: String, title: String)
        case pull(repo: String, number: Int32)
        case commit(sha: String, url: String)
    }

    private static var name: Regex<(Substring, Substring?, Substring?)> {
        /\[([^\]\n]*)\]\(([^)\s]+)\)|https?:\/\/[^\s\/)\]]+\/[\w.\-]+\/[\w.\-]+\/(?:pull\/\d+|commit\/[0-9a-f]{7,40})/
    }
    private static var threadLink: Regex<(Substring, Substring)> { /thread:([^)\s]+)/ }
    private static var pullLink: Regex<(Substring, Substring, Substring)> { /pr:([\w.\-]+\/[\w.\-]+)#(\d+)/ }
    private static var commitLink: Regex<(Substring, Substring, Substring)> { /commit:([\w.\-]+\/[\w.\-]+)@([0-9a-f]{7,40})/ }
    private static var pullURL: Regex<(Substring, Substring, Substring)> { /https?:\/\/[^\/]+\/([\w.\-]+\/[\w.\-]+)\/pull\/(\d+).*/ }
    private static var commitURL: Regex<(Substring, Substring, Substring)> {
        /https:\/\/github\.com\/([\w.\-]+\/[\w.\-]+)\/commit\/([0-9a-f]{7,40})/
    }

    /// Whether a text could name anything: the rest is never looked through.
    static func may(_ text: String) -> Bool {
        text.contains("](") || text.contains("/pull/") || text.contains("/commit/")
    }

    static func pieces(_ text: String, pulls: [PullVm]) -> [Piece] {
        var out: [Piece] = []
        var at = text.startIndex
        for m in text.matches(of: name) {
            let to =
                m.output.2.map { target(String($0), label: String(m.output.1 ?? ""), pulls: pulls) }
                ?? target(String(m.output.0), label: "", pulls: pulls)
            guard let to else { continue }
            if m.range.lowerBound > at { out.append(.words(String(text[at..<m.range.lowerBound]))) }
            out.append(to)
            at = m.range.upperBound
        }
        if at < text.endIndex { out.append(.words(String(text[at...]))) }
        return out
    }

    static func target(_ href: String, label: String, pulls: [PullVm]) -> Piece? {
        if let m = href.wholeMatch(of: threadLink) { return .thread(id: String(m.output.1), title: label) }
        if let m = href.wholeMatch(of: pullLink), let n = Int32(m.output.2) { return .pull(repo: m.output.1.lowercased(), number: n) }
        if let m = href.wholeMatch(of: commitLink) {
            return .commit(sha: String(m.output.2), url: "https://github.com/\(m.output.1)/commit/\(m.output.2)")
        }
        if let (repo, n) = pull(href), pulls.contains(where: { $0.repo == repo && $0.number == n }) { return .pull(repo: repo, number: n) }
        if let m = href.wholeMatch(of: commitURL) { return .commit(sha: String(m.output.2), url: href) }
        return nil
    }

    /// The repository and number in a pull request's address.
    static func pull(_ url: String) -> (String, Int32)? {
        guard let m = url.wholeMatch(of: pullURL), let n = Int32(m.output.2) else { return nil }
        return (m.output.1.lowercased(), n)
    }
}

extension [PullVm] {
    /// The pull request an output is, when the app knows it.
    func named(_ o: OutputVm) -> PullVm? {
        guard o.kind == "pr", !isEmpty else { return nil }
        let at = Names.pull(o.url)
        return first { pull in
            pull.url == o.url || (at.map { $0.0 == pull.repo && $0.1 == pull.number } ?? false)
        }
    }

    /// The same, for one a thread of the app opened.
    func opened(_ o: OutputVm) -> PullVm? { named(o).flatMap { $0.thread.isEmpty ? nil : $0 } }
}

/// Where a message sits: what its chips open, and the pull requests they may name.
struct GitPlace: Equatable {
    var project = ""
    var stream = ""
    var pulls: [PullVm] = []
}

extension EnvironmentValues {
    @Entry var gitPlace = GitPlace()
}

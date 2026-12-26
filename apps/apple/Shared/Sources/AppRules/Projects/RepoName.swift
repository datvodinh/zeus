import Foundation

public enum RepoName {
    public static func short(_ repo: String, among all: [String] = []) -> String {
        let name = last(repo)
        return all.contains { $0 != repo && last($0) == name } ? repo : name
    }

    public static func title(_ repo: String) -> String {
        let words = last(repo).split { $0 == "-" || $0 == "_" }.joined(separator: " ")
        return words.prefix(1).uppercased() + words.dropFirst()
    }

    public static func line(_ repos: [String]) -> String { repos.map { short($0, among: repos) }.joined(separator: ", ") }

    public static func slug(_ name: String) -> String {
        let kept = name.lowercased().map { $0.isASCII && ($0.isLetter || $0.isNumber || "._-".contains($0)) ? $0 : "-" }
        var out = ""
        for c in kept where !(c == "-" && out.last == "-") { out.append(c) }
        return out.trimmingCharacters(in: CharacterSet(charactersIn: "-"))
    }

    private static func last(_ repo: String) -> String { repo.split(separator: "/").last.map(String.init) ?? repo }
}

/// A repository's words: its short name, and the project name it suggests.
enum RepoName {
    /// "billing-web" for "acme/billing-web"; the whole name when another owner has one of the same name.
    static func short(_ repo: String, among all: [String] = []) -> String {
        let name = last(repo)
        return all.contains { $0 != repo && last($0) == name } ? repo : name
    }

    /// "Pricing study" for "acme/pricing-study".
    static func title(_ repo: String) -> String {
        let words = last(repo).split { $0 == "-" || $0 == "_" }.joined(separator: " ")
        return words.prefix(1).uppercased() + words.dropFirst()
    }

    /// Every short name, for one line.
    static func line(_ repos: [String]) -> String {
        repos.map { short($0, among: repos) }.joined(separator: ", ")
    }

    private static func last(_ repo: String) -> String {
        repo.split(separator: "/").last.map(String.init) ?? repo
    }
}

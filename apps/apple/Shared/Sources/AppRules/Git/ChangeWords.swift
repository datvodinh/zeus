public enum ChangeWords {
    public static func checks(_ state: String, _ each: [String]) -> String {
        guard ["failed", "running", "passed"].contains(state) else { return "" }
        return each.isEmpty ? "Checks \(state)" : "\(Fmt.count(each.filter { $0 == state }.count, "check")) \(state)"
    }

    public static func check(_ state: String) -> String {
        ["passed": "Passed", "failed": "Failed", "running": "Running", "skipped": "Skipped"][state] ?? state
    }

    public static func rank(_ state: String) -> Int { ["failed", "running", "passed", "skipped"].firstIndex(of: state) ?? 4 }

    public static func pull(_ number: Int32, into base: String, state: String, justMerged: Bool) -> String {
        let end =
            switch state {
            case "merged": justMerged ? " Merged just now" : " Merged"
            case "closed": " Closed"
            case "draft": " A draft"
            default: ""
            }
        return "#\(number) into \(base).\(end)"
    }

    public static func work(on branch: String, pushed: Bool, machine: String, online: Bool, asOfMs: Int64) -> String {
        if !online, !machine.isEmpty { return "\(machine) is offline\(asOfMs > 0 ? ". As of \(Fmt.clock(asOfMs))" : "")" }
        return "On \(branch), \(pushed ? "no pull request yet" : "not pushed yet")"
    }

    public static func noLines(binary: Bool, cut: Bool, was: String) -> String {
        if binary { return "Binary file" }
        if cut { return "Too large to show" }
        return was.isEmpty ? "No changed lines" : "Was \(was)"
    }

    public static func names(_ paths: [String]) -> [String: String] {
        let seen = Dictionary(grouping: paths, by: GitWords.name).mapValues(\.count)
        return Dictionary(
            paths.map { path in
                let name = GitWords.name(path)
                let folder = GitWords.folder(path)
                return (path, folder.isEmpty || seen[name] == 1 ? name : "\(GitWords.name(folder))/\(name)")
            }, uniquingKeysWith: { first, _ in first })
    }

    public static func openAtFirst(_ files: [(path: String, lines: Int)], room: Int = 900) -> Set<String> {
        var open: Set<String> = []
        var room = room
        for file in files where file.lines <= room {
            open.insert(file.path)
            room -= file.lines
        }
        return open
    }
}

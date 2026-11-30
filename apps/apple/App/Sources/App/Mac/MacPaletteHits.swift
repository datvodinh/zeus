#if os(macOS)
    import ClientKit
    import CoreFFI
    import Foundation

    /// What the palette lists for a query: projects, threads, messages and files, each kind a group, a few of each.
    enum MacPaletteHits {
        enum Opens {
            case project(String)
            case thread(project: String, id: String)
            case file(FileOpen)
        }

        struct Hit: Identifiable {
            let id: String
            let kind: String
            let title: String
            let sub: String
            let opens: Opens
        }

        struct Group: Identifiable {
            let head: String
            let hits: [Hit]
            var id: String { head }
        }

        @MainActor
        static func groups(_ k: String, model: AppModel, client: Client, files: Protocol_V1_FileSearchResult) -> [Group] {
            func name(_ project: String) -> String { model.project(project)?.name ?? "" }
            func line(_ parts: [String]) -> String { parts.filter { !$0.isEmpty }.joined(separator: " \u{00B7} ") }
            let projects = model.projects.filter { $0.name.localizedCaseInsensitiveContains(k) }.prefix(4).map {
                Hit(id: "p:\($0.id)", kind: "project", title: $0.name, sub: "Project", opens: .project($0.id))
            }
            let threads = model.allThreads()
                .filter { $0.title.localizedCaseInsensitiveContains(k) || $0.goal.localizedCaseInsensitiveContains(k) }
                .sorted { $0.updatedMs > $1.updatedMs }
                .prefix(6)
                .map {
                    Hit(
                        id: "t:\($0.id)", kind: "thread", title: $0.title, sub: line([name($0.project), $0.stateLine]),
                        opens: .thread(project: $0.project, id: $0.id))
                }
            let messages = model.projects.flatMap { p in
                client.chat(p.id).items.compactMap { it -> (String, String, String, Int64)? in
                    if case .message(let id, let ts, _, _, let text, _, _, _, _, _, _, _) = it, text.localizedCaseInsensitiveContains(k) {
                        return (id, p.id, text.replacingOccurrences(of: "\n", with: " "), ts)
                    }
                    return nil
                }
            }
            .sorted { $0.3 > $1.3 }
            .prefix(6)
            .map { Hit(id: "m:\($0.0)", kind: "message", title: $0.2, sub: line([name($0.1), Fmt.day($0.3)]), opens: .project($0.1)) }
            let named = files.names.prefix(6).map { e in
                Hit(
                    id: "f:\(e.project):\(e.path)", kind: "file", title: e.name,
                    sub: line([name(e.project), e.isDir ? FileWords.trail(e.path) : FileWords.size(e.size)]),
                    opens: .file(FileOpen(project: e.project, path: e.path, entry: e)))
            }
            let inside = files.lines.prefix(max(0, 6 - named.count)).map { l in
                Hit(
                    id: "l:\(l.project):\(l.path):\(l.line)", kind: "file-line", title: (l.path as NSString).lastPathComponent,
                    sub: line([name(l.project), "line \(l.line)", l.snippet.trimmingCharacters(in: .whitespaces)]),
                    opens: .file(FileOpen(project: l.project, path: l.path, line: Int(l.line))))
            }
            return [
                Group(head: "Projects", hits: Array(projects)),
                Group(head: "Threads", hits: Array(threads)),
                Group(head: "Messages", hits: Array(messages)),
                Group(head: "Files", hits: named + inside)
            ]
            .filter { !$0.hits.isEmpty }
        }
    }
#endif

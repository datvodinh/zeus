import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct Hit: Identifiable {
    enum Kind: String { case project, place, thread, message, file, new }
    enum Opens {
        case page(Route)
        case message(project: String, id: String)
        case newThread(project: String, words: String)
    }

    let id: String
    let kind: Kind
    let title: String
    var sub = ""
    var mark = ""
    var project = ""
    var mood: Mood?
    var icon = ""
    let opens: Opens

    var bare: Self {
        var copy = self
        copy.sub = ""
        copy.mark = ""
        return copy
    }

    func marked(_ words: String) -> Self {
        var copy = self
        copy.mark = words
        return copy
    }
}

@MainActor
enum SearchHits {
    struct Group: Identifiable {
        let head: String
        let hits: [Hit]
        var id: String { head }
    }

    static func groups(_ words: String, model: AppModel, client: Client, files: Protocol_V1_FileSearchResult?) -> [Group] {
        guard !words.isEmpty else { return [] }
        let has = { (text: String) in text.localizedCaseInsensitiveContains(words) }
        let name = { (project: String) in model.project(project)?.name ?? "" }
        let threads = model.allThreads()
            .filter { has($0.title) || has($0.goal) }
            .sorted { $0.updatedMs > $1.updatedMs }
            .prefix(6)
            .map { t in
                Hit(
                    id: "t:\(t.id)", kind: .thread, title: t.title, sub: name(t.project), mark: Fmt.when(t.updatedMs), project: t.project,
                    mood: t.phase() == .busy ? .work : nil, opens: .page(.thread(t.id)))
            }
        let said = model.projects.flatMap { p in client.chat(p.id).items.compactMap { found($0, in: p, has) } }.sorted { $0.0 > $1.0 }
        return [
            Group(head: "Projects", hits: model.projects.filter { has($0.name) }.prefix(4).map(project)),
            Group(head: "Threads", hits: threads),
            Group(head: "Messages", hits: said.prefix(6).map(\.1)),
            Group(head: "Files", hits: inFiles(files, name))
        ]
        .filter { !$0.hits.isEmpty }
    }

    static func palette(_ words: String, groups: [Group], model: AppModel, project open: String?) -> [Hit] {
        guard !words.isEmpty else { return Array((model.projects.map { project($0).bare } + places.prefix(3)).prefix(9)) }
        let of = { (head: String) in groups.first { $0.head == head }?.hits ?? [] }
        let hits =
            of("Projects").map(\.bare) + places.filter { $0.title.lowercased().hasPrefix(words.lowercased()) }
            + of("Threads").map { $0.mood == .work ? $0.marked("Working") : $0 } + of("Messages")
            + of("Files").map { $0.mark.hasPrefix("Line ") ? $0 : $0.marked("File") }
        guard let into = open ?? model.projects.first?.id else { return hits }
        let new = Hit(
            id: "new", kind: .new, title: "New thread", sub: "\u{201C}\(words)\u{201D}", icon: "plus",
            opens: .newThread(project: into, words: words))
        return hits + [new]
    }

    static func mark(_ text: String, _ words: String) -> AttributedString {
        var out = AttributedString(text)
        if !words.isEmpty, let at = out.range(of: words, options: .caseInsensitive) { out[at].font = .role(.strong, .bold) }
        return out
    }

    private static var places: [Hit] {
        [
            Hit(id: "g:inbox", kind: .place, title: "Inbox", icon: "tab-inbox", opens: .page(.inbox)),
            Hit(id: "g:agenda", kind: .place, title: "Agenda", icon: "tab-calendar", opens: .page(.agenda)),
            Hit(id: "g:machines", kind: .place, title: "Machines", icon: "tab-monitor", opens: .page(.machines)),
            Hit(id: "g:agents", kind: .place, title: "Agents", icon: Kit.wide ? "tab-agents" : "tab-monitor", opens: .page(.agents)),
            Hit(id: "g:connections", kind: .place, title: "Keys", icon: Kit.wide ? "tab-keys" : "key", opens: .page(.credentials)),
            Hit(id: "g:settings", kind: .place, title: "Settings", icon: "gearshape", opens: .page(.settings))
        ]
    }

    private static func project(_ p: Project) -> Hit {
        Hit(
            id: "p:\(p.id)", kind: .project, title: p.name, sub: p.lastWords, mark: Fmt.when(p.lastAt), project: p.id, mood: p.mood,
            opens: .page(.chat(p.id)))
    }

    private static func found(_ item: Item, in p: Project, _ has: (String) -> Bool) -> (Int64, Hit)? {
        guard case .message(let id, let ts, let author, _, let text, _, _, _, _, _, _, _, let marks) = item, !marks.deleted, has(text) else {
            return nil
        }
        return (
            ts,
            Hit(
                id: "m:\(id)", kind: .message, title: Preview.words(text), sub: author == "human" ? "You, in \(p.name)" : p.name,
                mark: Fmt.when(ts), project: p.id, opens: .message(project: p.id, id: id))
        )
    }

    private static func inFiles(_ files: Protocol_V1_FileSearchResult?, _ name: (String) -> String) -> [Hit] {
        let names = files?.names ?? []
        let named: [Hit] = names[..<min(6, names.count)].map { e in
            Hit(
                id: "f:\(e.project):\(e.path)", kind: .file, title: e.name.isEmpty ? FileWords.base(e.path) : e.name,
                sub: FileWords.line([name(e.project), e.isDir ? FileWords.trail(e.path) : FileWords.size(e.size)]),
                mark: Fmt.when(e.modifiedMs), project: e.project,
                opens: .page(e.isDir ? .files(e.project, e.path) : .file(FileSpot(project: e.project, path: e.path))))
        }
        let lines: [Hit] = (files?.lines ?? []).prefix(max(0, 6 - named.count)).map { l in
            Hit(
                id: "l:\(l.project):\(l.path):\(l.line)", kind: .file, title: FileWords.base(l.path),
                sub: l.snippet.trimmingCharacters(in: .whitespaces), mark: "Line \(l.line)", project: l.project,
                opens: .page(.file(FileSpot(project: l.project, path: l.path, line: Int(l.line)))))
        }
        return named + lines
    }
}

extension Nav {
    func open(_ hit: Hit) {
        switch hit.opens {
        case .page(let r): open(r)
        case .message(let project, let id): reveal(project, message: id)
        case .newThread(let project, let words):
            newThread(in: project, words: words)
        }
    }
}

struct SearchesFiles: ViewModifier {
    @Environment(Client.self) private var client
    let words: String
    @Binding var found: Protocol_V1_FileSearchResult?

    func body(content: Content) -> some View {
        content.task(id: words) {
            found = nil
            guard !words.isEmpty else { return }
            try? await Task.sleep(for: .milliseconds(250))
            guard !Task.isCancelled else { return }
            let got = try? await client.call(
                .filesSearch(
                    .with {
                        $0.query = words
                        $0.limit = 20
                    }), { if case .fileSearch(let x) = $0 { x } else { nil } })
            if !Task.isCancelled { found = got }
        }
    }
}

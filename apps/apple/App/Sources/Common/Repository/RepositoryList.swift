import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct RepositoryList: View {
    struct Fresh {
        let owner: String
        let name: String
        let chosen: Bool
        let make: (RepoSearch.Made) -> Void
    }

    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let reach: Reach
    let repo: String
    var fresh: Fresh?
    let take: (String) -> Void
    @State private var query = ""
    @State private var at = -1
    @FocusState private var typing: Bool

    var body: some View {
        if let list = reach.list {
            if !list.app {
                NoGithubApp()
            } else if list.repositories.isEmpty, fresh == nil || list.owners.isEmpty {
                Told("No repositories yet", "Install the GitHub App where your projects live, and its repositories show here.")
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("no-repositories")
                GithubAppInstall()
            } else {
                results(list.owners)
            }
        } else if reach.failed {
            Told("Couldn\u{2019}t load the repositories", Fmt.nice(reach.why))
            Button("Try Again") { Task { await reach.load(client) } }.buttonStyle(.quiet).accessibilityIdentifier("try-again")
        } else {
            bones
        }
    }

    @ViewBuilder private func results(_ owners: [String]) -> some View {
        let found = RepoSearch.find(reach.repos, owners: owners, query: query, called: fresh?.name, has: reach.isNear)
        let marked = Kit.pointer ? min(at, found.make.count + found.free.count - 1) : -1
        SearchField(text: $query, prompt: "Search, or paste a GitHub link", id: "repo-search")
            .focused($typing)
            .onSubmit { enter(found, marked) }
            .onKeyPress(keys: [.downArrow, .upArrow]) { press in
                at = max(0, min(marked + (press.key == .downArrow ? 1 : -1), found.make.count + found.free.count - 1))
                return .handled
            }
            .onChange(of: query) { _, _ in at = -1 }
            .onAppear { if Kit.pointer { typing = true } }
        if let fresh, !found.make.isEmpty {
            Rows {
                ForEach(Array(found.make.enumerated()), id: \.element.owner) { i, made in
                    RepoRow(
                        name: made.name.isEmpty ? AttributedString("New repository") : Self.name("\(made.owner)/\(made.name)"),
                        sub: Self.words(made, several: found.make.count > 1),
                        on: fresh.chosen && fresh.owner == made.owner && fresh.name == made.name, marked: marked == i, id: "make-repository"
                    ) { fresh.make(made) }
                }
            }
        }
        ForEach(found.groups) { group in
            Rows(group.head) {
                ForEach(group.items) { r in
                    RepoRow(
                        name: Self.name(r.name, query), sub: about(r), on: repo == r.name,
                        marked: marked >= found.make.count && found.free.firstIndex(of: r) == marked - found.make.count
                    ) { take(r.name) }
                    .disabled(!r.takenBy.isEmpty)
                    .opacity(r.takenBy.isEmpty ? 1 : 0.45)
                }
            }
        }
        if found.free.isEmpty, !query.trimmingCharacters(in: .whitespaces).isEmpty || fresh == nil {
            Note(missing(found.link)).accessibilityIdentifier("repos-none")
        }
        GithubAppAccess { await reach.load(client) }
    }

    private func enter(_ found: RepoSearch.Found, _ marked: Int) {
        let i = max(marked, !query.isEmpty && !found.free.isEmpty ? found.make.count : 0)
        if found.make.indices.contains(i) {
            fresh?.make(found.make[i])
            return
        }
        let own = i - found.make.count
        if found.free.indices.contains(own) { take(found.free[own].name) }
    }

    private func about(_ r: RepoSearch.Repo) -> String {
        guard r.takenBy.isEmpty else {
            return model.project(r.takenBy)?.name ?? model.archived.first { $0.id == r.takenBy }?.name ?? "Another project"
        }
        return [r.isPrivate ? "" : "Public", reach.machines(r.name, client.fleet().machines)].filter { !$0.isEmpty }.joined(separator: ", ")
    }

    private func missing(_ link: String) -> String {
        if !link.isEmpty { return "The GitHub App can\u{2019}t reach \(link). Give it access on GitHub and it shows here." }
        let words = query.trimmingCharacters(in: .whitespaces)
        return words.isEmpty ? "No repositories yet" : "Nothing for \u{201C}\(words)\u{201D}"
    }

    private static func words(_ made: RepoSearch.Made, several: Bool) -> String {
        if !made.name.isEmpty { return "New, private" }
        return several ? "Private, in \(made.owner)" : "Private, named after the project"
    }

    private static func name(_ repo: String, _ query: String = "") -> AttributedString {
        var out = AttributedString()
        for piece in RepoSearch.pieces(repo, query) {
            var part = AttributedString(piece.text)
            part.foregroundColor = piece.owner && !piece.found ? Theme.text2 : Theme.text
            if piece.found { part.font = .role(.body, .bold) }
            out.append(part)
        }
        return out
    }

    private var bones: some View {
        VStack(alignment: .leading, spacing: Kit.pick(26, pad: 24, mac: 20)) {
            ForEach([0.46, 0.62, 0.38, 0.54], id: \.self) { share in
                Bone(height: Kit.pick(14, pad: 13, mac: 11)).containerRelativeFrame(.horizontal) { width, _ in width * share }
            }
        }
        .padding(.vertical, Kit.pick(22, pad: 20, mac: 14))
        .padding(.horizontal, Kit.now.rowSide)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Loading repositories")
        .accessibilityIdentifier("repos-loading")
    }
}

struct Told: View {
    let title: String
    let words: String

    init(_ title: String, _ words: String = "") {
        self.title = title
        self.words = words
    }

    var body: some View {
        VStack(spacing: 6) {
            Text(title).words(.name).foregroundStyle(Theme.text)
            if !words.isEmpty { Text(words).words(.sub).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true) }
        }
        .multilineTextAlignment(.center)
        .frame(maxWidth: .infinity)
        .padding(EdgeInsets(top: 14, leading: 14, bottom: 18, trailing: 14))
    }
}

struct NoGithubApp: View {
    var body: some View {
        Told(
            "This broker has no GitHub App",
            "A project keeps its work in a GitHub repository. Whoever runs the broker adds the App on its server."
        )
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("no-github-app")
        CommandBox(text: GithubApp.configure, copies: true, id: "github-app-command")
    }
}

private struct RepoRow: View {
    let name: AttributedString
    let sub: String
    let on: Bool
    var marked = false
    var id = "repo"
    let pick: () -> Void

    var body: some View {
        Button(action: pick) {
            HStack(spacing: 12) {
                VStack(alignment: .leading, spacing: 0) {
                    Text(name).words(.body).foregroundStyle(Theme.text)
                    if !sub.isEmpty { Text(sub).words(.sub).foregroundStyle(Theme.text2) }
                }
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                Tick(on: on)
            }
            .row()
        }
        .buttonStyle(.row(0, on: marked))
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier(id)
    }
}

import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct SearchScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @State private var files: Protocol_V1_FileSearchResult?

    var body: some View {
        @Bindable var nav = nav
        let words = nav.query.trimmingCharacters(in: .whitespacesAndNewlines)
        let groups = SearchHits.groups(words, model: model, client: client, files: files)
        Group {
            if !words.isEmpty, groups.isEmpty {
                Nothing("Nothing for \u{201C}\(words)\u{201D}", mood: .search, item: "magnifier", size: 120, place: .middle).region("search-empty")
            } else {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 0) {
                        ForEach(groups) { group in
                            Head(group.head, bare: true)
                                .padding(EdgeInsets(top: group.head == groups.first?.head ? 4 : 22, leading: 16, bottom: 6, trailing: 16))
                            ForEach(group.hits) { row($0, words) }
                        }
                    }
                }
                .scrollDismissesKeyboard(.immediately)
            }
        }
        .screen()
        .inlineTitle()
        .searchable(text: $nav.query, prompt: "Search")
        .autocorrectionDisabled()
        .modifier(SearchesFiles(words: words, found: $files))
        .task(id: model.projects.map(\.id)) { await client.watching(model.projects.map { Streams.chat($0.id) }) }
        .region("search")
    }

    private func row(_ hit: Hit, _ words: String) -> some View {
        let mood = hit.kind == .message ? nil : hit.mood
        return Button {
            Keyboard.hide()
            nav.open(hit)
        } label: {
            ThreadLines(title: Text(SearchHits.mark(hit.title, words)), line: Text(verbatim: hit.sub), centered: mood != nil) {
                if let mood {
                    Face(model.look(hit.project), mood: mood, size: 32)
                } else {
                    Text(hit.mark).words(.sub).monospacedDigit().foregroundStyle(Theme.text3)
                }
            }
        }
        .buttonStyle(.row)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("search-\(hit.kind.rawValue)")
    }
}

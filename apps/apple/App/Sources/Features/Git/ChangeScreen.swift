import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// A change wherever it opens: a page on iPhone and iPad, the pane beside the chat on the Mac.
struct ChangeScreen: View {
    let target: ChangeTarget

    var body: some View {
        #if os(macOS)
            MacChangePane(change: .of(target))
        #else
            ChangePage(change: .of(target))
        #endif
    }
}

/// A pull request, or a thread's work before it is one (design system 55): its first lines, its checks, the files it
/// changes, and Merge.
struct ChangePage: View {
    @Environment(Nav.self) private var nav
    let change: ChangeModel
    @State private var asking = false

    var body: some View {
        ScrollView {
            ChangeBody(change: change) { path in nav.open(.changedFile(change.target, path)) }
                .padding(.horizontal, Theme.S.edge)
                .padding(.top, 8)
                .padding(.bottom, 24)
        }
        .region("change")
        .modifier(MergeBar(change: change, asking: $asking))
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(change.target.title)
        .inlineTitle()
        .toolbar { ToolbarItem(placement: .primaryAction) { ChangeMenu(change: change) } }
        .modifier(ChangeLoads(change: change))
    }
}

/// The lines of a change's page, the same on every device.
struct ChangeBody: View {
    @Environment(Client.self) private var client
    let change: ChangeModel
    var expand: ((String) -> Void)?
    let open: (String) -> Void

    var body: some View {
        let pull = change.pull(client)
        let counts = change.counts(client)
        VStack(alignment: .leading, spacing: 0) {
            ChangeHead(change: change)
            if let pull, ChecksWell.shows(pull.checks, denied: change.denied) {
                ChecksWell(state: pull.checks, checks: change.checks).padding(.top, 22)
            }
            if change.loaded, !change.files.isEmpty {
                HStack {
                    Text("Changes").font(.scaled(size: 15, weight: .semibold))
                    Spacer()
                    Text(verbatim: GitWords.counts(counts.0, counts.1)).font(Theme.mono(15, .semibold))
                }
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, 4)
                .padding(.top, 28)
                .padding(.bottom, 10)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("change-counts")
                FileRows(files: change.files, expand: expand, open: open)
            } else if change.loaded, change.work?.source == "none" {
                Text("Nothing was saved").font(.scaled(size: 17)).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 4).padding(.top, 22)
            }
            if !change.error.isEmpty {
                Text(change.error).font(.scaled(size: 15)).foregroundStyle(Theme.text2)
                    .padding(.horizontal, 4).padding(.top, 22)
                    .accessibilityIdentifier("change-error")
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// The page's ··· menu.
struct ChangeMenu: View {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    @Environment(\.openURL) private var openURL
    let change: ChangeModel

    var body: some View {
        Menu {
            if let p = change.pull(client) {
                Button("Open on GitHub", systemImage: "arrow.up.right") { if let u = URL(string: p.url) { openURL(u) } }
                    .accessibilityIdentifier("change-github")
                Button("Copy Link", systemImage: "link") { copy(p.url) }
            } else if let branch = change.work?.branch, !branch.isEmpty {
                Button("Copy Branch", systemImage: "doc.on.doc") { copy(branch) }
            }
        } label: {
            Image(systemName: "ellipsis")
        }
        .accessibilityLabel("More")
        .accessibilityIdentifier("change-more")
    }

    private func copy(_ s: String) {
        Clipboard.copy(s)
        model.show("Copied")
    }
}

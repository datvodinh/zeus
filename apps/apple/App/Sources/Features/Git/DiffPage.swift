import ClientKit
import DesignSystem
import SwiftUI

/// One file's changed lines, a page of its own; the capsule at the bottom goes to the file before and after it.
struct DiffPage: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let change: ChangeModel
    @State private var path: String

    init(target: ChangeTarget, path: String) {
        change = .of(target)
        _path = State(initialValue: path)
    }

    var body: some View {
        let i = change.files.firstIndex { $0.path == path }
        let file = i.map { change.files[$0] }
        ScrollView {
            VStack(alignment: .leading, spacing: 12) {
                HStack(spacing: 12) {
                    Text(GitWords.folder(path)).lineLimit(1).truncationMode(.head)
                    Spacer(minLength: 8)
                    if let file { Text(verbatim: GitWords.counts(file.additions, file.deletions)).fixedSize() }
                }
                .font(Theme.mono(14))
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, 12)
                .accessibilityElement(children: .combine)
                .accessibilityIdentifier("diff-path")
                if let file {
                    DiffWell(file: file, thread: change.thread(client)) { id in
                        nav.returnToThread(id)
                        nav.focusComposer += 1
                    }
                    .id(path)
                }
            }
            .padding(.horizontal, 8)
            .padding(.top, 8)
            .padding(.bottom, 160)
        }
        .region("diff-page")
        .overlay(alignment: .bottom) { if let i { step(i) } }
        .background(Theme.bg.ignoresSafeArea())
        .navigationTitle(GitWords.name(path))
        .inlineTitle()
        .toolbar { ToolbarItem(placement: .primaryAction) { ChangeMenu(change: change) } }
        .modifier(ChangeLoads(change: change))
    }

    private func step(_ i: Int) -> some View {
        HStack(spacing: 4) {
            arrow("chevron.left", "Previous File", "file-prev", to: i - 1)
            Text(verbatim: "\(i + 1)/\(change.files.count)")
                .font(Theme.mono(17))
                .foregroundStyle(Theme.text)
                .contentTransition(.numericText())
                .accessibilityIdentifier("file-step")
            arrow("chevron.right", "Next File", "file-next", to: i + 1)
        }
        .padding(.horizontal, 4)
        .frame(height: 56)
        .glassEffect(.regular.interactive(), in: .capsule)
        .padding(.bottom, 4)
    }

    private func arrow(_ symbol: String, _ label: String, _ id: String, to: Int) -> some View {
        let on = change.files.indices.contains(to)
        return Button {
            withAnimation(.easeOut(duration: 0.15)) { path = change.files[to].path }
        } label: {
            Image(systemName: symbol).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(on ? Theme.text : Theme.text3)
                .frame(width: 48, height: 56)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(!on)
        .accessibilityLabel(label)
        .accessibilityIdentifier(id)
    }
}

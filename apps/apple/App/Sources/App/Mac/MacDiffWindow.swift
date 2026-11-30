#if os(macOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// Which change a diff window shows, and the file it opens on.
    struct MacDiff: Hashable, Codable {
        let target: ChangeTarget
        let path: String
    }

    /// A change's files in a window of their own (design system 55): the list of them on the left, and the chosen one's
    /// lines, unified or side by side, with Merge on the toolbar line.
    struct MacDiffWindow: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.openWindow) private var openWindow
        let change: ChangeModel
        @State private var path: String
        @State private var view = Layout.unified
        @State private var asking = false

        private enum Layout: String, CaseIterable { case unified = "Unified", split = "Split" }

        init(change: ChangeModel, path: String) {
            self.change = change
            _path = State(initialValue: path)
        }

        var body: some View {
            let file = change.files.first { $0.path == path } ?? change.files.first
            HStack(spacing: 0) {
                sidebar(file?.path ?? "")
                Rectangle().fill(Theme.sep).frame(width: 0.5)
                VStack(spacing: 0) {
                    bar
                    ScrollView {
                        if let file {
                            DiffWell(file: file, split: view == .split, thread: change.thread(client), show: show)
                                .id(file.path)
                                .padding(.horizontal, 13)
                                .padding(.bottom, 24)
                        } else if !change.error.isEmpty {
                            Text(change.error).font(.mac(size: 14)).foregroundStyle(Theme.text2).padding(13)
                        }
                    }
                }
                .overlay(alignment: .topTrailing) { if asking { question } }
            }
            .ignoresSafeArea(edges: .top)
            .frame(minWidth: 720, minHeight: 420)
            .background(Theme.bg.ignoresSafeArea())
            .navigationTitle(title)
            .region("diff-window")
            .onExitCommand { asking = false }
            .modifier(ChangeLoads(change: change))
        }

        private var title: String { change.pull(client)?.title ?? client.thread(change.thread(client)).thread?.title ?? "" }

        /// The 52 toolbar line: the mark, the title and number, then how to lay the lines out, and Merge.
        private var bar: some View {
            let p = change.pull(client)
            return HStack(spacing: 9) {
                if let p { GitMark(state: p.state, size: 16) }
                Text(title).font(.mac(size: 15, weight: .semibold)).foregroundStyle(Theme.text).lineLimit(1)
                    .accessibilityIdentifier("diff-title")
                if let p { Text(verbatim: "#\(p.number)").font(Theme.mono(15)).foregroundStyle(Theme.text2).fixedSize() }
                Spacer(minLength: 12)
                Picker("View", selection: $view) {
                    ForEach(Layout.allCases, id: \.self) { Text($0.rawValue).tag($0) }
                }
                .pickerStyle(.segmented)
                .labelsHidden()
                .controlSize(.large)
                .fixedSize()
                .accessibilityIdentifier("diff-view")
                if let p, Merge.shows(p) {
                    Button {
                        asking.toggle()
                    } label: {
                        Text("Merge").font(.mac(size: 14, weight: .semibold)).foregroundStyle(Theme.text)
                            .padding(.horizontal, 16)
                            .frame(height: 36)
                            .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .glassEffect(.regular.interactive(), in: .capsule)
                    .disabled(change.merging || Merge.waits(p))
                    .opacity(Merge.waits(p) ? 0.4 : 1)
                    .accessibilityIdentifier("merge")
                }
            }
            .padding(.leading, 19)
            .padding(.trailing, 9)
            .frame(height: 52)
        }

        @ViewBuilder
        private var question: some View {
            if let p = change.pull(client) {
                Button {
                    asking = false
                    Task { await Merge.run(p, change: change, model: model) }
                } label: {
                    Merge.question(p, size: 16)
                        .padding(.horizontal, 20)
                        .frame(height: 44)
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .capsule)
                .padding(.top, 60)
                .padding(.trailing, 9)
                .accessibilityIdentifier("merge-confirm")
            }
        }

        private func sidebar(_ chosen: String) -> some View {
            let p = change.pull(client)
            return VStack(alignment: .leading, spacing: 0) {
                ScrollView {
                    LazyVStack(spacing: 2) {
                        ForEach(change.files, id: \.path) { row($0, on: $0.path == chosen) }
                    }
                    .padding(.horizontal, 8)
                }
                .padding(.top, 52)
                if let p, ChecksWell.shows(p.checks, denied: change.denied) {
                    HStack(spacing: 8) {
                        CheckMark(state: p.checks)
                        Text(ChecksWell.sum(p.checks, change.checks, of: "check")).font(.mac(size: 14)).foregroundStyle(Theme.text2)
                    }
                    .padding(.horizontal, 19)
                    .frame(height: 54)
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("side-checks")
                }
            }
            .frame(width: 269)
            .background(Theme.bg2)
        }

        private func row(_ f: Protocol_V1_ChangedFile, on: Bool) -> some View {
            Button {
                path = f.path
            } label: {
                VStack(alignment: .leading, spacing: 2) {
                    HStack(spacing: 8) {
                        Text(GitWords.name(f.path)).font(.mac(size: 14, weight: on ? .semibold : .regular)).foregroundStyle(Theme.text)
                        Spacer(minLength: 4)
                        Text(verbatim: GitWords.counts(f.additions, f.deletions)).font(Theme.mono(13)).foregroundStyle(Theme.text2).fixedSize()
                    }
                    Text(GitWords.folder(f.path)).font(Theme.mono(13)).foregroundStyle(Theme.text2).truncationMode(.head)
                }
                .lineLimit(1)
                .padding(.horizontal, 11)
                .frame(maxWidth: .infinity, minHeight: 57, alignment: .leading)
                .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Color.white.opacity(0.11) : Color.clear))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(on ? .isSelected : [])
            .accessibilityIdentifier("side-file")
        }

        /// Asking from here shows the thread in the app's main window.
        private func show(_ id: String) {
            if let project = client.thread(id).thread?.project { nav.showThread(project, id) }
            MacScenes.front(openWindow)
            nav.focusComposer += 1
        }
    }
#endif

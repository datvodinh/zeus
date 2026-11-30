#if os(macOS)
    import ClientKit
    import DesignSystem
    import SwiftUI

    /// A change in the pane beside the chat (design system 55): the page the iPhone has, then every file's lines under
    /// it. A click on a file goes to its lines; a double click, or the expand button, opens the window.
    struct MacChangePane: View {
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.openWindow) private var openWindow
        let change: ChangeModel
        @State private var asking = false

        var body: some View {
            VStack(spacing: 0) {
                ZStack {
                    Text(change.target.title).font(.scaled(size: 17, weight: .semibold)).foregroundStyle(Theme.text)
                        .accessibilityAddTraits(.isHeader)
                        .accessibilityIdentifier("pane-title")
                    HStack {
                        BackCircle { nav.back() }
                        Spacer()
                        Button {
                            expand(nil)
                        } label: {
                            Image(systemName: "arrow.up.left.and.arrow.down.right")
                                .font(.scaled(size: 16, weight: .medium))
                                .foregroundStyle(Theme.text)
                                .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                                .contentShape(Circle())
                        }
                        .buttonStyle(.plain)
                        .glassEffect(.regular.interactive(), in: .circle)
                        .accessibilityLabel("Expand")
                        .accessibilityIdentifier("expand")
                    }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.bottom, 6)
                ScrollViewReader { to in
                    ScrollView {
                        LazyVStack(alignment: .leading, spacing: 0) {
                            ChangeBody(change: change, expand: expand) { path in
                                withAnimation(.snappy(duration: 0.28)) { to.scrollTo(path, anchor: .top) }
                            }
                            .padding(.horizontal, Theme.S.edge)
                            ForEach(change.files, id: \.path) { section($0) }
                        }
                        .padding(.top, 8)
                        .padding(.bottom, 120)
                    }
                }
                .modifier(MergeBar(change: change, asking: $asking))
            }
            .region("change")
            .modifier(ChangeLoads(change: change))
        }

        private func section(_ f: Protocol_V1_ChangedFile) -> some View {
            VStack(alignment: .leading, spacing: 12) {
                HStack(spacing: 12) {
                    Text(f.path).lineLimit(1).truncationMode(.head)
                    Spacer(minLength: 8)
                    Text(verbatim: GitWords.counts(f.additions, f.deletions)).fixedSize()
                }
                .font(Theme.mono(14))
                .foregroundStyle(Theme.text2)
                .padding(.horizontal, Theme.S.edge + 4)
                DiffWell(file: f, thread: change.thread(client)) { id in
                    nav.returnToThread(id)
                    nav.focusComposer += 1
                }
                .padding(.horizontal, 8)
            }
            .padding(.top, 24)
            .id(f.path)
        }

        private func expand(_ path: String?) {
            openWindow(id: MacScenes.diff, value: MacDiff(target: change.target, path: path ?? ""))
        }
    }
#endif

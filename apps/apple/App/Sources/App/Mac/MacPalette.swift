#if os(macOS)
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    /// Search (mac-spec, Search): Command K from anywhere. One glass panel over the dimmed window, 684 wide and 135 from
    /// the top: the field, then what matches by kind, growing down to eight rows with the labels above them before it
    /// scrolls, so it never ends on a label. There is one highlight, on the first row until the arrows or a moving
    /// pointer take it (a pointer that only rests there does not). Return opens it, Escape closes.
    struct MacPalette: View {
        @Environment(AppModel.self) private var model
        @Environment(Client.self) private var client
        @Environment(Nav.self) private var nav
        @Environment(\.openFile) private var openFile
        @FocusState private var typing: Bool
        @State private var files = Protocol_V1_FileSearchResult()
        @State private var picked = 0
        @State private var pointer: CGPoint?

        var body: some View {
            @Bindable var nav = nav
            let k = nav.query.trimmingCharacters(in: .whitespaces)
            let groups = k.isEmpty ? [] : MacPaletteHits.groups(k, model: model, client: client, files: files)
            let all = groups.flatMap(\.hits)
            ZStack(alignment: .top) {
                Color.black.opacity(0.3)
                    .contentShape(Rectangle())
                    .onTapGesture(perform: close)
                    .accessibilityIdentifier("palette-dim")
                VStack(spacing: 0) {
                    HStack(spacing: 11) {
                        Image(systemName: "magnifyingglass").font(.mac(size: 19, weight: .medium)).foregroundStyle(Theme.text2)
                        TextField("Search", text: $nav.query)
                            .textFieldStyle(.plain)
                            .font(.mac(size: 21))
                            .foregroundStyle(Theme.text)
                            .focused($typing)
                            .onSubmit { if all.indices.contains(picked) { open(all[picked]) } }
                            .onKeyPress(.downArrow) { move(1, all.count) }
                            .onKeyPress(.upArrow) { move(-1, all.count) }
                            .accessibilityIdentifier("palette-field")
                    }
                    .padding(.horizontal, 14)
                    .frame(height: 54)
                    if !k.isEmpty {
                        if all.isEmpty {
                            VStack(spacing: 14) {
                                StateScene(kind: .search).scaleEffect(0.6).frame(width: 144, height: 96)
                                Text("No results for \u{201C}\(k)\u{201D}").font(.mac(size: 16)).foregroundStyle(Theme.text2)
                                    .lineLimit(1)
                                    .accessibilityIdentifier("palette-empty")
                            }
                            .padding(.horizontal, 22)
                            .frame(maxWidth: .infinity)
                            .frame(height: 300 - 54 - 18)
                        } else {
                            results(groups, all)
                        }
                    }
                }
                .padding(EdgeInsets(top: 7, leading: 7, bottom: k.isEmpty ? 7 : 11, trailing: 7))
                .frame(width: 684)
                .glassEffect(
                    .regular.tint(Color(red: 44 / 255, green: 44 / 255, blue: 48 / 255).opacity(0.8)),
                    in: .rect(cornerRadius: 27, style: .continuous)
                )
                .padding(.top, 135)
                .region("palette")
            }
            .ignoresSafeArea()
            .onAppear { typing = true }
            .onExitCommand(perform: close)
            .onChange(of: k) { _, _ in picked = 0 }
            .task(id: k) {
                try? await Task.sleep(for: .milliseconds(250))
                guard !Task.isCancelled, !k.isEmpty else {
                    files = Protocol_V1_FileSearchResult()
                    return
                }
                let got = try? await client.call(
                    .filesSearch(
                        .with {
                            $0.query = k
                            $0.limit = 8
                        }), { if case .fileSearch(let x) = $0 { x } else { nil } })
                if !Task.isCancelled { files = got ?? Protocol_V1_FileSearchResult() }
            }
        }

        private func results(_ groups: [MacPaletteHits.Group], _ all: [MacPaletteHits.Hit]) -> some View {
            let on = all.indices.contains(picked) ? all[picked].id : ""
            // The labels that stand above the first eight rows.
            var before = 0
            let labels = groups.reduce(0) { n, g in
                defer { before += g.hits.count }
                return before < 8 ? n + 1 : n
            }
            return ScrollViewReader { proxy in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(groups) { g in
                            Text(g.head)
                                .font(Theme.F.header)
                                .foregroundStyle(Theme.text2)
                                .frame(height: 18)
                                .padding(EdgeInsets(top: 13, leading: 14, bottom: 5, trailing: 14))
                            ForEach(g.hits) { h in
                                MacPaletteRow(hit: h, selected: h.id == on) { open(h) }
                                    .onContinuousHover(coordinateSpace: .global) { phase in
                                        guard case .active(let at) = phase else { return }
                                        if let pointer, pointer != at, let i = all.firstIndex(where: { $0.id == h.id }) { picked = i }
                                        pointer = at
                                    }
                                    .id(h.id)
                            }
                        }
                    }
                }
                .scrollIndicators(.never)
                .frame(maxHeight: CGFloat(8 * 56 + labels * 36))
                .fixedSize(horizontal: false, vertical: true)
                .onChange(of: picked) { _, _ in proxy.scrollTo(on) }
            }
        }

        private func move(_ by: Int, _ count: Int) -> KeyPress.Result {
            guard count > 0 else { return .ignored }
            picked = min(max(picked + by, 0), count - 1)
            return .handled
        }

        private func close() {
            nav.searching = false
            nav.query = ""
        }

        private func open(_ hit: MacPaletteHits.Hit) {
            close()
            switch hit.opens {
            case .project(let p): nav.select(.chat(p))
            case .thread(let p, let id): nav.showThread(p, id)
            case .file(let f): openFile?(f)
            }
        }
    }

    /// One result: its name and a line under it, on white 10% with the Return key while it is the selection.
    private struct MacPaletteRow: View {
        let hit: MacPaletteHits.Hit
        let selected: Bool
        let action: () -> Void

        var body: some View {
            Button(action: action) {
                HStack(spacing: 11) {
                    VStack(alignment: .leading, spacing: 1) {
                        Text(hit.title).font(.mac(size: 17)).foregroundStyle(Theme.text).lineLimit(1)
                        Text(hit.sub).font(.mac(size: 14)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                    Spacer(minLength: 8)
                    if selected { Text("\u{21A9}").font(.mac(size: 14)).foregroundStyle(Theme.text3) }
                }
                .padding(.horizontal, 14)
                .frame(minHeight: 56)
                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Color.white.opacity(selected ? 0.1 : 0)))
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .combine)
            .accessibilityIdentifier("palette-\(hit.kind)")
            .accessibilityAddTraits(selected ? .isSelected : [])
        }
    }
#endif

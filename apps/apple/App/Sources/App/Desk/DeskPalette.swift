import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Search on the desk (design system 03, Search): one glass panel over the dimmed window, up to eight rows so it never
/// ends on a label. One highlight, on the first row until the arrows or a moving pointer take it (a resting pointer
/// does not). The Mac's rows are one line at 36 with the kind's glyph; the iPad's are two lines at 56.
struct DeskPalette: View {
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
        let groups = k.isEmpty ? [] : DeskPaletteHits.groups(k, model: model, client: client, files: files)
        let all = groups.flatMap(\.hits)
        let mac = DeskLook.pointer
        ZStack(alignment: .top) {
            Theme.shadow.opacity(0.3)
                .contentShape(Rectangle())
                .onTapGesture(perform: close)
                .accessibilityLabel("Close")
                .accessibilityAddTraits(.isButton)
                .accessibilityIdentifier("palette-dim")
            VStack(spacing: 0) {
                HStack(spacing: mac ? 8 : 11) {
                    Image(systemName: "magnifyingglass").font(.mac(size: mac ? 15 : 19, weight: .medium)).foregroundStyle(Theme.text2)
                        .accessibilityHidden(true)
                    TextField("Search", text: $nav.query)
                        .textFieldStyle(.plain)
                        .font(.mac(size: mac ? 17 : 21))
                        .foregroundStyle(Theme.text)
                        .focused($typing)
                        .onSubmit { if all.indices.contains(picked) { open(all[picked]) } }
                        .onKeyPress(.downArrow) { move(1, all.count) }
                        .onKeyPress(.upArrow) { move(-1, all.count) }
                        .onKeyPress(.escape) {
                            close()
                            return .handled
                        }
                        .accessibilityIdentifier("palette-field")
                }
                .padding(.horizontal, mac ? 10 : 14)
                .frame(height: mac ? 44 : 54)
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
            .padding(EdgeInsets(top: mac ? 6 : 7, leading: mac ? 6 : 7, bottom: k.isEmpty ? (mac ? 6 : 7) : (mac ? 8 : 11), trailing: mac ? 6 : 7))
            .frame(width: mac ? 640 : 684)
            .glassEffect(
                .regular.tint(Theme.bg3.opacity(0.8)),
                in: .rect(cornerRadius: mac ? DeskLook.paletteRadius : 27, style: .continuous)
            )
            .padding(.top, 135)
            .region("palette")
        }
        .ignoresSafeArea()
        .onAppear { typing = true }
        #if os(macOS)
            .onExitCommand(perform: close)
        #endif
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

    private func results(_ groups: [DeskPaletteHits.Group], _ all: [DeskPaletteHits.Hit]) -> some View {
        let on = all.indices.contains(picked) ? all[picked].id : ""
        let mac = DeskLook.pointer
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
                            .font(mac ? Font.mac(size: DeskLook.small, weight: .semibold) : Theme.F.header)
                            .foregroundStyle(mac ? Theme.text3 : Theme.text2)
                            .frame(height: mac ? 16 : 18)
                            .padding(EdgeInsets(top: mac ? 8 : 13, leading: mac ? 10 : 14, bottom: mac ? 4 : 5, trailing: 14))
                        ForEach(g.hits) { h in
                            DeskPaletteRow(hit: h, selected: h.id == on) { open(h) }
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
            .scrollIndicators(mac ? .automatic : .never)
            .frame(maxHeight: mac ? CGFloat(8 * 36 + labels * 28) : CGFloat(8 * 56 + labels * 36))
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

    private func open(_ hit: DeskPaletteHits.Hit) {
        close()
        switch hit.opens {
        case .project(let p): nav.select(.chat(p))
        case .thread(let p, let id): nav.showThread(p, id)
        case .message(let p, let id): nav.reveal(p, message: id)
        case .file(let f): openFile?(f)
        }
    }
}

/// One result, on white 10% with the Return key while it is the selection: on the Mac its kind's glyph, its name and
/// what it is in on one line; on the iPad its name and a line under it.
private struct DeskPaletteRow: View {
    let hit: DeskPaletteHits.Hit
    let selected: Bool
    let action: () -> Void

    var body: some View {
        let mac = DeskLook.pointer
        Button(action: action) {
            HStack(spacing: mac ? 8 : 11) {
                if mac {
                    Image(systemName: glyph).font(.mac(size: DeskLook.text)).foregroundStyle(Theme.text2).frame(width: 18)
                        .accessibilityHidden(true)
                    Text(hit.title).font(.mac(size: DeskLook.text)).foregroundStyle(Theme.text).lineLimit(1)
                    Text(hit.sub).font(.mac(size: DeskLook.small)).foregroundStyle(Theme.text2).lineLimit(1).layoutPriority(-1)
                } else {
                    VStack(alignment: .leading, spacing: 1) {
                        Text(hit.title).font(.mac(size: 17)).foregroundStyle(Theme.text).lineLimit(1)
                        Text(hit.sub).font(.mac(size: 14)).foregroundStyle(Theme.text2).lineLimit(1)
                    }
                }
                Spacer(minLength: 8)
                if selected { Text("\u{21A9}").font(.mac(size: mac ? DeskLook.small : 14)).foregroundStyle(Theme.text3) }
            }
            .padding(.horizontal, mac ? 10 : 14)
            .frame(minHeight: mac ? 36 : 56)
            .background(RoundedRectangle(cornerRadius: mac ? DeskLook.rowRadius : 14, style: .continuous).fill(Theme.overlay(selected ? 0.1 : 0)))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("palette-\(hit.kind)")
        .accessibilityAddTraits(selected ? .isSelected : [])
    }

    private var glyph: String {
        switch hit.kind {
        case "project": "folder"
        case "thread": "bubble.left"
        case "message": "arrowshape.turn.up.left"
        default: "doc"
        }
    }
}

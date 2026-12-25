import AppRules
import ClientKit
import DesignSystem
import Mochi
import SwiftUI

struct DeskPalette: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    @FocusState private var typing: Bool
    @State private var files: Protocol_V1_FileSearchResult?
    @State private var picked = 0
    @State private var pointer: CGPoint?

    var body: some View {
        let words = nav.query.trimmingCharacters(in: .whitespacesAndNewlines)
        let hits = SearchHits.palette(
            words, groups: SearchHits.groups(words, model: model, client: client, files: files), model: model, project: nav.lastProject)
        let shape = Theme.rounded(26)
        ZStack {
            Theme.dim
                .ignoresSafeArea()
                .contentShape(Rectangle())
                .onTapGesture(perform: close)
                .accessibilityAction(.default, close)
                .accessibilityLabel("Close")
                .accessibilityAddTraits(.isButton)
                .accessibilityIdentifier("palette-dim")
            GeometryReader { room in
                VStack(spacing: 0) {
                    field(hits)
                    list(hits, words)
                }
                .padding(8)
                .frame(width: Kit.pick(620, pad: 660, mac: 620))
                .background(Theme.glassMenu, in: shape)
                .glassEffect(.regular, in: shape)
                .padding(.top, top(room.size.height))
                .padding(.bottom, 12)
                .frame(maxWidth: .infinity)
                .region("palette")
            }
            .ignoresSafeArea(.container)
        }
        .onAppear { typing = true }
        #if os(macOS)
            .onExitCommand(perform: close)
        #endif
        .onChange(of: words) { _, _ in picked = 0 }
        .modifier(SearchesFiles(words: words, found: $files))
    }

    private static let most = 13

    private func top(_ room: CGFloat) -> CGFloat {
        let whole = 28 + Kit.pick(44, pad: 52, mac: 44) + CGFloat(Self.most) * PaletteRow.high
        return min(108, max(40, room - whole))
    }

    private func field(_ hits: [Hit]) -> some View {
        @Bindable var nav = nav
        return HStack(spacing: 10) {
            Image(systemName: "magnifyingglass")
                .font(.system(size: Kit.pick(18, pad: 18, mac: 16), weight: .semibold))
                .foregroundStyle(Theme.text2)
                .accessibilityHidden(true)
            TextField("Search", text: $nav.query, prompt: Text("Search").foregroundStyle(Theme.text3))
                .textFieldStyle(.plain)
                .font(.drawn(Kit.pick(18, pad: 20, mac: 18), .regular))
                .foregroundStyle(Theme.text)
                .tint(Theme.accent)
                .autocorrectionDisabled()
                .focused($typing)
                .onSubmit { if hits.indices.contains(picked) { open(hits[picked]) } }
                .onKeyPress(.downArrow) { move(1, hits.count) }
                .onKeyPress(.upArrow) { move(-1, hits.count) }
                .onKeyPress(.escape) {
                    close()
                    return .handled
                }
                .accessibilityIdentifier("palette-field")
        }
        .padding(.horizontal, 14)
        .frame(height: Kit.pick(44, pad: 52, mac: 44))
    }

    private func list(_ hits: [Hit], _ words: String) -> some View {
        let on = hits.indices.contains(picked) ? hits[picked].id : ""
        return ScrollViewReader { proxy in
            ScrollView {
                VStack(spacing: 0) {
                    ForEach(hits) { hit in
                        PaletteRow(hit: hit, words: words, on: hit.id == on) { open(hit) }
                            .onContinuousHover(coordinateSpace: .global) { phase in
                                guard case .active(let at) = phase else { return }
                                if let pointer, pointer != at, let i = hits.firstIndex(where: { $0.id == hit.id }) { picked = i }
                                pointer = at
                            }
                            .id(hit.id)
                    }
                }
            }
            .scrollIndicators(.never)
            .frame(maxHeight: CGFloat(min(hits.count, Self.most)) * PaletteRow.high)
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

    private func open(_ hit: Hit) {
        close()
        nav.open(hit)
    }
}

private struct PaletteRow: View {
    @Environment(AppModel.self) private var model
    let hit: Hit
    let words: String
    let on: Bool
    let action: () -> Void

    static var high: CGFloat { Kit.pick(36, pad: 48, mac: 36) }

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                Group {
                    if hit.project.isEmpty {
                        PlaceIcon(name: hit.icon).foregroundStyle(Theme.text2)
                    } else {
                        Face(model.look(hit.project), size: Kit.pick(24, pad: 32, mac: 24))
                    }
                }
                .frame(width: Kit.pick(28, pad: 36, mac: 28))
                HStack(spacing: 8) {
                    Text(hit.kind == .new ? AttributedString(hit.title) : SearchHits.mark(hit.title, words))
                        .font(.role(.strong))
                        .foregroundStyle(Theme.text)
                        .layoutPriority(hit.kind == .message ? 0 : 1)
                    Text(hit.sub).font(.role(.body)).foregroundStyle(Theme.text2).layoutPriority(hit.kind == .message ? 1 : 0)
                }
                .lineLimit(1)
                Spacer(minLength: 8)
                Text(on && Kit.pointer ? "\u{21A9}" : hit.mark).font(.role(.small)).monospacedDigit().foregroundStyle(Theme.text3).fixedSize()
            }
            .padding(.leading, 10)
            .padding(.trailing, 14)
            .frame(height: Self.high)
            .background(on ? Theme.lens : .clear, in: .capsule)
            .contentShape(Capsule())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("palette-\(hit.kind.rawValue)")
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

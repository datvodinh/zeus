import DesignSystem
import SwiftUI

struct DocPage<Content: View>: View {
    @Environment(\.barPlace) private var place
    @Binding var past: Bool
    var at: Int?
    @ViewBuilder let content: Content

    private var main: Bool { Kit.wide && place == .page }

    var body: some View {
        ScrollViewReader { way in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) { content }
                    .modifier(DocEdges())
                    .padding(.bottom, Kit.pick(48, pad: 48, mac: 48))
                    .frame(maxWidth: main ? 776 : .infinity)
                    .frame(maxWidth: .infinity)
            }
            .onScrollGeometryChange(for: Bool.self) {
                $0.contentOffset.y + $0.contentInsets.top > 40
            } action: { _, now in
                past = now
            }
            .task(id: at) {
                guard let at else { return }
                try? await Task.sleep(for: .milliseconds(60))
                way.scrollTo(at, anchor: .center)
            }
        }
        .screen()
    }
}

private struct DocEdges: ViewModifier {
    @Environment(\.barPlace) private var place

    func body(content: Content) -> some View {
        content
            .padding(.horizontal, Kit.pick(20, pad: 32, mac: place == .page ? 28 : 32))
            .padding(.top, Kit.wide ? Kit.paneTop - Role.title.above : 8)
    }
}

struct DocTitle: View {
    let words: String
    var sub = ""

    init(_ words: String, sub: String = "") {
        self.words = words
        self.sub = sub
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 7) {
            Text(words).words(.title).foregroundStyle(Theme.text).balanced().accessibilityAddTraits(.isHeader)
            if !sub.isEmpty { Text(sub).words(.sub).foregroundStyle(Theme.text2).fixedSize(horizontal: false, vertical: true) }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

struct DocBones: View {
    @Environment(\.barPlace) private var place

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            Bone(width: 220, height: 26, radius: 8).padding(.bottom, 8)
            ForEach([1, 0.94, 0.98, 0.6, 1, 0.9, 0.45], id: \.self) { part in
                Bone().containerRelativeFrame(.horizontal, alignment: .leading) { width, _ in max(0, min(width, 720) - 64) * part }
            }
            Spacer(minLength: 0)
        }
        .modifier(DocEdges())
        .frame(maxWidth: Kit.wide && place == .page ? 776 : .infinity, maxHeight: .infinity, alignment: .topLeading)
        .frame(maxWidth: .infinity)
        .clipped()
    }
}

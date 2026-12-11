import ClientKit
import DesignSystem
import PDFKit
import SwiftUI

/// Markdown in blocks (headings, lists, code, paragraphs) at chat size; scrolls to the block holding `line`.
struct MarkdownDoc: View {
    let text: String
    var line = 0

    private struct Block: Identifiable {
        enum Kind { case h1, h2, h3, code, para }
        let id: Int
        let kind: Kind
        let text: String
    }

    var body: some View {
        let blocks = parse()
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    ForEach(blocks) { b in block(b).id(b.id) }
                }
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 12)
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .onAppear {
                guard line > 0, let b = blocks.last(where: { $0.id <= line }) else { return }
                proxy.scrollTo(b.id, anchor: .top)
            }
        }
        .accessibilityIdentifier("file-markdown")
    }

    @ViewBuilder
    private func block(_ b: Block) -> some View {
        switch b.kind {
        case .h1: Text(inline(b.text)).font(Theme.F.title2).foregroundStyle(Theme.text)
        case .h2: Text(inline(b.text)).font(Theme.F.title3).foregroundStyle(Theme.text)
        case .h3: Text(inline(b.text)).font(Theme.F.headline).foregroundStyle(Theme.text)
        case .code:
            Text(b.text)
                .font(Theme.F.code)
                .foregroundStyle(Theme.text)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(14)
                .background(RoundedRectangle(cornerRadius: Theme.R.code, style: .continuous).fill(Theme.bg2))
        case .para:
            Text(inline(b.text)).font(Theme.F.chat).lineSpacing(3).foregroundStyle(Theme.text)
        }
    }

    private func inline(_ s: String) -> AttributedString {
        (try? AttributedString(markdown: s, options: .init(interpretedSyntax: .inlineOnlyPreservingWhitespace))) ?? AttributedString(s)
    }

    private func parse() -> [Block] {
        var out: [Block] = []
        var para: [String] = []
        var start = 0
        var code: [String]?
        func flush() {
            if !para.isEmpty { out.append(Block(id: start, kind: .para, text: para.joined(separator: "\n"))) }
            para = []
        }
        for (i, raw) in text.components(separatedBy: "\n").enumerated() {
            let n = i + 1
            let l = raw.trimmingCharacters(in: .whitespaces)
            if var c = code {
                if l.hasPrefix("```") {
                    out.append(Block(id: start, kind: .code, text: c.joined(separator: "\n")))
                    code = nil
                } else {
                    c.append(raw)
                    code = c
                }
                continue
            }
            if l.hasPrefix("```") {
                flush()
                start = n
                code = []
            } else if l.isEmpty {
                flush()
            } else if let m = l.wholeMatch(of: /(#{1,6})\s+(.*)/) {
                flush()
                out.append(Block(id: n, kind: m.1.count == 1 ? .h1 : m.1.count == 2 ? .h2 : .h3, text: String(m.2)))
            } else {
                if para.isEmpty { start = n }
                let item = l.wholeMatch(of: /[-*+]\s+(.*)/).map { "\u{2022} " + $0.1 } ?? l
                para.append(item)
            }
        }
        if let c = code { out.append(Block(id: start, kind: .code, text: c.joined(separator: "\n"))) }
        flush()
        return out
    }
}

/// Code and text in wrapped mono, line by line; scrolls to `line`.
struct TextDoc: View {
    let text: String
    var line = 0

    var body: some View {
        let lines = text.components(separatedBy: "\n")
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 2) {
                    ForEach(Array(lines.enumerated()), id: \.offset) { i, l in
                        Text(l.isEmpty ? " " : l)
                            .font(Theme.F.code)
                            .foregroundStyle(Theme.text)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .background(i + 1 == line ? Theme.fill3 : Color.clear)
                            .id(i + 1)
                    }
                }
                .textSelection(.enabled)
                .padding(.horizontal, Theme.S.edge)
                .padding(.vertical, 12)
            }
            .onAppear { if line > 0 { proxy.scrollTo(line, anchor: .center) } }
        }
        .accessibilityIdentifier("file-text")
    }
}

/// A PDF scrolling top to bottom, with "1 / 6" that fades a second after the page changes.
struct PDFDoc: View {
    let data: Data
    @State private var page = 1
    @State private var pages = 1
    @State private var shown = true

    var body: some View {
        PDFKitView(data: data, page: $page, pages: $pages)
            .overlay(alignment: .bottom) {
                Text("\(page) / \(pages)")
                    .font(Theme.mono(13, .medium))
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 12)
                    .frame(height: 28)
                    .glassEffect(Theme.glass, in: .capsule)
                    .padding(.bottom, 12)
                    .opacity(shown ? 1 : 0)
                    .animation(.easeOut(duration: 0.3), value: shown)
            }
            .task(id: page) {
                shown = true
                try? await Task.sleep(for: .seconds(1))
                if !Task.isCancelled { shown = false }
            }
            .accessibilityIdentifier("file-pdf")
    }
}

#if os(iOS)
    private struct PDFKitView: UIViewRepresentable {
        let data: Data
        @Binding var page: Int
        @Binding var pages: Int

        func makeUIView(context: Context) -> PDFView {
            let v = PDFView()
            v.displayMode = .singlePageContinuous
            v.displayDirection = .vertical
            v.autoScales = true
            v.backgroundColor = .clear
            v.document = PDFDocument(data: data)
            NotificationCenter.default.addObserver(context.coordinator, selector: #selector(Coordinator.changed(_:)), name: .PDFViewPageChanged, object: v)
            let n = v.document?.pageCount ?? 1
            Task { @MainActor in pages = n }
            return v
        }

        func updateUIView(_ v: PDFView, context: Context) {}

        func makeCoordinator() -> Coordinator { Coordinator(self) }

        @MainActor
        final class Coordinator: NSObject {
            let parent: PDFKitView
            init(_ p: PDFKitView) { parent = p }
            @objc func changed(_ n: Notification) {
                guard let v = n.object as? PDFView, let p = v.currentPage, let doc = v.document else { return }
                parent.page = doc.index(for: p) + 1
            }
        }
    }
#else
    private struct PDFKitView: NSViewRepresentable {
        let data: Data
        @Binding var page: Int
        @Binding var pages: Int

        func makeNSView(context: Context) -> PDFView {
            let v = PDFView()
            v.displayMode = .singlePageContinuous
            v.autoScales = true
            v.document = PDFDocument(data: data)
            let n = v.document?.pageCount ?? 1
            Task { @MainActor in pages = n }
            return v
        }

        func updateNSView(_ v: PDFView, context: Context) {}
    }
#endif

/// An image that fits the screen; pinch to zoom, double-tap to fill.
struct ZoomImage: View {
    let data: Data
    var name = ""
    @State private var scale: CGFloat = 1
    @State private var base: CGFloat = 1
    @State private var offset: CGSize = .zero
    @State private var last: CGSize = .zero
    @State private var fill = false

    var body: some View {
        GeometryReader { g in
            if let img = image {
                img.resizable()
                    .aspectRatio(contentMode: fill ? .fill : .fit)
                    .frame(width: g.size.width, height: g.size.height)
                    .clipped()
                    .scaleEffect(scale)
                    .offset(offset)
                    .gesture(
                        MagnifyGesture()
                            .onChanged { scale = max(1, base * $0.magnification) }
                            .onEnded { _ in
                                base = scale
                                if scale == 1 {
                                    offset = .zero
                                    last = .zero
                                }
                            }
                    )
                    .simultaneousGesture(
                        DragGesture()
                            .onChanged { v in
                                guard scale > 1 else { return }
                                offset = CGSize(width: last.width + v.translation.width, height: last.height + v.translation.height)
                            }
                            .onEnded { _ in last = offset }
                    )
                    .onTapGesture(count: 2) {
                        withAnimation(.snappy(duration: 0.25)) {
                            fill.toggle()
                            scale = 1
                            base = 1
                            offset = .zero
                            last = .zero
                        }
                    }
            }
        }
        .accessibilityLabel(name)
        .accessibilityIdentifier("file-image")
    }

    private var image: Image? {
        #if os(iOS)
            // swiftlint:disable:next accessibility_label_for_image - labelled with the file's name where it is drawn
            UIImage(data: data).map { Image(uiImage: $0) }
        #else
            // swiftlint:disable:next accessibility_label_for_image - labelled with the file's name where it is drawn
            NSImage(data: data).map { Image(nsImage: $0) }
        #endif
    }
}

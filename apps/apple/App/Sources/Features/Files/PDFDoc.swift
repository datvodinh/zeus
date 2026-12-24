import DesignSystem
import PDFKit
import SwiftUI

struct PDFDoc: View {
    let data: Data
    @State private var page = 1
    @State private var pages = 1
    @State private var shown = true

    var body: some View {
        PDFKitView(data: data, page: $page, pages: $pages)
            .overlay(alignment: .bottom) {
                Text("\(page) of \(pages)")
                    .words(.small)
                    .monospacedDigit()
                    .foregroundStyle(Theme.text)
                    .padding(.horizontal, 12)
                    .frame(height: 28)
                    .glassEffect(.regular, in: .capsule)
                    .padding(.bottom, 12)
                    .opacity(shown && pages > 1 ? 1 : 0)
                    .animation(.fade, value: shown)
            }
            .task(id: page) {
                shown = true
                try? await Task.sleep(for: .seconds(1))
                if !Task.isCancelled { shown = false }
            }
            .region("file-pdf")
    }
}

@MainActor
private final class Pages: NSObject {
    var turned: ((Int) -> Void)?

    func watch(_ view: PDFView) {
        NotificationCenter.default.addObserver(self, selector: #selector(changed(_:)), name: .PDFViewPageChanged, object: view)
    }

    @objc func changed(_ note: Notification) {
        guard let view = note.object as? PDFView, let page = view.currentPage, let doc = view.document else { return }
        turned?(doc.index(for: page) + 1)
    }
}

#if os(iOS)
    private typealias Hosts = UIViewRepresentable
#else
    private typealias Hosts = NSViewRepresentable
#endif

private struct PDFKitView: Hosts {
    let data: Data
    @Binding var page: Int
    @Binding var pages: Int

    func makeCoordinator() -> Pages { Pages() }

    #if os(iOS)
        func makeUIView(context: Context) -> PDFView { make(context.coordinator) }
        func updateUIView(_ view: PDFView, context: Context) {}
    #else
        func makeNSView(context: Context) -> PDFView { make(context.coordinator) }
        func updateNSView(_ view: PDFView, context: Context) {}
    #endif

    private func make(_ turns: Pages) -> PDFView {
        let view = PDFView()
        view.displayMode = .singlePageContinuous
        view.displayDirection = .vertical
        view.autoScales = true
        view.backgroundColor = .clear
        view.document = PDFDocument(data: data)
        turns.turned = { page = $0 }
        turns.watch(view)
        let count = view.document?.pageCount ?? 1
        Task { @MainActor in pages = count }
        return view
    }
}

import AppRules
import SwiftUI
import WebKit

/// A page an agent made, in a web view of its own (docs/product/artifacts.md, In the apps): a store that keeps nothing,
/// no window it may open, and no address it may go to but its own files on the content host. Its own scripts run,
/// and its bridge reaches its rows. A preview is drawn at a zoom and takes no touch.
@MainActor
enum ArtifactWebView {
    static func make(_ url: URL, zoom: CGFloat, preview: Bool, rules: ArtifactWebRules) -> WKWebView {
        let c = WKWebViewConfiguration()
        c.websiteDataStore = .nonPersistent()
        c.preferences.javaScriptCanOpenWindowsAutomatically = false
        if let b = rules.bridge { c.userContentController.addScriptMessageHandler(b, contentWorld: .page, name: "bridge") }
        #if os(iOS)
            let w = WKWebView(frame: .zero, configuration: c)
            w.scrollView.isScrollEnabled = !preview
            w.isUserInteractionEnabled = !preview
            w.accessibilityIdentifier = preview ? nil : "artifact-frame"
        #else
            let w: WKWebView = preview ? ArtifactWebInert(frame: .zero, configuration: c) : WKWebView(frame: .zero, configuration: c)
            w.setAccessibilityIdentifier(preview ? nil : "artifact-frame")
        #endif
        w.navigationDelegate = rules
        w.uiDelegate = rules
        w.allowsLinkPreview = false
        w.allowsBackForwardNavigationGestures = false
        w.pageZoom = zoom
        rules.bridge?.web = w
        w.load(URLRequest(url: url))
        return w
    }
}

#if os(iOS)
    struct ArtifactWeb: UIViewRepresentable {
        let url: URL
        var zoom: CGFloat = 1
        var preview = false
        var rows: ArtifactRowsLink?

        func makeCoordinator() -> ArtifactWebRules { ArtifactWebRules(home: url, rows: rows) }

        func makeUIView(context: Context) -> WKWebView {
            ArtifactWebView.make(url, zoom: zoom, preview: preview, rules: context.coordinator)
        }

        func updateUIView(_ w: WKWebView, context: Context) {
            if w.pageZoom != zoom { w.pageZoom = zoom }
            if let rows { context.coordinator.bridge?.changed(rows.rowsMs) }
        }

        static func dismantleUIView(_ w: WKWebView, coordinator: ArtifactWebRules) {
            w.configuration.userContentController.removeAllScriptMessageHandlers()
        }
    }
#else
    struct ArtifactWeb: NSViewRepresentable {
        let url: URL
        var zoom: CGFloat = 1
        var preview = false
        var rows: ArtifactRowsLink?

        func makeCoordinator() -> ArtifactWebRules { ArtifactWebRules(home: url, rows: rows) }

        func makeNSView(context: Context) -> WKWebView {
            ArtifactWebView.make(url, zoom: zoom, preview: preview, rules: context.coordinator)
        }

        func updateNSView(_ w: WKWebView, context: Context) {
            if w.pageZoom != zoom { w.pageZoom = zoom }
            if let rows { context.coordinator.bridge?.changed(rows.rowsMs) }
        }

        static func dismantleNSView(_ w: WKWebView, coordinator: ArtifactWebRules) {
            w.configuration.userContentController.removeAllScriptMessageHandlers()
        }
    }

    /// A preview's web view on the Mac: clicks and scrolls go to what holds it.
    final class ArtifactWebInert: WKWebView {
        override func hitTest(_ point: NSPoint) -> NSView? { nil }
    }
#endif

/// What a page may do: go to its own files under its address on the content host, and nothing else; open no window;
/// reach its rows through its bridge.
@MainActor
final class ArtifactWebRules: NSObject, WKNavigationDelegate, WKUIDelegate {
    private let home: URL
    let bridge: ArtifactBridge?

    init(home: URL, rows: ArtifactRowsLink? = nil) {
        self.home = home
        bridge = rows.map { ArtifactBridge($0) }
    }

    // The handler's @MainActor is part of the signature: without it WebKit never calls this method.
    func webView(
        _ webView: WKWebView, decidePolicyFor navigationAction: WKNavigationAction,
        decisionHandler: @escaping @MainActor (WKNavigationActionPolicy) -> Void
    ) {
        let inside = navigationAction.request.url.map { ArtifactWords.inside($0, home: home) } ?? false
        decisionHandler(inside ? .allow : .cancel)
    }

    func webView(
        _ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration, for navigationAction: WKNavigationAction,
        windowFeatures: WKWindowFeatures
    ) -> WKWebView? {
        nil
    }
}

import AppRules
import SwiftUI
import WebKit

@MainActor
enum ArtifactWebView {
    static func make(_ url: URL, rules: ArtifactWebRules) -> WKWebView {
        let c = WKWebViewConfiguration()
        c.websiteDataStore = .nonPersistent()
        c.preferences.javaScriptCanOpenWindowsAutomatically = false
        if let b = rules.bridge { c.userContentController.addScriptMessageHandler(b, contentWorld: .page, name: "bridge") }
        let w = WKWebView(frame: .zero, configuration: c)
        #if os(iOS)
            w.accessibilityIdentifier = "artifact-frame"
        #else
            w.setAccessibilityIdentifier("artifact-frame")
        #endif
        w.navigationDelegate = rules
        w.uiDelegate = rules
        w.allowsLinkPreview = false
        w.allowsBackForwardNavigationGestures = false
        rules.bridge?.web = w
        w.load(URLRequest(url: url))
        return w
    }
}

#if os(iOS)
    struct ArtifactWeb: UIViewRepresentable {
        let url: URL
        var rows: ArtifactRowsLink?
        var drawn: () -> Void = {}

        func makeCoordinator() -> ArtifactWebRules { ArtifactWebRules(home: url, rows: rows, drawn: drawn) }

        func makeUIView(context: Context) -> WKWebView {
            ArtifactWebView.make(url, rules: context.coordinator)
        }

        func updateUIView(_ w: WKWebView, context: Context) {
            if let rows { context.coordinator.bridge?.changed(rows.rowsMs) }
        }

        static func dismantleUIView(_ w: WKWebView, coordinator: ArtifactWebRules) {
            w.configuration.userContentController.removeAllScriptMessageHandlers()
        }
    }
#else
    struct ArtifactWeb: NSViewRepresentable {
        let url: URL
        var rows: ArtifactRowsLink?
        var drawn: () -> Void = {}

        func makeCoordinator() -> ArtifactWebRules { ArtifactWebRules(home: url, rows: rows, drawn: drawn) }

        func makeNSView(context: Context) -> WKWebView {
            ArtifactWebView.make(url, rules: context.coordinator)
        }

        func updateNSView(_ w: WKWebView, context: Context) {
            if let rows { context.coordinator.bridge?.changed(rows.rowsMs) }
        }

        static func dismantleNSView(_ w: WKWebView, coordinator: ArtifactWebRules) {
            w.configuration.userContentController.removeAllScriptMessageHandlers()
        }
    }
#endif

@MainActor
final class ArtifactWebRules: NSObject, WKNavigationDelegate, WKUIDelegate {
    private let home: URL
    private let drawn: () -> Void
    let bridge: ArtifactBridge?

    init(home: URL, rows: ArtifactRowsLink? = nil, drawn: @escaping () -> Void = {}) {
        self.home = home
        self.drawn = drawn
        bridge = rows.map { ArtifactBridge($0) }
    }

    func webView(_ webView: WKWebView, didCommit navigation: WKNavigation?) { drawn() }

    func webView(_ webView: WKWebView, didFailProvisionalNavigation navigation: WKNavigation?, withError error: any Error) { drawn() }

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

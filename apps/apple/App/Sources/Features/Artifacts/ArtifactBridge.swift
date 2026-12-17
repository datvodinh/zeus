import AppRules
import ClientKit
import CoreFFI
import WebKit

/// What a page's bridge needs from where it is shown: whose rows, whether it may change them, and when they last
/// changed.
struct ArtifactRowsLink {
    let client: Client
    let project: String
    let name: String
    let writes: Bool
    let rowsMs: Int64
}

/// A page's bridge (docs/product/artifacts.md, Live pages): its bridge.rows calls, answered with the app's own
/// session for that page's rows alone, and a word to the page when they change, so it reads them again.
@MainActor
final class ArtifactBridge: NSObject, WKScriptMessageHandlerWithReply {
    private let link: ArtifactRowsLink
    private var rowsMs: Int64
    weak var web: WKWebView?

    init(_ link: ArtifactRowsLink) {
        self.link = link
        rowsMs = link.rowsMs
    }

    // As with the navigation rules, the reply's @MainActor is part of the signature WebKit calls.
    func userContentController(
        _ userContentController: WKUserContentController, didReceive message: WKScriptMessage,
        replyHandler: @escaping @MainActor (Any?, String?) -> Void
    ) {
        guard message.frameInfo.isMainFrame, message.webView === web, let call = ArtifactBridgeCall(message.body, writes: link.writes) else {
            replyHandler(nil, ArtifactBridgeCall.refused(message.body))
            return
        }
        Task {
            do {
                replyHandler(try await answer(call), nil)
            } catch {
                replyHandler(nil, ArtifactLoad.words(error))
            }
        }
    }

    private func answer(_ call: ArtifactBridgeCall) async throws -> Any? {
        let (project, name) = (link.project, link.name)
        switch call {
        case .list:
            let l = try await link.client.call(
                .artifactRows(
                    .with {
                        $0.project = project
                        $0.name = name
                    }), { if case .artifactRows(let x) = $0 { x } else { nil } })
            return l.rows.map { ArtifactBridgeCall.row(key: $0.key, json: $0.valueJson, by: $0.by, updatedMs: $0.updatedMs) }
        case .put(let key, let json):
            let r = try await link.client.call(
                .artifactRowPut(
                    .with {
                        $0.project = project
                        $0.name = name
                        $0.key = key
                        $0.valueJson = json
                    }), { if case .artifactRow(let x) = $0 { x } else { nil } })
            return ArtifactBridgeCall.row(key: r.row.key, json: r.row.valueJson, by: r.row.by, updatedMs: r.row.updatedMs)
        case .remove(let key):
            _ = try await link.client.call(
                .artifactRowDelete(
                    .with {
                        $0.project = project
                        $0.name = name
                        $0.key = key
                    }), { if case .artifactRow(let x) = $0 { x } else { nil } })
            return nil
        }
    }

    /// Tells the page its rows changed, by anyone, so its watchers read them again.
    func changed(_ ms: Int64) {
        guard ms > rowsMs else { return }
        rowsMs = ms
        web?.evaluateJavaScript("window.bridgeChanged && window.bridgeChanged()")
    }
}

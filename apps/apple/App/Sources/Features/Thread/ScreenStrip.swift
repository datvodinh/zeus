import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ScreenStrip: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let tv: ThreadView
    let phase: ThreadIs

    static func shows(_ tv: ThreadView, _ phase: ThreadIs) -> Bool {
        if let screen = tv.screen { return screen.live || phase != .done }
        return tv.thread?.needsKind == "computer" && (phase == .busy || phase == .waits)
    }

    var body: some View {
        let zoom = "screen:\(tv.screen?.run ?? "")"
        Button {
            if let screen = tv.screen { nav.open(.desktop(client.desktop(of: screen.run)), from: zoom) }
        } label: {
            HStack(spacing: 12) {
                picture
                VStack(alignment: .leading, spacing: 1) {
                    Text(verbatim: tv.machine.isEmpty ? "Waiting for a machine" : tv.machine).words(.strong).foregroundStyle(Theme.text)
                    if !tv.machine.isEmpty {
                        Text(verbatim: doing).words(.sub).foregroundStyle(Theme.text2).contentTransition(.opacity).animation(.fade, value: doing)
                    }
                }
                .lineLimit(1)
                .frame(maxWidth: .infinity, alignment: .leading)
                if tv.screen != nil {
                    Image(systemName: "arrow.up.left.and.arrow.down.right")
                        .font(.drawn(16))
                        .foregroundStyle(Theme.text2)
                        .padding(.trailing, 10)
                        .accessibilityHidden(true)
                }
            }
            .padding(8)
            .card(22)
        }
        .buttonStyle(.press)
        .disabled(tv.screen == nil)
        .zooms(from: zoom)
        .accessibilityElement(children: .combine)
        .accessibilityLabel(tv.machine.isEmpty ? "Open the screen" : "Open the screen of \(tv.machine)")
        .accessibilityValue(doing)
        .accessibilityIdentifier("open-screen")
        .region("screen-strip")
    }

    private var picture: some View {
        let size = CGSize(width: 90, height: 56)
        return ZStack {
            Theme.fill
            if let screen = tv.screen { LivePicture(run: screen.run, size: size, radius: 14, live: screen.live) { Color.clear } }
        }
        .frame(width: size.width, height: size.height)
        .clipShape(Theme.rounded(14))
        .opacity(phase == .asks || phase == .failed ? 0.4 : 1)
    }

    private var doing: String {
        guard let t = tv.thread else { return "" }
        switch phase {
        case .asks: return "Waits for you"
        case .failed: return tv.step.map { "Stopped at step \($0.at) of \($0.of)" } ?? "Stopped"
        default:
            let caption = tv.screen?.caption ?? ""
            if !caption.isEmpty { return caption }
            return tv.screen == nil ? "Starting the screen" : Now.thread(tv, t, asks: false, beside: false).words
        }
    }
}

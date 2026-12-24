#if os(macOS)
    import AppRules
    import ClientKit
    import CoreFFI
    import DesignSystem
    import SwiftUI

    struct MacPip: View {
        @Environment(Client.self) private var client
        @Environment(\.openWindow) private var openWindow
        @Environment(\.dismissWindow) private var dismissWindow
        let id: String
        @State private var over = false

        var body: some View {
            let tv = client.thread(id)
            VStack(spacing: 0) {
                Group {
                    if let screen = tv.screen {
                        ScreenView(run: screen.run, on: screen.live, waits: "Starting the screen")
                    } else {
                        Rectangle().fill(Theme.bg3)
                    }
                }
                .frame(width: 306, height: 191)
                .clipped()
                .overlay(alignment: .top) { tools(tv).opacity(over ? 1 : 0) }
                PipLine(tv: tv)
            }
            .floating(16)
            .contentShape(Theme.rounded(16))
            .onTapGesture(count: 2) { expand(tv) }
            .onHover { now in withAnimation(.fade) { over = now } }
            .contextMenu {
                Button("Open Screen") { expand(tv) }
                Button("Close", action: close)
            }
            .region("pip")
            .background(MacCornerSettle())
            .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
            .onChange(of: tv.loaded && tv.screen == nil) { _, ended in if ended { close() } }
        }

        private func tools(_ tv: ThreadView) -> some View {
            HStack {
                RoundButton("xmark", label: "Close", back: .glass, size: 28, action: close).accessibilityIdentifier("pip-close")
                Spacer()
                RoundButton("arrow.up.left.and.arrow.down.right", label: "Open Screen", back: .glass, size: 28) { expand(tv) }
                    .accessibilityIdentifier("pip-open")
            }
            .padding(8)
        }

        private func expand(_ tv: ThreadView) {
            if let run = tv.screen?.run { openWindow(id: MacScenes.page, value: FullPage.screen(client.desktop(of: run))) }
            close()
        }

        private func close() { dismissWindow(id: MacScenes.pip, value: id) }
    }
#endif

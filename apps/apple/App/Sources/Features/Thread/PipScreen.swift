import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct PipScreen: View {
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let id: String
    @State private var corner = Alignment.topTrailing
    @State private var drag = CGSize.zero

    var body: some View {
        let tv = client.thread(id)
        GeometryReader { room in
            VStack(alignment: .leading, spacing: 0) {
                if let screen = tv.screen {
                    ScreenView(run: screen.run, on: screen.live)
                } else {
                    Rectangle().fill(Theme.bg3).aspectRatio(16 / 10, contentMode: .fit)
                }
                PipLine(tv: tv)
            }
            .frame(width: 184)
            .floating(18)
            .offset(drag)
            .onTapGesture { nav.open(.thread(id)) }
            .gesture(moves(room.size))
            .contextMenu { Button("Close") { nav.pip = nil } }
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isButton)
            .accessibilityIdentifier("pip")
            .padding(EdgeInsets(top: 60, leading: 14, bottom: 100, trailing: 14))
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: corner)
        }
        .task(id: id) { await client.watching([Streams.thread(id), Streams.fleet]) }
        .onChange(of: tv.loaded && tv.screen == nil) { _, over in if over { nav.pip = nil } }
    }

    private func moves(_ size: CGSize) -> some Gesture {
        DragGesture()
            .onChanged { drag = $0.translation }
            .onEnded { end in
                let x = (corner.horizontal == .leading ? 0 : size.width) + end.predictedEndTranslation.width
                let y = (corner.vertical == .top ? 0 : size.height) + end.predictedEndTranslation.height
                withAnimation(.settle) {
                    corner = Alignment(horizontal: x < size.width / 2 ? .leading : .trailing, vertical: y < size.height / 2 ? .top : .bottom)
                    drag = .zero
                }
            }
    }
}

struct PipLine: View {
    let tv: ThreadView

    var body: some View {
        HStack(spacing: 6) {
            Text(words).foregroundStyle(Theme.text).lineLimit(1).frame(maxWidth: .infinity, alignment: .leading)
            if let step = tv.step { Text(step.short).monospacedDigit().foregroundStyle(Theme.text3) }
        }
        .font(.role(.small, .semibold))
        .padding(.horizontal, 12)
        .frame(height: 34)
    }

    private var words: String {
        guard let t = tv.thread else { return "" }
        let caption = tv.screen?.caption ?? ""
        return caption.isEmpty ? Now.thread(tv, t, asks: false, beside: false).words : caption
    }
}

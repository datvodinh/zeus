import DesignSystem
import SwiftUI

struct ScreenInputEvent {
    var action: String
    var x: Int = 0
    var y: Int = 0
    var text = ""
    var dy = 0
    var toX = 0
    var toY = 0
    var button = ""
    var mods: [String] = []
}

struct ScreenInputLayer: View {
    let size: CGSize
    let send: (ScreenInputEvent) -> Void
    @State private var typed = ""
    @FocusState private var typing: Bool

    var body: some View {
        GeometryReader { g in
            Color.clear
                .contentShape(Rectangle())
                .gesture(
                    SpatialTapGesture().onEnded { e in
                        let p = map(e.location, g.size)
                        send(ScreenInputEvent(action: "click", x: p.x, y: p.y))
                        typing = true
                    }
                )
                .simultaneousGesture(
                    DragGesture(minimumDistance: 12).onEnded { e in
                        let p = map(e.startLocation, g.size)
                        send(ScreenInputEvent(action: "scroll", x: p.x, y: p.y, dy: Int(-e.translation.height)))
                    }
                )
            TextField("", text: $typed)
                .focused($typing)
                .opacity(0.01)
                .frame(width: 1, height: 1)
                .onChange(of: typed) { _, v in
                    guard !v.isEmpty else { return }
                    send(ScreenInputEvent(action: "type", text: v))
                    typed = ""
                }
                .onSubmit { send(ScreenInputEvent(action: "key", text: "Return")) }
                .accessibilityIdentifier("screen-keys")
        }
        .region("screen-input")
    }

    private func map(_ p: CGPoint, _ view: CGSize) -> (x: Int, y: Int) {
        let scale = min(view.width / size.width, view.height / size.height)
        let left = (view.width - size.width * scale) / 2
        let top = (view.height - size.height * scale) / 2
        return (Int(((p.x - left) / scale).rounded()), Int(((p.y - top) / scale).rounded()))
    }
}

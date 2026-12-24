import SwiftUI

struct ZoomPan: ViewModifier {
    let on: Bool
    @State private var zoom: CGFloat = 1
    @State private var pinch: CGFloat = 1
    @State private var offset = CGSize.zero
    @State private var drag = CGSize.zero

    func body(content: Content) -> some View {
        GeometryReader { room in
            let scale = min(5, max(1, zoom * pinch))
            content
                .frame(width: room.size.width, height: room.size.height)
                .scaleEffect(scale)
                .offset(within(CGSize(width: offset.width + drag.width, height: offset.height + drag.height), scale, room.size))
                .contentShape(Rectangle())
                .gesture(pinches(room.size), including: on ? .all : .subviews)
                .simultaneousGesture(drags(room.size), including: on && zoom > 1 ? .all : .subviews)
                .simultaneousGesture(TapGesture(count: 2).onEnded { turn() }, including: on ? .all : .subviews)
        }
        .onChange(of: on) { _, on in if !on, zoom > 1 { turn() } }
        .accessibilityIdentifier("zoom-pan")
    }

    private func pinches(_ room: CGSize) -> some Gesture {
        MagnifyGesture()
            .onChanged { pinch = $0.magnification }
            .onEnded { _ in
                zoom = min(5, max(1, zoom * pinch))
                pinch = 1
                offset = within(offset, zoom, room)
            }
    }

    private func drags(_ room: CGSize) -> some Gesture {
        DragGesture()
            .onChanged { drag = $0.translation }
            .onEnded { end in
                offset = within(CGSize(width: offset.width + end.translation.width, height: offset.height + end.translation.height), zoom, room)
                drag = .zero
            }
    }

    private func turn() {
        withAnimation(.settle) {
            zoom = zoom > 1 ? 1 : 2.5
            offset = .zero
        }
    }

    private func within(_ to: CGSize, _ scale: CGFloat, _ room: CGSize) -> CGSize {
        let x = room.width * (scale - 1) / 2
        let y = room.height * (scale - 1) / 2
        return CGSize(width: min(x, max(-x, to.width)), height: min(y, max(-y, to.height)))
    }
}

extension View {
    func zoomPan(_ on: Bool = true) -> some View { modifier(ZoomPan(on: on)) }
}

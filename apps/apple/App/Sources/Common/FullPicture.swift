import DesignSystem
import SwiftUI

/// Pinch to zoom up to five times, drag to move around while zoomed, double tap to zoom in or back out. For watching
/// a screen; a screen you drive keeps its gestures for the desktop.
struct ZoomPan: ViewModifier {
    @State private var zoom: CGFloat = 1
    @State private var pinch: CGFloat = 1
    @State private var offset = CGSize.zero
    @State private var drag = CGSize.zero

    func body(content: Content) -> some View {
        GeometryReader { g in
            let scale = min(5, max(1, zoom * pinch))
            let at = clamp(CGSize(width: offset.width + drag.width, height: offset.height + drag.height), scale, g.size)
            content
                .frame(width: g.size.width, height: g.size.height)
                .scaleEffect(scale)
                .offset(at)
                .contentShape(Rectangle())
                .gesture(
                    MagnifyGesture()
                        .onChanged { pinch = $0.magnification }
                        .onEnded { _ in
                            zoom = min(5, max(1, zoom * pinch))
                            pinch = 1
                            offset = clamp(offset, zoom, g.size)
                        }
                )
                .simultaneousGesture(
                    zoom > 1
                        ? DragGesture()
                            .onChanged { drag = $0.translation }
                            .onEnded { e in
                                offset = clamp(CGSize(width: offset.width + e.translation.width, height: offset.height + e.translation.height), zoom, g.size)
                                drag = .zero
                            } : nil
                )
                .onTapGesture(count: 2) {
                    withAnimation(.spring(duration: 0.3)) {
                        zoom = zoom > 1 ? 1 : 2.5
                        offset = .zero
                    }
                }
        }
        .clipped()
        .accessibilityIdentifier("zoom-pan")
    }

    /// The picture never leaves the frame: it moves by at most half of what the zoom added.
    private func clamp(_ o: CGSize, _ scale: CGFloat, _ size: CGSize) -> CGSize {
        let x = size.width * (scale - 1) / 2
        let y = size.height * (scale - 1) / 2
        return CGSize(width: min(x, max(-x, o.width)), height: min(y, max(-y, o.height)))
    }
}

extension View {
    func zoomPan() -> some View { modifier(ZoomPan()) }
}

/// A picture filling the display, to watch it: on iPhone it lies on its side, zooms and pans; the caption stays in
/// the corner and the xmark closes it. Dark in both modes (design system 57).
struct FullPicture<Picture: View>: View {
    @Environment(\.dismiss) private var dismiss
    var caption = ""
    @ViewBuilder let picture: () -> Picture

    var body: some View {
        ZStack(alignment: .topLeading) {
            Theme.bg.ignoresSafeArea()
            picture()
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .zoomPan()
                .ignoresSafeArea(edges: .bottom)
            RoundGlass(action: { dismiss() }) { Image(systemName: "xmark") }
                .accessibilityLabel("Close")
                .accessibilityIdentifier("full-screen-close")
                .padding(16)
        }
        .overlay(alignment: .bottomLeading) {
            if !caption.isEmpty { ScreenTag(text: caption).padding(16).allowsHitTesting(false) }
        }
        .region("full-screen")
        .alwaysDark()
        #if os(iOS)
            .persistentSystemOverlays(.hidden)
        #endif
        .onAppear { Rotation.landscape() }
        .onDisappear { Rotation.free() }
    }
}

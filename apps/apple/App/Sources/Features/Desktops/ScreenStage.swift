import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ScreenStage: View {
    private static let near = 1.6

    @Environment(AppModel.self) private var model
    let d: DesktopVm
    let shut: Bool
    let control: Control
    let lies: Bool

    var body: some View {
        if Kit.wide {
            DesktopPicture(d: d, shut: shut)
                .overlay { if control.on { hand } }
                .ignoresSafeArea(.container, edges: .bottom)
        } else {
            GeometryReader { room in still(room.size) }
                .zoomPan(!control.on)
                .ignoresSafeArea()
                .overlay { if control.on { hand.ignoresSafeArea() } }
        }
    }

    private func still(_ room: CGSize) -> some View {
        let size = d.pixels
        let fit = min(room.width / size.width, room.height / size.height)
        let box = CGSize(width: size.width * fit, height: size.height * fit)
        let grows = control.on && !lies ? Self.near : 1
        let spot = CGPoint(x: at.x / size.width, y: at.y / size.height)
        let lift: CGFloat = control.on && !lies ? control.typing ? -170 : -60 : 0
        return DesktopPicture(d: d, shut: shut)
            .overlay(alignment: .topLeading) {
                if control.on { Arrow().scaleEffect(1 / grows, anchor: .topLeading).offset(x: spot.x * box.width, y: spot.y * box.height) }
            }
            .frame(width: box.width, height: box.height)
            .scaleEffect(grows)
            .offset(x: (0.5 - spot.x) * (grows - 1) * box.width, y: (0.5 - spot.y) * (grows - 1) * box.height + lift)
            .position(x: room.width / 2, y: room.height / 2 - (lies ? 0 : 15))
    }

    private var at: CGPoint { control.at ?? CGPoint(x: d.pixels.width / 2, y: d.pixels.height / 2) }

    private var hand: some View {
        #if os(iOS)
            Hand(size: d.pixels, at: at, direct: Kit.wide) {
                control.at = $0
            } send: {
                control.send($0, model)
            }
            .accessibilityElement()
            .accessibilityLabel("Trackpad")
            .accessibilityIdentifier("trackpad")
        #else
            MouseHand(size: d.pixels) { control.send($0, model) }
                .accessibilityElement()
                .accessibilityLabel("Screen")
                .accessibilityIdentifier("screen-input")
        #endif
    }
}

private struct Arrow: View {
    var body: some View {
        ArrowShape()
            .fill(Theme.knob)
            .stroke(Theme.alwaysBg, style: StrokeStyle(lineWidth: 1.4, lineJoin: .round))
            .frame(width: 22, height: 28)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

private struct ArrowShape: Shape {
    func path(in rect: CGRect) -> Path {
        var path = Path()
        path.move(to: CGPoint(x: 2, y: 2))
        for p in [(2, 24.5), (7.2, 19.7), (10.7, 27.7), (14.5, 26.1), (11, 18.3), (18.3, 18.3)] { path.addLine(to: CGPoint(x: p.0, y: p.1)) }
        path.closeSubpath()
        return path
    }
}

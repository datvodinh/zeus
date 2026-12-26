import SwiftUI

extension View {
    func softEnds() -> some View { modifier(SoftEnds()) }
}

private struct SoftEnds: ViewModifier {
    @State private var goesOn = GoesOn()

    func body(content: Content) -> some View {
        content
            .onScrollGeometryChange(for: GoesOn.self) { scroll in
                GoesOn(above: scroll.visibleRect.minY > 1, below: scroll.contentSize.height - scroll.visibleRect.maxY > 1)
            } action: { _, now in
                goesOn = now
            }
            .overlay(alignment: .top) { SoftEnd(from: .top, to: .bottom, on: goesOn.above) }
            .overlay(alignment: .bottom) { SoftEnd(from: .bottom, to: .top, on: goesOn.below) }
    }
}

private struct GoesOn: Equatable {
    var above = false
    var below = false
}

private struct SoftEnd: View {
    let from: UnitPoint
    let to: UnitPoint
    let on: Bool

    var body: some View {
        LinearGradient(colors: [Theme.sheet, Theme.sheet.opacity(0)], startPoint: from, endPoint: to)
            .frame(height: Kit.pick(28, pad: 28, mac: 20))
            .opacity(on ? 1 : 0)
            .animation(.fade, value: on)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
    }
}

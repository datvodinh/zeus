import DesignSystem
import SwiftUI

/// A page that moves passes under the pointer. A Mac looks up what lies there several times for every step of it, which is
/// a quarter of all the work, so nothing can be found on it then. A press ends that (`MacPointer`).
@MainActor
@Observable
final class Quiet {
    private(set) static weak var now: Quiet?
    private(set) var on = false
    #if os(macOS)
        @ObservationIgnored weak var page: NSScrollView?
    #endif

    func moves(_ moving: Bool) {
        guard Kit.pointer, moving != on, !without("quiet") else { return }
        #if os(macOS)
            if MacTrial.words.contains("still") { page?.window?.isMovable = !moving }
            MacBeat.goes(moving, beside: page)
            if moving { page?.verticalScroller?.alphaValue = 1 }
            MacPointer.said(moving ? "covers" : "uncovers")
        #endif
        on = moving
        Self.now = moving ? self : nil
    }
}

struct Quieted: ViewModifier {
    let quiet: Quiet

    func body(content: Content) -> some View { content.allowsHitTesting(!quiet.on) }
}

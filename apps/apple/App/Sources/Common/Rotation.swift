import SwiftUI

/// Full screen on iPhone: the app turns on its side and stays there, whatever the rotation lock says, until the
/// screen is closed. iPad and Mac windows already have the room, so nothing turns there.
@MainActor
enum Rotation {
    #if os(iOS)
        static var mask: UIInterfaceOrientationMask = phone ? .allButUpsideDown : .all
        private static var phone: Bool { UIDevice.current.userInterfaceIdiom == .phone }
    #endif

    static func landscape() {
        #if os(iOS)
            guard phone else { return }
            mask = .landscape
            request(.landscape)
        #endif
    }

    static func free() {
        #if os(iOS)
            guard phone, mask == .landscape else { return }
            mask = .allButUpsideDown
            request(.portrait)
        #endif
    }

    #if os(iOS)
        private static func request(_ to: UIInterfaceOrientationMask) {
            for case let scene as UIWindowScene in UIApplication.shared.connectedScenes {
                for w in scene.windows {
                    var top = w.rootViewController
                    while let c = top {
                        c.setNeedsUpdateOfSupportedInterfaceOrientations()
                        top = c.presentedViewController
                    }
                }
                scene.requestGeometryUpdate(.iOS(interfaceOrientations: to)) { _ in }
            }
        }
    #endif
}

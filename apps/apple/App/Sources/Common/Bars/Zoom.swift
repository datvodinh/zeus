import SwiftUI

extension EnvironmentValues {
    @Entry var zoomSpace: Namespace.ID?
}

private struct ZoomSource: ViewModifier {
    let id: String
    @Environment(\.zoomSpace) private var space

    func body(content: Content) -> some View {
        #if os(iOS)
            if let space { content.matchedTransitionSource(id: id, in: space) } else { content }
        #else
            content
        #endif
    }
}

private struct ZoomEnd: ViewModifier {
    let id: String?
    @Environment(\.zoomSpace) private var space

    func body(content: Content) -> some View {
        #if os(iOS)
            if let space, let id { content.navigationTransition(.zoom(sourceID: id, in: space)) } else { content }
        #else
            content
        #endif
    }
}

extension View {
    func zooms(from id: String) -> some View { modifier(ZoomSource(id: id)) }
    func zoomed(from id: String?) -> some View { modifier(ZoomEnd(id: id)) }
}

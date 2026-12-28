import AppRules
import DesignSystem
import SwiftUI

struct FullBody: View {
    @Environment(Nav.self) private var nav
    @Binding var page: FullPage

    var body: some View {
        faded.environment(\.barPlace, .page).environment(\.replaces, swap)
    }

    @ViewBuilder private var faded: some View {
        if case .screen = page {
            content
        } else {
            content.modifier(TopFade()).overlay(alignment: .top) { if Kit.pointer { UnderToolbar() } }
        }
    }

    @ViewBuilder private var content: some View {
        switch page {
        case .screen(let desktop): ScreenPage(desktop: desktop)
        case .file(let spot): FilePage(spot: spot).id(spot.path)
        case .artifact(let project, let name): ArtifactPage(project: project, name: name)
        case .change(let target): ChangePage(target: target)
        }
    }

    private func swap(_ old: Route, _ new: Route) {
        if case .file(let was) = page, old == .file(was), case .file(let now) = new { page = .file(now) }
        nav.replace(old, with: new)
    }
}

/// The toolbar of a window with one page: the page's own color, and the line that all bars of a Mac have.
private struct UnderToolbar: View {
    var body: some View {
        Theme.bg.ignoresSafeArea(edges: .top)
            .frame(height: 0)
            .overlay(alignment: .top) { Seam(.horizontal) }
            .allowsHitTesting(false)
    }
}

#if os(iOS)
    struct FullCover: View {
        @State private var page: FullPage

        init(page: FullPage) {
            _page = State(initialValue: page)
        }

        var body: some View {
            FullBody(page: $page)
                .environment(\.barHost, .cover)
                .modifier(FromTheTop())
                .overlay(alignment: .bottom) { UndoCapsule() }
        }
    }
#endif

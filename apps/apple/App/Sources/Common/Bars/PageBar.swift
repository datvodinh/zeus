import ClientKit
import DesignSystem
import SwiftUI

enum BarPlace { case page, pane, panel }

extension EnvironmentValues {
    @Entry var barPlace = BarPlace.page
}

struct PageBar<Line: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.connecting) private var connecting
    @Environment(Nav.self) private var nav
    let title: BarName
    var action: (() -> Void)?
    @ViewBuilder let line: Line
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        content
            .navigationTitle(place == .panel ? "" : title.plain && says ? "Connecting" : title.name)
            .inlineTitle()
            .modifier(OwnBack(on: title.back != nil || closes))
            .safeAreaBar(edge: .top, spacing: 0) {
                if place == .panel {
                    HStack(spacing: 2) {
                        BarTitle(title: title, place: place, action: opens, line: line)
                        Spacer(minLength: 8)
                        ForEach(title.beside.indices, id: \.self) { title.beside[$0] }
                        buttons.buttonStyle(.plain)
                    }
                    .padding(.horizontal, 10)
                    .frame(height: Kit.pick(52, pad: 52, mac: 48))
                }
            }
            .overlay(alignment: .top) { if connecting, place == .page { Color.clear.frame(width: 1, height: 1).region("offline") } }
            .toolbar { items }
    }

    private var hasButtons: Bool { Buttons.self != EmptyView.self }
    private var closes: Bool { title.closes && place == .page && !Kit.wide }
    private var says: Bool { connecting && place == .page && !Kit.wide }

    private var opens: (() -> Void)? {
        if let action { return action }
        guard let project = title.project else { return nil }
        return { nav.open(.project(project)) }
    }

    @ToolbarContentBuilder private var items: some ToolbarContent {
        if place == .page, Kit.wide {
            ToolbarItem(placement: .navigation) { BarTitle(title: title, place: place, action: opens, line: line) }
                .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
            beside
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else if place == .page {
            if closes { ToolbarItem(placement: .cancellationAction) { CloseButton() } }
            if !title.plain {
                ToolbarItem(placement: .principal) { TitleCapsule(title: title, action: opens) }.sharedBackgroundVisibility(.hidden)
            }
            beside
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else if place == .pane {
            PaneItems(
                back: back, hasButtons: hasButtons, title: BarTitle(title: title, place: place, action: opens, line: line), beside: title.beside,
                buttons: buttons)
        }
    }

    @ToolbarContentBuilder private var beside: some ToolbarContent {
        if let first = title.beside.first {
            ToolbarItem(placement: .primaryAction) { first }
            ToolbarSpacer(.fixed, placement: .primaryAction)
        }
        if title.beside.count > 1 {
            ToolbarItem(placement: .primaryAction) { title.beside[1] }
            ToolbarSpacer(.fixed, placement: .primaryAction)
        }
    }

    private var back: (() -> Void)? {
        if let back = title.back { return back }
        return Kit.pointer && nav.paneGoesBack ? { nav.back() } : nil
    }
}

private struct OwnBack: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        #if os(iOS)
            content.navigationBarBackButtonHidden(on)
        #else
            content
        #endif
    }
}

extension View {
    func bar<Line: View, Buttons: View>(
        _ title: BarName, action: (() -> Void)? = nil, @ViewBuilder line: () -> Line = { EmptyView() },
        @ViewBuilder buttons: () -> Buttons = { EmptyView() }
    ) -> some View {
        modifier(PageBar(title: title, action: action, line: line, buttons: buttons))
    }
}

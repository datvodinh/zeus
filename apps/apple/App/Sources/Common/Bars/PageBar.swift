import ClientKit
import DesignSystem
import SwiftUI

enum BarPlace {
    case page, pane, panel

    @MainActor
    func draws(_ host: BarHost) -> Bool { !Kit.pointer && Kit.wide && (self != .page || host != .alone) }
}

extension EnvironmentValues {
    @Entry var barPlace = BarPlace.page
}

struct PageBar<Line: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.connecting) private var connecting
    @Environment(\.paneRoom) private var room
    @Environment(Nav.self) private var nav
    let title: BarName
    @ViewBuilder let line: Line
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        Group {
            if place.draws(host) {
                content.modifier(DeskBar(back: back, hasButtons: hasButtons, beside: title.beside, choice: title.choice, title: words, buttons: buttons))
            } else {
                content
                    .modifier(BarWords(name: title.plain && says ? "Connecting" : title.name))
                    .inlineTitle()
                    .modifier(OwnBack(on: title.back != nil || closes))
                    .toolbar { if !covered { items } }
            }
        }
        .overlay(alignment: .top) { if connecting, place == .page { Color.clear.frame(width: 1, height: 1).region("offline") } }
    }

    private var words: BarTitle<Line> { BarTitle(title: title, place: place, action: opens, line: line) }
    private var hasButtons: Bool { Buttons.self != EmptyView.self }
    private var closes: Bool { title.closes && place == .page && !Kit.wide }
    private var says: Bool { connecting && place == .page && !Kit.wide }

    private var opens: (() -> Void)? {
        if let action = title.action { return action }
        guard let project = title.project else { return nil }
        return { nav.open(.project(project)) }
    }

    private var back: (() -> Void)? {
        if let back = title.back { return back }
        return place == .pane && nav.paneGoesBack ? { nav.back() } : nil
    }

    #if os(macOS)
        private var tools: some View {
            HStack(spacing: 6) {
                title.choice
                ForEach(title.beside.indices, id: \.self) { title.beside[$0] }
                if hasButtons { buttons }
            }
            .menuStyle(.button)
            .buttonStyle(BarIcon())
            .padding(.trailing, 4)
        }

        @ToolbarContentBuilder private var items: some ToolbarContent {
            if place == .page {
                BarLead(
                    side: host == .column && !nav.sideShown,
                    title:
                        words
                        .environment(\.titleRoom, host == .column && nav.paneShown ? 240 : 360)
                        .padding(.leading, host == .column && (opens != nil || title.menu != nil) ? 4 : 0))
                if !title.shares { DeskBarCenter() }
                if host == .alone {
                    ToolbarItem(placement: .primaryAction) { tools }.sharedBackgroundVisibility(.hidden)
                } else {
                    beside
                    if hasButtons { ToolbarItem(placement: .primaryAction) { buttons.modifier(Dims()) }.sharedBackgroundVisibility(without("bars") ? .hidden : .automatic) }
                    BarTail(pane: host == .column && nav.hasPane && !nav.paneShown)
                }
            } else {
                if place == .panel { DeskBarCenter() }
                PaneItems(
                    room: room, toggles: place == .pane, back: back, hasButtons: hasButtons, title: words, beside: title.beside, buttons: buttons)
            }
        }
    #else
        @ToolbarContentBuilder private var items: some ToolbarContent {
            if closes { ToolbarItem(placement: .cancellationAction) { CloseButton() } }
            if !title.plain {
                ToolbarItem(placement: .principal) { TitleCapsule(title: title, action: opens) }.sharedBackgroundVisibility(.hidden)
            }
            beside
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        }
    #endif

    @ToolbarContentBuilder private var beside: some ToolbarContent {
        if let first = title.beside.first {
            ToolbarItem(placement: .primaryAction) { first }.sharedBackgroundVisibility(without("bars") ? .hidden : .automatic)
            ToolbarSpacer(.fixed, placement: .primaryAction)
        }
        if title.beside.count > 1 {
            ToolbarItem(placement: .primaryAction) { title.beside[1] }.sharedBackgroundVisibility(without("bars") ? .hidden : .automatic)
            ToolbarSpacer(.fixed, placement: .primaryAction)
        }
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
        _ title: BarName, @ViewBuilder line: () -> Line = { EmptyView() }, @ViewBuilder buttons: () -> Buttons = { EmptyView() }
    ) -> some View {
        modifier(PageBar(title: title, line: line, buttons: buttons))
    }
}

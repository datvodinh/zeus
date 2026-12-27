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
                content.modifier(OverPane(feeds: title.feeds)).modifier(
                    DeskBar(
                        back: back, hasButtons: hasButtons, beside: title.beside, choice: title.choice, middle: middle, feeds: title.feeds, title: words,
                        buttons: buttons))
            } else {
                content
                    .modifier(OverPane(feeds: title.feeds))
                    .modifier(BarWords(name: title.plain && says ? "Connecting" : title.name))
                    .inlineTitle()
                    .modifier(OwnBack(on: title.back != nil || closes))
                    .toolbar { if !covered { items } }
                    #if os(macOS)
                        .modifier(InTheMiddle(on: middle && !covered, title: drawn))
                    #endif
            }
        }
        .overlay(alignment: .top) { if connecting, place == .page { Color.clear.frame(width: 1, height: 1).region("offline") } }
    }

    private var words: BarTitle<Line> { BarTitle(title: title, place: place, action: opens, line: line) }
    private var hasButtons: Bool { Buttons.self != EmptyView.self }
    /// The project's name stands over the middle of its chat.
    private var middle: Bool { title.project != nil && place == .page && host == .column }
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
        private var drawn: BarTitle<Line> { BarTitle(title: title, place: place, action: opens, drawn: true, line: line) }

        @ViewBuilder private var name: some View {
            if middle, let opens {
                PressesTitle(title: title, action: opens)
            } else {
                words
                    .environment(\.titleRoom, host == .column && nav.paneShown ? 240 : 360)
                    .padding(.leading, host == .column && (opens != nil || title.menu != nil) ? 4 : 0)
            }
        }

        @ToolbarContentBuilder private var items: some ToolbarContent {
            if place == .page {
                let pane = host == .column && nav.hasPane && !nav.paneShown
                BarLead(side: host == .column && !nav.sideShown, low: host == .column, title: name)
                if !title.shares { DeskBarCenter() }
                if hasButtons || pane || title.choice != nil || !title.beside.isEmpty {
                    BarTail(low: host == .column) {
                        title.choice
                        ForEach(title.beside.indices, id: \.self) { title.beside[$0] }
                        if hasButtons { buttons }
                        if pane { PaneToggle(leaves: true) }
                    }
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
    #endif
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

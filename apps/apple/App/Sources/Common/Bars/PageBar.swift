import ClientKit
import DesignSystem
import SwiftUI

enum BarPlace { case page, pane, panel }

extension EnvironmentValues {
    @Entry var barPlace = BarPlace.page
}

struct PageBar<Line: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.connecting) private var connecting
    @Environment(Nav.self) private var nav
    let title: BarName
    var action: (() -> Void)?
    @ViewBuilder let line: Line
    @ViewBuilder let buttons: Buttons

    func body(content: Content) -> some View {
        content
            .modifier(BarWords(name: title.plain && says ? "Connecting" : title.name))
            .inlineTitle()
            .modifier(OwnBack(on: title.back != nil || closes))
            .overlay(alignment: .top) { if connecting, place == .page { Color.clear.frame(width: 1, height: 1).region("offline") } }
            .toolbar { if !covered { items } }
    }

    private var hasButtons: Bool { Buttons.self != EmptyView.self }
    private var closes: Bool { title.closes && place == .page && !Kit.wide }
    private var says: Bool { connecting && place == .page && !Kit.wide }
    private var side: Bool { host == .column && !nav.sideShown }

    private var opens: (() -> Void)? {
        if let action { return action }
        guard let project = title.project else { return nil }
        return { nav.open(.project(project)) }
    }

    @ToolbarContentBuilder private var items: some ToolbarContent {
        if place == .page, Kit.wide {
            BarLead(closes: host == .cover, side: side)
            ToolbarItem(placement: .navigation) {
                BarTitle(title: title, place: place, action: opens, line: line).frame(width: title.width, alignment: .leading)
            }
            .sharedBackgroundVisibility(.hidden)
            if title.width == nil { DeskBarCenter() }
            if let choice = title.choice {
                ToolbarItem(placement: .primaryAction) { choice }.sharedBackgroundVisibility(.hidden)
                ToolbarSpacer(.fixed, placement: .primaryAction)
            }
            beside
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
            BarTail(pane: host == .column && nav.hasPane && !nav.paneShown)
        } else if place == .page {
            if closes { ToolbarItem(placement: .cancellationAction) { CloseButton() } }
            if !title.plain {
                ToolbarItem(placement: .principal) { TitleCapsule(title: title, action: opens) }.sharedBackgroundVisibility(.hidden)
            }
            beside
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else if place == .panel {
            BarLead(closes: false, side: side && title.back != nil)
            if let back = title.back {
                ToolbarItem(placement: .navigation) {
                    Button(action: back) { Image(systemName: "chevron.left") }.accessibilityLabel("Back").accessibilityIdentifier("pane-back")
                }
            }
            ToolbarItem(placement: .navigation) { BarTitle(title: title, place: place, action: opens, line: line) }
                .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
            if hasButtons { ToolbarItem(placement: .primaryAction) { buttons } }
        } else {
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

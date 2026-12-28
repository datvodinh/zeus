import DesignSystem
import SwiftUI

extension EnvironmentValues {
    @Entry var deskTop: CGFloat = 8
}

struct DeskBar<Title: View, Buttons: View>: ViewModifier {
    @Environment(\.barPlace) private var place
    @Environment(\.barHost) private var host
    @Environment(\.covered) private var covered
    @Environment(\.deskTop) private var top
    @Environment(\.paneRoom) private var room
    @Environment(Nav.self) private var nav
    var name = ""
    var back: (() -> Void)?
    let hasButtons: Bool
    var beside: [AnyView] = []
    var choice: AnyView?
    var middle = false
    var feeds = false
    var aside: CGFloat = 0
    let title: Title
    let buttons: Buttons

    func body(content: Content) -> some View {
        #if os(macOS)
            content.modifier(BarWords(name: name)).overlay(alignment: .top) {
                row.padding(.top, top)
                    .frame(height: DeskTools.high, alignment: .top)
                    .background { MovesTheWindow() }
                    .background(alignment: .top) { if place == .page, !feeds { TopShade() } }
                    .ignoresSafeArea(edges: .top)
            }
        #else
            content
                .safeAreaInset(edge: .top, spacing: 0) {
                    row.id(covered).transition(.identity).padding(.top, top)
                        .background { Color.clear.contentShape(Rectangle()).onTapGesture {}.accessibilityHidden(true) }
                        .background(alignment: .top) { if place == .page, !feeds { TopShade(above: top + 4) } }
                }
        #endif
    }

    @ViewBuilder private var row: some View {
        Group {
            if place == .page {
                main
            } else {
                HStack(spacing: BarLine.gap) {
                    if hidden, back != nil { SideToggle().buttonStyle(BarIcon()) }
                    PaneRow(
                        room: room, end: end + aside, tail: end, back: back, hasButtons: hasButtons, title: title, beside: beside, buttons: buttons)
                }
                .modifier(BesideTheTools(from: place == .panel && back != nil ? BarLine.panel : nil))
            }
        }
        .frame(height: BarLine.side)
        .padding(.top, BarLine.inset)
        .frame(height: BarLine.high, alignment: .top)
    }

    /// The pane's own button stands over its bar (`StandingToggle`, `DeskTools`).
    private var end: CGFloat { BarLine.inset + (place == .pane ? BarLine.side + BarLine.gap : 0) }
    private var edge: CGFloat { host == .column ? BarLine.panel : 0 }
    /// Over the columns of a Mac the sidebar's button stands by itself (`DeskTools`).
    private var hidden: Bool { !Kit.pointer && host == .column && (!nav.sideShown || nav.tight) }
    private var standing: Bool { host == .column && nav.hasPane && !nav.paneShown }

    private var main: some View {
        ZStack {
            ends
            if middle {
                title
                    .modifier(BesideTheTools(from: 0, least: 2 * BarLine.gap + BarLine.inset + BarLine.side, both: true))
                    .frame(maxWidth: .infinity)
            }
        }
    }

    private var ends: some View {
        HStack(spacing: BarLine.gap) {
            if host == .cover { CloseButton() }
            if hidden { SideToggle().padding(.leading, edge) }
            if !middle { title.layoutPriority(1) }
            Spacer(minLength: 0)
            choice
            ForEach(beside.indices, id: \.self) { beside[$0] }
            if hasButtons { buttons }
        }
        .menuStyle(.button)
        .buttonStyle(BarIcon())
        .frame(height: BarLine.side)
        .modifier(BesideTheTools(from: 0))
        .padding(.trailing, edge + BarLine.inset + (standing ? BarLine.side + BarLine.gap : 0))
        .containerCornerOffset(hidden || host == .cover ? .leading : [], sizeToFit: true)
    }
}

/// Keeps a bar free of what stands at its left end: on a Mac the sidebar's button too, when the page begins at the window's
/// edge.
private struct BesideTheTools: ViewModifier {
    #if os(macOS)
        @Environment(\.sideEdge) private var side
    #endif
    /// How far from the page's edge this bar begins, for the first bar of the window.
    let from: CGFloat?
    var least = BarLine.inset
    var both = false

    func body(content: Content) -> some View { content.padding(.leading, free).padding(.trailing, both ? free : 0) }

    private var free: CGFloat {
        #if os(macOS)
            if let from, let side { return max(least, side.taken - from) }
        #endif
        return least
    }
}

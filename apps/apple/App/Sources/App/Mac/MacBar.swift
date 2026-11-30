#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// A 40 round glass button on the toolbar line (mac-spec, Scale). `on` tints it white 20% (the threads button while
    /// the pane is open) and `dot` adds the 9 white dot of an open question.
    struct MacRound: View {
        let icon: String
        var on = false
        var dot = false
        let action: () -> Void

        var body: some View {
            Button(action: action) {
                Image(systemName: icon)
                    .font(.mac(size: 17, weight: .medium))
                    .foregroundStyle(Theme.text)
                    .frame(width: MacMetrics.control, height: MacMetrics.control)
                    .contentShape(Circle())
            }
            .buttonStyle(.plain)
            .glassEffect(on ? .regular.tint(Color.white.opacity(0.2)).interactive() : .regular.interactive(), in: .circle)
            .overlay(alignment: .topTrailing) {
                if dot {
                    Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                        .offset(x: -8, y: 7)
                        .accessibilityIdentifier("needs-you-dot")
                }
            }
        }
    }

    /// A page's title on the toolbar line: 17 semibold, centered.
    struct MacTitle: View {
        let text: String

        var body: some View {
            Text(text)
                .font(.mac(size: 17, weight: .semibold))
                .foregroundStyle(Theme.text)
                .lineLimit(1)
                .accessibilityAddTraits(.isHeader)
                .accessibilityIdentifier("page-title")
        }
    }

    /// The soft edge under the toolbar line (mac-spec, Main column): the window's gray behind the toolbar, gone by 56
    /// from the top, where a page's first row rests (a longer fade grayed the top of the white failed-run card). It
    /// stands in for the system's scroll edge, which draws a lighter band as wide as the column.
    struct MacTopFade: View {
        var body: some View {
            VStack(spacing: 0) {
                LinearGradient(
                    stops: [.init(color: Theme.bg, location: 0), .init(color: Theme.bg, location: 0.7), .init(color: Theme.bg.opacity(0), location: 1)],
                    startPoint: .top, endPoint: .bottom
                )
                .frame(height: 56)
                Spacer(minLength: 0)
            }
            .ignoresSafeArea(edges: .top)
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
    }

    extension View {
        /// The Mac's own soft edge under the toolbar, in place of the system's.
        func macEdge() -> some View {
            scrollEdgeEffectHidden(true, for: .top).overlay { MacTopFade() }
        }

        /// A root page of the main column: its title centered on the toolbar line, the page kept to the reading column.
        func macPage(_ title: String, limit: CGFloat = MacMetrics.column) -> some View {
            macEdge()
                .modifier(MacColumn(limit: limit))
                .toolbar {
                    ToolbarItem(placement: .principal) { MacTitle(text: title) }
                        .sharedBackgroundVisibility(.hidden)
                }
        }
    }
#endif

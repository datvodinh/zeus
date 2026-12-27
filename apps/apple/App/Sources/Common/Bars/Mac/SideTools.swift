#if os(macOS)
    import DesignSystem
    import SwiftUI

    /// The buttons over the sidebar. The sidebar draws them, so they go along with it. The toolbar lies over them and keeps every
    /// press, so what is pressed stands there (`PressesTools`), once the sidebar has its width: before that the toolbar has
    /// no room for them and would put them behind its own "more" button.
    @MainActor
    @Observable
    final class SideTools {
        @MainActor
        @Observable
        final class Tool {
            fileprivate var over = false
            fileprivate var down = false
        }

        fileprivate let search = Tool()
        fileprivate let side = Tool()
    }

    struct DrawsTools: ViewModifier {
        let tools: SideTools

        func body(content: Content) -> some View {
            content.overlay(alignment: .topTrailing) {
                HStack(spacing: BarLine.gap) {
                    Image(systemName: "magnifyingglass").modifier(BarRound(over: tools.search.over, down: tools.search.down))
                    Image(systemName: "sidebar.left").modifier(BarRound(over: tools.side.over, down: tools.side.down))
                }
                .frame(height: 2 * OnTheLine.middle)
                .padding(.trailing, BarLine.inset)
                .allowsHitTesting(false)
                .accessibilityHidden(true)
                .ignoresSafeArea(edges: .top)
            }
        }
    }

    struct PressesTools: ViewModifier {
        @Environment(Nav.self) private var nav
        @State private var arrived = true
        let tools: SideTools

        func body(content: Content) -> some View {
            content
                .toolbar {
                    if nav.sideShown, arrived {
                        ToolbarSpacer(.flexible, placement: .primaryAction)
                        ToolbarItem(placement: .primaryAction) {
                            HStack(spacing: BarLine.gap) {
                                SearchButton().buttonStyle(Unseen(tool: tools.search))
                                SideToggle(inside: true).buttonStyle(Unseen(tool: tools.side))
                            }
                            .accessibilityElement(children: .contain)
                            .modifier(OnTheLine())
                        }
                        .sharedBackgroundVisibility(.hidden)
                    }
                }
                .task(id: nav.sideShown) {
                    if !nav.sideShown { arrived = false }
                    guard nav.sideShown, !arrived else { return }
                    try? await Task.sleep(for: .milliseconds(450))
                    if !Task.isCancelled { arrived = true }
                }
        }
    }

    private struct Unseen: ButtonStyle {
        let tool: SideTools.Tool

        func makeBody(configuration: Configuration) -> some View {
            Color.clear
                .frame(width: BarLine.side, height: BarLine.side)
                .contentShape(Circle())
                .onHover { tool.over = $0 }
                .onChange(of: configuration.isPressed) { _, down in tool.down = down }
                .onDisappear { (tool.over, tool.down) = (false, false) }
        }
    }
#endif

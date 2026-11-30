import ClientKit
import DesignSystem
import SwiftUI

/// The project chat's bar (design system 40): the project capsule in the center and the threads button on the right,
/// with the 9 white dot while a question is open. On the Mac the threads button is the window's last item, and left
/// of it, apart, sits the pane's one action while it applies: plus while the pane shows the Overview, ··· while it
/// shows a thread (mac-spec v1.1, System window chrome). It is all one toolbar so that the order holds.
struct ChatBar: ToolbarContent {
    let nav: Nav
    let project: String
    let vm: Project?
    /// A question is open in this project.
    let dot: Bool
    /// The Mac's pane: whether it is open, and the page on top of it.
    let pane: Bool
    let top: Route?

    var body: some ToolbarContent {
        ToolbarItem(placement: .principal) {
            Button {
                nav.projectSettings = project
            } label: {
                HStack(spacing: 9) {
                    if let vm { MochiAvatar(project: vm, size: CGFloat(30).kit) }
                    Text(vm?.name ?? "").font(.scaled(size: 17, weight: .semibold)).lineLimit(1)
                }
                .padding(EdgeInsets(top: 0, leading: 7, bottom: 0, trailing: 16))
                .frame(height: 40)
            }
            .buttonStyle(.plain)
            .glassEffect(.regular.interactive(), in: .capsule)
            .accessibilityIdentifier("project-name-capsule")
        }
        .sharedBackgroundVisibility(.hidden)
        #if os(macOS)
            // The system draws these (mac-spec v1.1.1): one look for every toolbar button, dimmed together in an inactive window.
            if pane {
                ToolbarItem(placement: .primaryAction) {
                    if case .thread(let id) = top {
                        ThreadMore(id: id)
                    } else if top == nil {
                        Button {
                            nav.overviewPlus += 1
                        } label: {
                            Image(systemName: "plus")
                        }
                        .accessibilityLabel("Add")
                        .accessibilityIdentifier("overview-plus")
                    }
                }
                ToolbarSpacer(.fixed, placement: .primaryAction)
            }
            ToolbarItem(placement: .primaryAction) {
                Button {
                    nav.threads(project)
                } label: {
                    Image(systemName: "checklist")
                        // From the glyph's center, which is the circle's: the system clips the label to its 36 circle, so
                        // the dot sits whole inside it, half a point clear of the glyph's top line (mac-spec v1.1.2).
                        .overlay {
                            if dot {
                                Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                                    .offset(x: 8, y: -10.5)
                                    .accessibilityIdentifier("needs-you-dot")
                            }
                        }
                }
                .modifier(PaneOpen(on: pane))
                .accessibilityLabel(dot ? "Threads, one asks" : "Threads")
                .accessibilityIdentifier("open-threads")
            }
        #else
            ToolbarItem(placement: .primaryAction) {
                Button {
                    nav.threads(project)
                } label: {
                    Image(systemName: "checklist")
                        .font(.system(size: CGFloat(20).kit, weight: .regular))
                        .imageScale(.medium)
                        .foregroundStyle(Theme.text)
                        .frame(width: CGFloat(44).kit, height: CGFloat(44).kit)
                        .overlay(alignment: .topTrailing) {
                            if dot {
                                Circle().fill(Theme.needsYou).frame(width: 9, height: 9)
                                    .offset(x: -9, y: 8)
                                    .accessibilityIdentifier("needs-you-dot")
                            }
                        }
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .glassEffect(.regular.interactive(), in: .circle)
                .sensoryFeedback(.impact(weight: .light), trigger: nav.top(.overview(project))) { _, now in now }
                .accessibilityLabel(dot ? "Threads, one asks" : "Threads")
                .accessibilityIdentifier("open-threads")
            }
            .sharedBackgroundVisibility(.hidden)
        #endif
    }
}

#if os(macOS)
    /// The threads button while the pane is open: the system's prominent button, white 20%.
    private struct PaneOpen: ViewModifier {
        let on: Bool

        func body(content: Content) -> some View {
            if on {
                content.buttonStyle(.borderedProminent).tint(Color.white.opacity(0.2))
            } else {
                content
            }
        }
    }
#endif

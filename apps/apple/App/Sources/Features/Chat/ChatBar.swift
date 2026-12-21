import ClientKit
import DesignSystem
import SwiftUI

/// The project chat's bar (design system 40): the capsule in the center, the threads button with its dot on the right.
/// On the desk the pane's one action sits left of it: plus over the Overview, ··· over a thread. The Mac leads the
/// toolbar with the project's name, the status under it, and groups its buttons (design system 03, Toolbar).
struct ChatBar: ToolbarContent {
    let nav: Nav
    let project: String
    let vm: Project?
    /// A question is open in this project.
    let dot: Bool
    /// The desk, and its pane: whether it is open and the page on top of it.
    let desk: Bool
    let pane: Bool
    let top: Route?
    /// The Mac: the chat's status, the second line of the title.
    var status: ChatStatusLine?
    /// The Mac: Project Settings is open, as a popover from the title.
    var settings = false

    var body: some ToolbarContent {
        if let status {
            ToolbarItem(placement: .navigation) {
                Button {
                    nav.projectSettings = project
                } label: {
                    HStack(spacing: 8) {
                        if let vm { MochiAvatar(project: vm, size: 28) }
                        VStack(alignment: .leading, spacing: 0) {
                            Text(vm?.name ?? "")
                                .font(.mac(size: DeskLook.title, weight: .semibold))
                                .foregroundStyle(Theme.text)
                                .lineLimit(1)
                                .accessibilityIdentifier("project-title")
                            status
                        }
                    }
                    .padding(.horizontal, 6)
                    .frame(height: 40)
                    .deskRowFill()
                }
                .buttonStyle(.plain)
                .help("Project Settings (\u{2318}I)")
                .accessibilityIdentifier("project-name-capsule")
                .popover(
                    isPresented: Binding(get: { settings }, set: { if !$0 { nav.projectSettings = nil } }),
                    arrowEdge: .bottom
                ) {
                    ProjectSettingsPopover(project: project)
                }
            }
            .sharedBackgroundVisibility(.hidden)
            DeskBarCenter()
        } else {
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
                .glassEffect(Theme.glass.interactive(), in: .capsule)
                .accessibilityIdentifier("project-name-capsule")
            }
            .sharedBackgroundVisibility(.hidden)
        }
        if desk {
            // The system draws these: one look for every toolbar button, dimmed together in an inactive window.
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
                        .help("Add")
                        .accessibilityLabel("Add")
                        .accessibilityIdentifier("overview-plus")
                    }
                }
                // The Mac's buttons share one glass group; the iPad's stand apart.
                if status == nil { ToolbarSpacer(.fixed, placement: .primaryAction) }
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
                                Circle().fill(Theme.accent).frame(width: 9, height: 9)
                                    .offset(x: 8, y: -10.5)
                                    .accessibilityIdentifier("needs-you-dot")
                            }
                        }
                }
                .modifier(PaneOpen(on: pane))
                .help(pane ? "Hide Threads (\u{2325}\u{2318}I)" : "Show Threads (\u{2325}\u{2318}I)")
                .accessibilityLabel(dot ? "Threads, one asks" : "Threads")
                .accessibilityIdentifier("open-threads")
            }
        } else {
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
                                Circle().fill(Theme.accent).frame(width: 9, height: 9)
                                    .offset(x: -9, y: 8)
                                    .accessibilityIdentifier("needs-you-dot")
                            }
                        }
                        .contentShape(Circle())
                }
                .buttonStyle(.plain)
                .glassEffect(Theme.glass.interactive(), in: .circle)
                .sensoryFeedback(.impact(weight: .light), trigger: nav.top(.overview(project))) { _, now in now }
                .accessibilityLabel(dot ? "Threads, one asks" : "Threads")
                .accessibilityIdentifier("open-threads")
            }
            .sharedBackgroundVisibility(.hidden)
        }
    }
}

/// The threads button while the pane is open: the system's prominent button, white 20%.
private struct PaneOpen: ViewModifier {
    let on: Bool

    func body(content: Content) -> some View {
        if on {
            content.buttonStyle(.borderedProminent).tint(Theme.overlay(0.2))
        } else {
            content
        }
    }
}

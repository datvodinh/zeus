import AppRules
import DesignSystem
import SwiftUI

/// Whether the edge of a column is being dragged. The pages beside it are laid out at each step then, so all they do else
/// waits until it is over.
@MainActor
@Observable
final class Edges {
    static let shared = Edges()

    private(set) var moves = false
    /// Trial only.
    @ObservationIgnored private(set) var count = 0
    @ObservationIgnored private var until = Date.distantPast
    @ObservationIgnored private var sidebar = Date.distantPast

    /// Whether the pages get wider or narrower at the sidebar. Otherwise that is at their other side, where they end at the
    /// pane or at the window.
    var atSidebar: Bool { sidebar > Date() }

    /// The sidebar's edge moves: a step of it, or for as long as the sidebar takes to come or to go.
    func sidebarMoves(for seconds: Double = 0.15) { sidebar = max(sidebar, Date().addingTimeInterval(seconds)) }

    func steps() {
        count += 1
        until = Date().addingTimeInterval(0.15)
        guard !moves else { return }
        moves = true
        Task {
            while until > Date() { try? await Task.sleep(for: .seconds(until.timeIntervalSinceNow)) }
            moves = false
        }
    }
}

/// The edge of a column, which you drag. The column goes along at once, and its width is written down when you let go.
struct ColumnEdge: View {
    let side: HorizontalEdge
    let width: () -> Double
    @Binding var dragged: Double?
    let fits: (Double) -> Double
    /// What a finger that flicks this edge away does.
    var flicked: (() -> Void)?
    /// The width it had when you let go, or none for its own.
    let keeps: (Double?) -> Void
    @State private var from: (width: Double, at: Date)?
    @GestureState private var held = false

    private var reach: CGFloat { Kit.pick(24, pad: 24, mac: 8) }

    var body: some View {
        Color.clear
            .frame(width: reach)
            .contentShape(Rectangle())
            #if os(macOS)
                .pointerStyle(.columnResize)
            #endif
            .gesture(drag)
            .onTapGesture(count: 2) { keeps(nil) }
            .onChange(of: held) { _, held in if !held { ends() } }
            .offset(x: side == .leading ? -reach / 2 : reach / 2)
            .accessibilityHidden(true)
    }

    private var drag: some Gesture {
        DragGesture(minimumDistance: 1, coordinateSpace: .global)
            .updating($held) { _, held, _ in held = true }
            .onChanged { now in
                let start = from ?? (width(), now.time)
                from = start
                Edges.shared.steps()
                dragged = fits(start.width + (side == .leading ? -1 : 1) * Double(now.translation.width))
            }
            .onEnded { now in
                guard let flicked, let from else { return }
                let way = now.translation
                guard Desk.flicks(way: Double(way.width), across: Double(way.height), seconds: now.time.timeIntervalSince(from.at)) else { return }
                dragged = nil
                flicked()
            }
    }

    /// Also when the system takes the finger away.
    private func ends() {
        if let dragged { keeps(dragged) }
        (dragged, from) = (nil, nil)
    }
}

/// Nothing is found under the pointer in it while an edge is dragged. The pages would look it up at each step.
struct NotFound: ViewModifier {
    func body(content: Content) -> some View { content.allowsHitTesting(!Edges.shared.moves) }
}

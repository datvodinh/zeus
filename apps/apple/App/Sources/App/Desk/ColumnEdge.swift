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
    @ObservationIgnored private var until = Date.distantPast

    func steps() {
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
            .task { await plays() }
    }

    /// Drags by itself a while after the pane came, as a hand would.
    private func plays() async {
        guard side == .leading, let after = FeedProbe.drags else { return }
        try? await Task.sleep(for: .seconds(after))
        for (by, seconds) in [(160.0, 1.0), (-160.0, 1.0), (160.0, 1.6), (-160.0, 1.6), (160.0, 0.35), (-160.0, 0.35)] {
            if Task.isCancelled { return }
            let from = width()
            FeedProbe.shared.note("drag pane \(from) by \(by) in \(seconds)")
            await goes(from, by, seconds) { now in
                withTransaction(\.tracksVelocity, false) {
                    Edges.shared.steps()
                    dragged = fits(now)
                }
            }
            ends()
            FeedProbe.shared.note("drag pane let go")
            try? await Task.sleep(for: .seconds(1.5))
        }
        for by in [60.0, -60.0] {
            guard !Task.isCancelled, let from = FeedProbe.side?(nil) else { return }
            FeedProbe.shared.note("drag sidebar \(from) by \(by)")
            await goes(Double(from), by, 0.6) { _ = FeedProbe.side?(CGFloat($0)) }
            FeedProbe.shared.note("drag sidebar let go")
            try? await Task.sleep(for: .seconds(1.5))
        }
        FeedProbe.shared.writes()
    }

    private func goes(_ from: Double, _ by: Double, _ seconds: Double, _ step: (Double) -> Void) async {
        let begun = Date()
        while !Task.isCancelled {
            let way = min(1, Date().timeIntervalSince(begun) / seconds)
            step(from + by * way)
            if way == 1 { return }
            try? await Task.sleep(for: .milliseconds(8))
        }
    }

    private var drag: some Gesture {
        DragGesture(minimumDistance: 1, coordinateSpace: .global)
            .updating($held) { _, held, _ in held = true }
            .onChanged { now in
                // SwiftUI would follow the speed of all that goes along, for seconds after you let go.
                withTransaction(\.tracksVelocity, false) {
                    let start = from ?? (width(), now.time)
                    from = start
                    Edges.shared.steps()
                    dragged = fits(start.width + (side == .leading ? -1 : 1) * Double(now.translation.width))
                }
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

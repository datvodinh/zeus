import ClientKit
import SwiftUI
#if canImport(Network)
import Network
#endif
#if os(iOS)
import UIKit
#endif

// Screen states (native-states-spec.md): skeletons for a cold cache, empty states, load failures and the connection
// capsule. Every state takes the content area under the real chrome.

// MARK: skeletons

private struct SweepKey: EnvironmentKey {
    static let defaultValue: Sweep? = nil
}

/// Where the one screen-wide highlight is: a phase (0...1) across a width, or nil under Reduce Motion.
struct Sweep: Equatable {
    var phase: Double
    var width: CGFloat
}

extension EnvironmentValues {
    fileprivate var sweep: Sweep? {
        get { self[SweepKey.self] }
        set { self[SweepKey.self] = newValue }
    }
}

/// A loading screen: one highlight sweeps every bar together (1.6 s, linear), never per bar.
struct SkeletonScreen<Content: View>: View {
    @ViewBuilder var content: Content
    @Environment(\.accessibilityReduceMotion) private var reduce

    var body: some View {
        GeometryReader { g in
            TimelineView(.animation(paused: reduce)) { tl in
                let phase = tl.date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: 1.6) / 1.6
                content
                    .environment(\.sweep, reduce ? nil : Sweep(phase: phase, width: g.frame(in: .global).maxX))
            }
        }
        .allowsHitTesting(false)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Loading")
        .accessibilityIdentifier("skeleton")
    }
}

/// A placeholder bar: white at 6% (8% flat under Reduce Motion), radius half its height.
struct SkeletonBar: View {
    enum Size {
        case text, small, title, custom(CGFloat)
        var height: CGFloat {
            switch self {
            case .text: 12
            case .small: 10
            case .title: 16
            case .custom(let h): h
            }
        }
    }

    var size: Size = .text
    var width: CGFloat?
    var radius: CGFloat?

    var body: some View {
        SkeletonFill(radius: radius ?? size.height / 2)
            .frame(width: width, height: size.height)
    }
}

/// A placeholder block (a face, a tile, a bubble) with the same fill as the bars.
struct SkeletonBlock: View {
    var radius: CGFloat = Theme.R.face

    var body: some View {
        SkeletonFill(radius: radius)
    }
}

private struct SkeletonFill: View {
    let radius: CGFloat
    @Environment(\.sweep) private var sweep

    var body: some View {
        let shape = RoundedRectangle(cornerRadius: radius, style: .continuous)
        if let sweep {
            shape.fill(Color.white.opacity(0.06))
                .overlay {
                    GeometryReader { g in
                        let f = g.frame(in: .global)
                        let band: CGFloat = 240
                        let x = -band + sweep.phase * (sweep.width + 2 * band)
                        LinearGradient(
                            stops: [
                                .init(color: .white.opacity(0), location: 0),
                                .init(color: .white.opacity(0.06), location: 0.5),
                                .init(color: .white.opacity(0), location: 1),
                            ],
                            startPoint: UnitPoint(x: 0, y: 0.41), endPoint: UnitPoint(x: 1, y: 0.59)
                        )
                        .frame(width: band, height: f.height)
                        .offset(x: x - f.minX)
                    }
                }
                .clipShape(shape)
        } else {
            shape.fill(Color.white.opacity(0.08))
        }
    }
}

/// A cold load that failed: what didn't load, why, and how to try again.
struct LoadFailure {
    var title: String
    var cause: String
    var retry: @MainActor () async -> Void
    /// No network at all: the offline scene and "You're offline" instead of the server scene.
    var offline = false
}

/// Loading as the spec times it: nothing for 300 ms, then the skeleton for at least 400 ms, then a 200 ms cross-fade
/// to the content in place. Content that is ready at first draw (from the cache) never shows a skeleton.
struct Loading<Content: View, Skeleton: View>: View {
    let ready: Bool
    var failed: LoadFailure?
    @ViewBuilder var content: Content
    @ViewBuilder var skeleton: Skeleton

    private enum Shown { case nothing, skeleton, content }
    @State private var shown: Shown
    @State private var since = Date.distantPast

    init(ready: Bool, failed: LoadFailure? = nil, @ViewBuilder content: () -> Content, @ViewBuilder skeleton: () -> Skeleton) {
        self.ready = ready
        self.failed = failed
        self.content = content()
        self.skeleton = skeleton()
        _shown = State(initialValue: ready ? .content : .nothing)
    }

    var body: some View {
        ZStack {
            switch shown {
            case .content:
                content.transition(.opacity)
            case .skeleton:
                if let failed {
                    StateView(scene: failed.offline ? .offline : .server, title: failed.title, cause: failed.cause.isEmpty ? nil : failed.cause, button: "Try Again", buttonID: "try-again", glass: true, action: failed.retry).transition(.opacity)
                } else {
                    skeleton.transition(.opacity)
                }
            case .nothing:
                if let failed {
                    StateView(scene: failed.offline ? .offline : .server, title: failed.title, cause: failed.cause.isEmpty ? nil : failed.cause, button: "Try Again", buttonID: "try-again", glass: true, action: failed.retry).transition(.opacity)
                } else {
                    Color.clear
                }
            }
        }
        .animation(.easeInOut(duration: 0.2), value: shown)
        .task(id: "\(ready) \(failed == nil)") {
            if ready {
                if shown == .skeleton {
                    let left = 0.4 - Date().timeIntervalSince(since)
                    if left > 0 { try? await Task.sleep(for: .seconds(left)) }
                }
                if !Task.isCancelled { shown = .content }
            } else if shown != .content {
                try? await Task.sleep(for: .milliseconds(300))
                if !Task.isCancelled, !ready, shown == .nothing {
                    since = Date()
                    shown = .skeleton
                }
            }
        }
    }
}

// MARK: empty states

/// The zero state's white button: 50 pt, label 17 pt semibold.
struct ZeroButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.system(size: 17, weight: .semibold))
            .foregroundStyle(Color.black)
            .padding(.horizontal, 24)
            .frame(height: 50)
            .background(Capsule().fill(Color.white))
            .contentShape(Capsule())
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .opacity(configuration.isPressed ? 0.85 : 1)
            .animation(.spring(duration: 0.25), value: configuration.isPressed)
    }
}

// MARK: connection

extension Client {
    /// A stream's cold load failed: nothing cached and the broker hasn't answered three tries in a row.
    func loadFailure(_ what: String, loaded: Bool, model: AppModel) -> LoadFailure? {
        guard !loaded, model.debugState == "error" || (connection == .offline && attempts >= 3) else { return nil }
        let retry: @MainActor () async -> Void = { [weak self] in
            guard model.debugState != "error" else { return }
            self?.retryNow()
        }
        if !Connectivity.shared.pathOK {
            return LoadFailure(title: "You\u{2019}re offline", cause: "", retry: retry, offline: true)
        }
        return LoadFailure(title: "Couldn\u{2019}t load \(what)", cause: "The server isn\u{2019}t responding.", retry: retry)
    }
}

/// Whether this device has a network path at all (Offline), apart from whether the broker answers (Reconnecting).
@MainActor
@Observable
final class Connectivity {
    static let shared = Connectivity()
    private(set) var pathOK = true
    #if canImport(Network)
    @ObservationIgnored private let monitor = NWPathMonitor()
    #endif

    private init() {
        #if canImport(Network)
        monitor.pathUpdateHandler = { path in
            let ok = path.status == .satisfied
            Task { @MainActor in Connectivity.shared.pathOK = ok }
        }
        monitor.start(queue: DispatchQueue(label: "connectivity"))
        #endif
    }
}

/// Offline, Reconnecting or Unreachable, as one glass capsule. Offline shows at once; Reconnecting waits 1 s so a
/// quick reconnect never flashes. It overlays the content and never pushes it. Unreachable ("Can't reach server · Retry") after 30 s of failed reconnects; a tap retries now.
struct ConnectionCapsule: View {
    @Environment(Client.self) private var client
    @Environment(AppModel.self) private var model
    @State private var visible = false
    @State private var now = Date()

    enum Kind: Equatable { case offline, reconnecting, unreachable }

    private var kind: Kind? {
        if model.debugState == "offline" { return .offline }
        guard client.connection == .offline || client.connection == .connecting else { return nil }
        if !Connectivity.shared.pathOK { return .offline }
        if let d = client.downSince, now.timeIntervalSince(d) >= 30 { return .unreachable }
        return .reconnecting
    }

    var body: some View {
        let k = kind
        ZStack {
            if visible, let k {
                Group {
                    switch k {
                    case .offline:
                        ActivityCapsule(text: "Offline", spinning: false, icon: "wifi.slash")
                    case .reconnecting:
                        ActivityCapsule(text: "Reconnecting")
                    case .unreachable:
                        Button { client.retryNow() } label: {
                            ActivityCapsule(text: "Can\u{2019}t reach server \u{00B7} Retry", spinning: false, icon: "icloud.slash")
                        }
                        .buttonStyle(.plain)
                    }
                }
                .transition(.opacity.combined(with: .scale(scale: 0.95)))
                .accessibilityIdentifier("offline")
            }
        }
        .animation(.easeOut(duration: 0.2), value: visible)
        .animation(.easeOut(duration: 0.2), value: k)
        .task(id: k == nil) {
            guard k != nil else {
                visible = false
                return
            }
            if k != .offline { try? await Task.sleep(for: .seconds(1)) }
            if !Task.isCancelled { visible = true }
        }
        .task(id: client.downSince) {
            while !Task.isCancelled, client.downSince != nil {
                now = Date()
                try? await Task.sleep(for: .seconds(5))
            }
        }
    }
}

extension View {
    /// Large-title screens: the capsule takes the empty middle of the bar's top row, between the avatar and +.
    @ViewBuilder
    func connectionInTitle() -> some View {
        #if os(iOS)
        overlay(alignment: .top) {
            ConnectionCapsule()
                .frame(maxWidth: .infinity)
                .frame(height: 44)
                .padding(.top, BarRow.top)
                .ignoresSafeArea(edges: .top)
        }
        #else
        overlay(alignment: .top) { ConnectionCapsule().padding(.top, 8) }
        #endif
    }

    /// Inline-title screens: the capsule hangs 8 pt under the nav bar. A sheet shows it in its own content instead.
    @ViewBuilder
    func connectionUnderBar(_ on: Bool = true) -> some View {
        if on { overlay(alignment: .top) { ConnectionCapsule().padding(.top, 8) } } else { self }
    }
}

#if os(iOS)
/// Where the navigation bar's top row starts: under the status bar of the window.
private enum BarRow {
    @MainActor static var top: CGFloat {
        let scene = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first
        return scene?.keyWindow?.safeAreaInsets.top ?? 62
    }
}
#endif

private struct OnlineKey: EnvironmentKey {
    static let defaultValue = true
}

extension EnvironmentValues {
    /// False while the socket is down: approvals never queue, so their buttons dim and disable.
    var online: Bool {
        get { self[OnlineKey.self] }
        set { self[OnlineKey.self] = newValue }
    }
}

// MARK: press

/// Cards (project, thread, machine, library) scale to 0.97 and brighten slightly while pressed.
struct CardPressStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .scaleEffect(configuration.isPressed ? 0.97 : 1)
            .brightness(configuration.isPressed ? 0.03 : 0)
            .animation(configuration.isPressed ? .easeOut(duration: 0.1) : .spring(duration: 0.3), value: configuration.isPressed)
    }
}

extension ButtonStyle where Self == CardPressStyle {
    static var card: CardPressStyle { CardPressStyle() }
}

/// Approval buttons while offline: dimmed to 30% and disabled, since a stale approval is unsafe and never queues.
private struct OfflineDimmed: ViewModifier {
    @Environment(\.online) private var online

    func body(content: Content) -> some View {
        content
            .disabled(!online)
            .opacity(online ? 1 : 0.3)
            .animation(.easeOut(duration: 0.2), value: online)
    }
}

extension View {
    func offlineDimmed() -> some View {
        modifier(OfflineDimmed())
    }
}

// MARK: skeleton pieces

/// A thumbnail placeholder that reads as "a screen is coming": ghost window chrome (3 dots, a URL bar, 3 text bars)
/// at white 5–9% on the face's own fill.
struct GhostWindow: View {
    var radius: CGFloat = Theme.R.face

    var body: some View {
        GeometryReader { g in
            let w = g.size.width
            VStack(alignment: .leading, spacing: max(4, w * 0.045)) {
                HStack(spacing: 3) {
                    ForEach(0..<3, id: \.self) { _ in Circle().fill(Color.white.opacity(0.09)).frame(width: 4, height: 4) }
                    Capsule().fill(Color.white.opacity(0.07)).frame(height: 5).padding(.leading, 4)
                }
                ForEach([0.72, 0.56, 0.64], id: \.self) { f in
                    Capsule().fill(Color.white.opacity(0.05)).frame(width: w * f * 0.8, height: 4)
                }
            }
            .padding(max(6, w * 0.07))
        }
        .background(SkeletonBlock(radius: radius))
    }
}

/// A grid card while it loads (Library, Machines): the face with ghost chrome, then two bars; machines add the 9 pt
/// dot before the name bar.
struct CardSkeleton: View {
    var dot = false
    var index = 0

    var body: some View {
        let r: CGFloat = Theme.mac ? 13 : 17
        VStack(alignment: .leading, spacing: 8) {
            GhostWindow(radius: r)
                .aspectRatio(16 / 10, contentMode: .fit)
                .padding(.bottom, 4)
            HStack(spacing: 6) {
                if dot { Circle().fill(Color.white.opacity(0.08)).frame(width: 9, height: 9) }
                SkeletonBar(size: .text, width: [92, 76, 104, 84][index % 4])
            }
            .padding(.horizontal, 6)
            SkeletonBar(size: .small, width: [110, 96, 120, 88][index % 4]).padding(.horizontal, 6)
        }
        .padding(.horizontal, 8)
        .padding(.top, 8)
        .padding(.bottom, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: Theme.mac ? 20 : 24, style: .continuous).fill(Theme.card))
    }
}

/// A 2-column grid of card skeletons under an optional section header bar.
struct GridSkeleton: View {
    var dot = false
    var header = false
    var count = 6

    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: 12) {
                if header { SkeletonBar(size: .title, width: 96).padding(.leading, 4).padding(.top, 6) }
                LazyVGrid(columns: [GridItem(.flexible(), spacing: 12), GridItem(.flexible())], spacing: 12) {
                    ForEach(0..<count, id: \.self) { CardSkeleton(dot: dot, index: $0) }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 8)
        }
    }
}

/// Grouped cells while they load (Credentials, Agents, Settings): 62 pt cells with two bars each.
struct CellsSkeleton: View {
    var groups = [3, 2]

    var body: some View {
        SkeletonScreen {
            VStack(alignment: .leading, spacing: Theme.S.section) {
                ForEach(Array(groups.enumerated()), id: \.offset) { gi, n in
                    VStack(spacing: 0) {
                        ForEach(0..<n, id: \.self) { i in
                            VStack(alignment: .leading, spacing: 8) {
                                SkeletonBar(size: .text, width: [128, 160, 110, 140][(gi + i) % 4])
                                SkeletonBar(size: .small, width: [90, 120, 76, 104][(gi + i) % 4])
                            }
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .padding(.horizontal, 16)
                            .frame(height: 62)
                            if i < n - 1 { Rectangle().fill(Theme.sep).frame(height: 0.5).padding(.leading, 16) }
                        }
                    }
                    .background(RoundedRectangle(cornerRadius: Theme.R.group, style: .continuous).fill(Theme.bg2))
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, Theme.S.edge)
            .padding(.top, 4)
        }
    }
}

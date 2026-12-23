import ClientKit
import DesignSystem
import SwiftUI

#if canImport(Network)
    import Network
#endif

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
                Task { @MainActor in Self.shared.pathOK = ok }
            }
            monitor.start(queue: DispatchQueue(label: "connectivity"))
        #endif
    }
}

extension EnvironmentValues {
    @Entry var online = true
    @Entry var connecting = false
}

struct TellsConnection: ViewModifier {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @State private var late = false

    private var away: Bool { model.debugState == "offline" || client.connection == .offline || client.connection == .connecting }

    func body(content: Content) -> some View {
        content
            .environment(\.online, client.connection == .open && model.debugState != "offline")
            .environment(\.connecting, away && late)
            .task(id: away) {
                late = false
                guard away else { return }
                if Connectivity.shared.pathOK, model.debugState != "offline" { try? await Task.sleep(for: .seconds(1)) }
                if !Task.isCancelled { late = true }
            }
    }
}

private struct OfflineDimmed: ViewModifier {
    @Environment(\.online) private var online

    func body(content: Content) -> some View {
        content.disabled(!online).opacity(online ? 1 : 0.4).animation(.fade, value: online)
    }
}

extension View {
    func offlineDimmed() -> some View { modifier(OfflineDimmed()) }
}

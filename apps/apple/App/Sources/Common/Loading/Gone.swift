import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

extension FleetView {
    func host(of project: Project?) -> MachineVm? {
        guard let id = project?.coordinatorMachine, !id.isEmpty else { return nil }
        return machines.first { $0.id == id }
    }

    var hostsOff: [String] { machines.filter { $0.status != "revoked" && !$0.online && !$0.hostedProjects.isEmpty }.map(\.name) }
}

struct Gone: View {
    enum What: String { case project, thread, schedule, run, file, artifact, change, machine, screen, agent, connection }

    @Environment(Client.self) private var client
    let what: What

    private var away: [String] {
        switch what {
        case .thread, .schedule, .run, .file: client.fleet().hostsOff
        default: []
        }
    }

    var body: some View {
        let away = away
        let thing = "This \(what.rawValue)"
        Nothing(
            away.isEmpty ? "\(thing) is gone" : "\(thing) can\u{2019}t be read while \(Fmt.offline(away))", mood: away.isEmpty ? .error : .sleep,
            size: 128
        )
        .screen()
        .region("gone")
        .task(id: "fleet") { await client.watching([Streams.fleet]) }
    }
}

struct Empty<Below: View>: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    private let project: String
    private let words: String
    private let item: String
    private let below: Below

    init(_ words: String, project: String, item: String, @ViewBuilder below: () -> Below = { EmptyView() }) {
        self.project = project
        self.words = words
        self.item = item
        self.below = below()
    }

    var body: some View {
        let host = client.fleet().host(of: model.project(project))
        if let host, !host.online {
            Nothing(Fmt.offline([host.name]), look: model.look(project), mood: .sleep)
        } else {
            Nothing(words, look: model.look(project), item: item) { below }
        }
    }
}

import AppRules
import ClientKit
import CoreFFI
import SwiftUI

struct ChatFacts {
    struct Trouble: Equatable {
        let id: String
        let words: String
    }

    let machine: String
    let away: Bool
    let restoring: Bool
    let trouble: Trouble?
    let busy: Int
    let place: String

    init(_ p: Project?, fleet: FleetView, threads: [ThreadVm]) {
        let named = { (id: String?) in fleet.machines.first { $0.id == id }?.name ?? "" }
        let host = fleet.host(of: p)
        let name = host?.name ?? ""
        let restores = p?.coordinatorState == "restoring" ? named(p?.restoringOn) : ""
        let standsIn = named(p?.standbyFor)
        machine = name
        away = host.map { !$0.online } ?? (p?.coordinatorState == "away")
        restoring = !restores.isEmpty
        if p?.lostWith.isEmpty == false {
            trouble = Trouble(id: "coordinator-lost", words: "Its machine was removed")
        } else if restoring {
            trouble = Trouble(id: "coordinator-restoring", words: "Restoring on \(restores)")
        } else if p?.coordinatorState == "moving", !name.isEmpty {
            trouble = Trouble(id: "coordinator-moving", words: "Moving to \(name)")
        } else if away, !name.isEmpty {
            trouble = Trouble(id: "coordinator-away", words: "\(name) is offline")
        } else {
            trouble = nil
        }
        busy = threads.count { $0.phase() == .busy }
        let repository = p?.repository ?? ""
        place =
            !standsIn.isEmpty && !name.isEmpty
            ? "On \(name) until \(standsIn) is back" : repository.isEmpty ? RepoName.line(p?.repos ?? []) : repository
    }
}

struct ChatLine: View {
    @Environment(\.connecting) private var connecting
    let facts: ChatFacts

    var body: some View {
        if connecting {
            Text("Connecting").accessibilityIdentifier("chat-status")
        } else if let trouble = facts.trouble {
            Text(trouble.words).accessibilityIdentifier(trouble.id)
        } else if facts.busy > 0 {
            Text("\(facts.busy) \(facts.busy == 1 ? "thread" : "threads") at work")
                .contentTransition(.numericText(value: Double(facts.busy)))
                .accessibilityIdentifier("chat-status")
        } else if !facts.place.isEmpty {
            Text(facts.place).accessibilityIdentifier("chat-status")
        }
    }
}

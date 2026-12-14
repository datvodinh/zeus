import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

/// Where the Add a Machine card is, from the broker's word on its code (contract v1.62).
enum PairStage: Equatable {
    case waiting, noContact, joining, approve, approved, online, failed

    /// A minute with nothing from the computer: what happens before it reaches the broker can't be seen (D5).
    static let noContactMs: Int64 = 60_000

    init(_ p: SetupCodeVm?, quietMs: Int64) {
        switch p?.state {
        case "joining": self = .joining
        case "awaiting_approval": self = .approve
        case "approved": self = .approved
        case "online": self = .online
        case "failed": self = p?.failure == "code_expired" ? .waiting : .failed
        default: self = quietMs >= Self.noContactMs ? .noContact : .waiting
        }
    }

    /// The pairing has gone past waiting on this code: running out no longer matters.
    static func started(_ p: SetupCodeVm?) -> Bool {
        guard let p, !p.state.isEmpty, p.state != "waiting" else { return false }
        return !(p.state == "failed" && p.failure == "code_expired")
    }
}

/// The heading and words of a failure, and whether Done stands beside New Command.
func pairFailure(_ failure: String, _ machine: String) -> (title: String, text: String, done: Bool) {
    let name = machine.isEmpty ? "Your Computer" : machine
    let it = machine.isEmpty ? "it" : machine
    switch failure {
    case "code_used":
        return ("This Code Was Already Used", "Another computer used it first. If that wasn't you, nothing joined: you were never asked to approve it.", false)
    case "approval_timeout":
        return ("\(name) Stopped Waiting", "No approval came within 15 minutes. Run the new command on \(it); it keeps its name.", false)
    case "stopped":
        return ("\(name) Stopped Waiting", "Its command stopped before you approved it. Run the new command on \(it); it keeps its name.", false)
    case "denied":
        return ("\(name) Was Denied", "It can't join with this code. To pair it after all, run a new command on it.", true)
    default:
        let text = "What it signed doesn't match the key it joined with, so nothing joined. Run the new command on the computer you meant to add."
        return ("It Couldn't Prove Its Key", text, false)
    }
}

/// Under the command: the notice that it replaced one that ran out, how long it works, and after a quiet minute
/// what to check.
struct PairNotes: View {
    let pair: PairCode
    let stage: PairStage
    let now: Int64

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if pair.expired {
                Text("The command you copied before has expired. Use this one.")
                    .foregroundStyle(Theme.danger)
                    .accessibilityIdentifier("pair-expired")
            }
            let left = pair.minutesLeft(now: now)
            if left > 0 {
                Text("This command works once, for \(left) more \(left == 1 ? "minute" : "minutes"). It only connects to this broker.")
                    .foregroundStyle(Theme.text2)
                    .accessibilityIdentifier("pair-time")
            }
            if stage == .noContact {
                Group2 {
                    Cell("Did the command print an error?", sub: "It says what went wrong in the terminal.")
                    Sep()
                    Cell("Can the computer reach the broker?", sub: "Try curl -I \(host) there.")
                    Sep()
                    Cell("The daemon's log", sub: "~/.local/state/daemon.log", mono: true)
                }
                .region("pair-nocontact")
            }
        }
        .font(.scaled(size: 15))
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var host: String {
        guard let word = pair.command.split(separator: " ").first(where: { $0.hasPrefix("http") }),
            let u = URL(string: String(word)), let h = u.host()
        else { return "the broker's address" }
        return "\(u.scheme ?? "https")://\(h)\(u.port.map { ":\($0)" } ?? "")"
    }
}

/// The computer as the broker heard it, each step of its pairing ticked, with the fingerprint it printed once the
/// fleet names it.
struct PairSteps: View {
    let p: SetupCodeVm
    let stage: PairStage
    var fingerprint = ""

    var body: some View {
        let name = p.machineName.isEmpty ? "Your computer" : p.machineName
        let rows: [(Mark, String)] =
            switch stage {
            case .joining: [(.done, "Code accepted"), (.running, "\(name) is proving its key"), (.none, "Your approval")]
            case .approved: [(.done, "Code accepted"), (.done, "Approved"), (.running, "Waiting for \(name) to connect")]
            default: [(.done, "Code accepted"), (.done, "Approved"), (.done, "Online")]
            }
        VStack(alignment: .leading, spacing: 22) {
            if stage == .online {
                Text("\(name) Is Ready").font(Theme.F.headline).accessibilityIdentifier("pair-ready")
            }
            Group2 {
                ForEach(Array(rows.enumerated()), id: \.offset) { i, r in
                    if i > 0 { Sep() }
                    Cell(r.1) { MarkGlyph(mark: r.0) }
                }
            }
            Group2 {
                Cell("System", value: [p.os, p.arch].filter { !$0.isEmpty }.joined(separator: " · "))
                if !fingerprint.isEmpty {
                    Sep()
                    Cell("Fingerprint", value: fingerprint, mono: true).accessibilityIdentifier("pair-fingerprint")
                }
            }
        }
        .region(stage == .online ? "pair-online" : stage == .approved ? "pair-approved" : "pair-joining")
    }
}

/// A pairing that ended: what happened and what to do about it.
struct PairFailed: View {
    let p: SetupCodeVm

    var body: some View {
        let f = pairFailure(p.failure, p.machineName)
        VStack(alignment: .leading, spacing: 12) {
            Text(f.title).font(Theme.F.headline)
            Text(f.text).font(.scaled(size: 15)).foregroundStyle(Theme.text2)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .region("pair-failed")
    }
}

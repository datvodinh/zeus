import AppRules
import CoreFFI
import DesignSystem
import Mochi
import SwiftUI

struct PairStep: View {
    @Bindable var pair: PairCode
    let at: Pairing

    var body: some View {
        if let p = at.progress, at.stage == .failed {
            let failure = PairFailure(p.failure, machine: p.machineName)
            PairSays(mood: .error, title: failure.title, text: failure.text).region("pair-failed")
        } else if let p = at.progress, at.stage.isGoing {
            going(p, p.machineName.isEmpty ? "Your machine" : p.machineName)
        } else {
            PairCommand(pair: pair, quiet: at.stage == .noContact)
        }
    }

    @ViewBuilder private func going(_ p: SetupCodeVm, _ name: String) -> some View {
        let system = Joining.system(p.os, p.arch)
        switch at.stage {
        case .online: PairSays(mood: .done, title: "\(name) is ready", text: system).region("pair-online")
        case .approved: PairSays(mood: .work, title: "Waiting for \(name) to connect", text: system).region("pair-approved")
        default: PairSays(mood: .search, title: "\(name) is proving its key", text: system).region("pair-joining")
        }
    }
}

struct PairSays: View {
    let mood: Mood
    let title: String
    var text = ""

    var body: some View {
        VStack(spacing: 6) {
            Face(mood: mood, size: 128, seat: .large)
            Text(title).words(.name).foregroundStyle(Theme.text).padding(.top, 10)
            if !text.isEmpty { Text(text).words(.sub).foregroundStyle(Theme.text2) }
        }
        .multilineTextAlignment(.center)
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity)
        .padding(.horizontal, 14)
        .padding(.top, 14)
        .padding(.bottom, 18)
    }
}

struct PairStatus: View {
    let stage: PairStage

    var body: some View {
        HStack(spacing: Kit.pick(9, pad: 8, mac: 8)) {
            Face(mood: .search, size: 28)
            Text(stage == .noContact ? "Nothing has reached the broker yet" : "Waiting for your machine")
                .words(.sub)
                .foregroundStyle(Theme.text2)
                .lineLimit(1)
        }
        .padding(.bottom, Kit.pick(2, pad: 0, mac: 0))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("pair-waiting")
    }
}

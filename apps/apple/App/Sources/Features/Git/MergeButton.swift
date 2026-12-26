import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

extension PullVm {
    var mergeId: String { "merge:\(key)" }
}

enum MergeStage {
    case ready, waits, sent, merged

    init?(_ pull: PullVm, clock: Later.Stage?) {
        switch (pull.open, clock) {
        case (true, nil): self = .ready
        case (true, .waits): self = .waits
        case (true, .sent): self = .sent
        case (false, .sent): self = .merged
        case (false, _): return nil
        }
    }

    var words: String {
        switch self {
        case .ready: "Merge"
        case .waits: "Undo"
        case .sent: "Merging"
        case .merged: "Merged"
        }
    }
}

struct MergeButton: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    let change: ChangeModel
    let pull: PullVm
    let stage: MergeStage
    @State private var went = false

    private var blocked: Bool { pull.state == "draft" || pull.checks == "failed" || pull.checks == "running" }

    var body: some View {
        let style: Capsules = stage == .waits ? .quiet.wide : .main.wide
        Button(stage.words, action: press)
            .buttonStyle(style)
            .disabled(stage == .ready ? blocked : stage == .sent)
            .contentTransition(.opacity)
            .animation(.fade, value: stage)
            .opacity(went ? 0 : 1)
            .allowsHitTesting(stage != .merged)
            .accessibilityHidden(true, isEnabled: went)
            .accessibilityIdentifier("merge")
            .onChange(of: stage == .merged, initial: true) { _, merged in
                if merged { withAnimation(.easeOut(duration: 0.5).delay(1.1)) { went = true } } else { went = false }
            }
    }

    private func press() {
        if stage == .waits {
            Later.shared.undo(pull.mergeId)
            return
        }
        guard stage == .ready else { return }
        let (model, client, change, pull) = (model, client, change, pull)
        Later.shared.hold(pull.mergeId, "", model: model) {
            let params = Params.prMerge(
                .with {
                    $0.project = pull.project
                    $0.repo = pull.repo
                    $0.number = pull.number
                    $0.headSha = pull.headSha
                })
            change.took(try await client.call(params) { if case .pullRequest(let x) = $0 { x } else { nil } })
            model.haptic(.success)
        }
    }
}

import AppRules
import ClientKit
import CoreFFI
import DesignSystem
import SwiftUI

struct ChatDock: View {
    @Environment(AppModel.self) private var model
    @Environment(Client.self) private var client
    @Environment(Nav.self) private var nav
    let project: String
    let p: Project?
    let chat: ChatView
    @Binding var listens: Bool
    let send: (String, String) -> Void

    var body: some View {
        if let p, !p.lostWith.isEmpty {
            Lost(project: p)
        } else {
            let q = chat.items.openQuestions.first
            AskOr(question: q?.id, line: q?.line ?? "", stream: Streams.chat(project)) { tuck in
                if let q { Ask(q: q, from: .chat, who: who(q), tuck: tuck) }
            } box: { tucked in
                MessageBox(
                    stream: Streams.chat(project), project: project, placeholder: beside == nil ? "Message" : "Ask about it", tucked: tucked, pick: pick,
                    listens: { listens = $0 }
                ) { text, reply in
                    if let beside { client.attachments.reference(project: project, path: beside, size: 0, mime: "") }
                    send(text, reply)
                    return true
                }
            }
            .onAppear { Answers.shared.stands(q?.id, in: project) }
            .onChange(of: q?.id) { _, id in Answers.shared.stands(id, in: project) }
            .onDisappear { Answers.shared.stands(nil, in: project) }
        }
    }

    private func who(_ q: QuestionVm) -> String {
        guard q.from != "coordinator", !q.thread.isEmpty else { return "" }
        return chat.threads.first { $0.id == q.thread }?.title ?? q.threadTitle
    }

    private var beside: String? {
        guard Kit.wide, nav.paneShown, nav.tab == .projects, nav.lastProject == project else { return nil }
        switch nav.current.last {
        case .file(let spot) where spot.project == project: return spot.path
        default: return nil
        }
    }

    private var pick: ModelPick? {
        guard let settings = model.settings, let first = settings.coordinatorHosts.first else { return nil }
        return ModelPick(harness: first.harness, model: first.model, agents: ModelPick.hostAgents) { harness, chosen in
            var host = settings.coordinatorHosts.first { $0.harness == harness } ?? .with { $0.harness = harness }
            host.model = chosen
            host.noLogin = false
            var next = settings
            let others = settings.coordinatorAlone ? [] : settings.coordinatorHosts.filter { $0.harness != harness }
            next.coordinatorHosts = [host] + others
            Task { await model.saveSettings(next) }
        }
    }
}

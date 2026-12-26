#if os(iOS)
    import ActivityKit
    import AppRules
    import ClientKit
    import CoreFFI
    import Glance

    @MainActor
    enum Activities {
        static func show(_ threads: [ThreadVm], items: [InboxItem], model: AppModel, client: Client) {
            guard ActivityAuthorizationInfo().areActivitiesEnabled else { return }
            let asks = Dictionary(items.map { ($0.about.thread, $0.glance) }) { _, older in older }
            let wanted = threads.filter { Follows.shared.ids.contains($0.id) || asks[$0.id] != nil }
            end(but: Set(wanted.map(\.id)))
            for t in wanted {
                let state = state(t, asks[t.id], client)
                if Activity<ThreadActivity>.activities.contains(where: { $0.attributes.thread == t.id }) {
                    update(state) { [id = t.id] in $0.thread == id }
                } else {
                    let about = ThreadActivity(thread: t.id, name: t.title, project: model.project(t.project)?.name ?? "", look: model.look(t.project).key)
                    _ = try? Activity.request(attributes: about, content: ActivityContent(state: state, staleDate: nil))
                }
            }
        }

        static func endAll() { end(but: []) }

        static func answered(_ id: String, sent: Bool) async {
            for activity in Activity<ThreadActivity>.activities where activity.content.state.ask?.id == id {
                var state = activity.content.state
                if sent {
                    state.ask = nil
                    state.mood = "work"
                    state.line = "Answered"
                } else {
                    state.ask?.no = ""
                    state.ask?.yes = ""
                }
                await activity.update(ActivityContent(state: state, staleDate: nil))
            }
        }

        private static func state(_ t: ThreadVm, _ ask: GlanceAsk?, _ client: Client) -> ThreadActivity.ContentState {
            let step = client.thread(t.id).step
            var state = ThreadActivity.ContentState(
                line: t.line(), mood: t.face(asked: ask != nil).rawValue, done: step.map { $0.at - 1 } ?? Int(t.planTotal),
                total: step?.of ?? Int(t.planTotal))
            state.failed = t.phase() == .failed
            state.ask = ask
            return state
        }

        private static func end(but kept: Set<String>) {
            Task.detached {
                for activity in Activity<ThreadActivity>.activities where !kept.contains(activity.attributes.thread) {
                    await activity.end(nil, dismissalPolicy: kept.isEmpty ? .immediate : .default)
                }
            }
        }

        private static func update(_ state: ThreadActivity.ContentState, where fits: @escaping @Sendable (ThreadActivity) -> Bool) {
            Task.detached {
                for activity in Activity<ThreadActivity>.activities where fits(activity.attributes) && activity.content.state != state {
                    await activity.update(ActivityContent(state: state, staleDate: nil))
                }
            }
        }
    }

    extension InboxItem {
        private static let needsPasskey: Set = ["pair", "capability"]

        fileprivate var glance: GlanceAsk {
            let at = Fmt.clock(createdMs)
            switch self {
            case .question(let q, _):
                var ask = GlanceAsk(id: id, words: about.ask, command: q.detail, at: at, isQuestion: true)
                if q.isConfirm, !Self.needsPasskey.contains(q.action) { (ask.no, ask.yes) = ("Don\u{2019}t Allow", "Allow") }
                return ask
            case .step(let a):
                let words = a.words
                var ask = GlanceAsk(id: id, words: words.question, command: words.command, at: at, isQuestion: false)
                if a.nodeName.isEmpty, !Self.needsPasskey.contains(a.action) { (ask.no, ask.yes) = (words.no, words.yes) }
                return ask
            case .login: return GlanceAsk(id: id, words: about.ask, command: "", at: at, isQuestion: false)
            }
        }
    }
#endif

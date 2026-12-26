#if os(iOS)
    import AppIntents
    import Glance

    struct AnswerIntent: LiveActivityIntent {
        static let title: LocalizedStringResource = "Answer"
        static let isDiscoverable = false
        static var authenticationPolicy: IntentAuthenticationPolicy { .requiresAuthentication }

        @Parameter(title: "What asks") var asks: String
        @Parameter(title: "A question") var isQuestion: Bool
        @Parameter(title: "Allow") var allows: Bool

        init() {}

        init(_ ask: GlanceAsk, allows: Bool) {
            asks = ask.id
            isQuestion = ask.isQuestion
            self.allows = allows
        }

        func perform() async throws -> some IntentResult {
            await GlanceAnswer.give?(asks, isQuestion, allows)
            return .result()
        }
    }
#endif

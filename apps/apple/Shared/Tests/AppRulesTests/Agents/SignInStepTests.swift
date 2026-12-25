import AppRules
import Testing

@Suite struct SignInStepTests {
    @Test func aMachineThatCannotStartOneShowsItsCommand() {
        let now = SignInNow(starts: false, signed: false)
        #expect(now.step == .command)
        #expect(!now.asks)
    }

    @Test func itAsksUntilACodeIsThere() {
        #expect(SignInNow(starts: true, signed: false).step == .asking)
        #expect(SignInNow(starts: true, signed: false).asks)
        let coded = SignInNow(starts: true, signed: false, code: "4F7K-2Q9D")
        #expect(coded.step == .code)
        #expect(!coded.asks)
    }

    @Test func aCodeThatEndedStaysInPlaceWhileTheNextIsAskedFor() {
        let ended = SignInNow(starts: true, signed: false, shown: "4F7K-2Q9D")
        #expect(ended.step == .code)
        #expect(ended.asks)
    }

    @Test func aRefusalStopsTheAskingAndShowsTheCommand() {
        let refused = SignInNow(starts: true, signed: false, shown: "4F7K-2Q9D", refused: "Studio is offline")
        #expect(refused.step == .command)
        #expect(!refused.asks)
    }

    @Test func signedInWinsOverEverything() {
        let done = SignInNow(starts: true, signed: true, code: "4F7K-2Q9D", refused: "late")
        #expect(done.step == .done)
        #expect(!done.asks)
        #expect(!done.step.waits)
    }

    @Test func thePageIsReadAsAnAddress() {
        #expect(Fmt.page("https://auth.openai.com/codex/device") == "auth.openai.com/codex/device")
        #expect(Fmt.page("https://accounts.x.ai/device?user_code=AB") == "accounts.x.ai/device")
        #expect(Fmt.page("https://x.ai/") == "x.ai")
        #expect(Fmt.page("").isEmpty)
    }

    @Test func aPlanIsReadAsAName() {
        #expect(Fmt.signedIn("codex", plan: "plus") == "Signed in to ChatGPT Plus")
        #expect(Fmt.signedIn("opencode", plan: "") == "Signed in to ChatGPT")
        #expect(Fmt.signedIn("grok-build", plan: "") == "Signed in to Grok")
        #expect(Fmt.plan("self_serve_business_usage_based") == "Business")
        #expect(Fmt.plan("free_workspace") == "Free Workspace")
    }
}

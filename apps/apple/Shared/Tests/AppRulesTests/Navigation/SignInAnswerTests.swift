import AppRules
import Foundation
import Testing

struct SignInAnswerTests {
    private func answer(_ query: String) throws -> SignInAnswer {
        SignInAnswer(try #require(URL(string: "com.example.app://auth?\(query)")))
    }

    @Test func aPlusIsASpace() throws {
        let back = try answer("result=error%3Athe+GitHub+account+sam+isn%27t+linked")
        #expect(back["result"] == "error:the GitHub account sam isn't linked")
    }

    @Test func anEncodedPlusStaysOne() throws {
        #expect(try answer("result=sam%2Bwork%20two+three")["result"] == "sam+work two three")
    }

    @Test func aNameWithoutAValueIsThere() throws {
        let back = try answer("ok&codes=ab-1%2Ccd-2")
        #expect(back["ok"]?.isEmpty == true)
        #expect(back["codes"] == "ab-1,cd-2")
        #expect(back["redeem"] == nil)
    }
}

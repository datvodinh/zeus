import AppRules
import Testing

struct ConnectionFormTests {
    private func form(_ change: (inout ConnectionForm) -> Void = { _ in }) -> ConnectionForm {
        var form = ConnectionForm()
        form.name = "stripe"
        form.description = "Stripe, test mode"
        form.values = [ConnectionForm.Value(key: "STRIPE_API_KEY", value: "sk_test_1")]
        form.hosts = "api.stripe.com"
        change(&form)
        return form
    }

    @Test func aNameIsWhatAShellTakes() {
        for ok in ["STRIPE_API_KEY", "_X", "A", "A1_B2", String(repeating: "A", count: 64)] { #expect(ConnectionForm.keyOK(ok), "\(ok)") }
        for bad in ["", "stripe", "1KEY", "API-KEY", "API KEY", "\u{00C4}PI", String(repeating: "A", count: 65)] {
            #expect(!ConnectionForm.keyOK(bad), "\(bad)")
        }
    }

    @Test func hostsAreSplitOnSpacesAndCommasOnceEach() {
        #expect(ConnectionForm.hosts(" API.Stripe.com, *.supabase.co\nfiles.stripe.com ,, api.stripe.com") == ["api.stripe.com", "*.supabase.co", "files.stripe.com"])
        #expect(ConnectionForm.hosts("  , ").isEmpty)
    }

    @Test func itIsReadyOnceNothingIsMissing() {
        #expect(form().ready)
        #expect(form { $0.hosts = "" }.ready)
        #expect(!form { $0.name = "  " }.ready)
        #expect(!form { $0.description = " \n" }.ready)
        #expect(!form { $0.values = [] }.ready)
        #expect(!form { $0.values[0].key = "stripe_key" }.ready)
        #expect(!form { $0.values.append(ConnectionForm.Value(key: "STRIPE_WEBHOOK", value: "  ")) }.ready)
    }

    @Test func aBadNameIsSaidOnlyOnceItIsTyped() {
        #expect(!form { $0.values[0].key = "" }.badKey)
        #expect(form { $0.values[0].key = "stripe" }.badKey)
        #expect(!form().badKey)
    }

    @Test func whatIsSentHasNoSpacesAroundIt() {
        let sent = form {
            $0.name = " stripe "
            $0.description = " Stripe, test mode \n"
            $0.values[0] = ConnectionForm.Value(key: " STRIPE_API_KEY ", value: " sk_test_1 ")
        }.sent
        #expect(sent == form())
    }
}
